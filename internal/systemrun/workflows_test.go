package systemrun

import (
	"context"
	"errors"
	"software-studio/internal/model"
	"software-studio/internal/state"
	"software-studio/internal/system"
	"testing"
)

func TestRepeatedWorkflowStartCancellation(t *testing.T) {
	base := messagePlan(t)
	example := system.M1Example()
	f := WorkflowTask{ID: Key("stock", "flow"), Name: "Flow", Lock: example.Workflow, Provider: example.Design.ExecutionProviders[2], Owners: []WorkflowOwner{{OwnerID: "stock", TaskID: Key("stock", "stock")}}, Routes: []WorkflowRoute{{NodeID: "handoff", ChannelID: Key("stock", "notices"), RouteID: "reservationToLedger", SourceNodeID: "reserve", Response: map[string]string{"accepted": "accepted"}}}}
	p, err := PrepareUnified(base.Tasks, base.Links, base.Channels, []WorkflowTask{f})
	if err != nil {
		t.Fatal(err)
	}
	cases, err := M1Scenarios(p)
	if err != nil {
		t.Fatal(err)
	}
	runtime := &scenarioRuntime{workflows: map[string]*runningWorkflow{}, sessions: map[string]*state.Session{}, budget: &state.Budget{}}
	for _, task := range p.Tasks {
		session, err := state.NewSession(context.Background(), task.State.Machine, []model.StateInstance{{ID: ownerID(task.ID), Name: task.Name, Initial: map[string]model.TypedValue{}}}, runtime.budget)
		if err != nil {
			t.Fatal(err)
		}
		runtime.sessions[task.ID] = session
	}
	step := cases[0].Scenario.Steps[0]
	if _, _, err = runWorkflowStep(context.Background(), p, step, runtime); err != nil {
		t.Fatal(err)
	}
	cancelled, cancel := context.WithCancel(context.Background())
	cancel()
	if _, _, err = runWorkflowStep(cancelled, p, step, runtime); !errors.Is(err, context.Canceled) {
		t.Fatal("cancelled repeat must return without rendering an empty checkpoint", err)
	}
}

// A single response drains a pure decision, two commands on the same owner and
// an end node. Each event must show only facts established by that transition.
func TestWorkflowTransitionSnapshotsDoNotExposeFutureContextOrState(t *testing.T) {
	base := messagePlan(t)
	example := system.M1Example()
	w := example.Workflow.Workflow
	nodes := []model.WorkflowNode{}
	for _, n := range w.Nodes {
		if n.ID == "handoff" || n.ID == "ledgerRejected" {
			continue
		}
		if n.ID == "reserve" {
			n.Branch = &model.WorkflowBranch{Variable: "accepted", Then: "reserveAgain", Else: "rejected"}
			nodes = append(nodes, n)
			second := n
			second.ID, second.Name = "reserveAgain", "Reserve again"
			second.Branch = &model.WorkflowBranch{Variable: "accepted", Then: "complete", Else: "rejected"}
			nodes = append(nodes, second)
			continue
		}
		nodes = append(nodes, n)
	}
	w.Nodes = nodes
	digest, err := model.WorkflowDigest(w)
	if err != nil {
		t.Fatal(err)
	}
	flow := WorkflowTask{ID: Key("stock", "flow"), Name: "Two reservations", Lock: model.WorkflowLock{Workflow: w, Digest: digest}, Provider: example.Design.ExecutionProviders[2], Owners: []WorkflowOwner{{OwnerID: "stock", TaskID: base.Tasks[0].ID}}}
	plan, err := PrepareUnified(base.Tasks[:1], nil, nil, []WorkflowTask{flow})
	if err != nil {
		t.Fatal(err)
	}
	cases, err := M1Scenarios(plan)
	if err != nil {
		t.Fatal(err)
	}
	scenario := Scenario{Name: "Inspect consecutive transitions", Steps: cases[0].Scenario.Steps[:2]}
	scenario.Steps[1].ExpectedWorkflowStatus = "completed"
	report, err := RunScenario(context.Background(), plan, scenario)
	if err != nil {
		t.Fatal(err)
	}
	if report.EngineVersion != "system-scenario-5" || plan.EngineVersion != UnifiedVersion {
		t.Fatal("new snapshots must identify the new evidence semantics", report.EngineVersion, plan.EngineVersion)
	}
	commands := []Event{}
	for _, event := range report.Events {
		if event.Workflow == nil || event.Workflow.Step == nil {
			continue
		}
		f := event.Workflow
		switch f.Step.NodeID {
		case "validate":
			if f.Status != "running" || f.CurrentNode != "reserve" || f.Outcome != "" || f.Task != nil || *f.Variables["remaining"].Integer != 0 || len(f.Outputs) != 0 {
				t.Fatalf("decision leaked later workflow context: %+v", f)
			}
		case "reserve", "reserveAgain":
			commands = append(commands, event)
			if f.Status != "running" || f.Outcome != "" || f.Task != nil || len(f.Outputs) != 0 {
				t.Fatalf("command leaked terminal workflow context: %+v", f)
			}
		case "complete":
			if f.Status != "completed" || f.CurrentNode != "complete" || f.Outcome != "reservationRecorded" || *f.Outputs["remaining"].Integer != 1 {
				t.Fatalf("end snapshot missing completed context: %+v", f)
			}
		}
	}
	if len(commands) != 2 {
		t.Fatal("expected both command transitions", len(commands))
	}
	for i, event := range commands {
		want := int64(3 - 2*i)
		state := event.State
		next := []string{"reserveAgain", "complete"}[i]
		if state == nil || state.Instance.Revision != int64(i+1) || len(state.Instance.Receipts) != i+1 || len(state.Instance.Effects) != i+1 || *state.Instance.State["available"].Integer != want || *state.Step.After["available"].Integer != want || *event.Workflow.Variables["remaining"].Integer != want || event.Workflow.CurrentNode != next {
			t.Fatalf("command %d does not retain its own state/context: %+v", i, event)
		}
	}
	*report.Scenario.Final[0].Instance.State["available"].Integer = 99
	if *commands[0].State.Instance.State["available"].Integer != 3 {
		t.Fatal("later evidence aliases the earlier transition")
	}
	legacy, err := RunScenarioLegacy(context.Background(), plan, scenario)
	if err != nil {
		t.Fatal(err)
	}
	if legacy.EngineVersion != "system-scenario-4" {
		t.Fatal("legacy evidence version changed", legacy.EngineVersion)
	}
	for _, event := range legacy.Events {
		if event.Workflow != nil && event.Workflow.Step != nil && event.Workflow.Step.NodeID == "reserve" {
			if event.Workflow.Status != "completed" || event.State.Instance.Revision != 2 {
				t.Fatal("historical replay must preserve the original end-of-drain metadata", event)
			}
		}
	}
}
