package experiment

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"

	"software-studio/internal/model"
)

//go:embed fixtures/scheduling-acceptance.json
var schedulingAcceptanceJSON []byte

// SchedulingProjectExample is an editable, pinned experiment definition. The
// generic experiment interpreter executes its visible portable components and
// State commands; it contains no native scheduler or feasibility algorithm.
func SchedulingProjectExample(ctx context.Context) (SchedulingExample, error) {
	if err := ctx.Err(); err != nil {
		return SchedulingExample{}, err
	}
	stages := map[string]model.ComponentBundle{}
	for _, bundle := range model.SchedulingProjectPreparationBundles() {
		stages[bundle.Root.PackageID] = bundle
	}
	stage := func(name string) model.ComponentBundle { return stages["sdl.scheduling.project."+name] }
	for _, name := range []string{"validate", "partition", "analyse-core", "finalize"} {
		if len(stage(name).Packages) == 0 {
			return SchedulingExample{}, fmt.Errorf("missing portable preparation stage %s", name)
		}
	}
	machine := model.SchedulingProjectMachine()
	var leaf model.ComponentRef
	for _, command := range machine.Machine.Commands {
		if command.Name != "tick" {
			continue
		}
		for _, lock := range command.Decision.Packages {
			if lock.Package.ID == "sdl.scheduling.project.execute-job-unit" {
				leaf = model.ComponentRef{PackageID: lock.Package.ID, Version: lock.Package.Version, Digest: lock.Digest}
			}
		}
	}
	if leaf.PackageID == "" {
		return SchedulingExample{}, fmt.Errorf("project execution leaf is missing")
	}
	integer := func(n int64) model.TypedValue { return model.TypedValue{Type: "integer", Integer: &n} }
	boolean := func(b bool) model.TypedValue { return model.TypedValue{Type: "boolean", Boolean: &b} }
	text := func(s string) model.TypedValue { return model.TypedValue{Type: "string", String: &s} }
	input := func(name string) Binding { return Binding{Input: name} }
	variable := func(name string) Binding { return Binding{Variable: name} }
	literal := func(value model.TypedValue) Binding { return Binding{Literal: &value} }
	field := func(name, key string) Binding { return Binding{Variable: name, Field: key} }
	port := func(name, kind, record string) model.BehaviorPort {
		p := model.BehaviorPort{Name: name, Type: kind}
		if record != "" {
			p.RecordRef = model.SchedulingProjectRef(record)
		}
		return p
	}
	stateVariable := func(name string, value model.TypedValue) Variable {
		return Variable{Name: name, Type: value.Type, RecordRef: value.RecordRef, Initial: value}
	}
	empty := func(record string) model.TypedValue { return model.SchedulingProjectCollection(record) }
	preparationInitial := model.SchedulingProjectRecord("PreparationResult", map[string]model.TypedValue{"status": text("not_prepared"), "exitCode": integer(-1), "complete": boolean(false), "simulationRequired": boolean(false), "reason": text("run validation and preparation")})
	outputs := []model.BehaviorPort{port("status", "string", ""), port("exitCode", "integer", ""), port("complete", "boolean", ""), port("simulationUsed", "boolean", ""), port("firstMissTime", "integer", ""), port("missCoreId", "integer", ""), port("missTaskId", "string", ""), port("missJobNumber", "integer", ""), port("reason", "string", ""), port("assignedTasks", "collection", "Task"), port("cores", "collection", "Core"), port("analyses", "collection", "Analysis"), port("intervals", "collection", "Interval")}
	commonOutputs := func() map[string]Binding {
		return map[string]Binding{"assignedTasks": variable("assignedTasks"), "cores": variable("cores"), "analyses": variable("analyses"), "intervals": variable("intervals")}
	}
	preparationOutputs := commonOutputs()
	for _, name := range []string{"status", "exitCode", "complete", "reason"} {
		preparationOutputs[name] = field("preparationResult", name)
	}
	preparationOutputs["simulationUsed"] = literal(boolean(false))
	preparationOutputs["firstMissTime"] = literal(integer(0))
	preparationOutputs["missCoreId"] = literal(integer(0))
	preparationOutputs["missTaskId"] = literal(text(""))
	preparationOutputs["missJobNumber"] = literal(integer(0))
	simulationOutputs := commonOutputs()
	for _, name := range []string{"status", "exitCode", "simulationUsed", "firstMissTime", "missCoreId", "missTaskId", "missJobNumber"} {
		simulationOutputs[name] = field("runStatus", name)
	}
	simulationOutputs["reason"] = field("runStatus", "message")
	simulationOutputs["complete"] = variable("simulationComplete")
	command := func(name string) Command {
		return Command{Owner: "simulation", Command: name, Inputs: map[string]Binding{}, Assign: map[string]string{"runStatus": "runStatus", "simulationNow": "nextNow", "simulationStopped": "stopped", "simulationComplete": "complete", "commandAccepted": "accepted", "commandReason": "reason"}, RequireCompleteOutput: "complete"}
	}
	definition := Definition{SchemaVersion: 1, ID: "sdl.scheduling.project.experiment", Version: "1.0.0", Name: "Periodic scheduling project", Description: "Complete inspectable preparation and execution: validate Task records; stable exact-utilization FF/NF/BF/WF placement; per-core RM/DM analytical envelopes and EDF utilization shortcuts; course-supported feasibility intervals; retained overlapping Jobs on partitioned cores; first-miss termination; chunked recorded State execution. Missing true-asynchronous arbitrary FTP intervals return code 2. Explicit operational capacities return incomplete, never mathematical infeasibility.", DataContracts: []model.DataContractLock{model.SchedulingProjectData()}, Inputs: []model.BehaviorPort{port("tasks", "collection", "Task"), port("request", "record", "Request")}, Outputs: outputs,
		Variables: []Variable{
			stateVariable("validationProceed", boolean(false)), stateVariable("partitionProceed", boolean(false)), stateVariable("preparationProceed", boolean(false)), stateVariable("preparationComplete", boolean(false)), stateVariable("simulationRequired", boolean(false)),
			stateVariable("assignedTasks", empty("Task")), stateVariable("cores", empty("Core")), stateVariable("hyperperiod", integer(1)), stateVariable("analyses", empty("Analysis")), stateVariable("intervals", empty("Interval")), stateVariable("preparationResult", preparationInitial),
			stateVariable("runStatus", model.SchedulingProjectInitialStatus()), stateVariable("simulationStopped", boolean(false)), stateVariable("simulationComplete", boolean(false)), stateVariable("simulationNow", integer(0)), stateVariable("commandAccepted", boolean(false)), stateVariable("commandReason", text("")),
		}, Entry: "validate", Nodes: []Node{
			{ID: "validate", Name: "Validate task records and options", Kind: "call", Position: model.Position{X: 0, Y: 0}, Call: &Call{Bundle: stage("validate"), Inputs: map[string]Binding{"tasks": input("tasks"), "request": input("request")}, Assign: map[string]string{"validationProceed": "proceed", "preparationResult": "result"}}, Branch: &Branch{Variable: "validationProceed", Then: "partition", Else: "endPreparation"}},
			{ID: "partition", Name: "Rank and partition tasks", Kind: "call", Position: model.Position{X: 340, Y: 0}, Call: &Call{Bundle: stage("partition"), Inputs: map[string]Binding{"tasks": input("tasks"), "request": input("request")}, Assign: map[string]string{"assignedTasks": "assignedTasks", "cores": "cores", "hyperperiod": "hyperperiod", "partitionProceed": "proceed", "preparationResult": "result"}}, Branch: &Branch{Variable: "partitionProceed", Then: "analyseCores", Else: "endPreparation"}},
			{ID: "analyseCores", Name: "Analyse and plan each assigned core", Kind: "foreach", Position: model.Position{X: 680, Y: 0}, ForEach: &ForEach{Values: variable("cores"), ItemInput: "core", Call: Call{Bundle: stage("analyse-core"), Inputs: map[string]Binding{"tasks": variable("assignedTasks"), "request": input("request"), "hyperperiod": variable("hyperperiod")}, Assign: map[string]string{}}, Collect: map[string]string{"analyses": "analysis", "intervals": "interval"}}, Next: "finalize"},
			{ID: "finalize", Name: "Choose analytical result or simulation", Kind: "call", Position: model.Position{X: 1020, Y: 0}, Call: &Call{Bundle: stage("finalize"), Inputs: map[string]Binding{"analyses": variable("analyses"), "intervals": variable("intervals")}, Assign: map[string]string{"preparationResult": "result", "simulationRequired": "simulationRequired", "preparationComplete": "complete", "preparationProceed": "proceed"}}, Branch: &Branch{Variable: "preparationProceed", Then: "owner", Else: "endPreparation"}},
			{ID: "owner", Name: "Create the prepared simulation owner", Kind: "owner", Position: model.Position{X: 1020, Y: 220}, Owner: &Owner{ID: "simulation", Machine: machine, Initial: map[string]Binding{"tasks": variable("assignedTasks"), "cores": variable("cores"), "jobs": literal(empty("Job")), "intervals": variable("intervals"), "request": input("request"), "now": literal(integer(0)), "status": literal(model.SchedulingProjectInitialStatus())}}, Next: "initialize"},
			{ID: "initialize", Name: "Initialize eligible job releases", Kind: "command", Position: model.Position{X: 680, Y: 220}, Command: ptrSchedulingCommand(command("initialize")), Next: "simulate"},
			{ID: "simulate", Name: "Execute until first miss or all intervals complete", Kind: "repeat", Position: model.Position{X: 340, Y: 220}, Repeat: &Repeat{Command: command("tick"), Until: "simulationStopped", MaxCommands: 3_000_000}, Next: "endSimulation"},
			{ID: "endPreparation", Name: "Prepared analytical or unsupported result", Kind: "end", Position: model.Position{X: 1360, Y: 0}, Outputs: preparationOutputs},
			{ID: "endSimulation", Name: "Recorded simulation result", Kind: "end", Position: model.Position{X: 0, Y: 220}, Outputs: simulationOutputs},
		}, Timeline: []TimelineMapping{{Owner: "simulation", ClockSlot: "now", Component: leaf, ActivityOutput: "executed", ItemInput: "item", IdentityFields: []string{"taskId", "jobNumber"}, LaneInput: "coreId", StartInput: "now", Duration: 1, ItemSlot: "jobs", ReleaseField: "releaseTime", DeadlineField: "absoluteDeadline", FlagSlot: "status.deadlineMiss"}},
	}
	lock, err := PrepareDefinition(ctx, definition)
	if err != nil {
		return SchedulingExample{}, err
	}
	spec := DelimitedImportSpec{RecordRef: *model.SchedulingProjectRef("Task"), DataContracts: []model.DataContractLock{model.SchedulingProjectData()}, Delimiter: ";", Columns: []string{"offset", "wcet", "deadline", "period"}, GeneratedFields: []GeneratedField{{Field: "taskId", Kind: "row-id", Prefix: "T", Start: 1}, {Field: "order", Kind: "row-number", Start: 1}}, Defaults: map[string]model.TypedValue{"rank": integer(0), "coreId": integer(0)}}
	policyAxis := MatrixAxis{Name: "request.algorithm", Values: []model.TypedValue{text("RM"), text("DM"), text("EDF")}}
	axes := []MatrixAxis{policyAxis, {Name: "request.coreCount", Values: []model.TypedValue{integer(1)}}, {Name: "request.heuristic", Values: []model.TypedValue{text("FF")}}, {Name: "request.sortOrder", Values: []model.TypedValue{text("DU")}}}
	partitionAxes := func(cores ...int64) []MatrixAxis {
		values := []model.TypedValue{}
		for _, core := range cores {
			values = append(values, integer(core))
		}
		return []MatrixAxis{policyAxis, {Name: "request.coreCount", Values: values}, {Name: "request.heuristic", Values: []model.TypedValue{text("FF"), text("NF"), text("BF"), text("WF")}}, {Name: "request.sortOrder", Values: []model.TypedValue{text("DU"), text("IU")}}}
	}
	presets := []MatrixPreset{{Name: "One core · three policies", Description: "Run RM, DM and EDF on one core with FF and DU: 180 supplied-file cases.", Axes: axes}, {Name: "Two-core partition matrix", Description: "Run all three policies with two cores, all four placement heuristics and both utilization orders: 1440 supplied-file cases.", Axes: partitionAxes(2)}, {Name: "Full 1/2/4-core matrix", Description: "Run the complete independent acceptance matrix: 4320 supplied-file requests, including one-core heuristic/order invariance.", Axes: partitionAxes(1, 2, 4)}}
	var acceptance ReferenceSet
	if err := json.Unmarshal(schedulingAcceptanceJSON, &acceptance); err != nil {
		return SchedulingExample{}, fmt.Errorf("decode independent scheduling acceptance: %w", err)
	}
	if len(acceptance.Expectations) != 4320 {
		return SchedulingExample{}, fmt.Errorf("incomplete independent scheduling acceptance matrix")
	}
	return SchedulingExample{Definition: lock, ImportSpec: spec, BaseInputs: map[string]model.TypedValue{"request": model.SchedulingProjectRequestValue("RM", 1, "FF", "DU")}, Axes: axes, Acceptance: &acceptance, Presets: presets, Description: "Import offset;wcet;deadline;period files or a ZIP, then run one request or a declared policy/core/partition matrix. Every scheduling rule remains in editable pinned component graphs. Results retain independent analytical decisions, per-core intervals, committed Job transitions and optional timeline evidence. The independent reference set covers all supplied task sets; changed inputs require their own expectations."}, nil
}

func ptrSchedulingCommand(command Command) *Command { return &command }
