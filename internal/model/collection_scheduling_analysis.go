package model

const CollectionSchedulingAnalysisCapacity = 16
const CollectionSchedulingAnalysisIterations = 16

// CollectionSchedulingAnalysisData is independent of both the shared input
// contract and older two-task definitions. Its records carry bounded fold work
// and per-task analytical evidence, never CPU execution state.
func CollectionSchedulingAnalysisData() DataContractLock {
	c := DataContract{SchemaVersion: 1, ID: "sdl.scheduling.analysis", Version: "1.0.0", Name: "Task collection analytical results",
		Description: "Scalar fold accumulators and per-task fixed-priority response bounds. A response after a deadline crossing or an incomplete recurrence is not advertised as an exact response time.", Author: "SDL Studio contributors", License: "MIT",
		Records: []DataRecord{
			{Name: "InterferenceSum", Fields: []DataField{{Name: "sum", Type: "integer"}, {Name: "index", Type: "integer"}}},
			{Name: "ResponseResult", Fields: []DataField{{Name: "taskId", Type: "string"}, {Name: "order", Type: "integer"}, {Name: "wcet", Type: "integer"}, {Name: "deadline", Type: "integer"}, {Name: "period", Type: "integer"}, {Name: "priority", Type: "integer"}, {Name: "responseTime", Type: "integer"}, {Name: "iterations", Type: "integer"}, {Name: "status", Type: "string"}, {Name: "analysisComplete", Type: "boolean"}}},
			{Name: "ResponseAggregate", Fields: []DataField{{Name: "anyMiss", Type: "boolean"}, {Name: "allComplete", Type: "boolean"}}},
		}, Entities: []DataEntity{{Name: "ResponseResults", Record: "ResponseResult", PrimaryKey: []string{"taskId"}, UniqueKeys: [][]string{}}}, Relationships: []DataRelationship{}}
	digest, err := DataContractDigest(c)
	if err != nil {
		panic(err)
	}
	return DataContractLock{Contract: c, Digest: digest}
}

type collectionAnalysisGraph struct{ schedulingGraph }

func (g *collectionAnalysisGraph) get(id string, source BehaviorBinding, field string) BehaviorBinding {
	g.add(BehaviorNode{ID: id, Op: "record_get", Field: field, Inputs: map[string]BehaviorBinding{"value": source}})
	return schedulingOutput(id, "result")
}
func (g *collectionAnalysisGraph) unary(id, op string, value BehaviorBinding) BehaviorBinding {
	g.add(BehaviorNode{ID: id, Op: op, Inputs: map[string]BehaviorBinding{"value": value}})
	return schedulingOutput(id, "result")
}
func (g *collectionAnalysisGraph) make(id string, ref *DataTypeRef, fields map[string]BehaviorBinding) BehaviorBinding {
	g.add(BehaviorNode{ID: id, Op: "record_make", RecordRef: ref, Inputs: fields})
	return schedulingOutput(id, "result")
}
func (g *collectionAnalysisGraph) repeat(id string, step PackageLock, mode, trace string, inputs map[string]BehaviorBinding) {
	g.call(id, step, inputs)
	limit := CollectionSchedulingAnalysisCapacity
	if mode == "until" {
		limit = CollectionSchedulingAnalysisIterations
	}
	g.nodes[len(g.nodes)-1].Iteration = &BehaviorIteration{Mode: mode, MaxIterations: limit, Trace: trace}
}
func collectionAnalysisPackage(id, name, description string, task, data DataContractLock) ComponentPackage {
	p := schedulingPackage(id, name, description)
	p.EvaluationProfile = "collections"
	p.DataContracts = []DataContractLock{task, data}
	return p
}
func collectionAnalysisRecord(ref *DataTypeRef, fields map[string]TypedValue) TypedValue {
	return TypedValue{Type: "record", RecordRef: ref, Record: fields}
}
func collectionAnalysisValues(ref *DataTypeRef, items ...TypedValue) TypedValue {
	copy := append([]TypedValue{}, items...)
	return TypedValue{Type: "collection", RecordRef: ref, Collection: &copy}
}

// ExampleCollectionSchedulingAnalysisBundles offers a variable-size analytical
// graph. All priority comparisons, interference sums and fixed-point decisions are visible
// portable component operations; the engine has no scheduling-specific kernel.
func ExampleCollectionSchedulingAnalysisBundles() []ComponentBundle {
	task, data := CollectionSchedulingTaskData(), CollectionSchedulingAnalysisData()
	validation := CollectionSchedulingInputValidation()
	var validity PackageLock
	for _, lock := range validation.Packages {
		if lock.Package.ID == validation.Root.PackageID && lock.Package.Version == validation.Root.Version {
			validity = lock
		}
	}
	interference := collectionAnalysisInterference(task, data)
	response := collectionAnalysisResponseStep(task, data, interference)
	perTask := collectionAnalysisTaskResponse(task, data, response)
	aggregate := collectionAnalysisAggregate(task, data)
	root := collectionAnalysisRoot(task, data, validity, perTask, aggregate)
	root.Tests = collectionAnalysisCases(task, data)
	dependencies := append([]PackageLock{}, validation.Packages...)
	dependencies = append(dependencies, interference, response, perTask, aggregate)
	return []ComponentBundle{schedulingBundle(root, dependencies...)}
}

func collectionAnalysisInterference(task, data DataContractLock) PackageLock {
	p := collectionAnalysisPackage("sdl.analysis.collection-interference-step", "Sum higher-priority interference", "One fold step includes ceil(R/Tj)*Cj only for a strictly higher-priority task. RM compares periods; DM compares relative deadlines. Equal priorities are broken by the immutable input order. Preconditions: the complete task collection passed scope validation.", task, data)
	g := collectionAnalysisGraph{}
	sum := g.get("sum", schedulingInput("value"), "sum")
	index := g.get("index", schedulingInput("value"), "index")
	c := g.get("wcet", schedulingInput("item"), "wcet")
	t := g.get("period", schedulingInput("item"), "period")
	d := g.get("deadline", schedulingInput("item"), "deadline")
	priority := g.selectValue("priority", schedulingInput("isDM"), d, t)
	before := g.binary("smallerPriority", "less_than", priority, schedulingInput("targetPriority"))
	equal := g.binary("samePriority", "equal", priority, schedulingInput("targetPriority"))
	earlier := g.binary("earlierInInput", "less_than", index, schedulingInput("targetIndex"))
	tie := g.binary("priorityTie", "and", equal, earlier)
	higher := g.binary("higherPriority", "or", before, tie)
	jobs := g.binary("releasedJobs", "ceil_divide", schedulingInput("response"), t)
	demand := g.binary("demand", "multiply", jobs, c)
	included := g.selectValue("includedDemand", higher, demand, schedulingLiteral(schedulingInteger(0)))
	nextSum := g.binary("nextSum", "add", sum, included)
	nextIndex := g.binary("nextIndex", "add", index, schedulingLiteral(schedulingInteger(1)))
	value := g.make("accumulator", collectionSchedulingRef(data, "InterferenceSum"), map[string]BehaviorBinding{"sum": nextSum, "index": nextIndex})
	p.Behavior = &Behavior{Inputs: []BehaviorPort{{Name: "value", Type: "record", RecordRef: collectionSchedulingRef(data, "InterferenceSum")}, {Name: "item", Type: "record", RecordRef: collectionSchedulingRef(task, "PeriodicTask")}, {Name: "response", Type: "integer"}, {Name: "targetPriority", Type: "integer"}, {Name: "targetIndex", Type: "integer"}, {Name: "isDM", Type: "boolean"}}, Outputs: []BehaviorPort{{Name: "value", Type: "record", RecordRef: collectionSchedulingRef(data, "InterferenceSum")}}, Nodes: g.nodes, Bindings: map[string]BehaviorBinding{"value": value}}
	return schedulingLock(p)
}

func collectionAnalysisResponseStep(task, data DataContractLock, interference PackageLock) PackageLock {
	p := collectionAnalysisPackage("sdl.analysis.collection-response-step", "Collection response-time recurrence", "Calculates Rnext=Ci+sum higher-priority ceil(R/Tj)*Cj. Stops at a fixed point or a deadline crossing, only after the entire validated collection was examined. Preconditions: 1..16 supported tasks and a target index belonging to that collection.", task, data)
	g := collectionAnalysisGraph{}
	initial := collectionAnalysisRecord(collectionSchedulingRef(data, "InterferenceSum"), map[string]TypedValue{"sum": schedulingInteger(0), "index": schedulingInteger(0)})
	g.repeat("interference", interference, "fold", "", map[string]BehaviorBinding{"value": schedulingLiteral(initial), "values": schedulingInput("tasks"), "response": schedulingInput("value"), "targetPriority": schedulingInput("targetPriority"), "targetIndex": schedulingInput("targetIndex"), "isDM": schedulingInput("isDM")})
	sum := g.get("interferenceSum", schedulingOutput("interference", "result"), "sum")
	next := g.binary("nextResponse", "add", schedulingInput("targetC"), sum)
	stable := g.binary("fixedPoint", "equal", next, schedulingInput("value"))
	miss := g.binary("deadlineCrossed", "less_than", schedulingInput("targetD"), next)
	stop := g.binary("stopCondition", "or", stable, miss)
	done := g.binary("completeStop", "and", stop, schedulingOutput("interference", "completed"))
	p.Behavior = &Behavior{Inputs: []BehaviorPort{{Name: "value", Type: "integer"}, {Name: "targetC", Type: "integer"}, {Name: "targetD", Type: "integer"}, {Name: "targetPriority", Type: "integer"}, {Name: "targetIndex", Type: "integer"}, {Name: "tasks", Type: "collection", RecordRef: collectionSchedulingRef(task, "PeriodicTask")}, {Name: "isDM", Type: "boolean"}}, Outputs: []BehaviorPort{{Name: "value", Type: "integer"}, {Name: "done", Type: "boolean"}}, Nodes: g.nodes, Bindings: map[string]BehaviorBinding{"value": next, "done": done}}
	return schedulingLock(p)
}

func collectionAnalysisTaskResponse(task, data DataContractLock, response PackageLock) PackageLock {
	p := collectionAnalysisPackage("sdl.analysis.collection-task-response", "Analyse one task from a collection", "One outer fold step runs at most 16 response-time iterations and appends a per-task result. Results retain input order. The final recurrence value is a bound, not an exact response after deadline crossing or exhaustion.", task, data)
	g := collectionAnalysisGraph{}
	fields := map[string]BehaviorBinding{}
	for _, field := range []string{"taskId", "wcet", "deadline", "period"} {
		fields[field] = g.get(field, schedulingInput("item"), field)
	}
	index := g.unary("taskIndex", "collection_count", schedulingInput("value"))
	// Collection count uses its explicit values input rather than unary value.
	g.nodes[len(g.nodes)-1].Inputs = map[string]BehaviorBinding{"values": schedulingInput("value")}
	priority := g.selectValue("priority", schedulingInput("isDM"), fields["deadline"], fields["period"])
	g.repeat("response", response, "until", "summary", map[string]BehaviorBinding{"value": fields["wcet"], "targetC": fields["wcet"], "targetD": fields["deadline"], "targetPriority": priority, "targetIndex": index, "tasks": schedulingInput("tasks"), "isDM": schedulingInput("isDM")})
	fits := g.binary("meetsDeadline", "less_or_equal", schedulingOutput("response", "result"), fields["deadline"])
	verdict := g.selectValue("deadlineVerdict", fits, schedulingLiteral(schedulingText("schedulable")), schedulingLiteral(schedulingText("unschedulable")))
	status := g.selectValue("boundedVerdict", schedulingOutput("response", "completed"), verdict, schedulingLiteral(schedulingText("inconclusive")))
	result := g.make("taskResult", collectionSchedulingRef(data, "ResponseResult"), map[string]BehaviorBinding{"taskId": fields["taskId"], "order": index, "wcet": fields["wcet"], "deadline": fields["deadline"], "period": fields["period"], "priority": priority, "responseTime": schedulingOutput("response", "result"), "iterations": schedulingOutput("response", "iterations"), "status": status, "analysisComplete": schedulingOutput("response", "completed")})
	g.add(BehaviorNode{ID: "appendResult", Op: "collection_append", Inputs: map[string]BehaviorBinding{"values": schedulingInput("value"), "value": result}})
	ref := collectionSchedulingRef(data, "ResponseResult")
	p.Behavior = &Behavior{Inputs: []BehaviorPort{{Name: "value", Type: "collection", RecordRef: ref}, {Name: "item", Type: "record", RecordRef: collectionSchedulingRef(task, "PeriodicTask")}, {Name: "tasks", Type: "collection", RecordRef: collectionSchedulingRef(task, "PeriodicTask")}, {Name: "isDM", Type: "boolean"}}, Outputs: []BehaviorPort{{Name: "value", Type: "collection", RecordRef: ref}}, Nodes: g.nodes, Bindings: map[string]BehaviorBinding{"value": schedulingOutput("appendResult", "result")}}
	return schedulingLock(p)
}

func collectionAnalysisAggregate(task, data DataContractLock) PackageLock {
	p := collectionAnalysisPackage("sdl.analysis.collection-result-aggregate", "Combine per-task analytical verdicts", "Combines proven deadline failures and completion flags. A proven miss is sufficient for overall unschedulability even if another task exhausted its iteration budget.", task, data)
	g := collectionAnalysisGraph{}
	status := g.get("status", schedulingInput("item"), "status")
	complete := g.get("completed", schedulingInput("item"), "analysisComplete")
	anyMiss := g.get("oldMiss", schedulingInput("value"), "anyMiss")
	allComplete := g.get("oldComplete", schedulingInput("value"), "allComplete")
	miss := g.binary("taskMiss", "equal", status, schedulingLiteral(schedulingText("unschedulable")))
	nextMiss := g.binary("anyMiss", "or", anyMiss, miss)
	nextComplete := g.binary("allComplete", "and", allComplete, complete)
	value := g.make("aggregate", collectionSchedulingRef(data, "ResponseAggregate"), map[string]BehaviorBinding{"anyMiss": nextMiss, "allComplete": nextComplete})
	p.Behavior = &Behavior{Inputs: []BehaviorPort{{Name: "value", Type: "record", RecordRef: collectionSchedulingRef(data, "ResponseAggregate")}, {Name: "item", Type: "record", RecordRef: collectionSchedulingRef(data, "ResponseResult")}}, Outputs: []BehaviorPort{{Name: "value", Type: "record", RecordRef: collectionSchedulingRef(data, "ResponseAggregate")}}, Nodes: g.nodes, Bindings: map[string]BehaviorBinding{"value": value}}
	return schedulingLock(p)
}

func collectionAnalysisRoot(task, data DataContractLock, validity, perTask, aggregate PackageLock) ComponentPackage {
	p := collectionAnalysisPackage("sdl.analysis.collection-response-time", "RM / DM task collection analysis", "Analytical response-time proof for 1..16 independent, fully preemptive synchronous periodic tasks on one processor with zero overhead, positive integer C/D/T <=1000000, D<=T, unique nonempty IDs. policy is RM or DM; ties follow input order. Each task uses at most 16 fixed-point iterations. Unsupported inputs yield no per-task results. A deadline crossing proves unschedulability; an exhausted recurrence stays inconclusive. This is a portable model, not a finite scheduling simulation.", task, data)
	g := collectionAnalysisGraph{}
	g.call("validateTasks", validity, map[string]BehaviorBinding{"tasks": schedulingInput("tasks"), "policy": schedulingInput("policy")})
	count := schedulingOutput("validateTasks", "taskCount")
	supported := schedulingOutput("validateTasks", "supported")
	isDM := g.binary("isDM", "equal", schedulingInput("policy"), schedulingLiteral(schedulingText("DM")))
	emptyTasks := collectionAnalysisValues(collectionSchedulingRef(task, "PeriodicTask"))
	safeTasks := g.selectValue("safeTasks", supported, schedulingInput("tasks"), schedulingLiteral(emptyTasks))
	emptyResults := collectionAnalysisValues(collectionSchedulingRef(data, "ResponseResult"))
	g.repeat("analyseTasks", perTask, "fold", "", map[string]BehaviorBinding{"value": schedulingLiteral(emptyResults), "values": safeTasks, "tasks": safeTasks, "isDM": isDM})
	initialAggregate := collectionAnalysisRecord(collectionSchedulingRef(data, "ResponseAggregate"), map[string]TypedValue{"anyMiss": schedulingBoolean(false), "allComplete": schedulingBoolean(true)})
	g.repeat("aggregate", aggregate, "fold", "summary", map[string]BehaviorBinding{"value": schedulingLiteral(initialAggregate), "values": schedulingOutput("analyseTasks", "result")})
	miss := g.get("provenMiss", schedulingOutput("aggregate", "result"), "anyMiss")
	complete := g.get("allFixedPoints", schedulingOutput("aggregate", "result"), "allComplete")
	traversed := g.binary("allTasksTraversed", "and", schedulingOutput("analyseTasks", "completed"), schedulingOutput("aggregate", "completed"))
	allComplete := g.binary("allComplete", "and", complete, traversed)
	proved := g.binary("proofAvailable", "or", miss, allComplete)
	analysisComplete := g.binary("analysisComplete", "and", supported, proved)
	publicAllComplete := g.binary("allTasksComplete", "and", supported, allComplete)
	boundedStatus := g.selectValue("iterationStatus", allComplete, schedulingLiteral(schedulingText("schedulable")), schedulingLiteral(schedulingText("inconclusive")))
	verdict := g.selectValue("proofStatus", miss, schedulingLiteral(schedulingText("unschedulable")), boundedStatus)
	status := g.selectValue("status", supported, verdict, schedulingLiteral(schedulingText("unsupported")))
	p.Behavior = &Behavior{Inputs: []BehaviorPort{{Name: "tasks", Type: "collection", RecordRef: collectionSchedulingRef(task, "PeriodicTask")}, {Name: "policy", Type: "string"}}, Outputs: []BehaviorPort{{Name: "results", Type: "collection", RecordRef: collectionSchedulingRef(data, "ResponseResult")}, {Name: "status", Type: "string"}, {Name: "supported", Type: "boolean"}, {Name: "analysisComplete", Type: "boolean"}, {Name: "allTasksComplete", Type: "boolean"}, {Name: "taskCount", Type: "integer"}, {Name: "capacity", Type: "integer"}, {Name: "iterationLimit", Type: "integer"}}, Nodes: g.nodes, Bindings: map[string]BehaviorBinding{"results": schedulingOutput("analyseTasks", "result"), "status": status, "supported": supported, "analysisComplete": analysisComplete, "allTasksComplete": publicAllComplete, "taskCount": count, "capacity": schedulingLiteral(schedulingInteger(CollectionSchedulingAnalysisCapacity)), "iterationLimit": schedulingLiteral(schedulingInteger(CollectionSchedulingAnalysisIterations))}}
	return p
}

func collectionAnalysisTaskValue(ref *DataTypeRef, id string, c, d, t, o int64) TypedValue {
	return collectionAnalysisRecord(ref, map[string]TypedValue{"taskId": schedulingText(id), "wcet": schedulingInteger(c), "deadline": schedulingInteger(d), "period": schedulingInteger(t), "offset": schedulingInteger(o)})
}

func collectionAnalysisCases(task, data DataContractLock) []BehaviorCase {
	taskRef, resultRef := collectionSchedulingRef(task, "PeriodicTask"), collectionSchedulingRef(data, "ResponseResult")
	result := func(item TypedValue, order, priority, response, iterations int64, status string) TypedValue {
		return collectionAnalysisRecord(resultRef, map[string]TypedValue{"taskId": item.Record["taskId"], "order": schedulingInteger(order), "wcet": item.Record["wcet"], "deadline": item.Record["deadline"], "period": item.Record["period"], "priority": schedulingInteger(priority), "responseTime": schedulingInteger(response), "iterations": schedulingInteger(iterations), "status": schedulingText(status), "analysisComplete": schedulingBoolean(status != "inconclusive")})
	}
	cases := []BehaviorCase{}
	add := func(name, policy, status string, items, results []TypedValue, allComplete bool) {
		supported := status != "unsupported"
		cases = append(cases, BehaviorCase{Name: name, Inputs: map[string]TypedValue{"tasks": collectionAnalysisValues(taskRef, items...), "policy": schedulingText(policy)}, Expected: map[string]TypedValue{"results": collectionAnalysisValues(resultRef, results...), "status": schedulingText(status), "supported": schedulingBoolean(supported), "analysisComplete": schedulingBoolean(supported && status != "inconclusive"), "allTasksComplete": schedulingBoolean(supported && allComplete), "taskCount": schedulingInteger(int64(len(items))), "capacity": schedulingInteger(CollectionSchedulingAnalysisCapacity), "iterationLimit": schedulingInteger(CollectionSchedulingAnalysisIterations)}})
	}
	a := collectionAnalysisTaskValue(taskRef, "A", 1, 4, 4, 0)
	b := collectionAnalysisTaskValue(taskRef, "B", 3, 6, 6, 0)
	add("One task is analysed without another input slot", "RM", "schedulable", []TypedValue{a}, []TypedValue{result(a, 0, 4, 1, 1, "schedulable")}, true)
	add("Original RM pair", "RM", "schedulable", []TypedValue{a, b}, []TypedValue{result(a, 0, 4, 1, 1, "schedulable"), result(b, 1, 6, 4, 2, "schedulable")}, true)
	a2 := collectionAnalysisTaskValue(taskRef, "A", 2, 4, 4, 0)
	add("RM deadline failure matches the tick witness", "RM", "unschedulable", []TypedValue{a2, b}, []TypedValue{result(a2, 0, 4, 2, 1, "schedulable"), result(b, 1, 6, 7, 2, "unschedulable")}, true)
	x := collectionAnalysisTaskValue(taskRef, "A", 3, 6, 10, 0)
	y := collectionAnalysisTaskValue(taskRef, "B", 2, 4, 20, 0)
	add("RM compares periods", "RM", "unschedulable", []TypedValue{x, y}, []TypedValue{result(x, 0, 10, 3, 1, "schedulable"), result(y, 1, 20, 5, 1, "unschedulable")}, true)
	add("DM compares relative deadlines", "DM", "schedulable", []TypedValue{x, y}, []TypedValue{result(x, 0, 6, 5, 2, "schedulable"), result(y, 1, 4, 2, 1, "schedulable")}, true)
	b1 := collectionAnalysisTaskValue(taskRef, "B", 1, 6, 6, 0)
	c1 := collectionAnalysisTaskValue(taskRef, "C", 1, 12, 12, 0)
	add("Three tasks use the same model", "RM", "schedulable", []TypedValue{a, b1, c1}, []TypedValue{result(a, 0, 4, 1, 1, "schedulable"), result(b1, 1, 6, 2, 2, "schedulable"), result(c1, 2, 12, 3, 2, "schedulable")}, true)
	high := collectionAnalysisTaskValue(taskRef, "H", 19, 20, 20, 0)
	low := collectionAnalysisTaskValue(taskRef, "L", 20, 1000, 1000, 0)
	add("An exhausted response recurrence stays inconclusive", "RM", "inconclusive", []TypedValue{high, low}, []TypedValue{result(high, 0, 20, 19, 1, "schedulable"), result(low, 1, 1000, 324, 16, "inconclusive")}, false)
	for _, n := range []int{8, 16} {
		items, results := []TypedValue{}, []TypedValue{}
		for i := 0; i < n; i++ {
			item := collectionAnalysisTaskValue(taskRef, string(rune('A'+i)), 1, 32, 32, 0)
			iterations := int64(2)
			if i == 0 {
				iterations = 1
			}
			items = append(items, item)
			results = append(results, result(item, int64(i), 32, int64(i+1), iterations, "schedulable"))
		}
		name := "Eight task records"
		if n == 16 {
			name = "Sixteen task records with deterministic ties"
		}
		add(name, "DM", "schedulable", items, results, true)
	}
	add("Empty collection is unsupported", "RM", "unsupported", nil, nil, false)
	add("Duplicate identities are unsupported", "RM", "unsupported", []TypedValue{a, a}, nil, false)
	bad := collectionAnalysisTaskValue(taskRef, "bad", 1, 1, 0, 0)
	add("Invalid periods never reach analytical division", "RM", "unsupported", []TypedValue{bad}, nil, false)
	return cases
}
