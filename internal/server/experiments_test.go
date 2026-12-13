package server

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
	"time"

	"software-studio/internal/experiment"
	"software-studio/internal/model"
	"software-studio/internal/store"
)

type experimentHTTP struct {
	server  *Server
	http    *httptest.Server
	session store.AuthSession
}

func newExperimentHTTP(t *testing.T) *experimentHTTP {
	t.Helper()
	s := testServer(t)
	session, _ := testSessions.Load(s)
	h := &experimentHTTP{server: s, http: httptest.NewServer(s), session: session.(store.AuthSession)}
	t.Cleanup(func() {
		h.http.Close()
		if err := s.Close(); err != nil {
			t.Error(err)
		}
	})
	return h
}
func (h *experimentHTTP) request(t *testing.T, method, path string, value any) (int, http.Header, []byte) {
	t.Helper()
	var raw []byte
	var err error
	if value != nil {
		raw, err = json.Marshal(value)
		if err != nil {
			t.Fatal(err)
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	r, err := http.NewRequestWithContext(ctx, method, h.http.URL+path, bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	r.AddCookie(&http.Cookie{Name: sessionCookie, Value: h.session.Token})
	r.Header.Set("X-CSRF-Token", h.session.CSRFToken)
	if value != nil {
		r.Header.Set("Content-Type", "application/json")
	}
	response, err := h.http.Client().Do(r)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	body, err := io.ReadAll(io.LimitReader(response.Body, 64<<20))
	if err != nil {
		t.Fatal(err)
	}
	return response.StatusCode, response.Header, body
}
func experimentDecode[T any](t *testing.T, code, want int, body []byte) T {
	t.Helper()
	if code != want {
		if len(body) > 4096 {
			body = body[:4096]
		}
		t.Fatalf("HTTP%d expected%d: %s", code, want, body)
	}
	var result T
	if err := json.Unmarshal(body, &result); err != nil {
		t.Fatalf("invalid JSON response: %v", err)
	}
	return result
}
func (h *experimentHTTP) example(t *testing.T) experiment.SchedulingExample {
	code, _, body := h.request(t, "GET", "/api/experiments/examples/scheduling", nil)
	return experimentDecode[experiment.SchedulingExample](t, code, 200, body)
}
func (h *experimentHTTP) run(t *testing.T, id string) store.ExperimentRunRecord {
	code, _, body := h.request(t, "GET", "/api/experiments/runs/"+id, nil)
	return experimentDecode[store.ExperimentRunRecord](t, code, 200, body)
}
func (h *experimentHTTP) wait(t *testing.T, id string, predicate func(store.ExperimentRunRecord) bool) store.ExperimentRunRecord {
	t.Helper()
	deadline := time.Now().Add(90 * time.Second)
	var run store.ExperimentRunRecord
	for time.Now().Before(deadline) {
		run = h.run(t, id)
		if predicate(run) {
			return run
		}
		if run.Status == "failed" || run.Status == "resource_limit" || run.Status == "inconclusive" {
			t.Fatalf("experiment stopped before expected condition: %s %s", run.Status, run.Message)
		}
		time.Sleep(30 * time.Millisecond)
	}
	t.Fatalf("experiment timeout: status%s sequence%d message%s", run.Status, run.Checkpoint.Sequence, run.Message)
	return run
}
func experimentInteger(n int64) model.TypedValue {
	return model.TypedValue{Type: "integer", Integer: &n}
}
func experimentString(s string) model.TypedValue { return model.TypedValue{Type: "string", String: &s} }
func experimentBoolean(v bool) model.TypedValue {
	return model.TypedValue{Type: "boolean", Boolean: &v}
}

func TestExperimentsHTTPWorkerBeyond64AndEvidence(t *testing.T) {
	h := newExperimentHTTP(t)
	example := h.example(t)
	fixtures := []struct {
		name, raw, policy string
		miss              int64
		expected          *experiment.Expected
	}{
		{"RM miss45", "3;5;15;27\n13;4;10;19\n10;5;18;22\n9;1;9;18\n10;1;2;8\n", "RM", 45, &experiment.Expected{Outputs: map[string]model.TypedValue{"exitCode": experimentInteger(4), "firstMissTime": experimentInteger(45)}}},
		{"DM miss77 unverified", "12;7;11;27\n28;2;16;23\n28;1;6;7\n34;4;6;13\n", "DM", 77, nil},
		{"EDF miss158 wrong expectation", "12;7;11;27\n28;2;16;23\n28;1;6;7\n34;4;6;13\n", "EDF", 158, &experiment.Expected{Outputs: map[string]model.TypedValue{"firstMissTime": experimentInteger(159)}}},
	}
	for _, fixture := range fixtures {
		t.Run(fixture.name, func(t *testing.T) {
			dataset, err := experiment.ParseDelimited(fixture.name, []byte(fixture.raw), example.ImportSpec)
			if err != nil {
				t.Fatal(err)
			}
			request := experiment.RunRequest{Name: fixture.name, Definition: example.Definition, Inputs: map[string]model.TypedValue{"tasks": dataset.Values, "request": model.SchedulingProjectRequestValue(fixture.policy, 1, "FF", "DU")}, Expected: fixture.expected, Limits: experiment.Limits{ChunkTransitions: 8}}
			code, _, body := h.request(t, "POST", "/api/experiments/runs", request)
			created := experimentDecode[store.ExperimentRunRecord](t, code, 201, body)
			if created.ID == "" || created.Checkpoint.Sequence != 0 {
				t.Fatal("run did not begin from frozen inputs")
			}
			finished := h.wait(t, created.ID, func(run store.ExperimentRunRecord) bool { return run.Status == "completed" })
			if *finished.Checkpoint.Outputs["firstMissTime"].Integer != fixture.miss || *finished.Checkpoint.Outputs["exitCode"].Integer != 4 || finished.DefinitionDigest != example.Definition.Digest || finished.ChunkCount < 2 {
				t.Fatal("wrong persisted domain verdict", finished.Checkpoint.Outputs)
			}
			if fixture.miss >= 77 && finished.Checkpoint.Sequence <= 64 {
				t.Fatal("run stayed within old scenario bound")
			}
			if fixture.expected == nil && (finished.Checkpoint.Verified || finished.Checkpoint.Passed) {
				t.Fatal("unverified execution claimed expectations passed")
			}
			if fixture.miss == 45 && (!finished.Checkpoint.Verified || !finished.Checkpoint.Passed) {
				t.Fatal("independent expected verdict did not pass")
			}
			if fixture.miss == 158 && (!finished.Checkpoint.Verified || finished.Checkpoint.Passed) {
				t.Fatal("wrong expectation became a successful verification")
			}
			owner := finished.Checkpoint.Owners["simulation"]
			if len(owner.State.Instances) != 1 || *owner.State.Instances[0].State["now"].Integer != fixture.miss || owner.State.Instances[0].Revision != fixture.miss+1 {
				t.Fatal("first miss was not the last committed unit", owner)
			}
			code, _, body = h.request(t, "GET", "/api/experiments/runs/"+created.ID+"/evidence?after=0&limit=7", nil)
			page := experimentDecode[struct {
				Steps   []experiment.Step `json:"steps"`
				Next    int               `json:"next"`
				HasMore bool              `json:"hasMore"`
			}](t, code, 200, body)
			if len(page.Steps) != 7 || page.Next != 7 || !page.HasMore {
				t.Fatal("bad evidence page", page)
			}
			for i, step := range page.Steps {
				if step.Sequence != i {
					t.Fatal("out-of-order evidence")
				}
			}
			if fixture.miss == 158 {
				code, headers, raw := h.request(t, "GET", "/api/experiments/runs/"+created.ID+"/export", nil)
				exported := experimentDecode[struct {
					Format     string                    `json:"format"`
					Definition experiment.DefinitionLock `json:"definition"`
					Run        store.ExperimentRunRecord `json:"run"`
					Chunks     []experiment.Chunk        `json:"chunks"`
				}](t, code, 200, raw)
				if exported.Format != "sdl.experiment-evidence.v1" || headers.Get("Content-Disposition") == "" || exported.Definition.Digest != example.Definition.Digest || len(exported.Chunks) != finished.ChunkCount || !reflect.DeepEqual(exported.Run.Checkpoint, finished.Checkpoint) {
					t.Fatal("native export lost exact evidence")
				}
				previous := ""
				for i, chunk := range exported.Chunks {
					if chunk.Index != i || chunk.PreviousDigest != previous || chunk.Digest != experiment.ChunkDigest(chunk) {
						t.Fatal("exported hash chain corrupted")
					}
					previous = chunk.Digest
				}
				activities := 0
				for _, chunk := range exported.Chunks {
					for _, step := range chunk.Steps {
						for _, activity := range step.Activities {
							if activity.Kind == "execution" {
								activities++
							}
						}
					}
				}
				if activities == 0 {
					t.Fatal("real committed execution has no timeline evidence")
				}
			}
		})
	}
}

func experimentEmptyTestDefinition(t *testing.T) experiment.DefinitionLock {
	t.Helper()
	p := model.ComponentPackage{SchemaVersion: 2, ID: "test.no-native-tests", Version: "1.0.0", Name: "Model without independent tests", Author: "Test fixture", License: "MIT", Kernel: "composite", Capabilities: []string{"design", "evaluate"}, Behavior: &model.Behavior{Inputs: []model.BehaviorPort{{Name: "value", Type: "integer"}}, Outputs: []model.BehaviorPort{{Name: "result", Type: "integer"}}, Nodes: []model.BehaviorNode{{ID: "copy", Op: "identity", Inputs: map[string]model.BehaviorBinding{"value": {Input: "value"}}}}, Bindings: map[string]model.BehaviorBinding{"result": {Node: "copy", Port: "result"}}}}
	bundle, issues := model.PrepareComponentBundle(p, nil)
	if len(issues) != 0 {
		t.Fatal(issues)
	}
	definition, err := experiment.PrepareDefinition(context.Background(), experiment.Definition{SchemaVersion: 1, ID: "test.empty-tests-plan", Version: "1.0.0", Name: "No hidden verification", Description: "A structurally valid model with no native test cases.", DataContracts: []model.DataContractLock{}, Inputs: []model.BehaviorPort{{Name: "value", Type: "integer"}}, Outputs: []model.BehaviorPort{{Name: "value", Type: "integer"}}, Variables: []experiment.Variable{{Name: "answer", Type: "integer", Initial: experimentInteger(0)}}, Entry: "calculate", Nodes: []experiment.Node{{ID: "calculate", Name: "Calculate", Kind: "call", Call: &experiment.Call{Bundle: bundle, Inputs: map[string]experiment.Binding{"value": {Input: "value"}}, Assign: map[string]string{"answer": "result"}}, Next: "end"}, {ID: "end", Name: "Return", Kind: "end", Outputs: map[string]experiment.Binding{"value": {Variable: "answer"}}}}, Timeline: []experiment.TimelineMapping{}})
	if err != nil {
		t.Fatal(err)
	}
	return definition
}

func TestExperimentsHTTPNativeModelTestsAndViewerRoles(t *testing.T) {
	h := newExperimentHTTP(t)
	example := h.example(t)
	code, _, body := h.request(t, "POST", "/api/experiments/models/test", map[string]any{"definition": example.Definition})
	result := experimentDecode[struct {
		Passed   bool `json:"passed"`
		Verified bool `json:"verified"`
		Models   []struct {
			Tests    int  `json:"tests"`
			Failed   int  `json:"failed"`
			Verified bool `json:"verified"`
		} `json:"models"`
	}](t, code, 200, body)
	if !result.Passed || !result.Verified || len(result.Models) != 6 {
		t.Fatalf("six pinned models were not independently tested: %s", body)
	}
	for _, model := range result.Models {
		if model.Tests == 0 || model.Failed != 0 || !model.Verified {
			t.Fatal("empty native tests claimed verification", model)
		}
	}
	code, _, body = h.request(t, "POST", "/api/experiments/models/test", map[string]any{"definition": experimentEmptyTestDefinition(t)})
	empty := experimentDecode[struct {
		Passed   bool `json:"passed"`
		Verified bool `json:"verified"`
	}](t, code, 200, body)
	if empty.Passed || empty.Verified {
		t.Fatal("empty native suite became a passing verification")
	}
	password := "Viewer experiment integration password"
	if _, err := h.server.store.CreateAuthUser(context.Background(), store.AuthUserCreate{Username: "experiment-viewer", Password: password, Role: "viewer"}); err != nil {
		t.Fatal(err)
	}
	session, err := h.server.store.Authenticate(context.Background(), "experiment-viewer", password, "real-http-role-test")
	if err != nil {
		t.Fatal(err)
	}
	viewer := *h
	viewer.session = session
	for _, path := range []string{"/api/experiments/examples/scheduling", "/api/experiments/runs", "/api/experiments/suites"} {
		code, _, body = viewer.request(t, "GET", path, nil)
		if code != 200 {
			t.Fatalf("viewer read%s: %d%s", path, code, body)
		}
	}
	for _, path := range []string{"/api/experiments/runs", "/api/experiments/suites", "/api/experiments/import", "/api/experiments/models/test", "/api/experiments/runs/missing/cancel"} {
		code, _, body = viewer.request(t, "POST", path, map[string]any{})
		if code != 403 || !bytes.Contains(body, []byte("role")) {
			t.Fatalf("viewer write%s was not role-denied: %d%s", path, code, body)
		}
	}
}

func experimentZIP(t *testing.T, files ...[2]string) []byte {
	t.Helper()
	var buffer bytes.Buffer
	writer := zip.NewWriter(&buffer)
	for _, file := range files {
		entry, err := writer.Create(file[0])
		if err != nil {
			t.Fatal(err)
		}
		if _, err = io.WriteString(entry, file[1]); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	return buffer.Bytes()
}
func TestExperimentsHTTPZIPMatrixAtomicityAndImmutableRetry(t *testing.T) {
	h := newExperimentHTTP(t)
	example := h.example(t)
	archive := experimentZIP(t, [2]string{"tests/b", "0;1;4;4\n"}, [2]string{"tests/a", "0;1;4;4\n0;3;6;6\n"})
	code, _, body := h.request(t, "POST", "/api/experiments/import", map[string]any{"name": "tests.zip", "content": archive, "spec": example.ImportSpec})
	datasets := experimentDecode[[]experiment.Dataset](t, code, 200, body)
	if len(datasets) != 2 || datasets[0].Name != "tests/a" || datasets[1].Name != "tests/b" {
		t.Fatal("ZIP import lost stable paths", datasets)
	}
	contracts, err := experiment.DefinitionContracts(example.Definition)
	if err != nil {
		t.Fatal(err)
	}
	axes := []experiment.MatrixAxis{{Name: "request.algorithm", Values: []model.TypedValue{experimentString("RM"), experimentString("EDF")}}}
	preview, err := experiment.ExpandBatch(datasets, "tasks", example.BaseInputs, axes, experiment.BatchContext{DefinitionDigest: example.Definition.Digest, DataContracts: contracts})
	if err != nil || len(preview) != 4 {
		t.Fatal("matrix preview", preview, err)
	}
	expectations := map[string]experiment.Expected{}
	for _, item := range preview {
		expectations[item.ID] = experiment.Expected{Outputs: map[string]model.TypedValue{"exitCode": experimentInteger(0)}}
	}
	expectations[preview[0].ID] = experiment.Expected{Outputs: map[string]model.TypedValue{"exitCode": experimentInteger(4)}}
	request := experimentSuiteRequest{Name: "Imported two-policy matrix", Definition: example.Definition, Datasets: datasets, DatasetInput: "tasks", BaseInputs: example.BaseInputs, Axes: axes, Expectations: expectations, Limits: experiment.Limits{ChunkTransitions: 4}, ImportSpec: &example.ImportSpec}
	code, _, body = h.request(t, "POST", "/api/experiments/suites", request)
	suite := experimentDecode[store.ExperimentSuiteRecord](t, code, 201, body)
	if suite.CaseCount != len(preview) || len(suite.Cases) != len(preview) {
		t.Fatal("queued matrix differs from preview", suite.CaseCount)
	}
	ids := map[string]string{}
	for _, item := range suite.Cases {
		ids[item.CaseID] = item.ID
	}
	for _, item := range preview {
		if ids[item.ID] == "" {
			t.Fatal("matrix lost deterministic case identity", item.ID)
		}
	}
	originals := map[string]store.ExperimentRunRecord{}
	for _, item := range suite.Cases {
		originals[item.CaseID] = h.wait(t, item.ID, func(run store.ExperimentRunRecord) bool { return run.Status == "completed" })
	}
	if originals[preview[0].ID].Checkpoint.Passed {
		t.Fatal("wrong independent batch expectation passed")
	}
	badArchive := experimentZIP(t, [2]string{"valid", "0;1;4;4"}, [2]string{"invalid", "0;1;4"})
	code, _, body = h.request(t, "POST", "/api/experiments/import", map[string]any{"name": "bad.zip", "content": badArchive, "spec": example.ImportSpec})
	if code != 422 {
		t.Fatalf("mixed malformed ZIP returned partial success: %d%s", code, body)
	}
	bad := request
	bad.Expectations = map[string]experiment.Expected{preview[len(preview)-1].ID: {Outputs: map[string]model.TypedValue{"unknown": experimentBoolean(true)}}}
	code, _, body = h.request(t, "POST", "/api/experiments/suites", bad)
	if code != 422 {
		t.Fatalf("bad late expectation published batch: %d%s", code, body)
	}
	code, _, body = h.request(t, "GET", "/api/experiments/suites", nil)
	suites := experimentDecode[[]store.ExperimentSuiteSummary](t, code, 200, body)
	if len(suites) != 1 {
		t.Fatal("invalid batch left a partial suite", suites)
	}
	code, _, body = h.request(t, "POST", "/api/experiments/suites/"+suite.ID+"/retry", map[string]string{"selection": "failed"})
	retry := experimentDecode[store.ExperimentSuiteRecord](t, code, 201, body)
	if retry.ID == suite.ID || retry.CaseCount != 1 || retry.Cases[0].CaseID != preview[0].ID || retry.Cases[0].ID == ids[preview[0].ID] {
		t.Fatal("retry replaced immutable original IDs", retry)
	}
	rerun := h.wait(t, retry.Cases[0].ID, func(run store.ExperimentRunRecord) bool { return run.Status == "completed" })
	if rerun.Checkpoint.Passed || !rerun.Checkpoint.Verified || *rerun.Checkpoint.Outputs["exitCode"].Integer != 0 {
		t.Fatal("retry changed expectation or domain verdict")
	}
	for id, original := range originals {
		again := h.run(t, ids[id])
		if !reflect.DeepEqual(again.Checkpoint, original.Checkpoint) || again.DefinitionDigest != original.DefinitionDigest {
			t.Fatal("batch retry mutated original evidence")
		}
	}
	code, headers, body := h.request(t, "GET", "/api/experiments/suites/"+suite.ID+"/export", nil)
	exported := experimentDecode[struct {
		Format string                      `json:"format"`
		Suite  store.ExperimentSuiteRecord `json:"suite"`
	}](t, code, 200, body)
	if exported.Format != "sdl.experiment-suite.v1" || headers.Get("Content-Disposition") == "" || exported.Suite.Definition.Digest != example.Definition.Digest || len(exported.Suite.Inputs) == 0 {
		t.Fatal("suite export lost reusable inputs or exact source")
	}
	var metadata map[string]json.RawMessage
	if err = json.Unmarshal(exported.Suite.Inputs, &metadata); err != nil || metadata["definition"] != nil || metadata["datasets"] == nil {
		t.Fatal("source was duplicated or inputs dropped", err)
	}
}

func experimentDiagnosticDefinition(t *testing.T, example experiment.SchedulingExample) experiment.DefinitionLock {
	t.Helper()
	raw, err := json.Marshal(example.Definition.Definition)
	if err != nil {
		t.Fatal(err)
	}
	var d experiment.Definition
	if err = json.Unmarshal(raw, &d); err != nil {
		t.Fatal(err)
	}
	d.ID = "test.interruptible-diagnostic"
	d.Name = "Interruptible diagnostic State witness"
	d.Description = "A long bounded witness tests controls and persistence; it does not claim a project feasibility proof."
	d.Entry = "owner"
	nodes := []experiment.Node{}
	for _, node := range d.Nodes {
		switch node.ID {
		case "owner":
			cores := model.SchedulingProjectCollection("Core", model.SchedulingProjectCoreValue(1, 0))
			plans := model.SchedulingProjectCollection("Interval", model.SchedulingProjectIntervalValue(1, 10_000, true, "bounded_demonstration"))
			node.Owner.Initial["tasks"] = experiment.Binding{Input: "tasks"}
			node.Owner.Initial["cores"] = experiment.Binding{Literal: &cores}
			node.Owner.Initial["intervals"] = experiment.Binding{Literal: &plans}
			nodes = append(nodes, node)
		case "initialize", "simulate", "endSimulation":
			nodes = append(nodes, node)
		}
	}
	d.Nodes = nodes
	lock, err := experiment.PrepareDefinition(context.Background(), d)
	if err != nil {
		t.Fatal(err)
	}
	return lock
}

func TestExperimentsHTTPPauseGracefulRestartResumeAndCancel(t *testing.T) {
	h := newExperimentHTTP(t)
	example := h.example(t)
	definition := experimentDiagnosticDefinition(t, example)
	dataset, err := experiment.ParseDelimited("diagnostic", []byte("0;1;4;4\n0;3;6;6\n"), example.ImportSpec)
	if err != nil {
		t.Fatal(err)
	}
	// This diagnostic skips the partitioning stages deliberately, so its
	// explicitly authored input already assigns both tasks to the one core.
	for _, task := range *dataset.Values.Collection {
		task.Record["coreId"] = experimentInteger(1)
	}
	request := experiment.RunRequest{Name: "Pause and resume exact State", Definition: definition, Inputs: map[string]model.TypedValue{"tasks": dataset.Values, "request": model.SchedulingProjectRequestValue("RM", 1, "FF", "DU")}, Limits: experiment.Limits{ChunkTransitions: 1}}
	code, _, body := h.request(t, "POST", "/api/experiments/runs", request)
	created := experimentDecode[store.ExperimentRunRecord](t, code, 201, body)
	code, _, body = h.request(t, "POST", "/api/experiments/runs/"+created.ID+"/pause", nil)
	paused := experimentDecode[store.ExperimentRunRecord](t, code, 200, body)
	if paused.Status != "paused" {
		t.Fatal("pause did not persist", paused.Status)
	}
	time.Sleep(80 * time.Millisecond)
	again := h.run(t, created.ID)
	if !reflect.DeepEqual(again.Checkpoint, paused.Checkpoint) || again.Version != paused.Version {
		t.Fatal("worker overwrote paused checkpoint")
	}
	code, _, body = h.request(t, "POST", "/api/experiments/runs/"+created.ID+"/resume", nil)
	_ = experimentDecode[store.ExperimentRunRecord](t, code, 200, body)
	progress := h.wait(t, created.ID, func(run store.ExperimentRunRecord) bool {
		return run.Status == "running" && run.Checkpoint.Sequence >= 5
	})
	if progress.Checkpoint.Sequence < paused.Checkpoint.Sequence {
		t.Fatal("resume regressed")
	}
	if err = h.server.Close(); err != nil {
		t.Fatal(err)
	}
	closed := h.run(t, created.ID)
	time.Sleep(40 * time.Millisecond)
	stopped := h.run(t, created.ID)
	if !reflect.DeepEqual(closed.Checkpoint, stopped.Checkpoint) {
		t.Fatal("gracefully closed worker continued committing")
	}
	h.http.Close()
	restarted := New(h.server.store, "")
	next := &experimentHTTP{server: restarted, http: httptest.NewServer(restarted), session: h.session}
	t.Cleanup(func() {
		next.http.Close()
		if err := restarted.Close(); err != nil {
			t.Error(err)
		}
	})
	restored := next.run(t, created.ID)
	if restored.DefinitionDigest != created.DefinitionDigest || !reflect.DeepEqual(restored.Checkpoint, closed.Checkpoint) {
		t.Fatal("server restart changed the exact continuation checkpoint")
	}
	restarted.StartExperiments()
	resumed := next.wait(t, created.ID, func(run store.ExperimentRunRecord) bool {
		return run.Checkpoint.Sequence > restored.Checkpoint.Sequence
	})
	if resumed.ID != created.ID {
		t.Fatal("continuation created a replacement run")
	}
	code, _, body = next.request(t, "POST", "/api/experiments/runs/"+created.ID+"/cancel", nil)
	cancelled := experimentDecode[store.ExperimentRunRecord](t, code, 200, body)
	if cancelled.Status != "cancelled" {
		t.Fatal(cancelled.Status)
	}
	time.Sleep(100 * time.Millisecond)
	after := next.run(t, created.ID)
	if !reflect.DeepEqual(after.Checkpoint, cancelled.Checkpoint) || after.Status != "cancelled" || after.Version != cancelled.Version {
		t.Fatal("late worker overwrote cancellation")
	}
	code, _, body = next.request(t, "POST", "/api/experiments/runs/"+created.ID+"/resume", nil)
	if code != 409 {
		t.Fatalf("cancelled immutable run resumed: %d%s", code, body)
	}
}
