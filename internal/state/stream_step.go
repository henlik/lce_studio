package state

import (
	"fmt"
	"regexp"

	"software-studio/internal/model"
)

var streamName = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_]{0,63}$`)

// Static machine/initial-instance validation has already completed before the
// stream starts. These checks preserve the dynamic StateStep contract.
func (s *Session) validateStreamStep(step model.StateStep) error {
	if s.engine.instances[step.InstanceID] == nil {
		return fmt.Errorf("step must name a declared instance")
	}
	switch step.Kind {
	case "restart":
		if step.CommandID != "" || step.Command != "" || step.ExpectedRevision != nil || step.Inputs != nil || step.Fault != "" {
			return fmt.Errorf("restart permits only kind and instanceId")
		}
		return nil
	case "command":
		if !streamName.MatchString(step.CommandID) {
			return fmt.Errorf("command ID must be a valid local identifier")
		}
		command, ok := s.engine.commands[step.Command]
		if !ok {
			return fmt.Errorf("step must name a declared command")
		}
		if step.ExpectedRevision == nil || *step.ExpectedRevision < 0 || *step.ExpectedRevision > model.MaxBehaviorInteger {
			return fmt.Errorf("expected revision must be a nonnegative safe integer")
		}
		if step.Fault != "" && step.Fault != "before_commit" && step.Fault != "after_commit_before_reply" {
			return fmt.Errorf("unknown commit fault")
		}
		if issues := model.ValidateStateValues(step.Inputs, s.engine.contracts); len(issues) > 0 {
			return fmt.Errorf("command inputs: %s", issues[0].Message)
		}
		if len(step.Inputs) != len(command.Inputs) {
			return fmt.Errorf("every command input must be supplied exactly once")
		}
		for _, port := range command.Inputs {
			value, exists := step.Inputs[port.Name]
			if !exists || port.Type != value.Type || !sameStreamRef(port.RecordRef, value.RecordRef) {
				return fmt.Errorf("command input %s has a different exact type", port.Name)
			}
		}
		return nil
	default:
		return fmt.Errorf("unknown State step kind")
	}
}
