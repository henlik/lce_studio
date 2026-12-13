package model

func spBuildExecutionLeaves(l *spLibrary) {
	g := &spGraph{}
	rm := g.binary("equal", spIn("algorithm"), csText("RM"))
	dm := g.binary("equal", spIn("algorithm"), csText("DM"))
	key := func(input string) BehaviorBinding {
		return g.selectValue(rm, g.get(spIn(input), "period"), g.selectValue(dm, g.get(spIn(input), "relativeDeadline"), g.get(spIn(input), "absoluteDeadline")))
	}
	left, right := key("left"), key("right")
	wins := g.binary("less_or_equal", g.get(spIn("left"), "jobNumber"), g.get(spIn("right"), "jobNumber"))
	lo, ro := g.get(spIn("left"), "taskOrder"), g.get(spIn("right"), "taskOrder")
	wins = g.selectValue(g.binary("equal", lo, ro), wins, g.binary("less_than", lo, ro))
	wins = g.selectValue(g.binary("equal", left, right), wins, g.binary("less_than", left, right))
	l.add("job-before", "Portable RM period, DM relative deadline or EDF absolute deadline ordering; stable task order then FIFO jobs.", []BehaviorPort{spPort("left", "record", "Job"), spPort("right", "record", "Job"), csPort("algorithm", "string")}, []BehaviorPort{csPort("leftWins", "boolean")}, g, map[string]BehaviorBinding{"leftWins": wins})
	g = &spGraph{}
	eligible := g.and(g.binary("less_than", csInt(0), g.get(spIn("item"), "remainingTime")), g.binary("less_or_equal", g.get(spIn("item"), "releaseTime"), spIn("now")), g.binary("equal", g.get(spIn("item"), "coreId"), spIn("coreId")))
	before := g.call(l.byName["job-before"], map[string]BehaviorBinding{"left": spIn("item"), "right": spIn("value"), "algorithm": spIn("algorithm")})
	unset := g.binary("equal", g.get(spIn("value"), "taskOrder"), csInt(0))
	take := g.and(eligible, g.or(unset, spOut(before, "leftWins")))
	value := g.selectValue(take, spIn("item"), spIn("value"))
	l.add("choose-job-step", "Select a ready Job for one assigned core, including older overlapping jobs.", []BehaviorPort{spPort("value", "record", "Job"), spPort("item", "record", "Job"), csPort("now", "integer"), csPort("coreId", "integer"), csPort("algorithm", "string")}, []BehaviorPort{spPort("value", "record", "Job")}, g, map[string]BehaviorBinding{"value": value})
	g = &spGraph{}
	f := spFields(g, spIn("item"), "Job")
	executed := g.and(spIn("allowed"), g.binary("less_than", csInt(0), f["taskOrder"]), g.binary("less_than", csInt(0), f["remainingTime"]), g.binary("less_or_equal", f["releaseTime"], spIn("now")), g.binary("equal", f["coreId"], spIn("coreId")))
	f["remainingTime"] = g.selectValue(executed, g.binary("subtract", f["remainingTime"], csInt(1)), f["remainingTime"])
	updated := g.record("Job", f)
	l.add("execute-job-unit", "One visible per-core execution witness over [now,now+1); this leaf is retained in calculation evidence.", []BehaviorPort{spPort("item", "record", "Job"), csPort("now", "integer"), csPort("coreId", "integer"), csPort("allowed", "boolean")}, []BehaviorPort{spPort("updated", "record", "Job"), csPort("executed", "boolean")}, g, map[string]BehaviorBinding{"updated": updated, "executed": executed})
	g = &spGraph{}
	core := g.get(spIn("item"), "coreId")
	active := l.active(g, core, spIn("intervals"), spIn("now"))
	selected := g.fold(l.byName["choose-job-step"], schedulingLiteral(spZero("Job")), spIn("jobs"), map[string]BehaviorBinding{"now": spIn("now"), "coreId": core, "algorithm": spIn("algorithm")}, SchedulingProjectMaxJobs, true)
	allowed := g.and(active, spOut(selected, "completed"), g.binary("less_than", csInt(0), g.get(spOut(selected, "result"), "taskOrder")))
	execution := g.call(l.byName["execute-job-unit"], map[string]BehaviorBinding{"item": spOut(selected, "result"), "now": spIn("now"), "coreId": core, "allowed": allowed})
	value = l.appendIf(g, spIn("value"), spOut(execution, "updated"), spOut(execution, "executed"))
	l.add("execute-core-step", "Cores choose from one immutable pre-tick snapshot and execute simultaneously under one global clock.", []BehaviorPort{spPort("value", "collection", "Job"), spPort("item", "record", "Core"), spPort("jobs", "collection", "Job"), spPort("intervals", "collection", "Interval"), csPort("now", "integer"), csPort("algorithm", "string")}, []BehaviorPort{spPort("value", "collection", "Job")}, g, map[string]BehaviorBinding{"value": value})
	g = &spGraph{}
	same := g.and(g.binary("equal", g.get(spIn("item"), "taskId"), spIn("taskId")), g.binary("equal", g.get(spIn("item"), "jobNumber"), spIn("jobNumber")))
	value = g.selectValue(same, spIn("item"), spIn("value"))
	l.add("find-update-step", "Match a per-core execution update by full Job identity.", []BehaviorPort{spPort("value", "record", "Job"), spPort("item", "record", "Job"), csPort("taskId", "string"), csPort("jobNumber", "integer")}, []BehaviorPort{spPort("value", "record", "Job")}, g, map[string]BehaviorBinding{"value": value})
	g = &spGraph{}
	found := g.fold(l.byName["find-update-step"], schedulingLiteral(spZero("Job")), spIn("updates"), map[string]BehaviorBinding{"taskId": g.get(spIn("item"), "taskId"), "jobNumber": g.get(spIn("item"), "jobNumber")}, SchedulingProjectMaxCores, true)
	changed := g.binary("less_than", csInt(0), g.get(spOut(found, "result"), "jobNumber"))
	item := g.selectValue(changed, spOut(found, "result"), spIn("item"))
	keep := g.binary("less_than", csInt(0), g.get(item, "remainingTime"))
	value = l.appendIf(g, spIn("value"), item, keep)
	l.add("apply-updates-step", "Apply exact updates and retire completed Jobs without dropping any unfinished job, including at a missed-deadline boundary.", []BehaviorPort{spPort("value", "collection", "Job"), spPort("item", "record", "Job"), spPort("updates", "collection", "Job")}, []BehaviorPort{spPort("value", "collection", "Job")}, g, map[string]BehaviorBinding{"value": value})
	g = &spGraph{}
	wins = g.binary("less_or_equal", g.get(spIn("left"), "jobNumber"), g.get(spIn("right"), "jobNumber"))
	for _, field := range []string{"taskOrder", "coreId", "absoluteDeadline"} {
		a, b := g.get(spIn("left"), field), g.get(spIn("right"), field)
		wins = g.selectValue(g.binary("equal", a, b), wins, g.binary("less_than", a, b))
	}
	l.add("miss-before", "Choose deterministic first-miss witness by deadline, core, row and job number.", []BehaviorPort{spPort("left", "record", "Job"), spPort("right", "record", "Job")}, []BehaviorPort{csPort("leftWins", "boolean")}, g, map[string]BehaviorBinding{"leftWins": wins})
	g = &spGraph{}
	active = l.active(g, g.get(spIn("item"), "coreId"), spIn("intervals"), spIn("before"))
	miss := g.and(active, g.binary("less_or_equal", g.get(spIn("item"), "absoluteDeadline"), spIn("now")))
	before = g.call(l.byName["miss-before"], map[string]BehaviorBinding{"left": spIn("item"), "right": spIn("value")})
	unset = g.binary("equal", g.get(spIn("value"), "taskOrder"), csInt(0))
	take = g.and(miss, g.or(unset, spOut(before, "leftWins")))
	value = g.selectValue(take, spIn("item"), spIn("value"))
	l.add("find-miss-step", "Only unfinished Jobs of cores active before this tick are checked, including their exact final endpoint.", []BehaviorPort{spPort("value", "record", "Job"), spPort("item", "record", "Job"), spPort("intervals", "collection", "Interval"), csPort("before", "integer"), csPort("now", "integer")}, []BehaviorPort{spPort("value", "record", "Job")}, g, map[string]BehaviorBinding{"value": value})
	g = &spGraph{}
	task := map[string]BehaviorBinding{}
	for _, field := range []string{"taskId", "order", "wcet", "deadline", "period", "coreId"} {
		task[field] = g.get(spIn("task"), field)
	}
	fields := map[string]BehaviorBinding{"taskId": task["taskId"], "taskOrder": task["order"], "jobNumber": spIn("jobNumber"), "coreId": task["coreId"], "releaseTime": spIn("releaseTime"), "absoluteDeadline": g.binary("add", spIn("releaseTime"), task["deadline"]), "remainingTime": task["wcet"], "period": task["period"], "relativeDeadline": task["deadline"]}
	job := g.record("Job", fields)
	l.add("create-job", "Create a separate exact Job; no previous job of the task is overwritten.", []BehaviorPort{spPort("task", "record", "Task"), csPort("releaseTime", "integer"), csPort("jobNumber", "integer")}, []BehaviorPort{spPort("job", "record", "Job")}, g, map[string]BehaviorBinding{"job": job})
	g = &spGraph{}
	offset := g.get(spIn("item"), "offset")
	period := g.get(spIn("item"), "period")
	c := g.get(spIn("item"), "wcet")
	core = g.get(spIn("item"), "coreId")
	elapsed := g.binary("subtract", spIn("now"), offset)
	q := g.binary("divide", elapsed, period)
	rem := g.binary("subtract", elapsed, g.binary("multiply", q, period))
	due := g.and(g.binary("less_or_equal", offset, spIn("now")), g.binary("equal", rem, csInt(0)))
	number := g.binary("add", q, csInt(1))
	active = l.active(g, core, spIn("intervals"), spIn("before"))
	keep = g.and(due, active, g.binary("less_than", csInt(0), c))
	created := g.call(l.byName["create-job"], map[string]BehaviorBinding{"task": spIn("item"), "releaseTime": spIn("now"), "jobNumber": number})
	value = l.appendIf(g, spIn("value"), spOut(created, "job"), keep)
	l.add("release-jobs-step", "Visit each actual integer boundary once; append due positive-work jobs only on cores active before the boundary. Zero work completes immediately.", []BehaviorPort{spPort("value", "collection", "Job"), spPort("item", "record", "Task"), spPort("intervals", "collection", "Interval"), csPort("before", "integer"), csPort("now", "integer")}, []BehaviorPort{spPort("value", "collection", "Job")}, g, map[string]BehaviorBinding{"value": value})
}
