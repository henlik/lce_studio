package behavior_test

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"sort"
	"testing"

	"software-studio/internal/behavior"
	"software-studio/internal/model"
	"software-studio/internal/state"
)

func TestSchedulingProjectExecutionArtifacts(t *testing.T) {
	for _, bundle := range []model.ComponentBundle{model.SchedulingProjectInitialize(), model.SchedulingProjectTick()} {
		if issues := model.ValidateComponentBundle(bundle); len(issues) != 0 {
			t.Fatal(issues)
		}
		encoded, _ := json.Marshal(bundle)
		t.Logf("%s packages=%d bytes=%d", bundle.Root.PackageID, len(bundle.Packages), len(encoded))
	}
	m := model.SchedulingProjectMachine()
	if issues := model.ValidateStateMachineLock(m); len(issues) != 0 {
		t.Fatal(issues)
	}
	encoded, _ := json.Marshal(m)
	t.Logf("machine bytes=%d", len(encoded))
}

func TestSchedulingProjectVersionedNativeDefinitionTests(t *testing.T) {
	for _, bundle := range []model.ComponentBundle{model.SchedulingProjectInitialize(), model.SchedulingProjectTick()} {
		result, err := behavior.Test(context.Background(), bundle)
		if err != nil || !result.Passed || len(result.Cases) == 0 {
			t.Fatalf("native tests %s: %+v %v", bundle.Root.PackageID, result, err)
		}
	}
}

func spTestInputs(tasks []model.TypedValue, policy string, cores int64, end int64) map[string]model.TypedValue {
	coreValues, plans := []model.TypedValue{}, []model.TypedValue{}
	for i := int64(1); i <= cores; i++ {
		coreValues = append(coreValues, model.SchedulingProjectCoreValue(i, 0))
		plans = append(plans, model.SchedulingProjectIntervalValue(i, end, true, "bounded_demonstration"))
	}
	return map[string]model.TypedValue{"tasks": model.SchedulingProjectCollection("Task", tasks...), "cores": model.SchedulingProjectCollection("Core", coreValues...), "jobs": model.SchedulingProjectCollection("Job"), "intervals": model.SchedulingProjectCollection("Interval", plans...), "request": model.SchedulingProjectRequestValue(policy, cores, "FF", "DU"), "now": {Type: "integer", Integer: spIntPtr(0)}, "status": model.SchedulingProjectInitialStatus()}
}
func spIntPtr(v int64) *int64 { return &v }
func spRun(t *testing.T, b model.ComponentBundle, inputs map[string]model.TypedValue) behavior.Result {
	t.Helper()
	r, err := behavior.Evaluate(context.Background(), b, inputs)
	if err != nil {
		t.Fatal(err)
	}
	return r
}
func spCommit(inputs map[string]model.TypedValue, r behavior.Result) {
	inputs["jobs"] = r.Outputs["newJobs"]
	inputs["now"] = r.Outputs["nextNow"]
	inputs["status"] = r.Outputs["newStatus"]
}

func TestSchedulingProjectExecutionBaseline(t *testing.T) {
	inputs := spTestInputs([]model.TypedValue{model.SchedulingProjectTaskValue("T1", 1, 0, 1, 4, 4, 1), model.SchedulingProjectTaskValue("T2", 2, 0, 3, 6, 6, 1)}, "RM", 1, 12)
	init, tick := model.SchedulingProjectInitialize(), model.SchedulingProjectTick()
	r := spRun(t, init, inputs)
	if !*r.Outputs["accepted"].Boolean {
		t.Fatal(r.Outputs)
	}
	spCommit(inputs, r)
	for i := 0; i < 12; i++ {
		r = spRun(t, tick, inputs)
		if !*r.Outputs["accepted"].Boolean {
			t.Fatalf("tick%d: %+v", i+1, r.Outputs)
		}
		spCommit(inputs, r)
	}
	if *inputs["now"].Integer != 12 || !*inputs["status"].Record["stopped"].Boolean || *inputs["status"].Record["deadlineMiss"].Boolean || *inputs["status"].Record["status"].String != "witness_complete" {
		t.Fatal(inputs)
	}
	jobs := *inputs["jobs"].Collection
	if len(jobs) != 2 || *jobs[0].Record["jobNumber"].Integer != 4 || *jobs[1].Record["jobNumber"].Integer != 3 {
		t.Fatal(jobs)
	}
	r = spRun(t, tick, inputs)
	if *r.Outputs["accepted"].Boolean || *r.Outputs["nextNow"].Integer != 12 {
		t.Fatal("stopped tick mutated", r.Outputs)
	}
}

type projectOracleTask struct {
	id                                string
	order, offset, c, d, period, core int64
}
type projectOracleJob struct {
	task                                 projectOracleTask
	number, release, deadline, remaining int64
}

func (j projectOracleJob) value() model.TypedValue {
	return model.SchedulingProjectRecord("Job", map[string]model.TypedValue{"taskId": csTestText(j.task.id), "taskOrder": {Type: "integer", Integer: spIntPtr(j.task.order)}, "jobNumber": {Type: "integer", Integer: spIntPtr(j.number)}, "coreId": {Type: "integer", Integer: spIntPtr(j.task.core)}, "releaseTime": {Type: "integer", Integer: spIntPtr(j.release)}, "absoluteDeadline": {Type: "integer", Integer: spIntPtr(j.deadline)}, "remainingTime": {Type: "integer", Integer: spIntPtr(j.remaining)}, "period": {Type: "integer", Integer: spIntPtr(j.task.period)}, "relativeDeadline": {Type: "integer", Integer: spIntPtr(j.task.d)}})
}

// This imperative test oracle retains separate jobs and uses a sorted ready
// queue. It does not call model graph builders or use their comparator helpers.
func projectOracle(tasks []projectOracleTask, policy string, ends []int64, horizon int) ([]model.TypedValue, int64, bool, []string) {
	jobs := []projectOracleJob{}
	activities := []string{}
	release := func(now, before int64) {
		for _, task := range tasks {
			if before < ends[task.core-1] && task.c > 0 && now >= task.offset && (now-task.offset)%task.period == 0 {
				jobs = append(jobs, projectOracleJob{task: task, number: (now-task.offset)/task.period + 1, release: now, deadline: now + task.d, remaining: task.c})
			}
		}
	}
	release(0, 0)
	for now := int64(0); now < int64(horizon); now++ {
		for core, end := range ends {
			if now >= end {
				continue
			}
			indices := []int{}
			for i, j := range jobs {
				if j.task.core == int64(core+1) && j.release <= now && j.remaining > 0 {
					indices = append(indices, i)
				}
			}
			sort.Slice(indices, func(a, b int) bool {
				left, right := jobs[indices[a]], jobs[indices[b]]
				lk, rk := left.task.period, right.task.period
				if policy == "DM" {
					lk, rk = left.task.d, right.task.d
				}
				if policy == "EDF" {
					lk, rk = left.deadline, right.deadline
				}
				if lk != rk {
					return lk < rk
				}
				if left.task.order != right.task.order {
					return left.task.order < right.task.order
				}
				return left.release < right.release
			})
			if len(indices) > 0 {
				i := indices[0]
				jobs[i].remaining--
				activities = append(activities, fmt.Sprintf("%d:%d:%s#%d", now, core+1, jobs[i].task.id, jobs[i].number))
			}
		}
		unfinished := jobs[:0]
		miss := false
		for _, j := range jobs {
			if j.remaining > 0 {
				unfinished = append(unfinished, j)
				if now < ends[j.task.core-1] && j.deadline <= now+1 {
					miss = true
				}
			}
		}
		jobs = unfinished
		if miss {
			out := []model.TypedValue{}
			for _, j := range jobs {
				out = append(out, j.value())
			}
			return out, now + 1, true, activities
		}
		release(now+1, now)
	}
	out := []model.TypedValue{}
	for _, j := range jobs {
		out = append(out, j.value())
	}
	return out, int64(horizon), false, activities
}

func TestSchedulingProjectPoliciesOffsetsOverlapAndFrozenCores(t *testing.T) {
	fixtures := []struct {
		name    string
		tasks   []projectOracleTask
		ends    []int64
		horizon int
	}{
		{"offsets_and_miss", []projectOracleTask{{"T1", 1, 3, 5, 15, 27, 1}, {"T2", 2, 13, 4, 10, 19, 1}, {"T3", 3, 10, 5, 18, 22, 1}, {"T4", 4, 9, 1, 9, 18, 1}, {"T5", 5, 10, 1, 2, 8, 1}}, []int64{50}, 50},
		{"overlapping_jobs", []projectOracleTask{{"T1", 1, 0, 2, 5, 5, 1}, {"T2", 2, 0, 4, 10, 7, 1}}, []int64{14}, 14},
		{"zero_work_and_offsets", []projectOracleTask{{"zero", 1, 0, 0, 1, 1, 1}, {"later", 2, 2, 1, 4, 4, 1}}, []int64{11}, 11},
		{"frozen_endpoint", []projectOracleTask{{"short", 1, 0, 1, 1, 1, 1}, {"long", 2, 0, 1, 7, 7, 2}}, []int64{3, 12}, 12},
		{"relative_vs_absolute", []projectOracleTask{{"A", 1, 0, 3, 6, 10, 1}, {"B", 2, 0, 2, 4, 20, 1}}, []int64{8}, 8},
	}
	initialize, tick := model.SchedulingProjectInitialize(), model.SchedulingProjectTick()
	for _, fixture := range fixtures {
		for _, policy := range []string{"RM", "DM", "EDF"} {
			t.Run(fixture.name+"_"+policy, func(t *testing.T) {
				values := []model.TypedValue{}
				for _, task := range fixture.tasks {
					values = append(values, model.SchedulingProjectTaskValue(task.id, task.order, task.offset, task.c, task.d, task.period, task.core))
				}
				inputs := spTestInputs(values, policy, int64(len(fixture.ends)), fixture.ends[len(fixture.ends)-1])
				plans := []model.TypedValue{}
				for core, end := range fixture.ends {
					plans = append(plans, model.SchedulingProjectIntervalValue(int64(core+1), end, true, "bounded_demonstration"))
				}
				inputs["intervals"] = model.SchedulingProjectCollection("Interval", plans...)
				r := spRun(t, initialize, inputs)
				if !*r.Outputs["accepted"].Boolean {
					t.Fatal("initializer denied", r.Outputs)
				}
				spCommit(inputs, r)
				actualActivities := []string{}
				for n := 0; n < fixture.horizon; n++ {
					before := *inputs["now"].Integer
					r = spRun(t, tick, inputs)
					if !*r.Outputs["accepted"].Boolean {
						t.Fatalf("unexpected denial at%d: %+v", before, r.Outputs)
					}
					for _, event := range r.Events {
						if event.Kind == "component_exit" && event.Component != nil && event.Component.PackageID == "sdl.scheduling.project.execute-job-unit" {
							if executed, ok := event.Outputs["executed"]; ok && *executed.Boolean {
								job := event.Outputs["updated"].Record
								actualActivities = append(actualActivities, fmt.Sprintf("%d:%d:%s#%d", before, *job["coreId"].Integer, *job["taskId"].String, *job["jobNumber"].Integer))
							}
						}
					}
					spCommit(inputs, r)
					if *r.Outputs["stopped"].Boolean {
						break
					}
				}
				expected, now, miss, activities := projectOracle(fixture.tasks, policy, fixture.ends, fixture.horizon)
				if *inputs["now"].Integer != now || *inputs["status"].Record["deadlineMiss"].Boolean != miss || !reflect.DeepEqual(*inputs["jobs"].Collection, expected) {
					t.Fatalf("oracle mismatch: now=%d/%d miss=%t/%t jobs=%+v/%+v", *inputs["now"].Integer, now, *inputs["status"].Record["deadlineMiss"].Boolean, miss, *inputs["jobs"].Collection, expected)
				}
				if !reflect.DeepEqual(actualActivities, activities) {
					t.Fatalf("execution evidence mismatch: actual=%v expected=%v", actualActivities, activities)
				}
				if fixture.name == "offsets_and_miss" && policy == "RM" {
					if now != 45 || len(expected) != 1 || *expected[0].Record["taskId"].String != "T1" || *expected[0].Record["remainingTime"].Integer != 1 {
						t.Fatal("lost independently hand-checked first miss")
					}
				}
			})
		}
	}
}

func TestSchedulingProjectIncompleteCapacityIsAtomic(t *testing.T) {
	task := projectOracleTask{"backlog", 1, 0, 1000, 1000, 1, 1}
	inputs := spTestInputs([]model.TypedValue{model.SchedulingProjectTaskValue(task.id, 1, 0, task.c, task.d, task.period, 1)}, "RM", 1, 1000)
	jobs := []model.TypedValue{}
	for i := int64(0); i < 64; i++ {
		jobs = append(jobs, (projectOracleJob{task: task, number: i + 1, release: i, deadline: i + 1000, remaining: 1000}).value())
	}
	inputs["jobs"] = model.SchedulingProjectCollection("Job", jobs...)
	inputs["now"] = model.TypedValue{Type: "integer", Integer: spIntPtr(63)}
	status := model.SchedulingProjectInitialStatus()
	status.Record["initialized"] = model.TypedValue{Type: "boolean", Boolean: boolPtr(true)}
	inputs["status"] = status
	r := spRun(t, model.SchedulingProjectTick(), inputs)
	if *r.Outputs["accepted"].Boolean || *r.Outputs["complete"].Boolean || !reflect.DeepEqual(r.Outputs["newJobs"], inputs["jobs"]) || !reflect.DeepEqual(r.Outputs["newStatus"], inputs["status"]) || *r.Outputs["nextNow"].Integer != 63 {
		t.Fatal("capacity failure committed partial work", r.Outputs)
	}
}
func boolPtr(v bool) *bool { return &v }

func TestSchedulingProjectStateFirstMissAndReplay(t *testing.T) {
	values := []model.TypedValue{model.SchedulingProjectTaskValue("T1", 1, 0, 1, 1, 5, 1), model.SchedulingProjectTaskValue("T2", 2, 0, 3, 3, 5, 1)}
	inputs := spTestInputs(values, "RM", 1, 5)
	initial := map[string]model.TypedValue{}
	for k, v := range inputs {
		initial[k] = v
	}
	steps := []model.StateStep{{Kind: "command", InstanceID: "cpu", CommandID: "init", Command: "initialize", Inputs: map[string]model.TypedValue{}, ExpectedRevision: spIntPtr(0)}}
	for i := 0; i < 4; i++ {
		revision := int64(i + 1)
		if i == 3 {
			revision = 4
		}
		steps = append(steps, model.StateStep{Kind: "command", InstanceID: "cpu", CommandID: fmt.Sprintf("tick%d", i+1), Command: "tick", ExpectedRevision: &revision, Inputs: map[string]model.TypedValue{}})
	}
	steps = append(steps, steps[3])
	scenario := model.StateScenario{SchemaVersion: 1, Name: "First miss commits then denial and replay", Instances: []model.StateInstance{{ID: "cpu", Name: "CPU", Initial: initial}}, Steps: steps, Expected: []model.StateExpectation{}}
	r, err := state.Run(context.Background(), model.SchedulingProjectMachine(), scenario)
	if err != nil {
		t.Fatal(err)
	}
	instance := r.Instances[0]
	if instance.Revision != 4 || len(instance.Receipts) != 5 || *instance.State["now"].Integer != 3 || len(*instance.State["jobs"].Collection) != 1 {
		t.Fatal("wrong protocol state", instance)
	}
	if r.Steps[4].Status != "denied" || r.Steps[5].Status != "replayed" {
		t.Fatal("expected denial and replay", r.Steps[4].Status, r.Steps[5].Status)
	}
}

func TestSchedulingProjectAnalyticalCoreCertificateSkipsSimulation(t *testing.T) {
	inputs := spTestInputs([]model.TypedValue{
		model.SchedulingProjectTaskValue("proved", 1, 0, 1, 1, 1, 1),
		model.SchedulingProjectTaskValue("simulated", 2, 0, 1, 2, 2, 2),
	}, "RM", 2, 2)
	inputs["intervals"] = model.SchedulingProjectCollection("Interval",
		model.SchedulingProjectIntervalValue(1, 0, false, "analytical_certificate"),
		model.SchedulingProjectIntervalValue(2, 2, true, "ftp_synchronous_deadline"))
	r := spRun(t, model.SchedulingProjectInitialize(), inputs)
	if !*r.Outputs["accepted"].Boolean || len(*r.Outputs["newJobs"].Collection) != 1 {
		t.Fatal("mixed preparation certificates were rejected or generated unnecessary jobs", r.Outputs)
	}
	spCommit(inputs, r)
	tick := model.SchedulingProjectTick()
	for i := 0; i < 2; i++ {
		r = spRun(t, tick, inputs)
		if !*r.Outputs["accepted"].Boolean {
			t.Fatal(r.Outputs)
		}
		spCommit(inputs, r)
	}
	if !*r.Outputs["stopped"].Boolean || *inputs["status"].Record["exitCode"].Integer != 0 {
		t.Fatal("theorem-backed mixed run did not complete", inputs["status"])
	}
	for _, job := range *inputs["jobs"].Collection {
		if *job.Record["coreId"].Integer != 2 {
			t.Fatal("analytically proved core entered simulation", job)
		}
	}
}
