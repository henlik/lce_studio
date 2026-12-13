package state

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"

	"software-studio/internal/model"
)

func profileCommandScenario(steps int) model.StateScenario {
	experiment := scenario()
	for i := 0; i < steps; i++ {
		experiment.Steps = append(experiment.Steps, model.StateStep{Kind: "command", InstanceID: "one", CommandID: fmt.Sprintf("step%d", i), Command: "change", ExpectedRevision: revision(int64(i)), Inputs: emptyValues()})
	}
	return experiment
}

func TestStateCollectionsProfileIsExplicitAndSharedSessionsStayProtective(t *testing.T) {
	lock := heavyMachine(t, false)
	experiment := profileCommandScenario(17)
	if result, err := Run(context.Background(), lock, experiment); !errors.Is(err, ErrLimit) || result.EngineVersion != "" {
		t.Fatal("default State work ceiling changed", err)
	}
	lock.Machine.EvaluationProfile = "collections"
	lock = machineLock(t, lock.Machine)
	result, err := Run(context.Background(), lock, experiment)
	if err != nil || result.EngineVersion != ProfileVersion || result.Operations != 4352 || result.Instances[0].Revision != 17 || *result.Instances[0].State["value"].Integer != 4352 {
		t.Fatal("explicit State profile did not admit bounded collection work", err)
	}
	for _, shared := range []bool{false, true} {
		var budget *Budget
		if shared {
			budget = &Budget{}
		}
		host, err := NewSession(context.Background(), lock, experiment.Instances, budget)
		if err != nil {
			t.Fatal(err)
		}
		for i, step := range experiment.Steps {
			_, err := host.Apply(context.Background(), i, step, nil)
			if shared && i == 16 {
				if !errors.Is(err, ErrLimit) || host.engine.instances["one"].revision != 16 {
					t.Fatal("nested profile silently escalated an outer shared budget", err)
				}
			} else if err != nil {
				t.Fatal("private profile or bounded shared step unexpectedly failed", err)
			}
		}
	}
}

func TestProfiledStateReservesLargeHandlersWithoutLegacySaturationUndercount(t *testing.T) {
	base := heavyMachine(t, false).Machine
	old := base.Commands[0].Decision
	step, leaf := old.Packages[0].Package, old.Packages[1]
	step.ID, step.SchemaVersion = "test.profile-state-step", 3
	value := step.Behavior.Bindings["result"]
	step.Behavior.Outputs = []model.BehaviorPort{{Name: "value", Type: "integer"}, {Name: "done", Type: "boolean"}}
	step.Behavior.Bindings = map[string]model.BehaviorBinding{"value": value, "done": literal(boolean(false))}
	stepLock := packageLock(t, step)
	ref := componentRef(stepLock)
	root := definition("test.profile-state-root", model.Behavior{
		Inputs: []model.BehaviorPort{{Name: "value", Type: "integer"}}, Outputs: []model.BehaviorPort{{Name: "result", Type: "integer"}, {Name: "accepted", Type: "boolean"}},
		Nodes:    []model.BehaviorNode{{ID: "loop", Component: &ref, Iteration: &model.BehaviorIteration{MaxIterations: 17, Trace: "summary"}, Inputs: map[string]model.BehaviorBinding{"value": input("value")}}},
		Bindings: map[string]model.BehaviorBinding{"result": output("loop"), "accepted": literal(boolean(true))},
	})
	root.SchemaVersion, root.EvaluationProfile = 3, "collections"
	base.Commands[0].Decision = bundle(t, root, stepLock, leaf)
	if planned := expandedWorkForLimits(base.Commands[0].Decision, LimitsForProfile("collections")); planned.operations != 4352 || planned.invocations != 154 {
		t.Fatal("profile work was clamped to legacy limits instead of counted", planned)
	}
	if result, err := Run(context.Background(), machineLock(t, base), profileCommandScenario(1)); !errors.Is(err, ErrLimit) || result.EngineVersion != "" {
		t.Fatal("pure profile silently raised its State caller's budget", err)
	}
	base.EvaluationProfile = "collections"
	result, err := Run(context.Background(), machineLock(t, base), profileCommandScenario(1))
	if err != nil || result.Operations != 4352 || result.Invocations != 154 || *result.Instances[0].State["value"].Integer != 4352 {
		t.Fatal("large handler did not execute within explicitly profiled State", err)
	}
}

func profiledStateStringDecision(t *testing.T) model.ComponentBundle {
	t.Helper()
	leaf := packageLock(t, definition("test.state-byte-leaf", model.Behavior{Inputs: []model.BehaviorPort{{Name: "value", Type: "string"}}, Outputs: []model.BehaviorPort{{Name: "result", Type: "string"}}, Nodes: []model.BehaviorNode{}, Bindings: map[string]model.BehaviorBinding{"result": input("value")}}))
	chain := func(id string, child model.PackageLock, count int) model.ComponentPackage {
		body := model.Behavior{Inputs: []model.BehaviorPort{{Name: "value", Type: "string"}}, Outputs: []model.BehaviorPort{{Name: "result", Type: "string"}}, Nodes: []model.BehaviorNode{}, Bindings: map[string]model.BehaviorBinding{}}
		previous, ref := input("value"), componentRef(child)
		for i := 0; i < count; i++ {
			name := fmt.Sprintf("call%d", i)
			body.Nodes = append(body.Nodes, model.BehaviorNode{ID: name, Component: &ref, Inputs: map[string]model.BehaviorBinding{"value": previous}})
			previous = output(name)
		}
		body.Bindings["result"] = previous
		return definition(id, body)
	}
	middle := packageLock(t, chain("test.state-byte-middle", leaf, 16))
	root := chain("test.state-byte-root", middle, 8)
	root.SchemaVersion, root.EvaluationProfile = 3, "collections"
	root.Behavior.Outputs = append(root.Behavior.Outputs, model.BehaviorPort{Name: "accepted", Type: "boolean"})
	root.Behavior.Bindings["accepted"] = literal(boolean(true))
	return bundle(t, root, middle, leaf)
}

func TestStateCollectionsByteCeilingRequiresItsOwnOptIn(t *testing.T) {
	machine := model.StateMachine{SchemaVersion: 1, ID: "test.profile-state-bytes", Version: "1.0.0", Name: "Bounded evidence", Author: "Test", License: "MIT", DataContracts: []model.DataContractLock{},
		State: []model.StateSlot{{Name: "value", Type: "string", Durability: "durable", Initial: textValue(strings.Repeat("\n", 4096))}}, Effects: []model.StateEffect{},
		Commands: []model.StateCommand{{Name: "change", Inputs: []model.BehaviorPort{}, Outputs: []model.BehaviorPort{{Name: "result", Type: "string"}}, Decision: profiledStateStringDecision(t), Bindings: map[string]model.StateBinding{"value": {State: "value"}}, AcceptedOutput: "accepted", Writes: map[string]string{"value": "result"}, Results: map[string]string{"result": "result"}, Effects: []model.StateEffectBinding{}}},
	}
	if result, err := Run(context.Background(), machineLock(t, machine), profileCommandScenario(1)); !errors.Is(err, ErrLimit) || result.EngineVersion != "" || !strings.Contains(err.Error(), "serialized result") {
		t.Fatal("decision profile silently raised State's byte limit", err)
	}
	machine.EvaluationProfile = "collections"
	result, err := Run(context.Background(), machineLock(t, machine), profileCommandScenario(1))
	if err != nil {
		t.Fatal(err)
	}
	encoded, err := json.Marshal(result)
	if err != nil || len(encoded) <= MaxResultBytes || len(encoded) > LimitsForProfile("collections").ResultBytes {
		t.Fatal("explicit State profile did not admit bounded larger evidence", len(encoded), err)
	}
}
