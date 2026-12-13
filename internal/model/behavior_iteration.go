package model

// BehaviorIterationMode resolves the backwards-compatible default for a bounded
// iteration descriptor. A nil descriptor is not an iteration node.
func BehaviorIterationMode(iteration *BehaviorIteration) string {
	if iteration == nil {
		return ""
	}
	if iteration.Mode == "" {
		return "until"
	}
	return iteration.Mode
}

// IterationInterface derives the public node boundary from its pinned step.
// Until carries value through steps returning value and done. Fold substitutes
// one ordered collection input for the step's item record and carries value.
// Every other step input remains fixed context throughout the iteration.
func IterationInterface(node BehaviorNode, step Behavior) ([]BehaviorPort, []BehaviorPort, []ValidationIssue) {
	issues := []ValidationIssue{}
	add := func(message string) { issues = append(issues, ValidationIssue{"iteration", message}) }
	if node.Iteration == nil {
		return step.Inputs, step.Outputs, issues
	}
	inputs := make(map[string]BehaviorPort, len(step.Inputs))
	outputs := make(map[string]BehaviorPort, len(step.Outputs))
	for _, port := range step.Inputs {
		inputs[port.Name] = port
	}
	for _, port := range step.Outputs {
		outputs[port.Name] = port
	}
	value, hasValue := inputs["value"]
	result, hasResult := outputs["value"]
	if !hasValue || !hasResult || !SameBehaviorType(PortBehaviorType(value), PortBehaviorType(result)) {
		add("The step requires input value and output value of exactly the same nominal type.")
	}
	boundary := make([]BehaviorPort, 0, len(step.Inputs))
	switch BehaviorIterationMode(node.Iteration) {
	case "until":
		done, ok := outputs["done"]
		if len(step.Outputs) != 2 || !ok || done.Type != "boolean" || done.RecordRef != nil {
			add("An until step must return exactly value and done:boolean.")
		}
		boundary = append(boundary, step.Inputs...)
	case "fold":
		item, ok := inputs["item"]
		if !ok || item.Type != "record" || item.RecordRef == nil {
			add("A fold step requires an item input with an exact record type.")
		}
		if _, collision := inputs["values"]; collision {
			add("The fold step cannot declare values; this name is reserved for the node's collection input.")
		}
		if len(step.Outputs) != 1 || !hasResult {
			add("A fold step must return exactly value.")
		}
		for _, port := range step.Inputs {
			if port.Name == "item" {
				boundary = append(boundary, BehaviorPort{Name: "values", Type: "collection", RecordRef: item.RecordRef})
			} else {
				boundary = append(boundary, port)
			}
		}
	default:
		add("Iteration mode must be until or fold.")
	}
	value.Name = "result"
	return boundary, []BehaviorPort{value, {Name: "completed", Type: "boolean"}, {Name: "iterations", Type: "integer"}}, issues
}
