package state

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"software-studio/internal/model"
)

func TestStateReservesDeclaredIterationWorkEvenWhenCallbackFinishesImmediately(t *testing.T) {
	step := definition("test.state-loop-step", model.Behavior{
		Inputs:   []model.BehaviorPort{{Name: "value", Type: "integer"}},
		Outputs:  []model.BehaviorPort{{Name: "value", Type: "integer"}, {Name: "done", Type: "boolean"}},
		Nodes:    []model.BehaviorNode{{ID: "increment", Op: "add", Inputs: map[string]model.BehaviorBinding{"left": input("value"), "right": literal(integer(1))}}},
		Bindings: map[string]model.BehaviorBinding{"value": output("increment"), "done": literal(boolean(true))},
	})
	step.SchemaVersion = 3
	stepLock := packageLock(t, step)
	ref := componentRef(stepLock)
	root := definition("test.state-loop", model.Behavior{
		Inputs:   []model.BehaviorPort{{Name: "value", Type: "integer"}},
		Outputs:  []model.BehaviorPort{{Name: "result", Type: "integer"}, {Name: "completed", Type: "boolean"}},
		Nodes:    []model.BehaviorNode{{ID: "iterate", Component: &ref, Iteration: &model.BehaviorIteration{MaxIterations: 64}, Inputs: map[string]model.BehaviorBinding{"value": input("value")}}},
		Bindings: map[string]model.BehaviorBinding{"result": output("iterate"), "completed": {Node: "iterate", Port: "completed"}},
	})
	root.SchemaVersion = 3
	decision := bundle(t, root, stepLock)
	if planned := expandedWork(decision); planned.operations != 64 || planned.invocations != 65 {
		t.Fatal("iteration maximum was not reserved", planned)
	}
	machine := model.StateMachine{SchemaVersion: 1, ID: "test.loop-state", Version: "1.0.0", Name: "Loop state", Author: "Test", License: "MIT", DataContracts: []model.DataContractLock{},
		State: []model.StateSlot{{Name: "value", Type: "integer", Durability: "durable", Initial: integer(0)}}, Effects: []model.StateEffect{},
		Commands: []model.StateCommand{{Name: "step", Inputs: []model.BehaviorPort{}, Outputs: []model.BehaviorPort{{Name: "result", Type: "integer"}}, Decision: decision, Bindings: map[string]model.StateBinding{"value": {State: "value"}}, AcceptedOutput: "completed", Writes: map[string]string{"value": "result"}, Results: map[string]string{"result": "result"}, Effects: []model.StateEffectBinding{}}},
	}
	lock := machineLock(t, machine)
	experiment := scenario()
	for i := 0; i < 63; i++ {
		experiment.Steps = append(experiment.Steps, model.StateStep{Kind: "command", InstanceID: "one", Command: "step", CommandID: fmt.Sprintf("step%d", i), ExpectedRevision: revision(int64(i)), Inputs: emptyValues()})
	}
	result, err := Run(context.Background(), lock, experiment)
	if err != nil || result.Operations != 63 || result.Invocations != 126 || *result.Instances[0].State["value"].Integer != 63 {
		t.Fatal("actual early completion evidence was incorrect", result, err)
	}
	experiment.Steps = append(experiment.Steps, model.StateStep{Kind: "command", InstanceID: "one", Command: "step", CommandID: "step63", ExpectedRevision: revision(63), Inputs: emptyValues()})
	if result, err := Run(context.Background(), lock, experiment); !errors.Is(err, ErrLimit) || result.EngineVersion != "" {
		t.Fatal("global reserved iteration work escaped the instance budget", result, err)
	}
}
