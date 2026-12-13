package model

func projectValidationResult() PackageLock {
	g := projectPrepGraph{}
	stage := projectStageResult()
	g.call("ordinary", stage, map[string]BehaviorBinding{"valid": schedulingInput("valid"), "complete": schedulingInput("complete"), "failed": csBool(false), "reason": schedulingInput("reason")})
	zero := g.binary("zero", "equal", schedulingInput("totalWcet"), csInt(0))
	zero = g.all("zeroProof", zero, schedulingInput("valid"), schedulingInput("complete"))
	certificate := g.record("certificate", SchedulingProjectRef("PreparationResult"), map[string]BehaviorBinding{"status": csText("schedulable"), "exitCode": csInt(0), "complete": csBool(true), "simulationRequired": csBool(false), "reason": csText("zero_work")})
	result := g.selectValue("result", zero, certificate, schedulingOutput("ordinary", "result"))
	proceed := g.binary("proceed", "and", schedulingOutput("ordinary", "proceed"), g.not("notZero", zero))
	reason := g.selectValue("reason", zero, csText("zero_work"), schedulingInput("reason"))
	return ppPackage("validation-result", "Certify zero work before partitioning", "Only a complete valid traversal can establish the all-zero certificate. No utilization denominator or feasibility simulation is needed.", []BehaviorPort{csPort("valid", "boolean"), csPort("complete", "boolean"), csPort("totalWcet", "integer"), csPort("reason", "string")}, []BehaviorPort{csPort("proceed", "boolean"), ppPort("result", "record", "PreparationResult"), csPort("reason", "string")}, g, map[string]BehaviorBinding{"proceed": proceed, "result": result, "reason": reason})
}

func projectStageResult() PackageLock {
	g := projectPrepGraph{}
	notFailed := g.not("notFailed", schedulingInput("failed"))
	proceed := g.all("proceed", schedulingInput("valid"), schedulingInput("complete"), notFailed)
	status := g.selectValue("validation", schedulingInput("valid"), csText("prepared"), csText("invalid_input"))
	status = g.selectValue("partition", schedulingInput("failed"), csText("partition_failed"), status)
	status = g.selectValue("capacity", schedulingInput("complete"), status, csText("inconclusive"))
	terminal := g.all("terminal", schedulingInput("valid"), schedulingInput("complete"), schedulingInput("failed"))
	code := g.selectValue("code", terminal, csInt(1), csInt(-1))
	value := g.record("result", SchedulingProjectRef("PreparationResult"), map[string]BehaviorBinding{"status": status, "exitCode": code, "complete": terminal, "simulationRequired": csBool(false), "reason": schedulingInput("reason")})
	return ppPackage("stage-result", "Describe preparation progress", "A successful intermediate stage permits continuation; it is not yet a schedulability certificate. Capacity failures never become mathematical unsupported results.", []BehaviorPort{csPort("valid", "boolean"), csPort("complete", "boolean"), csPort("failed", "boolean"), csPort("reason", "string")}, []BehaviorPort{csPort("proceed", "boolean"), ppPort("result", "record", "PreparationResult")}, g, map[string]BehaviorBinding{"proceed": proceed, "result": value})
}

var projectSummaryFields = []string{"anyNegative", "anyUnsupported", "allProofs", "allIntervals", "requiresSimulation", "count", "valid"}

func projectSummaryInitial() BehaviorBinding {
	fields := map[string]TypedValue{}
	for _, name := range projectSummaryFields {
		fields[name] = schedulingBoolean(false)
	}
	fields["count"] = schedulingInteger(0)
	for _, name := range []string{"allProofs", "allIntervals", "valid"} {
		fields[name] = schedulingBoolean(true)
	}
	return schedulingLiteral(ppAuxRecord("PreparationSummary", fields))
}
func projectSummaryAnalysisStep() PackageLock {
	g := projectPrepGraph{}
	fields := map[string]BehaviorBinding{}
	for _, name := range projectSummaryFields {
		fields[name] = g.field(name, name, schedulingInput("value"))
	}
	status := g.field("status", "status", schedulingInput("item"))
	complete := g.field("complete", "complete", schedulingInput("item"))
	negative := g.binary("negative", "equal", status, csText("unschedulable"))
	negative = g.binary("provedNegative", "and", negative, complete)
	unsupported := g.binary("unsupported", "equal", status, csText("unsupported"))
	unsupported = g.binary("provedUnsupported", "and", unsupported, complete)
	positive := g.binary("positive", "equal", status, csText("schedulable"))
	positive = g.binary("provedPositive", "and", positive, complete)
	fields["anyNegative"] = g.binary("anyNegativeNext", "or", fields["anyNegative"], negative)
	fields["anyUnsupported"] = g.binary("anyUnsupportedNext", "or", fields["anyUnsupported"], unsupported)
	fields["allProofs"] = g.binary("allProofsNext", "and", fields["allProofs"], positive)
	fields["count"] = g.binary("countNext", "add", fields["count"], csInt(1))
	value := g.record("next", projectPrepRef("PreparationSummary"), fields)
	return ppPackage("analysis-summary-step", "Combine per-core analytical decisions", "A single valid negative proof is decisive even when another core needs simulation.", []BehaviorPort{ppAuxPort("value", "record", "PreparationSummary"), ppPort("item", "record", "Analysis")}, []BehaviorPort{ppAuxPort("value", "record", "PreparationSummary")}, g, map[string]BehaviorBinding{"value": value})
}
func projectSummaryIntervalStep() PackageLock {
	g := projectPrepGraph{}
	fields := map[string]BehaviorBinding{}
	for _, name := range projectSummaryFields {
		fields[name] = g.field(name, name, schedulingInput("value"))
	}
	complete := g.field("complete", "complete", schedulingInput("item"))
	supported := g.field("supported", "supported", schedulingInput("item"))
	requires := g.field("requires", "requiresSimulation", schedulingInput("item"))
	plan := g.binary("plan", "and", complete, supported)
	fields["allIntervals"] = g.binary("allIntervalsNext", "and", fields["allIntervals"], plan)
	fields["requiresSimulation"] = g.binary("requiresNext", "or", fields["requiresSimulation"], requires)
	value := g.record("next", projectPrepRef("PreparationSummary"), fields)
	return ppPackage("interval-summary-step", "Combine per-core interval plans", "Plans are complete only with explicit support and completed calculation. A hand-entered endpoint never replaces its pinned planner provenance.", []BehaviorPort{ppAuxPort("value", "record", "PreparationSummary"), ppPort("item", "record", "Interval")}, []BehaviorPort{ppAuxPort("value", "record", "PreparationSummary")}, g, map[string]BehaviorBinding{"value": value})
}
func projectFinalVerdict() PackageLock {
	g := projectPrepGraph{}
	negative := g.field("negative", "anyNegative", schedulingInput("summary"))
	unsupported := g.field("unsupported", "anyUnsupported", schedulingInput("summary"))
	positive := g.field("positive", "allProofs", schedulingInput("summary"))
	plans := g.field("plans", "allIntervals", schedulingInput("summary"))
	requires := g.field("requires", "requiresSimulation", schedulingInput("summary"))
	valid := schedulingInput("valid")
	canSimulate := g.all("canSimulate", valid, plans, requires)
	status := g.selectValue("plansStatus", canSimulate, csText("ready_to_simulate"), csText("inconclusive"))
	status = g.selectValue("positiveStatus", positive, csText("schedulable"), status)
	status = g.selectValue("unsupportedStatus", unsupported, csText("unsupported"), status)
	status = g.selectValue("negativeStatus", negative, csText("unschedulable_analytical"), status)
	status = g.selectValue("status", valid, status, csText("inconclusive"))
	code := g.selectValue("positiveCode", positive, csInt(0), csInt(-1))
	code = g.selectValue("unsupportedCode", unsupported, csInt(2), code)
	code = g.selectValue("negativeCode", negative, csInt(3), code)
	code = g.selectValue("code", valid, code, csInt(-1))
	complete := g.binary("decidedPositive", "or", positive, unsupported)
	complete = g.binary("decided", "or", complete, negative)
	complete = g.binary("complete", "and", complete, valid)
	proceed := g.all("proceed", canSimulate, g.not("notComplete", complete))
	result := g.record("result", SchedulingProjectRef("PreparationResult"), map[string]BehaviorBinding{"status": status, "exitCode": code, "complete": complete, "simulationRequired": proceed, "reason": status})
	return ppPackage("final-preparation-verdict", "Choose the project preparation route", "Negative analytical proof, unsupported interval, complete positive proof, required simulation and incomplete preparation have separate outcomes.", []BehaviorPort{ppAuxPort("summary", "record", "PreparationSummary"), csPort("valid", "boolean")}, []BehaviorPort{ppPort("result", "record", "PreparationResult"), csPort("simulationRequired", "boolean"), csPort("complete", "boolean"), csPort("proceed", "boolean")}, g, map[string]BehaviorBinding{"result": result, "simulationRequired": proceed, "complete": complete, "proceed": proceed})
}
func projectFinalizationBundle() ComponentBundle {
	analysis := projectSummaryAnalysisStep()
	interval := projectSummaryIntervalStep()
	verdict := projectFinalVerdict()
	countAnalysis := projectCountCoreStep("Analysis")
	countInterval := projectCountCoreStep("Interval")
	structure := projectSummaryStructureStep(countAnalysis, countInterval)
	g := projectPrepGraph{}
	summary := g.each("analyses", analysis, "fold", SchedulingProjectCoreCapacity, projectSummaryInitial(), schedulingInput("analyses"), nil)
	summary = g.each("intervals", interval, "fold", SchedulingProjectCoreCapacity, summary, schedulingInput("intervals"), nil)
	count := g.unary("analysisCount", "collection_count", schedulingInput("analyses"))
	intervalCount := g.unary("intervalCount", "collection_count", schedulingInput("intervals"))
	same := g.binary("sameCount", "equal", count, intervalCount)
	nonempty := g.binary("nonempty", "less_than", csInt(0), count)
	valid := g.all("valid", same, nonempty, schedulingOutput("analyses", "completed"), schedulingOutput("intervals", "completed"))
	structural := g.each("structure", structure, "fold", SchedulingProjectCoreCapacity, csBool(true), schedulingInput("analyses"), map[string]BehaviorBinding{"analyses": schedulingInput("analyses"), "intervals": schedulingInput("intervals"), "count": count})
	valid = g.all("structurallyValid", valid, structural, schedulingOutput("structure", "completed"))
	g.call("verdict", verdict, map[string]BehaviorBinding{"summary": summary, "valid": valid})
	root := ppPackage("finalize", "Finalize project preparation", "Reduces independently pinned per-core proofs and intervals; the coordinator supplies exactly one record of each type per assigned physical core.", []BehaviorPort{ppPort("analyses", "collection", "Analysis"), ppPort("intervals", "collection", "Interval")}, []BehaviorPort{ppPort("result", "record", "PreparationResult"), csPort("simulationRequired", "boolean"), csPort("complete", "boolean"), csPort("proceed", "boolean")}, g, map[string]BehaviorBinding{"result": schedulingOutput("verdict", "result"), "simulationRequired": schedulingOutput("verdict", "simulationRequired"), "complete": schedulingOutput("verdict", "complete"), "proceed": schedulingOutput("verdict", "proceed")})
	return ppBundle(root, analysis, interval, verdict, countAnalysis, countInterval, structure)
}

func projectCountCoreStep(record string) PackageLock {
	g := projectPrepGraph{}
	core := g.field("core", "coreId", schedulingInput("item"))
	same := g.binary("same", "equal", core, schedulingInput("target"))
	delta := g.selectValue("delta", same, csInt(1), csInt(0))
	value := g.binary("next", "add", schedulingInput("value"), delta)
	return ppPackage("count-core-"+record, "Count "+record+" core keys", "Checks exact physical-core key correspondence before aggregate claims.", []BehaviorPort{csPort("value", "integer"), ppPort("item", "record", record), csPort("target", "integer")}, []BehaviorPort{csPort("value", "integer")}, g, map[string]BehaviorBinding{"value": value})
}
func projectSummaryStructureStep(countAnalysis, countInterval PackageLock) PackageLock {
	g := projectPrepGraph{}
	core := g.field("core", "coreId", schedulingInput("item"))
	positive := g.binary("positive", "less_than", csInt(0), core)
	bounded := g.binary("bounded", "less_or_equal", core, schedulingInput("count"))
	a := g.each("analyses", countAnalysis, "fold", SchedulingProjectCoreCapacity, csInt(0), schedulingInput("analyses"), map[string]BehaviorBinding{"target": core})
	i := g.each("intervals", countInterval, "fold", SchedulingProjectCoreCapacity, csInt(0), schedulingInput("intervals"), map[string]BehaviorBinding{"target": core})
	uniqueA := g.binary("uniqueAnalysis", "equal", a, csInt(1))
	uniqueI := g.binary("uniqueInterval", "equal", i, csInt(1))
	value := g.all("valid", schedulingInput("value"), positive, bounded, uniqueA, uniqueI, schedulingOutput("analyses", "completed"), schedulingOutput("intervals", "completed"))
	return ppPackage("summary-structure-step", "Validate per-core summary correspondence", "Requires exactly one Analysis and Interval for each physical core ID 1..n; duplicate or mismatched keys cannot become an aggregate certificate.", []BehaviorPort{csPort("value", "boolean"), ppPort("item", "record", "Analysis"), ppPort("analyses", "collection", "Analysis"), ppPort("intervals", "collection", "Interval"), csPort("count", "integer")}, []BehaviorPort{csPort("value", "boolean")}, g, map[string]BehaviorBinding{"value": value})
}
