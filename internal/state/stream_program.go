package state

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"software-studio/internal/behavior"
	"software-studio/internal/model"
)

// StreamProgram owns one exact validated State machine. Its compiled graphs
// and metadata are immutable and may be shared by independent concurrent
// sessions. Mutable owned values, journals and budgets are always case-local.
type StreamProgram struct {
	lock      model.StateMachineLock
	contracts []model.DataContractLock
	commands  map[string]model.StateCommand
	work      map[string]work
	compiled  map[string]*behavior.Compiled
	slots     map[string]model.StateSlot
	limits    EvaluationLimits
}

func CompileStream(ctx context.Context, lock model.StateMachineLock) (*StreamProgram, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if issues := model.ValidateStateMachineLock(lock); len(issues) != 0 {
		return nil, fmt.Errorf("invalid stream machine at %s: %s", issues[0].Path, issues[0].Message)
	}
	// Bounds and exact pins are checked before the one-time ownership copy.
	encoded, err := json.Marshal(lock)
	if err != nil {
		return nil, err
	}
	var frozen model.StateMachineLock
	if err = json.Unmarshal(encoded, &frozen); err != nil {
		return nil, err
	}
	contracts, issues := model.StateMachineDataContracts(frozen.Machine)
	if len(issues) != 0 {
		return nil, fmt.Errorf("invalid stream data union: %s", issues[0].Message)
	}
	p := &StreamProgram{lock: frozen, contracts: contracts, commands: map[string]model.StateCommand{}, work: map[string]work{}, compiled: map[string]*behavior.Compiled{}, slots: map[string]model.StateSlot{}, limits: LimitsForProfile(frozen.Machine.EvaluationProfile)}
	for _, slot := range frozen.Machine.State {
		p.slots[slot.Name] = slot
	}
	for _, command := range frozen.Machine.Commands {
		if err = ctx.Err(); err != nil {
			return nil, err
		}
		compiled, e := behavior.Compile(ctx, command.Decision)
		if e != nil {
			return nil, e
		}
		p.commands[command.Name], p.compiled[command.Name], p.work[command.Name] = command, compiled, expandedWorkForLimits(command.Decision, p.limits)
	}
	if err = ctx.Err(); err != nil {
		return nil, err
	}
	return p, nil
}

func (p *StreamProgram) validateValues(label string, values map[string]model.TypedValue, complete bool) error {
	if issues := model.ValidateStateValues(values, p.contracts); len(issues) != 0 {
		return fmt.Errorf("%w: %s at %s: %s", ErrLimit, label, issues[0].Path, issues[0].Message)
	}
	if complete && len(values) != len(p.slots) {
		return fmt.Errorf("%s must contain every owned slot", label)
	}
	for name, value := range values {
		slot, ok := p.slots[name]
		if !ok || value.Type != slot.Type || !sameStreamRef(value.RecordRef, slot.RecordRef) {
			return fmt.Errorf("%s slot %s has a different exact type", label, name)
		}
	}
	return nil
}
func validateStreamInstanceName(id, name string) error {
	if !streamName.MatchString(id) || len(name) > 200 || strings.TrimSpace(name) == "" {
		return fmt.Errorf("stream instance requires a unique local ID and nonblank name of at most 200 bytes")
	}
	if issues := model.ValidateTypedValue(model.TypedValue{Type: "string", String: &name}); len(issues) != 0 {
		return fmt.Errorf("invalid stream instance name")
	}
	return nil
}
func boundedStreamBaselines(instances []model.StateInstance) error {
	// This is the existing finite-session input ceiling, without revalidating
	// the frozen machine or copying any portable component source.
	s := model.StateScenario{SchemaVersion: 1, Name: "Incremental session", Instances: instances, Steps: []model.StateStep{{Kind: "restart", InstanceID: instances[0].ID}}, Expected: []model.StateExpectation{}}
	raw, err := json.Marshal(s)
	if err != nil {
		return err
	}
	if len(raw) > model.MaxStateScenarioBytes {
		return fmt.Errorf("%w: stream restart baselines exceed 512 KiB", ErrLimit)
	}
	return nil
}

func (p *StreamProgram) Start(ctx context.Context, instances []model.StateInstance) (StreamCheckpoint, error) {
	if err := ctx.Err(); err != nil {
		return StreamCheckpoint{}, err
	}
	if len(instances) < 1 || len(instances) > 8 {
		return StreamCheckpoint{}, fmt.Errorf("stream requires 1–8 instances")
	}
	checkpoint := StreamCheckpoint{MachineHash: p.lock.Digest, Instances: []StreamInstance{}}
	seen := map[string]bool{}
	baselines := []model.StateInstance{}
	for _, instance := range instances {
		if err := ctx.Err(); err != nil {
			return StreamCheckpoint{}, err
		}
		if err := validateStreamInstanceName(instance.ID, instance.Name); err != nil {
			return StreamCheckpoint{}, err
		}
		if seen[instance.ID] {
			return StreamCheckpoint{}, fmt.Errorf("stream instance IDs must be unique")
		}
		seen[instance.ID] = true
		if err := p.validateValues("initial overrides", instance.Initial, false); err != nil {
			return StreamCheckpoint{}, err
		}
		values := map[string]model.TypedValue{}
		for name, slot := range p.slots {
			values[name] = slot.Initial
		}
		for name, value := range instance.Initial {
			values[name] = value
		}
		if err := p.validateValues("effective initial state", values, true); err != nil {
			return StreamCheckpoint{}, err
		}
		initial := cloneValues(values)
		checkpoint.Instances = append(checkpoint.Instances, StreamInstance{ID: instance.ID, Name: instance.Name, Initial: initial, State: cloneValues(values)})
		baselines = append(baselines, model.StateInstance{ID: instance.ID, Name: instance.Name, Initial: initial})
	}
	if err := boundedStreamBaselines(baselines); err != nil {
		return StreamCheckpoint{}, err
	}
	if err := ctx.Err(); err != nil {
		return StreamCheckpoint{}, err
	}
	return checkpoint, nil
}

func (p *StreamProgram) Restore(ctx context.Context, checkpoint StreamCheckpoint, lookup ReceiptLookup) (*StreamSession, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if checkpoint.MachineHash != p.lock.Digest || checkpoint.Steps < 0 || checkpoint.Steps > 10_000_000 {
		return nil, fmt.Errorf("stream checkpoint has a different machine or invalid step count")
	}
	if len(checkpoint.Instances) < 1 || len(checkpoint.Instances) > 8 {
		return nil, fmt.Errorf("stream checkpoint requires 1–8 instances")
	}
	seen := map[string]bool{}
	totalReceipts := 0
	baselines := []model.StateInstance{}
	for _, instance := range checkpoint.Instances {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if err := validateStreamInstanceName(instance.ID, instance.Name); err != nil {
			return nil, err
		}
		if seen[instance.ID] {
			return nil, fmt.Errorf("stream instance IDs must be unique")
		}
		seen[instance.ID] = true
		if instance.Revision < 0 || instance.Revision > int64(instance.ReceiptCount) || instance.ReceiptCount < 0 || instance.ReceiptCount > checkpoint.Steps || instance.EffectCount < 0 || instance.EffectCount > int(instance.Revision)*len(p.lock.Machine.Effects) {
			return nil, fmt.Errorf("invalid stream protocol counters")
		}
		totalReceipts += instance.ReceiptCount
		if totalReceipts > checkpoint.Steps {
			return nil, fmt.Errorf("stream receipt counters exceed completed steps")
		}
		if instance.ReceiptCount > 0 && lookup == nil {
			return nil, fmt.Errorf("restoring committed state requires its receipt journal")
		}
		if err := p.validateValues("restart baseline", instance.Initial, true); err != nil {
			return nil, err
		}
		if err := p.validateValues("checkpoint state", instance.State, true); err != nil {
			return nil, err
		}
		baselines = append(baselines, model.StateInstance{ID: instance.ID, Name: instance.Name, Initial: instance.Initial})
	}
	if err := boundedStreamBaselines(baselines); err != nil {
		return nil, err
	}
	e := &engine{ctx: ctx, machine: p.lock.Machine, contracts: p.contracts, commands: p.commands, work: p.work, instances: map[string]*ownedInstance{}, order: []string{}, limits: p.limits, shared: &Budget{limits: p.limits}, session: true, receiptLookup: lookup, compiled: p.compiled, result: Result{EngineVersion: versionForProfile(p.lock.Machine.EvaluationProfile), MachineHash: p.lock.Digest, Instances: []InstanceResult{}, Steps: []StepResult{}, Expectations: []ExpectationResult{}}}
	// The base snapshot needs only identity/counters. Mutable values have one
	// validated ownership copy in each new engine, not a second JSON copy.
	base := StreamCheckpoint{MachineHash: checkpoint.MachineHash, Steps: checkpoint.Steps, Instances: []StreamInstance{}}
	for _, instance := range checkpoint.Instances {
		e.instances[instance.ID] = &ownedInstance{id: instance.ID, initial: cloneValues(instance.Initial), values: cloneValues(instance.State), revision: instance.Revision, receipts: []Receipt{}, receiptIndex: map[string]int{}, effects: []EffectIntent{}}
		e.order = append(e.order, instance.ID)
		base.Instances = append(base.Instances, StreamInstance{ID: instance.ID, Name: instance.Name, Revision: instance.Revision, ReceiptCount: instance.ReceiptCount, EffectCount: instance.EffectCount})
	}
	if err := e.checkResultBudget("", nil, 0, 0); err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return &StreamSession{session: &Session{engine: e, lock: p.lock}, base: base}, nil
}
