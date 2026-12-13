package componentdesign_test

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"software-studio/internal/behavior"
	"software-studio/internal/componentdesign"
	"software-studio/internal/model"
)

func profiledNativeBundle(t *testing.T) model.ComponentBundle {
	t.Helper()
	step := model.ComponentPackage{SchemaVersion: 3, ID: "test.profile-step", Version: "1.0.0", Name: "Step", Author: "Test", License: "MIT", Kernel: "composite", Capabilities: []string{"design", "evaluate"}, Behavior: &model.Behavior{
		Inputs: []model.BehaviorPort{{Name: "value", Type: "integer"}}, Outputs: []model.BehaviorPort{{Name: "value", Type: "integer"}, {Name: "done", Type: "boolean"}}, Nodes: []model.BehaviorNode{}, Bindings: map[string]model.BehaviorBinding{},
	}}
	previous := model.BehaviorBinding{Input: "value"}
	for i := 0; i < 5; i++ {
		id := fmt.Sprintf("identity%d", i)
		step.Behavior.Nodes = append(step.Behavior.Nodes, model.BehaviorNode{ID: id, Op: "identity", Inputs: map[string]model.BehaviorBinding{"value": previous}})
		previous = model.BehaviorBinding{Node: id, Port: "result"}
	}
	done := false
	step.Behavior.Bindings = map[string]model.BehaviorBinding{"value": previous, "done": {Literal: &model.TypedValue{Type: "boolean", Boolean: &done}}}
	digest, _ := model.ComponentDigest(step)
	ref := model.ComponentRef{PackageID: step.ID, Version: step.Version, Digest: digest}
	native := model.ComponentPackage{SchemaVersion: 3, ID: "test.profile-native", Version: "1.0.0", Name: "Native", Author: "Test", License: "MIT", Kernel: "composite", Capabilities: []string{"design", "evaluate"}, EvaluationProfile: "collections", Behavior: &model.Behavior{
		Inputs: []model.BehaviorPort{{Name: "value", Type: "integer"}}, Outputs: []model.BehaviorPort{{Name: "result", Type: "integer"}},
		Nodes: []model.BehaviorNode{{ID: "loop", Component: &ref, Iteration: &model.BehaviorIteration{MaxIterations: 64, Trace: "summary"}, Inputs: map[string]model.BehaviorBinding{"value": {Input: "value"}}}}, Bindings: map[string]model.BehaviorBinding{"result": {Node: "loop", Port: "result"}},
	}}
	bundle, issues := model.PrepareComponentBundle(native, []model.PackageLock{{Package: step, Digest: digest}})
	if len(issues) != 0 {
		t.Fatal(issues)
	}
	return bundle
}

func TestOwnedNativeProfileIsPreservedByPublicContractWrapper(t *testing.T) {
	leaf := leafDefinition(t)
	leaf.Aspects[0].Body = body(t, map[string]any{"bundle": profiledNativeBundle(t)})
	leaf.Tests[0].Expected["result"] = integer(3)
	document := componentdesign.Document{SchemaVersion: 1, Root: leaf.ID, Definitions: []componentdesign.Definition{leaf}}
	bundle := prepared(t, document)
	for _, lock := range bundle.Packages {
		if lock.Package.ID == leaf.ID && (lock.Package.EvaluationProfile != "collections" || lock.Package.SchemaVersion != 3) {
			t.Fatal("public wrapper dropped its owned native profile")
		}
	}
	result, err := behavior.Test(context.Background(), bundle)
	if err != nil || !result.Passed {
		t.Fatal("public contract test lost native execution capabilities", result, err)
	}
	// The parent's child reference is not an explicit opt-in on the parent.
	parent := componentdesign.Definition{ID: "test.unprofiled-parent", Version: "1.0.0", Name: "Parent", Ports: boundary(endpoint("leaf", "", "inputs", "value"), endpoint("leaf", "", "outputs", "result")), Children: []componentdesign.Child{{ID: "leaf", Name: "Leaf", DefinitionID: leaf.ID, Ports: declarationPorts()}}, Aspects: []componentdesign.Aspect{}, Connections: []componentdesign.Connection{}}
	document.Root = parent.ID
	document.Definitions = append(document.Definitions, parent)
	check := assertNotRunnable(t, document)
	bounded := false
	for _, issue := range check.Issues {
		bounded = bounded || strings.Contains(issue.Message, "256")
	}
	if !bounded {
		t.Fatal("child profile silently raised parent limits", check.Issues)
	}
}
