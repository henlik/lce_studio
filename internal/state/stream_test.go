package state

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"testing"

	"software-studio/internal/model"
)

type streamJournal map[string]Receipt

func (j streamJournal) lookup(_ context.Context, instance, id string) (Receipt, bool, error) {
	r, ok := j[instance+":"+id]
	return r, ok, nil
}
func (j streamJournal) retain(t *testing.T, step StepResult) {
	t.Helper()
	if step.Receipt != nil && (step.Status == "committed" || step.Status == "denied") {
		key := step.InstanceID + ":" + step.CommandID
		if prior, ok := j[key]; ok && !reflect.DeepEqual(prior, *step.Receipt) {
			t.Fatal("immutable receipt changed")
		}
		j[key] = cloneReceipt(*step.Receipt)
	}
}
func cloneCheckpoint(t *testing.T, c StreamCheckpoint) StreamCheckpoint {
	t.Helper()
	encoded, err := json.Marshal(c)
	if err != nil {
		t.Fatal(err)
	}
	var copy StreamCheckpoint
	if err := json.Unmarshal(encoded, &copy); err != nil {
		t.Fatal(err)
	}
	return copy
}

func TestStreamChunksPreserveOldReceiptProtocolAndRestartBaseline(t *testing.T) {
	ctx := context.Background()
	lock := counterMachine(t)
	instances := scenario().Instances
	instances[0].Initial["ticks"] = integer(20)
	checkpoint, err := StartStream(ctx, lock, instances)
	if err != nil {
		t.Fatal(err)
	}
	journal := streamJournal{}
	effectIDs := map[string]bool{}
	for offset := 0; offset < 130; {
		host, err := RestoreStream(ctx, lock, checkpoint, journal.lookup)
		if err != nil {
			t.Fatal(err)
		}
		n := min(64, 130-offset)
		for i := 0; i < n; i++ {
			index := offset + i
			step := command("one", fmt.Sprintf("request%d", index), int64(index), 1, true, true, "")
			if index == 0 {
				step.Fault = "after_commit_before_reply"
			}
			if !host.CanApply("change") {
				t.Fatal("ordinary chunk cannot admit valid transition")
			}
			result, err := host.Apply(ctx, step)
			if err != nil || result.Status != "committed" || result.Index != index {
				t.Fatalf("step%d: %+v %v", index, result, err)
			}
			journal.retain(t, result)
		}
		if n == 64 && host.CanApply("change") {
			t.Fatal("chunk exceeded its64-step bound")
		}
		effects := host.NewEffects()
		if len(effects) != n {
			t.Fatalf("missing chunk payloads: %d != %d", len(effects), n)
		}
		for _, effect := range effects {
			if effectIDs[effect.ID] {
				t.Fatal("effect duplicated across chunks")
			}
			effectIDs[effect.ID] = true
		}
		if n > 0 {
			*effects[0].Payload["value"].Integer = -1
			if *host.NewEffects()[0].Payload["value"].Integer < 0 {
				t.Fatal("NewEffects exposes owned payloads")
			}
		}
		checkpoint, err = host.Checkpoint(ctx)
		if err != nil {
			t.Fatal(err)
		}
		offset += n
	}
	owner := checkpoint.Instances[0]
	if checkpoint.Steps != 130 || owner.Revision != 130 || owner.ReceiptCount != 130 || owner.EffectCount != 130 || *owner.State["value"].Integer != 140 || *owner.State["ticks"].Integer != 150 || *owner.Initial["ticks"].Integer != 20 {
		t.Fatal("chunk counters or baseline drifted", checkpoint)
	}
	host, err := RestoreStream(ctx, lock, checkpoint, journal.lookup)
	if err != nil {
		t.Fatal(err)
	}
	replay, err := host.Apply(ctx, command("one", "request0", 0, 1, true, true, "before_commit"))
	if err != nil || replay.Status != "replayed" || replay.Receipt.Revision != 1 || *replay.Receipt.Outputs["result"].Integer != 11 || !reflect.DeepEqual(replay.Receipt.EffectIDs, journal["one:request0"].EffectIDs) {
		t.Fatal("old receipt replay lost original result", replay, err)
	}
	conflict, err := host.Apply(ctx, command("one", "request0", 0, 2, true, true, ""))
	if err != nil || conflict.Status != "id_conflict" {
		t.Fatal(conflict, err)
	}
	stale, err := host.Apply(ctx, command("one", "freshStale", 0, 1, true, true, ""))
	if err != nil || stale.Status != "revision_conflict" {
		t.Fatal(stale, err)
	}
	denied, err := host.Apply(ctx, command("one", "denied", 130, 10, false, true, ""))
	if err != nil || denied.Status != "denied" || denied.Receipt.Accepted {
		t.Fatal(denied, err)
	}
	journal.retain(t, denied)
	restarted, err := host.Apply(ctx, model.StateStep{Kind: "restart", InstanceID: "one"})
	if err != nil || restarted.Status != "restarted" || *restarted.After["ticks"].Integer != 20 || *restarted.After["value"].Integer != 140 {
		t.Fatal("restart lost original volatile baseline", restarted, err)
	}
	checkpoint, err = host.Checkpoint(ctx)
	if err != nil {
		t.Fatal(err)
	}
	owner = checkpoint.Instances[0]
	if checkpoint.Steps != 135 || owner.Revision != 130 || owner.ReceiptCount != 131 || owner.EffectCount != 130 || len(host.NewEffects()) != 0 {
		t.Fatal("replay/conflict/restart fabricated facts", checkpoint)
	}
	if ops, calls := host.Work(); ops != 2 || calls != 1 {
		t.Fatal("nondecisions consumed compiled decision work", ops, calls)
	}
	host, err = RestoreStream(ctx, lock, checkpoint, journal.lookup)
	if err != nil {
		t.Fatal(err)
	}
	replay, err = host.Apply(ctx, command("one", "denied", 130, 10, false, true, ""))
	if err != nil || replay.Status != "replayed" || replay.Receipt.Accepted || replay.AfterRevision != 130 {
		t.Fatal("denied receipt changed after resume", replay, err)
	}
	if ops, calls := host.Work(); ops != 0 || calls != 0 {
		t.Fatal("archived replay reexecuted", ops, calls)
	}
}

func TestStreamCanApplyYieldsBeforeBudgetAndResumes(t *testing.T) {
	ctx := context.Background()
	lock := heavyMachine(t, false)
	checkpoint, err := StartStream(ctx, lock, scenario().Instances)
	if err != nil {
		t.Fatal(err)
	}
	journal := streamJournal{}
	commits, chunks := 0, 0
	for commits < 40 {
		host, err := RestoreStream(ctx, lock, checkpoint, journal.lookup)
		if err != nil {
			t.Fatal(err)
		}
		local := 0
		for commits < 40 && host.CanApply("change") {
			if !host.CanApply("change") {
				t.Fatal("CanApply mutated budget")
			}
			step := model.StateStep{Kind: "command", InstanceID: "one", CommandID: fmt.Sprintf("work%d", commits), Command: "change", ExpectedRevision: revision(int64(commits)), Inputs: emptyValues()}
			result, err := host.Apply(ctx, step)
			if err != nil || result.Status != "committed" {
				t.Fatal(result, err)
			}
			journal.retain(t, result)
			commits++
			local++
		}
		if commits < 40 && local != 16 {
			t.Fatalf("yielded after%d rather than exact4096-op budget", local)
		}
		checkpoint, err = host.Checkpoint(ctx)
		if err != nil {
			t.Fatal(err)
		}
		chunks++
	}
	if chunks != 3 || checkpoint.Instances[0].Revision != 40 || *checkpoint.Instances[0].State["value"].Integer != 10240 {
		t.Fatal("bounded chunk resume changed work", chunks, checkpoint)
	}
}

func TestStreamRejectsInvalidCheckpointsAndOwnsCopies(t *testing.T) {
	ctx := context.Background()
	machine := counterMachine(t).Machine
	task := model.CollectionSchedulingTaskValue("A", 0, 1, 4, 4)
	machine.DataContracts = []model.DataContractLock{model.CollectionSchedulingTaskData()}
	machine.State = append(machine.State, model.StateSlot{Name: "task", Type: "record", RecordRef: task.RecordRef, Durability: "durable", Initial: task})
	lock := machineLock(t, machine)
	base, err := StartStream(ctx, lock, scenario().Instances)
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name string
		edit func(*StreamCheckpoint)
	}{
		{"machine pin", func(c *StreamCheckpoint) { c.MachineHash = "other" }},
		{"negative steps", func(c *StreamCheckpoint) { c.Steps = -1 }},
		{"step capacity", func(c *StreamCheckpoint) { c.Steps = 10_000_001 }},
		{"negative receipts", func(c *StreamCheckpoint) { c.Instances[0].ReceiptCount = -1 }},
		{"receipts exceed steps", func(c *StreamCheckpoint) { c.Instances[0].ReceiptCount = 1 }},
		{"revision exceeds receipts", func(c *StreamCheckpoint) { c.Steps = 1; c.Instances[0].Revision = 1 }},
		{"effects without acceptance", func(c *StreamCheckpoint) { c.Steps = 1; c.Instances[0].EffectCount = 1 }},
		{"missing current slot", func(c *StreamCheckpoint) { delete(c.Instances[0].State, "value") }},
		{"missing restart baseline", func(c *StreamCheckpoint) { delete(c.Instances[0].Initial, "ticks") }},
		{"scalar mismatch", func(c *StreamCheckpoint) { c.Instances[0].State["value"] = boolean(true) }},
		{"nominal mismatch", func(c *StreamCheckpoint) { c.Instances[0].State["task"].RecordRef.Digest = "wrong" }},
		{"baseline nominal mismatch", func(c *StreamCheckpoint) { c.Instances[0].Initial["task"].RecordRef.Digest = "wrong" }},
		{"journal missing", func(c *StreamCheckpoint) { c.Steps = 1; c.Instances[0].ReceiptCount = 1; c.Instances[0].Revision = 1 }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			copy := cloneCheckpoint(t, base)
			tc.edit(&copy)
			if _, err := RestoreStream(ctx, lock, copy, nil); err == nil {
				t.Fatal("accepted malformed checkpoint")
			}
		})
	}
	two, err := StartStream(ctx, lock, []model.StateInstance{{ID: "one", Name: "One", Initial: emptyValues()}, {ID: "two", Name: "Two", Initial: emptyValues()}})
	if err != nil {
		t.Fatal(err)
	}
	two.Steps = 1
	for i := range two.Instances {
		two.Instances[i].Revision = 1
		two.Instances[i].ReceiptCount = 1
	}
	if _, err := RestoreStream(ctx, lock, two, streamJournal{}.lookup); err == nil {
		t.Fatal("accepted global receipt count exceeding steps")
	}
	host, err := RestoreStream(ctx, lock, base, nil)
	if err != nil {
		t.Fatal(err)
	}
	*base.Instances[0].State["value"].Integer = 999
	*base.Instances[0].Initial["ticks"].Integer = 999
	*lock.Machine.State[0].Initial.Integer = 999
	result, err := host.Apply(ctx, command("one", "first", 0, 1, true, false, ""))
	if err != nil || *result.After["value"].Integer != 11 {
		t.Fatal("restore aliases checkpoint or machine", result, err)
	}
	snapshot, err := host.Checkpoint(ctx)
	if err != nil {
		t.Fatal(err)
	}
	*snapshot.Instances[0].State["value"].Integer = 888
	again, _ := host.Checkpoint(ctx)
	if *again.Instances[0].State["value"].Integer != 11 {
		t.Fatal("checkpoint exposes live state")
	}
}

func TestStreamCancellationJournalErrorAndStepCapacityAreTerminal(t *testing.T) {
	ctx := context.Background()
	lock := counterMachine(t)
	base, err := StartStream(ctx, lock, scenario().Instances)
	if err != nil {
		t.Fatal(err)
	}
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := StartStream(canceled, lock, scenario().Instances); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	if _, err := RestoreStream(canceled, lock, base, nil); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	host, err := RestoreStream(ctx, lock, base, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := host.Apply(canceled, command("one", "first", 0, 1, true, true, "")); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	if _, err := host.Checkpoint(ctx); !errors.Is(err, context.Canceled) {
		t.Fatal("failed session exposed checkpoint", err)
	}
	if host.CanApply("change") {
		t.Fatal("failed session remained admissible")
	}
	journalErr := errors.New("journal unavailable")
	host, err = RestoreStream(ctx, lock, base, func(context.Context, string, string) (Receipt, bool, error) { return Receipt{}, false, journalErr })
	if err != nil {
		t.Fatal(err)
	}
	if _, err := host.Apply(ctx, command("one", "first", 0, 1, true, true, "")); !errors.Is(err, journalErr) {
		t.Fatal(err)
	}
	if host.session.engine.instances["one"].revision != 0 {
		t.Fatal("journal failure committed")
	}
	base.Steps = 10_000_000
	host, err = RestoreStream(ctx, lock, base, nil)
	if err != nil {
		t.Fatal(err)
	}
	if host.CanApply("change") {
		t.Fatal("global stream capacity not enforced")
	}
	if _, err := host.Apply(ctx, command("one", "first", 0, 1, true, true, "")); !errors.Is(err, ErrLimit) {
		t.Fatal(err)
	}
}

func TestStreamSchedulingFirstMissCommitsBeforeStoppedDenial(t *testing.T) {
	ctx := context.Background()
	lock := model.SchedulingProjectMachine()
	instances := []model.StateInstance{{ID: "cpu", Name: "CPU", Initial: map[string]model.TypedValue{"tasks": model.SchedulingProjectCollection("Task", model.SchedulingProjectTaskValue("T1", 1, 0, 1, 1, 5, 1), model.SchedulingProjectTaskValue("T2", 2, 0, 3, 3, 5, 1))}}}
	checkpoint, err := StartStream(ctx, lock, instances)
	if err != nil {
		t.Fatal(err)
	}
	journal := streamJournal{}
	host, err := RestoreStream(ctx, lock, checkpoint, nil)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 4; i++ {
		cmd := "tick"
		if i == 0 {
			cmd = "initialize"
		}
		step := model.StateStep{Kind: "command", InstanceID: "cpu", CommandID: fmt.Sprintf("step%d", i), Command: cmd, ExpectedRevision: revision(int64(i)), Inputs: emptyValues()}
		r, err := host.Apply(ctx, step)
		if err != nil || r.Status != "committed" {
			t.Fatal(r, err)
		}
		journal.retain(t, r)
		if i == 3 && (!*r.Receipt.Outputs["stopped"].Boolean || !*r.Receipt.Outputs["runStatus"].Record["deadlineMiss"].Boolean) {
			t.Fatal("first miss did not commit terminal witness", r)
		}
	}
	checkpoint, err = host.Checkpoint(ctx)
	if err != nil {
		t.Fatal(err)
	}
	host, err = RestoreStream(ctx, lock, checkpoint, journal.lookup)
	if err != nil {
		t.Fatal(err)
	}
	r, err := host.Apply(ctx, model.StateStep{Kind: "command", InstanceID: "cpu", CommandID: "afterStop", Command: "tick", ExpectedRevision: revision(4), Inputs: emptyValues()})
	if err != nil || r.Status != "denied" || r.BeforeRevision != 4 || r.AfterRevision != 4 || *r.After["now"].Integer != 3 {
		t.Fatal("stopped resume changed state", r, err)
	}
	checkpoint, err = host.Checkpoint(ctx)
	if err != nil || checkpoint.Instances[0].ReceiptCount != 5 {
		t.Fatal(checkpoint, err)
	}
}
