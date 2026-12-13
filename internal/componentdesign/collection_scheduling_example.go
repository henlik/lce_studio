package componentdesign

import (
	"encoding/json"

	"software-studio/internal/model"
)

// CollectionSchedulingDocument is an explicit importable reference workspace.
// It never installs packages or replaces a browser document on its own.
func CollectionSchedulingDocument(example model.StateExample) Document {
	root := Definition{ID: "sdl.examples.collection-scheduling", Version: "1.0.0", Name: "Collection RM/DM scheduling",
		Description: "A collection-based fixed-priority scheduling experiment. Add task records to the initializer, choose RM or DM, and inspect recorded execution. The checked example capacity is 1–16 synchronous independent tasks with constrained deadlines on one processor.",
		Ports:       []Port{}, Aspects: []Aspect{}, Children: []Child{}, Connections: []Connection{}}
	for _, lock := range example.Machine.Machine.DataContracts {
		rows := map[string][]map[string]model.TypedValue{}
		for _, entity := range lock.Contract.Entities {
			rows[entity.Name] = []map[string]model.TypedValue{}
		}
		if lock.Contract.ID == model.CollectionSchedulingTaskData().Contract.ID && len(example.Scenario.Steps) > 0 {
			var initial model.TypedValue
			for _, slot := range example.Machine.Machine.State {
				if slot.Name == "tasks" {
					initial = slot.Initial
				}
			}
			if len(example.Scenario.Instances) > 0 {
				if override, ok := example.Scenario.Instances[0].Initial["tasks"]; ok {
					initial = override
				}
			}
			if tasks := initial.Collection; tasks != nil {
				for _, item := range *tasks {
					rows["Tasks"] = append(rows["Tasks"], item.Record)
				}
			}
		}
		slot := "runtimeData"
		if lock.Contract.ID == model.CollectionSchedulingTaskData().Contract.ID {
			slot = "taskData"
		}
		body, _ := json.Marshal(map[string]any{"contract": lock, "fixture": model.DataFixture{Name: lock.Contract.Name, Rows: rows}})
		root.Aspects = append(root.Aspects, Aspect{Slot: slot, Kind: "data", Body: body})
	}
	body, _ := json.Marshal(map[string]any{"machine": example.Machine, "scenario": example.Scenario})
	root.Aspects = append(root.Aspects, Aspect{Slot: "state", Kind: "state", Body: body})
	doc := Document{SchemaVersion: 1, Root: root.ID, Definitions: []Definition{root}}
	bundles := model.ExampleCollectionSchedulingBundles()
	bundles = append(bundles, model.ExampleCollectionSchedulingAnalysisBundles()...)
	for _, bundle := range bundles {
		var p model.ComponentPackage
		dependencies := []model.PackageLock{}
		for _, lock := range bundle.Packages {
			if lock.Package.ID == bundle.Root.PackageID && lock.Package.Version == bundle.Root.Version {
				p = lock.Package
			} else {
				dependencies = append(dependencies, lock)
			}
		}
		definition := Definition{ID: p.ID + ".design", Version: p.Version, Name: p.Name, Description: p.Description,
			Ports: []Port{}, Aspects: []Aspect{}, Children: []Child{}, Connections: []Connection{}, Tests: p.Tests}
		for _, group := range []struct {
			direction, boundary string
			ports               []model.BehaviorPort
		}{{"input", "inputs", p.Behavior.Inputs}, {"output", "outputs", p.Behavior.Outputs}} {
			for _, port := range group.ports {
				definition.Ports = append(definition.Ports, Port{Name: port.Name, Direction: group.direction, Type: port.Type, RecordRef: port.RecordRef,
					Binding: &Endpoint{Slot: "calculation", Interface: group.boundary, Port: port.Name}})
			}
		}
		body, _ := json.Marshal(map[string]any{"package": p, "dependencies": dependencies})
		definition.Aspects = append(definition.Aspects, Aspect{Slot: "calculation", Kind: "component", Body: body})
		doc.Definitions = append(doc.Definitions, definition)
	}
	return doc
}
