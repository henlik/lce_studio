package componentdesign_test

import (
	"reflect"
	"testing"

	"software-studio/internal/componentdesign"
)

func TestFlowCanvasPositionsRoundTripWithoutChangingSemanticFlow(t *testing.T) {
	document := pureDocument(t)
	document.Definitions[0].Flow = authoredFlow()
	before := copyDocument(t, document)
	expected := componentdesign.Prepare(document)
	document.Definitions[0].Editor = map[string]any{
		"flowPositions": map[string]any{
			"start": map[string]any{"x": 120.5, "y": 80.25},
			"first": map[string]any{"x": 625.75, "y": 370.5},
		},
		"notes": "Positions belong to this definition's canvas",
	}
	// Another definition may use the same node IDs without sharing its layout.
	document.Definitions[1].Editor = map[string]any{
		"flowPositions": map[string]any{"start": map[string]any{"x": 42.5, "y": 180.75}},
	}
	roundTrip := copyDocument(t, document)
	encoded := string(body(t, roundTrip))
	preparation := componentdesign.Prepare(roundTrip)
	if preparation.Check.DocumentHash != expected.Check.DocumentHash || preparation.Check.DraftValid != expected.Check.DraftValid || preparation.Check.ReadyToPublish != expected.Check.ReadyToPublish || preparation.Check.ReadyToRun != expected.Check.ReadyToRun {
		t.Fatal("canvas positions changed semantic identity or readiness", preparation.Check, expected.Check)
	}
	if !reflect.DeepEqual(roundTrip.Definitions[0].Flow, before.Definitions[0].Flow) || !reflect.DeepEqual(roundTrip.Definitions[0].Connections, before.Definitions[0].Connections) {
		t.Fatal("persisted canvas coordinates changed control flow or typed value connections")
	}
	if string(body(t, roundTrip)) != encoded {
		t.Fatal("checking a document rewrote its persisted canvas positions")
	}
	if !reflect.DeepEqual(roundTrip.Definitions[0].Editor, copyDocument(t, document).Definitions[0].Editor) || reflect.DeepEqual(roundTrip.Definitions[0].Editor, roundTrip.Definitions[1].Editor) {
		t.Fatal("JSON roundtrip lost or merged per-definition canvas positions")
	}
	positions := roundTrip.Definitions[0].Editor["flowPositions"].(map[string]any)
	positions["first"] = map[string]any{"x": 900.5, "y": 250.25}
	if componentdesign.Check(roundTrip).DocumentHash != expected.Check.DocumentHash {
		t.Fatal("moving a persisted canvas node changed semantic identity")
	}
	roundTrip.Definitions[0].Flow.Nodes[1].ChildID = "second"
	if componentdesign.Check(roundTrip).DocumentHash == expected.Check.DocumentHash {
		t.Fatal("layout metadata filtering removed a semantic responsibility reference")
	}
}

func TestCanvasLayoutDoesNotChangePureLoweringArtifactsOrIndependentTests(t *testing.T) {
	document := pureDocument(t)
	before := componentdesign.Prepare(document)
	if before.Bundle == nil || !before.Check.ReadyToRun {
		t.Fatal("pure hierarchy control is not runnable", before.Check)
	}
	for i := range document.Definitions {
		document.Definitions[i].Editor = map[string]any{"flowPositions": map[string]any{
			"start": map[string]any{"x": 200.5 + float64(i), "y": 100.25},
		}}
	}
	after := componentdesign.Prepare(copyDocument(t, document))
	if !after.Check.ReadyToRun || after.Check.DocumentHash != before.Check.DocumentHash || !reflect.DeepEqual(after.Bundle, before.Bundle) {
		t.Fatal("presentation-only layout changed executable closure, pins or independent tests", after.Check)
	}
}
