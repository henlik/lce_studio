package experiment

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"sort"
	"strings"
	"time"

	"software-studio/internal/behavior"
	"software-studio/internal/model"
	"software-studio/internal/state"
)

var ErrExecutionLimit = errors.New("experiment execution limit exceeded")

type ReceiptReader func(context.Context, string, string, string) (state.Receipt, bool, error)

// Runner freezes and validates the model once. It can execute independent cases
// concurrently; checkpoints, typed values and journals remain case-local.
type Runner struct{ prepared *prepared }

func NewRunner(ctx context.Context, lock DefinitionLock) (*Runner, error) {
	frozen := cloneInput(lock)
	p, err := prepareDefinition(ctx, frozen)
	if err != nil {
		return nil, err
	}
	return &Runner{prepared: p}, nil
}

func NormalizeLimits(l Limits) (Limits, error) { return normalizedLimits(l) }

func ChunkDigest(chunk Chunk) string { chunk.Digest = ""; return hashJSON(chunk) }

func normalizedLimits(l Limits) (Limits, error) {
	d := DefaultLimits()
	if l.MaxTransitions == 0 {
		l.MaxTransitions = d.MaxTransitions
	}
	if l.ChunkTransitions == 0 {
		l.ChunkTransitions = d.ChunkTransitions
	}
	if l.MaxOperations == 0 {
		l.MaxOperations = d.MaxOperations
	}
	if l.MaxInvocations == 0 {
		l.MaxInvocations = d.MaxInvocations
	}
	if l.MaxEvidenceBytes == 0 {
		l.MaxEvidenceBytes = d.MaxEvidenceBytes
	}
	if l.MaxTransitions < 1 || l.MaxTransitions > 10_000_000 || l.ChunkTransitions < 1 || l.ChunkTransitions > 64 || l.MaxOperations < 1 || l.MaxOperations > 10_000_000_000_000 || l.MaxInvocations < 1 || l.MaxInvocations > 10_000_000_000_000 || l.MaxEvidenceBytes < 4096 || l.MaxEvidenceBytes > 8<<30 {
		return l, fmt.Errorf("invalid explicit experiment limits")
	}
	return l, nil
}

func validateRequest(p *prepared, request RunRequest) error {
	if len(request.Name) > 200 {
		return fmt.Errorf("run name is too long")
	}
	if _, err := normalizedLimits(request.Limits); err != nil {
		return err
	}
	if len(request.Inputs) != len(p.inputs) {
		return fmt.Errorf("every experiment input must be supplied")
	}
	if issues := model.ValidateWorkflowValues(request.Inputs, p.contracts, 16, 256<<10); len(issues) > 0 {
		return fmt.Errorf("input %s: %s", issues[0].Path, issues[0].Message)
	}
	for name, port := range p.inputs {
		if value, ok := request.Inputs[name]; !ok || !samePortValue(port, value) {
			return fmt.Errorf("input %s has a different exact type", name)
		}
	}
	if request.Expected != nil {
		for name, value := range request.Expected.Outputs {
			port, ok := p.outputs[name]
			if !ok || !samePortValue(port, value) {
				return fmt.Errorf("expected output %s has a different exact type", name)
			}
			if issues := model.ValidateStructuredTypedValue(value, p.contracts); len(issues) > 0 {
				return fmt.Errorf("expected output %s: %s", name, issues[0].Message)
			}
		}
		for name, values := range request.Expected.AnyOf {
			port, ok := p.outputs[name]
			if !ok || len(values) < 1 || len(values) > 16 {
				return fmt.Errorf("expected alternatives for %s are invalid", name)
			}
			if _, overlap := request.Expected.Outputs[name]; overlap {
				return fmt.Errorf("expected %s cannot have both exact and alternative values", name)
			}
			for _, value := range values {
				if !samePortValue(port, value) {
					return fmt.Errorf("expected alternatives for %s differ in type", name)
				}
				if issues := model.ValidateStructuredTypedValue(value, p.contracts); len(issues) > 0 {
					return fmt.Errorf("invalid expected alternative %s", name)
				}
			}
		}
	}
	return nil
}

func Start(ctx context.Context, request RunRequest) (Checkpoint, error) {
	p, err := prepareDefinition(ctx, request.Definition)
	if err != nil {
		return Checkpoint{}, err
	}
	if err := validateRequest(p, request); err != nil {
		return Checkpoint{}, err
	}
	return startPrepared(p, request), nil
}

func (r *Runner) Start(ctx context.Context, request RunRequest) (Checkpoint, error) {
	if err := ctx.Err(); err != nil {
		return Checkpoint{}, err
	}
	if request.Definition.Digest != r.prepared.lock.Digest {
		return Checkpoint{}, fmt.Errorf("case refers to a different pinned experiment")
	}
	if err := validateRequest(r.prepared, request); err != nil {
		return Checkpoint{}, err
	}
	return startPrepared(r.prepared, request), nil
}

func startPrepared(p *prepared, request RunRequest) Checkpoint {
	cp := Checkpoint{DefinitionDigest: request.Definition.Digest, InputDigest: hashJSON(request.Inputs), Status: "running", NodeID: p.lock.Definition.Entry, Variables: map[string]model.TypedValue{}, Owners: map[string]OwnerCheckpoint{}, Cursors: map[string]int{}, Iterations: map[string]int{}, Outputs: map[string]model.TypedValue{}, Issues: []model.ValidationIssue{}}
	for _, variable := range p.lock.Definition.Variables {
		cp.Variables[variable.Name] = cloneInput(variable.Initial)
	}
	return cp
}

func (p *prepared) validateCheckpoint(request RunRequest, cp Checkpoint) error {
	limits, _ := normalizedLimits(request.Limits)
	if cp.DefinitionDigest != request.Definition.Digest || cp.InputDigest != hashJSON(request.Inputs) || cp.Sequence < 0 || cp.Sequence > limits.MaxTransitions || cp.Operations < 0 || cp.Invocations < 0 || cp.EvidenceBytes < 0 || cp.Operations > limits.MaxOperations || cp.Invocations > limits.MaxInvocations || cp.EvidenceBytes > limits.MaxEvidenceBytes {
		return fmt.Errorf("checkpoint provenance or counters are invalid")
	}
	if p.nodes[cp.NodeID].ID == "" {
		return fmt.Errorf("checkpoint current node is missing")
	}
	if cp.Status == "running" && (cp.Verified || cp.Passed || len(cp.Outputs) > 0 || len(cp.Issues) > 0) {
		return fmt.Errorf("a running checkpoint cannot retain a terminal verdict")
	}
	if cp.Passed && !cp.Verified {
		return fmt.Errorf("unverified checkpoint cannot be marked passed")
	}
	if len(cp.Variables) != len(p.variables) || len(cp.Owners) > len(p.owners) || len(cp.Cursors) > len(p.nodes) || len(cp.Iterations) > len(p.nodes) {
		return fmt.Errorf("invalid checkpoint context shape")
	}
	if issues := model.ValidateWorkflowValues(cp.Variables, p.contracts, 48, 256<<10); len(issues) > 0 {
		return fmt.Errorf("checkpoint variables: %s", issues[0].Message)
	}
	for name, port := range p.variables {
		if value, ok := cp.Variables[name]; !ok || !samePortValue(port, value) {
			return fmt.Errorf("checkpoint variable %s differs from its declared type", name)
		}
	}
	for id, cursor := range cp.Cursors {
		node := p.nodes[id]
		if node.Kind != "foreach" || id != cp.NodeID || cursor < 0 || cursor > 128 {
			return fmt.Errorf("invalid foreach cursor")
		}
		values := p.resolve(node.ForEach.Values, request.Inputs, cp.Variables)
		if values.Collection == nil || cursor > len(*values.Collection) {
			return fmt.Errorf("foreach cursor exceeds its immutable input")
		}
		for variable := range node.ForEach.Collect {
			value := cp.Variables[variable]
			if value.Collection == nil || len(*value.Collection) != cursor {
				return fmt.Errorf("foreach collected values do not match its cursor")
			}
		}
	}
	for id, count := range cp.Iterations {
		if node := p.nodes[id]; node.Kind != "repeat" || id != cp.NodeID || count < 0 || count > node.Repeat.MaxCommands {
			return fmt.Errorf("invalid repeat counter")
		}
	}
	for id, owner := range cp.Owners {
		declaration, ok := p.owners[id]
		if !ok || p.nodes[owner.NodeID].Kind != "owner" || p.nodes[owner.NodeID].Owner.ID != id || owner.State.MachineHash != declaration.Machine.Digest || len(owner.State.Instances) != 1 || owner.State.Instances[0].ID != id {
			return fmt.Errorf("owner checkpoint does not match its declared single instance")
		}
		instance := owner.State.Instances[0]
		for _, values := range []map[string]model.TypedValue{instance.Initial, instance.State} {
			if len(values) != len(declaration.Machine.Machine.State) {
				return fmt.Errorf("owner checkpoint slot map is incomplete")
			}
			if issues := model.ValidateStateValues(values, p.contracts); len(issues) > 0 {
				return fmt.Errorf("owner checkpoint values: %s", issues[0].Message)
			}
		}
	}
	return nil
}

func (p *prepared) resolve(binding Binding, inputs, variables map[string]model.TypedValue) model.TypedValue {
	var value model.TypedValue
	switch {
	case binding.Literal != nil:
		value = *binding.Literal
	case binding.Input != "":
		value = inputs[binding.Input]
	default:
		value = variables[binding.Variable]
	}
	if binding.Field != "" {
		value = value.Record[binding.Field]
	}
	return value
}

func (p *prepared) resolveMap(bindings map[string]Binding, inputs, variables map[string]model.TypedValue) map[string]model.TypedValue {
	values := map[string]model.TypedValue{}
	for name, binding := range bindings {
		values[name] = p.resolve(binding, inputs, variables)
	}
	return values
}

func assignValues(variables map[string]model.TypedValue, assign map[string]string, outputs map[string]model.TypedValue) map[string]model.TypedValue {
	changes := map[string]model.TypedValue{}
	for variable, output := range assign {
		value := cloneInput(outputs[output])
		variables[variable] = value
		changes[variable] = value
	}
	return changes
}

func next(n Node, variables map[string]model.TypedValue) string {
	if n.Branch == nil {
		return n.Next
	}
	if *variables[n.Branch.Variable].Boolean {
		return n.Branch.Then
	}
	return n.Branch.Else
}

// Advance executes one bounded chunk using exact pinned models. A caller must
// atomically persist the resulting checkpoint, evidence and journals. Errors
// return no partial chunk, so retry begins from the preceding committed state.
func Advance(ctx context.Context, request RunRequest, checkpoint Checkpoint, index int, previousDigest string, lookup ReceiptReader) (Checkpoint, Chunk, error) {
	p, err := prepareDefinition(ctx, request.Definition)
	if err != nil {
		return Checkpoint{}, Chunk{}, err
	}
	return advancePrepared(ctx, p, request, checkpoint, index, previousDigest, lookup)
}

func (r *Runner) Advance(ctx context.Context, request RunRequest, checkpoint Checkpoint, index int, previousDigest string, lookup ReceiptReader) (Checkpoint, Chunk, error) {
	if request.Definition.Digest != r.prepared.lock.Digest {
		return Checkpoint{}, Chunk{}, fmt.Errorf("case refers to a different pinned experiment")
	}
	return advancePrepared(ctx, r.prepared, request, checkpoint, index, previousDigest, lookup)
}

func advancePrepared(ctx context.Context, p *prepared, request RunRequest, checkpoint Checkpoint, index int, previousDigest string, lookup ReceiptReader) (Checkpoint, Chunk, error) {
	if err := validateRequest(p, request); err != nil {
		return Checkpoint{}, Chunk{}, err
	}
	if err := p.validateCheckpoint(request, checkpoint); err != nil {
		return Checkpoint{}, Chunk{}, err
	}
	if index < 0 || (index == 0 && previousDigest != "") || (index > 0 && !digestName.MatchString(previousDigest)) {
		return Checkpoint{}, Chunk{}, fmt.Errorf("invalid chunk chain")
	}
	if checkpoint.Status != "running" {
		return Checkpoint{}, Chunk{}, fmt.Errorf("only a running experiment can advance")
	}
	cp := cloneInput(checkpoint)
	limits, _ := normalizedLimits(request.Limits)
	chunk := Chunk{Index: index, StartSequence: cp.Sequence, Steps: []Step{}, Receipts: []JournalReceipt{}, Effects: []JournalEffect{}, PreviousDigest: previousDigest, Before: cloneInput(cp)}
	sessions := map[string]*state.StreamSession{}
	for id, owner := range cp.Owners {
		_, ok := p.owners[id]
		if !ok || p.nodes[owner.NodeID].Owner == nil || p.nodes[owner.NodeID].Owner.ID != id {
			return Checkpoint{}, Chunk{}, fmt.Errorf("checkpoint owner identity is invalid")
		}
		ownerID := id
		reader := state.ReceiptLookup(func(ctx context.Context, instance, command string) (state.Receipt, bool, error) {
			if lookup == nil {
				return state.Receipt{}, false, fmt.Errorf("committed owner requires journal lookup")
			}
			return lookup(ctx, ownerID, instance, command)
		})
		session, err := p.streams[id].Restore(ctx, owner.State, reader)
		if err != nil {
			return Checkpoint{}, Chunk{}, err
		}
		sessions[id] = session
	}
	started := time.Now()
	for len(chunk.Steps) < limits.ChunkTransitions && cp.Status == "running" {
		if err := ctx.Err(); err != nil {
			return Checkpoint{}, Chunk{}, err
		}
		if len(chunk.Steps) > 0 && time.Since(started) > 2*time.Second {
			break
		}
		if cp.Sequence >= limits.MaxTransitions {
			cp.Status, cp.Message = "resource_limit", "Maximum experiment transitions reached; no scheduling verdict was inferred."
			break
		}
		n := p.nodes[cp.NodeID]
		step := Step{Sequence: cp.Sequence, NodeID: n.ID, Name: n.Name, Kind: n.Kind, Status: "completed", Assignments: map[string]model.TypedValue{}, Activities: []Activity{}}
		var command *Command
		if n.Command != nil {
			command = n.Command
		}
		if n.Repeat != nil {
			command = &n.Repeat.Command
		}
		if command != nil {
			session := sessions[command.Owner]
			if session == nil {
				return Checkpoint{}, Chunk{}, fmt.Errorf("owner %s has not been initialized", command.Owner)
			}
			if n.Repeat != nil && *cp.Variables[n.Repeat.Until].Boolean {
				delete(cp.Iterations, n.ID)
				cp.NodeID = next(n, cp.Variables)
				step.Status = "stop_condition"
				chunk.Steps = append(chunk.Steps, step)
				cp.Sequence++
				continue
			}
			if n.Repeat != nil && cp.Iterations[n.ID] >= n.Repeat.MaxCommands {
				cp.Status, cp.Message = "resource_limit", "The declared repeat bound was exhausted without its stop condition."
				break
			}
			if !session.CanApply(command.Command) {
				if len(chunk.Steps) > 0 {
					break
				}
				cp.Status, cp.Message = "resource_limit", "A State command cannot fit its chunk work budget."
				break
			}
		}
		operationBound, invocationBound := int64(0), int64(0)
		if n.Call != nil {
			root := rootPackage(n.Call.Bundle)
			l := model.BehaviorEvaluationLimits(root.EvaluationProfile)
			operationBound, invocationBound = int64(l.Operations), int64(l.Invocations)
		}
		if n.ForEach != nil {
			root := rootPackage(n.ForEach.Call.Bundle)
			l := model.BehaviorEvaluationLimits(root.EvaluationProfile)
			operationBound, invocationBound = int64(l.Operations), int64(l.Invocations)
			values := p.resolve(n.ForEach.Values, request.Inputs, cp.Variables)
			if cp.Cursors[n.ID] >= len(*values.Collection) {
				operationBound, invocationBound = 0, 0
			}
		}
		if command != nil {
			owner := p.owners[command.Owner]
			for _, c := range owner.Machine.Machine.Commands {
				if c.Name == command.Command {
					l := model.BehaviorEvaluationLimits(rootPackage(c.Decision).EvaluationProfile)
					operationBound, invocationBound = int64(l.Operations), int64(l.Invocations)
				}
			}
		}
		if cp.Operations+operationBound > limits.MaxOperations || cp.Invocations+invocationBound > limits.MaxInvocations {
			cp.Status, cp.Message = "resource_limit", "The remaining work allowance cannot admit the next complete decision."
			break
		}
		switch n.Kind {
		case "call":
			result, err := p.compiled[n.ID].Evaluate(ctx, p.resolveMap(n.Call.Inputs, request.Inputs, cp.Variables))
			if err != nil {
				return Checkpoint{}, Chunk{}, err
			}
			cp.Operations += int64(result.Operations)
			cp.Invocations += int64(result.Invocations)
			step.Assignments = assignValues(cp.Variables, n.Call.Assign, result.Outputs)
			result.Events = []behavior.Event{}
			step.Decision = &result
			cp.NodeID = next(n, cp.Variables)
		case "foreach":
			f := n.ForEach
			values := p.resolve(f.Values, request.Inputs, cp.Variables)
			cursor, existing := cp.Cursors[n.ID]
			if !existing {
				for variable := range f.Collect {
					port := p.variables[variable]
					empty := []model.TypedValue{}
					cp.Variables[variable] = model.TypedValue{Type: "collection", RecordRef: port.RecordRef, Collection: &empty}
					step.Assignments[variable] = cp.Variables[variable]
				}
				cp.Cursors[n.ID] = 0
			}
			if cursor >= len(*values.Collection) {
				delete(cp.Cursors, n.ID)
				cp.NodeID = next(n, cp.Variables)
				step.Status = "collection_completed"
			} else {
				inputs := p.resolveMap(f.Call.Inputs, request.Inputs, cp.Variables)
				inputs[f.ItemInput] = (*values.Collection)[cursor]
				result, err := p.compiled[n.ID].Evaluate(ctx, inputs)
				if err != nil {
					return Checkpoint{}, Chunk{}, err
				}
				cp.Operations += int64(result.Operations)
				cp.Invocations += int64(result.Invocations)
				step.Assignments = assignValues(cp.Variables, f.Call.Assign, result.Outputs)
				for variable, output := range f.Collect {
					collection := cp.Variables[variable]
					records := append(append([]model.TypedValue{}, (*collection.Collection)...), cloneInput(result.Outputs[output]))
					collection.Collection = &records
					cp.Variables[variable] = collection
					step.Assignments[variable] = collection
				}
				cp.Cursors[n.ID] = cursor + 1
				result.Events = []behavior.Event{}
				step.Decision = &result
			}
		case "owner":
			o := n.Owner
			if _, exists := cp.Owners[o.ID]; exists {
				return Checkpoint{}, Chunk{}, fmt.Errorf("owner %s is already initialized", o.ID)
			}
			initial := p.resolveMap(o.Initial, request.Inputs, cp.Variables)
			stateCheckpoint, err := p.streams[o.ID].Start(ctx, []model.StateInstance{{ID: o.ID, Name: o.ID, Initial: initial}})
			if err != nil {
				return Checkpoint{}, Chunk{}, err
			}
			session, err := p.streams[o.ID].Restore(ctx, stateCheckpoint, nil)
			if err != nil {
				return Checkpoint{}, Chunk{}, err
			}
			sessions[o.ID] = session
			cp.Owners[o.ID] = OwnerCheckpoint{NodeID: n.ID, State: stateCheckpoint}
			step.Owner = o.ID
			cp.NodeID = next(n, cp.Variables)
		case "command", "repeat":
			session := sessions[command.Owner]
			revision, err := session.Revision(command.Owner)
			if err != nil {
				return Checkpoint{}, Chunk{}, err
			}
			beforeOps, beforeCalls := session.Work()
			stateStep, err := session.Apply(ctx, model.StateStep{Kind: "command", InstanceID: command.Owner, CommandID: fmt.Sprintf("step%d", cp.Sequence), Command: command.Command, ExpectedRevision: &revision, Inputs: p.resolveMap(command.Inputs, request.Inputs, cp.Variables)})
			if err != nil {
				return Checkpoint{}, Chunk{}, err
			}
			afterOps, afterCalls := session.Work()
			cp.Operations += int64(afterOps - beforeOps)
			cp.Invocations += int64(afterCalls - beforeCalls)
			step.Owner = command.Owner
			step.Status = stateStep.Status
			if stateStep.Receipt == nil || (stateStep.Status != "committed" && stateStep.Status != "denied" && stateStep.Status != "replayed") {
				cp.Status, cp.Message = "failed", stateStep.Message
			} else {
				step.Assignments = assignValues(cp.Variables, command.Assign, stateStep.Receipt.Outputs)
				if stateStep.Status == "committed" || stateStep.Status == "denied" {
					chunk.Receipts = append(chunk.Receipts, JournalReceipt{Owner: command.Owner, InstanceID: stateStep.InstanceID, Receipt: *stateStep.Receipt})
				}
				if command.RequireCompleteOutput != "" {
					complete := stateStep.Receipt.Outputs[command.RequireCompleteOutput]
					if complete.Boolean == nil || !*complete.Boolean {
						cp.Status, cp.Message = "inconclusive", "The model reported incomplete execution; no successful verdict was inferred."
					}
				}
			}
			step.Activities = extractActivities(p, command.Owner, cp.Sequence, stateStep)
			compactStateStep(&stateStep)
			step.State = &stateStep
			if n.Kind == "command" {
				cp.NodeID = next(n, cp.Variables)
			} else {
				cp.Iterations[n.ID]++
				if *cp.Variables[n.Repeat.Until].Boolean {
					delete(cp.Iterations, n.ID)
					cp.NodeID = next(n, cp.Variables)
				}
			}
		case "end":
			cp.Outputs = cloneInput(p.resolveMap(n.Outputs, request.Inputs, cp.Variables))
			cp.Status = "completed"
			cp.Message = "Experiment completed. Model outputs retain the domain verdict."
			evaluateExpectations(&cp, request.Expected)
		default:
			return Checkpoint{}, Chunk{}, fmt.Errorf("unknown prepared node")
		}
		if issues := model.ValidateWorkflowValues(cp.Variables, p.contracts, 48, 256<<10); len(issues) > 0 {
			return Checkpoint{}, Chunk{}, fmt.Errorf("%w: variable context %s", ErrExecutionLimit, issues[0].Message)
		}
		chunk.Steps = append(chunk.Steps, cloneInput(step))
		cp.Sequence++
	}
	ownerIDs := make([]string, 0, len(sessions))
	for id := range sessions {
		ownerIDs = append(ownerIDs, id)
	}
	sort.Strings(ownerIDs)
	for _, ownerID := range ownerIDs {
		session := sessions[ownerID]
		stateCheckpoint, err := session.Checkpoint(ctx)
		if err != nil {
			return Checkpoint{}, Chunk{}, err
		}
		owner := cp.Owners[ownerID]
		owner.State = stateCheckpoint
		cp.Owners[ownerID] = owner
		for _, effect := range session.NewEffects() {
			chunk.Effects = append(chunk.Effects, JournalEffect{Owner: ownerID, Effect: effect})
		}
	}
	chunk.EndSequence = cp.Sequence
	chunk.After = cloneInput(cp)
	// Evidence includes its own bounded checkpoint metadata. Iterate only to
	// stabilize the decimal byte-counter width, then seal the immutable chunk.
	for i := 0; i < 4; i++ {
		chunk.Digest = strings.Repeat("0", 64)
		encoded, err := json.Marshal(chunk)
		if err != nil {
			return Checkpoint{}, Chunk{}, err
		}
		total := checkpoint.EvidenceBytes + int64(len(encoded))
		if total > limits.MaxEvidenceBytes {
			return Checkpoint{}, Chunk{}, fmt.Errorf("%w: evidence byte allowance exhausted", ErrExecutionLimit)
		}
		if total == cp.EvidenceBytes {
			break
		}
		cp.EvidenceBytes = total
		chunk.After = cloneInput(cp)
	}
	chunk.Digest = ChunkDigest(chunk)
	return cp, chunk, nil
}

func evaluateExpectations(cp *Checkpoint, expected *Expected) {
	cp.Verified = expected != nil && (len(expected.Outputs)+len(expected.AnyOf) > 0)
	cp.Passed = cp.Verified
	cp.Issues = []model.ValidationIssue{}
	if !cp.Verified {
		return
	}
	keys := make([]string, 0, len(expected.Outputs))
	for name := range expected.Outputs {
		keys = append(keys, name)
	}
	sort.Strings(keys)
	for _, name := range keys {
		value := expected.Outputs[name]
		if !reflect.DeepEqual(cp.Outputs[name], value) {
			cp.Passed = false
			cp.Issues = append(cp.Issues, model.ValidationIssue{Path: "outputs." + name, Message: "Recorded output differs from the independent expectation."})
		}
	}
	keys = keys[:0]
	for name := range expected.AnyOf {
		keys = append(keys, name)
	}
	sort.Strings(keys)
	for _, name := range keys {
		values := expected.AnyOf[name]
		matched := false
		for _, value := range values {
			if reflect.DeepEqual(cp.Outputs[name], value) {
				matched = true
			}
		}
		if !matched {
			cp.Passed = false
			cp.Issues = append(cp.Issues, model.ValidationIssue{Path: "outputs." + name, Message: "Recorded output matches none of the independent alternatives."})
		}
	}
}

func compactStateStep(step *state.StepResult) {
	before, after := map[string]model.TypedValue{}, map[string]model.TypedValue{}
	for name, value := range step.After {
		if !reflect.DeepEqual(value, step.Before[name]) {
			before[name] = step.Before[name]
			after[name] = value
		}
	}
	step.Before, step.After = before, after
	if step.Decision != nil {
		copy := *step.Decision
		copy.Events = []behavior.Event{}
		step.Decision = &copy
	}
}

func statePathType(lock model.StateMachineLock, path, want string, contracts []model.DataContractLock) (model.BehaviorPort, error) {
	parts := strings.Split(path, ".")
	if len(parts) > 2 || len(parts) < 1 {
		return model.BehaviorPort{}, fmt.Errorf("invalid owner field path")
	}
	for _, slot := range lock.Machine.State {
		if slot.Name == parts[0] {
			port := model.BehaviorPort{Type: slot.Type, RecordRef: slot.RecordRef}
			if len(parts) == 2 {
				if slot.Type != "record" {
					break
				}
				record, err := model.ResolveDataRecord(*slot.RecordRef, contracts)
				if err != nil {
					return port, err
				}
				found := false
				for _, field := range record.Fields {
					if field.Name == parts[1] {
						port = model.BehaviorPort{Type: field.Type}
						found = true
					}
				}
				if !found {
					break
				}
			}
			if port.Type == want {
				return port, nil
			}
		}
	}
	return model.BehaviorPort{}, fmt.Errorf("owner field %s must be %s", path, want)
}
