package behavior

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"sync"
	"testing"

	"software-studio/internal/model"
)

func TestCompiledFreezesExactDefinitionAndIndependentResults(t *testing.T) {
	bundle := arithmeticBundle(t, "multiply")
	compiled, err := Compile(context.Background(), bundle)
	if err != nil {
		t.Fatal(err)
	}
	inputs := map[string]model.TypedValue{"left": integer(7), "right": integer(3)}
	want, err := Evaluate(context.Background(), bundle, inputs)
	if err != nil {
		t.Fatal(err)
	}
	// Mutate the caller's entire root after compilation. The cached definition,
	// root pin, bundle hash and primitive remain the original immutable artifact.
	bundle.Root.Digest = "changed"
	bundle.Packages[0].Package.Behavior.Nodes[0].Op = "add"
	bundle.Packages[0].Package.Behavior.Bindings["result"] = input("left")
	got, err := compiled.Evaluate(context.Background(), inputs)
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("compiled semantics changed: %+v %v", got, err)
	}
	*got.Outputs["result"].Integer = 999
	*got.Events[0].Inputs["left"].Integer = 999
	*inputs["left"].Integer = 8
	again, err := compiled.Evaluate(context.Background(), inputs)
	if err != nil || *again.Outputs["result"].Integer != 24 || again.Operations != 1 || again.Invocations != 1 {
		t.Fatal("result ownership or per-call accounting failed", again, err)
	}
	if want.Operations != 1 || *want.Outputs["result"].Integer != 21 {
		t.Fatal("earlier result was aliased")
	}
}

func TestCompiledExactRecordPinsCancellationAndRecovery(t *testing.T) {
	contract := model.CollectionSchedulingTaskData()
	ref := model.CollectionSchedulingTaskValue("A", 0, 1, 4, 4).RecordRef
	p := definition("test.compiled-record", model.Behavior{Inputs: []model.BehaviorPort{{Name: "value", Type: "record", RecordRef: ref}}, Outputs: []model.BehaviorPort{{Name: "result", Type: "record", RecordRef: ref}}, Nodes: []model.BehaviorNode{}, Bindings: map[string]model.BehaviorBinding{"result": input("value")}})
	p.DataContracts = []model.DataContractLock{contract}
	p.SchemaVersion = 3
	bundle := bundleDefinition(t, p)
	bad := bundle
	bad.Root.Digest = "wrong"
	if c, err := Compile(context.Background(), bad); err == nil || c != nil {
		t.Fatal("compiled an unpinned root")
	}
	compiled, err := Compile(context.Background(), bundle)
	if err != nil {
		t.Fatal(err)
	}
	value := model.CollectionSchedulingTaskValue("A", 0, 1, 4, 4)
	wrong := model.CollectionSchedulingTaskValue("A", 0, 1, 4, 4)
	wrong.RecordRef.Digest = "different"
	for _, inputValue := range []model.TypedValue{integer(1), wrong} {
		if r, err := compiled.Evaluate(context.Background(), map[string]model.TypedValue{"value": inputValue}); err == nil || r.EngineVersion != "" {
			t.Fatal("accepted an invalid exact input", r, err)
		}
	}
	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	if c, err := Compile(canceled, bundle); !errors.Is(err, context.Canceled) || c != nil {
		t.Fatal(c, err)
	}
	if r, err := compiled.Evaluate(canceled, map[string]model.TypedValue{"value": value}); !errors.Is(err, context.Canceled) || r.EngineVersion != "" {
		t.Fatal(r, err)
	}
	r, err := compiled.Evaluate(context.Background(), map[string]model.TypedValue{"value": value})
	if err != nil {
		t.Fatal(err)
	}
	*r.Outputs["result"].Record["taskId"].String = "mutated"
	r.Outputs["result"].RecordRef.Digest = "mutated"
	if *value.Record["taskId"].String != "A" {
		t.Fatal("output aliases caller input")
	}
	r, err = compiled.Evaluate(context.Background(), map[string]model.TypedValue{"value": value})
	if err != nil || *r.Outputs["result"].Record["taskId"].String != "A" {
		t.Fatal("failed evaluation poisoned compiled definition", r, err)
	}
}

func TestCompiledConcurrentEvaluationsAreIsolated(t *testing.T) {
	compiled, err := Compile(context.Background(), arithmeticBundle(t, "multiply"))
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	failures := make(chan error, 32)
	for i := int64(0); i < 32; i++ {
		wg.Add(1)
		go func(n int64) {
			defer wg.Done()
			for j := int64(1); j <= 8; j++ {
				r, err := compiled.Evaluate(context.Background(), map[string]model.TypedValue{"left": integer(n), "right": integer(j)})
				if err != nil {
					failures <- err
					return
				}
				if *r.Outputs["result"].Integer != n*j || r.Operations != 1 || r.Invocations != 1 {
					failures <- fmt.Errorf("shared result for%d*%d: %+v", n, j, r)
					return
				}
				*r.Outputs["result"].Integer = -1
				*r.Events[0].Inputs["left"].Integer = -1
			}
		}(i)
	}
	wg.Wait()
	close(failures)
	for err := range failures {
		t.Error(err)
	}
}
