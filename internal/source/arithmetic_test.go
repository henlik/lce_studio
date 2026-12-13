package source

import (
	"context"
	"strings"
	"testing"

	"software-studio/internal/behavior"
	"software-studio/internal/model"
)

const exactArithmeticSource = `component "test.exact-arithmetic" version "1.0.0" is
 state value : integer := 0 durable;
 command calculate(left: integer, right: integer) returns(product: integer, quotient: integer, ceiling: integer) is
  accept when true;
  return product := multiply(left, right);
  return quotient := divide(left, right);
  return ceiling := ceil_divide(left, right);
 end command;
end component;`

func TestSourceCompilesExactArithmeticThroughTheSharedPureRuntime(t *testing.T) {
	compiled := Compile(exactArithmeticSource)
	if !compiled.Valid {
		t.Fatal(compiled.Diagnostics)
	}
	value := func(v int64) model.TypedValue { return model.TypedValue{Type: "integer", Integer: &v} }
	inputs := map[string]model.TypedValue{"state_value": value(0), "input_left": value(-7), "input_right": value(3)}
	bundle := compiled.Component.Machine.Machine.Commands[0].Decision
	result, err := behavior.Evaluate(context.Background(), bundle, inputs)
	if err != nil || *result.Outputs["result_product"].Integer != -21 || *result.Outputs["result_quotient"].Integer != -2 || *result.Outputs["result_ceiling"].Integer != -2 {
		t.Fatal("source arithmetic differs from graphical components", result, err)
	}
	inputs["input_right"] = value(0)
	if result, err := behavior.Evaluate(context.Background(), bundle, inputs); err == nil || result.EngineVersion != "" {
		t.Fatal("source-backed divide by zero returned partial success", result, err)
	}
	for _, replacement := range []string{"multiply(true, right)", "multiply(left)", "iterate(left, right)"} {
		if r := Compile(strings.Replace(exactArithmeticSource, "multiply(left, right)", replacement, 1)); r.Valid {
			t.Fatal("unsupported or ill-typed source operation was silently accepted", replacement)
		}
	}
}
