package model

import (
	"encoding/json"
	"fmt"
)

const CollectionSchedulingMaxTasks = 16
const CollectionSchedulingMaxTime int64 = 1_000_000

var collectionRuntimeFields = []string{"taskId", "offset", "wcet", "deadline", "period", "order", "jobNumber", "releaseTime", "absoluteDeadline", "remainingTime", "nextRelease"}

type collectionScheduleGraph struct{ schedulingGraph }

func (g *collectionScheduleGraph) unary(id, op string, value BehaviorBinding) BehaviorBinding {
	name := "value"
	if op == "collection_count" {
		name = "values"
	}
	g.add(BehaviorNode{ID: id, Op: op, Inputs: map[string]BehaviorBinding{name: value}})
	return schedulingOutput(id, "result")
}
func (g *collectionScheduleGraph) field(id, name string, value BehaviorBinding) BehaviorBinding {
	g.add(BehaviorNode{ID: id, Op: "record_get", Field: name, Inputs: map[string]BehaviorBinding{"value": value}})
	return schedulingOutput(id, "result")
}
func (g *collectionScheduleGraph) record(id string, ref *DataTypeRef, values map[string]BehaviorBinding) BehaviorBinding {
	g.add(BehaviorNode{ID: id, Op: "record_make", RecordRef: ref, Inputs: values})
	return schedulingOutput(id, "result")
}
func (g *collectionScheduleGraph) fold(id string, step PackageLock, initial, values BehaviorBinding, context map[string]BehaviorBinding, summary bool) {
	bindings := map[string]BehaviorBinding{"value": initial, "values": values}
	for k, v := range context {
		bindings[k] = v
	}
	trace := ""
	if summary {
		trace = "summary"
	}
	g.add(BehaviorNode{ID: id, Component: &ComponentRef{PackageID: step.Package.ID, Version: step.Package.Version, Digest: step.Digest},
		Iteration: &BehaviorIteration{Mode: "fold", MaxIterations: CollectionSchedulingMaxTasks, Trace: trace}, Inputs: bindings})
}
func (g *collectionScheduleGraph) fields(input string) map[string]BehaviorBinding {
	values := map[string]BehaviorBinding{}
	for _, name := range collectionRuntimeFields {
		values[name] = g.field(name, name, schedulingInput(input))
	}
	return values
}

func collectionSchedulePackage(id, name, description string, inputs, outputs []BehaviorPort, g collectionScheduleGraph, bindings map[string]BehaviorBinding, data ...DataContractLock) ComponentPackage {
	p := schedulingPackage("sdl.scheduling."+id, name, description)
	p.EvaluationProfile = "collections"
	p.DataContracts = data
	p.Behavior = &Behavior{Inputs: inputs, Outputs: outputs, Nodes: g.nodes, Bindings: bindings}
	return p
}
func csInt(v int64) BehaviorBinding        { return schedulingLiteral(schedulingInteger(v)) }
func csBool(v bool) BehaviorBinding        { return schedulingLiteral(schedulingBoolean(v)) }
func csText(v string) BehaviorBinding      { return schedulingLiteral(schedulingText(v)) }
func csPort(name, typ string) BehaviorPort { return BehaviorPort{Name: name, Type: typ} }
func csTaskPort(name, typ string) BehaviorPort {
	return BehaviorPort{Name: name, Type: typ, RecordRef: collectionSchedulingRef(CollectionSchedulingTaskData(), "PeriodicTask")}
}
func csRuntimePort(name, typ string) BehaviorPort {
	return BehaviorPort{Name: name, Type: typ, RecordRef: collectionSchedulingRef(CollectionSchedulingRuntimeData(), "RuntimeTask")}
}
func csAuditPort(name string) BehaviorPort {
	return BehaviorPort{Name: name, Type: "record", RecordRef: collectionSchedulingRef(CollectionSchedulingRuntimeData(), "RuntimeAudit")}
}
func csCollection(ref *DataTypeRef, values []TypedValue) TypedValue {
	return TypedValue{Type: "collection", RecordRef: ref, Collection: &values}
}
func csEmptyRuntime() TypedValue {
	return csCollection(collectionSchedulingRef(CollectionSchedulingRuntimeData(), "RuntimeTask"), []TypedValue{})
}
func csEmptyTask() TypedValue {
	return csCollection(collectionSchedulingRef(CollectionSchedulingTaskData(), "PeriodicTask"), []TypedValue{})
}
func csSentinel() TypedValue {
	values := map[string]TypedValue{}
	for _, name := range collectionRuntimeFields {
		values[name] = schedulingInteger(0)
	}
	values["taskId"] = schedulingText("")
	return TypedValue{Type: "record", RecordRef: collectionSchedulingRef(CollectionSchedulingRuntimeData(), "RuntimeTask"), Record: values}
}
func csAuditInitial() TypedValue {
	return TypedValue{Type: "record", RecordRef: collectionSchedulingRef(CollectionSchedulingRuntimeData(), "RuntimeAudit"), Record: map[string]TypedValue{"valid": schedulingBoolean(true), "order": schedulingInteger(0)}}
}
func csRef(lock PackageLock) *ComponentRef {
	return &ComponentRef{PackageID: lock.Package.ID, Version: lock.Package.Version, Digest: lock.Digest}
}
func csBundle(p ComponentPackage, deps ...PackageLock) ComponentBundle {
	return schedulingBundle(p, deps...)
}
func csDependencies(bundles ...ComponentBundle) []PackageLock {
	seen := map[string]bool{}
	result := []PackageLock{}
	for _, bundle := range bundles {
		for _, lock := range bundle.Packages {
			key := lock.Package.ID + "@" + lock.Package.Version
			if !seen[key] {
				seen[key] = true
				result = append(result, lock)
			}
		}
	}
	return result
}

func collectionTaskIdentityStep(runtime bool) PackageLock {
	g := collectionScheduleGraph{}
	id := g.field("taskId", "taskId", schedulingInput("item"))
	same := g.binary("same", "equal", id, schedulingInput("target"))
	delta := g.selectValue("delta", same, csInt(1), csInt(0))
	count := g.binary("count", "add", schedulingInput("value"), delta)
	item := csTaskPort("item", "record")
	data := CollectionSchedulingTaskData()
	suffix := "task"
	if runtime {
		item = csRuntimePort("item", "record")
		data = CollectionSchedulingRuntimeData()
		suffix = "runtime"
	}
	p := collectionSchedulePackage("count-"+suffix+"-identity", "Count exact task identities", "Counts a supplied exact taskId without treating collection position as identity.",
		[]BehaviorPort{csPort("value", "integer"), item, csPort("target", "string")}, []BehaviorPort{csPort("value", "integer")}, g, map[string]BehaviorBinding{"value": count}, data)
	return schedulingLock(p)
}

// CollectionSchedulingInputValidation exposes the same checked task domain to
// reusable execution and analytical collection models.
func CollectionSchedulingInputValidation() ComponentBundle {
	identity, scalarScope := collectionTaskIdentityStep(false), schedulingTaskScope()
	g := collectionScheduleGraph{}
	fields := map[string]BehaviorBinding{}
	for _, name := range []string{"taskId", "offset", "wcet", "deadline", "period"} {
		fields[name] = g.field(name, name, schedulingInput("item"))
	}
	g.call("scope", scalarScope, map[string]BehaviorBinding{"c": fields["wcet"], "d": fields["deadline"], "t": fields["period"], "o": fields["offset"]})
	g.fold("duplicates", identity, csInt(0), schedulingInput("tasks"), map[string]BehaviorBinding{"target": fields["taskId"]}, true)
	unique := g.binary("unique", "equal", schedulingOutput("duplicates", "result"), csInt(1))
	named := g.unary("named", "not", g.binary("empty", "equal", fields["taskId"], csText("")))
	identityOK := g.binary("identityOK", "and", unique, named)
	scopeOK := g.binary("scopeOK", "and", identityOK, schedulingOutput("scope", "valid"))
	valid := g.binary("valid", "and", schedulingInput("value"), scopeOK)
	step := schedulingLock(collectionSchedulePackage("validate-task-step", "Validate one task in the collection", "Checks task parameters and exact unique nonempty identities.",
		[]BehaviorPort{csPort("value", "boolean"), csTaskPort("item", "record"), csTaskPort("tasks", "collection")}, []BehaviorPort{csPort("value", "boolean")}, g, map[string]BehaviorBinding{"value": valid}, CollectionSchedulingTaskData()))
	g = collectionScheduleGraph{}
	count := g.unary("count", "collection_count", schedulingInput("tasks"))
	positive := g.binary("nonempty", "less_than", csInt(0), count)
	bounded := g.binary("bounded", "less_or_equal", count, csInt(CollectionSchedulingMaxTasks))
	countOK := g.binary("countOK", "and", positive, bounded)
	rm := g.binary("rm", "equal", schedulingInput("policy"), csText("RM"))
	dm := g.binary("dm", "equal", schedulingInput("policy"), csText("DM"))
	policyOK := g.binary("policyOK", "or", rm, dm)
	g.fold("tasksValid", step, csBool(true), schedulingInput("tasks"), map[string]BehaviorBinding{"tasks": schedulingInput("tasks")}, true)
	complete := g.binary("complete", "and", schedulingOutput("tasksValid", "completed"), schedulingOutput("tasksValid", "result"))
	validCount := g.binary("validCount", "and", complete, countOK)
	supported := g.binary("supported", "and", validCount, policyOK)
	reason := g.selectValue("taskReason", countOK, csText("unsupported_task_values"), csText("unsupported_task_count"))
	reason = g.selectValue("policyReason", policyOK, reason, csText("unsupported_policy"))
	reason = g.selectValue("reason", supported, csText("supported"), reason)
	p := collectionSchedulePackage("validate-task-collection", "Validate collection scheduling inputs", "Accepts 1–16 independent synchronous tasks with unique nonempty taskId, positive C/D/T <= 1000000, D <= T, and policy RM or DM. C > D is supported and leads to a genuine deadline miss.",
		[]BehaviorPort{csTaskPort("tasks", "collection"), csPort("policy", "string")}, []BehaviorPort{csPort("supported", "boolean"), csPort("reason", "string"), csPort("taskCount", "integer")}, g,
		map[string]BehaviorBinding{"supported": supported, "reason": reason, "taskCount": count}, CollectionSchedulingTaskData())
	return csBundle(p, step, identity, scalarScope)
}

func collectionInitializeStep() PackageLock {
	g := collectionScheduleGraph{}
	fields := map[string]BehaviorBinding{}
	for _, name := range []string{"taskId", "offset", "wcet", "deadline", "period"} {
		fields[name] = g.field(name, name, schedulingInput("item"))
	}
	count := g.unary("count", "collection_count", schedulingInput("value"))
	order := g.binary("order", "add", count, csInt(1))
	values := map[string]BehaviorBinding{"taskId": fields["taskId"], "offset": fields["offset"], "wcet": fields["wcet"], "deadline": fields["deadline"], "period": fields["period"], "order": order,
		"jobNumber": csInt(1), "releaseTime": csInt(0), "absoluteDeadline": fields["deadline"], "remainingTime": fields["wcet"], "nextRelease": fields["period"]}
	item := g.record("runtime", collectionSchedulingRef(CollectionSchedulingRuntimeData(), "RuntimeTask"), values)
	g.add(BehaviorNode{ID: "append", Op: "collection_append", Inputs: map[string]BehaviorBinding{"values": schedulingInput("value"), "value": item}})
	p := collectionSchedulePackage("initialize-task-step", "Initialize one runtime task", "Builds the first job and next-release counter. The caller commits only a fully validated collection.",
		[]BehaviorPort{csRuntimePort("value", "collection"), csTaskPort("item", "record")}, []BehaviorPort{csRuntimePort("value", "collection")}, g,
		map[string]BehaviorBinding{"value": schedulingOutput("append", "result")}, CollectionSchedulingTaskData(), CollectionSchedulingRuntimeData())
	return schedulingLock(p)
}

func collectionSchedulingInitializer() ComponentBundle {
	validation, step := CollectionSchedulingInputValidation(), collectionInitializeStep()
	g := collectionScheduleGraph{}
	g.add(BehaviorNode{ID: "validate", Component: &validation.Root, Inputs: map[string]BehaviorBinding{"tasks": schedulingInput("tasks"), "policy": schedulingInput("policy")}})
	g.fold("initialize", step, schedulingLiteral(csEmptyRuntime()), schedulingInput("tasks"), nil, true)
	uninitialized := g.unary("uninitialized", "not", schedulingInput("initialized"))
	supported := g.binary("supported", "and", schedulingOutput("validate", "supported"), schedulingOutput("initialize", "completed"))
	accepted := g.binary("accepted", "and", supported, uninitialized)
	initialized := g.binary("initialized", "or", schedulingInput("initialized"), accepted)
	values := g.selectValue("values", accepted, schedulingOutput("initialize", "result"), schedulingLiteral(csEmptyRuntime()))
	status := g.selectValue("initialStatus", supported, csText("initialized"), schedulingOutput("validate", "reason"))
	status = g.selectValue("status", uninitialized, status, csText("already_initialized"))
	p := collectionSchedulePackage("initialize-collection", "Initialize RM / DM task collection", "Initializes the runtime collection exactly once from checked task inputs. Invalid task collections produce a denial without committing runtime state.",
		[]BehaviorPort{csTaskPort("tasks", "collection"), csPort("policy", "string"), csPort("initialized", "boolean")},
		[]BehaviorPort{csRuntimePort("runtimeTasks", "collection"), csPort("initialized", "boolean"), csPort("accepted", "boolean"), csPort("status", "string"), csPort("taskCount", "integer")}, g,
		map[string]BehaviorBinding{"runtimeTasks": values, "initialized": initialized, "accepted": accepted, "status": status, "taskCount": schedulingOutput("validate", "taskCount")}, CollectionSchedulingTaskData(), CollectionSchedulingRuntimeData())
	deps := csDependencies(validation)
	deps = append(deps, step)
	return csBundle(p, deps...)
}

// ExampleCollectionSchedulingBundles exposes portable initializer/tick graphs.
// No catalog entry or currently authored workspace is installed or replaced.
func ExampleCollectionSchedulingBundles() []ComponentBundle {
	return []ComponentBundle{collectionSchedulingInitializer(), collectionSchedulingTick()}
}

func collectionCloneExample(example StateExample) StateExample {
	encoded, err := json.Marshal(example)
	if err != nil {
		panic(err)
	}
	var result StateExample
	if err = json.Unmarshal(encoded, &result); err != nil {
		panic(err)
	}
	return result
}

func csMustMachine(machine StateMachine) StateMachineLock {
	issues := ValidateStateMachine(machine)
	if len(issues) != 0 {
		panic(fmt.Sprintf("invalid collection scheduler state: %+v", issues))
	}
	digest, err := StateMachineDigest(machine)
	if err != nil {
		panic(err)
	}
	return StateMachineLock{Machine: machine, Digest: digest}
}
