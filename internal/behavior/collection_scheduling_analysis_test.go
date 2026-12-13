package behavior

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"software-studio/internal/model"
)

type analysisTask struct {
	id                   string
	c, d, period, offset int64
}

func analysisTaskCollection(tasks ...analysisTask) model.TypedValue {
	lock := model.CollectionSchedulingTaskData()
	ref := &model.DataTypeRef{ContractID: lock.Contract.ID, Version: lock.Contract.Version, Digest: lock.Digest, Record: "PeriodicTask"}
	items := []model.TypedValue{}
	for _, task := range tasks {
		items = append(items, model.TypedValue{Type: "record", RecordRef: ref, Record: map[string]model.TypedValue{"taskId": textValue(task.id), "wcet": integer(task.c), "deadline": integer(task.d), "period": integer(task.period), "offset": integer(task.offset)}})
	}
	return model.TypedValue{Type: "collection", RecordRef: ref, Collection: &items}
}

func collectionAnalysisInput(policy string, tasks ...analysisTask) map[string]model.TypedValue {
	return map[string]model.TypedValue{"tasks": analysisTaskCollection(tasks...), "policy": textValue(policy)}
}

func collectionAnalysisBundle(t *testing.T) model.ComponentBundle {
	t.Helper()
	items := model.ExampleCollectionSchedulingAnalysisBundles()
	if len(items) != 1 {
		t.Fatalf("expected one task collection analytical model, got %d", len(items))
	}
	return items[0]
}

func TestCollectionSchedulingAnalysisNativeExamplesAndCapacity(t *testing.T) {
	bundle := collectionAnalysisBundle(t)
	root, dependencies := schedulingExampleRoot(t, bundle)
	if root.EvaluationProfile != "collections" || len(root.Behavior.Inputs) != 2 || len(root.Behavior.Outputs) != 8 {
		t.Fatal("analysis must use one typed task collection, one policy, and explicit result metadata")
	}
	shared := model.CollectionSchedulingTaskData()
	if root.Behavior.Inputs[0].RecordRef.Digest != shared.Digest {
		t.Fatal("analysis does not reuse the execution model's exact input contract")
	}
	for _, lock := range bundle.Packages {
		if lock.Package.Kernel != "composite" || len(lock.Package.Behavior.Nodes) > 32 {
			t.Fatal("analysis escaped the portable graphical model")
		}
	}
	result, err := Test(context.Background(), bundle)
	if err != nil || !result.Passed {
		t.Fatalf("independent analytical examples failed: %+v, %v", result, err)
	}
	for _, native := range root.Tests {
		if native.Name == "Sixteen task records with deterministic ties" {
			r, err := Evaluate(context.Background(), bundle, native.Inputs)
			if err != nil {
				t.Fatal(err)
			}
			t.Logf("16 tasks: %d actual operations, %d actual component calls, %d trace events", r.Operations, r.Invocations, len(r.Events))
			if r.TraceMode != "calls" || len(r.Events) >= r.Operations || r.Operations <= 256 {
				t.Fatal("collection analysis did not use bounded summarized collection evaluation")
			}
			iterations := 0
			for _, event := range r.Events {
				if event.Kind == "iteration" && event.Outputs["iterations"].Integer != nil {
					iterations++
				}
			}
			if iterations < 16 {
				t.Fatal("summary evidence lost the per-task fixed-point stops")
			}
		}
	}
	root.EvaluationProfile = ""
	if _, issues := model.PrepareComponentBundle(root, dependencies); len(issues) == 0 {
		t.Fatal("nested collection work silently escaped the ordinary 256-operation profile")
	}
}

func TestCollectionSchedulingAnalysisUnsupportedInputsNeverProducePartialProofs(t *testing.T) {
	bundle := collectionAnalysisBundle(t)
	valid := analysisTask{"A", 1, 4, 4, 0}
	cases := []struct {
		name, policy string
		tasks        []analysisTask
	}{
		{"empty", "RM", nil}, {"policy", "EDF", []analysisTask{valid}},
		{"empty ID", "RM", []analysisTask{{"", 1, 4, 4, 0}}},
		{"duplicate ID", "RM", []analysisTask{valid, valid}},
		{"offset", "RM", []analysisTask{{"A", 1, 4, 4, 1}}},
		{"arbitrary deadline", "DM", []analysisTask{{"A", 1, 5, 4, 0}}},
		{"zero period", "RM", []analysisTask{{"A", 1, 1, 0, 0}}},
		{"negative period", "RM", []analysisTask{{"A", 1, 1, -1, 0}}},
		{"zero WCET", "RM", []analysisTask{{"A", 0, 4, 4, 0}}},
		{"negative WCET", "RM", []analysisTask{{"A", -1, 4, 4, 0}}},
		{"unsafe eager context", "RM", []analysisTask{{"A", model.MaxBehaviorInteger, 1, model.MaxBehaviorInteger, 0}}},
	}
	over := []analysisTask{}
	for i := 0; i < 17; i++ {
		over = append(over, analysisTask{fmt.Sprint(i), 1, 32, 32, 0})
	}
	cases = append(cases, struct {
		name, policy string
		tasks        []analysisTask
	}{"capacity", "DM", over})
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r, err := Evaluate(context.Background(), bundle, collectionAnalysisInput(tc.policy, tc.tasks...))
			if err != nil {
				t.Fatal("unsupported values reached unsafe analytical arithmetic", err)
			}
			if *r.Outputs["status"].String != "unsupported" || *r.Outputs["supported"].Boolean || *r.Outputs["analysisComplete"].Boolean || *r.Outputs["allTasksComplete"].Boolean || len(*r.Outputs["results"].Collection) != 0 || *r.Outputs["taskCount"].Integer != int64(len(tc.tasks)) {
				t.Fatalf("unsupported collection produced a partial proof: %+v", r.Outputs)
			}
		})
	}
}

func TestCollectionSchedulingAnalysisBudgetAndDeadlineWitnessAreDistinct(t *testing.T) {
	bundle := collectionAnalysisBundle(t)
	values := collectionAnalysisInput("RM", analysisTask{"H", 19, 20, 20, 0}, analysisTask{"L", 20, 1000, 1000, 0})
	r, err := Evaluate(context.Background(), bundle, values)
	if err != nil {
		t.Fatal(err)
	}
	if *r.Outputs["status"].String != "inconclusive" || *r.Outputs["analysisComplete"].Boolean {
		t.Fatal("iteration exhaustion was treated as an infeasibility proof")
	}
	rows := *r.Outputs["results"].Collection
	if *rows[1].Record["responseTime"].Integer != 324 || *rows[1].Record["iterations"].Integer != 16 || *rows[1].Record["analysisComplete"].Boolean {
		t.Fatal("missing bounded numerical witness")
	}
	// A task that cannot finish even without interference is a supported failure.
	r, err = Evaluate(context.Background(), bundle, collectionAnalysisInput("DM", analysisTask{"own-work", 5, 4, 4, 0}))
	if err != nil || *r.Outputs["status"].String != "unschedulable" || !*r.Outputs["supported"].Boolean || !*r.Outputs["analysisComplete"].Boolean {
		t.Fatal("C>D should prove unschedulability, not be classified as unsupported", r.Outputs, err)
	}
	// A proven miss remains decisive even when another task has not converged.
	r, err = Evaluate(context.Background(), bundle, collectionAnalysisInput("RM", analysisTask{"H", 19, 20, 20, 0}, analysisTask{"L", 20, 1000, 1000, 0}, analysisTask{"M", 1001, 1000, 1000, 0}))
	if err != nil || *r.Outputs["status"].String != "unschedulable" || !*r.Outputs["analysisComplete"].Boolean || *r.Outputs["allTasksComplete"].Boolean {
		t.Fatal("a conclusive missed deadline was lost behind a separate exhausted recurrence", r.Outputs, err)
	}
}

func TestCollectionSchedulingAnalysisPreservesInputOrderForPriorityTies(t *testing.T) {
	bundle := collectionAnalysisBundle(t)
	for _, policy := range []string{"RM", "DM"} {
		r, err := Evaluate(context.Background(), bundle, collectionAnalysisInput(policy, analysisTask{"Z", 1, 8, 8, 0}, analysisTask{"A", 1, 8, 8, 0}, analysisTask{"M", 1, 8, 8, 0}))
		if err != nil {
			t.Fatal(err)
		}
		for i, row := range *r.Outputs["results"].Collection {
			if *row.Record["responseTime"].Integer != int64(i+1) || *row.Record["order"].Integer != int64(i) {
				t.Fatal("priority ties used lexicographic IDs or mutable job order")
			}
		}
	}
}

// This oracle runs integer CPU intervals through a complete synchronous period.
// It uses no response-time recurrence and catches priority, interference and
// deadline-boundary mistakes in the analytical graph independently.
func collectionSchedulingTickOracle(tasks []analysisTask, policy string) bool {
	gcd := func(a, b int64) int64 {
		for b != 0 {
			a, b = b, a%b
		}
		return a
	}
	horizon := int64(1)
	for _, task := range tasks {
		horizon = horizon / gcd(horizon, task.period) * task.period
	}
	remaining, deadlines := make([]int64, len(tasks)), make([]int64, len(tasks))
	for i, task := range tasks {
		remaining[i], deadlines[i] = task.c, task.d
	}
	for now := int64(0); now < horizon; now++ {
		selected := -1
		for i, task := range tasks {
			if remaining[i] == 0 {
				continue
			}
			priority := task.period
			if policy == "DM" {
				priority = task.d
			}
			if selected < 0 {
				selected = i
				continue
			}
			old := tasks[selected].period
			if policy == "DM" {
				old = tasks[selected].d
			}
			if priority < old {
				selected = i
			}
		}
		if selected >= 0 {
			remaining[selected]--
		}
		for i := range tasks {
			if remaining[i] > 0 && deadlines[i] <= now+1 {
				return false
			}
		}
		for i, task := range tasks {
			if (now+1)%task.period == 0 {
				remaining[i], deadlines[i] = task.c, now+1+task.d
			}
		}
	}
	return true
}

func TestCollectionSchedulingAnalysisAgainstIndependentThreeTaskSchedules(t *testing.T) {
	bundle := collectionAnalysisBundle(t)
	periods := [][3]int64{{3, 4, 6}, {4, 5, 8}, {4, 6, 8}, {5, 6, 10}}
	cases := 0
	for _, periods := range periods {
		for mask := 0; mask < 8; mask++ {
			for deadlines := 0; deadlines < 3; deadlines++ {
				tasks := make([]analysisTask, 3)
				for i, period := range periods {
					d := period
					if deadlines == 1 && i == 0 || deadlines == 2 && i > 0 {
						d--
					}
					tasks[i] = analysisTask{string(rune('A' + i)), 1 + int64((mask>>i)&1), d, period, 0}
				}
				for _, policy := range []string{"RM", "DM"} {
					want := collectionSchedulingTickOracle(tasks, policy)
					r, err := Evaluate(context.Background(), bundle, collectionAnalysisInput(policy, tasks...))
					if err != nil {
						t.Fatal(err)
					}
					status := *r.Outputs["status"].String
					if status == "inconclusive" || status == "unsupported" || (status == "schedulable") != want {
						t.Fatalf("%s %v: analytical status %s disagrees with independent CPU schedule (%t)", policy, tasks, status, want)
					}
					cases++
				}
			}
		}
	}
	if cases != 192 {
		t.Fatal("lost coverage of three-task RM/DM scheduling cases", cases)
	}
}

func TestCollectionSchedulingAnalysisPortableArtifact(t *testing.T) {
	bundle := collectionAnalysisBundle(t)
	path := filepath.Join("..", "..", "examples", "analysis", "collection-response-time.bundle.json")
	encoded, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var portable model.ComponentBundle
	if err := json.Unmarshal(encoded, &portable); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(bundle, portable) {
		t.Fatal("portable task collection analysis differs from the model offered by the studio")
	}
}
