package configuration

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"software-studio/internal/model"
)

func configurationIterationProject(t *testing.T) (Project, model.ComponentPackage) {
	t.Helper()
	integer := func(v int64) *model.TypedValue { return &model.TypedValue{Type: "integer", Integer: &v} }
	step := model.ComponentPackage{SchemaVersion: 3, ID: "test.source-step", Version: "1.0.0", Name: "Step", Author: "Test", License: "MIT", Kernel: "composite", Capabilities: []string{"design", "evaluate"}, Behavior: &model.Behavior{
		Inputs:  []model.BehaviorPort{{Name: "value", Type: "integer"}},
		Outputs: []model.BehaviorPort{{Name: "value", Type: "integer"}, {Name: "done", Type: "boolean"}},
		Nodes: []model.BehaviorNode{
			{ID: "advance", Op: "add", Inputs: map[string]model.BehaviorBinding{"left": {Input: "value"}, "right": {Literal: integer(1)}}},
			{ID: "stop", Op: "less_or_equal", Inputs: map[string]model.BehaviorBinding{"left": {Literal: integer(3)}, "right": {Node: "advance", Port: "result"}}},
		}, Bindings: map[string]model.BehaviorBinding{"value": {Node: "advance", Port: "result"}, "done": {Node: "stop", Port: "result"}},
	}}
	digest, _ := model.ComponentDigest(step)
	ref := model.ComponentRef{PackageID: step.ID, Version: step.Version, Digest: digest}
	root := model.ComponentPackage{SchemaVersion: 3, ID: "test.source-iteration", Version: "1.0.0", Name: "Bounded source", Author: "Test", License: "MIT", Kernel: "composite", Capabilities: []string{"design", "evaluate"}, Behavior: &model.Behavior{
		Inputs:  []model.BehaviorPort{{Name: "value", Type: "integer"}},
		Outputs: []model.BehaviorPort{{Name: "result", Type: "integer"}, {Name: "completed", Type: "boolean"}, {Name: "iterations", Type: "integer"}},
		Nodes: []model.BehaviorNode{
			{ID: "iterate", Component: &ref, Iteration: &model.BehaviorIteration{Mode: "until", MaxIterations: 8}, Inputs: map[string]model.BehaviorBinding{"value": {Input: "value"}}},
			{ID: "after", Op: "add", Inputs: map[string]model.BehaviorBinding{"left": {Node: "iterate", Port: "result"}, "right": {Literal: integer(1)}}},
		}, Bindings: map[string]model.BehaviorBinding{"result": {Node: "after", Port: "result"}, "completed": {Node: "iterate", Port: "completed"}, "iterations": {Node: "iterate", Port: "iterations"}},
	}}
	x := NewExporter()
	if _, err := x.Add("behavior", step); err != nil {
		t.Fatal(err)
	}
	a, err := x.Add("behavior", root)
	if err != nil {
		t.Fatal(err)
	}
	x.Case("BoundedRoundtrip", a, map[string]any{"inputs": map[string]*model.TypedValue{"value": integer(0)}}, map[string]any{"outputs.result.integer": 4, "outputs.completed.boolean": true, "outputs.iterations.integer": 3})
	project, err := x.Project()
	if err != nil {
		t.Fatal(err)
	}
	return project, root
}

func TestConfigurationCanExtractNewExactArithmeticPrimitives(t *testing.T) {
	for _, tc := range []struct {
		op     string
		result int
	}{{"multiply", 21}, {"divide", 2}, {"ceil_divide", 3}} {
		t.Run(tc.op, func(t *testing.T) {
			project := emptyAuthoringProject()
			project.Files[project.Entry] += fmt.Sprintf(`
behavior Parent {schemaVersion=3;behavior={inputs=[];outputs=[{name="result";type="integer";}];
nodes=[{id="math";op="%s";inputs={left={literal=integer(7);};right={literal=integer(3);};};}];
bindings={result={node="math";port="result";};};};}
experiment ExactResult {target=target(Parent);scenario={inputs={};};expect={"outputs.result.integer"=%d;};}
`, tc.op, tc.result)
			compiled := Compile(project)
			if !compiled.Valid {
				t.Fatal(compiled.Diagnostics)
			}
			rootID := compiled.Artifacts[0].ID
			extracted, err := ExtractPrimitive(EditRequest{Project: project, ExpectedHash: SourceHash(project), File: project.Entry, Declaration: "Parent", Path: "behavior.nodes[0]", Name: "ExactMath"})
			if err != nil {
				t.Fatal(err)
			}
			report, err := Run(context.Background(), extracted.Project)
			if err != nil {
				t.Fatal(err)
			}
			passed := false
			for _, test := range report.Cases {
				if test.Target.ID == rootID {
					passed = test.Passed
				}
			}
			if !passed {
				t.Fatal("extraction changed the independent exact-arithmetic result", tc.op)
			}
		})
	}
}

func TestConfigurationIterationRoundtripPreservesPinnedSemanticsAndExtraction(t *testing.T) {
	project, root := configurationIterationProject(t)
	compiled := Compile(project)
	if !compiled.Valid {
		t.Fatal(compiled.Diagnostics)
	}
	var rootArtifact Artifact
	for _, artifact := range compiled.Artifacts {
		if artifact.ID == root.ID {
			rootArtifact = artifact
		}
	}
	var restored model.ComponentPackage
	if err := json.Unmarshal(rootArtifact.Body, &restored); err != nil {
		t.Fatal(err)
	}
	want, _ := model.ComponentDigest(root)
	got, _ := model.ComponentDigest(restored)
	if want != got || restored.Behavior.Nodes[0].Iteration == nil || restored.Behavior.Nodes[0].Iteration.MaxIterations != 8 {
		t.Fatal("source roundtrip discarded or changed bounded iteration")
	}
	if report, err := Run(context.Background(), project); err != nil || !report.Passed {
		t.Fatal("source-backed iteration did not execute", report, err)
	}
	// Extract a scalar node whose input comes from the iteration's result port.
	// Its source type must come from the loop boundary, not callback output value.
	_, declaration, _ := strings.Cut(rootArtifact.Symbol, "#")
	extracted, err := ExtractPrimitive(EditRequest{Project: project, ExpectedHash: SourceHash(project), File: rootArtifact.Origin.File, Declaration: declaration, Path: "behavior.nodes[1]", Name: "AfterIteration"})
	if err != nil {
		t.Fatal("failed to resolve an upstream iteration port", err)
	}
	report, err := Run(context.Background(), extracted.Project)
	if err != nil {
		t.Fatal(err)
	}
	passed := false
	for _, test := range report.Cases {
		if test.Target.ID == root.ID {
			passed = test.Passed && len(test.Assertions) == 3
		}
	}
	if !passed {
		t.Fatal("extraction changed the independently asserted result/completed/iterations on parent", root.ID)
	}
}

func TestConfigurationRejectsUnboundedIterationInsteadOfDroppingMetadata(t *testing.T) {
	project, _ := configurationIterationProject(t)
	for file, text := range project.Files {
		if strings.Contains(text, "maxIterations = 8") {
			project.Files[file] = strings.Replace(text, "maxIterations = 8", "maxIterations = 0", 1)
		}
	}
	if compiled := Compile(project); compiled.Valid {
		t.Fatal("source compiler silently accepted/dropped invalid iteration metadata")
	}
}
