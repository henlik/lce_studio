package model

import (
	"fmt"
	"strings"
	"testing"
)

func TestEvaluationProfilesAndSummaryTraceRejectUnknownOrImplicitOptIns(t *testing.T) {
	for _, tc := range []struct {
		schema  int
		profile string
		valid   bool
	}{{2, "", true}, {3, "collections", true}, {2, "collections", false}, {3, "unlimited", false}} {
		pkg := compositeTestPackage("test.profile-contract")
		pkg.SchemaVersion, pkg.EvaluationProfile = tc.schema, tc.profile
		issues := ValidateComponentPackage(pkg)
		if (len(issues) == 0) != tc.valid {
			t.Fatal("unexpected profile validation", tc, issues)
		}
	}
	step := compositeTestLock(t, iterationModelStep(1))
	root := iterationModelRoot(step, 3)
	root.Behavior.Nodes[0].Iteration.Trace = "all"
	if _, issues := PrepareComponentBundle(root, []PackageLock{step}); !issueAt(issues, "package.behavior.nodes[0].iteration.trace") {
		t.Fatal("unknown trace policy was accepted", issues)
	}
	machine := ExampleStateScenarios()[0].Machine.Machine
	machine.EvaluationProfile = "unlimited"
	if issues := ValidateStateMachine(machine); !issueAt(issues, "evaluationProfile") {
		t.Fatal("unknown State profile was accepted", issues)
	}
}

func TestCollectionsProfileDoesNotRemoveTheExistingNestingDepthCeiling(t *testing.T) {
	leaf := compositeTestLock(t, compositeTestPackage("test.profile-depth0"))
	dependencies := []PackageLock{leaf}
	var root ComponentPackage
	for depth := 1; depth <= 8; depth++ {
		root = compositeTestPackage(fmt.Sprintf("test.profile-depth%d", depth))
		ref := compositeTestRef(dependencies[0])
		root.Behavior.Nodes = []BehaviorNode{{ID: "child", Component: &ref, Inputs: map[string]BehaviorBinding{"value": {Input: "value"}}}}
		root.Behavior.Bindings["result"] = BehaviorBinding{Node: "child", Port: "result"}
		if depth < 8 {
			dependencies = append([]PackageLock{compositeTestLock(t, root)}, dependencies...)
		}
	}
	root.SchemaVersion, root.EvaluationProfile = 3, "collections"
	_, issues := PrepareComponentBundle(root, dependencies)
	matched := false
	for _, issue := range issues {
		matched = matched || strings.Contains(issue.Message, "depth")
	}
	if !matched {
		t.Fatal("profile silently raised the existing eight-level nesting ceiling", issues)
	}
}
