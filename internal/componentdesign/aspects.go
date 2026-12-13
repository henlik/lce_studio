package componentdesign

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"software-studio/internal/model"
)

type aspectPort struct {
	iface     string
	port      model.BehaviorPort
	direction string
}
type aspectInfo struct {
	ports      []aspectPort
	bundle     *model.ComponentBundle
	contracts  []model.DataContractLock
	issues     []model.ValidationIssue
	identities map[string]string
}

func strictBody(raw json.RawMessage, out any) error {
	if len(raw) == 0 || bytes.Equal(bytes.TrimSpace(raw), []byte("null")) {
		return fmt.Errorf("an aspect body is required")
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	d.UseNumber()
	if err := d.Decode(out); err != nil {
		return err
	}
	if d.Decode(new(any)) != io.EOF {
		return fmt.Errorf("one aspect body is required")
	}
	return nil
}
func inspectAspect(a Aspect) aspectInfo {
	r := aspectInfo{ports: []aspectPort{}, contracts: []model.DataContractLock{}, issues: []model.ValidationIssue{}, identities: map[string]string{}}
	identity := func(kind, id, version, digest string) {
		key := kind + "\x00" + id + "\x00" + version
		if old, ok := r.identities[key]; ok && old != digest {
			r.issues = append(r.issues, model.ValidationIssue{Path: "body", Message: "Conflicting exact dependency identity in aspect closure"})
		}
		r.identities[key] = digest
	}
	dataClosure := func(locks []model.DataContractLock) {
		for _, lock := range locks {
			identity("data", lock.Contract.ID, lock.Contract.Version, lock.Digest)
			r.contracts = append(r.contracts, lock)
		}
	}
	bundleClosure := func(bundle model.ComponentBundle) {
		for _, lock := range bundle.Packages {
			identity("component", lock.Package.ID, lock.Package.Version, lock.Digest)
			dataClosure(lock.Package.DataContracts)
		}
	}
	machineClosure := func(lock model.StateMachineLock) {
		identity("state", lock.Machine.ID, lock.Machine.Version, lock.Digest)
		dataClosure(lock.Machine.DataContracts)
		for _, command := range lock.Machine.Commands {
			bundleClosure(command.Decision)
		}
	}
	invalid := func(err error) aspectInfo {
		r.issues = append(r.issues, model.ValidationIssue{Path: "body", Message: err.Error()})
		return r
	}
	ports := func(iface, direction string, ps []model.BehaviorPort) {
		for _, p := range ps {
			r.ports = append(r.ports, aspectPort{iface, p, direction})
		}
	}
	machinePorts := func(prefix string, m model.StateMachine) {
		for _, c := range m.Commands {
			ports(prefix+"command/"+c.Name+"/inputs", "input", c.Inputs)
			ports(prefix+"command/"+c.Name+"/outputs", "output", c.Outputs)
		}
		for _, e := range m.Effects {
			ports(prefix+"effect/"+e.Name, "output", e.Payload)
		}
	}
	switch a.Kind {
	case "component":
		var b struct {
			Bundle       *model.ComponentBundle      `json:"bundle,omitempty"`
			Package      *model.ComponentPackage     `json:"package,omitempty"`
			Dependencies []model.PackageLock         `json:"dependencies,omitempty"`
			Stamp        string                      `json:"stamp,omitempty"`
			Inputs       map[string]model.TypedValue `json:"inputs,omitempty"`
			Editor       map[string]any              `json:"editor,omitempty"`
		}
		if err := strictBody(a.Body, &b); err != nil {
			return invalid(err)
		}
		if (b.Bundle == nil) == (b.Package == nil) {
			return invalid(fmt.Errorf("provide either an editable package with dependencies or a portable bundle"))
		}
		if b.Package != nil {
			prepared, issues := model.PrepareComponentBundle(*b.Package, b.Dependencies)
			if len(issues) > 0 {
				r.issues = issues
				return r
			}
			b.Bundle = &prepared
		} else if len(b.Dependencies) > 0 {
			return invalid(fmt.Errorf("bundle and separate dependencies cannot be combined"))
		}
		// The inline root is editable content, not an installed immutable pin.
		// Recompute its lock; dependency pins still receive full strict validation.
		found := false
		for i := range b.Bundle.Packages {
			p := &b.Bundle.Packages[i]
			if p.Package.ID == b.Bundle.Root.PackageID && p.Package.Version == b.Bundle.Root.Version {
				if found {
					return invalid(fmt.Errorf("duplicate root package"))
				}
				found = true
				digest, err := model.ComponentDigest(p.Package)
				if err != nil {
					return invalid(err)
				}
				p.Digest = digest
				b.Bundle.Root.Digest = digest
			}
		}
		r.issues = append(r.issues, model.ValidateComponentBundle(*b.Bundle)...)
		if len(r.issues) > 0 {
			return r
		}
		r.bundle = b.Bundle
		bundleClosure(*b.Bundle)
		for _, p := range b.Bundle.Packages {
			r.contracts = append(r.contracts, p.Package.DataContracts...)
			if p.Package.ID == b.Bundle.Root.PackageID && p.Package.Version == b.Bundle.Root.Version {
				ports("inputs", "input", p.Package.Behavior.Inputs)
				ports("outputs", "output", p.Package.Behavior.Outputs)
				if b.Inputs != nil {
					r.issues = append(r.issues, model.ValidateStructuredBehaviorValues(b.Inputs, p.Package.Behavior.Inputs, p.Package.DataContracts)...)
				}
			}
		}
	case "data":
		var b struct {
			Contract model.DataContractLock `json:"contract"`
			Fixture  *model.DataFixture     `json:"fixture,omitempty"`
			Editor   map[string]any         `json:"editor,omitempty"`
		}
		if err := strictBody(a.Body, &b); err != nil {
			return invalid(err)
		}
		digest, err := model.DataContractDigest(b.Contract.Contract)
		if err != nil {
			return invalid(err)
		}
		b.Contract.Digest = digest
		dataClosure([]model.DataContractLock{b.Contract})
		r.issues = append(r.issues, model.ValidateDataContractLock(b.Contract)...)
		r.contracts = append(r.contracts, b.Contract)
		if len(r.issues) == 0 && b.Fixture != nil {
			_, err := model.CheckDataFixture(b.Contract, *b.Fixture)
			if err != nil {
				return invalid(err)
			}
		}
	case "state":
		var b struct {
			Machine  model.StateMachineLock `json:"machine"`
			Scenario *model.StateScenario   `json:"scenario,omitempty"`
			Editor   map[string]any         `json:"editor,omitempty"`
		}
		if err := strictBody(a.Body, &b); err != nil {
			return invalid(err)
		}
		digest, err := model.StateMachineDigest(b.Machine.Machine)
		if err != nil {
			return invalid(err)
		}
		b.Machine.Digest = digest
		machineClosure(b.Machine)
		r.issues = append(r.issues, model.ValidateStateMachineLock(b.Machine)...)
		if len(r.issues) == 0 && b.Scenario != nil {
			r.issues = append(r.issues, model.ValidateStateScenario(b.Machine, *b.Scenario)...)
		}
		machinePorts("", b.Machine.Machine)
		r.contracts = append(r.contracts, b.Machine.Machine.DataContracts...)
	case "messages":
		var b struct {
			Model    model.DeliveryModelLock `json:"model"`
			Scenario *model.DeliveryScenario `json:"scenario,omitempty"`
			Editor   map[string]any          `json:"editor,omitempty"`
		}
		if err := strictBody(a.Body, &b); err != nil {
			return invalid(err)
		}
		digest, err := model.DeliveryModelDigest(b.Model.Model)
		if err != nil {
			return invalid(err)
		}
		b.Model.Digest = digest
		identity("messages", b.Model.Model.ID, b.Model.Model.Version, digest)
		for _, machine := range b.Model.Model.Machines {
			machineClosure(machine)
		}
		r.issues = append(r.issues, model.ValidateDeliveryModelLock(b.Model)...)
		if len(r.issues) == 0 && b.Scenario != nil {
			r.issues = append(r.issues, model.ValidateDeliveryScenario(b.Model, *b.Scenario)...)
		}
		for _, instance := range b.Model.Model.Instances {
			for _, m := range b.Model.Model.Machines {
				if m.Machine.ID == instance.Machine.MachineID && m.Machine.Version == instance.Machine.Version && m.Digest == instance.Machine.Digest {
					machinePorts("instance/"+instance.ID+"/", m.Machine)
					r.contracts = append(r.contracts, m.Machine.DataContracts...)
				}
			}
		}
	case "workflow":
		var b struct {
			Workflow model.WorkflowLock      `json:"workflow"`
			Scenario *model.WorkflowScenario `json:"scenario,omitempty"`
			Editor   map[string]any          `json:"editor,omitempty"`
		}
		if err := strictBody(a.Body, &b); err != nil {
			return invalid(err)
		}
		digest, err := model.WorkflowDigest(b.Workflow.Workflow)
		if err != nil {
			return invalid(err)
		}
		b.Workflow.Digest = digest
		identity("workflow", b.Workflow.Workflow.ID, b.Workflow.Workflow.Version, digest)
		dataClosure(b.Workflow.Workflow.DataContracts)
		for _, bundle := range b.Workflow.Workflow.Decisions {
			bundleClosure(bundle)
		}
		for _, machine := range b.Workflow.Workflow.Machines {
			machineClosure(machine)
		}
		r.issues = append(r.issues, model.ValidateWorkflowLock(b.Workflow)...)
		if len(r.issues) == 0 && b.Scenario != nil {
			r.issues = append(r.issues, model.ValidateWorkflowScenario(b.Workflow, *b.Scenario)...)
		}
		ports("inputs", "input", b.Workflow.Workflow.Inputs)
		ports("outputs", "output", b.Workflow.Workflow.Outputs)
		r.contracts = append(r.contracts, b.Workflow.Workflow.DataContracts...)
	default:
		return invalid(fmt.Errorf("unsupported aspect kind"))
	}
	return r
}
