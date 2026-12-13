package componentdesign

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"

	"software-studio/internal/model"
)

var safeID = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.-]{0,119}$`)
var localID = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_-]{0,63}$`)
var portName = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_]{0,63}$`)
var version = regexp.MustCompile(`^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$`)
var digestPattern = regexp.MustCompile(`^[0-9a-f]{64}$`)

type analyzer struct {
	doc       Document
	result    CheckResult
	defs      map[string]*Definition
	index     map[string]int
	reachable map[string]bool
	infos     map[string]map[string]aspectInfo
}

func semanticHash(doc Document) string {
	// Strip only designated authoring metadata. A record/test value legitimately
	// named editor or stamp remains semantic data. Preserve exact JSON numbers.
	raw, err := json.Marshal(doc)
	if err != nil {
		return ""
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.UseNumber()
	var value any
	if d.Decode(&value) != nil {
		return ""
	}
	root, _ := value.(map[string]any)
	delete(root, "editor")
	definitions, _ := root["definitions"].([]any)
	for _, item := range definitions {
		definition, _ := item.(map[string]any)
		delete(definition, "editor")
		children, _ := definition["children"].([]any)
		for _, item := range children {
			if child, ok := item.(map[string]any); ok {
				delete(child, "editor")
			}
		}
		aspects, _ := definition["aspects"].([]any)
		for _, item := range aspects {
			aspect, _ := item.(map[string]any)
			if body, ok := aspect["body"].(map[string]any); ok {
				delete(body, "editor")
				if aspect["kind"] == "component" {
					delete(body, "stamp")
				}
			}
		}
	}
	raw, err = json.Marshal(value)
	if err != nil {
		return ""
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

func Check(doc Document) CheckResult { return Prepare(doc).Check }

func Prepare(doc Document) Preparation {
	a := &analyzer{doc: doc, result: CheckResult{DraftValid: true, ReadyToPublish: true, ReadyToRun: true, Issues: []Issue{}, Instances: []Instance{}, DocumentHash: semanticHash(doc)}, defs: map[string]*Definition{}, index: map[string]int{}, reachable: map[string]bool{}, infos: map[string]map[string]aspectInfo{}}
	a.structure()
	if a.result.DraftValid {
		a.walk(doc.Root, []string{doc.Root}, 0)
		for _, d := range doc.Definitions {
			if a.reachable[d.ID] {
				a.inspect(d)
			}
		}
		for _, d := range doc.Definitions {
			if a.reachable[d.ID] {
				a.checkWires(d)
				a.checkTests(d)
				a.checkFlow(d)
			}
		}
	}
	var bundle *model.ComponentBundle
	if a.result.ReadyToPublish && a.result.ReadyToRun {
		b, issues := a.lower()
		for _, issue := range issues {
			a.add("publish", issue.Path, issue.Message)
		}
		if len(issues) == 0 {
			bundle = &b
		}
	}
	a.result.Valid = a.result.DraftValid
	a.result.Ready = a.result.ReadyToRun
	return Preparation{Check: a.result, Bundle: bundle}
}

func (a *analyzer) add(phase, path, message string) {
	if len(a.result.Issues) < 512 {
		a.result.Issues = append(a.result.Issues, Issue{path, message, phase})
	}
	switch phase {
	case "draft":
		a.result.DraftValid = false
		fallthrough
	case "publish":
		a.result.ReadyToPublish = false
		fallthrough
	case "run":
		a.result.ReadyToRun = false
	}
}
func (a *analyzer) path(id string) string { return fmt.Sprintf("definitions[%d]", a.index[id]) }
func text(value string, max int, required bool) bool {
	return utf8.ValidString(value) && len(value) <= max && !strings.ContainsRune(value, 0) && (!required || strings.TrimSpace(value) != "")
}

func (a *analyzer) structure() {
	raw, err := json.Marshal(a.doc)
	if err != nil || len(raw) > MaxDocumentBytes {
		a.add("draft", "", "Document must be valid JSON within 2 MiB")
		return
	}
	if a.doc.SchemaVersion != 1 {
		a.add("draft", "schemaVersion", "Only component design schema version 1 is supported")
	}
	if len(a.doc.Definitions) < 1 || len(a.doc.Definitions) > 32 {
		a.add("draft", "definitions", "Include between 1 and 32 local component definitions")
		return
	}
	for i := range a.doc.Definitions {
		d := &a.doc.Definitions[i]
		p := fmt.Sprintf("definitions[%d]", i)
		if !safeID.MatchString(d.ID) || !strings.Contains(d.ID, ".") || strings.HasPrefix(d.ID, "builtin.") {
			a.add("draft", p+".id", "Use a safe namespaced component definition ID outside builtin")
		}
		if _, exists := a.defs[d.ID]; exists {
			a.add("draft", p+".id", "Definition IDs must be unique")
		}
		a.defs[d.ID] = d
		a.index[d.ID] = i
		if !version.MatchString(d.Version) || len(d.Version) > 32 {
			a.add("draft", p+".version", "Use an exact major.minor.patch version")
		}
		if !text(d.Name, 200, true) || !text(d.Description, 4000, false) {
			a.add("draft", p, "Name and description must be valid bounded text")
		}
		if len(d.Children) > 32 || len(d.Aspects) > 32 || len(d.Connections) > 128 || len(d.Tests) > 50 {
			a.add("draft", p, "Definition exceeds child, aspect, connection or test limits")
		}
		a.portStructure(p+".ports", d.Ports)
		seen := map[string]bool{}
		for j, c := range d.Children {
			cp := fmt.Sprintf("%s.children[%d]", p, j)
			if !localID.MatchString(c.ID) || seen[c.ID] {
				a.add("draft", cp+".id", "Use unique safe local child IDs")
			}
			seen[c.ID] = true
			if !text(c.Name, 200, false) {
				a.add("draft", cp+".name", "Child name exceeds 200 bytes")
			}
			a.portStructure(cp+".ports", c.Ports)
		}
		seen = map[string]bool{}
		for j, s := range d.Aspects {
			sp := fmt.Sprintf("%s.aspects[%d]", p, j)
			if !localID.MatchString(s.Slot) || seen[s.Slot] {
				a.add("draft", sp+".slot", "Use unique safe owned aspect slots")
			}
			seen[s.Slot] = true
			switch s.Kind {
			case "component", "data", "state", "messages", "workflow":
			default:
				a.add("draft", sp+".kind", "Choose component, data, state, messages or workflow")
			}
		}
		seen = map[string]bool{}
		for j, c := range d.Connections {
			if !safeID.MatchString(c.ID) || seen[c.ID] {
				a.add("draft", fmt.Sprintf("%s.connections[%d].id", p, j), "Use unique safe connection IDs")
			}
			seen[c.ID] = true
		}
		a.flowStructure(*d, p+".flow")
	}
	if a.defs[a.doc.Root] == nil {
		a.add("draft", "root", "Choose an existing local root definition")
	}
	if !a.result.DraftValid {
		return
	}
	// Cycles are malformed even in unused library definitions; unresolved child
	// references remain legitimate placeholders and do not enter recursion.
	colors := map[string]int{}
	heights := map[string]int{}
	var visit func(string) int
	visit = func(id string) int {
		if colors[id] == 1 {
			a.add("draft", a.path(id)+".children", "Component hierarchy contains a cycle")
			return 17
		}
		if colors[id] == 2 {
			return heights[id]
		}
		colors[id] = 1
		height := 0
		for _, c := range a.defs[id].Children {
			if a.defs[c.DefinitionID] != nil {
				childHeight := visit(c.DefinitionID) + 1
				if childHeight > height {
					height = childHeight
				}
			}
		}
		colors[id] = 2
		heights[id] = height
		if height > 16 {
			a.add("draft", a.path(id)+".children", "Hierarchy exceeds 16 nested child levels")
		}
		return height
	}
	for _, d := range a.doc.Definitions {
		visit(d.ID)
		if !a.result.DraftValid {
			return
		}
	}
}
func (a *analyzer) portStructure(path string, ports []Port) {
	counts := map[string]int{}
	seen := map[string]bool{}
	for i, p := range ports {
		at := fmt.Sprintf("%s[%d]", path, i)
		key := p.Direction + "/" + p.Name
		if !portName.MatchString(p.Name) || seen[key] {
			a.add("draft", at+".name", "Use unique safe port names within each direction")
		}
		seen[key] = true
		if p.Direction != "input" && p.Direction != "output" {
			a.add("draft", at+".direction", "Port direction must be input or output")
		}
		counts[p.Direction]++
	}
	if counts["input"] > 16 || counts["output"] > 16 {
		a.add("draft", path, "At most 16 ports per direction are supported")
	}
}
func (a *analyzer) walk(id string, path []string, depth int) {
	if len(a.result.Instances) >= 128 {
		a.add("publish", "definitions", "Expanded hierarchy exceeds 128 owned instances")
		return
	}
	d := a.defs[id]
	a.reachable[id] = true
	a.result.Instances = append(a.result.Instances, Instance{Path: append([]string{}, path...), DefinitionID: id})
	for i, c := range d.Children {
		if len(a.result.Instances) >= 128 {
			a.add("publish", a.path(id)+".children", "Expanded hierarchy exceeds 128 owned instances")
			return
		}
		cp := append(append([]string{}, path...), c.ID)
		if a.defs[c.DefinitionID] == nil {
			a.result.Instances = append(a.result.Instances, Instance{Path: cp, DefinitionID: c.DefinitionID, Placeholder: true})
			a.add("publish", fmt.Sprintf("%s.children[%d].definitionId", a.path(id), i), "Resolve this declared child with a local reusable definition before publication or execution")
			continue
		}
		if len(a.result.Instances) >= 128 {
			a.add("publish", a.path(id)+".children", "Expanded hierarchy exceeds 128 owned instances")
			return
		}
		a.walk(c.DefinitionID, cp, depth+1)
	}
}
func (a *analyzer) inspect(d Definition) {
	p := a.path(d.ID)
	a.infos[d.ID] = map[string]aspectInfo{}
	for i, s := range d.Aspects {
		info := inspectAspect(s)
		a.infos[d.ID][s.Slot] = info
		for _, issue := range info.issues {
			a.add("publish", fmt.Sprintf("%s.aspects[%d].%s", p, i, issue.Path), issue.Message)
		}
		if s.Kind == "state" || s.Kind == "messages" || s.Kind == "workflow" {
			a.add("run", fmt.Sprintf("%s.aspects[%d]", p, i), "This owned "+s.Kind+" aspect is validated independently; combined execution through the pure component adapter is not supported")
		}
	}
	dataOnly := len(d.Aspects) > 0 && len(d.Children) == 0
	for _, s := range d.Aspects {
		if s.Kind != "data" {
			dataOnly = false
		}
	}
	for _, port := range d.Ports {
		if port.Direction == "output" && port.Binding != nil && port.Binding.Child == "" && port.Binding.Slot == "" && (port.Binding.Interface == "inputs" || port.Binding.Interface == "") {
			dataOnly = false
		}
	}
	if dataOnly {
		a.add("run", p, "This data-only component is publishable for reuse but has no executable behavior")
	}
	if len(d.Children) == 0 && len(d.Aspects) == 0 && len(d.Ports) == 0 {
		a.add("publish", p, "This component is a declaration placeholder; add an aspect or a bound implementation")
	}
	for i, port := range d.Ports {
		at := fmt.Sprintf("%s.ports[%d]", p, i)
		switch port.Type {
		case "boolean", "integer", "string":
			if port.RecordRef != nil {
				a.add("publish", at+".recordRef", "Scalar ports cannot include a nominal record reference")
			}
		case "record", "collection":
			r := port.RecordRef
			if r == nil || !safeID.MatchString(r.ContractID) || !version.MatchString(r.Version) || !digestPattern.MatchString(r.Digest) || !portName.MatchString(r.Record) {
				a.add("publish", at+".recordRef", "Structured ports require an exact contract, digest and record reference")
			}
		default:
			a.add("publish", at+".type", "Choose boolean, integer, string, record or collection")
		}
	}
}

func (a *analyzer) checkTests(d Definition) {
	contracts := []model.DataContractLock{}
	seenDefinitions := map[string]bool{}
	identities := map[string]string{}
	artifacts := map[string]string{}
	var gather func(string)
	gather = func(id string) {
		if seenDefinitions[id] {
			return
		}
		seenDefinitions[id] = true
		definition := a.defs[id]
		if definition == nil {
			return
		}
		for _, aspect := range definition.Aspects {
			for key, digest := range a.infos[id][aspect.Slot].identities {
				if previous, ok := artifacts[key]; ok && previous != digest {
					a.add("publish", a.path(d.ID)+".aspects", "Owned aspect closures contain conflicting content for one exact artifact ID and version")
				}
				artifacts[key] = digest
			}
			for _, lock := range a.infos[id][aspect.Slot].contracts {
				key := lock.Contract.ID + "\x00" + lock.Contract.Version
				if prior, ok := identities[key]; ok {
					if prior != lock.Digest {
						a.add("publish", a.path(d.ID)+".aspects", "Owned aspects contain conflicting exact data contract versions")
					}
					continue
				}
				identities[key] = lock.Digest
				contracts = append(contracts, lock)
			}
		}
		for _, child := range definition.Children {
			gather(child.DefinitionID)
		}
	}
	gather(d.ID)
	inputs, outputs := []model.BehaviorPort{}, []model.BehaviorPort{}
	for _, port := range d.Ports {
		p := model.BehaviorPort{Name: port.Name, Type: port.Type, RecordRef: port.RecordRef}
		if port.Direction == "input" {
			inputs = append(inputs, p)
		} else {
			outputs = append(outputs, p)
		}
	}
	for i, test := range d.Tests {
		at := fmt.Sprintf("%s.tests[%d]", a.path(d.ID), i)
		if !text(test.Name, 200, true) {
			a.add("publish", at+".name", "An independent test case needs a bounded name")
		}
		for _, issue := range model.ValidateStructuredBehaviorValues(test.Inputs, inputs, contracts) {
			a.add("publish", at+".inputs."+issue.Path, issue.Message)
		}
		for _, issue := range model.ValidateStructuredBehaviorValues(test.Expected, outputs, contracts) {
			a.add("publish", at+".expected."+issue.Path, issue.Message)
		}
	}
}
func samePort(a, b Port) bool {
	return model.SameBehaviorType(model.BehaviorValueType{Type: a.Type, RecordRef: a.RecordRef}, model.BehaviorValueType{Type: b.Type, RecordRef: b.RecordRef})
}
func iface(direction string) string {
	if direction == "input" {
		return "inputs"
	}
	return "outputs"
}
func endpointKey(e Endpoint, direction string) string {
	in := e.Interface
	if in == "" {
		in = iface(direction)
	}
	return e.Child + "\x00" + e.Slot + "\x00" + in + "\x00" + e.Port
}

func (a *analyzer) endpoint(d Definition, e Endpoint, direction string, own bool) (Port, bool) {
	if e.Child != "" && e.Slot != "" {
		return Port{}, false
	}
	if e.Child != "" {
		for _, c := range d.Children {
			if c.ID == e.Child {
				ports := c.Ports
				if target := a.defs[c.DefinitionID]; target != nil {
					ports = target.Ports
				}
				for _, p := range ports {
					if p.Name == e.Port && p.Direction == direction && (e.Interface == "" || e.Interface == iface(direction)) {
						return p, true
					}
				}
				return Port{}, false
			}
		}
		return Port{}, false
	}
	if e.Slot != "" {
		for _, p := range a.infos[d.ID][e.Slot].ports {
			if p.port.Name == e.Port && p.direction == direction && (e.Interface == p.iface || (e.Interface == "" && p.iface == iface(direction))) {
				return Port{Name: p.port.Name, Direction: p.direction, Type: p.port.Type, RecordRef: p.port.RecordRef}, true
			}
		}
		return Port{}, false
	}
	if own && direction == "input" && (e.Interface == "inputs" || e.Interface == "") {
		for _, p := range d.Ports {
			if p.Name == e.Port && p.Direction == "input" {
				return p, true
			}
		}
	}
	return Port{}, false
}
func (a *analyzer) checkWires(d Definition) {
	p := a.path(d.ID)
	incoming := map[string]bool{}
	for i, c := range d.Children {
		target := a.defs[c.DefinitionID]
		if target == nil || len(c.Ports) == 0 {
			continue
		}
		if len(c.Ports) != len(target.Ports) {
			a.add("publish", fmt.Sprintf("%s.children[%d].ports", p, i), "Resolved definition must preserve the declared child interface")
			continue
		}
		for _, declared := range c.Ports {
			found := false
			for _, actual := range target.Ports {
				if actual.Name == declared.Name && actual.Direction == declared.Direction && samePort(actual, declared) {
					found = true
				}
			}
			if !found {
				a.add("publish", fmt.Sprintf("%s.children[%d].ports", p, i), "Resolved child interface differs from its declared port names, directions or exact types")
			}
		}
	}
	for i, c := range d.Connections {
		at := fmt.Sprintf("%s.connections[%d]", p, i)
		publicInput := c.Source.Child == "" && c.Source.Slot == ""
		direction := "output"
		if publicInput {
			direction = "input"
		}
		source, okS := a.endpoint(d, c.Source, direction, publicInput)
		target, okT := a.endpoint(d, c.Target, "input", false)
		if !okS || !okT {
			a.add("publish", at, "Connect an existing child/aspect output to an existing child/aspect input")
			continue
		}
		if !samePort(source, target) {
			a.add("publish", at, "Connection types must match, including exact nominal contract identity")
		}
		key := endpointKey(c.Target, "input")
		if incoming[key] {
			a.add("publish", at+".target", "Each internal input must have exactly one producer")
		}
		incoming[key] = true
	}
	for i, port := range d.Ports {
		at := fmt.Sprintf("%s.ports[%d].binding", p, i)
		if port.Binding == nil {
			used := false
			if port.Direction == "input" {
				for _, connection := range d.Connections {
					source := connection.Source
					if source.Child == "" && source.Slot == "" && source.Port == port.Name && (source.Interface == "inputs" || source.Interface == "") {
						used = true
					}
				}
				for _, out := range d.Ports {
					if out.Direction == "output" && out.Binding != nil && out.Binding.Child == "" && out.Binding.Slot == "" && out.Binding.Port == port.Name && (out.Binding.Interface == "inputs" || out.Binding.Interface == "") {
						used = true
					}
				}
			}
			if !used {
				a.add("publish", at, "Bind the declared component boundary to its owned implementation")
			}
			continue
		}
		direction := port.Direction
		own := direction == "output" && port.Binding.Child == "" && port.Binding.Slot == ""
		if own {
			direction = "input"
		}
		actual, ok := a.endpoint(d, *port.Binding, direction, own)
		if !ok {
			a.add("publish", at, "Boundary binding must resolve to an owned endpoint with the same direction")
			continue
		}
		if !samePort(port, actual) {
			a.add("publish", at, "Boundary binding must retain the exact declared value type")
		}
		if port.Direction == "input" {
			key := endpointKey(*port.Binding, "input")
			if incoming[key] {
				a.add("publish", at, "An internal input cannot have both a public input and another producer")
			}
			incoming[key] = true
		}
	}
}
