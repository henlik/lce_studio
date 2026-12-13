package behavior_test

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"software-studio/internal/behavior"
	"software-studio/internal/model"
	"software-studio/internal/state"
)

func collectionExecutionExamples(t *testing.T) []model.StateExample {
	t.Helper()
	examples := model.ExampleCollectionSchedulingStates()
	for _, example := range examples {
		if issues := model.ValidateStateMachineLock(example.Machine); len(issues) != 0 {
			t.Fatalf("invalid state: %+v", issues)
		}
	}
	return examples
}

func TestCollectionSchedulingHandwrittenStateWitnesses(t *testing.T) {
	for _, example := range collectionExecutionExamples(t) {
		t.Run(example.Scenario.Name, func(t *testing.T) {
			result, err := state.Run(context.Background(), example.Machine, example.Scenario)
			if err != nil || !result.Passed {
				t.Fatalf("state witness failed: %v; expectations %+v", err, result.Expectations)
			}
			if !result.Verified || len(result.Steps) != len(example.Scenario.Steps) {
				t.Fatal("missing complete verified evidence")
			}
			if !*result.Instances[0].State["initialized"].Boolean {
				t.Fatal("initializer did not commit")
			}
			if *result.Instances[0].State["deadlineMiss"].Boolean {
				last := result.Steps[len(result.Steps)-1]
				if last.Status != "denied" || last.BeforeRevision != last.AfterRevision || !reflect.DeepEqual(last.Before, last.After) {
					t.Fatal("post-miss command was not denied without mutation")
				}
			}
			encoded, _ := json.Marshal(result)
			t.Logf("operations=%d invocations=%d evidence=%d bytes", result.Operations, result.Invocations, len(encoded))
		})
	}
}

func TestCollectionSchedulingPureBundlesArePortable(t *testing.T) {
	for _, bundle := range model.ExampleCollectionSchedulingBundles() {
		if issues := model.ValidateComponentBundle(bundle); len(issues) != 0 {
			t.Fatal(issues)
		}
		if len(bundle.Packages) >= 50 {
			t.Fatal("portable closure exceeds bounded package capacity")
		}
		encoded, err := json.Marshal(bundle)
		if err != nil {
			t.Fatal(err)
		}
		var copy model.ComponentBundle
		if err := json.Unmarshal(encoded, &copy); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(copy, bundle) {
			t.Fatal("portable scheduler does not roundtrip")
		}
	}
}

func TestCollectionSchedulingExamplesShareOneExactMachine(t *testing.T) {
	examples := collectionExecutionExamples(t)
	for _, example := range examples[1:] {
		if !reflect.DeepEqual(example.Machine, examples[0].Machine) {
			t.Fatal("task data or policy changed the model instead of scenario input")
		}
	}
}

func collectionTaskInput(id string, c, d, period int64) model.TypedValue {
	return model.CollectionSchedulingTaskValue(id, 0, c, d, period)
}
func csTestText(value string) model.TypedValue {
	return model.TypedValue{Type: "string", String: &value}
}

func TestCollectionSchedulingInitializationRejectsUnsupportedInputsWithoutMutation(t *testing.T) {
	base := collectionExecutionExamples(t)[0]
	tasks := func(values ...model.TypedValue) model.TypedValue {
		return model.CollectionSchedulingTaskValues(values...)
	}
	seventeen := []model.TypedValue{}
	for i := 0; i < 17; i++ {
		seventeen = append(seventeen, collectionTaskInput(fmt.Sprintf("t%d", i), 1, 100, 100))
	}
	for _, tc := range []struct {
		name   string
		tasks  model.TypedValue
		policy string
	}{
		{"empty", tasks(), "RM"}, {"too many", tasks(seventeen...), "RM"},
		{"duplicate IDs", tasks(collectionTaskInput("A", 1, 4, 4), collectionTaskInput("A", 1, 6, 6)), "RM"},
		{"empty ID", tasks(collectionTaskInput("", 1, 4, 4)), "RM"},
		{"unsupported policy", tasks(collectionTaskInput("A", 1, 4, 4)), "EDF"},
		{"zero period", tasks(collectionTaskInput("A", 1, 4, 0)), "RM"},
		{"negative WCET", tasks(collectionTaskInput("A", -1, 4, 4)), "RM"},
		{"huge operands", tasks(collectionTaskInput("A", model.MaxBehaviorInteger, model.MaxBehaviorInteger, model.MaxBehaviorInteger)), "RM"},
		{"arbitrary deadline", tasks(collectionTaskInput("A", 1, 5, 4)), "RM"},
		{"nonzero offset", tasks(model.CollectionSchedulingTaskValue("A", 1, 1, 4, 4)), "RM"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			example := cloneStateExample(t, base)
			example.Scenario.Instances[0].Initial = map[string]model.TypedValue{"tasks": tc.tasks, "policy": csTestText(tc.policy)}
			example.Scenario.Steps = example.Scenario.Steps[:1]
			example.Scenario.Expected = []model.StateExpectation{}
			result, err := state.Run(context.Background(), example.Machine, example.Scenario)
			if err != nil {
				t.Fatal("unsupported values crashed eager arithmetic", err)
			}
			instance := result.Instances[0]
			if result.Steps[0].Status != "denied" || instance.Revision != 0 || len(instance.Receipts) != 1 || *instance.State["initialized"].Boolean || len(*instance.State["runtimeTasks"].Collection) != 0 {
				t.Fatal("invalid initialization mutated state", result.Steps[0].Status)
			}
			if !strings.HasPrefix(*instance.Receipts[0].Outputs["status"].String, "unsupported_") {
				t.Fatal("missing explicit unsupported result")
			}
		})
	}
}

func cloneStateExample(t *testing.T, example model.StateExample) model.StateExample {
	t.Helper()
	encoded, err := json.Marshal(example)
	if err != nil {
		t.Fatal(err)
	}
	var copy model.StateExample
	if err := json.Unmarshal(encoded, &copy); err != nil {
		t.Fatal(err)
	}
	return copy
}

// Keep the oracle's scheduling decisions independent from the portable graph.
type collectionOracleTask struct {
	id                                                    string
	c, d, period, order, number, release, remaining, next int64
}

func collectionOracle(values []model.TypedValue, policy string, horizon int) ([]collectionOracleTask, int64, bool, []string) {
	tasks := []collectionOracleTask{}
	for i, value := range values {
		r := value.Record
		tasks = append(tasks, collectionOracleTask{id: *r["taskId"].String, c: *r["wcet"].Integer, d: *r["deadline"].Integer, period: *r["period"].Integer, order: int64(i + 1), number: 1, remaining: *r["wcet"].Integer, next: *r["period"].Integer})
	}
	now := int64(0)
	missed := false
	executed := []string{}
	for tick := 0; tick < horizon; tick++ {
		if missed {
			continue
		}
		chosen := -1
		for i := range tasks {
			if tasks[i].remaining <= 0 || tasks[i].release > now {
				continue
			}
			if chosen < 0 {
				chosen = i
				continue
			}
			priority, previous := tasks[i].period, tasks[chosen].period
			if policy == "DM" {
				priority, previous = tasks[i].d, tasks[chosen].d
			}
			if priority < previous {
				chosen = i
			}
		}
		id := ""
		if chosen >= 0 {
			tasks[chosen].remaining--
			id = tasks[chosen].id
		}
		executed = append(executed, id)
		now++
		for i := range tasks {
			if tasks[i].remaining > 0 && tasks[i].release+tasks[i].d <= now {
				missed = true
			}
		}
		if missed {
			continue
		}
		for i := range tasks {
			if tasks[i].next <= now {
				tasks[i].release = tasks[i].next
				tasks[i].next += tasks[i].period
				tasks[i].remaining = tasks[i].c
				tasks[i].number++
			}
		}
	}
	return tasks, now, missed, executed
}

func TestCollectionSchedulingVariableCountsAndPoliciesMatchIndependentOracle(t *testing.T) {
	base := collectionExecutionExamples(t)[0]
	for _, n := range []int{1, 3, 8, 16} {
		for _, policy := range []string{"RM", "DM"} {
			t.Run(fmt.Sprintf("%s/%d", policy, n), func(t *testing.T) {
				values := []model.TypedValue{}
				for i := 0; i < n; i++ {
					values = append(values, collectionTaskInput(fmt.Sprintf("task-%02d", i), 1, 20, 20))
				}
				example := cloneStateExample(t, base)
				example.Scenario.Instances[0].Initial = map[string]model.TypedValue{"tasks": model.CollectionSchedulingTaskValues(values...), "policy": csTestText(policy)}
				example.Scenario.Expected = []model.StateExpectation{}
				horizon := 20
				example.Scenario.Steps = example.Scenario.Steps[:1]
				for i := 0; i < horizon; i++ {
					revision := int64(i + 1)
					example.Scenario.Steps = append(example.Scenario.Steps, model.StateStep{Kind: "command", InstanceID: "cpu", CommandID: fmt.Sprintf("tick%d", i+1), Command: "tick", ExpectedRevision: &revision, Inputs: map[string]model.TypedValue{}})
				}
				want, wantNow, wantMiss, activity := collectionOracle(values, policy, horizon)
				result, err := state.Run(context.Background(), example.Machine, example.Scenario)
				if err != nil {
					t.Fatal(err)
				}
				actual := result.Instances[0].State
				if *actual["now"].Integer != wantNow || *actual["deadlineMiss"].Boolean != wantMiss {
					t.Fatal("oracle clock/verdict mismatch")
				}
				rows := *actual["runtimeTasks"].Collection
				if len(rows) != n {
					t.Fatal("variable collection size changed")
				}
				for i, value := range rows {
					r := value.Record
					task := want[i]
					for field, expected := range map[string]int64{"wcet": task.c, "deadline": task.d, "period": task.period, "order": task.order, "jobNumber": task.number, "releaseTime": task.release, "absoluteDeadline": task.release + task.d, "remainingTime": task.remaining, "nextRelease": task.next} {
						if *r[field].Integer != expected {
							t.Fatalf("task %d %s got %d want %d", i, field, *r[field].Integer, expected)
						}
					}
				}
				for i, id := range activity {
					if *result.Steps[i+1].Receipt.Outputs["selectedTaskId"].String != id {
						t.Fatalf("tick %d selected wrong task", i+1)
					}
					calls, active := 0, 0
					for _, event := range result.Steps[i+1].Decision.Events {
						if event.Kind == "component_exit" && event.Component != nil && event.Component.PackageID == "sdl.scheduling.execute-runtime-unit" {
							calls++
							if *event.Outputs["executed"].Boolean {
								active++
							}
						}
					}
					wantActive := 0
					if id != "" {
						wantActive = 1
					}
					if calls != 1 || active != wantActive {
						t.Fatalf("tick %d lost truthful Gantt activity calls=%d active=%d", i+1, calls, active)
					}
				}
				encoded, _ := json.Marshal(result)
				t.Logf("tasks=%d horizon=%d evidence=%d operations=%d", n, horizon, len(encoded), result.Operations)
			})
		}
	}
}

func TestCollectionSchedulingInitializationProtocol(t *testing.T) {
	example := collectionExecutionExamples(t)[0]
	zero, one := int64(0), int64(1)
	example.Scenario.Steps = []model.StateStep{
		{Kind: "command", InstanceID: "cpu", CommandID: "tooEarly", Command: "tick", ExpectedRevision: &zero, Inputs: map[string]model.TypedValue{}},
		{Kind: "command", InstanceID: "cpu", CommandID: "start", Command: "initialize", ExpectedRevision: &zero, Inputs: map[string]model.TypedValue{}},
		{Kind: "command", InstanceID: "cpu", CommandID: "startAgain", Command: "initialize", ExpectedRevision: &one, Inputs: map[string]model.TypedValue{}},
	}
	example.Scenario.Expected = []model.StateExpectation{}
	result, err := state.Run(context.Background(), example.Machine, example.Scenario)
	if err != nil {
		t.Fatal(err)
	}
	for i, want := range []string{"not_initialized", "initialized", "already_initialized"} {
		if *result.Steps[i].Receipt.Outputs["status"].String != want {
			t.Fatalf("step %d wrong initialization status", i)
		}
	}
	if result.Instances[0].Revision != 1 || len(result.Instances[0].Receipts) != 3 || *result.Instances[0].State["now"].Integer != 0 || !reflect.DeepEqual(result.Steps[1].After, result.Steps[2].After) {
		t.Fatal("initialization repeated or ticked without authority")
	}
}

func TestCollectionSchedulingMalformedRuntimeIsDeniedBeforeUnsafeArithmetic(t *testing.T) {
	bundles := model.ExampleCollectionSchedulingBundles()
	tasks := model.CollectionSchedulingTaskValues(collectionTaskInput("A", 1, 4, 4), collectionTaskInput("B", 3, 6, 6))
	initialized, err := behavior.Evaluate(context.Background(), bundles[0], map[string]model.TypedValue{"tasks": tasks, "policy": csTestText("RM"), "initialized": {Type: "boolean", Boolean: new(bool)}})
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name   string
		mutate func(map[string]model.TypedValue)
	}{
		{"huge time", func(v map[string]model.TypedValue) { v["now"] = testInt(model.MaxBehaviorInteger) }},
		{"negative time", func(v map[string]model.TypedValue) { v["now"] = testInt(-model.MaxBehaviorInteger) }},
		{"unrecorded overdue job", func(v map[string]model.TypedValue) { v["now"] = testInt(5) }},
		{"skipped release", func(v map[string]model.TypedValue) {
			v["now"] = testInt(5)
			for _, row := range *v["runtimeTasks"].Collection {
				row.Record["remainingTime"] = testInt(0)
			}
		}},
		{"huge job number", func(v map[string]model.TypedValue) {
			(*v["runtimeTasks"].Collection)[0].Record["jobNumber"] = testInt(model.MaxBehaviorInteger)
		}},
		{"huge period", func(v map[string]model.TypedValue) {
			(*v["runtimeTasks"].Collection)[0].Record["period"] = testInt(model.MaxBehaviorInteger)
		}},
		{"negative release", func(v map[string]model.TypedValue) {
			(*v["runtimeTasks"].Collection)[0].Record["nextRelease"] = testInt(-model.MaxBehaviorInteger)
		}},
		{"wrong deadline relationship", func(v map[string]model.TypedValue) {
			(*v["runtimeTasks"].Collection)[0].Record["absoluteDeadline"] = testInt(2)
		}},
		{"duplicate IDs", func(v map[string]model.TypedValue) {
			(*v["runtimeTasks"].Collection)[1].Record["taskId"] = csTestText("A")
		}},
		{"order corruption", func(v map[string]model.TypedValue) { (*v["runtimeTasks"].Collection)[1].Record["order"] = testInt(1) }},
		{"unknown policy", func(v map[string]model.TypedValue) { v["policy"] = csTestText("EDF") }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			truth := true
			values := map[string]model.TypedValue{"runtimeTasks": initialized.Outputs["runtimeTasks"], "now": testInt(0), "policy": csTestText("RM"), "deadlineMiss": {Type: "boolean", Boolean: new(bool)}, "initialized": {Type: "boolean", Boolean: &truth}}
			encoded, _ := json.Marshal(values)
			if err := json.Unmarshal(encoded, &values); err != nil {
				t.Fatal(err)
			}
			tc.mutate(values)
			result, err := behavior.Evaluate(context.Background(), bundles[1], values)
			if err != nil {
				t.Fatal("invalid runtime reached unsafe eager arithmetic", err)
			}
			if *result.Outputs["accepted"].Boolean || !reflect.DeepEqual(result.Outputs["runtimeTasks"], values["runtimeTasks"]) || !reflect.DeepEqual(result.Outputs["nextNow"], values["now"]) {
				t.Fatal("malformed runtime was accepted or changed")
			}
		})
	}
}

func testInt(value int64) model.TypedValue { return model.TypedValue{Type: "integer", Integer: &value} }

func TestCollectionSchedulingPortableArtifacts(t *testing.T) {
	for _, bundle := range model.ExampleCollectionSchedulingBundles() {
		path := filepath.Join("..", "..", "examples", "scheduling", strings.TrimPrefix(bundle.Root.PackageID, "sdl.scheduling.")+".bundle.json")
		encoded, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		var restored model.ComponentBundle
		if err := json.Unmarshal(encoded, &restored); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(bundle, restored) {
			t.Fatal("portable execution artifact differs from canonical graph", path)
		}
	}
	for i, name := range []string{"rm-baseline", "rm-deadline-miss", "rm-relative-deadlines", "dm-relative-deadlines"} {
		path := filepath.Join("..", "..", "examples", "scheduling", name+".state-example.json")
		encoded, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		var restored model.StateExample
		if err := json.Unmarshal(encoded, &restored); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(model.ExampleCollectionSchedulingStates()[i], restored) {
			t.Fatal("state artifact differs from canonical independent witness", path)
		}
	}
}

func TestCollectionSchedulingDifferentPeriodsAndMaximumHorizonMatchOracle(t *testing.T) {
	base := collectionExecutionExamples(t)[0]
	cases := []struct {
		name, policy string
		values       []model.TypedValue
		horizon      int
	}{
		{"RM nonuniform three-task deadlines", "RM", []model.TypedValue{collectionTaskInput("A", 3, 6, 10), collectionTaskInput("B", 2, 4, 20), collectionTaskInput("C", 1, 5, 15)}, 20},
		{"DM nonuniform three-task deadlines", "DM", []model.TypedValue{collectionTaskInput("A", 3, 6, 10), collectionTaskInput("B", 2, 4, 20), collectionTaskInput("C", 1, 5, 15)}, 20},
		{"Execution exceeds own deadline", "RM", []model.TypedValue{collectionTaskInput("A", 2, 1, 4)}, 3},
		{"Mixed periods and releases", "RM", []model.TypedValue{collectionTaskInput("A", 1, 3, 4), collectionTaskInput("B", 2, 5, 6), collectionTaskInput("C", 1, 8, 10)}, 30},
	}
	capacity := []model.TypedValue{}
	for i := 0; i < 16; i++ {
		capacity = append(capacity, collectionTaskInput(fmt.Sprintf("t%d", i), 1, 20, 20))
	}
	cases = append(cases, struct {
		name, policy string
		values       []model.TypedValue
		horizon      int
	}{"16 tasks maximum 63-tick horizon", "RM", capacity, 63})
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			want, wantNow, wantMiss, activity := collectionOracle(tc.values, tc.policy, tc.horizon)
			example := cloneStateExample(t, base)
			example.Scenario.Expected = []model.StateExpectation{}
			example.Scenario.Instances[0].Initial = map[string]model.TypedValue{"tasks": model.CollectionSchedulingTaskValues(tc.values...), "policy": csTestText(tc.policy)}
			example.Scenario.Steps = example.Scenario.Steps[:1]
			for i := 0; i < tc.horizon; i++ {
				revision := int64(i + 1)
				if int64(i) >= wantNow {
					revision = wantNow + 1
				}
				example.Scenario.Steps = append(example.Scenario.Steps, model.StateStep{Kind: "command", InstanceID: "cpu", CommandID: fmt.Sprintf("tick%d", i+1), Command: "tick", ExpectedRevision: &revision, Inputs: map[string]model.TypedValue{}})
			}
			result, err := state.Run(context.Background(), example.Machine, example.Scenario)
			if err != nil {
				t.Fatal(err)
			}
			instance := result.Instances[0]
			if *instance.State["now"].Integer != wantNow || *instance.State["deadlineMiss"].Boolean != wantMiss || instance.Revision != wantNow+1 || len(instance.Receipts) != tc.horizon+1 {
				t.Fatal("oracle clock/miss/protocol mismatch")
			}
			for i, row := range *instance.State["runtimeTasks"].Collection {
				r, w := row.Record, want[i]
				if *r["taskId"].String != w.id || *r["jobNumber"].Integer != w.number || *r["releaseTime"].Integer != w.release || *r["remainingTime"].Integer != w.remaining || *r["nextRelease"].Integer != w.next {
					t.Fatalf("task %d oracle runtime mismatch", i)
				}
			}
			for i, id := range activity {
				if *result.Steps[i+1].Receipt.Outputs["selectedTaskId"].String != id {
					t.Fatalf("tick %d selected wrong task", i)
				}
			}
			encoded, _ := json.Marshal(result)
			t.Logf("tasks=%d ticks=%d bytes=%d operations=%d calls=%d", len(tc.values), tc.horizon, len(encoded), result.Operations, result.Invocations)
		})
	}
}
