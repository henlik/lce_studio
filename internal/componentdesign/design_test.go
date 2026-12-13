package componentdesign_test

import (
	"context"
	"encoding/json"
	"os"
	"reflect"
	"strings"
	"testing"

	"software-studio/internal/behavior"
	"software-studio/internal/componentdesign"
	"software-studio/internal/model"
)

func integer(n int64) model.TypedValue { return model.TypedValue{Type: "integer", Integer: &n} }
func body(t *testing.T, value any) json.RawMessage {
	t.Helper()
	encoded, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return encoded
}
func copyDocument(t *testing.T, document componentdesign.Document) componentdesign.Document {
	t.Helper()
	var copy componentdesign.Document
	if err := json.Unmarshal(body(t, document), &copy); err != nil {
		t.Fatal(err)
	}
	return copy
}
func endpoint(child, slot, direction, port string) *componentdesign.Endpoint {
	return &componentdesign.Endpoint{Child: child, Slot: slot, Interface: direction, Port: port}
}
func boundary(input, output *componentdesign.Endpoint) []componentdesign.Port {
	return []componentdesign.Port{{Name: "value", Direction: "input", Type: "integer", Binding: input}, {Name: "result", Direction: "output", Type: "integer", Binding: output}}
}
func declarationPorts() []componentdesign.Port { return boundary(nil, nil) }

// The leaf's behavior is authored bottom-up; its expected values below are
// independently specified rather than captured from a successful evaluation.
func incrementBundle(t *testing.T) model.ComponentBundle {
	t.Helper()
	p := model.ComponentPackage{SchemaVersion: 2, ID: "test.increment-behavior", Version: "1.0.0", Name: "Increment rule", Author: "Acceptance author", License: "MIT", Kernel: "composite", Capabilities: []string{"design", "evaluate"},
		Behavior: &model.Behavior{Inputs: []model.BehaviorPort{{Name: "value", Type: "integer"}}, Outputs: []model.BehaviorPort{{Name: "result", Type: "integer"}},
			Nodes: []model.BehaviorNode{{ID: "increment", Op: "add", Inputs: map[string]model.BehaviorBinding{"left": {Input: "value"}, "right": {Literal: ptrValue(integer(1))}}}}, Bindings: map[string]model.BehaviorBinding{"result": {Node: "increment", Port: "result"}}}}
	bundle, issues := model.PrepareComponentBundle(p, nil)
	if len(issues) != 0 {
		t.Fatal(issues)
	}
	return bundle
}
func ptrValue(v model.TypedValue) *model.TypedValue { return &v }
func leafDefinition(t *testing.T) componentdesign.Definition {
	return componentdesign.Definition{ID: "test.leaf", Version: "1.0.0", Name: "Increment component", Ports: boundary(endpoint("", "rule", "inputs", "value"), endpoint("", "rule", "outputs", "result")),
		Aspects: []componentdesign.Aspect{{Slot: "rule", Kind: "component", Body: body(t, map[string]any{"bundle": incrementBundle(t)})}}, Children: []componentdesign.Child{}, Connections: []componentdesign.Connection{},
		Tests: []model.BehaviorCase{{Name: "Leaf adds one", Inputs: map[string]model.TypedValue{"value": integer(3)}, Expected: map[string]model.TypedValue{"result": integer(4)}}}}
}
func pureDocument(t *testing.T) componentdesign.Document {
	t.Helper()
	leaf := leafDefinition(t)
	middle := componentdesign.Definition{ID: "test.middle", Version: "1.0.0", Name: "Reusable middle", Ports: boundary(endpoint("leafInstance", "", "inputs", "value"), endpoint("leafInstance", "", "outputs", "result")),
		Children: []componentdesign.Child{{ID: "leafInstance", Name: "Leaf occurrence", DefinitionID: leaf.ID, Ports: declarationPorts()}}, Aspects: []componentdesign.Aspect{}, Connections: []componentdesign.Connection{},
		Tests: []model.BehaviorCase{{Name: "Middle independently adds one", Inputs: map[string]model.TypedValue{"value": integer(4)}, Expected: map[string]model.TypedValue{"result": integer(5)}}}}
	root := componentdesign.Definition{ID: "test.root", Version: "1.0.0", Name: "Two independent occurrences", Ports: []componentdesign.Port{
		{Name: "left", Direction: "input", Type: "integer", Binding: endpoint("first", "", "inputs", "value")},
		{Name: "right", Direction: "input", Type: "integer", Binding: endpoint("second", "", "inputs", "value")},
		{Name: "leftResult", Direction: "output", Type: "integer", Binding: endpoint("first", "", "outputs", "result")},
		{Name: "rightResult", Direction: "output", Type: "integer", Binding: endpoint("second", "", "outputs", "result")}},
		Children: []componentdesign.Child{{ID: "first", Name: "First middle instance", DefinitionID: middle.ID, Ports: declarationPorts()}, {ID: "second", Name: "Second middle instance", DefinitionID: middle.ID, Ports: declarationPorts()}}, Aspects: []componentdesign.Aspect{}, Connections: []componentdesign.Connection{},
		Tests: []model.BehaviorCase{{Name: "Different inputs stay independent", Inputs: map[string]model.TypedValue{"left": integer(3), "right": integer(7)}, Expected: map[string]model.TypedValue{"leftResult": integer(4), "rightResult": integer(8)}}, {Name: "Zero and larger input retain separate occurrences", Inputs: map[string]model.TypedValue{"left": integer(0), "right": integer(11)}, Expected: map[string]model.TypedValue{"leftResult": integer(1), "rightResult": integer(12)}}}}
	return componentdesign.Document{SchemaVersion: 1, Root: root.ID, Definitions: []componentdesign.Definition{root, middle, leaf}}
}
func prepared(t *testing.T, document componentdesign.Document) model.ComponentBundle {
	t.Helper()
	result := componentdesign.Prepare(document)
	if !result.Check.DraftValid || !result.Check.ReadyToRun || result.Bundle == nil {
		t.Fatalf("design did not lower to an executable pure bundle: %+v", result.Check)
	}
	if issues := model.ValidateComponentBundle(*result.Bundle); len(issues) != 0 {
		t.Fatal("lowering bypassed the existing strict bundle validator", issues)
	}
	return *result.Bundle
}
func assertNotRunnable(t *testing.T, document componentdesign.Document) componentdesign.CheckResult {
	t.Helper()
	result := componentdesign.Prepare(document)
	if result.Check.ReadyToRun || result.Bundle != nil {
		t.Fatalf("incomplete or unsupported design produced an executable bundle: %+v", result.Check)
	}
	if len(result.Check.Issues) == 0 {
		t.Fatal("a blocked design needs an actionable readiness issue")
	}
	return result.Check
}

func TestTopDownPlaceholderResolvesWithoutReplacingItsOccurrence(t *testing.T) {
	leaf := leafDefinition(t)
	root := componentdesign.Definition{ID: "test.top-down", Version: "1.0.0", Name: "Top-down boundary", Ports: boundary(endpoint("implementation", "", "inputs", "value"), endpoint("implementation", "", "outputs", "result")), Children: []componentdesign.Child{{ID: "implementation", Name: "Unresolved increment", Ports: declarationPorts(), Editor: map[string]any{"position": map[string]any{"x": 120, "y": 80}}}}, Aspects: []componentdesign.Aspect{}, Connections: []componentdesign.Connection{}}
	document := componentdesign.Document{SchemaVersion: 1, Root: root.ID, Definitions: []componentdesign.Definition{root}}
	check := assertNotRunnable(t, document)
	if !check.DraftValid || check.ReadyToPublish {
		t.Fatalf("a declared unresolved child is a valid draft, not a publishable definition: %+v", check)
	}
	found := false
	for _, instance := range check.Instances {
		found = found || (instance.Placeholder && len(instance.Path) > 0 && instance.Path[len(instance.Path)-1] == "implementation")
	}
	if !found {
		t.Fatal("readiness did not identify the unresolved occurrence", check.Instances)
	}
	before := copyDocument(t, document)
	document.Definitions[0].Children[0].DefinitionID = leaf.ID
	document.Definitions = append(document.Definitions, leaf)
	bundle := prepared(t, document)
	out, err := behavior.Evaluate(context.Background(), bundle, map[string]model.TypedValue{"value": integer(9)})
	if err != nil || !reflect.DeepEqual(out.Outputs, map[string]model.TypedValue{"result": integer(10)}) {
		t.Fatal("bottom-up resolution did not connect the original top-down boundary", out, err)
	}
	child, original := document.Definitions[0].Children[0], before.Definitions[0].Children[0]
	if child.ID != original.ID || !reflect.DeepEqual(child.Ports, original.Ports) || string(body(t, child.Editor)) != string(body(t, original.Editor)) || !reflect.DeepEqual(document.Definitions[0].Ports, before.Definitions[0].Ports) {
		t.Fatal("resolving a child replaced its occurrence, boundary or layout")
	}
}

func TestThreeLevelsReuseOneDefinitionAcrossIndependentOccurrencesAndTests(t *testing.T) {
	document := pureDocument(t)
	before := string(body(t, document))
	bundle := prepared(t, document)
	out, err := behavior.Evaluate(context.Background(), bundle, document.Definitions[0].Tests[0].Inputs)
	if err != nil || !reflect.DeepEqual(out.Outputs, map[string]model.TypedValue{"leftResult": integer(4), "rightResult": integer(8)}) {
		t.Fatal("reused definitions mixed occurrence inputs or outputs", out, err)
	}
	locks := map[string]bool{}
	leafLocks := 0
	for _, lock := range bundle.Packages {
		key := lock.Package.ID + "@" + lock.Package.Version
		if locks[key] {
			t.Fatal("reused definition was duplicated in the portable closure", key)
		}
		locks[key] = true
		if lock.Package.ID == "test.increment-behavior" {
			leafLocks++
		}
	}
	if leafLocks != 1 {
		t.Fatal("the reusable leaf behavior must be pinned exactly once", leafLocks)
	}
	paths := map[string]bool{}
	for _, event := range out.Events {
		if event.Kind == "primitive" && event.Op == "add" {
			paths[event.Path] = true
		}
	}
	if len(paths) != 2 {
		t.Fatal("reused leaf did not execute at two distinct invocation paths", paths)
	}
	first, second := false, false
	for path := range paths {
		first = first || strings.Contains(path, "/first/")
		second = second || strings.Contains(path, "/second/")
	}
	if !first || !second {
		t.Fatal("execution paths lost child occurrence identity", paths)
	}
	for _, definition := range document.Definitions {
		local := copyDocument(t, document)
		local.Root = definition.ID
		result, err := behavior.Test(context.Background(), prepared(t, local))
		if err != nil || !result.Passed || len(result.Cases) != len(definition.Tests) {
			t.Fatalf("independent testbench for %s failed: %+v %v", definition.ID, result, err)
		}
	}
	bad := copyDocument(t, document)
	bad.Root = "test.leaf"
	bad.Definitions[2].Tests[0].Expected["result"] = integer(999)
	verdict, err := behavior.Test(context.Background(), prepared(t, bad))
	if err != nil || verdict.Passed {
		t.Fatal("tests derived their expected value from execution instead of the independent oracle", verdict, err)
	}
	if string(body(t, document)) != before {
		t.Fatal("preparation/execution mutated the authoring document")
	}
}

func TestEditorMetadataDoesNotChangeSemanticIdentityOrLowering(t *testing.T) {
	original := pureDocument(t)
	changed := copyDocument(t, original)
	changed.Editor = map[string]any{"selectedPath": []string{"first", "leafInstance"}}
	changed.Definitions[0].Editor = map[string]any{"viewport": map[string]any{"x": 5, "zoom": .75}}
	changed.Definitions[0].Children[0].Editor = map[string]any{"position": map[string]any{"x": 700, "y": 30}}
	if componentdesign.Check(original).DocumentHash != componentdesign.Check(changed).DocumentHash {
		t.Fatal("selection or layout changed semantic document identity")
	}
	if !reflect.DeepEqual(prepared(t, original), prepared(t, changed)) {
		t.Fatal("editor metadata changed executable artifacts")
	}
}

func TestPortableAcceptanceFixtureRunsIndependentRootExpectations(t *testing.T) {
	encoded, err := os.ReadFile("testdata/reused-hierarchy.json")
	if err != nil {
		t.Fatal(err)
	}
	var document componentdesign.Document
	if err := json.Unmarshal(encoded, &document); err != nil {
		t.Fatal(err)
	}
	bundle := prepared(t, document)
	report, err := behavior.Test(context.Background(), bundle)
	if err != nil || !report.Passed || len(report.Cases) != 2 {
		t.Fatal("portable browser/API fixture lost its independent root cases", report, err)
	}
	for _, tc := range report.Cases {
		if !reflect.DeepEqual(tc.Actual, tc.Expected) {
			t.Fatal(tc)
		}
	}
}

func TestPublicInputCanFanOutToDistinctOwnedOccurrences(t *testing.T) {
	for _, throughConnections := range []bool{false, true} {
		name := "binding and connection"
		if throughConnections {
			name = "connections only"
		}
		t.Run(name, func(t *testing.T) {
			document := pureDocument(t)
			root := &document.Definitions[0]
			input := root.Ports[0]
			input.Name = "value"
			root.Ports = append([]componentdesign.Port{input}, root.Ports[2:]...)
			root.Connections = []componentdesign.Connection{{ID: "fanoutSecond", Source: *endpoint("", "", "inputs", "value"), Target: *endpoint("second", "", "inputs", "value")}}
			if throughConnections {
				root.Ports[0].Binding = nil
				root.Connections = append(root.Connections, componentdesign.Connection{ID: "fanoutFirst", Source: *endpoint("", "", "inputs", "value"), Target: *endpoint("first", "", "inputs", "value")})
			}
			root.Tests = []model.BehaviorCase{{Name: "One input supplies both independent occurrences", Inputs: map[string]model.TypedValue{"value": integer(6)}, Expected: map[string]model.TypedValue{"leftResult": integer(7), "rightResult": integer(7)}}}
			out, err := behavior.Evaluate(context.Background(), prepared(t, document), root.Tests[0].Inputs)
			if err != nil || !reflect.DeepEqual(out.Outputs, root.Tests[0].Expected) {
				t.Fatal("public input fanout changed the typed value", out, err)
			}
			calls := 0
			for _, event := range out.Events {
				if event.Kind == "primitive" && event.Op == "add" {
					calls++
				}
			}
			if calls != 2 {
				t.Fatal("fanout collapsed two component occurrences into one invocation", calls)
			}
		})
	}
}
