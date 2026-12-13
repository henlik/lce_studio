package model

import "fmt"

// SchedulingAnalysisMaxParameter keeps every eager arithmetic branch of these
// portable examples within the browser-exact integer range. It is an example's
// supported domain, not an engine-wide scheduling or numeric limit.
const SchedulingAnalysisMaxParameter int64 = 1_000_000

// ExampleSchedulingAnalysisBundles returns separate analytical components. They
// do not invoke a native scheduler, replay a finite trace, or install anything.
// Each proof applies only to its explicitly checked two-task scope.
func ExampleSchedulingAnalysisBundles() []ComponentBundle {
	scope := schedulingTaskScope()
	return []ComponentBundle{schedulingResponseTimeExample(scope), schedulingEDFExample(scope)}
}

func schedulingInteger(v int64) TypedValue        { return TypedValue{Type: "integer", Integer: &v} }
func schedulingBoolean(v bool) TypedValue         { return TypedValue{Type: "boolean", Boolean: &v} }
func schedulingText(v string) TypedValue          { return TypedValue{Type: "string", String: &v} }
func schedulingInput(name string) BehaviorBinding { return BehaviorBinding{Input: name} }
func schedulingOutput(node, port string) BehaviorBinding {
	return BehaviorBinding{Node: node, Port: port}
}
func schedulingLiteral(value TypedValue) BehaviorBinding { return BehaviorBinding{Literal: &value} }

func schedulingPackage(id, name, description string) ComponentPackage {
	return ComponentPackage{SchemaVersion: 3, ID: id, Version: "1.0.0", Name: name,
		Description: description, Author: "SDL Studio contributors", License: "MIT", Kernel: "composite",
		Capabilities: []string{"design", "evaluate"}}
}

func schedulingLock(p ComponentPackage) PackageLock {
	digest, err := ComponentDigest(p)
	if err != nil {
		panic(fmt.Sprintf("encode scheduling analysis example: %v", err))
	}
	return PackageLock{Package: p, Digest: digest}
}

func schedulingBundle(p ComponentPackage, dependencies ...PackageLock) ComponentBundle {
	bundle, issues := PrepareComponentBundle(p, dependencies)
	if len(issues) != 0 {
		panic(fmt.Sprintf("invalid portable scheduling analysis example: %+v", issues))
	}
	return bundle
}

type schedulingGraph struct{ nodes []BehaviorNode }

func (g *schedulingGraph) add(node BehaviorNode) {
	i := len(g.nodes)
	node.Position = Position{X: float64(i%4) * 340, Y: float64(i/4) * 200}
	g.nodes = append(g.nodes, node)
}

func (g *schedulingGraph) binary(id, op string, left, right BehaviorBinding) BehaviorBinding {
	g.add(BehaviorNode{ID: id, Op: op, Inputs: map[string]BehaviorBinding{"left": left, "right": right}})
	return schedulingOutput(id, "result")
}

func (g *schedulingGraph) selectValue(id string, condition, yes, no BehaviorBinding) BehaviorBinding {
	g.add(BehaviorNode{ID: id, Op: "select", Inputs: map[string]BehaviorBinding{"condition": condition, "trueValue": yes, "falseValue": no}})
	return schedulingOutput(id, "result")
}

func (g *schedulingGraph) call(id string, component PackageLock, inputs map[string]BehaviorBinding) {
	g.add(BehaviorNode{ID: id, Component: &ComponentRef{PackageID: component.Package.ID, Version: component.Package.Version, Digest: component.Digest}, Inputs: inputs})
}

func schedulingTaskPorts() []BehaviorPort {
	ports := []BehaviorPort{}
	for _, name := range []string{"c1", "d1", "t1", "o1", "c2", "d2", "t2", "o2"} {
		ports = append(ports, BehaviorPort{Name: name, Type: "integer"})
	}
	return ports
}

func schedulingTaskInputs(c1, d1, t1, o1, c2, d2, t2, o2 int64) map[string]TypedValue {
	return map[string]TypedValue{"c1": schedulingInteger(c1), "d1": schedulingInteger(d1), "t1": schedulingInteger(t1), "o1": schedulingInteger(o1),
		"c2": schedulingInteger(c2), "d2": schedulingInteger(d2), "t2": schedulingInteger(t2), "o2": schedulingInteger(o2)}
}

func schedulingTaskScope() PackageLock {
	p := schedulingPackage("sdl.analysis.periodic-task-scope", "Constrained periodic task scope",
		"Checks one synchronous task: offset 0; positive integer C, D and T no greater than 1000000; D <= T. C > D is supported so the analysis can prove a deadline failure.")
	g := schedulingGraph{}
	checks := map[string]BehaviorBinding{}
	for _, name := range []string{"c", "d", "t"} {
		positive := g.binary(name+"Positive", "less_than", schedulingLiteral(schedulingInteger(0)), schedulingInput(name))
		bounded := g.binary(name+"Bounded", "less_or_equal", schedulingInput(name), schedulingLiteral(schedulingInteger(SchedulingAnalysisMaxParameter)))
		checks[name] = g.binary(name+"InRange", "and", positive, bounded)
	}
	synchronous := g.binary("synchronous", "equal", schedulingInput("o"), schedulingLiteral(schedulingInteger(0)))
	constrained := g.binary("constrained", "less_or_equal", schedulingInput("d"), schedulingInput("t"))
	cd := g.binary("cdValid", "and", checks["c"], checks["d"])
	cdt := g.binary("parametersValid", "and", cd, checks["t"])
	scope := g.binary("scopeValid", "and", synchronous, constrained)
	valid := g.binary("valid", "and", cdt, scope)
	p.Behavior = &Behavior{Inputs: []BehaviorPort{{Name: "c", Type: "integer"}, {Name: "d", Type: "integer"}, {Name: "t", Type: "integer"}, {Name: "o", Type: "integer"}},
		Outputs: []BehaviorPort{{Name: "valid", Type: "boolean"}}, Nodes: g.nodes, Bindings: map[string]BehaviorBinding{"valid": valid}}
	return schedulingLock(p)
}

func schedulingResponseStep() PackageLock {
	p := schedulingPackage("sdl.analysis.response-time-step", "Fixed-priority response time step",
		"One portable recurrence step: Rnext = lowC + ceil(R / highT) * highC. Stop at a fixed point or after crossing lowD. Callers must supply a positive highT and bounded nonnegative arithmetic context.")
	g := schedulingGraph{}
	jobs := g.binary("higherJobs", "ceil_divide", schedulingInput("value"), schedulingInput("highT"))
	interference := g.binary("interference", "multiply", jobs, schedulingInput("highC"))
	next := g.binary("nextResponse", "add", schedulingInput("lowC"), interference)
	stable := g.binary("stable", "equal", next, schedulingInput("value"))
	miss := g.binary("pastDeadline", "less_than", schedulingInput("lowD"), next)
	done := g.binary("done", "or", stable, miss)
	p.Behavior = &Behavior{Inputs: []BehaviorPort{{Name: "value", Type: "integer"}, {Name: "highC", Type: "integer"}, {Name: "highT", Type: "integer"}, {Name: "lowC", Type: "integer"}, {Name: "lowD", Type: "integer"}},
		Outputs: []BehaviorPort{{Name: "value", Type: "integer"}, {Name: "done", Type: "boolean"}}, Nodes: g.nodes, Bindings: map[string]BehaviorBinding{"value": next, "done": done}}
	return schedulingLock(p)
}

func schedulingResponseVerdict() PackageLock {
	p := schedulingPackage("sdl.analysis.response-time-verdict", "Response time proof classification",
		"Keeps unsupported input, exhausted iteration budget, a proven deadline failure and a completed schedulability proof distinct. A stopped recurrence is a proof only within the checked task scope.")
	g := schedulingGraph{}
	fits := g.binary("lowerFits", "less_or_equal", schedulingInput("lowerResponse"), schedulingInput("lowD"))
	lower := g.selectValue("lowerVerdict", fits, schedulingLiteral(schedulingText("schedulable")), schedulingLiteral(schedulingText("unschedulable")))
	bounded := g.selectValue("boundedVerdict", schedulingInput("completed"), lower, schedulingLiteral(schedulingText("inconclusive")))
	higher := g.selectValue("higherVerdict", schedulingInput("higherFits"), bounded, schedulingLiteral(schedulingText("unschedulable")))
	status := g.selectValue("status", schedulingInput("supported"), higher, schedulingLiteral(schedulingText("unsupported")))
	complete := g.binary("analysisComplete", "and", schedulingInput("supported"), schedulingInput("completed"))
	p.Behavior = &Behavior{Inputs: []BehaviorPort{{Name: "supported", Type: "boolean"}, {Name: "higherFits", Type: "boolean"}, {Name: "completed", Type: "boolean"}, {Name: "lowerResponse", Type: "integer"}, {Name: "lowD", Type: "integer"}},
		Outputs: []BehaviorPort{{Name: "status", Type: "string"}, {Name: "analysisComplete", Type: "boolean"}}, Nodes: g.nodes,
		Bindings: map[string]BehaviorBinding{"status": status, "analysisComplete": complete}}
	return schedulingLock(p)
}

func schedulingResponseTimeExample(scope PackageLock) ComponentBundle {
	step, verdict := schedulingResponseStep(), schedulingResponseVerdict()
	p := schedulingPackage("sdl.analysis.two-task-response-time", "Two-task RM / DM response time analysis",
		"Analytical proof for two independent, fully preemptive periodic tasks on one processor with zero overhead: synchronous offsets 0, constrained deadlines D <= T, positive integer C/D/T <= 1000000. algorithm is RM or DM; priority ties favor task 1. Iterates the lower-priority response-time recurrence at most 16 times. Status is schedulable, unschedulable, unsupported or inconclusive. lowerResponse is the last recurrence bound, not a claimed exact response after a deadline crossing or budget exhaustion. Unsupported inputs and a higher-task failure use a safe placeholder recurrence; their reported lowerResponse/iterations are 0. This is separate from a finite scheduling simulation.")
	ports := schedulingTaskPorts()
	ports = append(ports, BehaviorPort{Name: "algorithm", Type: "string"})
	g := schedulingGraph{}
	for _, task := range []string{"1", "2"} {
		g.call("task"+task+"Scope", scope, map[string]BehaviorBinding{"c": schedulingInput("c" + task), "d": schedulingInput("d" + task), "t": schedulingInput("t" + task), "o": schedulingInput("o" + task)})
	}
	isRM := g.binary("isRM", "equal", schedulingInput("algorithm"), schedulingLiteral(schedulingText("RM")))
	isDM := g.binary("isDM", "equal", schedulingInput("algorithm"), schedulingLiteral(schedulingText("DM")))
	algorithmOK := g.binary("algorithmSupported", "or", isRM, isDM)
	tasksOK := g.binary("tasksSupported", "and", schedulingOutput("task1Scope", "valid"), schedulingOutput("task2Scope", "valid"))
	supported := g.binary("supported", "and", algorithmOK, tasksOK)
	rmFirst := g.binary("rmTask1First", "less_or_equal", schedulingInput("t1"), schedulingInput("t2"))
	dmFirst := g.binary("dmTask1First", "less_or_equal", schedulingInput("d1"), schedulingInput("d2"))
	first := g.selectValue("task1First", isRM, rmFirst, dmFirst)
	highC := g.selectValue("higherC", first, schedulingInput("c1"), schedulingInput("c2"))
	highD := g.selectValue("higherD", first, schedulingInput("d1"), schedulingInput("d2"))
	highT := g.selectValue("higherT", first, schedulingInput("t1"), schedulingInput("t2"))
	lowC := g.selectValue("lowerC", first, schedulingInput("c2"), schedulingInput("c1"))
	lowD := g.selectValue("lowerD", first, schedulingInput("d2"), schedulingInput("d1"))
	highFits := g.binary("higherFits", "less_or_equal", highC, highD)
	canAnalyze := g.binary("canAnalyzeLower", "and", supported, highFits)
	safeHighC := g.selectValue("safeHigherC", canAnalyze, highC, schedulingLiteral(schedulingInteger(0)))
	safeHighT := g.selectValue("safeHigherT", canAnalyze, highT, schedulingLiteral(schedulingInteger(1)))
	safeLowC := g.selectValue("safeLowerC", canAnalyze, lowC, schedulingLiteral(schedulingInteger(0)))
	safeLowD := g.selectValue("safeLowerD", canAnalyze, lowD, schedulingLiteral(schedulingInteger(0)))
	g.add(BehaviorNode{ID: "response", Component: &ComponentRef{PackageID: step.Package.ID, Version: step.Package.Version, Digest: step.Digest}, Iteration: &BehaviorIteration{Mode: "until", MaxIterations: 16},
		Inputs: map[string]BehaviorBinding{"value": safeLowC, "highC": safeHighC, "highT": safeHighT, "lowC": safeLowC, "lowD": safeLowD}})
	g.call("verdict", verdict, map[string]BehaviorBinding{"supported": supported, "higherFits": highFits, "completed": schedulingOutput("response", "completed"), "lowerResponse": schedulingOutput("response", "result"), "lowD": lowD})
	publicHigh := g.selectValue("reportedHigherResponse", supported, highC, schedulingLiteral(schedulingInteger(0)))
	publicLow := g.selectValue("reportedLowerResponse", canAnalyze, schedulingOutput("response", "result"), schedulingLiteral(schedulingInteger(0)))
	iterations := g.selectValue("reportedIterations", canAnalyze, schedulingOutput("response", "iterations"), schedulingLiteral(schedulingInteger(0)))
	publicFirst := g.binary("reportedPriority", "and", supported, first)
	p.Behavior = &Behavior{Inputs: ports,
		Outputs: []BehaviorPort{{Name: "status", Type: "string"}, {Name: "supported", Type: "boolean"}, {Name: "task1HigherPriority", Type: "boolean"}, {Name: "higherResponse", Type: "integer"}, {Name: "lowerResponse", Type: "integer"}, {Name: "iterations", Type: "integer"}, {Name: "analysisComplete", Type: "boolean"}},
		Nodes:   g.nodes, Bindings: map[string]BehaviorBinding{"status": schedulingOutput("verdict", "status"), "supported": supported, "task1HigherPriority": publicFirst,
			"higherResponse": publicHigh, "lowerResponse": publicLow, "iterations": iterations, "analysisComplete": schedulingOutput("verdict", "analysisComplete")}}
	test := func(name, algorithm string, values map[string]TypedValue, status string, first bool, high, low, iterations int64, complete bool) {
		values["algorithm"] = schedulingText(algorithm)
		p.Tests = append(p.Tests, BehaviorCase{Name: name, Inputs: values, Expected: map[string]TypedValue{
			"status": schedulingText(status), "supported": schedulingBoolean(status != "unsupported"), "task1HigherPriority": schedulingBoolean(first),
			"higherResponse": schedulingInteger(high), "lowerResponse": schedulingInteger(low), "iterations": schedulingInteger(iterations), "analysisComplete": schedulingBoolean(complete)}})
	}
	test("RM baseline has a fixed point", "RM", schedulingTaskInputs(1, 4, 4, 0, 3, 6, 6, 0), "schedulable", true, 1, 4, 2, true)
	test("RM overload crosses the lower deadline", "RM", schedulingTaskInputs(2, 4, 4, 0, 3, 6, 6, 0), "unschedulable", true, 2, 7, 2, true)
	test("RM constrained-deadline priority failure", "RM", schedulingTaskInputs(3, 6, 10, 0, 2, 4, 20, 0), "unschedulable", true, 3, 5, 1, true)
	test("DM changes priority and proves the same set", "DM", schedulingTaskInputs(3, 6, 10, 0, 2, 4, 20, 0), "schedulable", false, 2, 5, 2, true)
	test("Higher-priority execution alone misses its deadline", "RM", schedulingTaskInputs(5, 4, 4, 0, 3, 6, 6, 0), "unschedulable", true, 5, 0, 0, true)
	test("Iteration exhaustion stays inconclusive", "RM", schedulingTaskInputs(19, 20, 20, 0, 20, 1000, 1000, 0), "inconclusive", true, 19, 324, 16, false)
	test("Offsets outside the analytical scope", "RM", schedulingTaskInputs(1, 4, 4, 1, 3, 6, 6, 0), "unsupported", false, 0, 0, 0, false)
	test("Arbitrary deadlines outside the analytical scope", "RM", schedulingTaskInputs(1, 5, 4, 0, 3, 6, 6, 0), "unsupported", false, 0, 0, 0, false)
	test("Zero period is classified without dividing by zero", "RM", schedulingTaskInputs(1, 4, 0, 0, 3, 6, 6, 0), "unsupported", false, 0, 0, 0, false)
	test("Unsupported algorithm is not a schedulability verdict", "EDF", schedulingTaskInputs(1, 4, 4, 0, 3, 6, 6, 0), "unsupported", false, 0, 0, 0, false)
	return schedulingBundle(p, scope, step, verdict)
}

func schedulingEDFExample(scope PackageLock) ComponentBundle {
	p := schedulingPackage("sdl.analysis.two-task-edf-utilization", "Two-task EDF implicit-deadline analysis",
		"Exact EDF feasibility proof for two independent, fully preemptive periodic tasks on one processor with zero overhead, offsets 0 and implicit deadlines D = T. C/D/T must be positive integers <= 1000000. Compares C1*T2 + C2*T1 <= T1*T2 without floating point. Reports the unreduced utilization numerator and denominator; both are 0 for unsupported input. This analytical proof is separate from a finite trace and does not cover arbitrary deadlines or offsets.")
	g := schedulingGraph{}
	for _, task := range []string{"1", "2"} {
		g.call("task"+task+"Scope", scope, map[string]BehaviorBinding{"c": schedulingInput("c" + task), "d": schedulingInput("d" + task), "t": schedulingInput("t" + task), "o": schedulingInput("o" + task)})
	}
	tasksOK := g.binary("tasksSupported", "and", schedulingOutput("task1Scope", "valid"), schedulingOutput("task2Scope", "valid"))
	implicit1 := g.binary("task1Implicit", "equal", schedulingInput("d1"), schedulingInput("t1"))
	implicit2 := g.binary("task2Implicit", "equal", schedulingInput("d2"), schedulingInput("t2"))
	implicit := g.binary("implicitDeadlines", "and", implicit1, implicit2)
	supported := g.binary("supported", "and", tasksOK, implicit)
	c1 := g.selectValue("safeC1", supported, schedulingInput("c1"), schedulingLiteral(schedulingInteger(0)))
	c2 := g.selectValue("safeC2", supported, schedulingInput("c2"), schedulingLiteral(schedulingInteger(0)))
	t1 := g.selectValue("safeT1", supported, schedulingInput("t1"), schedulingLiteral(schedulingInteger(1)))
	t2 := g.selectValue("safeT2", supported, schedulingInput("t2"), schedulingLiteral(schedulingInteger(1)))
	demand1 := g.binary("task1Demand", "multiply", c1, t2)
	demand2 := g.binary("task2Demand", "multiply", c2, t1)
	numerator := g.binary("utilizationNumerator", "add", demand1, demand2)
	denominator := g.binary("capacity", "multiply", t1, t2)
	fits := g.binary("fits", "less_or_equal", numerator, denominator)
	verdict := g.selectValue("verdict", fits, schedulingLiteral(schedulingText("schedulable")), schedulingLiteral(schedulingText("unschedulable")))
	status := g.selectValue("status", supported, verdict, schedulingLiteral(schedulingText("unsupported")))
	publicDenominator := g.selectValue("reportedDenominator", supported, denominator, schedulingLiteral(schedulingInteger(0)))
	p.Behavior = &Behavior{Inputs: schedulingTaskPorts(), Outputs: []BehaviorPort{{Name: "status", Type: "string"}, {Name: "supported", Type: "boolean"}, {Name: "utilizationNumerator", Type: "integer"}, {Name: "utilizationDenominator", Type: "integer"}, {Name: "analysisComplete", Type: "boolean"}},
		Nodes: g.nodes, Bindings: map[string]BehaviorBinding{"status": status, "supported": supported, "utilizationNumerator": numerator, "utilizationDenominator": publicDenominator, "analysisComplete": supported}}
	test := func(name string, values map[string]TypedValue, status string, numerator, denominator int64) {
		p.Tests = append(p.Tests, BehaviorCase{Name: name, Inputs: values, Expected: map[string]TypedValue{"status": schedulingText(status), "supported": schedulingBoolean(status != "unsupported"),
			"utilizationNumerator": schedulingInteger(numerator), "utilizationDenominator": schedulingInteger(denominator), "analysisComplete": schedulingBoolean(status != "unsupported")}})
	}
	test("Baseline utilization below one", schedulingTaskInputs(1, 4, 4, 0, 3, 6, 6, 0), "schedulable", 18, 24)
	test("EDF accepts full utilization that RM misses", schedulingTaskInputs(2, 4, 4, 0, 3, 6, 6, 0), "schedulable", 24, 24)
	test("Utilization above one is infeasible", schedulingTaskInputs(2, 4, 4, 0, 4, 6, 6, 0), "unschedulable", 28, 24)
	test("Constrained nonimplicit deadlines need another analysis", schedulingTaskInputs(1, 3, 4, 0, 3, 6, 6, 0), "unsupported", 0, 0)
	test("Offsets outside the analytical scope", schedulingTaskInputs(1, 4, 4, 1, 3, 6, 6, 0), "unsupported", 0, 0)
	test("Zero period is unsupported", schedulingTaskInputs(1, 4, 0, 0, 3, 6, 6, 0), "unsupported", 0, 0)
	return schedulingBundle(p, scope)
}
