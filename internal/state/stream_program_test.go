package state

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"sync"
	"testing"

	"software-studio/internal/model"
)

func TestStreamProgramFreezesMachineAndMatchesLegacyKernel(t *testing.T) {
	ctx := context.Background()
	lock := counterMachine(t)
	source := scenario(command("one", "first", 0, 2, true, true, ""), model.StateStep{Kind: "restart", InstanceID: "one"}, command("one", "first", 0, 2, true, true, "before_commit"), command("one", "denied", 1, 3, false, true, ""), command("one", "second", 1, 3, true, true, ""))
	source.Instances[0].Initial["ticks"] = integer(20)
	want := runOK(t, lock, source)
	program, err := CompileStream(ctx, lock)
	if err != nil {
		t.Fatal(err)
	}
	checkpoint, err := program.Start(ctx, source.Instances)
	if err != nil {
		t.Fatal(err)
	}
	delete(lock.Machine.Commands[0].Writes, "value")
	*lock.Machine.State[0].Initial.Integer = 999
	*source.Instances[0].Initial["ticks"].Integer = 999
	host, err := program.Restore(ctx, checkpoint, nil)
	if err != nil {
		t.Fatal(err)
	}
	*checkpoint.Instances[0].State["value"].Integer = 888
	*checkpoint.Instances[0].Initial["ticks"].Integer = 888
	for i, step := range source.Steps {
		got, err := host.Apply(ctx, step)
		if err != nil || !reflect.DeepEqual(got, want.Steps[i]) {
			t.Fatalf("compiled stream differs from finite kernel at%d: %+v %v", i, got, err)
		}
		*got.After["value"].Integer = -1
		if got.Receipt != nil {
			*got.Receipt.Outputs["result"].Integer = -1
		}
	}
	final, err := host.Checkpoint(ctx)
	if err != nil {
		t.Fatal(err)
	}
	instance := final.Instances[0]
	if !reflect.DeepEqual(instance.State, want.Instances[0].State) || instance.Revision != want.Instances[0].Revision || instance.ReceiptCount != len(want.Instances[0].Receipts) || instance.EffectCount != len(want.Instances[0].Effects) || *instance.Initial["ticks"].Integer != 20 {
		t.Fatal("compiled checkpoint ownership or counters differ", final)
	}
	fresh, err := program.Start(ctx, scenario().Instances)
	if err != nil || *fresh.Instances[0].State["value"].Integer != 10 || *fresh.Instances[0].Initial["ticks"].Integer != 5 {
		t.Fatal("program consulted mutated caller defaults", fresh, err)
	}
}

func TestStreamProgramRejectsDynamicTypeAndProtocolViolations(t *testing.T) {
	ctx := context.Background()
	machine := counterMachine(t).Machine
	task := model.CollectionSchedulingTaskValue("A", 0, 1, 4, 4)
	machine.DataContracts = []model.DataContractLock{model.CollectionSchedulingTaskData()}
	machine.State = append(machine.State, model.StateSlot{Name: "task", Type: "record", RecordRef: task.RecordRef, Durability: "durable", Initial: task})
	lock := machineLock(t, machine)
	program, err := CompileStream(ctx, lock)
	if err != nil {
		t.Fatal(err)
	}
	base, err := program.Start(ctx, scenario().Instances)
	if err != nil {
		t.Fatal(err)
	}
	for _, instances := range [][]model.StateInstance{
		{{ID: "one", Name: "One", Initial: nil}},
		{{ID: "bad-id", Name: "One", Initial: emptyValues()}},
		{{ID: "one", Name: " ", Initial: emptyValues()}},
		{{ID: "one", Name: "One", Initial: emptyValues()}, {ID: "one", Name: "Two", Initial: emptyValues()}},
		{{ID: "one", Name: "One", Initial: map[string]model.TypedValue{"unknown": integer(1)}}},
		{{ID: "one", Name: "One", Initial: map[string]model.TypedValue{"value": boolean(true)}}},
	} {
		if _, err := program.Start(ctx, instances); err == nil {
			t.Fatal("accepted invalid dynamic instances", instances)
		}
	}
	for _, edit := range []func(*StreamCheckpoint){func(cp *StreamCheckpoint) { cp.MachineHash = "other" }, func(cp *StreamCheckpoint) { cp.Instances[0].State["task"].RecordRef.Digest = "other" }, func(cp *StreamCheckpoint) { delete(cp.Instances[0].Initial, "ticks") }, func(cp *StreamCheckpoint) { cp.Steps = 1; cp.Instances[0].Revision = 1 }, func(cp *StreamCheckpoint) {
		cp.Steps = 1
		cp.Instances[0].ReceiptCount = 1
		cp.Instances[0].Revision = 1
	}} {
		copy := cloneCheckpoint(t, base)
		edit(&copy)
		if _, err := program.Restore(ctx, copy, nil); err == nil {
			t.Fatal("cached program skipped checkpoint validation")
		}
	}
	badSteps := []model.StateStep{command("missing", "first", 0, 1, true, false, ""), command("one", "bad-id", 0, 1, true, false, ""), command("one", "first", -1, 1, true, false, ""), command("one", "first", 0, 1, true, false, "unknown_fault"), {Kind: "restart", InstanceID: "one", Inputs: emptyValues()}}
	missingRevision := command("one", "first", 0, 1, true, false, "")
	missingRevision.ExpectedRevision = nil
	badSteps = append(badSteps, missingRevision)
	wrongType := command("one", "first", 0, 1, true, false, "")
	wrongType.Inputs["delta"] = boolean(true)
	badSteps = append(badSteps, wrongType)
	for _, step := range badSteps {
		host, err := program.Restore(ctx, base, nil)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = host.Apply(ctx, step); err == nil {
			t.Fatal("cached machine skipped dynamic step validation", step)
		}
		if host.session.engine.instances["one"].revision != 0 || len(host.session.engine.instances["one"].receipts) != 0 {
			t.Fatal("invalid step committed")
		}
	}
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := CompileStream(canceled, lock); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	if _, err := program.Start(canceled, scenario().Instances); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	if _, err := program.Restore(canceled, base, nil); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	lock.Digest = "other"
	if _, err := CompileStream(ctx, lock); err == nil {
		t.Fatal("unvalidated machine pin compiled")
	}
}

func TestStreamProgramConcurrentCasesHaveIndependentStateAndBudgets(t *testing.T) {
	ctx := context.Background()
	program, err := CompileStream(ctx, counterMachine(t))
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	failures := make(chan error, 16)
	for caseNumber := int64(0); caseNumber < 16; caseNumber++ {
		wg.Add(1)
		go func(n int64) {
			defer wg.Done()
			checkpoint, err := program.Start(ctx, []model.StateInstance{{ID: "one", Name: "Independent case", Initial: map[string]model.TypedValue{"value": integer(n * 10)}}})
			if err != nil {
				failures <- err
				return
			}
			journal := streamJournal{}
			for chunk := 0; chunk < 2; chunk++ {
				host, err := program.Restore(ctx, checkpoint, journal.lookup)
				if err != nil {
					failures <- err
					return
				}
				for i := 0; i < 5; i++ {
					index := chunk*5 + i
					r, err := host.Apply(ctx, command("one", fmt.Sprintf("request%d", index), int64(index), 2, true, false, ""))
					if err != nil {
						failures <- err
						return
					}
					journal["one:"+r.CommandID] = cloneReceipt(*r.Receipt)
					if r.Index != index {
						failures <- fmt.Errorf("case%d sequence drift", n)
						return
					}
					*r.After["value"].Integer = -1
					*r.Receipt.Outputs["result"].Integer = -1
				}
				if operations, invocations := host.Work(); operations != 10 || invocations != 5 {
					failures <- fmt.Errorf("case%d shared budget/counter: %d/%d", n, operations, invocations)
					return
				}
				checkpoint, err = host.Checkpoint(ctx)
				if err != nil {
					failures <- err
					return
				}
			}
			final := checkpoint.Instances[0]
			if final.Revision != 10 || final.ReceiptCount != 10 || final.EffectCount != 0 || *final.State["value"].Integer != n*10+20 || *final.Initial["value"].Integer != n*10 {
				failures <- fmt.Errorf("case%d aliases another state/checkpoint", n)
			}
		}(caseNumber)
	}
	wg.Wait()
	close(failures)
	for err := range failures {
		t.Error(err)
	}
}

func BenchmarkStreamRestoreScheduling(b *testing.B) {
	ctx := context.Background()
	lock := model.SchedulingProjectMachine()
	program, err := CompileStream(ctx, lock)
	if err != nil {
		b.Fatal(err)
	}
	checkpoint, err := program.Start(ctx, []model.StateInstance{{ID: "cpu", Name: "CPU", Initial: emptyValues()}})
	if err != nil {
		b.Fatal(err)
	}
	b.Run("compatibility_compile_each_time", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			if _, err := RestoreStream(ctx, lock, checkpoint, nil); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("cached_program", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			if _, err := program.Restore(ctx, checkpoint, nil); err != nil {
				b.Fatal(err)
			}
		}
	})
}
