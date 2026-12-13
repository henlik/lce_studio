package model

// These small fixtures supply independent full public-output expectations for
// the editable native models. The larger independent matrix remains separate
// from model execution in the test-only reference generator.
func projectPreparationNativeCases(id string) []BehaviorCase {
	truth, falsity := schedulingBoolean(true), schedulingBoolean(false)
	result := func(status string, code int64, complete, simulate bool, reason string) TypedValue {
		return SchedulingProjectRecord("PreparationResult", map[string]TypedValue{"status": schedulingText(status), "exitCode": schedulingInteger(code), "complete": schedulingBoolean(complete), "simulationRequired": schedulingBoolean(simulate), "reason": schedulingText(reason)})
	}
	task := func(name string, order, o, c, d, t, core, rank int64) TypedValue {
		value := SchedulingProjectTaskValue(name, order, o, c, d, t, core)
		value.Record["rank"] = schedulingInteger(rank)
		return value
	}
	request := SchedulingProjectRequestValue("RM", 1, "FF", "DU")
	inputTasks := SchedulingProjectCollection("Task", task("T1", 1, 0, 1, 4, 4, 0, 0), task("T2", 2, 0, 3, 6, 6, 0, 0))
	analysis := func(status, reason string, complete bool) TypedValue {
		return SchedulingProjectRecord("Analysis", map[string]TypedValue{"coreId": schedulingInteger(1), "status": schedulingText(status), "complete": schedulingBoolean(complete), "taskOrder": schedulingInteger(0), "responseTime": schedulingInteger(0), "iterations": schedulingInteger(0), "reason": schedulingText(reason)})
	}
	interval := func(end int64, simulate bool, method, reason string) TypedValue {
		value := SchedulingProjectIntervalValue(1, end, simulate, method)
		value.Record["reason"] = schedulingText(reason)
		return value
	}
	positiveAnalysis := analysis("schedulable", "response_time_synchronous", true)
	positiveInterval := interval(0, false, "response_time_synchronous", "response_time_synchronous")
	pendingAnalysis := analysis("inconclusive", "simulation_required", false)
	pendingInterval := interval(350, true, "ftp_asynchronous_periodic", "simulation_required")
	switch id {
	case "sdl.scheduling.project.validate":
		return []BehaviorCase{
			{Name: "Valid task records and request", Inputs: map[string]TypedValue{"tasks": inputTasks, "request": request}, Expected: map[string]TypedValue{"valid": truth, "complete": truth, "reason": schedulingText("valid"), "taskCount": schedulingInteger(2), "proceed": truth, "result": result("prepared", -1, false, false, "valid")}},
			{Name: "A zero period is invalid without dividing", Inputs: map[string]TypedValue{"tasks": SchedulingProjectCollection("Task", task("T1", 1, 0, 1, 4, 0, 0, 0)), "request": request}, Expected: map[string]TypedValue{"valid": falsity, "complete": truth, "reason": schedulingText("invalid_input"), "taskCount": schedulingInteger(1), "proceed": falsity, "result": result("invalid_input", -1, false, false, "invalid_input")}},
			{Name: "A resource bound is inconclusive", Inputs: map[string]TypedValue{"tasks": SchedulingProjectCollection("Task", task("T1", 1, 0, 1, 4, 1000001, 0, 0)), "request": request}, Expected: map[string]TypedValue{"valid": truth, "complete": falsity, "reason": schedulingText("preparation_capacity_exceeded"), "taskCount": schedulingInteger(1), "proceed": falsity, "result": result("inconclusive", -1, false, false, "preparation_capacity_exceeded")}},
		}
	case "sdl.scheduling.project.partition":
		return []BehaviorCase{
			{Name: "Placement rank preserves original row order", Inputs: map[string]TypedValue{"tasks": inputTasks, "request": request}, Expected: map[string]TypedValue{"assignedTasks": SchedulingProjectCollection("Task", task("T1", 1, 0, 1, 4, 4, 1, 2), task("T2", 2, 0, 3, 6, 6, 1, 1)), "cores": SchedulingProjectCollection("Core", SchedulingProjectCoreValue(1, 9)), "hyperperiod": schedulingInteger(12), "valid": truth, "complete": truth, "failed": falsity, "reason": schedulingText("prepared"), "proceed": truth, "result": result("prepared", -1, false, false, "prepared")}},
			{Name: "Failed packing retains the unplaced task", Inputs: map[string]TypedValue{"tasks": SchedulingProjectCollection("Task", task("T1", 1, 0, 3, 5, 5, 0, 0), task("T2", 2, 0, 3, 5, 5, 0, 0), task("T3", 3, 0, 3, 5, 5, 0, 0)), "request": SchedulingProjectRequestValue("RM", 2, "FF", "DU")}, Expected: map[string]TypedValue{"assignedTasks": SchedulingProjectCollection("Task", task("T1", 1, 0, 3, 5, 5, 1, 1), task("T2", 2, 0, 3, 5, 5, 2, 2), task("T3", 3, 0, 3, 5, 5, 0, 3)), "cores": SchedulingProjectCollection("Core", SchedulingProjectCoreValue(1, 3), SchedulingProjectCoreValue(2, 3)), "hyperperiod": schedulingInteger(5), "valid": truth, "complete": truth, "failed": truth, "reason": schedulingText("partition_failed"), "proceed": falsity, "result": result("partition_failed", 1, true, false, "partition_failed")}},
		}
	case "sdl.scheduling.project.analyse-core":
		return []BehaviorCase{
			{Name: "Synchronous exact response-time certificate", Inputs: map[string]TypedValue{"tasks": SchedulingProjectCollection("Task", task("T1", 1, 0, 1, 4, 4, 1, 2), task("T2", 2, 0, 3, 6, 6, 1, 1)), "request": request, "core": SchedulingProjectCoreValue(1, 9), "hyperperiod": schedulingInteger(12)}, Expected: map[string]TypedValue{"analysis": positiveAnalysis, "interval": positiveInterval, "complete": truth}},
			{Name: "Asynchronous envelope failure requests a real interval", Inputs: map[string]TypedValue{"tasks": SchedulingProjectCollection("Task", task("T1", 1, 10, 1, 19, 34, 1, 3), task("T2", 2, 16, 4, 5, 9, 1, 1), task("T3", 3, 3, 1, 3, 3, 1, 2)), "request": request, "core": SchedulingProjectCoreValue(1, 247), "hyperperiod": schedulingInteger(306)}, Expected: map[string]TypedValue{"analysis": pendingAnalysis, "interval": pendingInterval, "complete": truth}},
			{Name: "Another core's periods do not extend this core's interval", Inputs: map[string]TypedValue{"tasks": SchedulingProjectCollection("Task", task("T1", 1, 0, 2, 2, 4, 1, 1), task("T2", 2, 1, 2, 3, 4, 1, 2), task("T3", 3, 0, 1, 5, 5, 2, 3)), "request": SchedulingProjectRequestValue("RM", 2, "WF", "DU"), "core": SchedulingProjectCoreValue(1, 20), "hyperperiod": schedulingInteger(20)}, Expected: map[string]TypedValue{"analysis": pendingAnalysis, "interval": interval(5, true, "ftp_asynchronous_periodic", "simulation_required"), "complete": truth}},
		}
	case "sdl.scheduling.project.finalize":
		return []BehaviorCase{
			{Name: "Every core has a positive certificate", Inputs: map[string]TypedValue{"analyses": SchedulingProjectCollection("Analysis", positiveAnalysis), "intervals": SchedulingProjectCollection("Interval", positiveInterval)}, Expected: map[string]TypedValue{"result": result("schedulable", 0, true, false, "schedulable"), "simulationRequired": falsity, "complete": truth, "proceed": falsity}},
			{Name: "A supported unfinished proof proceeds to simulation", Inputs: map[string]TypedValue{"analyses": SchedulingProjectCollection("Analysis", pendingAnalysis), "intervals": SchedulingProjectCollection("Interval", pendingInterval)}, Expected: map[string]TypedValue{"result": result("ready_to_simulate", -1, false, true, "ready_to_simulate"), "simulationRequired": truth, "complete": falsity, "proceed": truth}},
		}
	}
	return nil
}
