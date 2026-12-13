package model

// SchedulingProjectData is separate from the installed two-task and constrained
// collection examples. Its nominal identities are shared by portable project
// preparation, execution and State models.
func SchedulingProjectData() DataContractLock {
	integer := func(names ...string) []DataField {
		fields := []DataField{}
		for _, name := range names {
			fields = append(fields, DataField{Name: name, Type: "integer"})
		}
		return fields
	}
	record := func(name string, fields ...DataField) DataRecord { return DataRecord{Name: name, Fields: fields} }
	s := func(name string) DataField { return DataField{Name: name, Type: "string"} }
	b := func(name string) DataField { return DataField{Name: name, Type: "boolean"} }
	c := DataContract{SchemaVersion: 1, ID: "sdl.scheduling.project", Version: "1.0.0", Name: "Scheduling project contracts",
		Description: "Portable periodic task, independently retained job, partition, proof plan and run-result values. Capacities belong to components, not to these nominal record identities.", Author: "SDL Studio contributors", License: "MIT",
		Records: []DataRecord{
			record("Task", append([]DataField{s("taskId")}, integer("order", "offset", "wcet", "deadline", "period", "rank", "coreId")...)...),
			record("Job", append([]DataField{s("taskId")}, integer("taskOrder", "jobNumber", "coreId", "releaseTime", "absoluteDeadline", "remainingTime", "period", "relativeDeadline")...)...),
			record("Core", integer("coreId", "loadUnits")...),
			record("Request", s("algorithm"), DataField{Name: "coreCount", Type: "integer"}, s("heuristic"), s("sortOrder")),
			record("Interval", append([]DataField{b("supported"), b("complete"), b("requiresSimulation")}, append(integer("coreId", "start", "end", "origin"), s("method"), s("reason"))...)...),
			record("RunStatus", append([]DataField{b("initialized"), b("stopped"), b("deadlineMiss"), s("status"), {Name: "exitCode", Type: "integer"}, b("simulationUsed")}, append(integer("firstMissTime", "missCoreId"), s("missTaskId"), DataField{Name: "missJobNumber", Type: "integer"}, s("message"))...)...),
			record("Analysis", DataField{Name: "coreId", Type: "integer"}, s("status"), b("complete"), DataField{Name: "taskOrder", Type: "integer"}, DataField{Name: "responseTime", Type: "integer"}, DataField{Name: "iterations", Type: "integer"}, s("reason")),
			record("PreparationResult", s("status"), DataField{Name: "exitCode", Type: "integer"}, b("complete"), b("simulationRequired"), s("reason")),
		},
		Entities: []DataEntity{{Name: "Tasks", Record: "Task", PrimaryKey: []string{"taskId"}, UniqueKeys: [][]string{{"order"}}}, {Name: "Jobs", Record: "Job", PrimaryKey: []string{"taskId", "jobNumber"}, UniqueKeys: [][]string{}}, {Name: "Cores", Record: "Core", PrimaryKey: []string{"coreId"}, UniqueKeys: [][]string{}}, {Name: "Intervals", Record: "Interval", PrimaryKey: []string{"coreId"}, UniqueKeys: [][]string{}}}, Relationships: []DataRelationship{}}
	digest, err := DataContractDigest(c)
	if err != nil {
		panic(err)
	}
	return DataContractLock{Contract: c, Digest: digest}
}

func SchedulingProjectRef(record string) *DataTypeRef {
	return collectionSchedulingRef(SchedulingProjectData(), record)
}

func SchedulingProjectRecord(record string, values map[string]TypedValue) TypedValue {
	return TypedValue{Type: "record", RecordRef: SchedulingProjectRef(record), Record: values}
}

func SchedulingProjectCollection(record string, values ...TypedValue) TypedValue {
	if values == nil {
		values = []TypedValue{}
	}
	return csCollection(SchedulingProjectRef(record), values)
}
