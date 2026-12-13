package componentdesign

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sort"

	"software-studio/internal/model"
)

func nodeName(id string) string {
	if portName.MatchString(id) {
		return id
	}
	sum := sha256.Sum256([]byte(id))
	return "node_" + hex.EncodeToString(sum[:12])
}

func (a *analyzer) lower() (model.ComponentBundle, []model.ValidationIssue) {
	issues := []model.ValidationIssue{}
	add := func(path, message string) {
		issues = append(issues, model.ValidationIssue{Path: path, Message: message})
	}
	packages := map[string]model.PackageLock{}
	memo := map[string]model.PackageLock{}
	key := func(id, v string) string { return id + "\x00" + v }
	addPackage := func(lock model.PackageLock) {
		k := key(lock.Package.ID, lock.Package.Version)
		if old, ok := packages[k]; ok && old.Digest != lock.Digest {
			add("definitions", "Different content uses the same component ID and version: "+lock.Package.ID+"@"+lock.Package.Version)
			return
		}
		packages[k] = lock
	}
	var compile func(string) model.PackageLock
	compile = func(id string) model.PackageLock {
		if lock, ok := memo[id]; ok {
			return lock
		}
		d := *a.defs[id]
		path := a.path(id)
		b := &model.Behavior{Inputs: []model.BehaviorPort{}, Outputs: []model.BehaviorPort{}, Nodes: []model.BehaviorNode{}, Bindings: map[string]model.BehaviorBinding{}}
		contracts := map[string]model.DataContractLock{}
		addContracts := func(locks []model.DataContractLock) {
			for _, lock := range locks {
				k := key(lock.Contract.ID, lock.Contract.Version)
				if old, ok := contracts[k]; ok && old.Digest != lock.Digest {
					add(path, "Conflicting exact data contract identities in the component closure")
				} else {
					contracts[k] = lock
				}
			}
		}
		childNodes := map[string]string{}
		aspectNodes := map[string]string{}
		evaluationProfile := ""
		usedNodes := map[string]bool{}
		for _, child := range d.Children {
			n := nodeName(child.ID)
			if usedNodes[n] {
				add(path+".children", "Child occurrence IDs collide after lowering")
			}
			usedNodes[n] = true
			childNodes[child.ID] = n
		}
		for _, aspect := range d.Aspects {
			if aspect.Kind != "component" {
				continue
			}
			n := nodeName("aspect_" + aspect.Slot)
			if usedNodes[n] {
				sum := sha256.Sum256([]byte("aspect\x00" + aspect.Slot))
				n = "aspect_" + hex.EncodeToString(sum[:12])
			}
			if usedNodes[n] {
				add(path+".aspects", "Aspect occurrence IDs collide after lowering")
			}
			usedNodes[n] = true
			aspectNodes[aspect.Slot] = n
		}
		source := func(e Endpoint) model.BehaviorBinding {
			if e.Child != "" {
				return model.BehaviorBinding{Node: childNodes[e.Child], Port: e.Port}
			}
			if e.Slot != "" {
				return model.BehaviorBinding{Node: aspectNodes[e.Slot], Port: e.Port}
			}
			return model.BehaviorBinding{Input: e.Port}
		}
		feeds := map[string]model.BehaviorBinding{}
		for _, connection := range d.Connections {
			feeds[endpointKey(connection.Target, "input")] = source(connection.Source)
		}
		for _, port := range d.Ports {
			p := model.BehaviorPort{Name: port.Name, Type: port.Type, RecordRef: port.RecordRef}
			if port.Direction == "input" {
				b.Inputs = append(b.Inputs, p)
				if port.Binding != nil {
					feeds[endpointKey(*port.Binding, "input")] = model.BehaviorBinding{Input: port.Name}
				}
			} else {
				b.Outputs = append(b.Outputs, p)
				if port.Binding != nil {
					b.Bindings[port.Name] = source(*port.Binding)
				}
			}
		}
		makeNode := func(n string, ref model.ComponentRef, ports []model.BehaviorPort, endpoint func(string) Endpoint, at string) {
			inputs := map[string]model.BehaviorBinding{}
			for _, port := range ports {
				binding, ok := feeds[endpointKey(endpoint(port.Name), "input")]
				if !ok {
					add(at+".inputs."+port.Name, "Every owned executable input needs one public or connected producer")
				}
				inputs[port.Name] = binding
			}
			b.Nodes = append(b.Nodes, model.BehaviorNode{ID: n, Component: &ref, Inputs: inputs})
		}
		for i, child := range d.Children {
			lock := compile(child.DefinitionID)
			addContracts(lock.Package.DataContracts)
			ref := model.ComponentRef{PackageID: lock.Package.ID, Version: lock.Package.Version, Digest: lock.Digest}
			if lock.Package.Behavior != nil {
				makeNode(childNodes[child.ID], ref, lock.Package.Behavior.Inputs, func(port string) Endpoint { return Endpoint{Child: child.ID, Interface: "inputs", Port: port} }, fmt.Sprintf("%s.children[%d]", path, i))
			}
		}
		for i, aspect := range d.Aspects {
			info := a.infos[d.ID][aspect.Slot]
			addContracts(info.contracts)
			if aspect.Kind != "component" || info.bundle == nil {
				continue
			}
			for _, lock := range info.bundle.Packages {
				addPackage(lock)
				if lock.Package.ID == info.bundle.Root.PackageID && lock.Package.Version == info.bundle.Root.Version {
					// An owner's explicitly profiled native calculation opts its
					// public wrapper into the same bounds. Child definitions and
					// transitive dependencies never escalate their caller's profile.
					if lock.Package.EvaluationProfile == "collections" {
						evaluationProfile = "collections"
					}
					makeNode(aspectNodes[aspect.Slot], info.bundle.Root, lock.Package.Behavior.Inputs, func(port string) Endpoint { return Endpoint{Slot: aspect.Slot, Interface: "inputs", Port: port} }, fmt.Sprintf("%s.aspects[%d]", path, i))
				}
			}
		}
		pkg := model.ComponentPackage{SchemaVersion: 2, ID: d.ID, Version: d.Version, Name: d.Name, Description: d.Description, Author: "Local component author", License: "UNLICENSED", Kernel: "composite", Capabilities: []string{"design", "evaluate"}, Behavior: b, Tests: d.Tests, DesignLevel: "component", EvaluationProfile: evaluationProfile}
		if evaluationProfile != "" {
			pkg.SchemaVersion = 3
		}
		if len(contracts) > 0 {
			pkg.SchemaVersion = 3
			keys := make([]string, 0, len(contracts))
			for k := range contracts {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			for _, k := range keys {
				pkg.DataContracts = append(pkg.DataContracts, contracts[k])
			}
		}
		for _, p := range append(append([]model.BehaviorPort{}, b.Inputs...), b.Outputs...) {
			if p.Type == "record" || p.Type == "collection" {
				pkg.SchemaVersion = 3
			}
		}
		digest, err := model.ComponentDigest(pkg)
		if err != nil {
			add(path, "Could not encode executable component: "+err.Error())
		}
		lock := model.PackageLock{Package: pkg, Digest: digest}
		memo[id] = lock
		addPackage(lock)
		return lock
	}
	root := compile(a.doc.Root)
	if len(issues) > 0 {
		return model.ComponentBundle{}, issues
	}
	keys := make([]string, 0, len(packages))
	for k := range packages {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	bundle := model.ComponentBundle{SchemaVersion: 1, Root: model.ComponentRef{PackageID: root.Package.ID, Version: root.Package.Version, Digest: root.Digest}, Packages: []model.PackageLock{}}
	for _, k := range keys {
		bundle.Packages = append(bundle.Packages, packages[k])
	}
	issues = append(issues, model.ValidateComponentBundle(bundle)...)
	return bundle, issues
}
