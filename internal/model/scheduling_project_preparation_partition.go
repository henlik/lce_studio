package model

// This conservative common-denominator ceiling guarantees that every eager
// load sum for sixteen C<=1000000 tasks remains a browser-exact integer.
const SchedulingProjectHyperperiodLimit int64 = MaxBehaviorInteger / (SchedulingProjectTaskCapacity * SchedulingProjectParameterLimit)

func projectGcdStep() PackageLock {
	g := projectPrepGraph{}
	a := g.field("a", "a", schedulingInput("value"))
	b := g.field("b", "b", schedulingInput("value"))
	zero := g.binary("zero", "equal", b, csInt(0))
	safe := g.selectValue("safe", zero, csInt(1), b)
	q := g.binary("quotient", "divide", a, safe)
	product := g.binary("product", "multiply", q, safe)
	rem := g.binary("remainder", "subtract", a, product)
	nextA := g.selectValue("nextA", zero, a, b)
	nextB := g.selectValue("nextB", zero, csInt(0), rem)
	value := g.record("next", projectPrepRef("GcdPair"), map[string]BehaviorBinding{"a": nextA, "b": nextB})
	done := g.binary("done", "equal", nextB, csInt(0))
	return ppPackage("gcd-step", "Euclidean GCD step", "Guarded integer remainder, including an already finished accumulator.", []BehaviorPort{ppAuxPort("value", "record", "GcdPair")}, []BehaviorPort{ppAuxPort("value", "record", "GcdPair"), csPort("done", "boolean")}, g, map[string]BehaviorBinding{"value": value, "done": done})
}
func projectLcmStep(gcd PackageLock) PackageLock {
	g := projectPrepGraph{}
	h := g.field("h", "h", schedulingInput("value"))
	old := g.field("oldComplete", "complete", schedulingInput("value"))
	period := g.field("period", "period", schedulingInput("item"))
	pair := g.record("pair", projectPrepRef("GcdPair"), map[string]BehaviorBinding{"a": h, "b": period})
	result := g.each("gcd", gcd, "until", 32, pair, BehaviorBinding{}, nil)
	divisor := g.field("divisor", "a", result)
	positive := g.binary("positive", "less_than", csInt(0), divisor)
	safe := g.selectValue("safeDivisor", positive, divisor, csInt(1))
	unit := g.binary("unit", "divide", h, safe)
	capacity := g.binary("capacity", "divide", csInt(SchedulingProjectHyperperiodLimit), unit)
	fits := g.binary("fits", "less_or_equal", period, capacity)
	safePeriod := g.selectValue("safePeriod", fits, period, csInt(1))
	product := g.binary("product", "multiply", unit, safePeriod)
	complete := g.all("complete", old, positive, schedulingOutput("gcd", "completed"), fits)
	next := g.selectValue("nextH", complete, product, csInt(1))
	value := g.record("next", projectPrepRef("LcmState"), map[string]BehaviorBinding{"h": next, "complete": complete})
	return ppPackage("lcm-step", "Checked hyperperiod fold step", "Divides before multiplication; exceeding the explicit safe common-denominator capacity is inconclusive, never unsupported mathematics.", []BehaviorPort{ppAuxPort("value", "record", "LcmState"), ppPort("item", "record", "Task")}, []BehaviorPort{ppAuxPort("value", "record", "LcmState")}, g, map[string]BehaviorBinding{"value": value})
}
func projectUtilizationBefore() PackageLock {
	g := projectPrepGraph{}
	lc := g.field("lc", "wcet", schedulingInput("left"))
	lt := g.field("lt", "period", schedulingInput("left"))
	lo := g.field("lo", "order", schedulingInput("left"))
	rc := g.field("rc", "wcet", schedulingInput("right"))
	rt := g.field("rt", "period", schedulingInput("right"))
	ro := g.field("ro", "order", schedulingInput("right"))
	l := g.binary("leftUnits", "multiply", lc, rt)
	r := g.binary("rightUnits", "multiply", rc, lt)
	less := g.binary("less", "less_than", l, r)
	more := g.binary("more", "less_than", r, l)
	equal := g.binary("equal", "equal", l, r)
	earlier := g.binary("earlier", "less_than", lo, ro)
	tie := g.binary("tie", "and", equal, earlier)
	du := g.binary("du", "equal", schedulingInput("sortOrder"), csText("DU"))
	primary := g.selectValue("primary", du, more, less)
	before := g.binary("before", "or", primary, tie)
	return ppPackage("utilization-before", "Exact stable utilization comparator", "Cross products avoid rounded utilization. Original input row breaks ties.", []BehaviorPort{ppPort("left", "record", "Task"), ppPort("right", "record", "Task"), csPort("sortOrder", "string")}, []BehaviorPort{csPort("before", "boolean")}, g, map[string]BehaviorBinding{"before": before})
}
func projectRankStep(before PackageLock) PackageLock {
	g := projectPrepGraph{}
	g.call("compare", before, map[string]BehaviorBinding{"left": schedulingInput("item"), "right": schedulingInput("target"), "sortOrder": schedulingInput("sortOrder")})
	delta := g.selectValue("delta", schedulingOutput("compare", "before"), csInt(1), csInt(0))
	value := g.binary("next", "add", schedulingInput("value"), delta)
	return ppPackage("rank-count-step", "Count preceding utilization ranks", "Counts tasks that precede this target under the exact requested utilization order.", []BehaviorPort{csPort("value", "integer"), ppPort("item", "record", "Task"), ppPort("target", "record", "Task"), csPort("sortOrder", "string")}, []BehaviorPort{csPort("value", "integer")}, g, map[string]BehaviorBinding{"value": value})
}
func projectRankTasksStep(counter PackageLock) PackageLock {
	g := projectPrepGraph{}
	count := g.each("count", counter, "fold", SchedulingProjectTaskCapacity, csInt(0), schedulingInput("tasks"), map[string]BehaviorBinding{"target": schedulingInput("item"), "sortOrder": schedulingInput("sortOrder")})
	rank := g.binary("rank", "add", count, csInt(1))
	fields := map[string]BehaviorBinding{}
	for _, name := range []string{"taskId", "order", "offset", "wcet", "deadline", "period"} {
		fields[name] = g.field(name, name, schedulingInput("item"))
	}
	fields["rank"] = rank
	fields["coreId"] = csInt(0)
	task := g.record("ranked", SchedulingProjectRef("Task"), fields)
	value := g.append("append", schedulingInput("value"), task)
	return ppPackage("rank-tasks-step", "Assign a task utilization rank", "Retains original row order while recording a distinct stable placement rank.", []BehaviorPort{ppPort("value", "collection", "Task"), ppPort("item", "record", "Task"), ppPort("tasks", "collection", "Task"), csPort("sortOrder", "string")}, []BehaviorPort{ppPort("value", "collection", "Task")}, g, map[string]BehaviorBinding{"value": value})
}
func projectFindTaskStep(field string) PackageLock {
	g := projectPrepGraph{}
	actual := g.field("actual", field, schedulingInput("item"))
	same := g.binary("same", "equal", actual, schedulingInput("target"))
	value := g.selectValue("match", same, schedulingInput("item"), schedulingInput("value"))
	return ppPackage("find-task-by-"+field, "Find task by "+field, "A bounded exact-key scan uses a typed sentinel instead of unsafe empty collection indexing.", []BehaviorPort{ppPort("value", "record", "Task"), ppPort("item", "record", "Task"), csPort("target", "integer")}, []BehaviorPort{ppPort("value", "record", "Task")}, g, map[string]BehaviorBinding{"value": value})
}
func projectLoadStep() PackageLock {
	g := projectPrepGraph{}
	core := g.field("core", "coreId", schedulingInput("item"))
	same := g.binary("sameCore", "equal", core, schedulingInput("coreId"))
	c := g.field("c", "wcet", schedulingInput("item"))
	t := g.field("t", "period", schedulingInput("item"))
	units := g.binary("periodUnits", "divide", schedulingInput("hyperperiod"), t)
	demand := g.binary("demand", "multiply", units, c)
	add := g.selectValue("add", same, demand, csInt(0))
	value := g.binary("next", "add", schedulingInput("value"), add)
	return ppPackage("core-load-step", "Sum exact assigned core load", "Uses a checked shared hyperperiod denominator; only assigned tasks on the chosen core contribute.", []BehaviorPort{csPort("value", "integer"), ppPort("item", "record", "Task"), csPort("coreId", "integer"), csPort("hyperperiod", "integer")}, []BehaviorPort{csPort("value", "integer")}, g, map[string]BehaviorBinding{"value": value})
}
func projectCoreSequenceStep() PackageLock {
	g := projectPrepGraph{}
	count := g.unary("count", "collection_count", schedulingInput("value"))
	id := g.binary("id", "add", count, csInt(1))
	core := g.record("core", SchedulingProjectRef("Core"), map[string]BehaviorBinding{"coreId": id, "loadUnits": csInt(0)})
	value := g.append("append", schedulingInput("value"), core)
	done := g.binary("done", "less_or_equal", schedulingInput("coreCount"), id)
	return ppPackage("core-sequence-step", "Create one core descriptor", "Creates physical cores in ascending stable ID order.", []BehaviorPort{ppPort("value", "collection", "Core"), csPort("coreCount", "integer")}, []BehaviorPort{ppPort("value", "collection", "Core"), csPort("done", "boolean")}, g, map[string]BehaviorBinding{"value": value, "done": done})
}
func projectCursorStep() PackageLock {
	g := projectPrepGraph{}
	id := g.field("core", "coreId", schedulingInput("item"))
	larger := g.binary("larger", "less_than", schedulingInput("value"), id)
	value := g.selectValue("next", larger, id, schedulingInput("value"))
	return ppPackage("nf-cursor-step", "Derive Next Fit cursor", "Next Fit assignments have nondecreasing core IDs; the greatest assigned ID is the current core.", []BehaviorPort{csPort("value", "integer"), ppPort("item", "record", "Task")}, []BehaviorPort{csPort("value", "integer")}, g, map[string]BehaviorBinding{"value": value})
}
func projectChoosePreference() PackageLock {
	g := projectPrepGraph{}
	bf := g.binary("bf", "equal", schedulingInput("heuristic"), csText("BF"))
	wf := g.binary("wf", "equal", schedulingInput("heuristic"), csText("WF"))
	nf := g.binary("nf", "equal", schedulingInput("heuristic"), csText("NF"))
	smallerId := g.binary("smallerId", "less_than", schedulingInput("coreId"), schedulingInput("oldId"))
	greaterLoad := g.binary("greaterLoad", "less_than", schedulingInput("oldLoad"), schedulingInput("load"))
	smallerLoad := g.binary("smallerLoad", "less_than", schedulingInput("load"), schedulingInput("oldLoad"))
	equal := g.binary("equalLoad", "equal", schedulingInput("load"), schedulingInput("oldLoad"))
	tie := g.binary("tie", "and", equal, smallerId)
	bfPreferred := g.binary("bfPreferred", "or", greaterLoad, tie)
	wfPreferred := g.binary("wfPreferred", "or", smallerLoad, tie)
	preferred := g.selectValue("bfChoice", bf, bfPreferred, smallerId)
	preferred = g.selectValue("wfChoice", wf, wfPreferred, preferred)
	eligibleNF := g.binary("notPrevious", "less_or_equal", schedulingInput("cursor"), schedulingInput("coreId"))
	eligible := g.selectValue("eligible", nf, eligibleNF, csBool(true))
	return ppPackage("core-preference", "Apply partitioning heuristic", "FF/NF choose the earliest eligible core; BF/WF compare exact current loads with ascending core-ID ties.", []BehaviorPort{csPort("heuristic", "string"), csPort("coreId", "integer"), csPort("load", "integer"), csPort("oldId", "integer"), csPort("oldLoad", "integer"), csPort("cursor", "integer")}, []BehaviorPort{csPort("preferred", "boolean"), csPort("eligible", "boolean")}, g, map[string]BehaviorBinding{"preferred": preferred, "eligible": eligible})
}

func projectRestoreStep(find PackageLock) PackageLock {
	g := projectPrepGraph{}
	order := g.field("order", "order", schedulingInput("item"))
	found := g.each("find", find, "fold", SchedulingProjectTaskCapacity, ppSentinelTask(), schedulingInput("assignedTasks"), map[string]BehaviorBinding{"target": order})
	foundOrder := g.field("foundOrder", "order", found)
	present := g.binary("present", "less_than", csInt(0), foundOrder)
	item := g.selectValue("item", present, found, schedulingInput("item"))
	value := g.append("append", schedulingInput("value"), item)
	return ppPackage("restore-row-order-step", "Restore original row ordering", "The assigned collection retains the original task row order, independently of placement order.", []BehaviorPort{ppPort("value", "collection", "Task"), ppPort("item", "record", "Task"), ppPort("assignedTasks", "collection", "Task")}, []BehaviorPort{ppPort("value", "collection", "Task")}, g, map[string]BehaviorBinding{"value": value})
}
func projectFinalCoreStep(load PackageLock) PackageLock {
	g := projectPrepGraph{}
	id := g.field("id", "coreId", schedulingInput("item"))
	units := g.each("load", load, "fold", SchedulingProjectTaskCapacity, csInt(0), schedulingInput("tasks"), map[string]BehaviorBinding{"coreId": id, "hyperperiod": schedulingInput("hyperperiod")})
	core := g.record("core", SchedulingProjectRef("Core"), map[string]BehaviorBinding{"coreId": id, "loadUnits": units})
	value := g.append("append", schedulingInput("value"), core)
	return ppPackage("final-core-load-step", "Record final physical core loads", "Exact loads use the same checked hyperperiod denominator as the partitioner.", []BehaviorPort{ppPort("value", "collection", "Core"), ppPort("item", "record", "Core"), ppPort("tasks", "collection", "Task"), csPort("hyperperiod", "integer")}, []BehaviorPort{ppPort("value", "collection", "Core")}, g, map[string]BehaviorBinding{"value": value})
}
func projectUnassignedStep() PackageLock {
	g := projectPrepGraph{}
	id := g.field("id", "coreId", schedulingInput("item"))
	zero := g.binary("zero", "equal", id, csInt(0))
	value := g.binary("next", "or", schedulingInput("value"), zero)
	return ppPackage("unassigned-task-step", "Detect a failed placement", "Detects the retained zero-core task witness without truncating the result.", []BehaviorPort{csPort("value", "boolean"), ppPort("item", "record", "Task")}, []BehaviorPort{csPort("value", "boolean")}, g, map[string]BehaviorBinding{"value": value})
}
func projectPartitionBundle() ComponentBundle {
	validation := projectValidationBundle()
	gcd := projectGcdStep()
	lcm := projectLcmStep(gcd)
	before := projectUtilizationBefore()
	counter := projectRankStep(before)
	ranker := projectRankTasksStep(counter)
	findRank := projectFindTaskStep("rank")
	findOrder := projectFindTaskStep("order")
	load := projectLoadStep()
	sequence := projectCoreSequenceStep()
	cursor := projectCursorStep()
	preference := projectChoosePreference()
	choose := projectChooseCoreStep(load, preference)
	placement := projectPlacementStep(findRank, choose, cursor)
	restore := projectRestoreStep(findOrder)
	finalCore := projectFinalCoreStep(load)
	unassigned := projectUnassignedStep()
	effectiveCount := projectEffectiveCoreCount()
	g := projectPrepGraph{}
	g.add(BehaviorNode{ID: "validate", Component: &validation.Root, Inputs: map[string]BehaviorBinding{"tasks": schedulingInput("tasks"), "request": schedulingInput("request")}})
	admitted := g.all("admitted", schedulingOutput("validate", "valid"), schedulingOutput("validate", "complete"))
	safeTasks := g.selectValue("safeTasks", admitted, schedulingInput("tasks"), ppEmpty("Task"))
	initial := schedulingLiteral(ppAuxRecord("LcmState", map[string]TypedValue{"h": schedulingInteger(1), "complete": schedulingBoolean(true)}))
	periodState := g.each("lcm", lcm, "fold", SchedulingProjectTaskCapacity, initial, safeTasks, nil)
	h := g.field("h", "h", periodState)
	arithmetic := g.field("arithmetic", "complete", periodState)
	ready := g.all("ready", admitted, arithmetic)
	tasks := g.selectValue("boundedTasks", ready, safeTasks, ppEmpty("Task"))
	sort := g.field("sort", "sortOrder", schedulingInput("request"))
	ranked := g.each("rank", ranker, "fold", SchedulingProjectTaskCapacity, ppEmpty("Task"), tasks, map[string]BehaviorBinding{"tasks": tasks, "sortOrder": sort})
	coreCount := g.field("coreCount", "coreCount", schedulingInput("request"))
	g.call("effectiveCount", effectiveCount, map[string]BehaviorBinding{"requested": coreCount, "taskCount": schedulingOutput("validate", "taskCount")})
	safeCount := g.selectValue("safeCount", ready, schedulingOutput("effectiveCount", "count"), csInt(1))
	cores := g.each("cores", sequence, "until", SchedulingProjectCoreCapacity, ppEmpty("Core"), BehaviorBinding{}, map[string]BehaviorBinding{"coreCount": safeCount})
	heuristic := g.field("heuristic", "heuristic", schedulingInput("request"))
	assigned := g.each("place", placement, "until", SchedulingProjectTaskCapacity, ppEmpty("Task"), BehaviorBinding{}, map[string]BehaviorBinding{"tasks": ranked, "cores": cores, "coreCount": coreCount, "hyperperiod": h, "heuristic": heuristic})
	restored := g.each("restore", restore, "fold", SchedulingProjectTaskCapacity, ppEmpty("Task"), ranked, map[string]BehaviorBinding{"assignedTasks": assigned})
	finalCores := g.each("loads", finalCore, "fold", SchedulingProjectCoreCapacity, ppEmpty("Core"), cores, map[string]BehaviorBinding{"tasks": restored, "hyperperiod": h})
	failed := g.each("failed", unassigned, "fold", SchedulingProjectTaskCapacity, csBool(false), restored, nil)
	complete := g.all("complete", schedulingOutput("validate", "complete"), arithmetic, schedulingOutput("place", "completed"))
	reason := g.selectValue("placementReason", failed, csText("partition_failed"), csText("prepared"))
	reason = g.selectValue("completeReason", complete, reason, csText("preparation_capacity_exceeded"))
	reason = g.selectValue("reason", schedulingOutput("validate", "valid"), reason, schedulingOutput("validate", "reason"))
	root := ppPackage("partition", "Validate and partition project tasks", "Stable exact-utilization FF/NF/BF/WF placement, with checked common denominator and original-row output order. One core bypasses packing; missing capacity remains inconclusive.", []BehaviorPort{ppPort("tasks", "collection", "Task"), ppPort("request", "record", "Request")}, []BehaviorPort{ppPort("assignedTasks", "collection", "Task"), ppPort("cores", "collection", "Core"), csPort("hyperperiod", "integer"), csPort("valid", "boolean"), csPort("complete", "boolean"), csPort("failed", "boolean"), csPort("reason", "string")}, g, map[string]BehaviorBinding{"assignedTasks": restored, "cores": finalCores, "hyperperiod": h, "valid": schedulingOutput("validate", "valid"), "complete": complete, "failed": failed, "reason": reason})
	metadata := projectStageResult()
	g.call("result", metadata, map[string]BehaviorBinding{"valid": schedulingOutput("validate", "valid"), "complete": complete, "failed": failed, "reason": reason})
	root.Package.Behavior.Nodes = g.nodes
	root.Package.Behavior.Outputs = append(root.Package.Behavior.Outputs, csPort("proceed", "boolean"), ppPort("result", "record", "PreparationResult"))
	root.Package.Behavior.Bindings["proceed"] = schedulingOutput("result", "proceed")
	root.Package.Behavior.Bindings["result"] = schedulingOutput("result", "result")
	root = schedulingLock(root.Package)
	deps := csDependencies(validation)
	deps = append(deps, gcd, lcm, before, counter, ranker, findRank, findOrder, load, sequence, cursor, preference, choose, placement, restore, finalCore, unassigned, metadata, effectiveCount)
	return ppBundle(root, deps...)
}

func projectEffectiveCoreCount() PackageLock {
	g := projectPrepGraph{}
	fewer := g.binary("fewer", "less_than", schedulingInput("requested"), schedulingInput("taskCount"))
	count := g.selectValue("count", fewer, schedulingInput("requested"), schedulingInput("taskCount"))
	return ppPackage("effective-core-count", "Omit provably unused empty cores", "For N tasks, all four stable heuristics can select at most the first N cores. min(m,N) materialized cores preserve every placement; omitted empty cores are vacuously feasible.", []BehaviorPort{csPort("requested", "integer"), csPort("taskCount", "integer")}, []BehaviorPort{csPort("count", "integer")}, g, map[string]BehaviorBinding{"count": count})
}

// SchedulingProjectPreparationBundles exposes the independently executable
// stages so a generic coordinator can preserve each pinned proof and budget.
func SchedulingProjectPreparationBundles() []ComponentBundle {
	return []ComponentBundle{projectValidationBundle(), projectPartitionBundle(), projectAnalysisBundle(), projectFinalizationBundle()}
}
func projectChooseCoreStep(load, preference PackageLock) PackageLock {
	g := projectPrepGraph{}
	id := g.field("id", "coreId", schedulingInput("item"))
	units := g.each("load", load, "fold", SchedulingProjectTaskCapacity, csInt(0), schedulingInput("assignedTasks"), map[string]BehaviorBinding{"coreId": id, "hyperperiod": schedulingInput("hyperperiod")})
	sum := g.binary("newLoad", "add", units, schedulingInput("taskUnits"))
	fits := g.binary("fits", "less_or_equal", sum, schedulingInput("hyperperiod"))
	oldFound := g.field("oldFound", "found", schedulingInput("value"))
	oldId := g.field("oldId", "coreId", schedulingInput("value"))
	oldLoad := g.field("oldLoad", "loadUnits", schedulingInput("value"))
	g.call("preference", preference, map[string]BehaviorBinding{"heuristic": schedulingInput("heuristic"), "coreId": id, "load": units, "oldId": oldId, "oldLoad": oldLoad, "cursor": schedulingInput("cursor")})
	first := g.not("first", oldFound)
	better := g.binary("better", "or", first, schedulingOutput("preference", "preferred"))
	replace := g.all("replace", fits, schedulingOutput("preference", "eligible"), better)
	found := g.binary("found", "or", oldFound, replace)
	chosen := g.selectValue("chosen", replace, id, oldId)
	chosenLoad := g.selectValue("chosenLoad", replace, units, oldLoad)
	value := g.record("next", projectPrepRef("CoreChoice"), map[string]BehaviorBinding{"found": found, "coreId": chosen, "loadUnits": chosenLoad})
	return ppPackage("choose-core-step", "Choose a feasible destination core", "Tests physical utilization capacity one without confusing it with RM/DM deadline schedulability.", []BehaviorPort{ppAuxPort("value", "record", "CoreChoice"), ppPort("item", "record", "Core"), ppPort("assignedTasks", "collection", "Task"), csPort("hyperperiod", "integer"), csPort("taskUnits", "integer"), csPort("heuristic", "string"), csPort("cursor", "integer")}, []BehaviorPort{ppAuxPort("value", "record", "CoreChoice")}, g, map[string]BehaviorBinding{"value": value})
}
func projectPlacementStep(find, choose, cursor PackageLock) PackageLock {
	g := projectPrepGraph{}
	count := g.unary("count", "collection_count", schedulingInput("value"))
	rank := g.binary("rank", "add", count, csInt(1))
	task := g.each("task", find, "fold", SchedulingProjectTaskCapacity, ppSentinelTask(), schedulingInput("tasks"), map[string]BehaviorBinding{"target": rank})
	current := g.each("cursor", cursor, "fold", SchedulingProjectTaskCapacity, csInt(1), schedulingInput("value"), nil)
	c := g.field("c", "wcet", task)
	t := g.field("t", "period", task)
	positive := g.binary("positive", "less_than", csInt(0), t)
	safeT := g.selectValue("safeT", positive, t, csInt(1))
	units := g.binary("units", "multiply", c, g.binary("unitsPerC", "divide", schedulingInput("hyperperiod"), safeT))
	initial := schedulingLiteral(ppAuxRecord("CoreChoice", map[string]TypedValue{"found": schedulingBoolean(false), "coreId": schedulingInteger(0), "loadUnits": schedulingInteger(0)}))
	choice := g.each("choose", choose, "fold", SchedulingProjectCoreCapacity, initial, schedulingInput("cores"), map[string]BehaviorBinding{"assignedTasks": schedulingInput("value"), "hyperperiod": schedulingInput("hyperperiod"), "taskUnits": units, "heuristic": schedulingInput("heuristic"), "cursor": current})
	chosen := g.field("chosen", "coreId", choice)
	fields := map[string]BehaviorBinding{}
	for _, name := range []string{"taskId", "order", "offset", "wcet", "deadline", "period", "rank"} {
		fields[name] = g.field("task"+name, name, task)
	}
	single := g.binary("single", "equal", schedulingInput("coreCount"), csInt(1))
	fields["coreId"] = g.selectValue("assignedCore", single, csInt(1), chosen)
	updated := g.record("assigned", SchedulingProjectRef("Task"), fields)
	value := g.append("append", schedulingInput("value"), updated)
	n := g.unary("n", "collection_count", schedulingInput("tasks"))
	finished := g.binary("finished", "less_or_equal", n, rank)
	failed := g.binary("failed", "equal", fields["coreId"], csInt(0))
	done := g.binary("done", "or", finished, failed)
	return ppPackage("place-task-step", "Place the next utilization-ranked task", "A core-zero task is an explicit failure witness. The one-core path bypasses bin packing so overload is diagnosed analytically.", []BehaviorPort{ppPort("value", "collection", "Task"), ppPort("tasks", "collection", "Task"), ppPort("cores", "collection", "Core"), csPort("coreCount", "integer"), csPort("hyperperiod", "integer"), csPort("heuristic", "string")}, []BehaviorPort{ppPort("value", "collection", "Task"), csPort("done", "boolean")}, g, map[string]BehaviorBinding{"value": value, "done": done})
}
