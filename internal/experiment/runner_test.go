package experiment

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"sort"
	"strings"
	"sync"
	"testing"

	"software-studio/internal/behavior"
	"software-studio/internal/model"
	"software-studio/internal/state"
)

func grInt(v int64) model.TypedValue              { return model.TypedValue{Type: "integer", Integer: &v} }
func grBool(v bool) model.TypedValue              { return model.TypedValue{Type: "boolean", Boolean: &v} }
func grPort(name, kind string) model.BehaviorPort { return model.BehaviorPort{Name: name, Type: kind} }
func grLit(v model.TypedValue) Binding            { return Binding{Literal: &v} }
func grBehaviorLit(v model.TypedValue) model.BehaviorBinding {
	return model.BehaviorBinding{Literal: &v}
}
func grBundle(t *testing.T, p model.ComponentPackage) model.ComponentBundle {
	t.Helper()
	b, issues := model.PrepareComponentBundle(p, nil)
	if len(issues) > 0 {
		t.Fatal(issues)
	}
	return b
}
func grPackage(id, name string, inputs, outputs []model.BehaviorPort, nodes []model.BehaviorNode, bindings map[string]model.BehaviorBinding) model.ComponentPackage {
	return model.ComponentPackage{SchemaVersion: 3, ID: id, Version: "1.0.0", Name: name, Author: "Tests", License: "MIT", Kernel: "composite", Capabilities: []string{"design", "evaluate"}, Behavior: &model.Behavior{Inputs: inputs, Outputs: outputs, Nodes: nodes, Bindings: bindings}}
}
func grPrepare(t *testing.T, d Definition) DefinitionLock {
	t.Helper()
	lock, err := PrepareDefinition(context.Background(), d)
	if err != nil {
		t.Fatal(err)
	}
	return lock
}
func grBranch(t *testing.T) DefinitionLock {
	t.Helper()
	p := grPackage("test.runner.condition", "Condition", []model.BehaviorPort{grPort("value", "boolean")}, []model.BehaviorPort{grPort("result", "boolean")}, []model.BehaviorNode{{ID: "copy", Op: "identity", Inputs: map[string]model.BehaviorBinding{"value": {Input: "value"}}}}, map[string]model.BehaviorBinding{"result": {Node: "copy", Port: "result"}})
	bundle := grBundle(t, p)
	d := Definition{SchemaVersion: 1, ID: "test.runner.branch", Version: "1.0.0", Name: "Generic branch", DataContracts: []model.DataContractLock{}, Inputs: []model.BehaviorPort{grPort("flag", "boolean"), grPort("a", "integer"), grPort("b", "integer")}, Outputs: []model.BehaviorPort{grPort("value", "integer")}, Variables: []Variable{{Name: "decision", Type: "boolean", Initial: grBool(false)}}, Entry: "choose", Nodes: []Node{
		{ID: "choose", Kind: "call", Call: &Call{Bundle: bundle, Inputs: map[string]Binding{"value": {Input: "flag"}}, Assign: map[string]string{"decision": "result"}}, Branch: &Branch{Variable: "decision", Then: "left", Else: "right"}},
		{ID: "left", Kind: "end", Outputs: map[string]Binding{"value": {Input: "a"}}}, {ID: "right", Kind: "end", Outputs: map[string]Binding{"value": {Input: "b"}}},
	}, Timeline: []TimelineMapping{}}
	return grPrepare(t, d)
}
func grRequest(lock DefinitionLock) RunRequest {
	return RunRequest{Definition: lock, Inputs: map[string]model.TypedValue{"flag": grBool(true), "a": grInt(7), "b": grInt(11)}}
}
func grDrain(t *testing.T, request RunRequest) (Checkpoint, []Chunk) {
	t.Helper()
	runner, err := NewRunner(context.Background(), request.Definition)
	if err != nil {
		t.Fatal(err)
	}
	cp, err := runner.Start(context.Background(), request)
	if err != nil {
		t.Fatal(err)
	}
	chunks := []Chunk{}
	journal := map[string]state.Receipt{}
	reader := func(_ context.Context, owner, instance, id string) (state.Receipt, bool, error) {
		value, ok := journal[owner+"/"+instance+"/"+id]
		return value, ok, nil
	}
	previous := ""
	for cp.Status == "running" && len(chunks) < 100 {
		next, chunk, err := runner.Advance(context.Background(), request, cp, len(chunks), previous, reader)
		if err != nil {
			t.Fatal(err)
		}
		if err = VerifyChunk(chunk); err != nil {
			t.Fatal(err)
		}
		for _, entry := range chunk.Receipts {
			key := entry.Owner + "/" + entry.InstanceID + "/" + entry.Receipt.CommandID
			if _, exists := journal[key]; exists {
				t.Fatal("duplicate committed receipt")
			}
			journal[key] = entry.Receipt
		}
		previous = chunk.Digest
		chunks = append(chunks, chunk)
		cp = next
	}
	if cp.Status == "running" {
		t.Fatal("generic test failed to terminate")
	}
	return cp, chunks
}
func TestGenericRunnerBranchVerificationAndAbsenceOfExpectations(t *testing.T) {
	lock := grBranch(t)
	for _, flag := range []bool{true, false} {
		req := grRequest(lock)
		req.Inputs["flag"] = grBool(flag)
		want := int64(7)
		if !flag {
			want = 11
		}
		req.Expected = &Expected{Outputs: map[string]model.TypedValue{"value": grInt(want)}}
		cp, _ := grDrain(t, req)
		if cp.Status != "completed" || !cp.Verified || !cp.Passed || !reflect.DeepEqual(cp.Outputs["value"], grInt(want)) {
			t.Fatal("branch did not execute its selected terminal path", cp)
		}
	}
	req := grRequest(lock)
	cp, _ := grDrain(t, req)
	if cp.Status != "completed" || cp.Verified || cp.Passed {
		t.Fatal("no expectations must remain unverified", cp)
	}
	req.Expected = &Expected{Outputs: map[string]model.TypedValue{}, AnyOf: map[string][]model.TypedValue{}}
	cp, _ = grDrain(t, req)
	if cp.Verified || cp.Passed {
		t.Fatal("empty expectations must remain unverified")
	}
	req.Expected = &Expected{AnyOf: map[string][]model.TypedValue{"value": {grInt(9), grInt(7)}}}
	cp, _ = grDrain(t, req)
	if !cp.Verified || !cp.Passed {
		t.Fatal("valid alternative expectation was ignored")
	}
}
func TestGenericRunnerMissingInputsAndInvalidExpectations(t *testing.T) {
	lock := grBranch(t)
	runner, err := NewRunner(context.Background(), lock)
	if err != nil {
		t.Fatal(err)
	}
	cases := []RunRequest{}
	missing := grRequest(lock)
	delete(missing.Inputs, "flag")
	cases = append(cases, missing)
	wrong := grRequest(lock)
	wrong.Inputs["flag"] = grInt(1)
	cases = append(cases, wrong)
	extra := grRequest(lock)
	extra.Inputs["unknown"] = grInt(1)
	cases = append(cases, extra)
	expected := grRequest(lock)
	expected.Expected = &Expected{Outputs: map[string]model.TypedValue{"missing": grInt(1)}}
	cases = append(cases, expected)
	overlap := grRequest(lock)
	overlap.Expected = &Expected{Outputs: map[string]model.TypedValue{"value": grInt(7)}, AnyOf: map[string][]model.TypedValue{"value": {grInt(7)}}}
	cases = append(cases, overlap)
	for _, req := range cases {
		if _, err = runner.Start(context.Background(), req); err == nil {
			t.Fatal("invalid generic request was accepted", req)
		}
	}
}
func TestGenericRunnerCancellationAndResourceLimitsCannotVerifyAPrefix(t *testing.T) {
	lock := grBranch(t)
	runner, err := NewRunner(context.Background(), lock)
	if err != nil {
		t.Fatal(err)
	}
	req := grRequest(lock)
	req.Expected = &Expected{Outputs: map[string]model.TypedValue{"value": grInt(7)}}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err = runner.Start(ctx, req); !errors.Is(err, context.Canceled) {
		t.Fatal("cancelled start was accepted", err)
	}
	cp, err := runner.Start(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	before := cloneInput(cp)
	if _, _, err = runner.Advance(ctx, req, cp, 0, "", nil); !errors.Is(err, context.Canceled) {
		t.Fatal("cancelled advance returned evidence", err)
	}
	if !reflect.DeepEqual(cp, before) {
		t.Fatal("failed advance mutated its caller checkpoint")
	}
	for _, limits := range []Limits{{MaxTransitions: 1}, {MaxOperations: 255}, {MaxInvocations: 255}} {
		limited := req
		limited.Limits = limits
		result, chunks := grDrain(t, limited)
		if result.Status != "resource_limit" || result.Verified || result.Passed || len(result.Outputs) != 0 {
			t.Fatal("a resource-bounded prefix became a verified result", result)
		}
		if len(chunks) == 0 {
			t.Fatal("resource terminal checkpoint was not returned")
		}
	}
}

func grMap(t *testing.T, initial ...int64) (DefinitionLock, *model.DataTypeRef) {
	t.Helper()
	contract := model.DataContract{SchemaVersion: 1, ID: "test.runner.rows", Version: "1.0.0", Name: "Generic rows", Author: "Tests", License: "MIT", Records: []model.DataRecord{{Name: "Row", Fields: []model.DataField{{Name: "n", Type: "integer"}}}}, Entities: []model.DataEntity{}, Relationships: []model.DataRelationship{}}
	digest, err := model.DataContractDigest(contract)
	if err != nil {
		t.Fatal(err)
	}
	data := model.DataContractLock{Contract: contract, Digest: digest}
	ref := &model.DataTypeRef{ContractID: contract.ID, Version: contract.Version, Digest: digest, Record: "Row"}
	port := func(name, kind string) model.BehaviorPort {
		return model.BehaviorPort{Name: name, Type: kind, RecordRef: ref}
	}
	p := grPackage("test.runner.map-item", "Increment a generic row", []model.BehaviorPort{port("item", "record")}, []model.BehaviorPort{port("next", "record")}, []model.BehaviorNode{{ID: "field", Op: "record_get", Field: "n", Inputs: map[string]model.BehaviorBinding{"value": {Input: "item"}}}, {ID: "increment", Op: "add", Inputs: map[string]model.BehaviorBinding{"left": {Node: "field", Port: "result"}, "right": grBehaviorLit(grInt(1))}}, {ID: "record", Op: "record_make", RecordRef: ref, Inputs: map[string]model.BehaviorBinding{"n": {Node: "increment", Port: "result"}}}}, map[string]model.BehaviorBinding{"next": {Node: "record", Port: "result"}})
	p.DataContracts = []model.DataContractLock{data}
	bundle := grBundle(t, p)
	d := Definition{SchemaVersion: 1, ID: "test.runner.foreach", Version: "1.0.0", Name: "Generic collection map", DataContracts: []model.DataContractLock{data}, Inputs: []model.BehaviorPort{port("rows", "collection")}, Outputs: []model.BehaviorPort{port("mapped", "collection")}, Variables: []Variable{{Name: "result", Type: "collection", RecordRef: ref, Initial: grRows(ref, initial...)}}, Entry: "mapRows", Nodes: []Node{{ID: "mapRows", Kind: "foreach", ForEach: &ForEach{Values: Binding{Input: "rows"}, ItemInput: "item", Call: Call{Bundle: bundle, Inputs: map[string]Binding{}, Assign: map[string]string{}}, Collect: map[string]string{"result": "next"}}, Next: "end"}, {ID: "end", Kind: "end", Outputs: map[string]Binding{"mapped": {Variable: "result"}}}}, Timeline: []TimelineMapping{}}
	return grPrepare(t, d), ref
}
func grRows(ref *model.DataTypeRef, numbers ...int64) model.TypedValue {
	items := []model.TypedValue{}
	for _, n := range numbers {
		items = append(items, model.TypedValue{Type: "record", RecordRef: ref, Record: map[string]model.TypedValue{"n": grInt(n)}})
	}
	return model.TypedValue{Type: "collection", RecordRef: ref, Collection: &items}
}
func TestGenericRunnerForEachEmptyAndChunkedCollection(t *testing.T) {
	lock, ref := grMap(t, 99)
	for _, size := range []int{1, 64} {
		req := RunRequest{Definition: lock, Inputs: map[string]model.TypedValue{"rows": grRows(ref, 1, 2, 3)}, Expected: &Expected{Outputs: map[string]model.TypedValue{"mapped": grRows(ref, 2, 3, 4)}}, Limits: Limits{ChunkTransitions: size}}
		cp, _ := grDrain(t, req)
		if cp.Status != "completed" || !cp.Passed {
			t.Fatal("foreach lost results across chunks", cp)
		}
	}
	req := RunRequest{Definition: lock, Inputs: map[string]model.TypedValue{"rows": grRows(ref)}, Expected: &Expected{Outputs: map[string]model.TypedValue{"mapped": grRows(ref)}}}
	cp, emptyChunks := grDrain(t, req)
	if !cp.Passed {
		t.Fatal("empty foreach did not return its empty result")
	}
	recordedReset := false
	for _, chunk := range emptyChunks {
		for _, step := range chunk.Steps {
			if step.NodeID == "mapRows" {
				recordedReset = reflect.DeepEqual(step.Assignments["result"], grRows(ref))
			}
		}
	}
	if !recordedReset {
		t.Fatal("empty foreach reset is absent from its recorded assignments")
	}
	req.Limits = Limits{MaxOperations: 1, MaxInvocations: 1}
	cp, _ = grDrain(t, req)
	if cp.Status != "completed" || !cp.Passed || cp.Operations != 0 || cp.Invocations != 0 {
		t.Fatal("empty foreach reserved work for a callback that does not execute", cp)
	}
}
func TestGenericRunnerRejectsMalformedResumptionState(t *testing.T) {
	lock, ref := grMap(t)
	runner, err := NewRunner(context.Background(), lock)
	if err != nil {
		t.Fatal(err)
	}
	req := RunRequest{Definition: lock, Inputs: map[string]model.TypedValue{"rows": grRows(ref, 1, 2, 3)}, Expected: &Expected{Outputs: map[string]model.TypedValue{"mapped": grRows(ref)}}}
	base, err := runner.Start(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	for _, cursor := range []int{4, 128} {
		cp := cloneInput(base)
		cp.Cursors["mapRows"] = cursor
		if after, _, err := runner.Advance(context.Background(), req, cp, 0, "", nil); err == nil {
			t.Fatalf("foreach cursor%d beyond input length accepted; status=%s verified=%t passed=%t", cursor, after.Status, after.Verified, after.Passed)
		}
	}
	broken := cloneInput(base)
	broken.Cursors["mapRows"] = 2
	broken.Variables["result"] = grRows(ref, 2)
	if _, _, err = runner.Advance(context.Background(), req, broken, 0, "", nil); err == nil {
		t.Fatal("collection cursor disagreed with collected result length")
	}
	branch := grBranch(t)
	branchRunner, err := NewRunner(context.Background(), branch)
	if err != nil {
		t.Fatal(err)
	}
	request := grRequest(branch)
	request.Limits = Limits{MaxOperations: 1}
	cp, err := branchRunner.Start(context.Background(), request)
	if err != nil {
		t.Fatal(err)
	}
	cp.Verified = true
	cp.Passed = true
	cp.Outputs["value"] = grInt(7)
	if after, _, err := branchRunner.Advance(context.Background(), request, cp, 0, "", nil); err == nil {
		t.Fatalf("running checkpoint carried terminal verification into %s: verified=%t passed=%t", after.Status, after.Verified, after.Passed)
	}
}
func TestGenericRunnerFailureArtifactsUseStableExpectationOrdering(t *testing.T) {
	d := grBranch(t).Definition
	d.Outputs = []model.BehaviorPort{}
	bindings := map[string]Binding{}
	expected := map[string]model.TypedValue{}
	for i := 0; i < 8; i++ {
		name := fmt.Sprintf("value%d", i)
		d.Outputs = append(d.Outputs, grPort(name, "integer"))
		bindings[name] = grLit(grInt(0))
		expected[name] = grInt(1)
	}
	d.Nodes[1].Outputs = bindings
	d.Nodes[2].Outputs = bindings
	lock := grPrepare(t, d)
	request := grRequest(lock)
	request.Expected = &Expected{Outputs: expected}
	previous := ""
	for i := 0; i < 16; i++ {
		cp, chunks := grDrain(t, request)
		if !cp.Verified || cp.Passed || len(cp.Issues) != 8 {
			t.Fatal("failed expectations lost verification semantics")
		}
		paths := []string{}
		for _, issue := range cp.Issues {
			paths = append(paths, issue.Path)
		}
		if !sort.StringsAreSorted(paths) {
			t.Fatal("expectation issue order is not deterministic", paths)
		}
		digest := chunks[len(chunks)-1].Digest
		if previous != "" && digest != previous {
			t.Fatal("identical failed runs produced different sealed artifacts")
		}
		previous = digest
	}
}

func TestGenericTimelineDoesNotClassifyOneInactiveCallAsIdleOverExecution(t *testing.T) {
	ref := model.ComponentRef{PackageID: "test.runner.execution", Version: "1.0.0", Digest: "a"}
	item := model.TypedValue{Type: "record", Record: map[string]model.TypedValue{"id": grInt(1)}}
	mapping := TimelineMapping{Owner: "owner", ClockSlot: "now", Component: ref, ActivityOutput: "executed", ItemInput: "item", IdentityFields: []string{"id"}, LaneInput: "lane", StartInput: "now", Duration: 1}
	p := &prepared{lock: DefinitionLock{Definition: Definition{Timeline: []TimelineMapping{mapping}}}}
	events := []behavior.Event{}
	for i, active := range []bool{false, true} {
		path := fmt.Sprint("call", i)
		events = append(events, behavior.Event{Kind: "component_enter", Path: path, Component: &ref, Inputs: map[string]model.TypedValue{"item": item, "lane": grInt(1), "now": grInt(0)}}, behavior.Event{Kind: "component_exit", Path: path, Component: &ref, Outputs: map[string]model.TypedValue{"executed": grBool(active)}})
	}
	step := state.StepResult{Status: "committed", Before: map[string]model.TypedValue{"now": grInt(0)}, After: map[string]model.TypedValue{"now": grInt(1)}, Decision: &behavior.Result{Events: events}}
	activities := extractActivities(p, "owner", 0, step)
	active := 0
	for _, a := range activities {
		if a.Kind == "idle" {
			t.Fatal("inactive candidate call fabricated idle over an observed execution", activities)
		}
		if a.Kind == "execution" {
			active++
		}
	}
	if active != 1 {
		t.Fatal("lost recorded execution", activities)
	}
}

func grCounter(t *testing.T, complete bool) model.StateMachineLock {
	t.Helper()
	p := grPackage(fmt.Sprintf("test.runner.counter-%t", complete), "Generic counter decision", []model.BehaviorPort{grPort("count", "integer"), grPort("amount", "integer")}, []model.BehaviorPort{grPort("next", "integer"), grPort("accepted", "boolean"), grPort("done", "boolean"), grPort("complete", "boolean")}, []model.BehaviorNode{{ID: "next", Op: "add", Inputs: map[string]model.BehaviorBinding{"left": {Input: "count"}, "right": {Input: "amount"}}}, {ID: "done", Op: "less_or_equal", Inputs: map[string]model.BehaviorBinding{"left": grBehaviorLit(grInt(3)), "right": {Node: "next", Port: "result"}}}}, map[string]model.BehaviorBinding{"next": {Node: "next", Port: "result"}, "accepted": grBehaviorLit(grBool(true)), "done": {Node: "done", Port: "result"}, "complete": grBehaviorLit(grBool(complete))})
	bundle := grBundle(t, p)
	machine := model.StateMachine{SchemaVersion: 1, ID: fmt.Sprintf("test.runner.machine-%t", complete), Version: "1.0.0", Name: "Generic counter", Author: "Tests", License: "MIT", DataContracts: []model.DataContractLock{}, State: []model.StateSlot{{Name: "count", Type: "integer", Durability: "durable", Initial: grInt(0)}}, Effects: []model.StateEffect{{Name: "changed", Payload: []model.BehaviorPort{grPort("value", "integer")}}}, Commands: []model.StateCommand{{Name: "add", Inputs: []model.BehaviorPort{grPort("delta", "integer")}, Outputs: []model.BehaviorPort{grPort("value", "integer"), grPort("done", "boolean"), grPort("complete", "boolean"), grPort("accepted", "boolean")}, Decision: bundle, Bindings: map[string]model.StateBinding{"count": {State: "count"}, "amount": {Input: "delta"}}, AcceptedOutput: "accepted", Writes: map[string]string{"count": "next"}, Results: map[string]string{"value": "next", "done": "done", "complete": "complete", "accepted": "accepted"}, Effects: []model.StateEffectBinding{{Effect: "changed", WhenOutput: "accepted", Payload: map[string]string{"value": "next"}}}}}}
	digest, err := model.StateMachineDigest(machine)
	if err != nil {
		t.Fatal(err)
	}
	return model.StateMachineLock{Machine: machine, Digest: digest}
}
func grRepeat(t *testing.T, complete bool, max int, initialDone bool) DefinitionLock {
	t.Helper()
	machine := grCounter(t, complete)
	d := Definition{SchemaVersion: 1, ID: "test.runner.repeat", Version: "1.0.0", Name: "Generic bounded command repetition", DataContracts: []model.DataContractLock{}, Inputs: []model.BehaviorPort{}, Outputs: []model.BehaviorPort{grPort("value", "integer")}, Variables: []Variable{{Name: "value", Type: "integer", Initial: grInt(0)}, {Name: "done", Type: "boolean", Initial: grBool(initialDone)}}, Entry: "owner", Nodes: []Node{{ID: "owner", Kind: "owner", Owner: &Owner{ID: "counter", Machine: machine, Initial: map[string]Binding{"count": grLit(grInt(0))}}, Next: "repeat"}, {ID: "repeat", Kind: "repeat", Repeat: &Repeat{Command: Command{Owner: "counter", Command: "add", Inputs: map[string]Binding{"delta": grLit(grInt(1))}, Assign: map[string]string{"value": "value", "done": "done"}, RequireCompleteOutput: "complete"}, Until: "done", MaxCommands: max}, Next: "end"}, {ID: "end", Kind: "end", Outputs: map[string]Binding{"value": {Variable: "value"}}}}, Timeline: []TimelineMapping{}}
	return grPrepare(t, d)
}
func TestGenericRunnerRepeatStopsOrReportsExhaustionWithoutFalseVerification(t *testing.T) {
	for _, size := range []int{1, 64} {
		request := RunRequest{Definition: grRepeat(t, true, 3, false), Inputs: map[string]model.TypedValue{}, Expected: &Expected{Outputs: map[string]model.TypedValue{"value": grInt(3)}}, Limits: Limits{ChunkTransitions: size}}
		cp, chunks := grDrain(t, request)
		if cp.Status != "completed" || !cp.Verified || !cp.Passed || cp.Owners["counter"].State.Instances[0].Revision != 3 {
			t.Fatal("bounded repetition lost its stop condition", cp)
		}
		receipts, effects := 0, 0
		for _, chunk := range chunks {
			receipts += len(chunk.Receipts)
			effects += len(chunk.Effects)
		}
		if receipts != 3 || effects != 3 {
			t.Fatal("command repetition lost its journals", receipts, effects)
		}
	}
	request := RunRequest{Definition: grRepeat(t, true, 2, false), Inputs: map[string]model.TypedValue{}, Expected: &Expected{Outputs: map[string]model.TypedValue{"value": grInt(2)}}}
	cp, _ := grDrain(t, request)
	if cp.Status != "resource_limit" || cp.Verified || cp.Passed || cp.Owners["counter"].State.Instances[0].Revision != 2 {
		t.Fatal("repeat exhaustion falsely verified a prefix", cp)
	}
	request = RunRequest{Definition: grRepeat(t, false, 3, false), Inputs: map[string]model.TypedValue{}, Expected: &Expected{Outputs: map[string]model.TypedValue{"value": grInt(1)}}}
	cp, _ = grDrain(t, request)
	if cp.Status != "inconclusive" || cp.Verified || cp.Passed || cp.Owners["counter"].State.Instances[0].Revision != 1 {
		t.Fatal("model-reported incomplete work became a verified end", cp)
	}
	request = RunRequest{Definition: grRepeat(t, true, 3, true), Inputs: map[string]model.TypedValue{}, Expected: &Expected{Outputs: map[string]model.TypedValue{"value": grInt(0)}}}
	cp, chunks := grDrain(t, request)
	if !cp.Passed || cp.Owners["counter"].State.Instances[0].Revision != 0 {
		t.Fatal("already satisfied stop condition issued work")
	}
	for _, chunk := range chunks {
		if len(chunk.Receipts) > 0 || len(chunk.Effects) > 0 {
			t.Fatal("zero-iteration repeat fabricated command journals")
		}
	}
}
func TestGenericRunnerMultipleOwnersRemainIndependentAndArtifactsDeterministic(t *testing.T) {
	machine := grCounter(t, true)
	d := Definition{SchemaVersion: 1, ID: "test.runner.owners", Version: "1.0.0", Name: "Independent generic owners", DataContracts: []model.DataContractLock{}, Inputs: []model.BehaviorPort{}, Outputs: []model.BehaviorPort{grPort("leftValue", "integer"), grPort("rightValue", "integer")}, Variables: []Variable{{Name: "leftValue", Type: "integer", Initial: grInt(0)}, {Name: "rightValue", Type: "integer", Initial: grInt(0)}}, Entry: "leftOwner", Nodes: []Node{{ID: "leftOwner", Kind: "owner", Owner: &Owner{ID: "left", Machine: machine, Initial: map[string]Binding{"count": grLit(grInt(0))}}, Next: "rightOwner"}, {ID: "rightOwner", Kind: "owner", Owner: &Owner{ID: "right", Machine: machine, Initial: map[string]Binding{"count": grLit(grInt(10))}}, Next: "rightStep"}, {ID: "rightStep", Kind: "command", Command: &Command{Owner: "right", Command: "add", Inputs: map[string]Binding{"delta": grLit(grInt(2))}, Assign: map[string]string{"rightValue": "value"}, RequireCompleteOutput: "complete"}, Next: "leftStep"}, {ID: "leftStep", Kind: "command", Command: &Command{Owner: "left", Command: "add", Inputs: map[string]Binding{"delta": grLit(grInt(1))}, Assign: map[string]string{"leftValue": "value"}, RequireCompleteOutput: "complete"}, Next: "end"}, {ID: "end", Kind: "end", Outputs: map[string]Binding{"leftValue": {Variable: "leftValue"}, "rightValue": {Variable: "rightValue"}}}}, Timeline: []TimelineMapping{}}
	lock := grPrepare(t, d)
	request := RunRequest{Definition: lock, Inputs: map[string]model.TypedValue{}, Expected: &Expected{Outputs: map[string]model.TypedValue{"leftValue": grInt(1), "rightValue": grInt(12)}}}
	previous := ""
	for i := 0; i < 16; i++ {
		cp, chunks := grDrain(t, request)
		if !cp.Passed || len(cp.Owners) != 2 {
			t.Fatal("one owner corrupted another", cp)
		}
		for _, owner := range cp.Owners {
			if owner.State.Instances[0].Revision != 1 || owner.State.Instances[0].ReceiptCount != 1 || owner.State.Instances[0].EffectCount != 1 {
				t.Fatal("owner journals were mixed", owner)
			}
		}
		last := chunks[len(chunks)-1]
		if len(last.Effects) != 2 || last.Effects[0].Owner == last.Effects[1].Owner {
			t.Fatal("independent effect intents lost")
		}
		if previous != "" && last.Digest != previous {
			t.Fatal("identical multiple-owner runs produced nondeterministic artifacts")
		}
		previous = last.Digest
	}
}

func TestGenericRunnerRejectsMutatingForEachSourceAndIncorrectBindings(t *testing.T) {
	lock, ref := grMap(t, 1, 2, 3)
	mutating := cloneInput(lock.Definition)
	mutating.Nodes[0].ForEach.Values = Binding{Variable: "result"}
	if _, err := PrepareDefinition(context.Background(), mutating); err == nil {
		t.Fatal("foreach may not collect into its own traversed variable")
	}
	branch := grBranch(t).Definition
	broken := cloneInput(branch)
	broken.Nodes[0].Call.Inputs["value"] = Binding{Input: "flag", Variable: "decision"}
	if _, err := PrepareDefinition(context.Background(), broken); err == nil {
		t.Fatal("binding with two sources was accepted")
	}
	broken = cloneInput(branch)
	broken.Nodes[0].Branch.Variable = "missing"
	if _, err := PrepareDefinition(context.Background(), broken); err == nil {
		t.Fatal("unknown branch condition was accepted")
	}
	// Identical fields do not make two nominal contracts interchangeable.
	wrong := cloneInput(lock.Definition)
	bundle := wrong.Nodes[0].ForEach.Call.Bundle
	p := rootPackage(bundle)
	data := p.DataContracts[0]
	data.Contract.ID = "test.runner.other-rows"
	digest, err := model.DataContractDigest(data.Contract)
	if err != nil {
		t.Fatal(err)
	}
	data.Digest = digest
	other := *ref
	other.ContractID = data.Contract.ID
	other.Digest = digest
	p.DataContracts = []model.DataContractLock{data}
	p.Behavior.Inputs[0].RecordRef = &other
	p.Behavior.Outputs[0].RecordRef = &other
	p.Behavior.Nodes[2].RecordRef = &other
	wrong.Nodes[0].ForEach.Call.Bundle = grBundle(t, p)
	if _, err = PrepareDefinition(context.Background(), wrong); err == nil {
		t.Fatal("foreach silently coerced a different exact record identity")
	}
}
func TestGenericRunnerConcurrentCasesShareNoVariables(t *testing.T) {
	lock, ref := grMap(t)
	runner, err := NewRunner(context.Background(), lock)
	if err != nil {
		t.Fatal(err)
	}
	var group sync.WaitGroup
	failures := make(chan error, 16)
	for i := int64(0); i < 16; i++ {
		group.Add(1)
		go func(n int64) {
			defer group.Done()
			request := RunRequest{Definition: lock, Inputs: map[string]model.TypedValue{"rows": grRows(ref, n, n+1, n+2)}, Expected: &Expected{Outputs: map[string]model.TypedValue{"mapped": grRows(ref, n+1, n+2, n+3)}}}
			cp, err := runner.Start(context.Background(), request)
			if err != nil {
				failures <- err
				return
			}
			cp, _, err = runner.Advance(context.Background(), request, cp, 0, "", nil)
			if err != nil {
				failures <- err
				return
			}
			if cp.Status != "completed" || !cp.Verified || !cp.Passed {
				failures <- fmt.Errorf("case%d inherited another case's variables", n)
			}
		}(i)
	}
	group.Wait()
	close(failures)
	for err := range failures {
		t.Error(err)
	}
}
func TestGenericRunnerInitialVariablesFitTheirOwnCheckpointBudget(t *testing.T) {
	contract := model.DataContract{SchemaVersion: 1, ID: "test.runner.payloads", Version: "1.0.0", Name: "Payload rows", Author: "Tests", License: "MIT", Records: []model.DataRecord{{Name: "Payload", Fields: []model.DataField{{Name: "text", Type: "string"}}}}, Entities: []model.DataEntity{}, Relationships: []model.DataRelationship{}}
	digest, err := model.DataContractDigest(contract)
	if err != nil {
		t.Fatal(err)
	}
	ref := &model.DataTypeRef{ContractID: contract.ID, Version: contract.Version, Digest: digest, Record: "Payload"}
	text := strings.Repeat("x", 4096)
	rows := []model.TypedValue{}
	for i := 0; i < 8; i++ {
		rows = append(rows, model.TypedValue{Type: "record", RecordRef: ref, Record: map[string]model.TypedValue{"text": {Type: "string", String: &text}}})
	}
	value := model.TypedValue{Type: "collection", RecordRef: ref, Collection: &rows}
	d := Definition{SchemaVersion: 1, ID: "test.runner.initial-budget", Version: "1.0.0", Name: "Aggregate initial context", DataContracts: []model.DataContractLock{{Contract: contract, Digest: digest}}, Inputs: []model.BehaviorPort{}, Outputs: []model.BehaviorPort{grPort("value", "integer")}, Entry: "end", Nodes: []Node{{ID: "end", Kind: "end", Outputs: map[string]Binding{"value": grLit(grInt(0))}}}, Timeline: []TimelineMapping{}}
	for i := 0; i < 12; i++ {
		d.Variables = append(d.Variables, Variable{Name: fmt.Sprintf("rows%d", i), Type: "collection", RecordRef: ref, Initial: value})
	}
	lock, err := PrepareDefinition(context.Background(), d)
	if err != nil {
		return
	}
	runner, err := NewRunner(context.Background(), lock)
	if err != nil {
		return
	}
	if cp, err := runner.Start(context.Background(), RunRequest{Definition: lock, Inputs: map[string]model.TypedValue{}}); err == nil {
		t.Fatalf("Start returned an oversized checkpoint that Advance cannot admit: %d variables", len(cp.Variables))
	}
}
func TestGenericRunnerErrorsDiscardEarlierInChunkProposals(t *testing.T) {
	lock, ref := grMap(t, 99)
	runner, err := NewRunner(context.Background(), lock)
	if err != nil {
		t.Fatal(err)
	}
	request := RunRequest{Definition: lock, Inputs: map[string]model.TypedValue{"rows": grRows(ref, 0, model.MaxBehaviorInteger)}}
	cp, err := runner.Start(context.Background(), request)
	if err != nil {
		t.Fatal(err)
	}
	before := cloneInput(cp)
	after, chunk, err := runner.Advance(context.Background(), request, cp, 0, "", nil)
	if err == nil {
		t.Fatal("overflowing second callback produced a successful partial result")
	}
	if !reflect.DeepEqual(cp, before) || after.DefinitionDigest != "" || len(chunk.Steps) != 0 {
		t.Fatal("failed chunk leaked a partial proposal")
	}
}

func TestGenericRunnerReturnedLiteralOutputsCannotMutatePinnedDefinition(t *testing.T) {
	d := Definition{SchemaVersion: 1, ID: "test.runner.literal-isolation", Version: "1.0.0", Name: "Independent literal output", DataContracts: []model.DataContractLock{}, Inputs: []model.BehaviorPort{}, Outputs: []model.BehaviorPort{grPort("value", "integer")}, Variables: []Variable{}, Entry: "end", Nodes: []Node{{ID: "end", Kind: "end", Outputs: map[string]Binding{"value": grLit(grInt(7))}}}, Timeline: []TimelineMapping{}}
	lock := grPrepare(t, d)
	runner, err := NewRunner(context.Background(), lock)
	if err != nil {
		t.Fatal(err)
	}
	request := RunRequest{Definition: lock, Inputs: map[string]model.TypedValue{}, Expected: &Expected{Outputs: map[string]model.TypedValue{"value": grInt(7)}}}
	cp, err := runner.Start(context.Background(), request)
	if err != nil {
		t.Fatal(err)
	}
	cp, _, err = runner.Advance(context.Background(), request, cp, 0, "", nil)
	if err != nil || !cp.Passed {
		t.Fatal("initial constant was not evaluated", err)
	}
	*cp.Outputs["value"].Integer = 999
	second, err := runner.Start(context.Background(), request)
	if err != nil {
		t.Fatal(err)
	}
	second, _, err = runner.Advance(context.Background(), request, second, 0, "", nil)
	if err != nil || !second.Passed || *second.Outputs["value"].Integer != 7 {
		t.Fatal("returned output mutated the exact pinned model for later independent cases", second.Outputs, err)
	}
}

func TestGenericRunnerConcurrentOwnedStateCasesRemainIndependent(t *testing.T) {
	lock := grRepeat(t, true, 3, false)
	runner, err := NewRunner(context.Background(), lock)
	if err != nil {
		t.Fatal(err)
	}
	var group sync.WaitGroup
	failures := make(chan error, 16)
	for i := 0; i < 16; i++ {
		group.Add(1)
		go func(n int) {
			defer group.Done()
			request := RunRequest{Definition: lock, Inputs: map[string]model.TypedValue{}, Expected: &Expected{Outputs: map[string]model.TypedValue{"value": grInt(3)}}}
			cp, err := runner.Start(context.Background(), request)
			if err != nil {
				failures <- err
				return
			}
			cp, chunk, err := runner.Advance(context.Background(), request, cp, 0, "", nil)
			if err != nil {
				failures <- err
				return
			}
			if cp.Status != "completed" || !cp.Verified || !cp.Passed || cp.Owners["counter"].State.Instances[0].Revision != 3 || len(chunk.Receipts) != 3 || len(chunk.Effects) != 3 {
				failures <- fmt.Errorf("owned case%d shared another case's values or journals", n)
			}
		}(i)
	}
	group.Wait()
	close(failures)
	for err := range failures {
		t.Error(err)
	}
}
