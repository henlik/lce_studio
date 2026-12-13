package state

import (
	"context"
	"fmt"

	"software-studio/internal/model"
)

// ReceiptLookup reads an earlier immutable receipt from the caller's journal.
// The caller must scope it to the exact run; receipts are never evicted merely
// to fit a new chunk. Nil is permitted only before the first chunk commits.
type ReceiptLookup func(context.Context, string, string) (Receipt, bool, error)

// StreamInstance separates a bounded mutable snapshot from its append-only
// receipt/effect journal. Initial is the effective original restart baseline.
type StreamInstance struct {
	ID           string                      `json:"id"`
	Name         string                      `json:"name"`
	Initial      map[string]model.TypedValue `json:"initial"`
	State        map[string]model.TypedValue `json:"state"`
	Revision     int64                       `json:"revision"`
	ReceiptCount int                         `json:"receiptCount"`
	EffectCount  int                         `json:"effectCount"`
}

type StreamCheckpoint struct {
	MachineHash string           `json:"machineHash"`
	Steps       int              `json:"steps"`
	Instances   []StreamInstance `json:"instances"`
}

// StreamSession uses the existing transition kernel for one bounded chunk.
// Checkpoint plus the returned steps/journal must commit atomically before the
// next chunk is restored. Discard the session after any failed Apply.
type StreamSession struct {
	session *Session
	base    StreamCheckpoint
}

func StartStream(ctx context.Context, lock model.StateMachineLock, instances []model.StateInstance) (StreamCheckpoint, error) {
	program, err := CompileStream(ctx, lock)
	if err != nil {
		return StreamCheckpoint{}, err
	}
	return program.Start(ctx, instances)
}

func RestoreStream(ctx context.Context, lock model.StateMachineLock, checkpoint StreamCheckpoint, lookup ReceiptLookup) (*StreamSession, error) {
	program, err := CompileStream(ctx, lock)
	if err != nil {
		return nil, err
	}
	return program.Restore(ctx, checkpoint, lookup)
}

func sameStreamRef(a, b *model.DataTypeRef) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *a == *b
}

func (s *StreamSession) Apply(ctx context.Context, step model.StateStep) (StepResult, error) {
	if s.base.Steps+s.session.steps >= 10_000_000 {
		s.session.failed = fmt.Errorf("%w: stream step capacity exhausted", ErrLimit)
		return StepResult{}, s.session.failed
	}
	index := s.session.steps
	result, err := s.session.Apply(ctx, index, step, func(p Projection) error {
		if p.StepBytes > 32<<20 || p.InstanceBytes > 4<<20 {
			return fmt.Errorf("%w: streaming transition exceeds its byte bound", ErrLimit)
		}
		return nil
	})
	result.Index += s.base.Steps
	return result, err
}

func (s *StreamSession) Checkpoint(ctx context.Context) (StreamCheckpoint, error) {
	if s.session.failed != nil {
		return StreamCheckpoint{}, s.session.failed
	}
	if err := ctx.Err(); err != nil {
		return StreamCheckpoint{}, err
	}
	result := StreamCheckpoint{MachineHash: s.base.MachineHash, Steps: s.base.Steps + s.session.steps, Instances: []StreamInstance{}}
	for _, base := range s.base.Instances {
		owned := s.session.engine.instances[base.ID]
		result.Instances = append(result.Instances, StreamInstance{ID: base.ID, Name: base.Name, Initial: cloneValues(owned.initial), State: cloneValues(owned.values), Revision: owned.revision, ReceiptCount: base.ReceiptCount + len(owned.receipts), EffectCount: base.EffectCount + len(owned.effects)})
	}
	return result, nil
}

func (s *StreamSession) Revision(instance string) (int64, error) { return s.session.Revision(instance) }

// NewEffects returns this chunk's committed effect payloads in instance order,
// then commit order within each instance. The caller persists them alongside
// its checkpoint and receipts; no effect from an earlier chunk is recreated.
func (s *StreamSession) NewEffects() []EffectIntent {
	result := []EffectIntent{}
	if s.session.failed != nil {
		return result
	}
	for _, id := range s.session.engine.order {
		for _, effect := range s.session.engine.instances[id].effects {
			result = append(result, cloneEffect(effect))
		}
	}
	return result
}

// CanApply lets a driver commit a full chunk before the next transition would
// exhaust its work/receipt budget. It never changes the live session.
func (s *StreamSession) CanApply(command string) bool {
	e := s.session.engine
	w, ok := e.work[command]
	if !ok || s.session.failed != nil || s.session.steps >= 64 || s.base.Steps+s.session.steps >= 10_000_000 {
		return false
	}
	limits := e.shared.effectiveLimits()
	return w.operations <= limits.Operations-e.shared.reserved.operations && w.invocations <= limits.Invocations-e.shared.reserved.invocations && e.shared.receipts < MaxReceipts && e.shared.effects+len(e.machine.Effects) <= MaxEffects
}

func (s *StreamSession) Work() (int, int) {
	return s.session.engine.result.Operations, s.session.engine.result.Invocations
}
