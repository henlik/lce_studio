package configuration

import (
	"context"
	"encoding/json"
	"testing"

	"software-studio/internal/model"
)

func TestExperimentResultBudgetRequiresExplicitExactStateTargetProfile(t *testing.T) {
	for _, tc := range []struct {
		kind, profile string
		bytes         int
	}{
		{"state", "", 8 << 20}, {"state", "collections", 16 << 20}, {"behavior", "collections", 8 << 20},
	} {
		body, _ := json.Marshal(map[string]string{"evaluationProfile": tc.profile})
		artifact := Artifact{Kind: tc.kind, ID: "test.profile-target", Version: "1.0.0", Digest: "exact-digest", Body: body}
		target := Target{Kind: artifact.Kind, ID: artifact.ID, Version: artifact.Version, Digest: artifact.Digest}
		if got := experimentResultByteLimit([]Artifact{artifact}, target); got != tc.bytes {
			t.Fatal("incorrect explicit result budget", tc.kind, tc.profile, got)
		}
		target.Digest = "different-digest"
		if got := experimentResultByteLimit([]Artifact{artifact}, target); got != 8<<20 {
			t.Fatal("different artifact silently raised a result budget")
		}
	}
}

func TestCollectionAnalysisSourceRoundtripPreservesProfilesAndSummaryLoops(t *testing.T) {
	bundle := model.ExampleCollectionSchedulingAnalysisBundles()[0]
	exporter := NewExporter()
	var root Artifact
	var pkg model.ComponentPackage
	for _, lock := range bundle.Packages {
		artifact, err := exporter.Add("behavior", lock.Package)
		if err != nil {
			t.Fatal(err)
		}
		if lock.Package.ID == bundle.Root.PackageID && lock.Package.Version == bundle.Root.Version {
			root, pkg = artifact, lock.Package
		}
	}
	first := pkg.Tests[0]
	exporter.Case("CollectionSource", root, map[string]any{"inputs": first.Inputs}, map[string]any{"outputs.status.string": *first.Expected["status"].String, "outputs.analysisComplete.boolean": *first.Expected["analysisComplete"].Boolean})
	project, err := exporter.Project()
	if err != nil {
		t.Fatal(err)
	}
	compiled := Compile(project)
	if !compiled.Valid {
		t.Fatal(compiled.Diagnostics)
	}
	matched := false
	for _, artifact := range compiled.Artifacts {
		if artifact.Kind == "behavior" && artifact.ID == bundle.Root.PackageID {
			matched = artifact.Digest == bundle.Root.Digest
		}
	}
	if !matched {
		t.Fatal("configuration changed an exact profiled dependency closure")
	}
	if result, err := Run(context.Background(), project); err != nil || !result.Passed {
		t.Fatal("configuration could not execute its explicit collection profile", err)
	}
}
