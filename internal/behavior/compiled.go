package behavior

import (
	"context"
	"encoding/json"
	"fmt"
	"software-studio/internal/model"
)

// Compiled freezes and validates one exact portable bundle for repeated pure
// evaluation. Each invocation still validates typed values, enforces its root
// budget and cancellation, and owns its independent result/evidence.
type Compiled struct{ prepared *preparedBundle }

func Compile(ctx context.Context, bundle model.ComponentBundle) (*Compiled, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if issues := model.ValidateComponentBundle(bundle); len(issues) > 0 {
		return nil, fmt.Errorf("invalid bundle at %s: %s", issues[0].Path, issues[0].Message)
	}
	encoded, err := json.Marshal(bundle)
	if err != nil {
		return nil, err
	}
	var frozen model.ComponentBundle
	if err := json.Unmarshal(encoded, &frozen); err != nil {
		return nil, err
	}
	prepared, err := prepare(ctx, frozen)
	if err != nil {
		return nil, err
	}
	return &Compiled{prepared: prepared}, nil
}

func (c *Compiled) Evaluate(ctx context.Context, inputs map[string]model.TypedValue) (Result, error) {
	return evaluatePrepared(ctx, c.prepared, inputs)
}
