package model

func spBuildProtocol(l *spLibrary) {
	g := &spGraph{}
	stopped := g.or(spIn("miss"), g.not(spIn("active")))
	doneStatus := g.selectValue(spIn("initializing"), csText("analytical_complete"), csText("simulated_complete"))
	doneStatus = g.selectValue(spIn("diagnostic"), csText("witness_complete"), doneStatus)
	runningStatus := g.selectValue(spIn("initializing"), csText("initialized"), csText("running"))
	statusText := g.selectValue(spIn("miss"), csText("unschedulable_simulated"), g.selectValue(stopped, doneStatus, runningStatus))
	code := g.selectValue(spIn("diagnostic"), csInt(-1), csInt(0))
	code = g.selectValue(stopped, code, csInt(-1))
	code = g.selectValue(spIn("miss"), csInt(4), code)
	doneMessage := g.selectValue(spIn("initializing"), csText("all assigned cores analytically proved"), csText("all required feasibility intervals completed"))
	doneMessage = g.selectValue(spIn("diagnostic"), csText("bounded diagnostic run completed"), doneMessage)
	runningMessage := g.selectValue(spIn("initializing"), csText("initialized with time-zero releases"), csText("tick committed"))
	message := g.selectValue(spIn("miss"), csText("unfinished job at absolute deadline"), g.selectValue(stopped, doneMessage, runningMessage))
	fields := map[string]BehaviorBinding{"initialized": csBool(true), "stopped": stopped, "deadlineMiss": spIn("miss"), "status": statusText, "exitCode": code, "simulationUsed": g.not(spIn("initializing")), "firstMissTime": g.selectValue(spIn("miss"), spIn("nextNow"), csInt(0)), "missCoreId": g.selectValue(spIn("miss"), g.get(spIn("missJob"), "coreId"), csInt(0)), "missTaskId": g.selectValue(spIn("miss"), g.get(spIn("missJob"), "taskId"), csText("")), "missJobNumber": g.selectValue(spIn("miss"), g.get(spIn("missJob"), "jobNumber"), csInt(0)), "message": message}
	proposal := g.record("RunStatus", fields)
	value := g.selectValue(spIn("accepted"), proposal, spIn("status"))
	l.add("run-status", "Pure protocol status construction; an incomplete or denied command preserves the original owned status.", []BehaviorPort{spPort("status", "record", "RunStatus"), csPort("accepted", "boolean"), csPort("initializing", "boolean"), csPort("nextNow", "integer"), spPort("missJob", "record", "Job"), csPort("miss", "boolean"), csPort("active", "boolean"), csPort("diagnostic", "boolean")}, []BehaviorPort{spPort("status", "record", "RunStatus")}, g, map[string]BehaviorBinding{"status": value})
	g = &spGraph{}
	cfg := g.call(l.byName["valid-configuration"], map[string]BehaviorBinding{"tasks": spIn("tasks"), "cores": spIn("cores"), "intervals": spIn("intervals"), "request": spIn("request")})
	priorStopped := g.get(spIn("status"), "stopped")
	priorMiss := g.get(spIn("status"), "deadlineMiss")
	auditedIntervals := g.selectValue(g.or(priorStopped, priorMiss), spEmpty("Interval"), spIn("intervals"))
	safeJobs := g.selectValue(spOut(cfg, "valid"), spIn("jobs"), spEmpty("Job"))
	jobs := g.call(l.byName["valid-jobs"], map[string]BehaviorBinding{"jobs": safeJobs, "tasks": spIn("tasks"), "intervals": auditedIntervals, "now": spIn("now")})
	complete := g.and(spOut(cfg, "valid"), spOut(jobs, "valid"), l.rangeValue(g, spIn("now"), csInt(0), csInt(SchedulingProjectMaxTime-1)))
	initialized := g.get(spIn("status"), "initialized")
	active := g.fold(l.byName["any-active-step"], csBool(false), spIn("intervals"), map[string]BehaviorBinding{"now": spIn("now")}, SchedulingProjectMaxCores, true)
	ready := g.and(complete, initialized, g.not(priorStopped), g.not(priorMiss), spOut(active, "completed"), spOut(active, "result"))
	reason := g.selectValue(initialized, csText("stopped_or_no_active_core"), csText("not_initialized"))
	reason = g.selectValue(ready, csText("accepted"), reason)
	reason = g.selectValue(complete, reason, csText("resource_limit_or_invalid_owned_state"))
	l.add("tick-admission", "Validate all owned state before entering the executable scheduling pipeline.", spCommonInputs(), []BehaviorPort{csPort("ready", "boolean"), csPort("complete", "boolean"), csPort("reason", "string")}, g, map[string]BehaviorBinding{"ready": ready, "complete": complete, "reason": reason})
	spBuildInitialize(l)
	spBuildTick(l)
}

func spBuildInitialize(l *spLibrary) {
	g := &spGraph{}
	cfg := g.call(l.byName["valid-configuration"], map[string]BehaviorBinding{"tasks": spIn("tasks"), "cores": spIn("cores"), "intervals": spIn("intervals"), "request": spIn("request")})
	fresh := g.and(spOut(cfg, "valid"), g.not(g.get(spIn("status"), "initialized")), g.not(g.get(spIn("status"), "stopped")), g.not(g.get(spIn("status"), "deadlineMiss")), g.binary("equal", spIn("now"), csInt(0)), g.binary("equal", g.count(spIn("jobs")), csInt(0)))
	tasks := g.selectValue(fresh, spIn("tasks"), spEmpty("Task"))
	released := g.fold(l.byName["release-jobs-step"], spEmpty("Job"), tasks, map[string]BehaviorBinding{"intervals": spIn("intervals"), "before": csInt(0), "now": csInt(0)}, SchedulingProjectMaxTasks, true)
	active := g.fold(l.byName["any-active-step"], csBool(false), spIn("intervals"), map[string]BehaviorBinding{"now": csInt(0)}, SchedulingProjectMaxCores, true)
	diagnostic := g.fold(l.byName["diagnostic-step"], csBool(false), spIn("intervals"), nil, SchedulingProjectMaxCores, true)
	complete := g.and(spOut(cfg, "valid"), spOut(released, "completed"), spOut(active, "completed"), spOut(diagnostic, "completed"))
	accepted := g.and(fresh, complete)
	status := g.call(l.byName["run-status"], map[string]BehaviorBinding{"status": spIn("status"), "accepted": accepted, "initializing": csBool(true), "nextNow": spIn("now"), "missJob": schedulingLiteral(spZero("Job")), "miss": csBool(false), "active": spOut(active, "result"), "diagnostic": spOut(diagnostic, "result")})
	reason := g.selectValue(accepted, csText("accepted"), csText("already_initialized_or_invalid_fresh_start"))
	reason = g.selectValue(complete, reason, csText("resource_limit_or_invalid_owned_configuration"))
	newJobs := g.selectValue(accepted, spOut(released, "result"), spIn("jobs"))
	l.add("initialize", "Portable initialization: validate assigned tasks and proof plans, release positive-work time-zero jobs once, and preserve independent job identities.", spCommonInputs(), spCommonOutputs(), g, map[string]BehaviorBinding{"newJobs": newJobs, "nextNow": spIn("now"), "newStatus": spOut(status, "status"), "accepted": accepted, "complete": complete, "reason": reason, "stopped": g.get(spOut(status, "status"), "stopped")})
}

func spBuildTick(l *spLibrary) {
	g := &spGraph{}
	inputs := map[string]BehaviorBinding{}
	for _, p := range spCommonInputs() {
		inputs[p.Name] = spIn(p.Name)
	}
	admission := g.call(l.byName["tick-admission"], inputs)
	ready := spOut(admission, "ready")
	workJobs := g.selectValue(ready, spIn("jobs"), spEmpty("Job"))
	workCores := g.selectValue(ready, spIn("cores"), spEmpty("Core"))
	algorithm := g.get(spIn("request"), "algorithm")
	executed := g.fold(l.byName["execute-core-step"], spEmpty("Job"), workCores, map[string]BehaviorBinding{"jobs": workJobs, "intervals": spIn("intervals"), "now": spIn("now"), "algorithm": algorithm}, SchedulingProjectMaxCores, false)
	updated := g.fold(l.byName["apply-updates-step"], spEmpty("Job"), workJobs, map[string]BehaviorBinding{"updates": spOut(executed, "result")}, SchedulingProjectMaxJobs, true)
	nextNow := g.binary("add", spIn("now"), g.selectValue(ready, csInt(1), csInt(0)))
	missed := g.fold(l.byName["find-miss-step"], schedulingLiteral(spZero("Job")), spOut(updated, "result"), map[string]BehaviorBinding{"intervals": spIn("intervals"), "before": spIn("now"), "now": nextNow}, SchedulingProjectMaxJobs, true)
	hasMiss := g.binary("less_than", csInt(0), g.get(spOut(missed, "result"), "taskOrder"))
	workTasks := g.selectValue(g.and(ready, g.not(hasMiss)), spIn("tasks"), spEmpty("Task"))
	released := g.fold(l.byName["release-jobs-step"], spOut(updated, "result"), workTasks, map[string]BehaviorBinding{"intervals": spIn("intervals"), "before": spIn("now"), "now": nextNow}, SchedulingProjectMaxTasks, true)
	capacity := l.rangeValue(g, g.count(spOut(released, "result")), csInt(0), csInt(SchedulingProjectMaxJobs))
	complete := g.and(spOut(admission, "complete"), spOut(executed, "completed"), spOut(updated, "completed"), spOut(missed, "completed"), spOut(released, "completed"), capacity)
	accepted := g.and(ready, complete)
	active := g.fold(l.byName["any-active-step"], csBool(false), spIn("intervals"), map[string]BehaviorBinding{"now": nextNow}, SchedulingProjectMaxCores, true)
	diagnostic := g.fold(l.byName["diagnostic-step"], csBool(false), spIn("intervals"), nil, SchedulingProjectMaxCores, true)
	status := g.call(l.byName["run-status"], map[string]BehaviorBinding{"status": spIn("status"), "accepted": accepted, "initializing": csBool(false), "nextNow": nextNow, "missJob": spOut(missed, "result"), "miss": hasMiss, "active": spOut(active, "result"), "diagnostic": spOut(diagnostic, "result")})
	l.add("tick", "Portable RM/DM/EDF partitioned scheduling: one global unit, one visible execution per active core, exact endpoint checks, retirement, due releases, first-miss latch and frozen finished-core snapshots.", spCommonInputs(), spCommonOutputs(), g, map[string]BehaviorBinding{"newJobs": g.selectValue(accepted, spOut(released, "result"), spIn("jobs")), "nextNow": g.selectValue(accepted, nextNow, spIn("now")), "newStatus": spOut(status, "status"), "accepted": accepted, "complete": complete, "reason": g.selectValue(complete, spOut(admission, "reason"), csText("resource_limit_or_invalid_owned_state")), "stopped": g.get(spOut(status, "status"), "stopped")})
}

func spBundle(l *spLibrary, name string) ComponentBundle {
	root := l.byName[name]
	byID := map[string]PackageLock{}
	for _, p := range l.packages {
		byID[p.Package.ID] = p
	}
	seen := map[string]bool{}
	deps := []PackageLock{}
	var visit func(PackageLock)
	visit = func(p PackageLock) {
		if seen[p.Package.ID] {
			return
		}
		seen[p.Package.ID] = true
		if p.Package.Behavior != nil {
			for _, node := range p.Package.Behavior.Nodes {
				if node.Component != nil {
					visit(byID[node.Component.PackageID])
				}
			}
		}
		if p.Package.ID != root.Package.ID {
			deps = append(deps, p)
		}
	}
	visit(root)
	return schedulingBundle(root.Package, deps...)
}

func SchedulingProjectInitialize() ComponentBundle { return spBundle(spBuildLibrary(), "initialize") }
func SchedulingProjectTick() ComponentBundle       { return spBundle(spBuildLibrary(), "tick") }
