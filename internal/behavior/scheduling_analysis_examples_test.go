package behavior

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"software-studio/internal/model"
)

func schedulingExampleRoot(t *testing.T, bundle model.ComponentBundle) (model.ComponentPackage, []model.PackageLock) {
	t.Helper()
	var root model.ComponentPackage
	dependencies := []model.PackageLock{}
	for _, lock := range bundle.Packages {
		if reference(lock) == bundle.Root {
			root = lock.Package
		} else {
			dependencies = append(dependencies, lock)
		}
	}
	if root.Behavior == nil {
		t.Fatal("missing analytical example root")
	}
	return root, dependencies
}

func TestSchedulingAnalysisExamplesArePortableGraphs(t *testing.T) {
	examples := model.ExampleSchedulingAnalysisBundles()
	if len(examples) != 2 {
		t.Fatalf("expected separate response-time and EDF analytical examples, got %d", len(examples))
	}
	sharedScope := ""
	for _, example := range examples {
		t.Run(example.Root.PackageID, func(t *testing.T) {
			if issues := model.ValidateComponentBundle(example); len(issues) != 0 {
				t.Fatalf("invalid analytical closure: %+v", issues)
			}
			root, _ := schedulingExampleRoot(t, example)
			for _, lock := range example.Packages {
				if lock.Package.Kernel != "composite" || lock.Package.SchemaVersion != 3 {
					t.Fatalf("analytical example requires a portable pure graph, got %s", lock.Package.ID)
				}
				if lock.Package.ID == "sdl.analysis.periodic-task-scope" {
					if sharedScope != "" && sharedScope != lock.Digest {
						t.Fatal("analyses silently changed their shared scope contract")
					}
					sharedScope = lock.Digest
				}
			}
			result, err := Test(context.Background(), example)
			if err != nil || !result.Passed || len(result.Cases) != len(root.Tests) {
				t.Fatalf("analytical definition cases: %+v, %v", result, err)
			}
			name := strings.TrimPrefix(example.Root.PackageID, "sdl.analysis.") + ".bundle.json"
			encoded, err := os.ReadFile(filepath.Join("..", "..", "examples", "analysis", name))
			if err != nil {
				t.Fatal(err)
			}
			var portable model.ComponentBundle
			if err := json.Unmarshal(encoded, &portable); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(example, portable) {
				t.Fatal("checked-in portable analytical bundle differs from the example offered by the studio")
			}
			before := evaluateOK(t, example, root.Tests[0].Inputs)
			after := evaluateOK(t, portable, root.Tests[0].Inputs)
			if !reflect.DeepEqual(before, after) {
				t.Fatal("exported analytical graph requires mutable catalog state")
			}
		})
	}
	if sharedScope == "" {
		t.Fatal("missing shared analytical scope component")
	}
}

func TestResponseTimeIterationBudgetIsNotAnUnschedulabilityProof(t *testing.T) {
	bundle := model.ExampleSchedulingAnalysisBundles()[0]
	root, dependencies := schedulingExampleRoot(t, bundle)
	var values map[string]model.TypedValue
	for _, test := range root.Tests {
		if test.Name == "Iteration exhaustion stays inconclusive" {
			values = test.Inputs
		}
	}
	if values == nil {
		t.Fatal("missing analytical budget example")
	}
	limited := evaluateOK(t, bundle, values)
	if *limited.Outputs["status"].String != "inconclusive" || *limited.Outputs["analysisComplete"].Boolean || *limited.Outputs["lowerResponse"].Integer != 324 || *limited.Outputs["iterations"].Integer != 16 {
		t.Fatalf("exhaustion was misrepresented as a proof: %+v", limited.Outputs)
	}
	found := false
	for i := range root.Behavior.Nodes {
		if root.Behavior.Nodes[i].ID == "response" {
			root.Behavior.Nodes[i].Iteration.MaxIterations = 24
			found = true
		}
	}
	if !found {
		t.Fatal("analytical graph does not expose its iteration budget")
	}
	root.Version = "1.0.1"
	larger, issues := model.PrepareComponentBundle(root, dependencies)
	if len(issues) != 0 {
		t.Fatalf("larger supported analytical budget: %+v", issues)
	}
	converged := evaluateOK(t, larger, values)
	if *converged.Outputs["status"].String != "schedulable" || !*converged.Outputs["analysisComplete"].Boolean || *converged.Outputs["lowerResponse"].Integer != 400 || *converged.Outputs["iterations"].Integer != 21 {
		t.Fatalf("additional bounded work failed to reach the independent fixed point 400: %+v", converged.Outputs)
	}
	if larger.Root.Digest == bundle.Root.Digest {
		t.Fatal("changing the analytical bound did not change content identity")
	}
	seenLastStep, seenSummary := false, false
	for _, event := range converged.Events {
		seenLastStep = seenLastStep || event.Path == "$/response/iteration21"
		seenSummary = seenSummary || event.Path == "$/response" && event.Kind == "iteration" && *event.Outputs["completed"].Boolean
	}
	if !seenLastStep || !seenSummary {
		t.Fatal("analytical evidence omitted the final iteration or completion status")
	}
}

// The oracle schedules the first low-priority job unit by unit at the common
// critical instant; it does not reproduce the graph's ceiling recurrence.
func criticalInstantSchedulable(c1, d1, t1, c2, d2, t2 int64, algorithm string) (bool, bool) {
	first := t1 <= t2
	if algorithm == "DM" {
		first = d1 <= d2
	}
	highC, highD, highT, lowC, lowD := c1, d1, t1, c2, d2
	if !first {
		highC, highD, highT, lowC, lowD = c2, d2, t2, c1, d1
	}
	if highC > highD {
		return false, first
	}
	highRemaining, lowRemaining := int64(0), lowC
	for now := int64(0); now < lowD; now++ {
		if now%highT == 0 {
			highRemaining += highC
		}
		if highRemaining > 0 {
			highRemaining--
		} else {
			lowRemaining--
			if lowRemaining == 0 {
				return true, first
			}
		}
	}
	return false, first
}

func TestResponseTimeAnalysisMatchesIndependentCriticalInstantSchedules(t *testing.T) {
	bundle := model.ExampleSchedulingAnalysisBundles()[0]
	prepared, err := prepare(context.Background(), bundle)
	if err != nil {
		t.Fatal(err)
	}
	for i := int64(0); i < 96; i++ {
		t1, t2 := i%7+2, (i/7)%7+2
		d1, d2 := (i*3)%t1+1, (i*5)%t2+1
		c1, c2 := (i*7)%(d1+2)+1, (i*11)%(d2+2)+1
		for _, algorithm := range []string{"RM", "DM"} {
			values := map[string]model.TypedValue{"c1": integer(c1), "d1": integer(d1), "t1": integer(t1), "o1": integer(0),
				"c2": integer(c2), "d2": integer(d2), "t2": integer(t2), "o2": integer(0), "algorithm": textValue(algorithm)}
			result, err := evaluatePrepared(context.Background(), prepared, values)
			if err != nil {
				t.Fatalf("case %d %s: %v", i, algorithm, err)
			}
			feasible, first := criticalInstantSchedulable(c1, d1, t1, c2, d2, t2, algorithm)
			want := "unschedulable"
			if feasible {
				want = "schedulable"
			}
			if *result.Outputs["status"].String != want || *result.Outputs["task1HigherPriority"].Boolean != first || !*result.Outputs["supported"].Boolean || !*result.Outputs["analysisComplete"].Boolean {
				t.Fatalf("case %d %s C/D/T=(%d/%d/%d,%d/%d/%d), expected %s, task1First=%t: %+v", i, algorithm, c1, d1, t1, c2, d2, t2, want, first, result.Outputs)
			}
		}
	}
}

func TestAnalyticalUnsupportedInputsCannotTriggerUnsafeEagerArithmetic(t *testing.T) {
	for _, bundle := range model.ExampleSchedulingAnalysisBundles() {
		root, _ := schedulingExampleRoot(t, bundle)
		prepared, err := prepare(context.Background(), bundle)
		if err != nil {
			t.Fatal(err)
		}
		for _, overrides := range []map[string]int64{
			{"t1": 0}, {"c1": -1}, {"o2": 3}, {"d1": 9, "t1": 4},
			{"c1": model.MaxBehaviorInteger, "d1": model.MaxBehaviorInteger, "t1": model.MaxBehaviorInteger, "c2": model.MaxBehaviorInteger, "d2": model.MaxBehaviorInteger, "t2": model.MaxBehaviorInteger},
			{"d1": model.SchedulingAnalysisMaxParameter + 1, "t1": model.SchedulingAnalysisMaxParameter + 1},
		} {
			values := cloneValues(root.Tests[0].Inputs)
			for name, value := range overrides {
				values[name] = integer(value)
			}
			result, err := evaluatePrepared(context.Background(), prepared, values)
			if err != nil {
				t.Fatalf("%s must classify unsupported arithmetic context, not execute unsafe branches: %v", bundle.Root.PackageID, err)
			}
			if *result.Outputs["status"].String != "unsupported" || *result.Outputs["supported"].Boolean || *result.Outputs["analysisComplete"].Boolean {
				t.Fatalf("unsupported inputs received a proof: %+v", result.Outputs)
			}
		}
	}
}

func TestEDFScopeUsesExactRationalUtilizationAtItsNumericBound(t *testing.T) {
	bundle := model.ExampleSchedulingAnalysisBundles()[1]
	values := map[string]model.TypedValue{"c1": integer(500_000), "d1": integer(1_000_000), "t1": integer(1_000_000), "o1": integer(0),
		"c2": integer(500_000), "d2": integer(1_000_000), "t2": integer(1_000_000), "o2": integer(0)}
	result := evaluateOK(t, bundle, values)
	if *result.Outputs["status"].String != "schedulable" || *result.Outputs["utilizationNumerator"].Integer != 1_000_000_000_000 || *result.Outputs["utilizationDenominator"].Integer != 1_000_000_000_000 {
		t.Fatalf("exact utilization boundary changed: %+v", result.Outputs)
	}
}
