package state

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"strings"
	"testing"

	"software-studio/internal/behavior"
	"software-studio/internal/componentdesign"
	"software-studio/internal/model"
)

func readVitalHistoryFixture(t *testing.T, name string, value any) {
	t.Helper()
	raw, err := os.ReadFile("../../examples/reception/" + name)
	if err != nil {
		t.Fatal(err)
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if err := d.Decode(value); err != nil {
		t.Fatal(name, err)
	}
}

func vitalHistoryExample(t *testing.T) model.StateExample {
	t.Helper()
	var example model.StateExample
	readVitalHistoryFixture(t, "vital-history.run.json", &example)
	if issues := model.ValidateStateMachineLock(example.Machine); len(issues) > 0 {
		t.Fatal("portable machine is not a strict exact lock", issues)
	}
	if issues := model.ValidateStateScenario(example.Machine, example.Scenario); len(issues) > 0 {
		t.Fatal("portable scenario is invalid", issues)
	}
	return example
}

func vitalHistoryRef(example model.StateExample) *model.DataTypeRef {
	return example.Machine.Machine.Commands[0].Inputs[0].RecordRef
}

func vitalHistoryObservation(ref *model.DataTypeRef, id, encounter string, scaled, measured, recorded int64) model.TypedValue {
	return model.TypedValue{Type: "record", RecordRef: ref, Record: map[string]model.TypedValue{
		"observationId": textValue(id), "encounterId": textValue(encounter), "code": textValue("body-temperature"),
		"valueScaled": integer(scaled), "scale": integer(10), "unit": textValue("Cel"),
		"measuredAtMs": integer(measured), "recordedAtMs": integer(recorded), "recorder": textValue("synthetic-clinician"),
	}}
}

func vitalHistoryCollection(ref *model.DataTypeRef, observations ...model.TypedValue) model.TypedValue {
	rows := append([]model.TypedValue{}, observations...)
	return model.TypedValue{Type: "collection", RecordRef: ref, Collection: &rows}
}

func vitalHistoryCommand(instance, id string, rev int64, observation model.TypedValue) model.StateStep {
	return model.StateStep{Kind: "command", InstanceID: instance, CommandID: id, Command: "append", ExpectedRevision: revision(rev), Inputs: map[string]model.TypedValue{"observation": observation}}
}

func vitalHistoryState(ref *model.DataTypeRef, encounter string, latestIndex, latestTime int64, latestID string, observations ...model.TypedValue) map[string]model.TypedValue {
	return map[string]model.TypedValue{"streamEncounterId": textValue(encounter), "code": textValue("body-temperature"), "history": vitalHistoryCollection(ref, observations...), "latestIndex": integer(latestIndex), "latestMeasuredAtMs": integer(latestTime), "latestObservationId": textValue(latestID)}
}

func TestReceptionVitalHistoryPortableClosuresAndIndependentPureTests(t *testing.T) {
	example := vitalHistoryExample(t)
	var data model.DataContractLock
	readVitalHistoryFixture(t, "vital-history.data.lock.json", &data)
	if issues := model.ValidateDataContractLock(data); len(issues) > 0 {
		t.Fatal(issues)
	}
	var machine model.StateMachineLock
	readVitalHistoryFixture(t, "vital-history.state.lock.json", &machine)
	if !reflect.DeepEqual(machine, example.Machine) {
		t.Fatal("standalone state lock drifted from the runnable experiment")
	}
	var bundle model.ComponentBundle
	readVitalHistoryFixture(t, "vital-history.decision.bundle.json", &bundle)
	if !reflect.DeepEqual(bundle, machine.Machine.Commands[0].Decision) || !reflect.DeepEqual(machine.Machine.DataContracts, []model.DataContractLock{data}) {
		t.Fatal("portable owner lost its exact pure/data dependency closure")
	}
	verdict, err := behavior.Test(context.Background(), bundle)
	if err != nil || !verdict.Passed || len(verdict.Cases) != 2 {
		t.Fatal("independently authored pure expectations failed", verdict, err)
	}
	// Changing the saved oracle must fail; successful execution does not replace
	// authored expected values with its own result.
	bundle.Packages[0].Package.Tests[0].Expected["latestIndex"] = integer(999)
	changed, issues := model.PrepareComponentBundle(bundle.Packages[0].Package, nil)
	if len(issues) > 0 {
		t.Fatal(issues)
	}
	verdict, err = behavior.Test(context.Background(), changed)
	if err != nil || verdict.Passed {
		t.Fatal("wrong independent expectation was accepted", verdict, err)
	}
	var document componentdesign.Document
	readVitalHistoryFixture(t, "vital-history.component.json", &document)
	check := componentdesign.Check(document)
	if !check.DraftValid || !check.ReadyToPublish || check.ReadyToRun {
		t.Fatal("stateful component must remain independently publishable without claiming pure hierarchy execution", check)
	}
	if len(document.Definitions) != 1 || document.Root != "health.reception.observation-history" {
		t.Fatal("standalone reusable definition identity changed", document.Root)
	}
	var stateBody model.StateExample
	if err := json.Unmarshal(document.Definitions[0].Aspects[1].Body, &stateBody); err != nil || !reflect.DeepEqual(stateBody, example) {
		t.Fatal("component aspect did not carry the complete owned experiment", err)
	}
}

func TestReceptionVitalHistoryKeepsLateReadingsWithoutReplacingLatestOrReplayingAppend(t *testing.T) {
	example := vitalHistoryExample(t)
	before, _ := json.Marshal(example)
	result := runOK(t, example.Machine, example.Scenario)
	if !result.Verified || !result.Passed || len(result.Instances) != 1 {
		t.Fatal("portable independent state expectations failed", result)
	}
	ref := vitalHistoryRef(example)
	first := vitalHistoryObservation(ref, "observation1", "encounter-100", 392, 1000, 1100)
	second := vitalHistoryObservation(ref, "observation2", "encounter-100", 370, 2000, 2100)
	late := vitalHistoryObservation(ref, "observation3", "encounter-100", 385, 1500, 3000)
	want := vitalHistoryState(ref, "encounter-100", 1, 2000, "observation2", first, second, late)
	owner := result.Instances[0]
	if owner.Revision != 3 || len(owner.Receipts) != 3 || !reflect.DeepEqual(owner.State, want) {
		t.Fatal("independent three-reading history/latest oracle failed", owner)
	}
	for i, status := range []string{"committed", "committed", "committed", "replayed", "restarted"} {
		if result.Steps[i].Status != status {
			t.Fatalf("step %d: expected %s, got %+v", i, status, result.Steps[i])
		}
	}
	for i, length := range []int{1, 2, 3, 3, 3} {
		if got := len(*result.Steps[i].After["history"].Collection); got != length {
			t.Fatalf("step %d history leaked a future append or repeated a replay: %d", i, got)
		}
	}
	latest := (*owner.State["history"].Collection)[*owner.State["latestIndex"].Integer]
	if *latest.Record["valueScaled"].Integer != 370 || *(*owner.State["history"].Collection)[0].Record["valueScaled"].Integer != 392 {
		t.Fatal("latest projection removed the initial observation or selected arrival order instead of measurement time")
	}
	if result.Steps[3].Decision != nil || !reflect.DeepEqual(result.Steps[3].Receipt, result.Steps[2].Receipt) {
		t.Fatal("duplicate command recomputed or appended rather than replaying its original receipt")
	}
	after, _ := json.Marshal(example)
	if !bytes.Equal(before, after) {
		t.Fatal("execution mutated the portable authored example")
	}
}

func TestReceptionVitalHistoryEqualMeasurementTimeUsesLaterAcceptedAppend(t *testing.T) {
	example := vitalHistoryExample(t)
	ref := vitalHistoryRef(example)
	reading := vitalHistoryObservation(ref, "observation4", "encounter-100", 369, 2000, 4000)
	example.Scenario.Steps = append(example.Scenario.Steps[:3:3], vitalHistoryCommand("temperature", "observation4", 3, reading))
	observations := []model.TypedValue{
		vitalHistoryObservation(ref, "observation1", "encounter-100", 392, 1000, 1100),
		vitalHistoryObservation(ref, "observation2", "encounter-100", 370, 2000, 2100),
		vitalHistoryObservation(ref, "observation3", "encounter-100", 385, 1500, 3000), reading,
	}
	example.Scenario.Expected = []model.StateExpectation{{InstanceID: "temperature", State: vitalHistoryState(ref, "encounter-100", 3, 2000, "observation4", observations...), Revision: 4, Receipts: 4, Effects: 0}}
	result := runOK(t, example.Machine, example.Scenario)
	if !result.Passed || *result.Instances[0].State["latestIndex"].Integer != 3 || len(*result.Instances[0].State["history"].Collection) != 4 {
		t.Fatal("equal-time readings did not retain history and use accepted append order", result)
	}
}

func TestReceptionVitalHistoryRejectsWrongStreamAndInvalidRepresentationWithoutMutation(t *testing.T) {
	for _, tc := range []struct {
		name  string
		field string
		value model.TypedValue
	}{
		{"another encounter", "encounterId", textValue("encounter-other")},
		{"another observation code", "code", textValue("pulse")},
		{"nonpositive scale", "scale", integer(0)},
		{"negative measurement time", "measuredAtMs", integer(-1)},
		{"negative recording time", "recordedAtMs", integer(-1)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			example := vitalHistoryExample(t)
			ref := vitalHistoryRef(example)
			reading := vitalHistoryObservation(ref, "rejectedReading", "encounter-100", 370, 1000, 1100)
			reading.Record[tc.field] = tc.value
			example.Scenario.Steps = []model.StateStep{vitalHistoryCommand("temperature", "rejectedReading", 0, reading)}
			example.Scenario.Expected = []model.StateExpectation{{InstanceID: "temperature", State: vitalHistoryState(ref, "encounter-100", -1, -1, ""), Revision: 0, Receipts: 1, Effects: 0}}
			result := runOK(t, example.Machine, example.Scenario)
			if !result.Passed || result.Steps[0].Status != "denied" || result.Steps[0].Receipt.Accepted {
				t.Fatal("invalid stream/representation changed observation state", result)
			}
		})
	}
}

func TestReceptionVitalHistoryInstancesKeepIndependentHistoryAndReceiptIdentity(t *testing.T) {
	example := vitalHistoryExample(t)
	ref := vitalHistoryRef(example)
	first := vitalHistoryObservation(ref, "readingA", "encounter-100", 392, 1000, 1100)
	second := vitalHistoryObservation(ref, "readingB", "encounter-200", 370, 2000, 2100)
	example.Scenario.Instances = []model.StateInstance{
		{ID: "streamA", Name: "First encounter stream", Initial: map[string]model.TypedValue{"streamEncounterId": textValue("encounter-100"), "code": textValue("body-temperature")}},
		{ID: "streamB", Name: "Second encounter stream", Initial: map[string]model.TypedValue{"streamEncounterId": textValue("encounter-200"), "code": textValue("body-temperature")}},
	}
	example.Scenario.Steps = []model.StateStep{vitalHistoryCommand("streamA", "firstAppend", 0, first), vitalHistoryCommand("streamB", "firstAppend", 0, second), vitalHistoryCommand("streamA", "firstAppend", 0, first)}
	example.Scenario.Expected = []model.StateExpectation{
		{InstanceID: "streamA", State: vitalHistoryState(ref, "encounter-100", 0, 1000, "readingA", first), Revision: 1, Receipts: 1, Effects: 0},
		{InstanceID: "streamB", State: vitalHistoryState(ref, "encounter-200", 0, 2000, "readingB", second), Revision: 1, Receipts: 1, Effects: 0},
	}
	result := runOK(t, example.Machine, example.Scenario)
	if !result.Passed || result.Steps[2].Status != "replayed" {
		t.Fatal("reusing one definition shared encounter state or command receipts", result)
	}
}

func TestReceptionVitalHistoryValueBudgetFailureCannotCommitPartialAppend(t *testing.T) {
	example := vitalHistoryExample(t)
	ref := vitalHistoryRef(example)
	history := make([]model.TypedValue, 96)
	for i := range history {
		history[i] = vitalHistoryObservation(ref, fmt.Sprintf("historical%d", i), "encounter-100", 370, int64(i), int64(i+1))
	}
	initial := vitalHistoryState(ref, "encounter-100", 95, 95, "historical95", history...)
	encoded, _ := json.Marshal(initial)
	if len(encoded) >= model.MaxStateValuesBytes || len(encoded) < model.MaxStateValuesBytes-4096 {
		t.Fatal("fixture must start just below the explicit 64 KiB state budget", len(encoded))
	}
	instance := model.StateInstance{ID: "temperature", Name: "Nearly full observation stream", Initial: initial}
	session, err := NewSession(context.Background(), example.Machine, []model.StateInstance{instance}, &Budget{})
	if err != nil {
		t.Fatal(err)
	}
	reading := vitalHistoryObservation(ref, "newLargeReading", "encounter-100", 370, 1000, 1100)
	reading.Record["recorder"] = textValue(strings.Repeat("r", 4096))
	step, err := session.Apply(context.Background(), 0, vitalHistoryCommand("temperature", "newLargeReading", 0, reading), nil)
	if err == nil && (step.Status != "evaluation_error" || step.Receipt != nil) {
		t.Fatal("an append larger than the value/state budget was accepted", step)
	}
	owner := session.engine.instances["temperature"]
	if owner.revision != 0 || len(owner.receipts) != 0 || !reflect.DeepEqual(owner.values, initial) {
		t.Fatal("bounded evaluation failure committed a partial observation or latest projection")
	}
}
