package componentdesign_test

import (
	"context"
	"reflect"
	"strings"
	"testing"

	"software-studio/internal/behavior"
	"software-studio/internal/componentdesign"
	"software-studio/internal/model"
)

func TestHierarchyAndConnectionFailuresNeverLowerToExecutableBundles(t *testing.T) {
	cases := []struct {
		name           string
		edit           func(*componentdesign.Document)
		malformedDraft bool
	}{
		{"definition recursion", func(d *componentdesign.Document) { d.Definitions[1].Children[0].DefinitionID = d.Root }, true},
		{"duplicate occurrence identity", func(d *componentdesign.Document) { d.Definitions[0].Children[1].ID = d.Definitions[0].Children[0].ID }, true},
		{"missing resolved definition", func(d *componentdesign.Document) { d.Definitions[0].Children[0].DefinitionID = "test.not-created" }, false},
		{"dangling child wire", func(d *componentdesign.Document) {
			d.Definitions[0].Connections = []componentdesign.Connection{{ID: "dangling", Source: *endpoint("absent", "", "outputs", "result"), Target: *endpoint("first", "", "inputs", "value")}}
		}, false},
		{"dangling aspect binding", func(d *componentdesign.Document) { d.Definitions[2].Ports[0].Binding.Slot = "absent" }, false},
		{"wrong direction", func(d *componentdesign.Document) { d.Definitions[0].Ports[0].Binding.Interface = "outputs" }, false},
		{"scalar boundary mismatch", func(d *componentdesign.Document) { d.Definitions[0].Ports[0].Type = "string" }, false},
		{"duplicate input producer", func(d *componentdesign.Document) {
			d.Definitions[0].Ports[1].Binding = endpoint("first", "", "inputs", "value")
		}, false},
		{"feedback cycle", func(d *componentdesign.Document) {
			d.Definitions[0].Ports = d.Definitions[0].Ports[2:]
			d.Definitions[0].Connections = []componentdesign.Connection{{ID: "there", Source: *endpoint("first", "", "outputs", "result"), Target: *endpoint("second", "", "inputs", "value")}, {ID: "back", Source: *endpoint("second", "", "outputs", "result"), Target: *endpoint("first", "", "inputs", "value")}}
		}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			d := pureDocument(t)
			tc.edit(&d)
			check := assertNotRunnable(t, d)
			if tc.malformedDraft && check.DraftValid {
				t.Fatal("malformed hierarchy was accepted as a draft", check)
			}
		})
	}
}

func TestHierarchyDepthAndExpandedOccurrencesAreBounded(t *testing.T) {
	deep := componentdesign.Document{SchemaVersion: 1, Root: "test.levelA", Definitions: []componentdesign.Definition{}}
	for i := 0; i < 20; i++ {
		id := "test.level" + string(rune('A'+i))
		definition := componentdesign.Definition{ID: id, Version: "1.0.0", Name: id, Aspects: []componentdesign.Aspect{}, Children: []componentdesign.Child{}, Connections: []componentdesign.Connection{}}
		if i == 19 {
			definition = leafDefinition(t)
			definition.ID = id
		} else {
			definition.Ports = boundary(endpoint("child", "", "inputs", "value"), endpoint("child", "", "outputs", "result"))
			definition.Children = []componentdesign.Child{{ID: "child", Name: "Child", DefinitionID: "test.level" + string(rune('A'+i+1)), Ports: declarationPorts()}}
		}
		deep.Definitions = append(deep.Definitions, definition)
	}
	if check := assertNotRunnable(t, deep); check.DraftValid {
		t.Fatal("a hierarchy beyond the declared depth cap was accepted", check)
	}
	expanded := pureDocument(t)
	root, middle := &expanded.Definitions[0], &expanded.Definitions[1]
	root.Children = nil
	middle.Children = nil
	for i := 0; i < 20; i++ {
		id := "child" + string(rune('A'+i))
		root.Children = append(root.Children, componentdesign.Child{ID: id, Name: id, DefinitionID: middle.ID, Ports: declarationPorts()})
		middle.Children = append(middle.Children, componentdesign.Child{ID: id, Name: id, DefinitionID: expanded.Definitions[2].ID, Ports: declarationPorts()})
	}
	root.Ports = boundary(endpoint("childA", "", "inputs", "value"), endpoint("childA", "", "outputs", "result"))
	root.Tests = nil
	middle.Ports = boundary(endpoint("childA", "", "inputs", "value"), endpoint("childA", "", "outputs", "result"))
	middle.Tests = nil
	if check := assertNotRunnable(t, expanded); len(check.Instances) > 128 {
		t.Fatal("expanded occurrence enumeration exceeded its limit", len(check.Instances))
	}
}

func structuredIdentity(t *testing.T, contract model.DataContractLock) model.ComponentBundle {
	t.Helper()
	ref := &model.DataTypeRef{ContractID: contract.Contract.ID, Version: contract.Contract.Version, Digest: contract.Digest, Record: contract.Contract.Records[0].Name}
	p := model.ComponentPackage{SchemaVersion: 3, ID: "test.structured-behavior", Version: "1.0.0", Name: "Record identity", Author: "Acceptance author", License: "MIT", Kernel: "composite", Capabilities: []string{"design", "evaluate"}, DataContracts: []model.DataContractLock{contract}, Behavior: &model.Behavior{Inputs: []model.BehaviorPort{{Name: "value", Type: "record", RecordRef: ref}}, Outputs: []model.BehaviorPort{{Name: "result", Type: "record", RecordRef: ref}}, Nodes: []model.BehaviorNode{}, Bindings: map[string]model.BehaviorBinding{"result": {Input: "value"}}}}
	bundle, issues := model.PrepareComponentBundle(p, nil)
	if len(issues) > 0 {
		t.Fatal(issues)
	}
	return bundle
}
func TestBoundaryCompatibilityUsesExactNominalRecordIdentity(t *testing.T) {
	old := model.ExampleDataFixtures()[0].Contract
	other := old
	other.Contract.ID = "test.same-shape-different-contract"
	var err error
	other.Digest, err = model.DataContractDigest(other.Contract)
	if err != nil {
		t.Fatal(err)
	}
	oldRef := &model.DataTypeRef{ContractID: old.Contract.ID, Version: old.Contract.Version, Digest: old.Digest, Record: old.Contract.Records[0].Name}
	otherRef := &model.DataTypeRef{ContractID: other.Contract.ID, Version: other.Contract.Version, Digest: other.Digest, Record: other.Contract.Records[0].Name}
	leaf := leafDefinition(t)
	leaf.ID = "test.record-leaf"
	leaf.Tests = nil
	leaf.Aspects[0].Body = body(t, map[string]any{"bundle": structuredIdentity(t, other)})
	for i := range leaf.Ports {
		leaf.Ports[i].Type = "record"
		leaf.Ports[i].RecordRef = otherRef
	}
	root := componentdesign.Definition{ID: "test.record-root", Version: "1.0.0", Name: "Record boundary", Ports: boundary(endpoint("child", "", "inputs", "value"), endpoint("child", "", "outputs", "result")), Aspects: []componentdesign.Aspect{{Slot: "contracts", Kind: "data", Body: body(t, map[string]any{"contract": old})}}, Children: []componentdesign.Child{{ID: "child", Name: "Record child", DefinitionID: leaf.ID}}, Connections: []componentdesign.Connection{}}
	for i := range root.Ports {
		root.Ports[i].Type = "record"
		root.Ports[i].RecordRef = otherRef
	}
	document := componentdesign.Document{SchemaVersion: 1, Root: root.ID, Definitions: []componentdesign.Definition{root, leaf}}
	prepared(t, document) // Exact identity is a supported, executable control case.
	document.Definitions[0].Ports[0].RecordRef = oldRef
	check := assertNotRunnable(t, document)
	found := false
	for _, issue := range check.Issues {
		found = found || strings.Contains(issue.Path, "ports") || strings.Contains(issue.Path, "binding")
	}
	if !found {
		t.Fatal("nominal mismatch did not identify its boundary", check.Issues)
	}
}

func TestNonPureFacetsRemainVisibleAndCannotBeSilentlyRunAsPureBehavior(t *testing.T) {
	cases := []struct {
		kind    string
		wrapped any
	}{
		{"data", map[string]any{"contract": model.ExampleDataFixtures()[0].Contract}},
		{"state", map[string]any{"machine": model.ExampleStateScenarios()[0].Machine}},
		{"messages", map[string]any{"model": model.ExampleDeliveryScenarios()[0].Model}},
		{"workflow", map[string]any{"workflow": model.ServiceDeskWorkflow()}},
	}
	for _, tc := range cases {
		t.Run(tc.kind, func(t *testing.T) {
			definition := componentdesign.Definition{ID: "test." + tc.kind + "-owner", Version: "1.0.0", Name: "Owned " + tc.kind, Ports: []componentdesign.Port{}, Aspects: []componentdesign.Aspect{{Slot: "owned", Kind: tc.kind, Body: body(t, tc.wrapped)}}, Children: []componentdesign.Child{}, Connections: []componentdesign.Connection{}}
			document := componentdesign.Document{SchemaVersion: 1, Root: definition.ID, Definitions: []componentdesign.Definition{definition}}
			check := assertNotRunnable(t, document)
			if !check.DraftValid {
				t.Fatal("a supported facet definition must remain authorable even before joint execution is supported", check)
			}
			if tc.kind == "data" && !check.ReadyToPublish {
				t.Fatal("a complete data-only component is publishable even though it has no pure execution", check)
			}
			if tc.kind != "data" {
				// Adding a perfectly runnable pure aspect must not make stateful facets
				// disappear from the execution claim. Ownership semantics are required.
				mixed := leafDefinition(t)
				mixed.ID = definition.ID
				mixed.Aspects = append(mixed.Aspects, definition.Aspects...)
				document.Definitions[0] = mixed
				assertNotRunnable(t, document)
			}
		})
	}
}

func TestDataFacetSupportsExplicitTypedPublicPassthrough(t *testing.T) {
	example := model.ExampleDataFixtures()[0]
	ref := &model.DataTypeRef{ContractID: example.Contract.Contract.ID, Version: example.Contract.Contract.Version, Digest: example.Contract.Digest, Record: "Organization"}
	record := model.TypedValue{Type: "record", RecordRef: ref, Record: example.Fixture.Rows["Organizations"][0]}
	second := model.TypedValue{Type: "record", RecordRef: ref, Record: example.Fixture.Rows["Organizations"][1]}
	rows := []model.TypedValue{record, second}
	for _, value := range []model.TypedValue{record, {Type: "collection", RecordRef: ref, Collection: &rows}} {
		t.Run(value.Type, func(t *testing.T) {
			definition := componentdesign.Definition{
				ID: "test.typed-passthrough", Version: "1.0.0", Name: "Explicit typed passthrough",
				Ports: []componentdesign.Port{
					{Name: "value", Direction: "input", Type: value.Type, RecordRef: ref},
					{Name: "result", Direction: "output", Type: value.Type, RecordRef: ref, Binding: endpoint("", "", "inputs", "value")},
				},
				Aspects: []componentdesign.Aspect{{Slot: "ownedData", Kind: "data", Body: body(t, map[string]any{"contract": example.Contract, "fixture": example.Fixture})}},
				Tests:   []model.BehaviorCase{{Name: "Exact structured value survives the public boundary", Inputs: map[string]model.TypedValue{"value": value}, Expected: map[string]model.TypedValue{"result": value}}},
			}
			document := componentdesign.Document{SchemaVersion: 1, Root: definition.ID, Definitions: []componentdesign.Definition{definition}}
			bundle := prepared(t, document)
			actual, err := behavior.Evaluate(context.Background(), bundle, definition.Tests[0].Inputs)
			if err != nil || !reflect.DeepEqual(actual.Outputs, definition.Tests[0].Expected) {
				t.Fatalf("typed passthrough changed a nominal value: %+v %v", actual, err)
			}
			if len(actual.Events) != 0 {
				for _, event := range actual.Events {
					if event.Kind == "primitive" {
						t.Fatal("passthrough invented a primitive execution", event)
					}
				}
			}
			changed := copyDocument(t, document)
			changed.Definitions[0].Tests[0].Inputs["value"] = integer(7)
			check := assertNotRunnable(t, changed)
			if check.ReadyToPublish {
				t.Fatal("a mistyped independent test input was accepted", check)
			}
		})
	}
}

func TestUnsupportedJointExecutionStillChecksDeclaredIndependentTestCases(t *testing.T) {
	for _, tc := range []struct {
		kind string
		body any
	}{
		{"state", map[string]any{"machine": model.ExampleStateScenarios()[0].Machine}},
		{"messages", map[string]any{"model": model.ExampleDeliveryScenarios()[0].Model}},
		{"workflow", map[string]any{"workflow": model.ServiceDeskWorkflow()}},
	} {
		t.Run(tc.kind, func(t *testing.T) {
			definition := componentdesign.Definition{ID: "test.testbench-owner", Version: "1.0.0", Name: "Owned testbench", Ports: []componentdesign.Port{}, Aspects: []componentdesign.Aspect{{Slot: "owned", Kind: tc.kind, Body: body(t, tc.body)}}}
			document := componentdesign.Document{SchemaVersion: 1, Root: definition.ID, Definitions: []componentdesign.Definition{definition}}
			control := componentdesign.Check(document)
			if !control.ReadyToPublish || control.ReadyToRun {
				t.Fatal("complete facet must be independently publishable with joint execution explicitly blocked", control)
			}
			document.Definitions[0].Tests = []model.BehaviorCase{{Name: "Unexpected public input", Inputs: map[string]model.TypedValue{"notDeclared": integer(1)}, Expected: map[string]model.TypedValue{}}}
			check := assertNotRunnable(t, document)
			if check.ReadyToPublish {
				t.Fatal("unsupported execution skipped testbench boundary validation", check)
			}
			found := false
			for _, issue := range check.Issues {
				found = found || strings.Contains(issue.Path, "tests")
			}
			if !found {
				t.Fatal("invalid test input did not identify its owning testbench", check)
			}
		})
	}
}

func TestOwnedFacetsRemainAtTheirDefinitionsThroughoutReusedHierarchy(t *testing.T) {
	document := pureDocument(t)
	document.Definitions[0].Aspects = []componentdesign.Aspect{{Slot: "rootWorkflow", Kind: "workflow", Body: body(t, map[string]any{"workflow": model.ServiceDeskWorkflow()})}}
	document.Definitions[1].Aspects = []componentdesign.Aspect{{Slot: "middleMessages", Kind: "messages", Body: body(t, map[string]any{"model": model.ExampleDeliveryScenarios()[0].Model})}}
	document.Definitions[2].Aspects = append(document.Definitions[2].Aspects,
		componentdesign.Aspect{Slot: "leafState", Kind: "state", Body: body(t, map[string]any{"machine": model.ExampleStateScenarios()[0].Machine})},
		componentdesign.Aspect{Slot: "leafData", Kind: "data", Body: body(t, map[string]any{"contract": model.ExampleDataFixtures()[0].Contract})},
	)
	before := string(body(t, document))
	check := assertNotRunnable(t, document)
	if !check.ReadyToPublish {
		t.Fatal("independently valid owned facets blocked publication of their hierarchical definition", check)
	}
	for _, path := range []string{"definitions[0].aspects[0]", "definitions[1].aspects[0]", "definitions[2].aspects[1]"} {
		found := false
		for _, issue := range check.Issues {
			found = found || (issue.Phase == "run" && issue.Path == path)
		}
		if !found {
			t.Fatal("unsupported joint execution lost the facet's exact owner", path, check.Issues)
		}
	}
	if string(body(t, document)) != before {
		t.Fatal("inspection moved or rewrote an owned facet")
	}
	if len(check.Instances) != 5 {
		t.Fatal("owned facets changed the two middle and two leaf occurrence identities", check.Instances)
	}
	moved := copyDocument(t, document)
	moved.Definitions[0].Aspects = append(moved.Definitions[0].Aspects, moved.Definitions[2].Aspects[2])
	moved.Definitions[2].Aspects = moved.Definitions[2].Aspects[:2]
	if componentdesign.Check(moved).DocumentHash == check.DocumentHash {
		t.Fatal("moving a data facet to another owner did not change semantic identity")
	}
}

func TestOwnedAspectsRequireOneExactArtifactPerIdentity(t *testing.T) {
	machine := model.ExampleStateScenarios()[0].Machine
	definition := componentdesign.Definition{
		ID: "test.exact-owned-state", Version: "1.0.0", Name: "Independent owned state facets",
		Aspects: []componentdesign.Aspect{
			{Slot: "firstState", Kind: "state", Body: body(t, map[string]any{"machine": machine})},
			{Slot: "secondState", Kind: "state", Body: body(t, map[string]any{"machine": machine})},
		},
	}
	document := componentdesign.Document{SchemaVersion: 1, Root: definition.ID, Definitions: []componentdesign.Definition{definition}}
	control := assertNotRunnable(t, document)
	if !control.ReadyToPublish {
		t.Fatal("reusing an identical exact state artifact in different owned slots must be publishable", control)
	}
	machine.Machine.Name += " independently changed content"
	var err error
	machine.Digest, err = model.StateMachineDigest(machine.Machine)
	if err != nil {
		t.Fatal(err)
	}
	if issues := model.ValidateStateMachineLock(machine); len(issues) > 0 {
		t.Fatal("conflict fixture must remain independently valid", issues)
	}
	document.Definitions[0].Aspects[1].Body = body(t, map[string]any{"machine": machine})
	check := assertNotRunnable(t, document)
	if check.ReadyToPublish {
		t.Fatal("two state artifacts claimed the same exact ID/version with different content", check)
	}
	found := false
	for _, issue := range check.Issues {
		found = found || (issue.Phase == "publish" && strings.Contains(issue.Path, "aspects"))
	}
	if !found {
		t.Fatal("conflicting artifacts did not identify an owning aspect", check.Issues)
	}
}

func TestSemanticBusinessFieldsNamedEditorOrStampRemainInDocumentIdentity(t *testing.T) {
	for _, name := range []string{"editor", "stamp"} {
		t.Run(name, func(t *testing.T) {
			bundle := incrementBundle(t)
			p := bundle.Packages[0].Package
			p.Behavior.Inputs[0].Name = name
			binding := p.Behavior.Nodes[0].Inputs["left"]
			binding.Input = name
			p.Behavior.Nodes[0].Inputs["left"] = binding
			bundle, issues := model.PrepareComponentBundle(p, nil)
			if len(issues) > 0 {
				t.Fatal(issues)
			}
			definition := leafDefinition(t)
			definition.Ports[0].Name = name
			definition.Ports[0].Binding.Port = name
			definition.Aspects[0].Body = body(t, map[string]any{"bundle": bundle})
			definition.Tests[0].Inputs = map[string]model.TypedValue{name: integer(3)}
			document := componentdesign.Document{SchemaVersion: 1, Root: definition.ID, Definitions: []componentdesign.Definition{definition}}
			before := componentdesign.Check(document)
			if !before.ReadyToRun {
				t.Fatal(before)
			}
			changed := copyDocument(t, document)
			changed.Definitions[0].Tests[0].Inputs[name] = integer(9)
			after := componentdesign.Check(changed)
			if before.DocumentHash == after.DocumentHash {
				t.Fatal("a business input was stripped as if it were editor metadata", name)
			}
			if reflect.DeepEqual(prepared(t, document), prepared(t, changed)) {
				t.Fatal("independent test inputs disappeared from the executable definition", name)
			}
		})
	}
}

func TestSharedDefinitionDAGValidationDoesNotExpandEveryReusePath(t *testing.T) {
	// Only twelve reusable definitions and sixteen child references per level,
	// but 16^11 paths. Structural checking must memoize definition traversal;
	// occurrence enumeration must stop at its separate bounded instance limit.
	document := componentdesign.Document{SchemaVersion: 1, Root: "test.sharedA", Definitions: []componentdesign.Definition{}}
	for level := 0; level < 12; level++ {
		id := "test.shared" + string(rune('A'+level))
		definition := componentdesign.Definition{ID: id, Version: "1.0.0", Name: id, Ports: boundary(endpoint("childA", "", "inputs", "value"), endpoint("childA", "", "outputs", "result")), Aspects: []componentdesign.Aspect{}, Children: []componentdesign.Child{}, Connections: []componentdesign.Connection{}}
		if level == 11 {
			definition = leafDefinition(t)
			definition.ID = id
		} else {
			for child := 0; child < 16; child++ {
				name := "child" + string(rune('A'+child))
				definition.Children = append(definition.Children, componentdesign.Child{ID: name, Name: name, DefinitionID: "test.shared" + string(rune('A'+level+1)), Ports: declarationPorts()})
			}
		}
		document.Definitions = append(document.Definitions, definition)
	}
	check := assertNotRunnable(t, document)
	if len(check.Instances) > 128 {
		t.Fatal("expanded instances were retained beyond their limit", len(check.Instances))
	}
}
