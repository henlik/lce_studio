package workflow

import (
	"testing"

	"software-studio/internal/model"
	"software-studio/internal/state"
)

func TestWorkflowDecisionWorkIncludesBoundedCallbacksAndSaturates(t *testing.T) {
	done := true
	step := model.ComponentPackage{SchemaVersion: 3, ID: "test.workflow-loop-step", Version: "1.0.0", Name: "Step", Author: "Test", License: "MIT", Kernel: "composite", Capabilities: []string{"design", "evaluate"}, Behavior: &model.Behavior{
		Inputs:   []model.BehaviorPort{{Name: "value", Type: "integer"}},
		Outputs:  []model.BehaviorPort{{Name: "value", Type: "integer"}, {Name: "done", Type: "boolean"}},
		Nodes:    []model.BehaviorNode{{ID: "identity", Op: "identity", Inputs: map[string]model.BehaviorBinding{"value": {Input: "value"}}}},
		Bindings: map[string]model.BehaviorBinding{"value": {Node: "identity", Port: "result"}, "done": {Literal: &model.TypedValue{Type: "boolean", Boolean: &done}}},
	}}
	digest, _ := model.ComponentDigest(step)
	ref := model.ComponentRef{PackageID: step.ID, Version: step.Version, Digest: digest}
	root := model.ComponentPackage{SchemaVersion: 3, ID: "test.workflow-loop", Version: "1.0.0", Name: "Loop", Author: "Test", License: "MIT", Kernel: "composite", Capabilities: []string{"design", "evaluate"}, Behavior: &model.Behavior{
		Inputs:   []model.BehaviorPort{{Name: "value", Type: "integer"}},
		Outputs:  []model.BehaviorPort{{Name: "result", Type: "integer"}},
		Nodes:    []model.BehaviorNode{{ID: "loop", Component: &ref, Iteration: &model.BehaviorIteration{MaxIterations: 64}, Inputs: map[string]model.BehaviorBinding{"value": {Input: "value"}}}},
		Bindings: map[string]model.BehaviorBinding{"result": {Node: "loop", Port: "result"}},
	}}
	bundle, issues := model.PrepareComponentBundle(root, []model.PackageLock{{Package: step, Digest: digest}})
	if len(issues) != 0 {
		t.Fatal(issues)
	}
	if planned := expandedWork(bundle); planned.operations != 64 || planned.invocations != 65 {
		t.Fatal("workflow under-reserved early-completing iteration", planned)
	}
	// Defensive counting must saturate rather than wrap even if handed an invalid
	// oversized descriptor; public validation independently rejects this descriptor.
	bundle.Packages[0].Package.Behavior.Nodes[0].Iteration.MaxIterations = int(^uint(0) >> 1)
	if planned := expandedWork(bundle); planned.operations != state.MaxOperations+1 || planned.invocations != state.MaxInvocations+1 {
		t.Fatal("oversized iteration cost wrapped instead of saturating", planned)
	}
}
