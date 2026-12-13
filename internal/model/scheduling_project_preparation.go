package model

// The project models deliberately use ordinary portable graph nodes.  No
// scheduling decision is delegated to the calculation engine.
const SchedulingProjectTaskCapacity = 16
const SchedulingProjectCoreCapacity = 16
const SchedulingProjectParameterLimit int64 = 1_000_000

type projectPrepGraph struct{ collectionScheduleGraph }

func (g *projectPrepGraph) each(id string, step PackageLock, mode string, limit int, initial, values BehaviorBinding, context map[string]BehaviorBinding) BehaviorBinding {
	inputs := map[string]BehaviorBinding{"value": initial}
	if mode == "fold" {
		inputs["values"] = values
	}
	for name, value := range context {
		inputs[name] = value
	}
	g.add(BehaviorNode{ID: id, Component: csRef(step), Iteration: &BehaviorIteration{Mode: mode, MaxIterations: limit, Trace: "summary"}, Inputs: inputs})
	return schedulingOutput(id, "result")
}
func (g *projectPrepGraph) append(id string, values, value BehaviorBinding) BehaviorBinding {
	g.add(BehaviorNode{ID: id, Op: "collection_append", Inputs: map[string]BehaviorBinding{"values": values, "value": value}})
	return schedulingOutput(id, "result")
}
func (g *projectPrepGraph) not(id string, value BehaviorBinding) BehaviorBinding {
	return g.unary(id, "not", value)
}
func (g *projectPrepGraph) all(id string, values ...BehaviorBinding) BehaviorBinding {
	if len(values) == 0 {
		return csBool(true)
	}
	result := values[0]
	for i, value := range values[1:] {
		result = g.binary(id+itoa(i), "and", result, value)
	}
	return result
}
func itoa(i int) string {
	if i < 10 {
		return string(rune('0' + i))
	}
	return "x" + itoa(i/10) + itoa(i%10)
}
func ppPort(name, kind, record string) BehaviorPort {
	return BehaviorPort{Name: name, Type: kind, RecordRef: SchedulingProjectRef(record)}
}
func ppAuxPort(name, kind, record string) BehaviorPort {
	return BehaviorPort{Name: name, Type: kind, RecordRef: projectPrepRef(record)}
}
func ppRecord(record string, fields map[string]TypedValue) TypedValue {
	return TypedValue{Type: "record", RecordRef: SchedulingProjectRef(record), Record: fields}
}
func ppAuxRecord(record string, fields map[string]TypedValue) TypedValue {
	return TypedValue{Type: "record", RecordRef: projectPrepRef(record), Record: fields}
}
func ppEmpty(record string) BehaviorBinding {
	return schedulingLiteral(csCollection(SchedulingProjectRef(record), []TypedValue{}))
}
func ppAuxEmpty(record string) BehaviorBinding {
	return schedulingLiteral(csCollection(projectPrepRef(record), []TypedValue{}))
}
func ppSentinelTask() BehaviorBinding {
	fields := map[string]TypedValue{"taskId": schedulingText("")}
	for _, name := range []string{"order", "offset", "wcet", "deadline", "period", "rank", "coreId"} {
		fields[name] = schedulingInteger(0)
	}
	return schedulingLiteral(ppRecord("Task", fields))
}
func projectPrepData() DataContractLock {
	integer := func(name string) DataField { return DataField{Name: name, Type: "integer"} }
	boolean := func(name string) DataField { return DataField{Name: name, Type: "boolean"} }
	c := DataContract{SchemaVersion: 1, ID: "sdl.scheduling.project.preparation", Version: "1.0.0", Name: "Scheduling project preparation accumulators", Author: "SDL Studio contributors", License: "MIT",
		Records: []DataRecord{
			{Name: "DuplicateCounts", Fields: []DataField{integer("ids"), integer("orders")}},
			{Name: "Validation", Fields: []DataField{boolean("valid"), boolean("bounded")}},
			{Name: "GcdPair", Fields: []DataField{integer("a"), integer("b")}},
			{Name: "LcmState", Fields: []DataField{integer("h"), boolean("complete")}},
			{Name: "CoreChoice", Fields: []DataField{boolean("found"), integer("coreId"), integer("loadUnits")}},
			{Name: "CoreAudit", Fields: []DataField{integer("count"), boolean("implicit"), boolean("constrained"), boolean("sameOffset"), integer("firstOffset"), integer("maxOffset"), integer("maxDeadline"), integer("totalWcet"), boolean("impossible")}},
			{Name: "PreparationSummary", Fields: []DataField{boolean("anyNegative"), boolean("anyUnsupported"), boolean("allProofs"), boolean("allIntervals"), boolean("requiresSimulation"), integer("count"), boolean("valid")}},
		}, Entities: []DataEntity{}, Relationships: []DataRelationship{}}
	digest, err := DataContractDigest(c)
	if err != nil {
		panic(err)
	}
	return DataContractLock{Contract: c, Digest: digest}
}
func projectPrepRef(record string) *DataTypeRef {
	return collectionSchedulingRef(projectPrepData(), record)
}
func ppPackage(id, name, description string, inputs, outputs []BehaviorPort, g projectPrepGraph, bindings map[string]BehaviorBinding) PackageLock {
	p := schedulingPackage("sdl.scheduling.project."+id, name, description)
	p.EvaluationProfile = "collections"
	p.DataContracts = []DataContractLock{SchedulingProjectData(), projectPrepData()}
	p.Behavior = &Behavior{Inputs: inputs, Outputs: outputs, Nodes: g.nodes, Bindings: bindings}
	return schedulingLock(p)
}
func ppBundle(root PackageLock, deps ...PackageLock) ComponentBundle {
	root.Package.Tests = projectPreparationNativeCases(root.Package.ID)
	unique := []PackageLock{}
	seen := map[string]string{}
	for _, lock := range deps {
		key := lock.Package.ID + "@" + lock.Package.Version
		if digest, ok := seen[key]; ok {
			if digest != lock.Digest {
				panic("conflicting project preparation dependency " + key)
			}
			continue
		}
		seen[key] = lock.Digest
		unique = append(unique, lock)
	}
	return schedulingBundle(root.Package, unique...)
}

func projectTaskParameters() PackageLock {
	g := projectPrepGraph{}
	fields := map[string]BehaviorBinding{}
	valid := []BehaviorBinding{}
	bounded := []BehaviorBinding{}
	for _, name := range []string{"offset", "wcet", "deadline", "period"} {
		fields[name] = g.field(name, name, schedulingInput("item"))
		op := "less_than"
		if name == "offset" || name == "wcet" {
			op = "less_or_equal"
		}
		valid = append(valid, g.binary(name+"Valid", op, csInt(0), fields[name]))
		bounded = append(bounded, g.binary(name+"Bounded", "less_or_equal", fields[name], csInt(SchedulingProjectParameterLimit)))
	}
	id := g.field("id", "taskId", schedulingInput("item"))
	order := g.field("order", "order", schedulingInput("item"))
	valid = append(valid, g.not("named", g.binary("empty", "equal", id, csText(""))), g.binary("positiveOrder", "less_than", csInt(0), order), g.binary("orderInInput", "less_or_equal", order, schedulingInput("count")))
	return ppPackage("task-parameters", "Check project task parameters", "Semantic task validity and the explicit bounded example domain are distinct.", []BehaviorPort{ppPort("item", "record", "Task"), csPort("count", "integer")}, []BehaviorPort{csPort("valid", "boolean"), csPort("bounded", "boolean")}, g, map[string]BehaviorBinding{"valid": g.all("valid", valid...), "bounded": g.all("bounded", bounded...)})
}
func projectDuplicateStep() PackageLock {
	g := projectPrepGraph{}
	id := g.field("id", "taskId", schedulingInput("item"))
	order := g.field("order", "order", schedulingInput("item"))
	fields := map[string]BehaviorBinding{}
	for _, name := range []string{"ids", "orders"} {
		target := schedulingInput("targetId")
		source := id
		if name == "orders" {
			target = schedulingInput("targetOrder")
			source = order
		}
		same := g.binary(name+"Same", "equal", source, target)
		delta := g.selectValue(name+"Delta", same, csInt(1), csInt(0))
		old := g.field(name, name, schedulingInput("value"))
		fields[name] = g.binary(name+"Next", "add", old, delta)
	}
	value := g.record("next", projectPrepRef("DuplicateCounts"), fields)
	return ppPackage("count-identities", "Count task identities and row numbers", "Counts exact task IDs and original row numbers independently.", []BehaviorPort{ppAuxPort("value", "record", "DuplicateCounts"), ppPort("item", "record", "Task"), csPort("targetId", "string"), csPort("targetOrder", "integer")}, []BehaviorPort{ppAuxPort("value", "record", "DuplicateCounts")}, g, map[string]BehaviorBinding{"value": value})
}
func projectValidationBundle() ComponentBundle {
	params, duplicates := projectTaskParameters(), projectDuplicateStep()
	g := projectPrepGraph{}
	id := g.field("id", "taskId", schedulingInput("item"))
	order := g.field("order", "order", schedulingInput("item"))
	g.call("parameters", params, map[string]BehaviorBinding{"item": schedulingInput("item"), "count": schedulingInput("count")})
	initial := schedulingLiteral(ppAuxRecord("DuplicateCounts", map[string]TypedValue{"ids": schedulingInteger(0), "orders": schedulingInteger(0)}))
	counts := g.each("duplicates", duplicates, "fold", SchedulingProjectTaskCapacity, initial, schedulingInput("tasks"), map[string]BehaviorBinding{"targetId": id, "targetOrder": order})
	unique := []BehaviorBinding{}
	for _, name := range []string{"ids", "orders"} {
		count := g.field(name, name, counts)
		unique = append(unique, g.binary(name+"Unique", "equal", count, csInt(1)))
	}
	valid := g.field("oldValid", "valid", schedulingInput("value"))
	bounded := g.field("oldBounded", "bounded", schedulingInput("value"))
	valid = g.all("valid", valid, schedulingOutput("parameters", "valid"), schedulingOutput("duplicates", "completed"), unique[0], unique[1])
	bounded = g.all("bounded", bounded, schedulingOutput("parameters", "bounded"))
	value := g.record("next", projectPrepRef("Validation"), map[string]BehaviorBinding{"valid": valid, "bounded": bounded})
	step := ppPackage("validate-step", "Validate one project task", "Rejects duplicate IDs/orders without confusing operational example bounds with invalid input.", []BehaviorPort{ppAuxPort("value", "record", "Validation"), ppPort("item", "record", "Task"), ppPort("tasks", "collection", "Task"), csPort("count", "integer")}, []BehaviorPort{ppAuxPort("value", "record", "Validation")}, g, map[string]BehaviorBinding{"value": value})
	g = projectPrepGraph{}
	count := g.unary("count", "collection_count", schedulingInput("tasks"))
	nonempty := g.binary("nonempty", "less_than", csInt(0), count)
	initial = schedulingLiteral(ppAuxRecord("Validation", map[string]TypedValue{"valid": schedulingBoolean(true), "bounded": schedulingBoolean(true)}))
	audit := g.each("validate", step, "fold", SchedulingProjectTaskCapacity, initial, schedulingInput("tasks"), map[string]BehaviorBinding{"tasks": schedulingInput("tasks"), "count": count})
	semantic := g.field("semantic", "valid", audit)
	bounded = g.field("bounded", "bounded", audit)
	algorithm := g.field("algorithm", "algorithm", schedulingInput("request"))
	heuristic := g.field("heuristic", "heuristic", schedulingInput("request"))
	sort := g.field("sort", "sortOrder", schedulingInput("request"))
	cores := g.field("cores", "coreCount", schedulingInput("request"))
	// Request option validation is kept in a separate visible helper to keep
	// every editor graph below the thirty-two-node authoring bound.
	request := projectRequestValidation()
	g.call("request", request, map[string]BehaviorBinding{"algorithm": algorithm, "heuristic": heuristic, "sortOrder": sort, "coreCount": cores})
	valid = g.all("valid", semantic, nonempty, schedulingOutput("request", "valid"))
	complete := g.all("complete", schedulingOutput("validate", "completed"), bounded, schedulingOutput("request", "bounded"))
	reason := g.selectValue("semanticReason", valid, csText("valid"), csText("invalid_input"))
	reason = g.selectValue("reason", complete, reason, csText("preparation_capacity_exceeded"))
	root := ppPackage("validate", "Validate scheduling project request", "Semantic validation supports nonnegative offsets/WCET, positive deadlines/periods, exact unique identities, any positive safe-integer requested core count and all three policies. The bounded example accepts 16 tasks and timing parameters <=1000000. All-zero work is certified before any unnecessary hyperperiod calculation.", []BehaviorPort{ppPort("tasks", "collection", "Task"), ppPort("request", "record", "Request")}, []BehaviorPort{csPort("valid", "boolean"), csPort("complete", "boolean"), csPort("reason", "string"), csPort("taskCount", "integer")}, g, map[string]BehaviorBinding{"valid": valid, "complete": complete, "reason": reason, "taskCount": count})
	metadata := projectValidationResult()
	workStep := projectTotalWCETStep()
	safeTasks := g.selectValue("safeTasks", g.all("admitted", valid, complete), schedulingInput("tasks"), ppEmpty("Task"))
	work := g.each("work", workStep, "fold", SchedulingProjectTaskCapacity, csInt(0), safeTasks, nil)
	g.call("result", metadata, map[string]BehaviorBinding{"valid": valid, "complete": complete, "totalWcet": work, "reason": reason})
	root.Package.Behavior.Nodes = g.nodes
	root.Package.Behavior.Outputs = append(root.Package.Behavior.Outputs, csPort("proceed", "boolean"), ppPort("result", "record", "PreparationResult"))
	root.Package.Behavior.Bindings["proceed"] = schedulingOutput("result", "proceed")
	root.Package.Behavior.Bindings["result"] = schedulingOutput("result", "result")
	root.Package.Behavior.Bindings["reason"] = schedulingOutput("result", "reason")
	root = schedulingLock(root.Package)
	return ppBundle(root, params, duplicates, step, request, metadata, workStep, projectStageResult())
}
func projectRequestValidation() PackageLock {
	g := projectPrepGraph{}
	any := func(id, name string, options []string) BehaviorBinding {
		result := g.binary(id+"0", "equal", schedulingInput(name), csText(options[0]))
		for i, option := range options[1:] {
			check := g.binary(id+itoa(i+1), "equal", schedulingInput(name), csText(option))
			result = g.binary(id+"Or"+itoa(i), "or", result, check)
		}
		return result
	}
	algorithm := any("algorithm", "algorithm", []string{"RM", "DM", "EDF"})
	heuristic := any("heuristic", "heuristic", []string{"FF", "NF", "BF", "WF"})
	sort := any("sort", "sortOrder", []string{"DU", "IU"})
	positive := g.binary("positive", "less_than", csInt(0), schedulingInput("coreCount"))
	valid := g.all("valid", algorithm, heuristic, sort, positive)
	return ppPackage("request-options", "Validate project options", "Checks the declared deterministic scheduling and partitioning options. Any positive safe-integer core count is valid; only min(requested cores,task count) cores need materialization.", []BehaviorPort{csPort("algorithm", "string"), csPort("heuristic", "string"), csPort("sortOrder", "string"), csPort("coreCount", "integer")}, []BehaviorPort{csPort("valid", "boolean"), csPort("bounded", "boolean")}, g, map[string]BehaviorBinding{"valid": valid, "bounded": csBool(true)})
}

func projectTotalWCETStep() PackageLock {
	g := projectPrepGraph{}
	c := g.field("c", "wcet", schedulingInput("item"))
	value := g.binary("next", "add", schedulingInput("value"), c)
	return ppPackage("total-wcet-step", "Sum validated task work", "Computes only on fully validated bounded tasks; zero total work needs no hyperperiod or CPU simulation.", []BehaviorPort{csPort("value", "integer"), ppPort("item", "record", "Task")}, []BehaviorPort{csPort("value", "integer")}, g, map[string]BehaviorBinding{"value": value})
}
