package model

func projectAppendTaskStep() PackageLock {
	g := projectPrepGraph{}
	value := g.append("append", schedulingInput("value"), schedulingInput("item"))
	return ppPackage("append-task-step", "Append one exact project task", "Ordinary bounded collection append.", []BehaviorPort{ppPort("value", "collection", "Task"), ppPort("item", "record", "Task")}, []BehaviorPort{ppPort("value", "collection", "Task")}, g, map[string]BehaviorBinding{"value": value})
}
func projectCoreTasksStep(appendStep PackageLock) PackageLock {
	g := projectPrepGraph{}
	core := g.field("core", "coreId", schedulingInput("item"))
	same := g.binary("same", "equal", core, schedulingInput("coreId"))
	one := g.append("singleton", ppEmpty("Task"), schedulingInput("item"))
	values := g.selectValue("values", same, one, ppEmpty("Task"))
	value := g.each("keep", appendStep, "fold", 1, schedulingInput("value"), values, nil)
	return ppPackage("core-tasks-step", "Select tasks assigned to one core", "Filters by exact physical core while retaining original task row order.", []BehaviorPort{ppPort("value", "collection", "Task"), ppPort("item", "record", "Task"), csPort("coreId", "integer")}, []BehaviorPort{ppPort("value", "collection", "Task")}, g, map[string]BehaviorBinding{"value": value})
}
func projectAuditStep(totals bool) PackageLock {
	g := projectPrepGraph{}
	fields := map[string]BehaviorBinding{}
	for _, name := range []string{"count", "implicit", "constrained", "sameOffset", "firstOffset", "maxOffset", "maxDeadline", "totalWcet", "impossible"} {
		fields[name] = g.field(name, name, schedulingInput("value"))
	}
	o := g.field("offset", "offset", schedulingInput("item"))
	d := g.field("deadline", "deadline", schedulingInput("item"))
	id := "core-audit-class-step"
	name := "Classify a core task subset"
	if totals {
		c := g.field("wcet", "wcet", schedulingInput("item"))
		later := g.binary("later", "less_than", fields["maxOffset"], o)
		fields["maxOffset"] = g.selectValue("maxO", later, o, fields["maxOffset"])
		larger := g.binary("larger", "less_than", fields["maxDeadline"], d)
		fields["maxDeadline"] = g.selectValue("maxD", larger, d, fields["maxDeadline"])
		fields["totalWcet"] = g.binary("sumC", "add", fields["totalWcet"], c)
		impossible := g.binary("ownMiss", "less_than", d, c)
		fields["impossible"] = g.binary("anyOwnMiss", "or", fields["impossible"], impossible)
		id = "core-audit-totals-step"
		name = "Accumulate core timing bounds"
	} else {
		t := g.field("period", "period", schedulingInput("item"))
		implicit := g.binary("itemImplicit", "equal", d, t)
		fields["implicit"] = g.binary("allImplicit", "and", fields["implicit"], implicit)
		constrained := g.binary("itemConstrained", "less_or_equal", d, t)
		fields["constrained"] = g.binary("allConstrained", "and", fields["constrained"], constrained)
		first := g.binary("first", "equal", fields["count"], csInt(0))
		same := g.binary("same", "equal", fields["firstOffset"], o)
		same = g.binary("firstOrSame", "or", first, same)
		fields["sameOffset"] = g.binary("allSame", "and", fields["sameOffset"], same)
		fields["firstOffset"] = g.selectValue("origin", first, o, fields["firstOffset"])
		fields["count"] = g.binary("countNext", "add", fields["count"], csInt(1))
	}
	value := g.record("next", projectPrepRef("CoreAudit"), fields)
	return ppPackage(id, name, "Classifies numeric contents rather than archive folder names; C>D is valid but independently infeasible.", []BehaviorPort{ppAuxPort("value", "record", "CoreAudit"), ppPort("item", "record", "Task")}, []BehaviorPort{ppAuxPort("value", "record", "CoreAudit")}, g, map[string]BehaviorBinding{"value": value})
}
func projectAuditCombine(class, totals PackageLock) PackageLock {
	g := projectPrepGraph{}
	g.call("class", class, map[string]BehaviorBinding{"value": schedulingInput("value"), "item": schedulingInput("item")})
	g.call("totals", totals, map[string]BehaviorBinding{"value": schedulingOutput("class", "value"), "item": schedulingInput("item")})
	return ppPackage("core-audit-step", "Audit one assigned task", "Separately visible classification and arithmetic accumulation preserve all audit fields.", []BehaviorPort{ppAuxPort("value", "record", "CoreAudit"), ppPort("item", "record", "Task")}, []BehaviorPort{ppAuxPort("value", "record", "CoreAudit")}, g, map[string]BehaviorBinding{"value": schedulingOutput("totals", "value")})
}
func projectAuditInitial() BehaviorBinding {
	fields := map[string]TypedValue{}
	for _, name := range []string{"count", "firstOffset", "maxOffset", "maxDeadline", "totalWcet"} {
		fields[name] = schedulingInteger(0)
	}
	for _, name := range []string{"implicit", "constrained", "sameOffset"} {
		fields[name] = schedulingBoolean(true)
	}
	fields["impossible"] = schedulingBoolean(false)
	return schedulingLiteral(ppAuxRecord("CoreAudit", fields))
}
func projectReferenceAppendStep() PackageLock {
	g := projectPrepGraph{}
	value := g.append("append", schedulingInput("value"), schedulingInput("item"))
	p := schedulingPackage("sdl.scheduling.project.append-analysis-task-step", "Append converted analytical task", "An explicit nominal conversion leaves original Task records unchanged.")
	p.EvaluationProfile = "collections"
	p.DataContracts = []DataContractLock{CollectionSchedulingTaskData()}
	p.Behavior = &Behavior{Inputs: []BehaviorPort{csTaskPort("value", "collection"), csTaskPort("item", "record")}, Outputs: []BehaviorPort{csTaskPort("value", "collection")}, Nodes: g.nodes, Bindings: map[string]BehaviorBinding{"value": value}}
	return schedulingLock(p)
}
func projectReferenceStep(appendStep PackageLock) PackageLock {
	g := projectPrepGraph{}
	fields := map[string]BehaviorBinding{}
	for _, name := range []string{"taskId", "wcet", "deadline", "period"} {
		fields[name] = g.field(name, name, schedulingInput("item"))
	}
	positive := g.binary("positive", "less_than", csInt(0), fields["wcet"])
	shorter := g.binary("shorterDeadline", "less_than", fields["period"], fields["deadline"])
	tight := g.selectValue("tightDeadline", shorter, fields["period"], fields["deadline"])
	fields["deadline"] = g.selectValue("analysisDeadline", schedulingInput("edf"), tight, fields["deadline"])
	fields["offset"] = csInt(0)
	ref := collectionSchedulingRef(CollectionSchedulingTaskData(), "PeriodicTask")
	record := g.record("converted", ref, fields)
	empty := schedulingLiteral(csCollection(ref, []TypedValue{}))
	singleton := g.append("singleton", empty, record)
	values := g.selectValue("values", positive, singleton, empty)
	value := g.each("keep", appendStep, "fold", 1, schedulingInput("value"), values, nil)
	p := schedulingPackage("sdl.scheduling.project.convert-analysis-task-step", "Convert positive-WCET analytical envelope", "Drops zero-WCET tasks and shifts offsets only in an independent analysis copy. For EDF only, tightens D to min(D,T) to obtain a sufficient constrained-deadline DM certificate. Original records and row-order ties remain unchanged.")
	p.EvaluationProfile = "collections"
	p.DataContracts = []DataContractLock{SchedulingProjectData(), CollectionSchedulingTaskData()}
	p.Behavior = &Behavior{Inputs: []BehaviorPort{csTaskPort("value", "collection"), ppPort("item", "record", "Task"), csPort("edf", "boolean")}, Outputs: []BehaviorPort{csTaskPort("value", "collection")}, Nodes: g.nodes, Bindings: map[string]BehaviorBinding{"value": value}}
	return schedulingLock(p)
}
func projectDemandStep() PackageLock {
	g := projectPrepGraph{}
	c := g.field("c", "wcet", schedulingInput("item"))
	t := g.field("t", "period", schedulingInput("item"))
	jobs := g.binary("jobs", "ceil_divide", schedulingInput("time"), t)
	demand := g.binary("demand", "multiply", jobs, c)
	value := g.binary("next", "add", schedulingInput("value"), demand)
	return ppPackage("busy-demand-step", "Sum synchronous busy-period demand", "All tasks contribute ceil(B/T)*C under validated nonnegative timing bounds.", []BehaviorPort{csPort("value", "integer"), ppPort("item", "record", "Task"), csPort("time", "integer")}, []BehaviorPort{csPort("value", "integer")}, g, map[string]BehaviorBinding{"value": value})
}
func projectBusyStep(demand PackageLock) PackageLock {
	g := projectPrepGraph{}
	value := g.each("demand", demand, "fold", SchedulingProjectTaskCapacity, csInt(0), schedulingInput("tasks"), map[string]BehaviorBinding{"time": schedulingInput("value")})
	done := g.binary("done", "equal", value, schedulingInput("value"))
	return ppPackage("busy-period-step", "First busy-period recurrence", "The smallest fixed point is a justified synchronous feasibility endpoint; exhaustion remains incomplete.", []BehaviorPort{csPort("value", "integer"), ppPort("tasks", "collection", "Task")}, []BehaviorPort{csPort("value", "integer"), csPort("done", "boolean")}, g, map[string]BehaviorBinding{"value": value, "done": done})
}
func projectPriorityBefore() PackageLock {
	g := projectPrepGraph{}
	lp := g.field("lp", "period", schedulingInput("left"))
	ld := g.field("ld", "deadline", schedulingInput("left"))
	lo := g.field("lo", "order", schedulingInput("left"))
	rp := g.field("rp", "period", schedulingInput("right"))
	rd := g.field("rd", "deadline", schedulingInput("right"))
	ro := g.field("ro", "order", schedulingInput("right"))
	dm := g.binary("dm", "equal", schedulingInput("algorithm"), csText("DM"))
	l := g.selectValue("leftPriority", dm, ld, lp)
	r := g.selectValue("rightPriority", dm, rd, rp)
	less := g.binary("less", "less_than", l, r)
	equal := g.binary("equal", "equal", l, r)
	earlier := g.binary("earlier", "less_than", lo, ro)
	tie := g.binary("tie", "and", equal, earlier)
	before := g.binary("before", "or", less, tie)
	return ppPackage("task-priority-before", "Stable RM / DM priority comparator", "Only original task row order breaks equal fixed priorities.", []BehaviorPort{ppPort("left", "record", "Task"), ppPort("right", "record", "Task"), csPort("algorithm", "string")}, []BehaviorPort{csPort("before", "boolean")}, g, map[string]BehaviorBinding{"before": before})
}
func projectPriorityCountStep(before PackageLock) PackageLock {
	g := projectPrepGraph{}
	g.call("compare", before, map[string]BehaviorBinding{"left": schedulingInput("item"), "right": schedulingInput("target"), "algorithm": schedulingInput("algorithm")})
	delta := g.selectValue("delta", schedulingOutput("compare", "before"), csInt(1), csInt(0))
	value := g.binary("next", "add", schedulingInput("value"), delta)
	return ppPackage("priority-count-step", "Count preceding fixed-priority tasks", "A bounded rank count uses the actual selected RM or DM order.", []BehaviorPort{csPort("value", "integer"), ppPort("item", "record", "Task"), ppPort("target", "record", "Task"), csPort("algorithm", "string")}, []BehaviorPort{csPort("value", "integer")}, g, map[string]BehaviorBinding{"value": value})
}
func projectPriorityRankStep(counter PackageLock) PackageLock {
	g := projectPrepGraph{}
	count := g.each("count", counter, "fold", SchedulingProjectTaskCapacity, csInt(0), schedulingInput("tasks"), map[string]BehaviorBinding{"target": schedulingInput("item"), "algorithm": schedulingInput("algorithm")})
	rank := g.binary("rank", "add", count, csInt(1))
	fields := map[string]BehaviorBinding{}
	for _, name := range []string{"taskId", "order", "offset", "wcet", "deadline", "period", "coreId"} {
		fields[name] = g.field(name, name, schedulingInput("item"))
	}
	fields["rank"] = rank
	record := g.record("ranked", SchedulingProjectRef("Task"), fields)
	value := g.append("append", schedulingInput("value"), record)
	return ppPackage("priority-rank-step", "Rank tasks for asynchronous FTP bound", "The interval recurrence must use RM/DM priority order, not utilization placement order.", []BehaviorPort{ppPort("value", "collection", "Task"), ppPort("item", "record", "Task"), ppPort("tasks", "collection", "Task"), csPort("algorithm", "string")}, []BehaviorPort{ppPort("value", "collection", "Task")}, g, map[string]BehaviorBinding{"value": value})
}
func projectSnStep(find PackageLock) PackageLock {
	// GcdPair is also an inspectable two-integer accumulator here: a=rank
	// processed, b=current S. Its public description documents that local use.
	g := projectPrepGraph{}
	processed := g.field("processed", "a", schedulingInput("value"))
	previous := g.field("previous", "b", schedulingInput("value"))
	rank := g.binary("rank", "add", processed, csInt(1))
	task := g.each("find", find, "fold", SchedulingProjectTaskCapacity, ppSentinelTask(), schedulingInput("tasks"), map[string]BehaviorBinding{"target": rank})
	o := g.field("o", "offset", task)
	t := g.field("t", "period", task)
	safe := g.selectValue("safeT", g.binary("positive", "less_than", csInt(0), t), t, csInt(1))
	delta := g.binary("delta", "subtract", previous, o)
	nonnegative := g.selectValue("nonnegative", g.binary("negative", "less_than", delta, csInt(0)), csInt(0), delta)
	q := g.binary("q", "ceil_divide", nonnegative, safe)
	s := g.binary("s", "add", o, g.binary("periods", "multiply", q, safe))
	value := g.record("next", projectPrepRef("GcdPair"), map[string]BehaviorBinding{"a": rank, "b": s})
	n := g.unary("count", "collection_count", schedulingInput("tasks"))
	done := g.binary("done", "less_or_equal", n, rank)
	return ppPackage("asynchronous-s-step", "Asynchronous FTP priority-prefix recurrence", "Processes rank order with S_i=O_i+ceil(max(S_previous-O_i,0)/T_i)*T_i. Accumulator a is processed rank; b is S.", []BehaviorPort{ppAuxPort("value", "record", "GcdPair"), ppPort("tasks", "collection", "Task")}, []BehaviorPort{ppAuxPort("value", "record", "GcdPair"), csPort("done", "boolean")}, g, map[string]BehaviorBinding{"value": value, "done": done})
}

func projectAssignedValidityStep() PackageLock {
	g := projectPrepGraph{}
	t := g.field("period", "period", schedulingInput("item"))
	id := g.field("coreId", "coreId", schedulingInput("item"))
	units := g.binary("units", "divide", schedulingInput("hyperperiod"), t)
	multiple := g.binary("multiple", "multiply", units, t)
	exact := g.binary("exact", "equal", multiple, schedulingInput("hyperperiod"))
	positive := g.binary("positive", "less_than", csInt(0), id)
	bounded := g.binary("bounded", "less_or_equal", id, schedulingInput("coreCount"))
	value := g.all("valid", schedulingInput("value"), exact, positive, bounded)
	return ppPackage("assigned-validity-step", "Check assigned task and denominator", "Every task must have a physical core and a period dividing the checked positive utilization denominator.", []BehaviorPort{csPort("value", "boolean"), ppPort("item", "record", "Task"), csPort("hyperperiod", "integer"), csPort("coreCount", "integer")}, []BehaviorPort{csPort("value", "boolean")}, g, map[string]BehaviorBinding{"value": value})
}
func projectCoreFacts(validation ComponentBundle, filter, audit, load, assigned PackageLock) PackageLock {
	g := projectPrepGraph{}
	g.add(BehaviorNode{ID: "validate", Component: &validation.Root, Inputs: map[string]BehaviorBinding{"tasks": schedulingInput("tasks"), "request": schedulingInput("request")}})
	hPositive := g.binary("hPositive", "less_than", csInt(0), schedulingInput("hyperperiod"))
	hBounded := g.binary("hBounded", "less_or_equal", schedulingInput("hyperperiod"), csInt(SchedulingProjectHyperperiodLimit))
	hValid := g.all("hValid", hPositive, hBounded)
	safeH := g.selectValue("safeH", hValid, schedulingInput("hyperperiod"), csInt(1))
	admitted := g.all("admitted", schedulingOutput("validate", "valid"), schedulingOutput("validate", "complete"), hValid)
	safeTasks := g.selectValue("safeTasks", admitted, schedulingInput("tasks"), ppEmpty("Task"))
	coreCount := g.field("coreCount", "coreCount", schedulingInput("request"))
	id := g.field("id", "coreId", schedulingInput("core"))
	idPositive := g.binary("idPositive", "less_than", csInt(0), id)
	idBounded := g.binary("idBounded", "less_or_equal", id, coreCount)
	assignments := g.each("assignments", assigned, "fold", SchedulingProjectTaskCapacity, csBool(true), safeTasks, map[string]BehaviorBinding{"hyperperiod": safeH, "coreCount": coreCount})
	ready := g.all("ready", admitted, assignments, schedulingOutput("assignments", "completed"), idPositive, idBounded)
	tasks := g.each("filter", filter, "fold", SchedulingProjectTaskCapacity, ppEmpty("Task"), safeTasks, map[string]BehaviorBinding{"coreId": id})
	facts := g.each("audit", audit, "fold", SchedulingProjectTaskCapacity, projectAuditInitial(), tasks, nil)
	units := g.each("load", load, "fold", SchedulingProjectTaskCapacity, csInt(0), tasks, map[string]BehaviorBinding{"coreId": id, "hyperperiod": safeH})
	return ppPackage("core-facts", "Validate and classify one assigned core", "Rechecks request, nominal records, assignments and exact utilization denominator before any public proof can be trusted.", []BehaviorPort{ppPort("tasks", "collection", "Task"), ppPort("request", "record", "Request"), ppPort("core", "record", "Core"), csPort("hyperperiod", "integer")}, []BehaviorPort{ppPort("coreTasks", "collection", "Task"), ppAuxPort("audit", "record", "CoreAudit"), csPort("loadUnits", "integer"), csPort("ready", "boolean")}, g, map[string]BehaviorBinding{"coreTasks": tasks, "audit": facts, "loadUnits": units, "ready": ready})
}
func projectCoreProofs(reference ComponentBundle, convert PackageLock) PackageLock {
	g := projectPrepGraph{}
	edf := g.binary("edf", "equal", schedulingInput("algorithm"), csText("EDF"))
	converted := g.each("convert", convert, "fold", SchedulingProjectTaskCapacity, schedulingLiteral(csEmptyTask()), schedulingInput("tasks"), map[string]BehaviorBinding{"edf": edf})
	policy := g.selectValue("proofPolicy", edf, csText("DM"), schedulingInput("algorithm"))
	g.add(BehaviorNode{ID: "response", Component: &reference.Root, Inputs: map[string]BehaviorBinding{"tasks": converted, "policy": policy}})
	fields := map[string]BehaviorBinding{}
	for _, name := range []string{"totalWcet", "implicit", "constrained", "sameOffset", "impossible"} {
		fields[name] = g.field(name, name, schedulingInput("audit"))
	}
	zero := g.binary("zero", "equal", fields["totalWcet"], csInt(0))
	overload := g.binary("overload", "less_than", schedulingInput("hyperperiod"), schedulingInput("loadUnits"))
	negative := g.binary("negative", "or", overload, fields["impossible"])
	edfProof := g.binary("edfProof", "and", edf, fields["implicit"])
	positive := g.binary("positive", "or", zero, edfProof)
	rtaPositive := g.binary("rtaPositive", "equal", schedulingOutput("response", "status"), csText("schedulable"))
	rtaNegative := g.binary("rtaNegative", "equal", schedulingOutput("response", "status"), csText("unschedulable"))
	rtaNegative = g.binary("exactNegative", "and", rtaNegative, fields["sameOffset"])
	rtaNegative = g.binary("ftpNegativeOnly", "and", rtaNegative, g.not("notEDF", edf))
	positive = g.binary("anyPositive", "or", positive, rtaPositive)
	negative = g.binary("anyNegative", "or", negative, rtaNegative)
	reason := projectCoreProofReason()
	g.call("certificateReason", reason, map[string]BehaviorBinding{"sameOffset": fields["sameOffset"], "zero": zero, "edfProof": edfProof, "edf": edf, "rtaPositive": rtaPositive, "rtaNegative": rtaNegative, "overload": overload, "impossible": fields["impossible"]})
	// The scope predicate is completed by the small verdict helper below; it
	// keeps universal proofs ahead of policy-specific unsupported intervals.
	verdict := projectCoreProofVerdict()
	g.call("verdict", verdict, map[string]BehaviorBinding{"positive": positive, "negative": negative, "edf": edf, "constrained": fields["constrained"], "sameOffset": fields["sameOffset"], "ready": schedulingInput("ready"), "certificateReason": schedulingOutput("certificateReason", "reason")})
	return ppPackage("core-proofs", "Analytical project core decisions", "Uses exact universal negatives, zero-work certificates, implicit EDF utilization, and synchronous critical-instant RTA envelopes. EDF additionally accepts a positive DM proof for the tighter D=min(D,T),O=0 envelope by EDF optimality (course Theorem 52). Any failed or exhausted EDF envelope is unknown, never a negative proof.", []BehaviorPort{ppPort("tasks", "collection", "Task"), ppAuxPort("audit", "record", "CoreAudit"), csPort("algorithm", "string"), csPort("hyperperiod", "integer"), csPort("loadUnits", "integer"), csPort("ready", "boolean")}, []BehaviorPort{csPort("status", "string"), csPort("complete", "boolean"), csPort("reason", "string")}, g, map[string]BehaviorBinding{"status": schedulingOutput("verdict", "status"), "complete": schedulingOutput("verdict", "complete"), "reason": schedulingOutput("verdict", "reason")})
}

func projectIntervalCandidates(busy, rank, sn PackageLock) PackageLock {
	g := projectPrepGraph{}
	total := g.field("total", "totalWcet", schedulingInput("audit"))
	fits := g.binary("fits", "less_or_equal", schedulingInput("loadUnits"), schedulingInput("hyperperiod"))
	safeTasks := g.selectValue("safeTasks", fits, schedulingInput("tasks"), ppEmpty("Task"))
	b := g.each("busy", busy, "until", 32, total, BehaviorBinding{}, map[string]BehaviorBinding{"tasks": safeTasks})
	ranked := g.each("rank", rank, "fold", SchedulingProjectTaskCapacity, ppEmpty("Task"), schedulingInput("tasks"), map[string]BehaviorBinding{"tasks": schedulingInput("tasks"), "algorithm": schedulingInput("algorithm")})
	pair := schedulingLiteral(ppAuxRecord("GcdPair", map[string]TypedValue{"a": schedulingInteger(0), "b": schedulingInteger(0)}))
	s := g.each("s", sn, "until", SchedulingProjectTaskCapacity, pair, BehaviorBinding{}, map[string]BehaviorBinding{"tasks": ranked})
	sValue := g.field("sn", "b", s)
	ftpEnd := g.binary("ftpEnd", "add", sValue, schedulingInput("intervalHyperperiod"))
	maxO := g.field("maxO", "maxOffset", schedulingInput("audit"))
	twice := g.binary("twice", "multiply", csInt(2), schedulingInput("intervalHyperperiod"))
	generalEnd := g.binary("generalEnd", "add", maxO, twice)
	smaller := g.binary("smaller", "less_than", ftpEnd, generalEnd)
	ftpEnd = g.selectValue("smallestAsync", smaller, ftpEnd, generalEnd)
	return ppPackage("interval-candidates", "Compute justified feasibility candidates", "Computes first busy period and both asynchronous constrained FTP bounds. The global hyperperiod remains the exact utilization denominator; only the local core hyperperiod controls periodic endpoints. U>1 cannot drive an unbounded busy recurrence.", []BehaviorPort{ppPort("tasks", "collection", "Task"), ppAuxPort("audit", "record", "CoreAudit"), csPort("algorithm", "string"), csPort("hyperperiod", "integer"), csPort("intervalHyperperiod", "integer"), csPort("loadUnits", "integer")}, []BehaviorPort{csPort("busyEnd", "integer"), csPort("busyComplete", "boolean"), csPort("ftpAsyncEnd", "integer"), csPort("edfAsyncEnd", "integer")}, g, map[string]BehaviorBinding{"busyEnd": b, "busyComplete": schedulingOutput("busy", "completed"), "ftpAsyncEnd": ftpEnd, "edfAsyncEnd": generalEnd})
}
func projectIntervalChoice() PackageLock {
	g := projectPrepGraph{}
	same := g.field("same", "sameOffset", schedulingInput("audit"))
	constrained := g.field("constrained", "constrained", schedulingInput("audit"))
	origin := g.field("origin", "firstOffset", schedulingInput("audit"))
	maxD := g.field("maxD", "maxDeadline", schedulingInput("audit"))
	edf := g.binary("edf", "equal", schedulingInput("algorithm"), csText("EDF"))
	ftp := g.not("ftp", edf)
	deadlineBound := g.binary("deadlineBound", "and", ftp, constrained)
	smallerBusy := g.binary("smallerBusy", "less_than", schedulingInput("busyEnd"), maxD)
	useBusy := g.binary("useBusy", "and", schedulingInput("busyComplete"), smallerBusy)
	local := g.selectValue("constrainedEnd", useBusy, schedulingInput("busyEnd"), maxD)
	syncLocal := g.selectValue("syncEnd", deadlineBound, local, schedulingInput("busyEnd"))
	syncEnd := g.binary("absoluteSyncEnd", "add", origin, syncLocal)
	asyncEnd := g.selectValue("asyncEnd", edf, schedulingInput("edfAsyncEnd"), schedulingInput("ftpAsyncEnd"))
	end := g.selectValue("end", same, syncEnd, asyncEnd)
	syncComplete := g.binary("syncComplete", "or", deadlineBound, schedulingInput("busyComplete"))
	complete := g.selectValue("complete", same, syncComplete, csBool(true))
	syncMethod := g.selectValue("syncMethod", deadlineBound, csText("ftp_synchronous_deadline"), csText("synchronous_busy_period"))
	syncMethod = g.selectValue("smallerBusyMethod", g.binary("usedBusy", "and", deadlineBound, useBusy), csText("synchronous_busy_period"), syncMethod)
	asyncMethod := g.selectValue("asyncMethod", edf, csText("edf_asynchronous_periodic"), csText("ftp_asynchronous_periodic"))
	method := g.selectValue("method", same, syncMethod, asyncMethod)
	start := g.selectValue("start", same, origin, csInt(0))
	return ppPackage("interval-choice", "Choose the smallest completed applicable course bound", "Uses Dmax or first busy period for synchronous FTP, first busy period for synchronous EDF, and a scoped periodic bound for asynchronous work.", []BehaviorPort{ppAuxPort("audit", "record", "CoreAudit"), csPort("algorithm", "string"), csPort("busyEnd", "integer"), csPort("busyComplete", "boolean"), csPort("ftpAsyncEnd", "integer"), csPort("edfAsyncEnd", "integer")}, []BehaviorPort{csPort("start", "integer"), csPort("end", "integer"), csPort("complete", "boolean"), csPort("method", "string")}, g, map[string]BehaviorBinding{"start": start, "end": end, "complete": complete, "method": method})
}
func projectCoreResult() PackageLock {
	g := projectPrepGraph{}
	unknown := g.binary("unknown", "equal", schedulingInput("status"), csText("inconclusive"))
	unsupported := g.binary("unsupported", "equal", schedulingInput("status"), csText("unsupported"))
	supported := g.not("supported", unsupported)
	supported = g.binary("validSupport", "and", supported, schedulingInput("ready"))
	requires := g.all("requires", unknown, schedulingInput("ready"))
	complete := g.selectValue("planComplete", unknown, schedulingInput("intervalComplete"), schedulingInput("proofComplete"))
	complete = g.binary("complete", "and", complete, schedulingInput("ready"))
	method := g.selectValue("method", unknown, schedulingInput("method"), schedulingInput("reason"))
	end := g.selectValue("end", requires, schedulingInput("end"), csInt(0))
	start := g.selectValue("start", requires, schedulingInput("start"), csInt(0))
	interval := g.record("interval", SchedulingProjectRef("Interval"), map[string]BehaviorBinding{"supported": supported, "complete": complete, "requiresSimulation": requires, "coreId": schedulingInput("coreId"), "start": start, "end": end, "origin": schedulingInput("origin"), "method": method, "reason": schedulingInput("reason")})
	analysis := g.record("analysis", SchedulingProjectRef("Analysis"), map[string]BehaviorBinding{"coreId": schedulingInput("coreId"), "status": schedulingInput("status"), "complete": schedulingInput("proofComplete"), "taskOrder": csInt(0), "responseTime": csInt(0), "iterations": csInt(0), "reason": schedulingInput("reason")})
	return ppPackage("core-result", "Produce per-core proof and interval records", "A completed interval plan is distinct from an analytical certificate and from the later completed simulated proof.", []BehaviorPort{csPort("status", "string"), csPort("proofComplete", "boolean"), csPort("reason", "string"), csPort("ready", "boolean"), csPort("intervalComplete", "boolean"), csPort("start", "integer"), csPort("end", "integer"), csPort("origin", "integer"), csPort("method", "string"), csPort("coreId", "integer")}, []BehaviorPort{ppPort("analysis", "record", "Analysis"), ppPort("interval", "record", "Interval"), csPort("complete", "boolean")}, g, map[string]BehaviorBinding{"analysis": analysis, "interval": interval, "complete": complete})
}
func projectAnalysisBundle() ComponentBundle {
	validation := projectValidationBundle()
	appendTask := projectAppendTaskStep()
	filter := projectCoreTasksStep(appendTask)
	class := projectAuditStep(false)
	totals := projectAuditStep(true)
	audit := projectAuditCombine(class, totals)
	load := projectLoadStep()
	assigned := projectAssignedValidityStep()
	facts := projectCoreFacts(validation, filter, audit, load, assigned)
	reference := ExampleCollectionSchedulingAnalysisBundles()[0]
	appendReference := projectReferenceAppendStep()
	convert := projectReferenceStep(appendReference)
	proofVerdict := projectCoreProofVerdict()
	proofReason := projectCoreProofReason()
	proofs := projectCoreProofs(reference, convert)
	demand := projectDemandStep()
	busy := projectBusyStep(demand)
	before := projectPriorityBefore()
	counter := projectPriorityCountStep(before)
	rank := projectPriorityRankStep(counter)
	find := projectFindTaskStep("rank")
	sn := projectSnStep(find)
	candidates := projectIntervalCandidates(busy, rank, sn)
	choice := projectIntervalChoice()
	result := projectCoreResult()
	gcd := projectGcdStep()
	lcm := projectLcmStep(gcd)
	g := projectPrepGraph{}
	g.call("facts", facts, map[string]BehaviorBinding{"tasks": schedulingInput("tasks"), "request": schedulingInput("request"), "core": schedulingInput("core"), "hyperperiod": schedulingInput("hyperperiod")})
	algorithm := g.field("algorithm", "algorithm", schedulingInput("request"))
	id := g.field("id", "coreId", schedulingInput("core"))
	safeH := g.selectValue("safeH", schedulingOutput("facts", "ready"), schedulingInput("hyperperiod"), csInt(1))
	context := map[string]BehaviorBinding{"tasks": schedulingOutput("facts", "coreTasks"), "audit": schedulingOutput("facts", "audit"), "algorithm": algorithm, "hyperperiod": safeH, "loadUnits": schedulingOutput("facts", "loadUnits")}
	proofContext := map[string]BehaviorBinding{}
	for k, v := range context {
		proofContext[k] = v
	}
	proofContext["ready"] = schedulingOutput("facts", "ready")
	g.call("proofs", proofs, proofContext)
	// A shared denominator is convenient for exact utilization, but including
	// another core's periods must never lengthen this core's feasibility bound.
	localTasks := g.selectValue("localTasks", schedulingOutput("facts", "ready"), schedulingOutput("facts", "coreTasks"), ppEmpty("Task"))
	initialLCM := schedulingLiteral(ppAuxRecord("LcmState", map[string]TypedValue{"h": schedulingInteger(1), "complete": schedulingBoolean(true)}))
	localPeriodState := g.each("localHyperperiod", lcm, "fold", SchedulingProjectTaskCapacity, initialLCM, localTasks, nil)
	localH := g.field("localH", "h", localPeriodState)
	localComplete := g.field("localComplete", "complete", localPeriodState)
	intervalContext := map[string]BehaviorBinding{}
	for key, value := range context {
		intervalContext[key] = value
	}
	intervalContext["intervalHyperperiod"] = localH
	g.call("candidates", candidates, intervalContext)
	g.call("choice", choice, map[string]BehaviorBinding{"audit": schedulingOutput("facts", "audit"), "algorithm": algorithm, "busyEnd": schedulingOutput("candidates", "busyEnd"), "busyComplete": schedulingOutput("candidates", "busyComplete"), "ftpAsyncEnd": schedulingOutput("candidates", "ftpAsyncEnd"), "edfAsyncEnd": schedulingOutput("candidates", "edfAsyncEnd")})
	origin := g.field("firstOffset", "firstOffset", schedulingOutput("facts", "audit"))
	sameOffset := g.field("sameOffset", "sameOffset", schedulingOutput("facts", "audit"))
	origin = g.selectValue("origin", sameOffset, origin, csInt(0))
	intervalComplete := g.all("intervalComplete", schedulingOutput("choice", "complete"), localComplete, schedulingOutput("localHyperperiod", "completed"))
	g.call("result", result, map[string]BehaviorBinding{"status": schedulingOutput("proofs", "status"), "proofComplete": schedulingOutput("proofs", "complete"), "reason": schedulingOutput("proofs", "reason"), "ready": schedulingOutput("facts", "ready"), "intervalComplete": intervalComplete, "start": schedulingOutput("choice", "start"), "end": schedulingOutput("choice", "end"), "origin": origin, "method": schedulingOutput("choice", "method"), "coreId": id})
	root := ppPackage("analyse-core", "Analyse and plan one project core", "An independently executable pinned preparation stage. Exact proofs avoid simulation; otherwise a finite scoped course interval is supplied. True asynchronous arbitrary FTP is unsupported unless a universal direct proof applies.", []BehaviorPort{ppPort("tasks", "collection", "Task"), ppPort("request", "record", "Request"), ppPort("core", "record", "Core"), csPort("hyperperiod", "integer")}, []BehaviorPort{ppPort("analysis", "record", "Analysis"), ppPort("interval", "record", "Interval"), csPort("complete", "boolean")}, g, map[string]BehaviorBinding{"analysis": schedulingOutput("result", "analysis"), "interval": schedulingOutput("result", "interval"), "complete": schedulingOutput("result", "complete")})
	deps := csDependencies(validation, reference)
	deps = append(deps, appendTask, filter, class, totals, audit, load, assigned, facts, appendReference, convert, proofVerdict, proofReason, proofs, demand, busy, before, counter, rank, find, sn, candidates, choice, result, gcd, lcm)
	return ppBundle(root, deps...)
}
func projectCoreProofVerdict() PackageLock {
	g := projectPrepGraph{}
	async := g.not("async", schedulingInput("sameOffset"))
	arbitrary := g.not("arbitrary", schedulingInput("constrained"))
	ftp := g.not("ftp", schedulingInput("edf"))
	unsupported := g.all("unsupported", async, arbitrary, ftp)
	status := g.selectValue("scope", unsupported, csText("unsupported"), csText("inconclusive"))
	status = g.selectValue("positive", schedulingInput("positive"), csText("schedulable"), status)
	status = g.selectValue("negative", schedulingInput("negative"), csText("unschedulable"), status)
	status = g.selectValue("status", schedulingInput("ready"), status, csText("inconclusive"))
	decided := g.binary("proved", "or", schedulingInput("positive"), schedulingInput("negative"))
	decided = g.binary("decided", "or", decided, unsupported)
	complete := g.binary("complete", "and", schedulingInput("ready"), decided)
	reason := g.selectValue("reasonScope", unsupported, csText("unsupported_async_arbitrary_ftp"), csText("simulation_required"))
	reason = g.selectValue("reasonPositive", schedulingInput("positive"), schedulingInput("certificateReason"), reason)
	reason = g.selectValue("reasonNegative", schedulingInput("negative"), schedulingInput("certificateReason"), reason)
	reason = g.selectValue("reason", schedulingInput("ready"), reason, csText("invalid_or_incomplete_preparation"))
	return ppPackage("core-proof-verdict", "Classify a complete core proof", "A negative exact proof, positive certificate, unsupported theorem scope and incomplete preparation remain distinct.", []BehaviorPort{csPort("positive", "boolean"), csPort("negative", "boolean"), csPort("edf", "boolean"), csPort("constrained", "boolean"), csPort("sameOffset", "boolean"), csPort("ready", "boolean"), csPort("certificateReason", "string")}, []BehaviorPort{csPort("status", "string"), csPort("complete", "boolean"), csPort("reason", "string")}, g, map[string]BehaviorBinding{"status": status, "complete": complete, "reason": reason})
}

func projectCoreProofReason() PackageLock {
	g := projectPrepGraph{}
	rta := g.selectValue("responseReason", schedulingInput("sameOffset"), csText("response_time_synchronous"), csText("response_time_envelope"))
	rta = g.selectValue("edfResponseReason", schedulingInput("edf"), csText("tighter_deadline_dm_envelope_edf_optimality"), rta)
	reason := g.selectValue("positiveResponse", schedulingInput("rtaPositive"), rta, csText("simulation_required"))
	reason = g.selectValue("edf", schedulingInput("edfProof"), csText("edf_implicit_utilization"), reason)
	reason = g.selectValue("zero", schedulingInput("zero"), csText("zero_work"), reason)
	reason = g.selectValue("negativeResponse", schedulingInput("rtaNegative"), csText("response_time_synchronous"), reason)
	reason = g.selectValue("overload", schedulingInput("overload"), csText("utilization_overload"), reason)
	reason = g.selectValue("impossible", schedulingInput("impossible"), csText("own_wcet_exceeds_deadline"), reason)
	return ppPackage("core-proof-reason", "Name the applied analytical theorem", "Records whether a conclusion follows from an exact/sufficient response bound, positive stronger-deadline DM envelope plus EDF optimality, implicit EDF utilization, zero work, overload or impossible own demand.", []BehaviorPort{csPort("sameOffset", "boolean"), csPort("zero", "boolean"), csPort("edfProof", "boolean"), csPort("edf", "boolean"), csPort("rtaPositive", "boolean"), csPort("rtaNegative", "boolean"), csPort("overload", "boolean"), csPort("impossible", "boolean")}, []BehaviorPort{csPort("reason", "string")}, g, map[string]BehaviorBinding{"reason": reason})
}
