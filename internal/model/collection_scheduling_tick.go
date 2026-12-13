package model

func collectionRangeStep() PackageLock {
	g := collectionScheduleGraph{}
	low := g.binary("lower", "less_or_equal", schedulingInput("lower"), schedulingInput("value"))
	high := g.binary("upper", "less_or_equal", schedulingInput("value"), schedulingInput("upper"))
	valid := g.binary("valid", "and", low, high)
	return schedulingLock(collectionSchedulePackage("integer-range", "Check exact integer range", "Checks inclusive bounded integers without arithmetic on unchecked inputs.",
		[]BehaviorPort{csPort("value", "integer"), csPort("lower", "integer"), csPort("upper", "integer")}, []BehaviorPort{csPort("valid", "boolean")}, g, map[string]BehaviorBinding{"valid": valid}))
}

func collectionRuntimeParameterScope(scalarScope PackageLock) PackageLock {
	g := collectionScheduleGraph{}
	values := map[string]BehaviorBinding{}
	for _, field := range []string{"taskId", "offset", "wcet", "deadline", "period"} {
		values[field] = g.field(field, field, schedulingInput("item"))
	}
	g.call("scope", scalarScope, map[string]BehaviorBinding{"c": values["wcet"], "d": values["deadline"], "t": values["period"], "o": values["offset"]})
	named := g.unary("named", "not", g.binary("empty", "equal", values["taskId"], csText("")))
	valid := g.binary("valid", "and", named, schedulingOutput("scope", "valid"))
	return schedulingLock(collectionSchedulePackage("runtime-parameter-scope", "Validate runtime task parameters", "Checks the immutable task parameters retained in each runtime record.",
		[]BehaviorPort{csRuntimePort("item", "record")}, []BehaviorPort{csPort("valid", "boolean")}, g, map[string]BehaviorBinding{"valid": valid}, CollectionSchedulingRuntimeData()))
}

func collectionRuntimeMetadataScope(ranges PackageLock) PackageLock {
	g := collectionScheduleGraph{}
	valid := csBool(true)
	values := map[string]BehaviorBinding{}
	for _, field := range []string{"jobNumber", "releaseTime", "absoluteDeadline", "remainingTime", "nextRelease", "order", "wcet"} {
		values[field] = g.field(field, field, schedulingInput("item"))
	}
	for _, limits := range []struct {
		name      string
		low, high int64
	}{
		{"jobNumber", 1, CollectionSchedulingMaxTime + 1}, {"releaseTime", 0, CollectionSchedulingMaxTime}, {"absoluteDeadline", 0, 2 * CollectionSchedulingMaxTime},
		{"remainingTime", 0, 1_000_000}, {"nextRelease", 0, 2 * CollectionSchedulingMaxTime}, {"order", 1, CollectionSchedulingMaxTasks},
	} {
		g.call(limits.name+"Range", ranges, map[string]BehaviorBinding{"value": values[limits.name], "lower": csInt(limits.low), "upper": csInt(limits.high)})
		valid = g.binary(limits.name+"Valid", "and", valid, schedulingOutput(limits.name+"Range", "valid"))
	}
	remaining := g.binary("remainingFits", "less_or_equal", values["remainingTime"], values["wcet"])
	valid = g.binary("valid", "and", valid, remaining)
	return schedulingLock(collectionSchedulePackage("runtime-metadata-scope", "Validate runtime job bounds", "Checks job counters and remaining work before any public runtime record participates in arithmetic.",
		[]BehaviorPort{csRuntimePort("item", "record")}, []BehaviorPort{csPort("valid", "boolean")}, g, map[string]BehaviorBinding{"valid": valid}, CollectionSchedulingRuntimeData()))
}

func collectionRuntimeCorrelations() PackageLock {
	g := collectionScheduleGraph{}
	values := map[string]BehaviorBinding{}
	for _, field := range []string{"releaseTime", "absoluteDeadline", "nextRelease", "period", "deadline", "jobNumber"} {
		values[field] = g.field(field, field, schedulingInput("item"))
	}
	release := g.selectValue("safeRelease", schedulingInput("valid"), values["releaseTime"], csInt(0))
	period := g.selectValue("safePeriod", schedulingInput("valid"), values["period"], csInt(1))
	deadline := g.selectValue("safeDeadline", schedulingInput("valid"), values["deadline"], csInt(0))
	job := g.selectValue("safeJob", schedulingInput("valid"), values["jobNumber"], csInt(1))
	expectedDeadline := g.binary("expectedDeadline", "add", release, deadline)
	expectedNext := g.binary("expectedNextRelease", "add", release, period)
	previous := g.binary("previousJob", "subtract", job, csInt(1))
	expectedRelease := g.binary("expectedRelease", "multiply", previous, period)
	sameDeadline := g.binary("sameDeadline", "equal", values["absoluteDeadline"], expectedDeadline)
	sameNext := g.binary("sameNextRelease", "equal", values["nextRelease"], expectedNext)
	sameRelease := g.binary("sameRelease", "equal", values["releaseTime"], expectedRelease)
	valid := g.binary("validDeadline", "and", schedulingInput("valid"), sameDeadline)
	valid = g.binary("validNextRelease", "and", valid, sameNext)
	valid = g.binary("valid", "and", valid, sameRelease)
	return schedulingLock(collectionSchedulePackage("runtime-correlations", "Check runtime job relationships", "Validates release, period, job-number and absolute-deadline relationships with operands sanitized before eager arithmetic.",
		[]BehaviorPort{csRuntimePort("item", "record"), csPort("valid", "boolean")}, []BehaviorPort{csPort("valid", "boolean")}, g, map[string]BehaviorBinding{"valid": valid}, CollectionSchedulingRuntimeData()))
}

func collectionRuntimeValidation() ComponentBundle {
	scalar, ranges, identity, correlations := schedulingTaskScope(), collectionRangeStep(), collectionTaskIdentityStep(true), collectionRuntimeCorrelations()
	parameters, metadata := collectionRuntimeParameterScope(scalar), collectionRuntimeMetadataScope(ranges)
	g := collectionScheduleGraph{}
	g.call("parameters", parameters, map[string]BehaviorBinding{"item": schedulingInput("item")})
	g.call("metadata", metadata, map[string]BehaviorBinding{"item": schedulingInput("item")})
	valid := g.binary("bounds", "and", schedulingOutput("parameters", "valid"), schedulingOutput("metadata", "valid"))
	g.call("correlations", correlations, map[string]BehaviorBinding{"item": schedulingInput("item"), "valid": valid})
	id := g.field("taskId", "taskId", schedulingInput("item"))
	g.fold("duplicates", identity, csInt(0), schedulingInput("tasks"), map[string]BehaviorBinding{"target": id}, true)
	unique := g.binary("unique", "equal", schedulingOutput("duplicates", "result"), csInt(1))
	oldValid := g.field("oldValid", "valid", schedulingInput("value"))
	oldOrder := g.field("oldOrder", "order", schedulingInput("value"))
	nextOrder := g.binary("nextOrder", "add", oldOrder, csInt(1))
	order := g.field("order", "order", schedulingInput("item"))
	sameOrder := g.binary("sameOrder", "equal", order, nextOrder)
	release := g.field("releaseTime", "releaseTime", schedulingInput("item"))
	released := g.binary("released", "less_or_equal", release, schedulingInput("now"))
	remaining := g.field("remaining", "remainingTime", schedulingInput("item"))
	deadline := g.field("absoluteDeadline", "absoluteDeadline", schedulingInput("item"))
	completedJob := g.binary("completedJob", "less_or_equal", remaining, csInt(0))
	futureDeadline := g.binary("futureDeadline", "less_than", schedulingInput("now"), deadline)
	validPhase := g.binary("validPhase", "or", completedJob, futureDeadline)
	nextRelease := g.field("nextRelease", "nextRelease", schedulingInput("item"))
	futureRelease := g.binary("futureRelease", "less_than", schedulingInput("now"), nextRelease)
	validPhase = g.binary("releasesCurrent", "and", validPhase, futureRelease)
	validPhase = g.binary("recordedMiss", "or", validPhase, schedulingInput("deadlineMiss"))
	valid = g.binary("correlated", "and", oldValid, schedulingOutput("correlations", "valid"))
	valid = g.binary("uniqueValid", "and", valid, unique)
	valid = g.binary("orderValid", "and", valid, sameOrder)
	valid = g.binary("valid", "and", valid, released)
	valid = g.binary("phaseValid", "and", valid, validPhase)
	audit := g.record("audit", collectionSchedulingRef(CollectionSchedulingRuntimeData(), "RuntimeAudit"), map[string]BehaviorBinding{"valid": valid, "order": nextOrder})
	step := schedulingLock(collectionSchedulePackage("validate-runtime-step", "Validate one runtime task", "Checks unique task identity, immutable row-order priority ties and initialized job invariants.",
		[]BehaviorPort{csAuditPort("value"), csRuntimePort("item", "record"), csRuntimePort("tasks", "collection"), csPort("now", "integer"), csPort("deadlineMiss", "boolean")}, []BehaviorPort{csAuditPort("value")}, g,
		map[string]BehaviorBinding{"value": audit}, CollectionSchedulingRuntimeData()))
	g = collectionScheduleGraph{}
	count := g.unary("count", "collection_count", schedulingInput("tasks"))
	positive := g.binary("nonempty", "less_than", csInt(0), count)
	bounded := g.binary("bounded", "less_or_equal", count, csInt(CollectionSchedulingMaxTasks))
	countOK := g.binary("countOK", "and", positive, bounded)
	g.fold("audit", step, schedulingLiteral(csAuditInitial()), schedulingInput("tasks"), map[string]BehaviorBinding{"tasks": schedulingInput("tasks"), "now": schedulingInput("now"), "deadlineMiss": schedulingInput("deadlineMiss")}, true)
	auditValid := g.field("auditValid", "valid", schedulingOutput("audit", "result"))
	completed := g.binary("completed", "and", schedulingOutput("audit", "completed"), auditValid)
	valid = g.binary("valid", "and", completed, countOK)
	p := collectionSchedulePackage("validate-runtime-collection", "Validate initialized runtime collection", "Checks the bounded initialized runtime collection before execution. It never guesses a task count or silently tolerates duplicate task identities.",
		[]BehaviorPort{csRuntimePort("tasks", "collection"), csPort("now", "integer"), csPort("deadlineMiss", "boolean")}, []BehaviorPort{csPort("valid", "boolean")}, g, map[string]BehaviorBinding{"valid": valid}, CollectionSchedulingRuntimeData())
	return csBundle(p, step, parameters, metadata, correlations, scalar, ranges, identity)
}

func collectionSelectionStep() PackageLock {
	g := collectionScheduleGraph{}
	itemRemaining := g.field("itemRemaining", "remainingTime", schedulingInput("item"))
	itemRelease := g.field("itemRelease", "releaseTime", schedulingInput("item"))
	itemPeriod := g.field("itemPeriod", "period", schedulingInput("item"))
	itemDeadline := g.field("itemDeadline", "deadline", schedulingInput("item"))
	oldRemaining := g.field("oldRemaining", "remainingTime", schedulingInput("value"))
	oldPeriod := g.field("oldPeriod", "period", schedulingInput("value"))
	oldDeadline := g.field("oldDeadline", "deadline", schedulingInput("value"))
	hasWork := g.binary("hasWork", "less_than", csInt(0), itemRemaining)
	released := g.binary("released", "less_or_equal", itemRelease, schedulingInput("now"))
	ready := g.binary("ready", "and", hasWork, released)
	oldReady := g.binary("oldReady", "less_than", csInt(0), oldRemaining)
	itemPriority := g.selectValue("itemPriority", schedulingInput("rm"), itemPeriod, itemDeadline)
	oldPriority := g.selectValue("oldPriority", schedulingInput("rm"), oldPeriod, oldDeadline)
	better := g.binary("better", "less_than", itemPriority, oldPriority)
	noWinner := g.unary("noWinner", "not", oldReady)
	preferred := g.binary("preferred", "or", noWinner, better)
	choose := g.binary("choose", "and", ready, preferred)
	value := g.selectValue("value", choose, schedulingInput("item"), schedulingInput("value"))
	return schedulingLock(collectionSchedulePackage("select-ready-task-step", "Select a ready RM / DM runtime task", "RM compares period; DM compares relative task deadline. Strict priority comparison retains the first input row on equal priority.",
		[]BehaviorPort{csRuntimePort("value", "record"), csRuntimePort("item", "record"), csPort("now", "integer"), csPort("rm", "boolean")}, []BehaviorPort{csRuntimePort("value", "record")}, g,
		map[string]BehaviorBinding{"value": value}, CollectionSchedulingRuntimeData()))
}

func collectionExecuteLeaf() PackageLock {
	g := collectionScheduleGraph{}
	fields := g.fields("item")
	same := g.binary("same", "equal", fields["taskId"], schedulingInput("selectedTaskId"))
	hasWork := g.binary("hasWork", "less_than", csInt(0), fields["remainingTime"])
	selected := g.binary("selected", "and", same, schedulingInput("allowed"))
	executed := g.binary("executed", "and", selected, hasWork)
	delta := g.selectValue("delta", executed, csInt(1), csInt(0))
	fields["remainingTime"] = g.binary("remaining", "subtract", fields["remainingTime"], delta)
	value := g.record("updated", collectionSchedulingRef(CollectionSchedulingRuntimeData(), "RuntimeTask"), fields)
	return schedulingLock(collectionSchedulePackage("execute-runtime-unit", "Execute one selected runtime unit", "Pure one-unit execution leaf. The executed output is the explicit activity signal retained for the generic State timeline.",
		[]BehaviorPort{csRuntimePort("item", "record"), csPort("selectedTaskId", "string"), csPort("allowed", "boolean")}, []BehaviorPort{csRuntimePort("updated", "record"), csPort("executed", "boolean")}, g,
		map[string]BehaviorBinding{"updated": value, "executed": executed}, CollectionSchedulingRuntimeData()))
}

func collectionFirstRuntime() PackageLock {
	g := collectionScheduleGraph{}
	count := g.unary("count", "collection_count", schedulingInput("tasks"))
	nonempty := g.binary("nonempty", "less_than", csInt(0), count)
	safe := g.selectValue("safeTasks", nonempty, schedulingInput("tasks"), schedulingLiteral(csCollection(collectionSchedulingRef(CollectionSchedulingRuntimeData(), "RuntimeTask"), []TypedValue{csSentinel()})))
	g.add(BehaviorNode{ID: "first", Op: "collection_at", Inputs: map[string]BehaviorBinding{"values": safe, "index": csInt(0)}})
	return schedulingLock(collectionSchedulePackage("first-runtime-task", "Read a safe fallback runtime task", "Uses a real first record for idle execution evidence; an empty invalid collection uses a typed sentinel before indexed access.",
		[]BehaviorPort{csRuntimePort("tasks", "collection")}, []BehaviorPort{csRuntimePort("first", "record")}, g,
		map[string]BehaviorBinding{"first": schedulingOutput("first", "result")}, CollectionSchedulingRuntimeData()))
}

func collectionReplaceStep() PackageLock {
	g := collectionScheduleGraph{}
	same := g.binary("same", "equal", schedulingInput("item"), schedulingInput("original"))
	item := g.selectValue("item", same, schedulingInput("updated"), schedulingInput("item"))
	g.add(BehaviorNode{ID: "append", Op: "collection_append", Inputs: map[string]BehaviorBinding{"values": schedulingInput("value"), "value": item}})
	return schedulingLock(collectionSchedulePackage("replace-runtime-step", "Rebuild runtime collection after execution", "Replaces the uniquely selected record after the processor executes once. This structural fold is summarized separately from actual activity.",
		[]BehaviorPort{csRuntimePort("value", "collection"), csRuntimePort("item", "record"), csRuntimePort("original", "record"), csRuntimePort("updated", "record")}, []BehaviorPort{csRuntimePort("value", "collection")}, g,
		map[string]BehaviorBinding{"value": schedulingOutput("append", "result")}, CollectionSchedulingRuntimeData()))
}

func collectionMissStep() PackageLock {
	g := collectionScheduleGraph{}
	remaining := g.field("remaining", "remainingTime", schedulingInput("item"))
	deadline := g.field("deadline", "absoluteDeadline", schedulingInput("item"))
	work := g.binary("work", "less_than", csInt(0), remaining)
	reached := g.binary("reached", "less_or_equal", deadline, schedulingInput("now"))
	miss := g.binary("miss", "and", work, reached)
	value := g.binary("value", "or", schedulingInput("value"), miss)
	return schedulingLock(collectionSchedulePackage("runtime-miss-step", "Latch any runtime deadline miss", "Checks after-execution work at the new time, so finishing exactly at a deadline succeeds.",
		[]BehaviorPort{csPort("value", "boolean"), csRuntimePort("item", "record"), csPort("now", "integer")}, []BehaviorPort{csPort("value", "boolean")}, g,
		map[string]BehaviorBinding{"value": value}, CollectionSchedulingRuntimeData()))
}

func collectionReleaseLeaf() PackageLock {
	g := collectionScheduleGraph{}
	fields := g.fields("item")
	due := g.binary("due", "less_or_equal", fields["nextRelease"], schedulingInput("now"))
	allowed := g.binary("allowed", "and", schedulingInput("allowed"), due)
	base := g.selectValue("safeRelease", allowed, fields["nextRelease"], csInt(0))
	period := g.selectValue("safePeriod", allowed, fields["period"], csInt(0))
	deadline := g.selectValue("safeDeadline", allowed, fields["deadline"], csInt(0))
	number := g.selectValue("safeNumber", allowed, fields["jobNumber"], csInt(0))
	next := g.binary("newRelease", "add", base, period)
	absDeadline := g.binary("newDeadline", "add", base, deadline)
	job := g.binary("newJobNumber", "add", number, csInt(1))
	fields["jobNumber"] = g.selectValue("jobNumberValue", allowed, job, fields["jobNumber"])
	fields["releaseTime"] = g.selectValue("releaseTimeValue", allowed, base, fields["releaseTime"])
	fields["absoluteDeadline"] = g.selectValue("deadlineValue", allowed, absDeadline, fields["absoluteDeadline"])
	fields["remainingTime"] = g.selectValue("remainingValue", allowed, fields["wcet"], fields["remainingTime"])
	fields["nextRelease"] = g.selectValue("releaseValue", allowed, next, fields["nextRelease"])
	value := g.record("released", collectionSchedulingRef(CollectionSchedulingRuntimeData(), "RuntimeTask"), fields)
	return schedulingLock(collectionSchedulePackage("release-runtime-task", "Prepare a due periodic job", "Only caller-approved releases replace completed jobs. Candidate arithmetic is guarded before computation.",
		[]BehaviorPort{csRuntimePort("item", "record"), csPort("now", "integer"), csPort("allowed", "boolean")}, []BehaviorPort{csRuntimePort("updated", "record")}, g,
		map[string]BehaviorBinding{"updated": value}, CollectionSchedulingRuntimeData()))
}

func collectionReleaseStep(leaf PackageLock) PackageLock {
	g := collectionScheduleGraph{}
	g.call("release", leaf, map[string]BehaviorBinding{"item": schedulingInput("item"), "now": schedulingInput("now"), "allowed": schedulingInput("allowed")})
	g.add(BehaviorNode{ID: "append", Op: "collection_append", Inputs: map[string]BehaviorBinding{"values": schedulingInput("value"), "value": schedulingOutput("release", "updated")}})
	return schedulingLock(collectionSchedulePackage("release-runtime-step", "Rebuild runtime collection with due releases", "Keeps every task in immutable row order while preparing due jobs.",
		[]BehaviorPort{csRuntimePort("value", "collection"), csRuntimePort("item", "record"), csPort("now", "integer"), csPort("allowed", "boolean")}, []BehaviorPort{csRuntimePort("value", "collection")}, g,
		map[string]BehaviorBinding{"value": schedulingOutput("append", "result")}, CollectionSchedulingRuntimeData()))
}

func collectionSchedulingTick() ComponentBundle {
	validation, ranges := collectionRuntimeValidation(), collectionRangeStep()
	selectStep, executeLeaf, missStep, releaseLeaf := collectionSelectionStep(), collectionExecuteLeaf(), collectionMissStep(), collectionReleaseLeaf()
	firstStep, replaceStep, releaseStep := collectionFirstRuntime(), collectionReplaceStep(), collectionReleaseStep(releaseLeaf)
	g := collectionScheduleGraph{}
	g.add(BehaviorNode{ID: "validate", Component: &validation.Root, Inputs: map[string]BehaviorBinding{"tasks": schedulingInput("runtimeTasks"), "now": schedulingInput("now"), "deadlineMiss": schedulingInput("deadlineMiss")}})
	rm := g.binary("rm", "equal", schedulingInput("policy"), csText("RM"))
	dm := g.binary("dm", "equal", schedulingInput("policy"), csText("DM"))
	policyOK := g.binary("policyOK", "or", rm, dm)
	g.call("clockRange", ranges, map[string]BehaviorBinding{"value": schedulingInput("now"), "lower": csInt(0), "upper": csInt(CollectionSchedulingMaxTime - 1)})
	noPriorMiss := g.unary("noPriorMiss", "not", schedulingInput("deadlineMiss"))
	supported := g.binary("runtimeSupported", "and", schedulingOutput("validate", "valid"), policyOK)
	supported = g.binary("supported", "and", supported, schedulingOutput("clockRange", "valid"))
	initialized := g.binary("initialized", "and", supported, schedulingInput("initialized"))
	canTick := g.binary("canTick", "and", initialized, noPriorMiss)
	work := g.selectValue("workItems", canTick, schedulingInput("runtimeTasks"), schedulingLiteral(csEmptyRuntime()))
	g.call("first", firstStep, map[string]BehaviorBinding{"tasks": schedulingInput("runtimeTasks")})
	g.fold("selected", selectStep, schedulingOutput("first", "first"), work, map[string]BehaviorBinding{"now": schedulingInput("now"), "rm": rm}, true)
	selected := g.field("selectedTaskId", "taskId", schedulingOutput("selected", "result"))
	g.call("execute", executeLeaf, map[string]BehaviorBinding{"item": schedulingOutput("selected", "result"), "selectedTaskId": selected, "allowed": canTick})
	g.fold("executed", replaceStep, schedulingLiteral(csEmptyRuntime()), work, map[string]BehaviorBinding{"original": schedulingOutput("selected", "result"), "updated": schedulingOutput("execute", "updated")}, true)
	activity := g.selectValue("activeTaskId", schedulingOutput("execute", "executed"), selected, csText(""))
	delta := g.selectValue("clockDelta", canTick, csInt(1), csInt(0))
	nextNow := g.binary("nextNow", "add", schedulingInput("now"), delta)
	g.fold("missed", missStep, csBool(false), schedulingOutput("executed", "result"), map[string]BehaviorBinding{"now": nextNow}, true)
	miss := g.binary("deadlineMiss", "or", schedulingInput("deadlineMiss"), schedulingOutput("missed", "result"))
	noMiss := g.unary("noMiss", "not", miss)
	releaseAllowed := g.binary("releaseAllowed", "and", canTick, noMiss)
	g.fold("released", releaseStep, schedulingLiteral(csEmptyRuntime()), schedulingOutput("executed", "result"), map[string]BehaviorBinding{"now": nextNow, "allowed": releaseAllowed}, true)
	values := g.selectValue("runtimeTasks", canTick, schedulingOutput("released", "result"), schedulingInput("runtimeTasks"))
	status := g.selectValue("transitionStatus", miss, csText("deadline_missed"), csText("advanced"))
	status = g.selectValue("missStatus", noPriorMiss, status, csText("stopped_after_miss"))
	status = g.selectValue("supportedStatus", supported, status, csText("unsupported_runtime_policy_or_time"))
	status = g.selectValue("status", schedulingInput("initialized"), status, csText("not_initialized"))
	p := collectionSchedulePackage("tick-collection", "RM / DM scheduling tick over task collections", "One atomic scheduling unit for 1–16 independent synchronous constrained-deadline tasks. RM uses period, DM relative deadline, and equal priorities retain input order. Validated runtime time is below 1000000. First deadline misses commit their unfinished-job witness; later ticks are denied and preserve state.",
		[]BehaviorPort{csPort("now", "integer"), csRuntimePort("runtimeTasks", "collection"), csPort("policy", "string"), csPort("deadlineMiss", "boolean"), csPort("initialized", "boolean")},
		[]BehaviorPort{csPort("nextNow", "integer"), csRuntimePort("runtimeTasks", "collection"), csPort("deadlineMiss", "boolean"), csPort("accepted", "boolean"), csPort("status", "string"), csPort("selectedTaskId", "string")}, g,
		map[string]BehaviorBinding{"nextNow": nextNow, "runtimeTasks": values, "deadlineMiss": miss, "accepted": canTick, "status": status, "selectedTaskId": activity}, CollectionSchedulingRuntimeData())
	deps := csDependencies(validation)
	for _, lock := range []PackageLock{ranges, firstStep, selectStep, replaceStep, executeLeaf, missStep, releaseStep, releaseLeaf} {
		found := false
		for _, old := range deps {
			found = found || old.Package.ID == lock.Package.ID
		}
		if !found {
			deps = append(deps, lock)
		}
	}
	return csBundle(p, deps...)
}
