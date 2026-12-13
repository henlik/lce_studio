package model

// CollectionSchedulingTaskData is a separate nominal contract. Adding runtime
// scheduling records never rewrites the exact data identities used by existing
// manually authored two-task models.
func CollectionSchedulingTaskData() DataContractLock {
	c := DataContract{SchemaVersion: 1, ID: "sdl.scheduling.tasks", Version: "1.0.0", Name: "Periodic scheduling task collections",
		Description: "Task inputs shared by collection-based scheduling models. Execution and analytical components declare their checked capacity and timing assumptions separately.",
		Author:      "SDL Studio contributors", License: "MIT",
		Records:  []DataRecord{{Name: "PeriodicTask", Fields: []DataField{{Name: "taskId", Type: "string"}, {Name: "offset", Type: "integer"}, {Name: "wcet", Type: "integer"}, {Name: "deadline", Type: "integer"}, {Name: "period", Type: "integer"}}}},
		Entities: []DataEntity{{Name: "Tasks", Record: "PeriodicTask", PrimaryKey: []string{"taskId"}, UniqueKeys: [][]string{}}}, Relationships: []DataRelationship{}}
	digest, err := DataContractDigest(c)
	if err != nil {
		panic(err)
	}
	return DataContractLock{Contract: c, Digest: digest}
}

func CollectionSchedulingRuntimeData() DataContractLock {
	c := DataContract{SchemaVersion: 1, ID: "sdl.scheduling.runtime", Version: "1.0.0", Name: "Periodic scheduling runtime collections",
		Description: "One current job per task for bounded synchronous constrained-deadline scheduling. The immutable task order supplies deterministic priority ties.", Author: "SDL Studio contributors", License: "MIT",
		Records:  []DataRecord{{Name: "RuntimeTask", Fields: []DataField{{Name: "taskId", Type: "string"}, {Name: "offset", Type: "integer"}, {Name: "wcet", Type: "integer"}, {Name: "deadline", Type: "integer"}, {Name: "period", Type: "integer"}, {Name: "order", Type: "integer"}, {Name: "jobNumber", Type: "integer"}, {Name: "releaseTime", Type: "integer"}, {Name: "absoluteDeadline", Type: "integer"}, {Name: "remainingTime", Type: "integer"}, {Name: "nextRelease", Type: "integer"}}}},
		Entities: []DataEntity{{Name: "RuntimeTasks", Record: "RuntimeTask", PrimaryKey: []string{"taskId", "jobNumber"}, UniqueKeys: [][]string{}}}, Relationships: []DataRelationship{}}
	c.Records = append(c.Records, DataRecord{Name: "RuntimeAudit", Fields: []DataField{{Name: "valid", Type: "boolean"}, {Name: "order", Type: "integer"}}})
	digest, err := DataContractDigest(c)
	if err != nil {
		panic(err)
	}
	return DataContractLock{Contract: c, Digest: digest}
}

func collectionSchedulingRef(lock DataContractLock, record string) *DataTypeRef {
	return &DataTypeRef{ContractID: lock.Contract.ID, Version: lock.Contract.Version, Digest: lock.Digest, Record: record}
}
