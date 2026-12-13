package server

import (
	"encoding/json"
	"net/http"
	"testing"

	"software-studio/internal/behavior"
	"software-studio/internal/componentdesign"
	"software-studio/internal/model"
	"software-studio/internal/store"
)

func TestCollectionSchedulingHTTPUsesExplicitProfilesAndVariableTaskInputs(t *testing.T) {
	s := testServer(t)
	w := req(t, s, http.MethodGet, "/api/components/collection-scheduling-examples", nil)
	var bundles []model.ComponentBundle
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &bundles) != nil || len(bundles) != 3 {
		t.Fatalf("collection calculation examples: %d %s", w.Code, w.Body.String())
	}
	var analysis model.ComponentBundle
	for _, bundle := range bundles {
		if issues := model.ValidateComponentBundle(bundle); len(issues) > 0 {
			t.Fatal(issues)
		}
		if bundle.Root.PackageID == "sdl.analysis.collection-response-time" {
			analysis = bundle
		}
	}
	if analysis.Root.PackageID == "" {
		t.Fatal("the collection analyser is missing from its public example endpoint")
	}
	tasks := []model.TypedValue{}
	for i := 0; i < 16; i++ {
		tasks = append(tasks, model.CollectionSchedulingTaskValue(string(rune('A'+i)), 0, 1, 64, 64))
	}
	policy := "DM"
	inputs := map[string]model.TypedValue{"tasks": model.CollectionSchedulingTaskValues(tasks...), "policy": {Type: "string", String: &policy}}
	w = req(t, s, http.MethodPost, "/api/components/evaluate", map[string]any{"bundle": analysis, "inputs": inputs})
	var record store.EvaluationRecord
	if w.Code != 201 || json.Unmarshal(w.Body.Bytes(), &record) != nil {
		t.Fatalf("sixteen-task analysis: %d %s", w.Code, w.Body.String())
	}
	if record.Result.EngineVersion != "0.7.0" || record.Result.TraceMode != "calls" || record.Result.Operations <= behavior.MaxOperations || *record.Result.Outputs["status"].String != "schedulable" || len(*record.Result.Outputs["results"].Collection) != 16 {
		t.Fatal("collection analysis did not retain a truthful complete result")
	}
	if w := req(t, s, http.MethodGet, "/api/components", nil); w.Code != 200 || string(w.Body.Bytes()) != "[]\n" {
		t.Fatal("portable collection examples unexpectedly installed catalog packages")
	}
	w = req(t, s, http.MethodGet, "/api/state/collection-examples", nil)
	var examples []model.StateExample
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &examples) != nil || len(examples) != 4 {
		t.Fatalf("collection State examples: %d %s", w.Code, w.Body.String())
	}
	for _, example := range examples {
		if example.Machine.Digest != examples[0].Machine.Digest {
			t.Fatal("changing tasks or policy rewrote the shared machine")
		}
	}
	for _, index := range []int{0, 3} {
		w = req(t, s, http.MethodPost, "/api/state/runs", examples[index])
		var run store.StateRunRecord
		if w.Code != 201 || json.Unmarshal(w.Body.Bytes(), &run) != nil || !run.Result.Passed {
			t.Fatalf("collection State case %d: %d %s", index, w.Code, w.Body.String())
		}
		if run.Result.EngineVersion != "0.7.0" {
			t.Fatal("State collection profile provenance missing")
		}
	}
	w = req(t, s, http.MethodGet, "/api/component-designs/collection-scheduling-example", nil)
	var doc componentdesign.Document
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &doc) != nil || !componentdesign.Prepare(doc).Check.DraftValid {
		t.Fatalf("collection workspace route: %d %s", w.Code, w.Body.String())
	}
	for _, path := range []string{"/api/components/collection-scheduling-examples", "/api/state/collection-examples", "/api/component-designs/collection-scheduling-example"} {
		if w := req(t, s, http.MethodPost, path, nil); w.Code != http.StatusMethodNotAllowed {
			t.Fatalf("immutable reference endpoint %s accepted POST", path)
		}
	}
}
