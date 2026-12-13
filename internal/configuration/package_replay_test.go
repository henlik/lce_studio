package configuration

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"

	"software-studio/internal/assembly"
	"software-studio/internal/system"
	"software-studio/internal/systemrun"
)

func portablePackageCopy(t *testing.T, p Package) Package {
	t.Helper()
	raw, err := json.Marshal(p)
	if err != nil {
		t.Fatal(err)
	}
	var copy Package
	d := json.NewDecoder(bytes.NewReader(raw))
	d.UseNumber()
	if err = d.Decode(&copy); err != nil {
		t.Fatal(err)
	}
	return copy
}

// Construct historical evidence using the actual old engine renderer, rather
// than relabelling a current trace. Source, artifact locks and compiler stay fixed.
func workflowReplayPackages(t *testing.T) (Package, Package) {
	t.Helper()
	ctx := context.Background()
	example := system.M1Example()
	exporter := NewExporter()
	for _, item := range []struct {
		kind string
		body any
	}{{"workflow", example.Workflow.Workflow}, {"messages", example.Model.Model}} {
		if _, err := exporter.Add(item.kind, item.body); err != nil {
			t.Fatal(err)
		}
	}
	for _, definition := range example.Definitions {
		if _, err := exporter.Add("definition", definition); err != nil {
			t.Fatal(err)
		}
	}
	systemArtifact, err := exporter.Add("system", example.Design)
	if err != nil {
		t.Fatal(err)
	}
	prepared, err := assembly.Prepare(ctx, Library{exporter.Artifacts}, example.Design)
	if err != nil {
		t.Fatal(err)
	}
	scenarios, err := systemrun.M1Scenarios(prepared.Plan)
	if err != nil {
		t.Fatal(err)
	}
	for _, scenario := range scenarios[:2] {
		exporter.Case(scenario.Name, systemArtifact, scenario.Scenario, map[string]any{"scenario.passed": true})
	}
	project, err := exporter.Project()
	if err != nil {
		t.Fatal(err)
	}
	modern, err := Pack(ctx, "test.workflow-replay", "1.0.0", project, true)
	if err != nil {
		t.Fatal(err)
	}
	if modern.Report == nil || !modern.Report.Passed {
		t.Fatal("current fixture did not pass")
	}
	legacy := portablePackageCopy(t, modern)
	compiled := Compile(legacy.Project)
	differences := 0
	for i, experiment := range compiled.Experiments {
		var design system.SystemDesign
		library := Library{compiled.Artifacts}
		a, err := library.find("system", experiment.Target.ID, experiment.Target.Version, experiment.Target.Digest)
		if err != nil {
			t.Fatal(err)
		}
		if err = json.Unmarshal(a.Body, &design); err != nil {
			t.Fatal(err)
		}
		plan, err := assembly.Prepare(ctx, library, design)
		if err != nil {
			t.Fatal(err)
		}
		var scenario systemrun.Scenario
		if err = json.Unmarshal(experiment.Scenario, &scenario); err != nil {
			t.Fatal(err)
		}
		oldReport, err := systemrun.RunScenarioLegacy(ctx, plan.Plan, scenario)
		if err != nil {
			t.Fatal(err)
		}
		var freshReport systemrun.Report
		if err = json.Unmarshal(modern.Report.Cases[i].Result, &freshReport); err != nil {
			t.Fatal(err)
		}
		if oldReport.EngineVersion != "system-scenario-4" || freshReport.EngineVersion != "system-scenario-5" || oldReport.Scenario == nil || !oldReport.Scenario.Passed {
			t.Fatal("invalid historical fixture", oldReport.EngineVersion, freshReport.EngineVersion)
		}
		normalized := oldReport
		normalized.EngineVersion = freshReport.EngineVersion
		if Hash(normalized) != Hash(freshReport) {
			differences++
		}
		cr := &legacy.Report.Cases[i]
		if cr.Name != experiment.Name || cr.Target != experiment.Target || len(cr.Assertions) != 1 || cr.Assertions[0].Path != "scenario.passed" {
			t.Fatal("fixture experiment identity/assertions changed")
		}
		cr.Result, err = json.Marshal(oldReport)
		if err != nil {
			t.Fatal(err)
		}
		cr.Assertions[0].Actual = oldReport.Scenario.Passed
	}
	if differences == 0 {
		t.Fatal("fixture does not exercise historical transition metadata")
	}
	legacy.Digest = PackageDigest(legacy)
	if _, err = VerifyPackage(legacy); err != nil {
		t.Fatal("historical package provenance", err)
	}
	return modern, portablePackageCopy(t, legacy)
}

func TestPortableWorkflowReplayPreservesHistoricalAndCurrentEvidence(t *testing.T) {
	modern, legacy := workflowReplayPackages(t)
	ctx := context.Background()
	for _, pkg := range []Package{legacy, modern} {
		replayed, err := Replay(ctx, pkg)
		if err != nil || Hash(replayed) != Hash(*pkg.Report) {
			t.Fatal("portable evidence did not reproduce", err)
		}
	}
	// Selection belongs to one exact case, rather than downgrading every case in a
	// package when any historical workflow report is present.
	mixed := portablePackageCopy(t, modern)
	mixed.Report.Cases[0] = legacy.Report.Cases[0]
	mixed.Digest = PackageDigest(mixed)
	if report, err := Replay(ctx, mixed); err != nil || Hash(report) != Hash(*mixed.Report) {
		t.Fatal("mixed engine versions did not reproduce", err)
	}
	fresh, err := Run(ctx, legacy.Project)
	if err != nil || Hash(fresh) != Hash(*modern.Report) {
		t.Fatal("historical replay changed fresh execution semantics", err)
	}
}

func TestPortableWorkflowReplayRejectsChangedEvidenceAndIdentities(t *testing.T) {
	_, legacy := workflowReplayPackages(t)
	changes := []struct {
		name string
		edit func(*Package)
	}{
		{"assertion", func(p *Package) { p.Report.Cases[0].Assertions[0].Expected = false }},
		{"verdict", func(p *Package) { p.Report.Cases[0].Passed = false }},
		{"name", func(p *Package) { p.Report.Cases[0].Name += " changed" }},
		{"target", func(p *Package) { p.Report.Cases[0].Target.Digest = strings.Repeat("0", 64) }},
		{"scenario", func(p *Package) { p.Report.Cases[0].ScenarioHash = strings.Repeat("0", 64) }},
		{"ambiguous identity", func(p *Package) { p.Report.Cases = append(p.Report.Cases, p.Report.Cases[0]) }},
		{"unknown engine", func(p *Package) {
			var r systemrun.Report
			if err := json.Unmarshal(p.Report.Cases[0].Result, &r); err != nil {
				t.Fatal(err)
			}
			r.EngineVersion = "system-scenario-999"
			p.Report.Cases[0].Result, _ = json.Marshal(r)
		}},
		{"forged output", func(p *Package) {
			var r systemrun.Report
			if err := json.Unmarshal(p.Report.Cases[0].Result, &r); err != nil {
				t.Fatal(err)
			}
			r.Scenario.Passed = false
			p.Report.Cases[0].Result, _ = json.Marshal(r)
		}},
	}
	for _, change := range changes {
		t.Run(change.name, func(t *testing.T) {
			pkg := portablePackageCopy(t, legacy)
			change.edit(&pkg)
			pkg.Digest = PackageDigest(pkg)
			if _, err := VerifyPackage(pkg); err != nil {
				t.Fatal("fixture must pass structural provenance checks before replay", err)
			}
			if _, err := Replay(context.Background(), pkg); err == nil {
				t.Fatal("altered packaged evidence reproduced")
			}
		})
	}
}

func TestPortableWorkflowReplayRecomputesChangedSourceAssertions(t *testing.T) {
	_, pkg := workflowReplayPackages(t)
	changed := false
	for _, path := range sortedKeys(pkg.Project.Files) {
		text := pkg.Project.Files[path]
		if strings.Contains(text, `"scenario.passed" = true`) {
			pkg.Project.Files[path] = strings.Replace(text, `"scenario.passed" = true`, `"scenario.passed" = false`, 1)
			changed = true
			break
		}
	}
	if !changed {
		t.Fatal("fixture has no independent scenario assertion")
	}
	// Recompute package/source locks to show that the recorded assertion itself
	// cannot authorize a pass, even with consistent but forgeable provenance hashes.
	pkg.Project.Lock = nil
	c := Compile(pkg.Project)
	if !c.Valid {
		t.Fatal(c.Diagnostics)
	}
	pkg.Project.Lock = &c.Lock
	pkg.Report.SourceHash = c.SourceHash
	pkg.Report.Lock = c.Lock
	pkg.Digest = PackageDigest(pkg)
	if _, err := VerifyPackage(pkg); err != nil {
		t.Fatal(err)
	}
	if _, err := Replay(context.Background(), pkg); err == nil {
		t.Fatal("changed source expectation reused the saved verdict")
	}
}
