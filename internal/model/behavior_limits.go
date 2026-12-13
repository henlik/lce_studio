package model

// BehaviorLimits are explicit per-root evaluation ceilings. A nested package's
// profile never changes the caller's limits or permits implicit escalation.
type BehaviorLimits struct {
	Operations, Invocations, ResultBytes int
}

func BehaviorEvaluationLimits(profile string) BehaviorLimits {
	if profile == "collections" {
		return BehaviorLimits{Operations: 131072, Invocations: 32768, ResultBytes: 8 << 20}
	}
	return BehaviorLimits{Operations: 256, Invocations: 256, ResultBytes: 1 << 20}
}
