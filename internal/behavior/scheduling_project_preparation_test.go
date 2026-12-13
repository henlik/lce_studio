package behavior

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"sync"
	"testing"

	"software-studio/internal/model"
)

var preparationExamplesOnce sync.Once
var preparationExamples []model.ComponentBundle

func projectPreparationBundle(t *testing.T, id string) model.ComponentBundle {
	t.Helper()
	preparationExamplesOnce.Do(func() { preparationExamples = model.SchedulingProjectPreparationBundles() })
	for _, bundle := range preparationExamples {
		if bundle.Root.PackageID == "sdl.scheduling.project."+id {
			return bundle
		}
	}
	t.Fatal("missing preparation stage", id)
	return model.ComponentBundle{}
}

func TestSchedulingProjectPreparationNativeDefinitionTests(t *testing.T) {
	for _, bundle := range model.SchedulingProjectPreparationBundles() {
		result, err := Test(context.Background(), bundle)
		if err != nil || !result.Passed {
			t.Fatalf("native definition tests failed for%s: %+v %v", bundle.Root.PackageID, result, err)
		}
		root, _ := schedulingExampleRoot(t, bundle)
		if len(root.Tests) == 0 {
			t.Fatal("portable root has no versioned learning fixtures", bundle.Root.PackageID)
		}
	}
}

func preparationFixtures(t *testing.T) map[string][][4]int64 {
	t.Helper()
	data, err := os.ReadFile("testdata/scheduling-project-tasksets.json")
	if err != nil {
		t.Fatal(err)
	}
	rows := map[string][][4]int64{}
	if err = json.Unmarshal(data, &rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 60 {
		t.Fatal("missing supplied fixtures", len(rows))
	}
	return rows
}
func TestSchedulingProjectPreparationAllSixtyTasksetsThreePolicies(t *testing.T) {
	type expected struct {
		Schedulable bool  `json:"schedulable"`
		FirstMiss   int64 `json:"firstMiss"`
	}
	data, err := os.ReadFile("testdata/scheduling-project-verdicts.json")
	if err != nil {
		t.Fatal(err)
	}
	verdicts := map[string]map[string]expected{}
	if err = json.Unmarshal(data, &verdicts); err != nil {
		t.Fatal(err)
	}
	counts := map[string]int{}
	for path, rows := range preparationFixtures(t) {
		for _, algorithm := range []string{"RM", "DM", "EDF"} {
			t.Run(path+"/"+algorithm, func(t *testing.T) {
				_, cores, final := projectRunPreparation(t, rows, algorithm, 1, "FF", "DU")
				result := final.Outputs["result"].Record
				status := *result["status"].String
				counts[algorithm+":"+status]++
				want := verdicts[path][algorithm]
				switch status {
				case "schedulable":
					if !want.Schedulable {
						t.Fatal("false analytical certificate", path, algorithm, result)
					}
				case "unschedulable_analytical":
					if want.Schedulable {
						t.Fatal("false negative analytical certificate", path, algorithm, result)
					}
				case "unsupported":
					arbitrary, async := false, false
					for _, row := range rows {
						arbitrary = arbitrary || row[2] > row[3]
						async = async || row[0] != rows[0][0]
					}
					if algorithm == "EDF" || !arbitrary || !async {
						t.Fatal("unjustified unsupported result", path, algorithm, result)
					}
				case "ready_to_simulate":
					interval := cores[0].Outputs["interval"].Record
					if !*interval["complete"].Boolean || !*interval["supported"].Boolean || !*interval["requiresSimulation"].Boolean {
						t.Fatal("incomplete interval presented as ready", interval)
					}
					if want.FirstMiss > 0 && want.FirstMiss > *interval["end"].Integer {
						t.Fatalf("false feasibility endpoint %d before first miss %d", *interval["end"].Integer, want.FirstMiss)
					}
				default:
					t.Fatal("fixture preparation did not finish", path, algorithm, result)
				}
			})
		}
	}
	t.Log(counts)
}
func independentProjectPartition(rows [][4]int64, m int64, heuristic, order string) []int64 {
	indices := make([]int, len(rows))
	for i := range indices {
		indices[i] = i
	}
	sort.SliceStable(indices, func(i, j int) bool {
		a, b := rows[indices[i]], rows[indices[j]]
		left, right := a[1]*b[3], b[1]*a[3]
		if order == "DU" {
			return left > right
		}
		return left < right
	})
	h := int64(1)
	gcd := func(a, b int64) int64 {
		for b != 0 {
			a, b = b, a%b
		}
		return a
	}
	for _, row := range rows {
		h = h / gcd(h, row[3]) * row[3]
	}
	loads := make([]int64, m)
	assigned := make([]int64, len(rows))
	cursor := 0
	for _, i := range indices {
		units := rows[i][1] * (h / rows[i][3])
		choice := -1
		for c := range loads {
			if heuristic == "NF" && c < cursor {
				continue
			}
			if loads[c]+units > h {
				continue
			}
			if choice < 0 || heuristic == "BF" && loads[c] > loads[choice] || heuristic == "WF" && loads[c] < loads[choice] {
				choice = c
			}
		}
		if choice < 0 {
			return nil
		}
		assigned[i] = int64(choice + 1)
		loads[choice] += units
		if heuristic == "NF" {
			cursor = choice
		}
	}
	return assigned
}
func TestSchedulingProjectPreparationAllSuppliedTwoCorePartitionRequests(t *testing.T) {
	bundle := projectPreparationBundle(t, "partition")
	for path, rows := range preparationFixtures(t) {
		for _, heuristic := range []string{"FF", "NF", "BF", "WF"} {
			for _, order := range []string{"DU", "IU"} {
				t.Run(path+"/"+heuristic+order, func(t *testing.T) {
					want := independentProjectPartition(rows, 2, heuristic, order)
					r := prepEval(t, bundle, map[string]model.TypedValue{"tasks": projectTasks(rows...), "request": model.SchedulingProjectRequestValue("RM", 2, heuristic, order)})
					if !*r.Outputs["complete"].Boolean || !*r.Outputs["valid"].Boolean {
						t.Fatal("fixture capacity or validation failure", r.Outputs)
					}
					if (want == nil) != *r.Outputs["failed"].Boolean {
						t.Fatal("independent packing verdict mismatch", want, r.Outputs)
					}
					if want != nil {
						for i, item := range *r.Outputs["assignedTasks"].Collection {
							if *item.Record["coreId"].Integer != want[i] || *item.Record["order"].Integer != int64(i+1) {
								t.Fatal("independent packing assignment mismatch", want, r.Outputs["assignedTasks"])
							}
						}
					}
				})
			}
		}
	}
}
func projectTasks(rows ...[4]int64) model.TypedValue {
	items := []model.TypedValue{}
	for i, row := range rows {
		items = append(items, model.SchedulingProjectTaskValue(fmt.Sprintf("T%d", i+1), int64(i+1), row[0], row[1], row[2], row[3], 0))
	}
	return model.SchedulingProjectCollection("Task", items...)
}
func prepEval(t *testing.T, bundle model.ComponentBundle, inputs map[string]model.TypedValue) Result {
	t.Helper()
	result, err := Evaluate(context.Background(), bundle, inputs)
	if err != nil {
		t.Fatal(err)
	}
	return result
}
func projectRunPreparation(t *testing.T, rows [][4]int64, algorithm string, m int64, heuristic, sort string) (Result, []Result, Result) {
	t.Helper()
	partition := projectPreparationBundle(t, "partition")
	coreStage := projectPreparationBundle(t, "analyse-core")
	finalStage := projectPreparationBundle(t, "finalize")
	tasks := projectTasks(rows...)
	request := model.SchedulingProjectRequestValue(algorithm, m, heuristic, sort)
	p := prepEval(t, partition, map[string]model.TypedValue{"tasks": tasks, "request": request})
	if !*p.Outputs["proceed"].Boolean {
		return p, nil, Result{Outputs: map[string]model.TypedValue{"result": p.Outputs["result"]}}
	}
	analyses := []model.TypedValue{}
	intervals := []model.TypedValue{}
	cores := []Result{}
	for _, core := range *p.Outputs["cores"].Collection {
		r := prepEval(t, coreStage, map[string]model.TypedValue{"tasks": p.Outputs["assignedTasks"], "request": request, "core": core, "hyperperiod": p.Outputs["hyperperiod"]})
		analyses = append(analyses, r.Outputs["analysis"])
		intervals = append(intervals, r.Outputs["interval"])
		cores = append(cores, r)
	}
	f := prepEval(t, finalStage, map[string]model.TypedValue{"analyses": model.SchedulingProjectCollection("Analysis", analyses...), "intervals": model.SchedulingProjectCollection("Interval", intervals...)})
	return p, cores, f
}
func TestSchedulingProjectPreparationDecisionRoutes(t *testing.T) {
	cases := []struct {
		name, algorithm string
		rows            [][4]int64
		status          string
		code            int64
		end             int64
	}{
		{"RM exact positive", "RM", [][4]int64{{0, 1, 4, 4}, {0, 3, 6, 6}}, "schedulable", 0, 0},
		{"RM exact negative", "RM", [][4]int64{{0, 2, 4, 4}, {0, 3, 6, 6}}, "unschedulable_analytical", 3, 0},
		{"EDF utilization one", "EDF", [][4]int64{{0, 2, 4, 4}, {0, 3, 6, 6}}, "schedulable", 0, 0},
		{"EDF constrained miss requires simulation", "EDF", [][4]int64{{0, 1, 1, 5}, {0, 3, 3, 5}}, "ready_to_simulate", -1, 4},
		{"RM overlapping jobs busy period", "RM", [][4]int64{{0, 2, 5, 5}, {0, 4, 10, 7}}, "ready_to_simulate", -1, 14},
		{"offset envelope counterexample", "RM", [][4]int64{{10, 1, 19, 34}, {16, 4, 5, 9}, {3, 1, 3, 3}}, "ready_to_simulate", -1, 350},
		{"unsupported offset arbitrary FTP", "DM", [][4]int64{{0, 1, 8, 5}, {2, 1, 6, 6}}, "unsupported", 2, 0},
		{"zero work bypasses unsupported", "RM", [][4]int64{{0, 0, 8, 5}, {2, 0, 6, 6}}, "schedulable", 0, 0},
		{"own impossible bypasses unsupported", "RM", [][4]int64{{0, 1, 8, 5}, {2, 7, 6, 6}}, "unschedulable_analytical", 3, 0},
		{"mixed zero WCET reference", "RM", [][4]int64{{0, 0, 4, 4}, {0, 1, 6, 6}}, "schedulable", 0, 0},
		{"common origin exact negative", "RM", [][4]int64{{18, 1, 1, 5}, {18, 3, 3, 5}}, "unschedulable_analytical", 3, 0},
		{"EDF arbitrary stronger envelope", "EDF", [][4]int64{{0, 2, 7, 5}, {2, 1, 3, 4}}, "schedulable", 0, 0},
		{"EDF failed DM envelope stays unknown", "EDF", [][4]int64{{0, 2, 3, 4}, {0, 3, 6, 6}}, "ready_to_simulate", -1, 12},
		{"EDF exhausted DM envelope stays unknown", "EDF", [][4]int64{{0, 19, 20, 20}, {0, 20, 999, 1000}}, "ready_to_simulate", -1, 400},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p, cores, r := projectRunPreparation(t, tc.rows, tc.algorithm, 1, "FF", "DU")
			if !*p.Outputs["proceed"].Boolean {
				t.Fatalf("partition denied %+v", p.Outputs)
			}
			result := r.Outputs["result"].Record
			if *result["status"].String != tc.status || *result["exitCode"].Integer != tc.code {
				t.Fatalf("want %s/%d got %+v", tc.status, tc.code, result)
			}
			if tc.end > 0 && *cores[0].Outputs["interval"].Record["end"].Integer != tc.end {
				t.Fatalf("interval %+v want end%d", cores[0].Outputs["interval"], tc.end)
			}
		})
	}
}

func TestSchedulingProjectPreparationEDFStricterEnvelopeRetainsOriginalDeadlines(t *testing.T) {
	rows := [][4]int64{{0, 2, 7, 5}, {2, 1, 3, 4}}
	p, cores, result := projectRunPreparation(t, rows, "EDF", 1, "FF", "DU")
	if *result.Outputs["result"].Record["exitCode"].Integer != 0 || *cores[0].Outputs["analysis"].Record["reason"].String != "tighter_deadline_dm_envelope_edf_optimality" {
		t.Fatal("missing scoped EDF positive certificate", cores[0].Outputs)
	}
	for i, item := range *p.Outputs["assignedTasks"].Collection {
		if *item.Record["deadline"].Integer != rows[i][2] || *item.Record["offset"].Integer != rows[i][0] {
			t.Fatal("analytical copy mutated actual scheduler records")
		}
	}
}

func TestSchedulingProjectPreparationPeriodicIntervalsUseEachCoreHyperperiod(t *testing.T) {
	stage := projectPreparationBundle(t, "analyse-core")
	// Core1's exact utilization is one, represented in GLOBAL denominator
	// units. Its local periods are both4; a task on another core must not
	// inflate either its FTP Sn+H bound or EDF Omax+2H bound.
	for _, otherPeriod := range []int64{5, 7} {
		globalH := 4 * otherPeriod
		tasks := model.SchedulingProjectCollection("Task", model.SchedulingProjectTaskValue("T1", 1, 0, 2, 2, 4, 1), model.SchedulingProjectTaskValue("T2", 2, 1, 2, 3, 4, 1), model.SchedulingProjectTaskValue("T3", 3, 0, 1, otherPeriod, otherPeriod, 2))
		for _, algorithm := range []string{"RM", "DM", "EDF"} {
			t.Run(fmt.Sprintf("%s_global%d_local4", algorithm, globalH), func(t *testing.T) {
				request := model.SchedulingProjectRequestValue(algorithm, 2, "WF", "DU")
				result := prepEval(t, stage, map[string]model.TypedValue{"tasks": tasks, "request": request, "core": model.SchedulingProjectCoreValue(1, globalH), "hyperperiod": integer(globalH)})
				analysis := result.Outputs["analysis"].Record
				interval := result.Outputs["interval"].Record
				want := int64(5)
				method := "ftp_asynchronous_periodic"
				if algorithm == "EDF" {
					want = 9
					method = "edf_asynchronous_periodic"
				}
				if *analysis["status"].String != "inconclusive" || *analysis["complete"].Boolean {
					t.Fatal("global utilization units were incorrectly compared to the local hyperperiod", result.Outputs)
				}
				if !*result.Outputs["complete"].Boolean || !*interval["complete"].Boolean || !*interval["supported"].Boolean || !*interval["requiresSimulation"].Boolean || *interval["end"].Integer != want || *interval["method"].String != method {
					t.Fatalf("other core inflated interval; want end%d fromlocalH4, got%+v", want, interval)
				}
				other := prepEval(t, stage, map[string]model.TypedValue{"tasks": tasks, "request": request, "core": model.SchedulingProjectCoreValue(2, 4), "hyperperiod": integer(globalH)})
				if *other.Outputs["analysis"].Record["status"].String != "schedulable" || *other.Outputs["interval"].Record["requiresSimulation"].Boolean {
					t.Fatal("unrelated core lost its analytical certificate", other.Outputs)
				}
			})
		}
	}
}
func TestSchedulingProjectPreparationPartitionHeuristics(t *testing.T) {
	for _, heuristic := range []string{"FF", "NF", "BF", "WF"} {
		for _, sort := range []string{"DU", "IU"} {
			t.Run(heuristic+sort, func(t *testing.T) {
				p, _, _ := projectRunPreparation(t, [][4]int64{{0, 1, 2, 2}, {0, 3, 10, 10}, {0, 1, 5, 5}}, "EDF", 2, heuristic, sort)
				if !*p.Outputs["proceed"].Boolean {
					t.Fatal(p.Outputs)
				}
				for i, task := range *p.Outputs["assignedTasks"].Collection {
					if *task.Record["order"].Integer != int64(i+1) {
						t.Fatal("lost row order")
					}
					id := *task.Record["coreId"].Integer
					if id < 1 || id > 2 {
						t.Fatal("bad core", id)
					}
				}
			})
		}
	}
	for _, heuristic := range []string{"FF", "NF", "BF", "WF"} {
		p, _, r := projectRunPreparation(t, [][4]int64{{0, 3, 5, 5}, {0, 3, 5, 5}, {0, 3, 5, 5}}, "RM", 2, heuristic, "DU")
		if *p.Outputs["proceed"].Boolean || *r.Outputs["result"].Record["exitCode"].Integer != 1 {
			t.Fatal("packing failure lost", heuristic, p.Outputs)
		}
	}
	for _, heuristic := range []string{"FF", "NF", "BF", "WF"} {
		p, _, _ := projectRunPreparation(t, [][4]int64{{0, 3, 5, 5}, {0, 1, 2, 2}, {0, 2, 5, 5}, {0, 2, 5, 5}}, "EDF", 2, heuristic, "DU")
		if *p.Outputs["failed"].Boolean != (heuristic == "NF") {
			t.Fatal("Next Fit revisited closed core", heuristic, p.Outputs)
		}
	}
}
func TestSchedulingProjectPreparationInvalidAndCapacityNeverBecomeProofs(t *testing.T) {
	bundle := projectPreparationBundle(t, "partition")
	request := model.SchedulingProjectRequestValue("RM", 1, "FF", "DU")
	for _, rows := range [][][4]int64{{{0, 1, 1, 0}}, {{-1, 1, 1, 4}}, {{0, -1, 1, 4}}, {{0, 1, 1, 1_000_001}}, {{0, 1, 1, 999983}, {0, 1, 1, 999979}}} {
		r := prepEval(t, bundle, map[string]model.TypedValue{"tasks": projectTasks(rows...), "request": request})
		if *r.Outputs["proceed"].Boolean || *r.Outputs["result"].Record["complete"].Boolean || *r.Outputs["result"].Record["exitCode"].Integer != -1 {
			t.Fatal("invalid/incomplete preparation granted proof", r.Outputs)
		}
	}
}

func TestSchedulingProjectPreparationPublicStagesRejectInvalidProofContexts(t *testing.T) {
	partition, cores, _ := projectRunPreparation(t, [][4]int64{{0, 1, 4, 4}, {0, 1, 5, 5}}, "RM", 1, "FF", "DU")
	stage := projectPreparationBundle(t, "analyse-core")
	request := model.SchedulingProjectRequestValue("RM", 1, "FF", "DU")
	for _, h := range []int64{-1, 0, 1, model.MaxBehaviorInteger} {
		r := prepEval(t, stage, map[string]model.TypedValue{"tasks": partition.Outputs["assignedTasks"], "request": request, "core": (*partition.Outputs["cores"].Collection)[0], "hyperperiod": integer(h)})
		if *r.Outputs["complete"].Boolean || *r.Outputs["analysis"].Record["complete"].Boolean || *r.Outputs["interval"].Record["complete"].Boolean {
			t.Fatal("bad utilization denominator produced proof", h, r.Outputs)
		}
	}
	final := projectPreparationBundle(t, "finalize")
	a := cores[0].Outputs["analysis"]
	i := cores[0].Outputs["interval"]
	badInterval := model.SchedulingProjectIntervalValue(2, 0, false, "analytical_certificate")
	for _, inputs := range []map[string]model.TypedValue{{"analyses": model.SchedulingProjectCollection("Analysis", a, a), "intervals": model.SchedulingProjectCollection("Interval", i, i)}, {"analyses": model.SchedulingProjectCollection("Analysis", a), "intervals": model.SchedulingProjectCollection("Interval", badInterval)}} {
		r := prepEval(t, final, inputs)
		if *r.Outputs["result"].Record["complete"].Boolean || *r.Outputs["result"].Record["exitCode"].Integer != -1 {
			t.Fatal("mismatched per-core summaries granted certificate", r.Outputs)
		}
	}
}

func TestSchedulingProjectPreparationSixteenTaskAndCoreBudgets(t *testing.T) {
	rows := [][4]int64{}
	for i := 0; i < 16; i++ {
		rows = append(rows, [4]int64{0, 1, 64, 64})
	}
	p, cores, r := projectRunPreparation(t, rows, "DM", 16, "WF", "IU")
	if !*p.Outputs["proceed"].Boolean || len(cores) != 16 || *r.Outputs["result"].Record["exitCode"].Integer != 0 {
		t.Fatal("declared collection capacity did not execute", p.Outputs, r.Outputs)
	}
	t.Logf("partition %d operations/%d calls; per-core first %d/%d", p.Operations, p.Invocations, cores[0].Operations, cores[0].Invocations)
}
