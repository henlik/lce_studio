package server

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"software-studio/internal/behavior"
	"software-studio/internal/model"
	"software-studio/internal/store"
)

func TestSchedulingAnalysisHTTP(t *testing.T) {
	s := testServer(t)
	w := req(t, s, http.MethodGet, "/api/components/analysis-examples", nil)
	var examples []model.ComponentBundle
	if w.Code != http.StatusOK || json.Unmarshal(w.Body.Bytes(), &examples) != nil || len(examples) != 2 {
		t.Fatalf("portable analytical examples: %d %s", w.Code, w.Body.String())
	}
	for _, bundle := range examples {
		if issues := model.ValidateComponentBundle(bundle); len(issues) != 0 {
			t.Fatalf("invalid analytical closure: %+v", issues)
		}
		w := req(t, s, http.MethodPost, "/api/components/test", map[string]any{"bundle": bundle})
		var result behavior.TestResult
		if w.Code != http.StatusOK || json.Unmarshal(w.Body.Bytes(), &result) != nil || !result.Passed {
			t.Fatalf("analytical examples must run through the general component API: %d %s", w.Code, w.Body.String())
		}
	}
	var budgetCase model.BehaviorCase
	for _, lock := range examples[0].Packages {
		if lock.Package.ID == examples[0].Root.PackageID {
			for _, test := range lock.Package.Tests {
				if test.Name == "Iteration exhaustion stays inconclusive" {
					budgetCase = test
				}
			}
		}
	}
	if budgetCase.Inputs == nil {
		t.Fatal("response-time example lost its inconclusive case")
	}
	w = req(t, s, http.MethodPost, "/api/components/evaluate", map[string]any{"bundle": examples[0], "inputs": budgetCase.Inputs})
	var record store.EvaluationRecord
	if w.Code != http.StatusCreated || json.Unmarshal(w.Body.Bytes(), &record) != nil || *record.Result.Outputs["status"].String != "inconclusive" || *record.Result.Outputs["analysisComplete"].Boolean {
		t.Fatalf("bounded analytical result must retain its inconclusive status in saved evidence: %d %s", w.Code, w.Body.String())
	}
	w = req(t, s, http.MethodGet, "/api/components/evaluations/"+record.ID, nil)
	var saved store.EvaluationRecord
	if w.Code != http.StatusOK || json.Unmarshal(w.Body.Bytes(), &saved) != nil || saved.Result.BundleHash != record.Result.BundleHash || *saved.Result.Outputs["iterations"].Integer != 16 {
		t.Fatalf("exact analytical evidence did not round trip: %d %s", w.Code, w.Body.String())
	}
	if w := req(t, s, http.MethodGet, "/api/components", nil); w.Code != http.StatusOK || strings.TrimSpace(w.Body.String()) != "[]" {
		t.Fatalf("viewing and evaluating analytical examples installed catalog definitions: %d %s", w.Code, w.Body.String())
	}
	if w := req(t, s, http.MethodPost, "/api/components/analysis-examples", map[string]any{}); w.Code != http.StatusMethodNotAllowed {
		t.Fatalf("analytical example endpoint is read-only: %d %s", w.Code, w.Body.String())
	}
}
