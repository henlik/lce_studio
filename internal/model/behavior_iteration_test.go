package model

import (
	"fmt"
	"strings"
	"testing"
)

func iterationModelStep(nodes int) ComponentPackage {
	p := compositeTestPackage("test.iteration-step")
	p.SchemaVersion = 3
	p.Behavior.Inputs = []BehaviorPort{{Name: "value", Type: "integer"}}
	p.Behavior.Outputs = []BehaviorPort{{Name: "value", Type: "integer"}, {Name: "done", Type: "boolean"}}
	p.Behavior.Nodes = []BehaviorNode{}
	previous := BehaviorBinding{Input: "value"}
	for i := 0; i < nodes; i++ {
		id := fmt.Sprintf("identity%d", i)
		p.Behavior.Nodes = append(p.Behavior.Nodes, BehaviorNode{ID: id, Op: "identity", Inputs: map[string]BehaviorBinding{"value": previous}})
		previous = BehaviorBinding{Node: id, Port: "result"}
	}
	done := behaviorBool(false)
	p.Behavior.Bindings = map[string]BehaviorBinding{"value": previous, "done": {Literal: &done}}
	return p
}

func iterationModelRoot(step PackageLock, maximum int) ComponentPackage {
	p := compositeTestPackage("test.iteration-root")
	p.SchemaVersion = 3
	p.Behavior.Inputs = []BehaviorPort{{Name: "value", Type: "integer"}}
	p.Behavior.Outputs = []BehaviorPort{{Name: "result", Type: "integer"}, {Name: "completed", Type: "boolean"}, {Name: "iterations", Type: "integer"}}
	ref := compositeTestRef(step)
	p.Behavior.Nodes = []BehaviorNode{{ID: "iterate", Component: &ref, Iteration: &BehaviorIteration{MaxIterations: maximum}, Inputs: map[string]BehaviorBinding{"value": {Input: "value"}}}}
	p.Behavior.Bindings = map[string]BehaviorBinding{}
	for _, port := range p.Behavior.Outputs {
		p.Behavior.Bindings[port.Name] = BehaviorBinding{Node: "iterate", Port: port.Name}
	}
	return p
}

func TestIterationMetadataAndStepSignaturesAreValidated(t *testing.T) {
	for _, tc := range []struct {
		name   string
		mutate func(*ComponentPackage, *ComponentPackage)
		want   string
	}{
		{"zero bound", func(root, step *ComponentPackage) { root.Behavior.Nodes[0].Iteration.MaxIterations = 0 }, "iteration.maxIterations"},
		{"large bound", func(root, step *ComponentPackage) { root.Behavior.Nodes[0].Iteration.MaxIterations = 65 }, "iteration.maxIterations"},
		{"unknown mode", func(root, step *ComponentPackage) { root.Behavior.Nodes[0].Iteration.Mode = "while" }, "iteration.mode"},
		{"legacy schema", func(root, step *ComponentPackage) { root.SchemaVersion = 2 }, "iteration"},
		{"primitive iteration", func(root, step *ComponentPackage) {
			root.Behavior.Nodes[0].Component = nil
			root.Behavior.Nodes[0].Op = "identity"
		}, "iteration"},
		{"missing feedback", func(root, step *ComponentPackage) {
			step.Behavior.Inputs[0].Name = "other"
			step.Behavior.Nodes[0].Inputs["value"] = BehaviorBinding{Input: "other"}
		}, "iteration"},
		{"wrong done type", func(root, step *ComponentPackage) {
			step.Behavior.Outputs[1].Type = "integer"
			step.Behavior.Bindings["done"] = BehaviorBinding{Input: "value"}
		}, "iteration"},
		{"extra result", func(root, step *ComponentPackage) {
			step.Behavior.Outputs = append(step.Behavior.Outputs, BehaviorPort{Name: "extra", Type: "integer"})
			step.Behavior.Bindings["extra"] = BehaviorBinding{Input: "value"}
		}, "iteration"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			step := iterationModelStep(1)
			root := iterationModelRoot(compositeTestLock(t, step), 4)
			tc.mutate(&root, &step)
			lock := compositeTestLock(t, step)
			if root.Behavior.Nodes[0].Component != nil {
				ref := compositeTestRef(lock)
				root.Behavior.Nodes[0].Component = &ref
			}
			_, issues := PrepareComponentBundle(root, []PackageLock{lock})
			matched := false
			for _, issue := range issues {
				matched = matched || strings.Contains(issue.Path, tc.want)
			}
			if !matched {
				t.Fatalf("missing %s rejection: %+v", tc.want, issues)
			}
		})
	}
}

func TestIterationReservesWorstCaseExpandedWorkAndRejectsNestedAmplification(t *testing.T) {
	step := compositeTestLock(t, iterationModelStep(4))
	if _, issues := PrepareComponentBundle(iterationModelRoot(step, 64), []PackageLock{step}); len(issues) != 0 {
		t.Fatal("exactly 256 primitive executions rejected", issues)
	}
	step = compositeTestLock(t, iterationModelStep(5))
	if _, issues := PrepareComponentBundle(iterationModelRoot(step, 64), []PackageLock{step}); len(issues) == 0 || !strings.Contains(issues[0].Message, "256 primitive") {
		t.Fatal("loop body cost was not multiplied", issues)
	}
	leaf := compositeTestLock(t, iterationModelStep(1))
	inner := iterationModelRoot(leaf, 64)
	inner.ID = "test.iteration-inner"
	inner.Behavior.Outputs = []BehaviorPort{{Name: "value", Type: "integer"}, {Name: "done", Type: "boolean"}}
	done := behaviorBool(false)
	inner.Behavior.Bindings = map[string]BehaviorBinding{"value": {Node: "iterate", Port: "result"}, "done": {Literal: &done}}
	innerLock := compositeTestLock(t, inner)
	if _, issues := PrepareComponentBundle(iterationModelRoot(innerLock, 4), []PackageLock{innerLock, leaf}); len(issues) == 0 || !strings.Contains(issues[0].Message, "256 component") {
		t.Fatal("nested repeat call amplification escaped invocation budget", issues)
	}
}

func TestFoldRequiresExactItemAndNoReservedContextCollision(t *testing.T) {
	_, value := structuredTestRecord()
	ref := value.RecordRef
	base := Behavior{Inputs: []BehaviorPort{{Name: "value", Type: "integer"}, {Name: "item", Type: "record", RecordRef: ref}}, Outputs: []BehaviorPort{{Name: "value", Type: "integer"}}}
	node := BehaviorNode{Iteration: &BehaviorIteration{Mode: "fold", MaxIterations: 4}}
	inputs, outputs, issues := IterationInterface(node, base)
	if len(issues) != 0 || len(inputs) != 2 || inputs[1].Name != "values" || inputs[1].Type != "collection" || !SameBehaviorType(PortBehaviorType(inputs[1]), BehaviorValueType{Type: "collection", RecordRef: ref}) || len(outputs) != 3 {
		t.Fatal("wrong derived fold interface", inputs, outputs, issues)
	}
	for _, tc := range []Behavior{
		{Inputs: append(append([]BehaviorPort{}, base.Inputs...), BehaviorPort{Name: "values", Type: "integer"}), Outputs: base.Outputs},
		{Inputs: []BehaviorPort{{Name: "value", Type: "integer"}, {Name: "item", Type: "integer"}}, Outputs: base.Outputs},
		{Inputs: base.Inputs, Outputs: []BehaviorPort{{Name: "value", Type: "integer"}, {Name: "done", Type: "boolean"}}},
		{Inputs: base.Inputs, Outputs: []BehaviorPort{{Name: "value", Type: "string"}}},
	} {
		if _, _, issues := IterationInterface(node, tc); len(issues) == 0 {
			t.Fatal("invalid fold step accepted", tc)
		}
	}
}

func TestSchemaThreeArithmeticIsStrictAndDoesNotExtendLegacyCatalog(t *testing.T) {
	for _, op := range []string{"multiply", "divide", "ceil_divide"} {
		if _, err := PrimitiveOutputType(op, map[string]string{"left": "integer", "right": "integer"}); err == nil {
			t.Fatal("schema 2 arithmetic vocabulary changed", op)
		}
		inputs := map[string]BehaviorValueType{"left": {Type: "integer"}, "right": {Type: "integer"}}
		if result, err := StructuredPrimitiveOutputType(BehaviorNode{Op: op}, inputs, nil); err != nil || result.Type != "integer" {
			t.Fatal(op, result, err)
		}
		inputs["right"] = BehaviorValueType{Type: "boolean"}
		if _, err := StructuredPrimitiveOutputType(BehaviorNode{Op: op}, inputs, nil); err == nil {
			t.Fatal("arithmetic accepted Boolean operand", op)
		}
		delete(inputs, "right")
		if _, err := StructuredPrimitiveOutputType(BehaviorNode{Op: op}, inputs, nil); err == nil {
			t.Fatal("arithmetic accepted missing operand", op)
		}
	}
}
