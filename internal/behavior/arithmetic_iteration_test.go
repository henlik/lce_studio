package behavior

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"

	"software-studio/internal/model"
)

func arithmeticBundle(t testing.TB, op string) model.ComponentBundle {
	t.Helper()
	p := definition("test.exact-arithmetic", model.Behavior{
		Inputs:   []model.BehaviorPort{{Name: "left", Type: "integer"}, {Name: "right", Type: "integer"}},
		Outputs:  []model.BehaviorPort{{Name: "result", Type: "integer"}},
		Nodes:    []model.BehaviorNode{{ID: "calculate", Op: op, Inputs: map[string]model.BehaviorBinding{"left": input("left"), "right": input("right")}}},
		Bindings: map[string]model.BehaviorBinding{"result": output("calculate")},
	})
	p.SchemaVersion = 3
	return bundleDefinition(t, p)
}

func TestExactIntegerArithmeticSignsBoundsAndFailures(t *testing.T) {
	for _, tc := range []struct {
		op                string
		left, right, want int64
	}{
		{"multiply", 7, -3, -21}, {"multiply", -7, -3, 21},
		{"multiply", 0, model.MaxBehaviorInteger, 0},
		{"multiply", model.MaxBehaviorInteger, 1, model.MaxBehaviorInteger},
		{"multiply", -model.MaxBehaviorInteger, -1, model.MaxBehaviorInteger},
		{"divide", 7, 3, 2}, {"divide", -7, 3, -2},
		{"divide", 7, -3, -2}, {"divide", -7, -3, 2},
		{"divide", model.MaxBehaviorInteger, 2, 4503599627370495},
		{"ceil_divide", 7, 3, 3}, {"ceil_divide", -7, 3, -2},
		{"ceil_divide", 7, -3, -2}, {"ceil_divide", -7, -3, 3},
		{"ceil_divide", 6, -3, -2}, {"ceil_divide", 0, -3, 0},
		{"ceil_divide", model.MaxBehaviorInteger, 2, 4503599627370496},
		{"ceil_divide", -model.MaxBehaviorInteger, 2, -4503599627370495},
	} {
		r := evaluateOK(t, arithmeticBundle(t, tc.op), map[string]model.TypedValue{"left": integer(tc.left), "right": integer(tc.right)})
		if *r.Outputs["result"].Integer != tc.want || r.Operations != 1 || r.EngineVersion != AnalysisVersion {
			t.Fatalf("%s(%d,%d): %+v", tc.op, tc.left, tc.right, r.Outputs)
		}
	}
	for _, tc := range []struct {
		op          string
		left, right int64
	}{
		{"multiply", model.MaxBehaviorInteger, 2},
		{"multiply", -model.MaxBehaviorInteger, model.MaxBehaviorInteger},
		{"multiply", 3037000500, 3037000500}, // would overflow an unchecked int64
		{"divide", 1, 0}, {"ceil_divide", -1, 0},
	} {
		if r, err := Evaluate(context.Background(), arithmeticBundle(t, tc.op), map[string]model.TypedValue{"left": integer(tc.left), "right": integer(tc.right)}); err == nil || r.EngineVersion != "" || !strings.Contains(err.Error(), "$/calculate") {
			t.Fatalf("unsafe %s returned success/partial evidence: %+v %v", tc.op, r, err)
		}
	}
}

func TestCapabilityVersionPreservesLegacyEvidenceAndInspectsPinnedClosure(t *testing.T) {
	legacy := bundleDefinition(t, primitiveDefinition(t, "add", map[string]model.TypedValue{"left": integer(0), "right": integer(0)}))
	inputs := map[string]model.TypedValue{"left": integer(7), "right": integer(3)}
	if result := evaluateOK(t, legacy, inputs); result.EngineVersion != Version {
		t.Fatal("legacy graph evidence identity changed")
	}
	math := arithmeticBundle(t, "multiply").Packages[0]
	ref := reference(math)
	root := definition("test.call-new-arithmetic", model.Behavior{
		Inputs:   []model.BehaviorPort{{Name: "left", Type: "integer"}, {Name: "right", Type: "integer"}},
		Outputs:  []model.BehaviorPort{{Name: "result", Type: "integer"}},
		Nodes:    []model.BehaviorNode{{ID: "math", Component: &ref, Inputs: map[string]model.BehaviorBinding{"left": input("left"), "right": input("right")}}},
		Bindings: map[string]model.BehaviorBinding{"result": output("math")},
	})
	if result := evaluateOK(t, bundleDefinition(t, root, math), inputs); result.EngineVersion != AnalysisVersion || *result.Outputs["result"].Integer != 21 {
		t.Fatal("new arithmetic inside a pinned callback was not versioned", result)
	}
	legacy.Packages = append(legacy.Packages, math)
	if result, err := Evaluate(context.Background(), legacy, inputs); err == nil || result.EngineVersion != "" || !strings.Contains(err.Error(), "reachable") {
		t.Fatal("an unused new-capability dependency silently upgraded a legacy graph", result, err)
	}
}

func boundedUntilStep() model.ComponentPackage {
	p := definition("test.until-step", model.Behavior{
		Inputs:  []model.BehaviorPort{{Name: "value", Type: "integer"}, {Name: "target", Type: "integer"}, {Name: "delta", Type: "integer"}},
		Outputs: []model.BehaviorPort{{Name: "value", Type: "integer"}, {Name: "done", Type: "boolean"}},
		Nodes: []model.BehaviorNode{
			{ID: "increment", Op: "add", Inputs: map[string]model.BehaviorBinding{"left": input("value"), "right": input("delta")}},
			{ID: "pending", Op: "less_than", Inputs: map[string]model.BehaviorBinding{"left": output("increment"), "right": input("target")}},
			{ID: "finished", Op: "not", Inputs: map[string]model.BehaviorBinding{"value": output("pending")}},
		}, Bindings: map[string]model.BehaviorBinding{"value": output("increment"), "done": output("finished")},
	})
	p.SchemaVersion = 3
	return p
}

func iterationWrapper(t testing.TB, step model.PackageLock, mode string, maximum int) model.ComponentPackage {
	t.Helper()
	ref := reference(step)
	node := model.BehaviorNode{ID: "iterate", Component: &ref, Iteration: &model.BehaviorIteration{Mode: mode, MaxIterations: maximum}, Inputs: map[string]model.BehaviorBinding{}}
	inputs, outputs, issues := model.IterationInterface(node, *step.Package.Behavior)
	if len(issues) != 0 {
		t.Fatal(issues)
	}
	for _, port := range inputs {
		node.Inputs[port.Name] = input(port.Name)
	}
	bindings := map[string]model.BehaviorBinding{}
	for _, port := range outputs {
		bindings[port.Name] = model.BehaviorBinding{Node: node.ID, Port: port.Name}
	}
	p := definition("test.iteration-wrapper", model.Behavior{Inputs: inputs, Outputs: outputs, Nodes: []model.BehaviorNode{node}, Bindings: bindings})
	p.SchemaVersion = 3
	p.DataContracts = append([]model.DataContractLock(nil), step.Package.DataContracts...)
	return p
}

func TestBoundedUntilCompletionExhaustionEvidenceAndCancellation(t *testing.T) {
	step := lockDefinition(t, boundedUntilStep())
	root := iterationWrapper(t, step, "", 5)
	bundle := bundleDefinition(t, root, step)
	for _, tc := range []struct {
		target, delta, want, iterations int64
		completed                       bool
	}{
		{7, 2, 7, 3, true}, {20, 2, 11, 5, false}, {7, 0, 1, 5, false},
	} {
		inputs := map[string]model.TypedValue{"value": integer(1), "target": integer(tc.target), "delta": integer(tc.delta)}
		before, _ := json.Marshal(inputs)
		r := evaluateOK(t, bundle, inputs)
		if *r.Outputs["result"].Integer != tc.want || *r.Outputs["completed"].Boolean != tc.completed || *r.Outputs["iterations"].Integer != tc.iterations || r.Operations != int(tc.iterations)*3 || r.Invocations != int(tc.iterations)+1 || r.EngineVersion != AnalysisVersion {
			t.Fatalf("bounded until: %+v", r)
		}
		paths := map[string]bool{}
		for _, event := range r.Events {
			paths[event.Kind+":"+event.Path] = true
		}
		if !paths["primitive:$/iterate/iteration1/increment"] || !paths["iteration:$/iterate"] {
			t.Fatal("iteration evidence lost distinct callback paths", paths)
		}
		*r.Outputs["result"].Integer = 999
		after, _ := json.Marshal(inputs)
		if string(before) != string(after) {
			t.Fatal("iteration mutated caller inputs")
		}
	}
	// The callback checks its stopping condition after applying one step.
	r := evaluateOK(t, bundle, map[string]model.TypedValue{"value": integer(10), "target": integer(7), "delta": integer(2)})
	if *r.Outputs["result"].Integer != 12 || *r.Outputs["iterations"].Integer != 1 {
		t.Fatal("unexpected pre-step stopping semantics")
	}
	prepared, err := prepare(context.Background(), bundle)
	if err != nil {
		t.Fatal(err)
	}
	if r, err := evaluatePrepared(&stepContext{after: 12}, prepared, map[string]model.TypedValue{"value": integer(1), "target": integer(20), "delta": integer(2)}); !errors.Is(err, context.Canceled) || r.EngineVersion != "" {
		t.Fatalf("cancelled iteration returned partial success: %+v %v", r, err)
	}
	if r, err := Evaluate(context.Background(), bundle, map[string]model.TypedValue{"value": integer(model.MaxBehaviorInteger), "target": integer(model.MaxBehaviorInteger), "delta": integer(1)}); err == nil || r.EngineVersion != "" || !strings.Contains(err.Error(), "iteration1/increment") {
		t.Fatalf("failed callback returned partial success: %+v %v", r, err)
	}
}

func TestBoundedFoldPreservesOrderContextAndExplicitCompleteness(t *testing.T) {
	lock := structuredLock(t)
	step := definition("test.fold-step", model.Behavior{
		Inputs:  []model.BehaviorPort{{Name: "value", Type: "integer"}, {Name: "item", Type: "record", RecordRef: dataReference(lock)}, {Name: "base", Type: "integer"}},
		Outputs: []model.BehaviorPort{{Name: "value", Type: "integer"}},
		Nodes: []model.BehaviorNode{
			{ID: "digit", Op: "record_get", Field: "quantity", Inputs: map[string]model.BehaviorBinding{"value": input("item")}},
			{ID: "shift", Op: "multiply", Inputs: map[string]model.BehaviorBinding{"left": input("value"), "right": input("base")}},
			{ID: "append", Op: "add", Inputs: map[string]model.BehaviorBinding{"left": output("shift"), "right": output("digit")}},
		}, Bindings: map[string]model.BehaviorBinding{"value": output("append")},
	})
	step.SchemaVersion, step.DataContracts = 3, []model.DataContractLock{lock}
	stepLock := lockDefinition(t, step)
	first, second, third := item(lock, "one", 1, false), item(lock, "two", 2, true), item(lock, "three", 3, false)
	for _, tc := range []struct {
		maximum              int
		values               []model.TypedValue
		initial, want, count int64
		completed            bool
	}{
		{3, []model.TypedValue{first, second, third}, 0, 123, 3, true},
		{3, []model.TypedValue{third, second, first}, 0, 321, 3, true},
		{2, []model.TypedValue{first, second, third}, 0, 12, 2, false},
		{3, nil, 7, 7, 0, true},
	} {
		bundle := bundleDefinition(t, iterationWrapper(t, stepLock, "fold", tc.maximum), stepLock)
		inputs := map[string]model.TypedValue{"value": integer(tc.initial), "values": collection(lock, tc.values...), "base": integer(10)}
		before, _ := json.Marshal(inputs)
		r := evaluateOK(t, bundle, inputs)
		if *r.Outputs["result"].Integer != tc.want || *r.Outputs["completed"].Boolean != tc.completed || *r.Outputs["iterations"].Integer != tc.count || r.Invocations != int(tc.count)+1 || r.Operations != int(tc.count)*3 {
			t.Fatalf("bounded fold: %+v", r)
		}
		after, _ := json.Marshal(inputs)
		if string(before) != string(after) {
			t.Fatal("fold mutated caller collection")
		}
	}
	bad := collection(lock, first)
	bad.RecordRef = &model.DataTypeRef{ContractID: lock.Contract.ID, Version: "1.0.1", Digest: lock.Digest, Record: "Item"}
	inputs := map[string]model.TypedValue{"value": integer(0), "values": bad, "base": integer(10)}
	if r, err := Evaluate(context.Background(), bundleDefinition(t, iterationWrapper(t, stepLock, "fold", 3), stepLock), inputs); err == nil || r.EngineVersion != "" {
		t.Fatal("fold accepted a different exact collection identity")
	}
}

func TestUntilCarriesExactRecordWithoutAliasing(t *testing.T) {
	lock := structuredLock(t)
	step := definition("test.record-step", model.Behavior{
		Inputs:  []model.BehaviorPort{{Name: "value", Type: "record", RecordRef: dataReference(lock)}},
		Outputs: []model.BehaviorPort{{Name: "value", Type: "record", RecordRef: dataReference(lock)}, {Name: "done", Type: "boolean"}},
		Nodes: []model.BehaviorNode{
			{ID: "quantity", Op: "record_get", Field: "quantity", Inputs: map[string]model.BehaviorBinding{"value": input("value")}},
			{ID: "increment", Op: "add", Inputs: map[string]model.BehaviorBinding{"left": output("quantity"), "right": literal(integer(1))}},
			{ID: "make", Op: "record_make", RecordRef: dataReference(lock), Inputs: map[string]model.BehaviorBinding{"id": literal(textValue("stable")), "quantity": output("increment"), "active": literal(boolean(false))}},
			{ID: "done", Op: "less_or_equal", Inputs: map[string]model.BehaviorBinding{"left": literal(integer(2)), "right": output("increment")}},
		}, Bindings: map[string]model.BehaviorBinding{"value": output("make"), "done": output("done")},
	})
	step.SchemaVersion, step.DataContracts = 3, []model.DataContractLock{lock}
	stepLock := lockDefinition(t, step)
	inputs := map[string]model.TypedValue{"value": item(lock, "stable", 0, false)}
	r := evaluateOK(t, bundleDefinition(t, iterationWrapper(t, stepLock, "until", 3), stepLock), inputs)
	if !reflect.DeepEqual(r.Outputs["result"], item(lock, "stable", 2, false)) || !*r.Outputs["completed"].Boolean {
		t.Fatal("record accumulator lost exact identity", r.Outputs)
	}
	*r.Outputs["result"].Record["quantity"].Integer = 99
	if *inputs["value"].Record["quantity"].Integer != 0 {
		t.Fatal("record accumulator aliased initial value")
	}
}
