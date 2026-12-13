package model

// SchedulingProjectTaskValue retains explicit row order independently of any
// utilization sort performed by a partitioner. coreId=0 is an unassigned input.
func SchedulingProjectTaskValue(id string, order, offset, wcet, deadline, period, coreId int64) TypedValue {
	return SchedulingProjectRecord("Task", map[string]TypedValue{"taskId": schedulingText(id), "order": schedulingInteger(order), "offset": schedulingInteger(offset), "wcet": schedulingInteger(wcet), "deadline": schedulingInteger(deadline), "period": schedulingInteger(period), "rank": schedulingInteger(0), "coreId": schedulingInteger(coreId)})
}
func SchedulingProjectCoreValue(coreId, loadUnits int64) TypedValue {
	return SchedulingProjectRecord("Core", map[string]TypedValue{"coreId": schedulingInteger(coreId), "loadUnits": schedulingInteger(loadUnits)})
}
func SchedulingProjectRequestValue(algorithm string, coreCount int64, heuristic, sortOrder string) TypedValue {
	return SchedulingProjectRecord("Request", map[string]TypedValue{"algorithm": schedulingText(algorithm), "coreCount": schedulingInteger(coreCount), "heuristic": schedulingText(heuristic), "sortOrder": schedulingText(sortOrder)})
}
func SchedulingProjectIntervalValue(coreId, end int64, requiresSimulation bool, method string) TypedValue {
	return SchedulingProjectRecord("Interval", map[string]TypedValue{"supported": schedulingBoolean(true), "complete": schedulingBoolean(true), "requiresSimulation": schedulingBoolean(requiresSimulation), "coreId": schedulingInteger(coreId), "start": schedulingInteger(0), "end": schedulingInteger(end), "origin": schedulingInteger(0), "method": schedulingText(method), "reason": schedulingText(method)})
}
func SchedulingProjectInitialStatus() TypedValue {
	v := spZero("RunStatus")
	v.Record["status"] = schedulingText("not_initialized")
	v.Record["exitCode"] = schedulingInteger(-1)
	v.Record["message"] = schedulingText("initialize before ticking")
	return v
}

func SchedulingProjectMachine() StateMachineLock {
	initialize, tick := SchedulingProjectInitialize(), SchedulingProjectTick()
	outputs := []BehaviorPort{csPort("accepted", "boolean"), csPort("nextNow", "integer"), spPort("runStatus", "record", "RunStatus"), csPort("stopped", "boolean"), csPort("complete", "boolean"), csPort("reason", "string")}
	bindings := map[string]StateBinding{}
	for _, p := range spCommonInputs() {
		bindings[p.Name] = StateBinding{State: p.Name}
	}
	command := func(name string, bundle ComponentBundle) StateCommand {
		return StateCommand{Name: name, Inputs: []BehaviorPort{}, Outputs: outputs, Decision: bundle, Bindings: bindings, AcceptedOutput: "accepted", Writes: map[string]string{"jobs": "newJobs", "now": "nextNow", "status": "newStatus"}, Results: map[string]string{"accepted": "accepted", "nextNow": "nextNow", "runStatus": "newStatus", "stopped": "stopped", "complete": "complete", "reason": "reason"}, Effects: []StateEffectBinding{}}
	}
	m := StateMachine{SchemaVersion: 1, EvaluationProfile: "collections", ID: "sdl.scheduling.project.execution", Version: "1.0.0", Name: "Periodic scheduling project execution", Description: "Portable bounded RM/DM/EDF execution for offset-aware independent periodic tasks on partitioned identical cores. Multiple jobs per task coexist. One global clock, zero work, exact-deadline completion, per-core endpoints, first-miss commit and stopped denials are explicit. Task/core/job capacity and safe-integer limits are operational bounds, never mathematical infeasibility proofs.", Author: "SDL Studio contributors", License: "MIT", DataContracts: []DataContractLock{SchedulingProjectData()}, State: []StateSlot{
		{Name: "tasks", Type: "collection", RecordRef: SchedulingProjectRef("Task"), Durability: "durable", Initial: SchedulingProjectCollection("Task", SchedulingProjectTaskValue("T1", 1, 0, 1, 4, 4, 1), SchedulingProjectTaskValue("T2", 2, 0, 3, 6, 6, 1))},
		{Name: "cores", Type: "collection", RecordRef: SchedulingProjectRef("Core"), Durability: "durable", Initial: SchedulingProjectCollection("Core", SchedulingProjectCoreValue(1, 9))},
		{Name: "jobs", Type: "collection", RecordRef: SchedulingProjectRef("Job"), Durability: "durable", Initial: SchedulingProjectCollection("Job")},
		{Name: "intervals", Type: "collection", RecordRef: SchedulingProjectRef("Interval"), Durability: "durable", Initial: SchedulingProjectCollection("Interval", SchedulingProjectIntervalValue(1, 12, true, "bounded_demonstration"))},
		{Name: "request", Type: "record", RecordRef: SchedulingProjectRef("Request"), Durability: "durable", Initial: SchedulingProjectRequestValue("RM", 1, "FF", "DU")},
		{Name: "now", Type: "integer", Durability: "durable", Initial: schedulingInteger(0)},
		{Name: "status", Type: "record", RecordRef: SchedulingProjectRef("RunStatus"), Durability: "durable", Initial: SchedulingProjectInitialStatus()},
	}, Effects: []StateEffect{}, Commands: []StateCommand{command("initialize", initialize), command("tick", tick)}}
	return csMustMachine(m)
}
