package experiment

import (
	"context"
	"encoding/json"
	"reflect"
	"testing"

	"software-studio/internal/model"
	"software-studio/internal/state"
)

func TestSchedulingProjectExamplePinnedPipelineAndInputMapping(t *testing.T) {
	example, err := SchedulingProjectExample(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	definition := example.Definition.Definition
	if len(definition.Nodes) != 9 || len(definition.Outputs) != 13 || len(definition.Timeline) != 1 {
		t.Fatal("missing integrated project contract")
	}
	prepared, err := prepareDefinition(context.Background(), example.Definition)
	if err != nil {
		t.Fatal(err)
	}
	if len(prepared.compiled) != 4 || len(prepared.owners) != 1 {
		t.Fatal("expected four portable preparation stages and one State owner")
	}
	mapping := definition.Timeline[0]
	if mapping.Component.PackageID != "sdl.scheduling.project.execute-job-unit" || mapping.StartInput != "now" || mapping.Duration != 1 || mapping.FlagSlot != "status.deadlineMiss" || mapping.ItemSlot != "jobs" {
		t.Fatal("timeline lost its exact recorded execution mapping")
	}
	dataset, err := ParseDelimited("tasks.txt", []byte("0;1;4;4\n0;3;6;6\n"), example.ImportSpec)
	if err != nil {
		t.Fatal(err)
	}
	rows := *dataset.Values.Collection
	if len(rows) != 2 || *rows[0].Record["taskId"].String != "T1" || *rows[1].Record["order"].Integer != 2 || *rows[1].Record["wcet"].Integer != 3 {
		t.Fatal("project import does not preserve supplied row semantics")
	}
	cases, err := ExpandBatch([]Dataset{dataset}, "tasks", example.BaseInputs, example.Axes, BatchContext{DefinitionDigest: example.Definition.Digest, DataContracts: definition.DataContracts})
	if err != nil {
		t.Fatal(err)
	}
	if len(cases) != 3 {
		t.Fatalf("expected a clear three-policy one-core default, got%d", len(cases))
	}
	if example.Acceptance == nil || len(example.Acceptance.Expectations) != 4320 || len(example.Presets) != 3 {
		t.Fatal("missing independent acceptance data or scoped matrix presets")
	}
	for _, item := range cases {
		if issues := model.ValidateStructuredTypedValue(item.Inputs["request"], definition.DataContracts); len(issues) > 0 {
			t.Fatal(issues)
		}
	}
	data, err := json.Marshal(example.Definition)
	if err != nil {
		t.Fatal(err)
	}
	var restored DefinitionLock
	if err = json.Unmarshal(data, &restored); err != nil {
		t.Fatal(err)
	}
	if _, err = prepareDefinition(context.Background(), restored); err != nil {
		t.Fatal("portable experiment roundtrip lost pins or semantics", err)
	}
	t.Logf("pinned integrated definition %d bytes", len(data))
}

func TestSchedulingProjectExampleCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := SchedulingProjectExample(ctx); err == nil {
		t.Fatal("cancelled construction ignored context")
	}
}

func TestSchedulingProjectExampleFullPresetHasIndependentExpectations(t *testing.T) {
	example, err := SchedulingProjectExample(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	datasets, err := SuppliedSchedulingDatasets(context.Background(), example.ImportSpec)
	if err != nil {
		t.Fatal(err)
	}
	if len(datasets) != 60 {
		t.Fatal("missing supplied datasets", len(datasets))
	}
	cases, err := ExpandBatch(datasets, "tasks", example.BaseInputs, example.Presets[2].Axes, BatchContext{DefinitionDigest: example.Definition.Digest, DataContracts: example.Definition.Definition.DataContracts})
	if err != nil {
		t.Fatal(err)
	}
	if len(cases) != 4320 {
		t.Fatal("incomplete full preset", len(cases))
	}
	for _, item := range cases {
		expected, exists := example.Acceptance.Expectations[item.InputDigest]
		if !exists || expected.Outputs["complete"].Boolean == nil || !*expected.Outputs["complete"].Boolean {
			t.Fatal("independent input digest does not match imported typed records", item.Dataset, item.Inputs["request"])
		}
		if _, exact := expected.Outputs["exitCode"]; !exact && len(expected.AnyOf["exitCode"]) != 2 {
			t.Fatal("independent reference lacks a verdict expectation")
		}
	}
}

func runSchedulingExample(t *testing.T, example SchedulingExample, raw, algorithm string, m int64, heuristic, order string, chunkSize int) (Checkpoint, []Activity, int) {
	t.Helper()
	dataset, err := ParseDelimited("input.txt", []byte(raw), example.ImportSpec)
	if err != nil {
		t.Fatal(err)
	}
	request := RunRequest{Name: "Scheduling project integration", Definition: example.Definition, Inputs: map[string]model.TypedValue{"tasks": dataset.Values, "request": model.SchedulingProjectRequestValue(algorithm, m, heuristic, order)}, Limits: Limits{ChunkTransitions: chunkSize}}
	runner, err := NewRunner(context.Background(), example.Definition)
	if err != nil {
		t.Fatal(err)
	}
	return drainSchedulingRequest(t, runner, request)
}
func drainSchedulingRequest(t *testing.T, runner *Runner, request RunRequest) (Checkpoint, []Activity, int) {
	t.Helper()
	limits, limitErr := NormalizeLimits(request.Limits)
	if limitErr != nil {
		t.Fatal(limitErr)
	}
	cp, err := runner.Start(context.Background(), request)
	if err != nil {
		t.Fatal(err)
	}
	journal := map[string]state.Receipt{}
	reader := func(_ context.Context, owner, instance, command string) (state.Receipt, bool, error) {
		receipt, ok := journal[owner+"/"+instance+"/"+command]
		return receipt, ok, nil
	}
	previous := ""
	activities := []Activity{}
	chunks := 0
	for cp.Status == "running" && chunks < 1000 {
		var chunk Chunk
		cp, chunk, err = runner.Advance(context.Background(), request, cp, chunks, previous, reader)
		if err != nil {
			t.Fatalf("chunk%d failed: %v", chunks, err)
		}
		if chunk.Digest != ChunkDigest(chunk) || chunk.PreviousDigest != previous {
			t.Fatal("broken evidence chain")
		}
		if len(chunk.Steps) > limits.ChunkTransitions {
			t.Fatal("chunk exceeded its requested transition bound", len(chunk.Steps), limits.ChunkTransitions)
		}
		for _, receipt := range chunk.Receipts {
			key := receipt.Owner + "/" + receipt.InstanceID + "/" + receipt.Receipt.CommandID
			if _, exists := journal[key]; exists {
				t.Fatal("receipt journal repeated committed command")
			}
			journal[key] = receipt.Receipt
		}
		for _, step := range chunk.Steps {
			activities = append(activities, step.Activities...)
		}
		previous = chunk.Digest
		chunks++
	}
	if cp.Status != "completed" {
		status, _ := json.Marshal(cp.Variables["runStatus"])
		reason, _ := json.Marshal(cp.Variables["commandReason"])
		t.Fatalf("project did not reach an end: %s %s; runStatus=%s; commandReason=%s", cp.Status, cp.Message, status, reason)
	}
	return cp, activities, chunks
}
func TestSchedulingProjectExampleIntegratedResultPaths(t *testing.T) {
	example, err := SchedulingProjectExample(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name, raw, algorithm string
		m                    int64
		code                 int64
		miss                 int64
		sim                  bool
	}{
		{"analytical positive", "0;1;4;4\n0;3;6;6", "RM", 1, 0, 0, false},
		{"analytical negative", "0;2;4;4\n0;3;6;6", "RM", 1, 3, 0, false},
		{"unsupported FTP interval", "0;1;8;5\n2;1;6;6", "RM", 1, 2, 0, false},
		{"partition failure", "0;3;5;5\n0;3;5;5\n0;3;5;5", "EDF", 2, 1, 0, false},
		{"first simulated miss", "0;1;1;5\n0;3;3;5", "EDF", 1, 4, 3, true},
		{"overlapping-job complete proof", "0;2;5;5\n0;4;10;7", "RM", 1, 0, 0, true},
		{"EDF stronger deadline certificate", "0;2;7;5\n2;1;3;4", "EDF", 1, 0, 0, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cp, activities, _ := runSchedulingExample(t, example, tc.raw, tc.algorithm, tc.m, "FF", "DU", 16)
			if *cp.Outputs["exitCode"].Integer != tc.code || !*cp.Outputs["complete"].Boolean || *cp.Outputs["simulationUsed"].Boolean != tc.sim || *cp.Outputs["firstMissTime"].Integer != tc.miss {
				t.Fatal("wrong integrated project result", cp.Outputs)
			}
			execution, flags := 0, 0
			for _, activity := range activities {
				if activity.Kind == "execution" || activity.Kind == "activity" {
					execution++
				}
				if activity.Kind == "flag" {
					flags++
					if activity.Start != tc.miss {
						t.Fatal("miss marker moved from actual deadline")
					}
				}
			}
			if !tc.sim && (len(cp.Owners) != 0 || len(activities) != 0) {
				t.Fatal("analytical path fabricated execution evidence")
			}
			if tc.sim && execution == 0 {
				t.Fatal("simulated run has no execution evidence", activities)
			}
			if tc.miss > 0 && flags != 1 {
				t.Fatal("first miss must have one marker", activities)
			}
		})
	}
}
func TestSchedulingProjectExampleMoreThanSixtyFourCommandsAndChunkContinuation(t *testing.T) {
	example, err := SchedulingProjectExample(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	raw := "12;7;11;27\n28;2;16;23\n28;1;6;7\n34;4;6;13"
	small, smallActivities, smallChunks := runSchedulingExample(t, example, raw, "RM", 1, "FF", "DU", 7)
	large, largeActivities, largeChunks := runSchedulingExample(t, example, raw, "RM", 1, "FF", "DU", 64)
	if *small.Outputs["exitCode"].Integer != 4 || *small.Outputs["firstMissTime"].Integer != 77 || *small.Outputs["missTaskId"].String != "T1" || *small.Outputs["missJobNumber"].Integer != 3 {
		t.Fatal("lost the real time77 miss beyond old64-step scenario limit", small.Outputs)
	}
	if !reflect.DeepEqual(small.Outputs, large.Outputs) || !reflect.DeepEqual(smallActivities, largeActivities) || !reflect.DeepEqual(small.Owners, large.Owners) {
		t.Fatal("chunk boundaries changed project semantics")
	}
	owner := small.Owners["simulation"].State.Instances[0]
	if owner.Revision != 78 || owner.ReceiptCount != 78 {
		t.Fatal("continuation did not preserve all command receipts", owner.Revision, owner.ReceiptCount)
	}
	if smallChunks <= 1 || largeChunks <= 1 {
		t.Fatal("chunk-size comparison did not exercise continuation", smallChunks, largeChunks)
	}
	t.Logf("time77 witness retained across%d versus%dchunks", smallChunks, largeChunks)
}
