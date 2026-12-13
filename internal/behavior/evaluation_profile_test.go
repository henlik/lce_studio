package behavior

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"software-studio/internal/model"
)

func profileStep(id string, primitives int) model.ComponentPackage {
	p := primitiveChain(id, "integer", primitives)
	p.SchemaVersion = 3
	value := p.Behavior.Bindings["result"]
	p.Behavior.Outputs = []model.BehaviorPort{{Name: "value", Type: "integer"}, {Name: "done", Type: "boolean"}}
	p.Behavior.Bindings = map[string]model.BehaviorBinding{"value": value, "done": literal(boolean(false))}
	return p
}

func profileLoopStep(t testing.TB, id string, child model.PackageLock, maximum int) model.ComponentPackage {
	t.Helper()
	p := iterationWrapper(t, child, "until", maximum)
	p.ID = id
	p.Behavior.Outputs = []model.BehaviorPort{{Name: "value", Type: "integer"}, {Name: "done", Type: "boolean"}}
	p.Behavior.Bindings = map[string]model.BehaviorBinding{"value": {Node: "iterate", Port: "result"}, "done": literal(boolean(false))}
	return p
}

func TestCollectionsProfileIsExplicitAndCountsOmittedPrimitives(t *testing.T) {
	step := lockDefinition(t, profileStep("test.profile-heavy-step", 5))
	root := iterationWrapper(t, step, "until", 64)
	inputs := map[string]model.TypedValue{"value": integer(7)}
	if result, err := Evaluate(context.Background(), bundleDefinition(t, root, step), inputs); err == nil || result.EngineVersion != "" || !strings.Contains(err.Error(), "256 primitive") {
		t.Fatal("ordinary profile cap changed", err)
	}
	root.EvaluationProfile = "collections"
	result, err := Evaluate(context.Background(), bundleDefinition(t, root, step), inputs)
	if err != nil {
		t.Fatal(err)
	}
	if result.EngineVersion != ProfileVersion || result.TraceMode != "calls" || result.Operations != 320 || result.Invocations != 65 || *result.Outputs["iterations"].Integer != 64 || *result.Outputs["completed"].Boolean {
		t.Fatal("profile counters/completion lost actual work", result)
	}
	if len(result.Events) != 131 {
		t.Fatal("profile must retain calls and iteration summary only", len(result.Events))
	}
	for i, event := range result.Events {
		if event.Kind == "primitive" || event.Sequence != i+1 {
			t.Fatal("profile primitive omission left an event or sequence gap")
		}
	}
	// Neither a callback's opt-in nor trace suppression changes a caller's budget.
	step.Package.EvaluationProfile = "collections"
	step = lockDefinition(t, step.Package)
	root = iterationWrapper(t, step, "until", 64)
	root.Behavior.Nodes[0].Iteration.Trace = "summary"
	if result, err := Evaluate(context.Background(), bundleDefinition(t, root, step), inputs); err == nil || result.EngineVersion != "" || !strings.Contains(err.Error(), "256 primitive") {
		t.Fatal("nested metadata silently escalated caller limits", err)
	}
}

func TestSummaryTraceSuppressesNestedBodiesAndRestoresSurroundingEvents(t *testing.T) {
	leaf := lockDefinition(t, profileStep("test.summary-leaf", 5))
	middle := lockDefinition(t, profileLoopStep(t, "test.summary-middle", leaf, 2))
	root := iterationWrapper(t, middle, "until", 3)
	root.Behavior.Nodes[0].Iteration.Trace = "summary"
	root.Behavior.Nodes = append(root.Behavior.Nodes, model.BehaviorNode{ID: "after", Op: "add", Inputs: map[string]model.BehaviorBinding{"left": output("iterate"), "right": literal(integer(1))}})
	root.Behavior.Bindings["result"] = output("after")
	bundle := bundleDefinition(t, root, middle, leaf)
	result, err := Evaluate(context.Background(), bundle, map[string]model.TypedValue{"value": integer(7)})
	if err != nil {
		t.Fatal(err)
	}
	if result.EngineVersion != ProfileVersion || result.TraceMode != "" || result.Operations != 31 || result.Invocations != 10 || *result.Outputs["result"].Integer != 8 {
		t.Fatal("summary changed execution semantics", result)
	}
	want := []string{"component_enter:$", "iteration:$/iterate", "primitive:$/after", "component_exit:$"}
	if len(result.Events) != len(want) {
		t.Fatal("nested callback events escaped inherited suppression", len(result.Events))
	}
	for i, event := range result.Events {
		if event.Kind+":"+event.Path != want[i] || event.Sequence != i+1 {
			t.Fatal("summary did not restore surrounding trace", result.Events)
		}
	}
	prepared, err := prepare(context.Background(), bundle)
	if err != nil {
		t.Fatal(err)
	}
	if result, err := evaluatePrepared(&stepContext{after: 12}, prepared, map[string]model.TypedValue{"value": integer(7)}); !errors.Is(err, context.Canceled) || result.EngineVersion != "" {
		t.Fatal("summary bypassed cancellation or returned partial evidence", err)
	}
}

func TestCollectionsProfileKeepsIndependentFiniteWorkAndCallCeilings(t *testing.T) {
	leaf := lockDefinition(t, profileStep("test.profile-limit-leaf", 32))
	middle := lockDefinition(t, profileLoopStep(t, "test.profile-limit-middle", leaf, 64))
	root := iterationWrapper(t, middle, "until", 64)
	root.EvaluationProfile = "collections"
	root.Behavior.Nodes[0].Iteration.Trace = "summary"
	if _, issues := model.PrepareComponentBundle(root, []model.PackageLock{middle, leaf}); len(issues) != 0 {
		t.Fatal("exactly131072 operations should fit explicit profile", issues)
	}
	root.Behavior.Nodes = append(root.Behavior.Nodes, model.BehaviorNode{ID: "extra", Op: "identity", Inputs: map[string]model.BehaviorBinding{"value": output("iterate")}})
	root.Behavior.Bindings["result"] = output("extra")
	if _, issues := model.PrepareComponentBundle(root, []model.PackageLock{middle, leaf}); len(issues) == 0 || !strings.Contains(issues[0].Message, "131072 primitive") {
		t.Fatal("profile ignored its finite operation ceiling", issues)
	}
	zero := lockDefinition(t, profileStep("test.profile-call-leaf", 0))
	inner := lockDefinition(t, profileLoopStep(t, "test.profile-call-inner", zero, 64))
	outer := lockDefinition(t, profileLoopStep(t, "test.profile-call-outer", inner, 64))
	root = iterationWrapper(t, outer, "until", 8)
	root.EvaluationProfile = "collections"
	if _, issues := model.PrepareComponentBundle(root, []model.PackageLock{outer, inner, zero}); len(issues) == 0 || !strings.Contains(issues[0].Message, "32768 component") {
		t.Fatal("zero-work callbacks escaped finite call ceiling", issues)
	}
}

func profileStringBundle(t testing.TB, roots int, profiled bool) model.ComponentBundle {
	t.Helper()
	leaf := lockDefinition(t, primitiveChain("test.profile-string-leaf", "string", 0))
	middle := lockDefinition(t, callChain("test.profile-string-middle", "string", reference(leaf), 16))
	root := callChain("test.profile-string-root", "string", reference(middle), roots)
	if profiled {
		root.SchemaVersion, root.EvaluationProfile = 3, "collections"
	}
	return bundleDefinition(t, root, middle, leaf)
}

func TestCollectionsProfileByteCeilingIsOptInAndStillReturnsNoPartialSuccess(t *testing.T) {
	inputs := map[string]model.TypedValue{"value": textValue(strings.Repeat("\n", 4096))}
	if result, err := Evaluate(context.Background(), profileStringBundle(t, 8, false), inputs); !errors.Is(err, ErrLimit) || result.EngineVersion != "" {
		t.Fatal("legacy oneMiB byte bound changed", err)
	}
	result, err := Evaluate(context.Background(), profileStringBundle(t, 8, true), inputs)
	if err != nil {
		t.Fatal(err)
	}
	encoded, err := json.Marshal(result)
	if err != nil || len(encoded) <= MaxResultBytes || len(encoded) > model.BehaviorEvaluationLimits("collections").ResultBytes {
		t.Fatal("explicit profile did not permit bounded larger evidence", len(encoded), err)
	}
	if result, err := Evaluate(context.Background(), profileStringBundle(t, 32, true), inputs); !errors.Is(err, ErrLimit) || result.EngineVersion != "" {
		t.Fatal("profile byte ceiling exposed partial successful evidence", err)
	}
}
