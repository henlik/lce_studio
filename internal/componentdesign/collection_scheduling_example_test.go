package componentdesign

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"software-studio/internal/model"
)

func collectionSchedulingArtifacts() map[string]any {
	examples := model.ExampleCollectionSchedulingStates()
	files := map[string]any{"collection-fixed-priority.workspace.json": CollectionSchedulingDocument(examples[0])}
	for i, name := range []string{"rm-baseline.state-example.json", "rm-deadline-miss.state-example.json", "rm-relative-deadlines.state-example.json", "dm-relative-deadlines.state-example.json"} {
		files[name] = examples[i]
	}
	for i, name := range []string{"initialize-collection.bundle.json", "tick-collection.bundle.json"} {
		files[name] = model.ExampleCollectionSchedulingBundles()[i]
	}
	return files
}

func TestCollectionSchedulingPortableArtifacts(t *testing.T) {
	base := filepath.Join("..", "..", "examples", "scheduling")
	for name, value := range collectionSchedulingArtifacts() {
		raw, err := json.MarshalIndent(value, "", "  ")
		if err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(base, name)
		if os.Getenv("SDL_UPDATE_SCHEDULING_EXAMPLES") == "1" {
			if err := os.MkdirAll(base, 0755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, append(raw, '\n'), 0644); err != nil {
				t.Fatal(err)
			}
		}
		saved, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("%s: %v; regenerate with SDL_UPDATE_SCHEDULING_EXAMPLES=1", name, err)
		}
		var got, want any
		if json.Unmarshal(saved, &got) != nil || json.Unmarshal(raw, &want) != nil || !reflect.DeepEqual(got, want) {
			t.Fatalf("%s differs from the canonical model", name)
		}
	}
}

func TestCollectionSchedulingWorkspaceKeepsPublicProfilesAndTypedTaskFixture(t *testing.T) {
	doc := CollectionSchedulingDocument(model.ExampleCollectionSchedulingStates()[0])
	check := Prepare(doc).Check
	if !check.DraftValid {
		t.Fatalf("reference workspace is not a valid draft: %+v", check.Issues)
	}
	var data struct {
		Fixture model.DataFixture `json:"fixture"`
	}
	if err := json.Unmarshal(doc.Definitions[0].Aspects[0].Body, &data); err != nil {
		t.Fatal(err)
	}
	if len(data.Fixture.Rows["Tasks"]) != 2 {
		t.Fatal("the task fixture must reflect the effective scenario task list")
	}
	for _, definition := range doc.Definitions[1:] {
		copy := doc
		copy.Root = definition.ID
		prepared := Prepare(copy)
		if prepared.Bundle == nil || !prepared.Check.ReadyToRun {
			t.Fatalf("public calculation %s lost its collection profile: %+v", definition.ID, prepared.Check.Issues)
		}
		root := prepared.Bundle.Packages[0].Package
		for _, lock := range prepared.Bundle.Packages {
			if lock.Package.ID == prepared.Bundle.Root.PackageID {
				root = lock.Package
			}
		}
		if root.EvaluationProfile != "collections" {
			t.Fatalf("public wrapper for %s uses a smaller implicit budget", definition.ID)
		}
	}
}
