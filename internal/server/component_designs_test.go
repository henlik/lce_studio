package server

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
	"testing"

	"software-studio/internal/behavior"
	"software-studio/internal/componentdesign"
)

func componentDesignFixture(t *testing.T) componentdesign.Document {
	t.Helper()
	encoded, err := os.ReadFile("../componentdesign/testdata/reused-hierarchy.json")
	if err != nil {
		t.Fatal(err)
	}
	var document componentdesign.Document
	if err := json.Unmarshal(encoded, &document); err != nil {
		t.Fatal(err)
	}
	return document
}

func TestComponentDesignHTTPPreparesPortableHierarchyWithIndependentExpectations(t *testing.T) {
	s := testServer(t)
	document := componentDesignFixture(t)
	w := req(t, s, "POST", "/api/component-designs/check", document)
	var inspection componentdesign.Preparation
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &inspection) != nil || !inspection.Check.DraftValid || !inspection.Check.ReadyToRun || inspection.Check.DocumentHash == "" || inspection.Bundle != nil {
		t.Fatalf("check: %d %s", w.Code, w.Body.String())
	}
	w = req(t, s, "POST", "/api/component-designs/prepare", document)
	var preparation componentdesign.Preparation
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &preparation) != nil || !preparation.Check.ReadyToRun || preparation.Bundle == nil {
		t.Fatalf("prepare: %d %s", w.Code, w.Body.String())
	}
	for _, tc := range document.Definitions[0].Tests {
		actual, err := behavior.Evaluate(context.Background(), *preparation.Bundle, tc.Inputs)
		if err != nil || !reflect.DeepEqual(actual.Outputs, tc.Expected) {
			t.Fatalf("%s did not preserve the independent fixture oracle: %+v %v", tc.Name, actual.Outputs, err)
		}
	}
}

func TestComponentDesignHTTPUsesStrictBoundedJSONAndSameOrigin(t *testing.T) {
	s := testServer(t)
	for _, tc := range []struct {
		name, contentType, origin, raw string
		status                         int
	}{
		{"unknown field", "application/json", "", `{"schemaVersion":1,"script":"execute me"}`, 400},
		{"trailing object", "application/json", "", `{} {}`, 400},
		{"wrong content type", "text/plain", "", `{}`, 415},
		{"cross origin", "application/json", "https://other.example", `{}`, 403},
		{"body limit", "application/json", "", `{"root":"` + strings.Repeat("a", MaxBodyBytes) + `"}`, 413},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest("POST", "/api/component-designs/check", bytes.NewBufferString(tc.raw))
			r.Header.Set("Content-Type", tc.contentType)
			if tc.origin != "" {
				r.Header.Set("Origin", tc.origin)
			}
			attachTestAuth(s, r)
			w := httptest.NewRecorder()
			s.ServeHTTP(w, r)
			if w.Code != tc.status {
				t.Fatalf("got %d: %s", w.Code, w.Body.String())
			}
		})
	}
	for _, path := range []string{"/api/component-designs/check", "/api/component-designs/prepare"} {
		if w := req(t, s, "GET", path, nil); w.Code != 405 {
			t.Fatalf("unsupported method %s: %d %s", path, w.Code, w.Body.String())
		}
	}
}
