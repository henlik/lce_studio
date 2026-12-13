package experiment

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"testing"

	"software-studio/internal/model"
)

// This joins the independent acceptance artifact to the same generic import
// and Cartesian path used by the UI; it does not derive expected verdicts.
func TestImportedProjectMatrixMatchesIndependentInputDigests(t *testing.T) {
	example, err := SchedulingProjectExample(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	contracts, err := DefinitionContracts(example.Definition)
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile("../behavior/testdata/scheduling-project-tasksets.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixtures map[string][][4]int64
	if err = json.Unmarshal(data, &fixtures); err != nil {
		t.Fatal(err)
	}
	names := make([]string, 0, len(fixtures))
	for name := range fixtures {
		names = append(names, name)
	}
	sort.Strings(names)
	datasets := []Dataset{}
	for _, name := range names {
		var source bytes.Buffer
		for _, row := range fixtures[name] {
			_, _ = fmt.Fprintf(&source, "%d;%d;%d;%d\n", row[0], row[1], row[2], row[3])
		}
		dataset, err := ParseDelimited(name, source.Bytes(), example.ImportSpec)
		if err != nil {
			t.Fatal(name, err)
		}
		datasets = append(datasets, dataset)
	}
	axes := []MatrixAxis{
		{Name: "request.algorithm", Values: []model.TypedValue{stringInput("RM"), stringInput("DM"), stringInput("EDF")}},
		{Name: "request.coreCount", Values: []model.TypedValue{integerInput(1), integerInput(2), integerInput(4)}},
		{Name: "request.heuristic", Values: []model.TypedValue{stringInput("FF"), stringInput("NF"), stringInput("BF"), stringInput("WF")}},
		{Name: "request.sortOrder", Values: []model.TypedValue{stringInput("DU"), stringInput("IU")}},
	}
	cases, err := ExpandBatch(datasets, "tasks", example.BaseInputs, axes, BatchContext{DefinitionDigest: example.Definition.Digest, DataContracts: contracts})
	if err != nil {
		t.Fatal(err)
	}
	data, err = os.ReadFile("fixtures/scheduling-acceptance.json")
	if err != nil {
		t.Fatal(err)
	}
	var reference struct {
		Expectations map[string]Expected `json:"expectations"`
	}
	if err = json.Unmarshal(data, &reference); err != nil {
		t.Fatal(err)
	}
	if len(cases) != 4320 || len(reference.Expectations) != 4320 {
		t.Fatal("incomplete input matrix", len(cases), len(reference.Expectations))
	}
	seen := map[string]bool{}
	for _, item := range cases {
		if _, ok := reference.Expectations[item.InputDigest]; !ok {
			t.Fatalf("imported input %s has no independent expectation (%s)", item.InputDigest, item.Dataset)
		}
		if seen[item.InputDigest] {
			t.Fatal("duplicate expanded input", item.InputDigest)
		}
		seen[item.InputDigest] = true
		if len(item.Context.DataContracts) != 0 || len(item.Context.Pins) < len(contracts) {
			t.Fatal("case did not compact all exact definition data pins")
		}
	}
	t.Logf("%d imported inputs match independent references using %d exact definition contracts", len(cases), len(contracts))
}
