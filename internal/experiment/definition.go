package experiment

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"regexp"
	"sort"

	"software-studio/internal/behavior"
	"software-studio/internal/model"
	"software-studio/internal/state"
)

const MaxDefinitionBytes = 8 << 20

var versionPattern = regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+$`)
var idPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{1,127}$`)

type prepared struct {
	lock                       DefinitionLock
	contracts                  []model.DataContractLock
	nodes                      map[string]Node
	inputs, outputs, variables map[string]model.BehaviorPort
	owners                     map[string]Owner
	compiled                   map[string]*behavior.Compiled
	streams                    map[string]*state.StreamProgram
}

func hashJSON(value any) string { data, _ := json.Marshal(value); return inputHash(data) }

func inputHash(data []byte) string { return rawDigest(data) }

func PrepareDefinition(ctx context.Context, definition Definition) (DefinitionLock, error) {
	data, err := json.Marshal(definition)
	if err != nil {
		return DefinitionLock{}, err
	}
	if len(data) > MaxDefinitionBytes {
		return DefinitionLock{}, fmt.Errorf("experiment definition exceeds 8 MiB")
	}
	var frozen Definition
	if err := json.Unmarshal(data, &frozen); err != nil {
		return DefinitionLock{}, err
	}
	lock := DefinitionLock{Definition: frozen, Digest: inputHash(data)}
	if _, err := prepareDefinition(ctx, lock); err != nil {
		return DefinitionLock{}, err
	}
	return lock, nil
}

func DefinitionContracts(lock DefinitionLock) ([]model.DataContractLock, error) {
	p, err := prepareDefinition(context.Background(), lock)
	if err != nil {
		return nil, err
	}
	return p.contracts, nil
}

func prepareDefinition(ctx context.Context, lock DefinitionLock) (*prepared, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	d := lock.Definition
	encoded, err := json.Marshal(d)
	if err != nil {
		return nil, err
	}
	if len(encoded) > MaxDefinitionBytes || !digestName.MatchString(lock.Digest) || inputHash(encoded) != lock.Digest {
		return nil, fmt.Errorf("experiment definition digest or size is invalid")
	}
	if d.SchemaVersion != 1 || !idPattern.MatchString(d.ID) || !versionPattern.MatchString(d.Version) || len(d.Name) < 1 || len(d.Name) > 200 || len(d.Description) > 16384 {
		return nil, fmt.Errorf("invalid experiment identity or schema")
	}
	if len(d.Nodes) < 1 || len(d.Nodes) > 64 || len(d.Inputs) > 16 || len(d.Outputs) > 16 || len(d.Variables) > 48 || len(d.DataContracts) > 32 || len(d.Timeline) > 8 {
		return nil, fmt.Errorf("experiment definition exceeds its graph or interface bounds")
	}
	p := &prepared{lock: lock, nodes: map[string]Node{}, inputs: map[string]model.BehaviorPort{}, outputs: map[string]model.BehaviorPort{}, variables: map[string]model.BehaviorPort{}, owners: map[string]Owner{}, compiled: map[string]*behavior.Compiled{}, streams: map[string]*state.StreamProgram{}}
	contracts := map[string]model.DataContractLock{}
	addContracts := func(locks []model.DataContractLock) error {
		for _, contract := range locks {
			if issues := model.ValidateDataContractLock(contract); len(issues) > 0 {
				return fmt.Errorf("data contract %s: %s", contract.Contract.ID, issues[0].Message)
			}
			key := contract.Contract.ID + "@" + contract.Contract.Version
			if previous, ok := contracts[key]; ok && previous.Digest != contract.Digest {
				return fmt.Errorf("conflicting exact data contract %s", key)
			}
			contracts[key] = contract
		}
		if len(contracts) > 32 {
			return fmt.Errorf("experiment requires more than32 data contracts")
		}
		return nil
	}
	if err := addContracts(d.DataContracts); err != nil {
		return nil, err
	}
	pins := map[string]string{}
	for _, node := range d.Nodes {
		if !inputName.MatchString(node.ID) || p.nodes[node.ID].ID != "" || len(node.Name) > 200 {
			return nil, fmt.Errorf("duplicate or invalid node %q", node.ID)
		}
		p.nodes[node.ID] = node
		var call *Call
		if node.Kind == "call" {
			call = node.Call
		} else if node.Kind == "foreach" && node.ForEach != nil {
			call = &node.ForEach.Call
		}
		if call != nil {
			compiled, err := behavior.Compile(ctx, call.Bundle)
			if err != nil {
				return nil, fmt.Errorf("node %s: %w", node.ID, err)
			}
			p.compiled[node.ID] = compiled
			data, issues := model.BundleDataContracts(call.Bundle)
			if len(issues) > 0 {
				return nil, fmt.Errorf("node %s data: %s", node.ID, issues[0].Message)
			}
			if err := addContracts(data); err != nil {
				return nil, err
			}
			for _, component := range call.Bundle.Packages {
				key := component.Package.ID + "@" + component.Package.Version
				if old, ok := pins[key]; ok && old != component.Digest {
					return nil, fmt.Errorf("conflicting component pin %s", key)
				}
				pins[key] = component.Digest
			}
		}
		if node.Kind == "owner" && node.Owner != nil {
			o := *node.Owner
			if !inputName.MatchString(o.ID) || p.owners[o.ID].ID != "" {
				return nil, fmt.Errorf("duplicate or invalid owner %q", o.ID)
			}
			if issues := model.ValidateStateMachineLock(o.Machine); len(issues) > 0 {
				return nil, fmt.Errorf("owner %s: %s", o.ID, issues[0].Message)
			}
			data, issues := model.StateMachineDataContracts(o.Machine.Machine)
			if len(issues) > 0 {
				return nil, fmt.Errorf("owner contracts: %s", issues[0].Message)
			}
			if err := addContracts(data); err != nil {
				return nil, err
			}
			p.owners[o.ID] = o
			program, err := state.CompileStream(ctx, o.Machine)
			if err != nil {
				return nil, err
			}
			p.streams[o.ID] = program
			if len(p.owners) > 8 {
				return nil, fmt.Errorf("experiment supports at most8 independent State owners")
			}
			for _, command := range o.Machine.Machine.Commands {
				for _, component := range command.Decision.Packages {
					key := component.Package.ID + "@" + component.Package.Version
					if old, ok := pins[key]; ok && old != component.Digest {
						return nil, fmt.Errorf("conflicting component pin %s", key)
					}
					pins[key] = component.Digest
				}
			}
		}
	}
	keys := make([]string, 0, len(contracts))
	for k := range contracts {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, key := range keys {
		p.contracts = append(p.contracts, contracts[key])
	}
	addPorts := func(ports []model.BehaviorPort, target map[string]model.BehaviorPort) error {
		for _, port := range ports {
			if !inputName.MatchString(port.Name) || target[port.Name].Name != "" {
				return fmt.Errorf("duplicate or invalid port %q", port.Name)
			}
			if err := p.validType(port); err != nil {
				return fmt.Errorf("port %s: %w", port.Name, err)
			}
			target[port.Name] = port
		}
		return nil
	}
	if err := addPorts(d.Inputs, p.inputs); err != nil {
		return nil, err
	}
	if err := addPorts(d.Outputs, p.outputs); err != nil {
		return nil, err
	}
	for _, variable := range d.Variables {
		port := model.BehaviorPort{Name: variable.Name, Type: variable.Type, RecordRef: variable.RecordRef}
		if err := addPorts([]model.BehaviorPort{port}, p.variables); err != nil {
			return nil, err
		}
		if issues := model.ValidateStructuredTypedValue(variable.Initial, p.contracts); len(issues) > 0 {
			return nil, fmt.Errorf("initial variable %s: %s", variable.Name, issues[0].Message)
		}
		if !samePortValue(port, variable.Initial) {
			return nil, fmt.Errorf("initial variable %s has a different exact type", variable.Name)
		}
	}
	initialContext := map[string]model.TypedValue{}
	for _, variable := range d.Variables {
		initialContext[variable.Name] = variable.Initial
	}
	if issues := model.ValidateWorkflowValues(initialContext, p.contracts, 48, 256<<10); len(issues) > 0 {
		return nil, fmt.Errorf("initial experiment context: %s", issues[0].Message)
	}
	if p.nodes[d.Entry].ID == "" {
		return nil, fmt.Errorf("experiment entry node is missing")
	}
	for _, node := range d.Nodes {
		if err := p.validateNode(node); err != nil {
			return nil, fmt.Errorf("node %s: %w", node.ID, err)
		}
	}
	seen := map[string]bool{}
	pending := []string{d.Entry}
	for len(pending) > 0 {
		id := pending[len(pending)-1]
		pending = pending[:len(pending)-1]
		if seen[id] {
			continue
		}
		seen[id] = true
		n := p.nodes[id]
		if n.Next != "" {
			pending = append(pending, n.Next)
		}
		if n.Branch != nil {
			pending = append(pending, n.Branch.Then, n.Branch.Else)
		}
	}
	if len(seen) != len(d.Nodes) {
		return nil, fmt.Errorf("all experiment nodes must be reachable")
	}
	canEnd := map[string]bool{}
	for _, node := range d.Nodes {
		if node.Kind == "end" {
			canEnd[node.ID] = true
		}
	}
	for i := 0; i < len(d.Nodes); i++ {
		for _, n := range d.Nodes {
			if canEnd[n.Next] || (n.Branch != nil && (canEnd[n.Branch.Then] || canEnd[n.Branch.Else])) {
				canEnd[n.ID] = true
			}
		}
	}
	for _, node := range d.Nodes {
		if !canEnd[node.ID] {
			return nil, fmt.Errorf("node %s has no structural route to an end", node.ID)
		}
	}
	for _, mapping := range d.Timeline {
		if err := p.validateTimeline(mapping); err != nil {
			return nil, err
		}
	}
	return p, nil
}

func (p *prepared) validType(port model.BehaviorPort) error {
	switch port.Type {
	case "boolean", "integer", "string":
		if port.RecordRef != nil {
			return fmt.Errorf("scalar cannot have a record reference")
		}
	case "record", "collection":
		if port.RecordRef == nil {
			return fmt.Errorf("structured type requires exact record identity")
		}
		if _, err := model.ResolveDataRecord(*port.RecordRef, p.contracts); err != nil {
			return err
		}
	default:
		return fmt.Errorf("unknown type %s", port.Type)
	}
	return nil
}

func samePort(a, b model.BehaviorPort) bool {
	return a.Type == b.Type && reflect.DeepEqual(a.RecordRef, b.RecordRef)
}
func samePortValue(a model.BehaviorPort, b model.TypedValue) bool {
	return a.Type == b.Type && reflect.DeepEqual(a.RecordRef, b.RecordRef)
}

func (p *prepared) bindingType(b Binding) (model.BehaviorPort, error) {
	count := 0
	var port model.BehaviorPort
	if b.Input != "" {
		count++
		port = p.inputs[b.Input]
	}
	if b.Variable != "" {
		count++
		port = p.variables[b.Variable]
	}
	if b.Literal != nil {
		count++
		if issues := model.ValidateStructuredTypedValue(*b.Literal, p.contracts); len(issues) > 0 {
			return port, fmt.Errorf("literal: %s", issues[0].Message)
		}
		port = model.BehaviorPort{Type: b.Literal.Type, RecordRef: b.Literal.RecordRef}
	}
	if count != 1 || port.Type == "" {
		return port, fmt.Errorf("binding requires exactly one existing source")
	}
	if b.Field != "" {
		if port.Type != "record" || !inputName.MatchString(b.Field) {
			return port, fmt.Errorf("binding field requires a record")
		}
		record, _ := model.ResolveDataRecord(*port.RecordRef, p.contracts)
		found := false
		for _, field := range record.Fields {
			if field.Name == b.Field {
				port = model.BehaviorPort{Type: field.Type}
				found = true
				break
			}
		}
		if !found {
			return port, fmt.Errorf("record field %s is not declared", b.Field)
		}
	}
	return port, nil
}

func (p *prepared) checkBindings(bindings map[string]Binding, ports []model.BehaviorPort) error {
	if len(bindings) != len(ports) {
		return fmt.Errorf("every declared input/output requires one binding")
	}
	for _, port := range ports {
		b, ok := bindings[port.Name]
		if !ok {
			return fmt.Errorf("missing binding %s", port.Name)
		}
		actual, err := p.bindingType(b)
		if err != nil {
			return fmt.Errorf("binding %s: %w", port.Name, err)
		}
		if !samePort(port, actual) {
			return fmt.Errorf("binding %s has a different exact type", port.Name)
		}
	}
	return nil
}

func rootPackage(bundle model.ComponentBundle) model.ComponentPackage {
	for _, lock := range bundle.Packages {
		if lock.Package.ID == bundle.Root.PackageID && lock.Package.Version == bundle.Root.Version && lock.Digest == bundle.Root.Digest {
			return lock.Package
		}
	}
	return model.ComponentPackage{}
}

func (p *prepared) checkAssignments(assign map[string]string, ports []model.BehaviorPort) error {
	for name, source := range assign {
		target, ok := p.variables[name]
		if !ok {
			return fmt.Errorf("unknown assigned variable %s", name)
		}
		found := false
		for _, port := range ports {
			if port.Name == source && samePort(target, port) {
				found = true
			}
		}
		if !found {
			return fmt.Errorf("assignment %s requires an existing exactly typed output", name)
		}
	}
	return nil
}

func (p *prepared) validateCommand(command Command) error {
	owner, ok := p.owners[command.Owner]
	if !ok {
		return fmt.Errorf("unknown owner %s", command.Owner)
	}
	for _, definition := range owner.Machine.Machine.Commands {
		if definition.Name == command.Command {
			if err := p.checkBindings(command.Inputs, definition.Inputs); err != nil {
				return err
			}
			if err := p.checkAssignments(command.Assign, definition.Outputs); err != nil {
				return err
			}
			if command.RequireCompleteOutput != "" {
				found := false
				for _, port := range definition.Outputs {
					if port.Name == command.RequireCompleteOutput && port.Type == "boolean" {
						found = true
					}
				}
				if !found {
					return fmt.Errorf("required completion output must be a declared Boolean")
				}
			}
			return nil
		}
	}
	return fmt.Errorf("unknown state command %s", command.Command)
}

func (p *prepared) validateNode(n Node) error {
	bodyCount := 0
	for _, present := range []bool{n.Call != nil, n.ForEach != nil, n.Owner != nil, n.Command != nil, n.Repeat != nil, n.Outputs != nil} {
		if present {
			bodyCount++
		}
	}
	if bodyCount != 1 {
		return fmt.Errorf("a node requires exactly one matching body")
	}
	if n.Kind == "end" {
		if n.Outputs == nil || n.Next != "" || n.Branch != nil {
			return fmt.Errorf("end requires outputs and no outgoing route")
		}
		return p.checkBindings(n.Outputs, p.lock.Definition.Outputs)
	}
	if (n.Next == "") == (n.Branch == nil) {
		return fmt.Errorf("non-end node requires exactly one next or branch")
	}
	if n.Next != "" && p.nodes[n.Next].ID == "" {
		return fmt.Errorf("missing next node")
	}
	if n.Branch != nil {
		if p.variables[n.Branch.Variable].Type != "boolean" || p.nodes[n.Branch.Then].ID == "" || p.nodes[n.Branch.Else].ID == "" {
			return fmt.Errorf("branch requires a Boolean variable and two existing nodes")
		}
	}
	switch n.Kind {
	case "call":
		if n.Call == nil {
			return fmt.Errorf("call body required")
		}
		root := rootPackage(n.Call.Bundle)
		if err := p.checkBindings(n.Call.Inputs, root.Behavior.Inputs); err != nil {
			return err
		}
		return p.checkAssignments(n.Call.Assign, root.Behavior.Outputs)
	case "foreach":
		if n.ForEach == nil {
			return fmt.Errorf("foreach body required")
		}
		f := n.ForEach
		if f.Values.Variable != "" {
			if _, ok := f.Collect[f.Values.Variable]; ok {
				return fmt.Errorf("foreach cannot overwrite its traversed collection")
			}
			if _, ok := f.Call.Assign[f.Values.Variable]; ok {
				return fmt.Errorf("foreach cannot assign its traversed collection")
			}
		}
		root := rootPackage(f.Call.Bundle)
		values, err := p.bindingType(f.Values)
		if err != nil || values.Type != "collection" {
			return fmt.Errorf("foreach values must be a bound record collection")
		}
		inputs := []model.BehaviorPort{}
		found := false
		for _, port := range root.Behavior.Inputs {
			if port.Name == f.ItemInput {
				found = port.Type == "record" && reflect.DeepEqual(port.RecordRef, values.RecordRef)
			} else {
				inputs = append(inputs, port)
			}
		}
		if !found {
			return fmt.Errorf("foreach item input has a different record identity")
		}
		if err := p.checkBindings(f.Call.Inputs, inputs); err != nil {
			return err
		}
		if err := p.checkAssignments(f.Call.Assign, root.Behavior.Outputs); err != nil {
			return err
		}
		for variable, output := range f.Collect {
			target := p.variables[variable]
			found := false
			for _, port := range root.Behavior.Outputs {
				if port.Name == output && port.Type == "record" && target.Type == "collection" && reflect.DeepEqual(port.RecordRef, target.RecordRef) {
					found = true
				}
			}
			if !found {
				return fmt.Errorf("collected output %s must match its collection variable exactly", output)
			}
			if _, overlap := f.Call.Assign[variable]; overlap {
				return fmt.Errorf("collected variable cannot also be assigned")
			}
		}
		if len(f.Collect) == 0 {
			return fmt.Errorf("foreach requires at least one collected record output")
		}
		return nil
	case "owner":
		if n.Owner == nil {
			return fmt.Errorf("owner body required")
		}
		for name, binding := range n.Owner.Initial {
			found := false
			for _, slot := range n.Owner.Machine.Machine.State {
				if slot.Name == name {
					actual, err := p.bindingType(binding)
					if err != nil || !samePort(actual, model.BehaviorPort{Type: slot.Type, RecordRef: slot.RecordRef}) {
						return fmt.Errorf("owner initial binding %s differs from its slot type", name)
					}
					found = true
				}
			}
			if !found {
				return fmt.Errorf("unknown initial slot %s", name)
			}
		}
		return nil
	case "command":
		if n.Command == nil {
			return fmt.Errorf("command body required")
		}
		return p.validateCommand(*n.Command)
	case "repeat":
		if n.Repeat == nil {
			return fmt.Errorf("repeat body required")
		}
		r := n.Repeat
		if r.MaxCommands < 1 || r.MaxCommands > 10_000_000 || p.variables[r.Until].Type != "boolean" {
			return fmt.Errorf("repeat requires Boolean stop variable and finite1..10000000 command bound")
		}
		return p.validateCommand(r.Command)
	default:
		return fmt.Errorf("unknown node kind %s", n.Kind)
	}
}

func (p *prepared) validateTimeline(m TimelineMapping) error {
	owner, ok := p.owners[m.Owner]
	if !ok {
		return fmt.Errorf("timeline refers to an unknown owner")
	}
	if len(m.IdentityFields) < 1 || len(m.IdentityFields) > 4 {
		return fmt.Errorf("timeline requires1–4 identity fields")
	}
	clock := false
	for _, slot := range owner.Machine.Machine.State {
		if slot.Name == m.ClockSlot && slot.Type == "integer" {
			clock = true
		}
	}
	if !clock {
		return fmt.Errorf("timeline clock must name an integer owner slot")
	}
	var source *model.ComponentPackage
	for _, command := range owner.Machine.Machine.Commands {
		for _, lock := range command.Decision.Packages {
			if lock.Package.ID == m.Component.PackageID && lock.Package.Version == m.Component.Version && lock.Digest == m.Component.Digest {
				v := lock.Package
				source = &v
			}
		}
	}
	if source == nil {
		return fmt.Errorf("timeline execution component does not match an exact owner dependency")
	}
	inputs := map[string]model.BehaviorPort{}
	for _, port := range source.Behavior.Inputs {
		inputs[port.Name] = port
	}
	item := inputs[m.ItemInput]
	if item.Type != "record" {
		return fmt.Errorf("timeline item must be a record input")
	}
	lane := inputs[m.LaneInput]
	if lane.Type != "string" && lane.Type != "integer" {
		return fmt.Errorf("timeline resource must be a scalar input")
	}
	found := false
	for _, port := range source.Behavior.Outputs {
		if port.Name == m.ActivityOutput && port.Type == "boolean" {
			found = true
		}
	}
	if !found {
		return fmt.Errorf("timeline activity must be a Boolean output")
	}
	for _, name := range []string{m.StartInput, m.DurationInput} {
		if name != "" && inputs[name].Type != "integer" {
			return fmt.Errorf("timeline timestamps must be integer inputs")
		}
	}
	if m.Duration < 0 || m.Duration > model.MaxBehaviorInteger {
		return fmt.Errorf("invalid timeline duration")
	}
	record, _ := model.ResolveDataRecord(*item.RecordRef, p.contracts)
	fields := map[string]string{}
	for _, field := range record.Fields {
		fields[field.Name] = field.Type
	}
	for _, name := range m.IdentityFields {
		if fields[name] == "" {
			return fmt.Errorf("timeline identity field is missing")
		}
	}
	for _, name := range []string{m.ReleaseField, m.DeadlineField} {
		if name != "" && fields[name] != "integer" {
			return fmt.Errorf("timeline marker time must be integer")
		}
	}
	if m.ItemSlot != "" {
		found := false
		for _, slot := range owner.Machine.Machine.State {
			if slot.Name == m.ItemSlot && (slot.Type == "record" || slot.Type == "collection") && reflect.DeepEqual(slot.RecordRef, item.RecordRef) {
				found = true
			}
		}
		if !found {
			return fmt.Errorf("timeline owned items have a different exact record identity")
		}
	}
	if m.FlagSlot != "" {
		if _, err := statePathType(owner.Machine, m.FlagSlot, "boolean", p.contracts); err != nil {
			return err
		}
	}
	return nil
}
