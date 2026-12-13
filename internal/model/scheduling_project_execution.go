package model

import "fmt"

const SchedulingProjectMaxTasks = 16
const SchedulingProjectMaxCores = 16
const SchedulingProjectMaxJobs = 64
const SchedulingProjectMaxParameter int64 = 1_000_000
const SchedulingProjectMaxTime int64 = MaxBehaviorInteger - SchedulingProjectMaxParameter

// Every scheduling decision below is an ordinary portable component graph.
// The behavior evaluator knows only generic arithmetic, records and iteration.
type spGraph struct {
	nodes []BehaviorNode
	next  int
}

func (g *spGraph) node(n BehaviorNode, output string) BehaviorBinding {
	g.next++
	n.ID = fmt.Sprintf("n%d", g.next)
	n.Position = Position{X: float64((g.next-1)%4) * 340, Y: float64((g.next-1)/4) * 200}
	g.nodes = append(g.nodes, n)
	return schedulingOutput(n.ID, output)
}
func (g *spGraph) op(op string, inputs map[string]BehaviorBinding) BehaviorBinding {
	return g.node(BehaviorNode{Op: op, Inputs: inputs}, "result")
}
func (g *spGraph) get(value BehaviorBinding, field string) BehaviorBinding {
	return g.node(BehaviorNode{Op: "record_get", Field: field, Inputs: map[string]BehaviorBinding{"value": value}}, "result")
}
func (g *spGraph) binary(op string, a, b BehaviorBinding) BehaviorBinding {
	return g.op(op, map[string]BehaviorBinding{"left": a, "right": b})
}
func (g *spGraph) not(a BehaviorBinding) BehaviorBinding {
	return g.op("not", map[string]BehaviorBinding{"value": a})
}
func (g *spGraph) selectValue(p, a, b BehaviorBinding) BehaviorBinding {
	return g.op("select", map[string]BehaviorBinding{"condition": p, "trueValue": a, "falseValue": b})
}
func (g *spGraph) and(values ...BehaviorBinding) BehaviorBinding {
	if len(values) == 0 {
		return csBool(true)
	}
	v := values[0]
	for _, n := range values[1:] {
		v = g.binary("and", v, n)
	}
	return v
}
func (g *spGraph) or(values ...BehaviorBinding) BehaviorBinding {
	if len(values) == 0 {
		return csBool(false)
	}
	v := values[0]
	for _, n := range values[1:] {
		v = g.binary("or", v, n)
	}
	return v
}
func (g *spGraph) count(v BehaviorBinding) BehaviorBinding {
	return g.op("collection_count", map[string]BehaviorBinding{"values": v})
}
func (g *spGraph) record(name string, fields map[string]BehaviorBinding) BehaviorBinding {
	return g.node(BehaviorNode{Op: "record_make", RecordRef: SchedulingProjectRef(name), Inputs: fields}, "result")
}
func (g *spGraph) append(values, item BehaviorBinding) BehaviorBinding {
	return g.op("collection_append", map[string]BehaviorBinding{"values": values, "value": item})
}
func (g *spGraph) call(p PackageLock, inputs map[string]BehaviorBinding) string {
	v := g.node(BehaviorNode{Component: csRef(p), Inputs: inputs}, "")
	return v.Node
}
func (g *spGraph) fold(p PackageLock, initial, values BehaviorBinding, context map[string]BehaviorBinding, bound int, summary bool) string {
	inputs := map[string]BehaviorBinding{"value": initial, "values": values}
	for k, v := range context {
		inputs[k] = v
	}
	trace := ""
	if summary {
		trace = "summary"
	}
	v := g.node(BehaviorNode{Component: csRef(p), Iteration: &BehaviorIteration{Mode: "fold", MaxIterations: bound, Trace: trace}, Inputs: inputs}, "")
	return v.Node
}
func spIn(name string) BehaviorBinding      { return schedulingInput(name) }
func spOut(id, name string) BehaviorBinding { return schedulingOutput(id, name) }
func spPort(name, kind, record string) BehaviorPort {
	p := BehaviorPort{Name: name, Type: kind}
	if record != "" {
		p.RecordRef = SchedulingProjectRef(record)
	}
	return p
}
func spEmpty(record string) BehaviorBinding {
	return schedulingLiteral(SchedulingProjectCollection(record))
}
func spZero(record string) TypedValue {
	fields := map[string]TypedValue{}
	for _, r := range SchedulingProjectData().Contract.Records {
		if r.Name == record {
			for _, f := range r.Fields {
				switch f.Type {
				case "string":
					fields[f.Name] = schedulingText("")
				case "boolean":
					fields[f.Name] = schedulingBoolean(false)
				default:
					fields[f.Name] = schedulingInteger(0)
				}
			}
		}
	}
	return SchedulingProjectRecord(record, fields)
}
func spFields(g *spGraph, input BehaviorBinding, record string) map[string]BehaviorBinding {
	fields := map[string]BehaviorBinding{}
	for _, r := range SchedulingProjectData().Contract.Records {
		if r.Name == record {
			for _, f := range r.Fields {
				fields[f.Name] = g.get(input, f.Name)
			}
		}
	}
	return fields
}

type spLibrary struct {
	packages []PackageLock
	byName   map[string]PackageLock
}

func (l *spLibrary) add(name, description string, inputs, outputs []BehaviorPort, g *spGraph, bindings map[string]BehaviorBinding) PackageLock {
	if len(g.nodes) > 32 {
		panic(fmt.Sprintf("scheduling project %s has %d nodes", name, len(g.nodes)))
	}
	p := schedulingPackage("sdl.scheduling.project."+name, name, description)
	p.EvaluationProfile = "collections"
	p.DataContracts = []DataContractLock{SchedulingProjectData()}
	p.Behavior = &Behavior{Inputs: inputs, Outputs: outputs, Nodes: g.nodes, Bindings: bindings}
	if name == "initialize" || name == "tick" {
		p.Tests = spDefinitionTests(name)
	}
	lock := schedulingLock(p)
	l.packages = append(l.packages, lock)
	l.byName[name] = lock
	return lock
}
func (l *spLibrary) rangeValue(g *spGraph, value, lower, upper BehaviorBinding) BehaviorBinding {
	n := g.call(l.byName["range"], map[string]BehaviorBinding{"value": value, "lower": lower, "upper": upper})
	return spOut(n, "valid")
}
func (l *spLibrary) active(g *spGraph, core, intervals, now BehaviorBinding) BehaviorBinding {
	n := g.call(l.byName["core-active"], map[string]BehaviorBinding{"coreId": core, "intervals": intervals, "now": now})
	return spOut(n, "active")
}
func (l *spLibrary) appendIf(g *spGraph, values, item, keep BehaviorBinding) BehaviorBinding {
	n := g.call(l.byName["append-if-job"], map[string]BehaviorBinding{"values": values, "item": item, "keep": keep})
	return spOut(n, "values")
}
func spCommonInputs() []BehaviorPort {
	return []BehaviorPort{spPort("tasks", "collection", "Task"), spPort("cores", "collection", "Core"), spPort("jobs", "collection", "Job"), spPort("intervals", "collection", "Interval"), spPort("request", "record", "Request"), csPort("now", "integer"), spPort("status", "record", "RunStatus")}
}
func spCommonOutputs() []BehaviorPort {
	return []BehaviorPort{spPort("newJobs", "collection", "Job"), csPort("nextNow", "integer"), spPort("newStatus", "record", "RunStatus"), csPort("accepted", "boolean"), csPort("complete", "boolean"), csPort("reason", "string"), csPort("stopped", "boolean")}
}

func spBuildLibrary() *spLibrary {
	l := &spLibrary{byName: map[string]PackageLock{}}
	g := &spGraph{}
	valid := g.and(g.binary("less_or_equal", spIn("lower"), spIn("value")), g.binary("less_or_equal", spIn("value"), spIn("upper")))
	l.add("range", "Inclusive scalar resource range.", []BehaviorPort{csPort("value", "integer"), csPort("lower", "integer"), csPort("upper", "integer")}, []BehaviorPort{csPort("valid", "boolean")}, g, map[string]BehaviorBinding{"valid": valid})
	g = &spGraph{}
	a := g.append(spIn("value"), spIn("item"))
	appendStep := l.add("append-job", "Append one independently identified Job.", []BehaviorPort{spPort("value", "collection", "Job"), spPort("item", "record", "Job")}, []BehaviorPort{spPort("value", "collection", "Job")}, g, map[string]BehaviorBinding{"value": a})
	g = &spGraph{}
	singleton := g.append(spEmpty("Job"), spIn("item"))
	items := g.selectValue(spIn("keep"), singleton, spEmpty("Job"))
	fold := g.fold(appendStep, spIn("values"), items, nil, 1, true)
	l.add("append-if-job", "Conditional append performs no callback on the false branch, including at capacity.", []BehaviorPort{spPort("values", "collection", "Job"), spPort("item", "record", "Job"), csPort("keep", "boolean")}, []BehaviorPort{spPort("values", "collection", "Job")}, g, map[string]BehaviorBinding{"values": spOut(fold, "result")})
	g = &spGraph{}
	same := g.binary("equal", g.get(spIn("item"), "coreId"), spIn("coreId"))
	active := g.and(same, g.get(spIn("item"), "requiresSimulation"), g.binary("less_than", spIn("now"), g.get(spIn("item"), "end")))
	v := g.or(spIn("value"), active)
	activeStep := l.add("core-active-step", "Find a core whose simulation interval has not ended.", []BehaviorPort{csPort("value", "boolean"), spPort("item", "record", "Interval"), csPort("coreId", "integer"), csPort("now", "integer")}, []BehaviorPort{csPort("value", "boolean")}, g, map[string]BehaviorBinding{"value": v})
	g = &spGraph{}
	fold = g.fold(activeStep, csBool(false), spIn("intervals"), map[string]BehaviorBinding{"coreId": spIn("coreId"), "now": spIn("now")}, SchedulingProjectMaxCores, true)
	l.add("core-active", "A core is active before its own endpoint; ended snapshots remain frozen.", []BehaviorPort{csPort("coreId", "integer"), spPort("intervals", "collection", "Interval"), csPort("now", "integer")}, []BehaviorPort{csPort("active", "boolean")}, g, map[string]BehaviorBinding{"active": g.and(spOut(fold, "result"), spOut(fold, "completed"))})
	g = &spGraph{}
	active = g.and(g.get(spIn("item"), "requiresSimulation"), g.binary("less_than", spIn("now"), g.get(spIn("item"), "end")))
	v = g.or(spIn("value"), active)
	l.add("any-active-step", "Reduce the set of unfinished simulation intervals.", []BehaviorPort{csPort("value", "boolean"), spPort("item", "record", "Interval"), csPort("now", "integer")}, []BehaviorPort{csPort("value", "boolean")}, g, map[string]BehaviorBinding{"value": v})
	g = &spGraph{}
	diagnostic := g.and(g.get(spIn("item"), "requiresSimulation"), g.binary("equal", g.get(spIn("item"), "method"), csText("bounded_demonstration")))
	v = g.or(spIn("value"), diagnostic)
	l.add("diagnostic-step", "Diagnostic bounds never become project-level feasibility proofs.", []BehaviorPort{csPort("value", "boolean"), spPort("item", "record", "Interval")}, []BehaviorPort{csPort("value", "boolean")}, g, map[string]BehaviorBinding{"value": v})
	spBuildValidation(l)
	spBuildExecutionLeaves(l)
	spBuildProtocol(l)
	return l
}
