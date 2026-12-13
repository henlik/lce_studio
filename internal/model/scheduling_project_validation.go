package model

func spBuildValidation(l *spLibrary) {
	g := &spGraph{}
	algorithm := g.get(spIn("request"), "algorithm")
	heuristic := g.get(spIn("request"), "heuristic")
	order := g.get(spIn("request"), "sortOrder")
	cores := g.get(spIn("request"), "coreCount")
	algorithmOK := g.or(g.binary("equal", algorithm, csText("RM")), g.binary("equal", algorithm, csText("DM")), g.binary("equal", algorithm, csText("EDF")))
	heuristicOK := g.or(g.binary("equal", heuristic, csText("FF")), g.binary("equal", heuristic, csText("NF")), g.binary("equal", heuristic, csText("BF")), g.binary("equal", heuristic, csText("WF")))
	orderOK := g.or(g.binary("equal", order, csText("DU")), g.binary("equal", order, csText("IU")))
	valid := g.and(algorithmOK, heuristicOK, orderOK, l.rangeValue(g, cores, csInt(1), csInt(MaxBehaviorInteger)))
	l.add("valid-request", "Validate the exact request and bounded core capacity.", []BehaviorPort{spPort("request", "record", "Request")}, []BehaviorPort{csPort("valid", "boolean")}, g, map[string]BehaviorBinding{"valid": valid})
	g = &spGraph{}
	f := spFields(g, spIn("task"), "Task")
	checks := []BehaviorBinding{g.not(g.binary("equal", f["taskId"], csText("")))}
	for _, entry := range []struct {
		name      string
		low, high BehaviorBinding
	}{{"order", csInt(1), spIn("taskCount")}, {"offset", csInt(0), csInt(SchedulingProjectMaxParameter)}, {"wcet", csInt(0), csInt(SchedulingProjectMaxParameter)}, {"deadline", csInt(1), csInt(SchedulingProjectMaxParameter)}, {"period", csInt(1), csInt(SchedulingProjectMaxParameter)}, {"rank", csInt(0), spIn("taskCount")}, {"coreId", csInt(1), spIn("coreCount")}} {
		checks = append(checks, l.rangeValue(g, f[entry.name], entry.low, entry.high))
	}
	valid = g.and(checks...)
	l.add("valid-task", "Assigned tasks allow offsets, zero work and arbitrary positive relative deadlines; capacities remain explicit.", []BehaviorPort{spPort("task", "record", "Task"), csPort("taskCount", "integer"), csPort("coreCount", "integer")}, []BehaviorPort{csPort("valid", "boolean")}, g, map[string]BehaviorBinding{"valid": valid})
	g = &spGraph{}
	same := g.or(g.binary("equal", g.get(spIn("item"), "taskId"), spIn("taskId")), g.binary("equal", g.get(spIn("item"), "order"), spIn("order")))
	count := g.binary("add", spIn("value"), g.selectValue(same, csInt(1), csInt(0)))
	taskCount := l.add("count-task-identity-step", "Count tasks sharing either identity or immutable row order.", []BehaviorPort{csPort("value", "integer"), spPort("item", "record", "Task"), csPort("taskId", "string"), csPort("order", "integer")}, []BehaviorPort{csPort("value", "integer")}, g, map[string]BehaviorBinding{"value": count})
	g = &spGraph{}
	scalar := g.call(l.byName["valid-task"], map[string]BehaviorBinding{"task": spIn("item"), "taskCount": spIn("taskCount"), "coreCount": spIn("coreCount")})
	duplicates := g.fold(taskCount, csInt(0), spIn("tasks"), map[string]BehaviorBinding{"taskId": g.get(spIn("item"), "taskId"), "order": g.get(spIn("item"), "order")}, SchedulingProjectMaxTasks, true)
	valid = g.and(spIn("value"), spOut(scalar, "valid"), spOut(duplicates, "completed"), g.binary("equal", spOut(duplicates, "result"), csInt(1)))
	l.add("valid-task-step", "Preserve uniqueness and complete validation of all assigned tasks.", []BehaviorPort{csPort("value", "boolean"), spPort("item", "record", "Task"), spPort("tasks", "collection", "Task"), csPort("taskCount", "integer"), csPort("coreCount", "integer")}, []BehaviorPort{csPort("value", "boolean")}, g, map[string]BehaviorBinding{"value": valid})
	for _, record := range []string{"Core", "Interval"} {
		g = &spGraph{}
		same = g.binary("equal", g.get(spIn("item"), "coreId"), spIn("coreId"))
		count = g.binary("add", spIn("value"), g.selectValue(same, csInt(1), csInt(0)))
		l.add("count-"+record+"-step", "Count an exact core identity.", []BehaviorPort{csPort("value", "integer"), spPort("item", "record", record), csPort("coreId", "integer")}, []BehaviorPort{csPort("value", "integer")}, g, map[string]BehaviorBinding{"value": count})
	}
	g = &spGraph{}
	core := g.get(spIn("item"), "coreId")
	load := g.get(spIn("item"), "loadUnits")
	duplicates = g.fold(l.byName["count-Core-step"], csInt(0), spIn("cores"), map[string]BehaviorBinding{"coreId": core}, SchedulingProjectMaxCores, true)
	valid = g.and(spIn("value"), l.rangeValue(g, core, csInt(1), spIn("coreCount")), l.rangeValue(g, load, csInt(0), csInt(MaxBehaviorInteger)), spOut(duplicates, "completed"), g.binary("equal", spOut(duplicates, "result"), csInt(1)))
	l.add("valid-core-step", "Cores are a complete unique range with nonnegative exact loads.", []BehaviorPort{csPort("value", "boolean"), spPort("item", "record", "Core"), spPort("cores", "collection", "Core"), csPort("coreCount", "integer")}, []BehaviorPort{csPort("value", "boolean")}, g, map[string]BehaviorBinding{"value": valid})
	g = &spGraph{}
	sim := []BehaviorBinding{}
	for _, method := range []string{"ftp_synchronous_deadline", "synchronous_busy_period", "ftp_asynchronous_periodic", "edf_asynchronous_periodic", "bounded_demonstration"} {
		sim = append(sim, g.binary("equal", spIn("method"), csText(method)))
	}
	analytic := []BehaviorBinding{}
	for _, method := range []string{"analytical_certificate", "analytical_empty", "analytical_zero_work", "analytical_edf_utilization", "analytical_response_time", "response_time_synchronous", "response_time_envelope", "edf_implicit_utilization", "zero_work", "tighter_deadline_dm_envelope_edf_optimality"} {
		analytic = append(analytic, g.binary("equal", spIn("method"), csText(method)))
	}
	valid = g.selectValue(spIn("requiresSimulation"), g.or(sim...), g.or(analytic...))
	l.add("valid-interval-method", "Explicit theorem names and diagnostic bounds cannot silently exchange roles.", []BehaviorPort{csPort("method", "string"), csPort("requiresSimulation", "boolean")}, []BehaviorPort{csPort("valid", "boolean")}, g, map[string]BehaviorBinding{"valid": valid})
	g = &spGraph{}
	core = g.get(spIn("item"), "coreId")
	start := g.get(spIn("item"), "start")
	end := g.get(spIn("item"), "end")
	origin := g.get(spIn("item"), "origin")
	method := g.call(l.byName["valid-interval-method"], map[string]BehaviorBinding{"method": g.get(spIn("item"), "method"), "requiresSimulation": g.get(spIn("item"), "requiresSimulation")})
	duplicates = g.fold(l.byName["count-Interval-step"], csInt(0), spIn("intervals"), map[string]BehaviorBinding{"coreId": core}, SchedulingProjectMaxCores, true)
	valid = g.and(spIn("value"), g.get(spIn("item"), "supported"), g.get(spIn("item"), "complete"), l.rangeValue(g, core, csInt(1), spIn("coreCount")), l.rangeValue(g, start, csInt(0), csInt(SchedulingProjectMaxTime)), l.rangeValue(g, end, csInt(0), csInt(SchedulingProjectMaxTime)), l.rangeValue(g, origin, csInt(0), csInt(SchedulingProjectMaxParameter)), g.binary("less_or_equal", start, end), spOut(method, "valid"), spOut(duplicates, "completed"), g.binary("equal", spOut(duplicates, "result"), csInt(1)))
	l.add("valid-interval-step", "Every core has a complete supported interval or analytical certificate; incomplete preparation cannot execute.", []BehaviorPort{csPort("value", "boolean"), spPort("item", "record", "Interval"), spPort("intervals", "collection", "Interval"), csPort("coreCount", "integer")}, []BehaviorPort{csPort("value", "boolean")}, g, map[string]BehaviorBinding{"value": valid})
	g = &spGraph{}
	n := g.count(spIn("tasks"))
	requestedCores := g.get(spIn("request"), "coreCount")
	coreCount := g.selectValue(g.binary("less_than", requestedCores, n), requestedCores, n)
	request := g.call(l.byName["valid-request"], map[string]BehaviorBinding{"request": spIn("request")})
	tasks := g.fold(l.byName["valid-task-step"], csBool(true), spIn("tasks"), map[string]BehaviorBinding{"tasks": spIn("tasks"), "taskCount": n, "coreCount": coreCount}, SchedulingProjectMaxTasks, true)
	coreFold := g.fold(l.byName["valid-core-step"], csBool(true), spIn("cores"), map[string]BehaviorBinding{"cores": spIn("cores"), "coreCount": coreCount}, SchedulingProjectMaxCores, true)
	plans := g.fold(l.byName["valid-interval-step"], csBool(true), spIn("intervals"), map[string]BehaviorBinding{"intervals": spIn("intervals"), "coreCount": coreCount}, SchedulingProjectMaxCores, true)
	valid = g.and(spOut(request, "valid"), l.rangeValue(g, n, csInt(1), csInt(SchedulingProjectMaxTasks)), g.binary("equal", g.count(spIn("cores")), coreCount), g.binary("equal", g.count(spIn("intervals")), coreCount), spOut(tasks, "completed"), spOut(tasks, "result"), spOut(coreFold, "completed"), spOut(coreFold, "result"), spOut(plans, "completed"), spOut(plans, "result"))
	l.add("valid-configuration", "Bounded validation of task identities, request, exact core range and all preparation plans.", []BehaviorPort{spPort("tasks", "collection", "Task"), spPort("cores", "collection", "Core"), spPort("intervals", "collection", "Interval"), spPort("request", "record", "Request")}, []BehaviorPort{csPort("valid", "boolean")}, g, map[string]BehaviorBinding{"valid": valid})
	spBuildJobValidation(l)
}

func spBuildJobValidation(l *spLibrary) {
	g := &spGraph{}
	match := g.binary("equal", g.get(spIn("item"), "taskId"), spIn("taskId"))
	value := g.selectValue(match, spIn("item"), spIn("value"))
	l.add("find-task-step", "Look up immutable task parameters by exact taskId.", []BehaviorPort{spPort("value", "record", "Task"), spPort("item", "record", "Task"), csPort("taskId", "string")}, []BehaviorPort{spPort("value", "record", "Task")}, g, map[string]BehaviorBinding{"value": value})
	g = &spGraph{}
	checks := []BehaviorBinding{}
	for _, pair := range [][2]string{{"taskId", "taskId"}, {"taskOrder", "order"}, {"coreId", "coreId"}, {"period", "period"}, {"relativeDeadline", "deadline"}} {
		checks = append(checks, g.binary("equal", g.get(spIn("job"), pair[0]), g.get(spIn("task"), pair[1])))
	}
	checks = append(checks, l.rangeValue(g, g.get(spIn("job"), "remainingTime"), csInt(1), g.get(spIn("task"), "wcet")))
	valid := g.and(checks...)
	l.add("valid-job-identity", "An active Job matches its immutable Task and retains strictly positive bounded work.", []BehaviorPort{spPort("job", "record", "Job"), spPort("task", "record", "Task")}, []BehaviorPort{csPort("valid", "boolean")}, g, map[string]BehaviorBinding{"valid": valid})
	g = &spGraph{}
	release := g.get(spIn("job"), "releaseTime")
	number := g.get(spIn("job"), "jobNumber")
	deadline := g.get(spIn("job"), "absoluteDeadline")
	offset := g.get(spIn("task"), "offset")
	period := g.get(spIn("task"), "period")
	relative := g.get(spIn("task"), "deadline")
	inRange := l.rangeValue(g, release, csInt(0), csInt(SchedulingProjectMaxTime))
	safeRelease := g.selectValue(inRange, release, csInt(0))
	safePeriod := g.selectValue(g.binary("less_than", csInt(0), period), period, csInt(1))
	elapsed := g.binary("subtract", safeRelease, offset)
	q := g.binary("divide", elapsed, safePeriod)
	remainder := g.binary("subtract", elapsed, g.binary("multiply", q, safePeriod))
	expectedNumber := g.binary("add", q, csInt(1))
	expectedDeadline := g.binary("add", safeRelease, relative)
	valid = g.and(inRange, g.binary("less_or_equal", offset, release), g.binary("less_or_equal", release, spIn("now")), g.binary("equal", remainder, csInt(0)), g.binary("equal", number, expectedNumber), g.binary("equal", deadline, expectedDeadline))
	l.add("valid-job-time", "Validate release congruence without multiplying an untrusted job number. Missing-task sentinels have a guarded divisor.", []BehaviorPort{spPort("job", "record", "Job"), spPort("task", "record", "Task"), csPort("now", "integer")}, []BehaviorPort{csPort("valid", "boolean")}, g, map[string]BehaviorBinding{"valid": valid})
	g = &spGraph{}
	same := g.and(g.binary("equal", g.get(spIn("item"), "taskId"), spIn("taskId")), g.binary("equal", g.get(spIn("item"), "jobNumber"), spIn("jobNumber")))
	count := g.binary("add", spIn("value"), g.selectValue(same, csInt(1), csInt(0)))
	l.add("count-job-identity-step", "A Job identity includes taskId and jobNumber, never just taskId.", []BehaviorPort{csPort("value", "integer"), spPort("item", "record", "Job"), csPort("taskId", "string"), csPort("jobNumber", "integer")}, []BehaviorPort{csPort("value", "integer")}, g, map[string]BehaviorBinding{"value": count})
	g = &spGraph{}
	id := g.get(spIn("item"), "taskId")
	number = g.get(spIn("item"), "jobNumber")
	found := g.fold(l.byName["find-task-step"], schedulingLiteral(spZero("Task")), spIn("tasks"), map[string]BehaviorBinding{"taskId": id}, SchedulingProjectMaxTasks, true)
	identity := g.call(l.byName["valid-job-identity"], map[string]BehaviorBinding{"job": spIn("item"), "task": spOut(found, "result")})
	timing := g.call(l.byName["valid-job-time"], map[string]BehaviorBinding{"job": spIn("item"), "task": spOut(found, "result"), "now": spIn("now")})
	duplicates := g.fold(l.byName["count-job-identity-step"], csInt(0), spIn("jobs"), map[string]BehaviorBinding{"taskId": id, "jobNumber": number}, SchedulingProjectMaxJobs, true)
	active := l.active(g, g.get(spIn("item"), "coreId"), spIn("intervals"), spIn("now"))
	overdue := g.and(active, g.binary("less_or_equal", g.get(spIn("item"), "absoluteDeadline"), spIn("now")))
	valid = g.and(spIn("value"), spOut(found, "completed"), spOut(identity, "valid"), spOut(timing, "valid"), spOut(duplicates, "completed"), g.binary("equal", spOut(duplicates, "result"), csInt(1)), g.not(overdue))
	l.add("valid-job-step", "Validate active Jobs and reject an overdue warm start on an active core. Frozen-core snapshots are excluded.", []BehaviorPort{csPort("value", "boolean"), spPort("item", "record", "Job"), spPort("tasks", "collection", "Task"), spPort("jobs", "collection", "Job"), spPort("intervals", "collection", "Interval"), csPort("now", "integer")}, []BehaviorPort{csPort("value", "boolean")}, g, map[string]BehaviorBinding{"value": valid})
	g = &spGraph{}
	fold := g.fold(l.byName["valid-job-step"], csBool(true), spIn("jobs"), map[string]BehaviorBinding{"tasks": spIn("tasks"), "jobs": spIn("jobs"), "intervals": spIn("intervals"), "now": spIn("now")}, SchedulingProjectMaxJobs, true)
	valid = g.and(l.rangeValue(g, g.count(spIn("jobs")), csInt(0), csInt(SchedulingProjectMaxJobs)), spOut(fold, "completed"), spOut(fold, "result"))
	l.add("valid-jobs", "The complete unfinished-job collection must fit its declared capacity and preserve all identities.", []BehaviorPort{spPort("jobs", "collection", "Job"), spPort("tasks", "collection", "Task"), spPort("intervals", "collection", "Interval"), csPort("now", "integer")}, []BehaviorPort{csPort("valid", "boolean")}, g, map[string]BehaviorBinding{"valid": valid})
}
