package model

// These versioned definition tests are independent, handwritten witnesses.
// Construction never evaluates a scheduling graph to manufacture its answers.
func spDefinitionJob(id string, order, number, release, deadline, remaining, period, relative int64) TypedValue {
	return SchedulingProjectRecord("Job", map[string]TypedValue{"taskId": schedulingText(id), "taskOrder": schedulingInteger(order), "jobNumber": schedulingInteger(number), "coreId": schedulingInteger(1), "releaseTime": schedulingInteger(release), "absoluteDeadline": schedulingInteger(deadline), "remainingTime": schedulingInteger(remaining), "period": schedulingInteger(period), "relativeDeadline": schedulingInteger(relative)})
}
func spDefinitionStatus(phase, message string, stopped, miss, simulated bool, code, missTime int64) TypedValue {
	v := spZero("RunStatus")
	v.Record["initialized"] = schedulingBoolean(true)
	v.Record["stopped"] = schedulingBoolean(stopped)
	v.Record["deadlineMiss"] = schedulingBoolean(miss)
	v.Record["simulationUsed"] = schedulingBoolean(simulated)
	v.Record["status"] = schedulingText(phase)
	v.Record["message"] = schedulingText(message)
	v.Record["exitCode"] = schedulingInteger(code)
	if miss {
		v.Record["firstMissTime"] = schedulingInteger(missTime)
		v.Record["missCoreId"] = schedulingInteger(1)
		v.Record["missTaskId"] = schedulingText("T1")
		v.Record["missJobNumber"] = schedulingInteger(1)
	}
	return v
}
func spDefinitionInputs(tasks, jobs TypedValue, policy string, now int64, status TypedValue) map[string]TypedValue {
	return map[string]TypedValue{"tasks": tasks, "cores": SchedulingProjectCollection("Core", SchedulingProjectCoreValue(1, 0)), "jobs": jobs, "intervals": SchedulingProjectCollection("Interval", SchedulingProjectIntervalValue(1, 12, true, "bounded_demonstration")), "request": SchedulingProjectRequestValue(policy, 1, "FF", "DU"), "now": schedulingInteger(now), "status": status}
}
func spDefinitionExpected(jobs TypedValue, now int64, status TypedValue, accepted, stopped bool, reason string) map[string]TypedValue {
	return map[string]TypedValue{"newJobs": jobs, "nextNow": schedulingInteger(now), "newStatus": status, "accepted": schedulingBoolean(accepted), "complete": schedulingBoolean(true), "reason": schedulingText(reason), "stopped": schedulingBoolean(stopped)}
}
func spDefinitionTests(name string) []BehaviorCase {
	empty := SchedulingProjectCollection("Job")
	initialized := spDefinitionStatus("initialized", "initialized with time-zero releases", false, false, false, -1, 0)
	running := spDefinitionStatus("running", "tick committed", false, false, true, -1, 0)
	baseline := SchedulingProjectCollection("Task", SchedulingProjectTaskValue("T1", 1, 0, 1, 4, 4, 1), SchedulingProjectTaskValue("T2", 2, 0, 3, 6, 6, 1))
	firstJobs := SchedulingProjectCollection("Job", spDefinitionJob("T1", 1, 1, 0, 4, 1, 4, 4), spDefinitionJob("T2", 2, 1, 0, 6, 3, 6, 6))
	late := SchedulingProjectCollection("Task", SchedulingProjectTaskValue("zero", 1, 0, 0, 1, 1, 1), SchedulingProjectTaskValue("T1", 2, 2, 1, 4, 4, 1))
	if name == "initialize" {
		return []BehaviorCase{
			{Name: "Two independent time-zero jobs", Inputs: spDefinitionInputs(baseline, empty, "RM", 0, SchedulingProjectInitialStatus()), Expected: spDefinitionExpected(firstJobs, 0, initialized, true, false, "accepted")},
			{Name: "Zero work and future offset create no active job", Inputs: spDefinitionInputs(late, empty, "EDF", 0, SchedulingProjectInitialStatus()), Expected: spDefinitionExpected(empty, 0, initialized, true, false, "accepted")},
			{Name: "Fresh reinitialization is denied without changing jobs", Inputs: spDefinitionInputs(baseline, firstJobs, "RM", 0, initialized), Expected: spDefinitionExpected(firstJobs, 0, initialized, false, false, "already_initialized_or_invalid_fresh_start")},
		}
	}
	exact := SchedulingProjectCollection("Task", SchedulingProjectTaskValue("T1", 1, 0, 1, 1, 3, 1))
	exactJob := SchedulingProjectCollection("Job", spDefinitionJob("T1", 1, 1, 0, 1, 1, 3, 1))
	impossible := SchedulingProjectCollection("Task", SchedulingProjectTaskValue("T1", 1, 0, 2, 1, 3, 1))
	unfinished := SchedulingProjectCollection("Job", spDefinitionJob("T1", 1, 1, 0, 1, 2, 3, 1))
	missed := SchedulingProjectCollection("Job", spDefinitionJob("T1", 1, 1, 0, 1, 1, 3, 1))
	missStatus := spDefinitionStatus("unschedulable_simulated", "unfinished job at absolute deadline", true, true, true, 4, 1)
	return []BehaviorCase{
		{Name: "Idle before an offset still advances one global unit", Inputs: spDefinitionInputs(late, empty, "EDF", 0, initialized), Expected: spDefinitionExpected(empty, 1, running, true, false, "accepted")},
		{Name: "Completion exactly at the deadline succeeds and retires", Inputs: spDefinitionInputs(exact, exactJob, "DM", 0, initialized), Expected: spDefinitionExpected(empty, 1, running, true, false, "accepted")},
		{Name: "First deadline miss commits its unfinished witness", Inputs: spDefinitionInputs(impossible, unfinished, "RM", 0, initialized), Expected: spDefinitionExpected(missed, 1, missStatus, true, true, "accepted")},
		{Name: "Stopped miss is denied while its evidence remains complete", Inputs: spDefinitionInputs(impossible, missed, "RM", 1, missStatus), Expected: spDefinitionExpected(missed, 1, missStatus, false, true, "stopped_or_no_active_core")},
	}
}
