package model

import "strconv"

func CollectionSchedulingTaskValue(taskId string, offset, wcet, deadline, period int64) TypedValue {
	return TypedValue{Type: "record", RecordRef: collectionSchedulingRef(CollectionSchedulingTaskData(), "PeriodicTask"), Record: map[string]TypedValue{
		"taskId": schedulingText(taskId), "offset": schedulingInteger(offset), "wcet": schedulingInteger(wcet), "deadline": schedulingInteger(deadline), "period": schedulingInteger(period),
	}}
}

func CollectionSchedulingTaskValues(values ...TypedValue) TypedValue {
	if values == nil {
		values = []TypedValue{}
	}
	return csCollection(collectionSchedulingRef(CollectionSchedulingTaskData(), "PeriodicTask"), values)
}

func collectionSchedulingMachine() StateMachineLock {
	tasks := CollectionSchedulingTaskValues(CollectionSchedulingTaskValue("A", 0, 1, 4, 4), CollectionSchedulingTaskValue("B", 0, 3, 6, 6))
	policy := "RM"
	initialize, tick := collectionSchedulingInitializer(), collectionSchedulingTick()
	outputs := func(bundle ComponentBundle) []BehaviorPort {
		for _, lock := range bundle.Packages {
			if lock.Package.ID == bundle.Root.PackageID {
				return append([]BehaviorPort{}, lock.Package.Behavior.Outputs...)
			}
		}
		panic("missing collection scheduler root")
	}
	bindings := func(names ...string) map[string]StateBinding {
		values := map[string]StateBinding{}
		for _, name := range names {
			values[name] = StateBinding{State: name}
		}
		return values
	}
	results := func(ports []BehaviorPort) map[string]string {
		values := map[string]string{}
		for _, port := range ports {
			values[port.Name] = port.Name
		}
		return values
	}
	initPorts, tickPorts := outputs(initialize), outputs(tick)
	machine := StateMachine{SchemaVersion: 1, EvaluationProfile: "collections", ID: "sdl.scheduling.rm-dm-collection", Version: "1.0.0", Name: "RM / DM scheduling with task collections",
		Description: "Portable collection-based execution for 1–16 independent synchronous positive-integer tasks with constrained deadlines D <= T on one fully preemptive processor with zero overhead. Input row order breaks priority ties. Initialize once, then tick. A first miss commits its unfinished job; subsequent ticks are denied. Declared pure/State operation, invocation and evidence limits remain applicable.",
		Author:      "SDL Studio contributors", License: "MIT", DataContracts: []DataContractLock{CollectionSchedulingTaskData(), CollectionSchedulingRuntimeData()},
		State: []StateSlot{
			{Name: "tasks", Type: "collection", RecordRef: collectionSchedulingRef(CollectionSchedulingTaskData(), "PeriodicTask"), Durability: "durable", Initial: tasks},
			{Name: "runtimeTasks", Type: "collection", RecordRef: collectionSchedulingRef(CollectionSchedulingRuntimeData(), "RuntimeTask"), Durability: "durable", Initial: csEmptyRuntime()},
			{Name: "policy", Type: "string", Durability: "durable", Initial: schedulingText(policy)},
			{Name: "now", Type: "integer", Durability: "durable", Initial: schedulingInteger(0)},
			{Name: "deadlineMiss", Type: "boolean", Durability: "durable", Initial: schedulingBoolean(false)},
			{Name: "initialized", Type: "boolean", Durability: "durable", Initial: schedulingBoolean(false)},
		}, Effects: []StateEffect{}, Commands: []StateCommand{
			{Name: "initialize", Inputs: []BehaviorPort{}, Outputs: initPorts, Decision: initialize, Bindings: bindings("tasks", "policy", "initialized"), AcceptedOutput: "accepted",
				Writes: map[string]string{"runtimeTasks": "runtimeTasks", "initialized": "initialized"}, Results: results(initPorts), Effects: []StateEffectBinding{}},
			{Name: "tick", Inputs: []BehaviorPort{}, Outputs: tickPorts, Decision: tick, Bindings: bindings("now", "runtimeTasks", "policy", "deadlineMiss", "initialized"), AcceptedOutput: "accepted",
				Writes: map[string]string{"runtimeTasks": "runtimeTasks", "now": "nextNow", "deadlineMiss": "deadlineMiss"}, Results: results(tickPorts), Effects: []StateEffectBinding{}},
		}}
	return csMustMachine(machine)
}

func csRuntimeValue(id string, c, d, t, order, job, release, remaining, next int64) TypedValue {
	return TypedValue{Type: "record", RecordRef: collectionSchedulingRef(CollectionSchedulingRuntimeData(), "RuntimeTask"), Record: map[string]TypedValue{
		"taskId": schedulingText(id), "offset": schedulingInteger(0), "wcet": schedulingInteger(c), "deadline": schedulingInteger(d), "period": schedulingInteger(t), "order": schedulingInteger(order),
		"jobNumber": schedulingInteger(job), "releaseTime": schedulingInteger(release), "absoluteDeadline": schedulingInteger(release + d), "remainingTime": schedulingInteger(remaining), "nextRelease": schedulingInteger(next),
	}}
}

func csScenario(name string, ticks int, stopAt int64, tasks TypedValue, policy string, runtime []TypedValue, miss bool) StateExample {
	machine := collectionSchedulingMachine()
	steps := []StateStep{}
	initializeRevision := int64(0)
	steps = append(steps, StateStep{Kind: "command", InstanceID: "cpu", CommandID: "initialize", Command: "initialize", ExpectedRevision: &initializeRevision, Inputs: map[string]TypedValue{}})
	for i := 0; i < ticks; i++ {
		revision := int64(i + 1)
		if int64(i) >= stopAt {
			revision = stopAt + 1
		}
		steps = append(steps, StateStep{Kind: "command", InstanceID: "cpu", CommandID: "tick" + strconv.Itoa(i+1), Command: "tick", ExpectedRevision: &revision, Inputs: map[string]TypedValue{}})
	}
	return collectionCloneExample(StateExample{Machine: machine, Scenario: StateScenario{SchemaVersion: 1, Name: name,
		Instances: []StateInstance{{ID: "cpu", Name: "CPU 1", Initial: map[string]TypedValue{"tasks": tasks, "policy": schedulingText(policy)}}}, Steps: steps,
		Expected: []StateExpectation{{InstanceID: "cpu", State: map[string]TypedValue{"tasks": tasks, "runtimeTasks": csCollection(collectionSchedulingRef(CollectionSchedulingRuntimeData(), "RuntimeTask"), runtime),
			"policy": schedulingText(policy), "now": schedulingInteger(stopAt), "deadlineMiss": schedulingBoolean(miss), "initialized": schedulingBoolean(true)}, Revision: stopAt + 1, Receipts: ticks + 1, Effects: 0}}}})
}

// ExampleCollectionSchedulingStates supplies independent handwritten witnesses.
// Construction does not execute a scheduler to manufacture expected answers.
func ExampleCollectionSchedulingStates() []StateExample {
	baseline := CollectionSchedulingTaskValues(CollectionSchedulingTaskValue("A", 0, 1, 4, 4), CollectionSchedulingTaskValue("B", 0, 3, 6, 6))
	miss := CollectionSchedulingTaskValues(CollectionSchedulingTaskValue("A", 0, 2, 4, 4), CollectionSchedulingTaskValue("B", 0, 3, 6, 6))
	different := CollectionSchedulingTaskValues(CollectionSchedulingTaskValue("A", 0, 3, 6, 10), CollectionSchedulingTaskValue("B", 0, 2, 4, 20))
	return []StateExample{
		csScenario("Collection RM · two-task baseline over 12 units", 12, 12, baseline, "RM", []TypedValue{csRuntimeValue("A", 1, 4, 4, 1, 4, 12, 1, 16), csRuntimeValue("B", 3, 6, 6, 2, 3, 12, 3, 18)}, false),
		csScenario("Collection RM · deadline miss at 6 and stop", 7, 6, miss, "RM", []TypedValue{csRuntimeValue("A", 2, 4, 4, 1, 2, 4, 0, 8), csRuntimeValue("B", 3, 6, 6, 2, 1, 0, 1, 6)}, true),
		csScenario("Collection RM · earlier period misses relative deadline", 5, 4, different, "RM", []TypedValue{csRuntimeValue("A", 3, 6, 10, 1, 1, 0, 0, 10), csRuntimeValue("B", 2, 4, 20, 2, 1, 0, 1, 20)}, true),
		csScenario("Collection DM · earlier relative deadline succeeds", 10, 10, different, "DM", []TypedValue{csRuntimeValue("A", 3, 6, 10, 1, 2, 10, 3, 20), csRuntimeValue("B", 2, 4, 20, 2, 1, 0, 0, 20)}, false),
	}
}
