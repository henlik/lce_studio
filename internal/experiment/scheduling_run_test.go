package experiment

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
	"sync"
	"testing"

	"software-studio/internal/model"
)

func TestSchedulingRunAllSuppliedOneCoreRequests(t *testing.T) {
	example, err := SchedulingProjectExample(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	runner, err := NewRunner(context.Background(), example.Definition)
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile("../behavior/testdata/scheduling-project-tasksets.json")
	if err != nil {
		t.Fatal(err)
	}
	fixtures := map[string][][4]int64{}
	if err = json.Unmarshal(data, &fixtures); err != nil {
		t.Fatal(err)
	}
	data, err = os.ReadFile("../behavior/testdata/scheduling-project-verdicts.json")
	if err != nil {
		t.Fatal(err)
	}
	type oracle struct {
		Schedulable bool  `json:"schedulable"`
		FirstMiss   int64 `json:"firstMiss"`
	}
	expected := map[string]map[string]oracle{}
	if err = json.Unmarshal(data, &expected); err != nil {
		t.Fatal(err)
	}
	paths := []string{}
	for path := range fixtures {
		paths = append(paths, path)
	}
	sort.Strings(paths)
	counts := map[string]int{}
	maxClock := int64(0)
	for _, path := range paths {
		rows := fixtures[path]
		raw := ""
		arbitrary, async := false, false
		for _, row := range rows {
			raw += fmt.Sprintf("%d;%d;%d;%d\n", row[0], row[1], row[2], row[3])
			arbitrary = arbitrary || row[2] > row[3]
			async = async || row[0] != rows[0][0]
		}
		dataset, err := ParseDelimited(path, []byte(raw), example.ImportSpec)
		if err != nil {
			t.Fatal(err)
		}
		for _, algorithm := range []string{"RM", "DM", "EDF"} {
			t.Run(path+"/"+algorithm, func(t *testing.T) {
				want := expected[path][algorithm]
				allowed := []model.TypedValue{}
				integer := func(n int64) model.TypedValue { return model.TypedValue{Type: "integer", Integer: &n} }
				unsupported := algorithm != "EDF" && arbitrary && async
				if unsupported {
					allowed = []model.TypedValue{integer(2)}
				} else if want.Schedulable {
					allowed = []model.TypedValue{integer(0)}
				} else {
					allowed = []model.TypedValue{integer(3), integer(4)}
				}
				truth := true
				request := RunRequest{Name: path + " " + algorithm, Definition: example.Definition, Inputs: map[string]model.TypedValue{"tasks": dataset.Values, "request": model.SchedulingProjectRequestValue(algorithm, 1, "FF", "DU")}, Expected: &Expected{Outputs: map[string]model.TypedValue{"complete": {Type: "boolean", Boolean: &truth}}, AnyOf: map[string][]model.TypedValue{"exitCode": allowed}}, Limits: Limits{ChunkTransitions: 32, MaxTransitions: 10000}}
				cp, activities, _ := drainSchedulingRequest(t, runner, request)
				if !cp.Verified || !cp.Passed {
					t.Fatalf("independent full-engine acceptance failed: %+v %+v", cp.Outputs, cp.Issues)
				}
				code := *cp.Outputs["exitCode"].Integer
				counts[algorithm+fmt.Sprint(code)]++
				if code == 4 && *cp.Outputs["firstMissTime"].Integer != want.FirstMiss {
					t.Fatal("first miss disagrees with independent oracle", cp.Outputs, want.FirstMiss)
				}
				flags := 0
				for _, activity := range activities {
					if activity.Kind == "flag" {
						flags++
					}
					if code == 4 && (activity.Kind == "activity" || activity.Kind == "idle") && activity.End > want.FirstMiss {
						t.Fatal("simulation continued after first miss", activity)
					}
				}
				if code == 4 && flags != 1 {
					t.Fatal("missing or repeated first-miss marker", flags)
				}
				for _, owner := range cp.Owners {
					now := *owner.State.Instances[0].State["now"].Integer
					if now > maxClock {
						maxClock = now
					}
				}
				if !*cp.Outputs["simulationUsed"].Boolean && len(activities) > 0 {
					t.Fatal("analytical result fabricated a schedule")
				}
			})
		}
	}
	t.Logf("all180 integrated requests complete; route counts=%v, largest actually simulated endpoint=%d", counts, maxClock)
}

func TestSchedulingRunOffsetDeadlineMissesBeyondLegacyScenarioLimit(t *testing.T) {
	example, err := SchedulingProjectExample(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		algorithm string
		at        int64
		job       int64
	}{{"RM", 77, 3}, {"DM", 77, 3}, {"EDF", 158, 6}} {
		t.Run(tc.algorithm, func(t *testing.T) {
			cp, _, _ := runSchedulingExample(t, example, "12;7;11;27\n28;2;16;23\n28;1;6;7\n34;4;6;13", tc.algorithm, 1, "FF", "DU", 32)
			if *cp.Outputs["exitCode"].Integer != 4 || *cp.Outputs["firstMissTime"].Integer != tc.at || *cp.Outputs["missJobNumber"].Integer != tc.job {
				t.Fatal("legacy64-step boundary changed actual result", cp.Outputs)
			}
			owner := cp.Owners["simulation"].State.Instances[0]
			if owner.ReceiptCount != int(tc.at)+1 || owner.Revision != tc.at+1 {
				t.Fatal("lost continuation protocol", owner.ReceiptCount, owner.Revision)
			}
		})
	}
}

func TestSchedulingRunOriginalTaskOrderAndMixedCoreCertificates(t *testing.T) {
	example, err := SchedulingProjectExample(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	// IU placement reverses these equal-period tasks. Priority must still follow
	// original rows, otherwise an invalid positive RM certificate appears.
	for _, order := range []string{"DU", "IU"} {
		cp, _, _ := runSchedulingExample(t, example, "0;3;4;5\n0;1;1;5", "RM", 1, "FF", order, 32)
		if *cp.Outputs["exitCode"].Integer != 3 {
			t.Fatal("partition sort changed priority ties", order, cp.Outputs)
		}
	}
	// WF separates the implicit task from the arbitrary-deadline task. Core1
	// is proved analytically; core2 finishes its own one-unit busy interval.
	cp, activities, _ := runSchedulingExample(t, example, "0;1;4;4\n0;1;8;5", "RM", 2, "WF", "DU", 32)
	if *cp.Outputs["exitCode"].Integer != 0 || !*cp.Outputs["simulationUsed"].Boolean {
		t.Fatal("mixed analytic/simulated core certificates were not combined", cp.Outputs)
	}
	analyses := *cp.Outputs["analyses"].Collection
	if *analyses[0].Record["status"].String != "schedulable" || *analyses[1].Record["status"].String != "inconclusive" {
		t.Fatal("lost independent core decision routes", analyses)
	}
	for _, activity := range activities {
		if activity.Kind == "activity" && activity.Lane != "2" {
			t.Fatal("analytically proved core received fabricated execution", activity)
		}
	}
	if !strings.Contains(*cp.Outputs["reason"].String, "complete") {
		t.Log("simulation reason", *cp.Outputs["reason"].String)
	}
}

func TestSchedulingRunZeroWorkAndUnusedCoreMaterialization(t *testing.T) {
	example, err := SchedulingProjectExample(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	zero, activities, _ := runSchedulingExample(t, example, "0;0;8;999983\n2;0;6;999979", "RM", 17, "WF", "DU", 32)
	if *zero.Outputs["exitCode"].Integer != 0 || !*zero.Outputs["complete"].Boolean || *zero.Outputs["simulationUsed"].Boolean || len(zero.Owners) > 0 || len(activities) > 0 || *zero.Outputs["reason"].String != "zero_work" {
		t.Fatal("zero work unnecessarily required a huge hyperperiod", zero.Outputs)
	}
	for _, cores := range []int64{17, 1000000, model.MaxBehaviorInteger} {
		for _, heuristic := range []string{"FF", "WF"} {
			cp, _, _ := runSchedulingExample(t, example, "0;1;4;4\n0;1;5;5", "RM", cores, heuristic, "DU", 32)
			if *cp.Outputs["exitCode"].Integer != 0 || len(*cp.Outputs["cores"].Collection) != 2 {
				t.Fatal("unused empty cores changed feasibility or materialized unbounded memory", cores, heuristic, cp.Outputs)
			}
		}
	}
	mixed, _, _ := runSchedulingExample(t, example, "0;1;4;4\n0;1;8;5", "RM", 1000000, "WF", "DU", 32)
	if *mixed.Outputs["exitCode"].Integer != 0 || !*mixed.Outputs["simulationUsed"].Boolean {
		t.Fatal("execution did not admit the equivalent finite core set", mixed.Outputs)
	}
	overload, _, _ := runSchedulingExample(t, example, "0;11;20;10", "RM", 17, "FF", "DU", 32)
	if *overload.Outputs["exitCode"].Integer != 1 {
		t.Fatal("effective one core incorrectly bypassed requested multiprocessor packing", overload.Outputs)
	}
}

// The full matrix is opt-in because it executes every case through the actual
// generic interpreter, State owner, receipt journal and evidence extraction.
// Its expectations come from the independently generated embedded artifact.
func TestSchedulingRunAllSuppliedMatrices(t *testing.T) {
	if os.Getenv("SDL_FULL_PROJECT_MATRIX") != "1" {
		t.Skip("set SDL_FULL_PROJECT_MATRIX=1 to execute all4320 independent requests")
	}
	example, err := SchedulingProjectExample(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	runner, err := NewRunner(context.Background(), example.Definition)
	if err != nil {
		t.Fatal(err)
	}
	datasets, err := SuppliedSchedulingDatasets(context.Background(), example.ImportSpec)
	if err != nil {
		t.Fatal(err)
	}
	cases, err := ExpandBatch(datasets, "tasks", example.BaseInputs, example.Presets[2].Axes, BatchContext{DefinitionDigest: example.Definition.Digest, DataContracts: example.Definition.Definition.DataContracts})
	if err != nil {
		t.Fatal(err)
	}
	if len(cases) != 4320 {
		t.Fatal("incomplete actual execution matrix", len(cases))
	}
	counts := map[string]int{}
	maxClock := int64(0)
	simulated := 0
	completed := 0
	var stats sync.Mutex
	active := make(chan struct{}, 4)
	t.Run("cases", func(t *testing.T) {
		for index, item := range cases {
			t.Run(fmt.Sprintf("case%04d_%s", index, item.ID[:12]), func(t *testing.T) {
				t.Parallel()
				active <- struct{}{}
				defer func() { <-active }()
				expected, exists := example.Acceptance.Expectations[item.InputDigest]
				if !exists {
					t.Fatal("missing independent expectation", item.Dataset, item.InputDigest)
				}
				request := RunRequest{Name: item.Dataset + " full matrix", Definition: example.Definition, Inputs: item.Inputs, Expected: &expected, Limits: Limits{ChunkTransitions: 64, MaxTransitions: 10000}}
				cp, _, _ := drainSchedulingRequest(t, runner, request)
				if !cp.Verified || !cp.Passed {
					t.Fatalf("actual matrix failed case%d %s request=%+v outputs=%+v issues=%+v", index, item.Dataset, item.Inputs["request"].Record, cp.Outputs, cp.Issues)
				}
				algorithm := *item.Inputs["request"].Record["algorithm"].String
				stats.Lock()
				defer stats.Unlock()
				counts[algorithm+fmt.Sprint(*cp.Outputs["exitCode"].Integer)]++
				if *cp.Outputs["simulationUsed"].Boolean {
					simulated++
				}
				for _, owner := range cp.Owners {
					now := *owner.State.Instances[0].State["now"].Integer
					if now > maxClock {
						maxClock = now
					}
				}
				completed++
				if completed%720 == 0 {
					t.Logf("actual matrix progress%d/%d", completed, len(cases))
				}
			})
		}
	})
	if t.Failed() || completed != len(cases) {
		t.Fatalf("full actual matrix incomplete: %d/%d requests passed", completed, len(cases))
	}
	t.Logf("all4320 actual integrated requests passed; route counts=%v, simulated=%d, maxactualclock=%d", counts, simulated, maxClock)
}
