package componentdesign_test

import (
	"context"
	"encoding/json"
	"os"
	"reflect"
	"strings"
	"testing"

	"software-studio/internal/behavior"
	"software-studio/internal/componentdesign"
	"software-studio/internal/model"
	"software-studio/internal/state"
)

func receptionWorkedExample(t *testing.T) componentdesign.Document {
	t.Helper()
	raw, err := os.ReadFile("../../examples/component-designs/hospital-reception.json")
	if err != nil {
		t.Fatal(err)
	}
	var document componentdesign.Document
	decoder := json.NewDecoder(strings.NewReader(string(raw)))
	decoder.DisallowUnknownFields()
	if err = decoder.Decode(&document); err != nil {
		t.Fatal("worked example is not the closed canonical format", err)
	}
	return document
}
func receptionDefinition(t *testing.T, d componentdesign.Document, id string) componentdesign.Definition {
	t.Helper()
	for _, definition := range d.Definitions {
		if definition.ID == id {
			return definition
		}
	}
	t.Fatalf("missing reusable definition %s", id)
	return componentdesign.Definition{}
}
func receptionRootData(t *testing.T, d componentdesign.Document) (model.DataContractLock, model.DataFixture) {
	t.Helper()
	for _, aspect := range receptionDefinition(t, d, d.Root).Aspects {
		if aspect.Kind == "data" {
			var wrapped struct {
				Contract model.DataContractLock `json:"contract"`
				Fixture  model.DataFixture      `json:"fixture"`
			}
			if err := json.Unmarshal(aspect.Body, &wrapped); err != nil {
				t.Fatal(err)
			}
			return wrapped.Contract, wrapped.Fixture
		}
	}
	t.Fatal("worked reception has no authored data facet")
	return model.DataContractLock{}, model.DataFixture{}
}
func receptionString(t *testing.T, row map[string]model.TypedValue, key string) string {
	t.Helper()
	v, ok := row[key]
	if !ok || v.Type != "string" || v.String == nil {
		t.Fatalf("%s is not explicit string data", key)
	}
	return *v.String
}
func receptionInteger(t *testing.T, row map[string]model.TypedValue, key string) int64 {
	t.Helper()
	v, ok := row[key]
	if !ok || v.Type != "integer" || v.Integer == nil {
		t.Fatalf("%s is not integer-scaled data", key)
	}
	return *v.Integer
}
func receptionRow(t *testing.T, fixture model.DataFixture, entity, key, value string) map[string]model.TypedValue {
	t.Helper()
	for _, row := range fixture.Rows[entity] {
		if receptionString(t, row, key) == value {
			return row
		}
	}
	t.Fatalf("missing %s row %s=%s", entity, key, value)
	return nil
}

func TestReceptionWorkedExampleIsAnHonestTopDownHierarchy(t *testing.T) {
	d := receptionWorkedExample(t)
	if d.Root != "health.reception" {
		t.Fatal("unexpected root", d.Root)
	}
	root := receptionDefinition(t, d, d.Root)
	if root.Version != "0.1.0" || root.Name != "Hospital reception" {
		t.Fatal("worked root identity changed", root.ID, root.Version, root.Name)
	}
	prepared := componentdesign.Prepare(d)
	if !prepared.Check.DraftValid || prepared.Check.ReadyToPublish || prepared.Check.ReadyToRun || prepared.Bundle != nil {
		t.Fatalf("unfinished reception claimed an executable or publishable workflow: %+v", prepared.Check)
	}
	want := map[string]string{"EntryRouting": "health.reception.entry-routing", "RoutineIntake": "health.reception.routine-intake", "ClinicalReadiness": "health.reception.clinical-readiness", "ConsultationDispatch": "health.reception.consultation-dispatch", "EmergencyHandoff": "health.reception.emergency-handoff"}
	if len(root.Children) != len(want) {
		t.Fatal("top-down responsibilities changed", root.Children)
	}
	for _, child := range root.Children {
		if want[child.ID] != child.DefinitionID {
			t.Fatal("root child lost its reusable definition", child)
		}
	}
	placeholders := map[string]bool{}
	for _, instance := range prepared.Check.Instances {
		if instance.Placeholder {
			placeholders[strings.Join(instance.Path, "/")] = true
		}
	}
	for _, suffix := range []string{"RoutineIntake/Ticketing", "RoutineIntake/CalledBooth", "RoutineIntake/IdentityPresentation", "RoutineIntake/MedicalRecordLookup", "RoutineIntake/MedicalRecordCreation", "RoutineIntake/EncounterCreation", "RoutineIntake/PaymentPolicyAttachment", "ClinicalReadiness/EncounterTagging", "ClinicalReadiness/ProtocolAuthorization", "ConsultationDispatch/AvailableDoctorReservation", "ConsultationDispatch/DoctorAcceptance", "EmergencyHandoff/DirectECUTransfer", "EmergencyHandoff/DeferredAdministration"} {
		if !placeholders[d.Root+"/"+suffix] {
			t.Fatal("a design obligation is hidden or falsely implemented", suffix)
		}
	}
	clinical := receptionDefinition(t, d, "health.reception.clinical-readiness")
	linkedHistory := false
	for _, child := range clinical.Children {
		if child.ID == "ObservationHistory" && child.DefinitionID == "health.reception.observation-history" {
			linkedHistory = true
		}
	}
	if !linkedHistory {
		t.Fatal("clinical readiness lost its implemented observation-history child")
	}
	for _, definition := range d.Definitions {
		if len(definition.Connections) != 0 {
			t.Fatalf("task order was misrepresented as value-flow wires in %s", definition.ID)
		}
	}
	for _, aspect := range root.Aspects {
		if aspect.Kind == "state" || aspect.Kind == "messages" || aspect.Kind == "workflow" {
			t.Fatal("uncreated root facet replaced by a fake invalid body", aspect.Kind)
		}
	}
	if !strings.Contains(strings.ToLower(root.Description), "workflow") || !strings.Contains(strings.ToLower(root.Description), "intentionally uncreated") {
		t.Fatal("the root workflow authoring obligation is not explicit")
	}
}

func TestReceptionWorkedDataHasFlatKnownFactsAndAbsentUnknownLinks(t *testing.T) {
	d := receptionWorkedExample(t)
	lock, fixture := receptionRootData(t, d)
	if issues := model.ValidateDataContractLock(lock); len(issues) != 0 {
		t.Fatal("worked data contract or digest invalid", issues)
	}
	result, err := model.CheckDataFixture(lock, fixture)
	if err != nil || !result.Valid {
		t.Fatal("worked facts violate their own typed keys/relationships", err, result.Issues)
	}
	records := map[string]model.DataRecord{}
	for _, record := range lock.Contract.Records {
		records[record.Name] = record
		hasIssuer := false
		for _, field := range record.Fields {
			if field.Type != "string" && field.Type != "integer" && field.Type != "boolean" {
				t.Fatal("record is not flat scalar data", record.Name, field)
			}
			if strings.HasSuffix(field.Name, "Ms") && field.Type != "integer" {
				t.Fatal("time is not explicitly integer milliseconds", record.Name, field)
			}
			if field.Name == "issuer" || field.Name == "recorder" {
				hasIssuer = field.Type == "string"
			}
		}
		if !hasIssuer {
			t.Fatal("record has no explicit source actor", record.Name)
		}
	}
	for _, name := range []string{"Arrival", "Patient", "MedicalRecord", "NationalIdentifier", "Encounter", "PaymentPolicyBinding", "Observation", "LatestObservationProjection", "EncounterTag", "ProtocolTask", "QueueTicket", "BoothCall", "Assignment", "DoctorAcceptance", "EmergencyHandoff"} {
		if _, ok := records[name]; !ok {
			t.Fatal("missing authored data responsibility", name)
		}
	}
	for _, field := range records["Arrival"].Fields {
		if strings.Contains(strings.ToLower(field.Name), "national") || field.Name == "patientId" || field.Name == "medicalRecordId" {
			t.Fatal("arrival requires administrative identity before emergency routing", field)
		}
	}
	for _, port := range receptionDefinition(t, d, d.Root).Ports {
		if strings.Contains(strings.ToLower(port.Name), "national") {
			t.Fatal("NationalID became a root arrival prerequisite")
		}
	}
	for entity, rows := range fixture.Rows {
		for _, row := range rows {
			for name, value := range row {
				if value.Type == "string" && (value.String == nil || strings.TrimSpace(*value.String) == "") {
					t.Fatal("unknown links must be absent entities, not fabricated blank strings", entity, name)
				}
			}
		}
	}
	for _, entity := range []string{"arrivalPatientLinks", "arrivalEncounterLinks"} {
		for _, row := range fixture.Rows[entity] {
			if receptionString(t, row, "arrivalId") == "arrival-emergency" {
				t.Fatal("emergency requires a premature administrative link", entity)
			}
		}
	}
	if len(fixture.Rows["handoffEncounterLinks"]) != 0 {
		t.Fatal("deferred ECU administrative reconciliation was fabricated before it is known")
	}
	failed := map[string]bool{}
	for _, row := range fixture.Rows["lookupOutcomes"] {
		status := receptionString(t, row, "status")
		if status == "failed" || status == "ambiguous" {
			failed[receptionString(t, row, "lookupId")] = true
		}
	}
	if len(failed) != 2 {
		t.Fatal("failed and ambiguous lookups must be distinct visible outcomes")
	}
	for _, entity := range []string{"confirmedNoneProofs", "medicalRecordCreationLinks"} {
		for _, row := range fixture.Rows[entity] {
			if failed[receptionString(t, row, "lookupId")] {
				t.Fatal("a lookup failure or ambiguity authorized record creation", entity)
			}
		}
	}
}

func TestReceptionWorkedFactsPreservePolicyBeforeVitalsAndHistoricalFeverTag(t *testing.T) {
	_, fixture := receptionRootData(t, receptionWorkedExample(t))
	ticket := receptionRow(t, fixture, "queueTickets", "ticketId", "ticket-12")
	call := receptionRow(t, fixture, "boothCalls", "callId", "call-12-B2")
	presentation := receptionRow(t, fixture, "nationalIdPresentations", "presentationId", "presentation-1")
	lookup := receptionRow(t, fixture, "lookupOutcomes", "lookupId", "lookup-found")
	encounter := receptionRow(t, fixture, "encounters", "encounterId", "encounter-routine")
	policy := receptionRow(t, fixture, "paymentPolicyBindings", "bindingId", "policy-binding-1")
	first := receptionRow(t, fixture, "observations", "observationId", "observation-fever-arrival")
	times := []int64{receptionInteger(t, ticket, "issuedAtMs"), receptionInteger(t, call, "calledAtMs"), receptionInteger(t, presentation, "presentedAtMs"), receptionInteger(t, lookup, "recordedAtMs"), receptionInteger(t, encounter, "openedAtMs"), receptionInteger(t, policy, "selectedAtMs"), receptionInteger(t, first, "recordedAtMs")}
	for i := 1; i < len(times); i++ {
		if times[i] <= times[i-1] {
			t.Fatal("synthetic facts no longer show ticket, call, identity, record, encounter, policy, then vitals", times)
		}
	}
	latest := receptionRow(t, fixture, "latestObservationProjections", "encounterId", "encounter-routine")
	later := receptionRow(t, fixture, "observations", "observationId", receptionString(t, latest, "latestObservationId"))
	tag := receptionRow(t, fixture, "encounterTags", "tagId", "tag-fever-arrival")
	if receptionString(t, tag, "sourceObservationId") != receptionString(t, first, "observationId") || receptionString(t, tag, "sourceObservationId") == receptionString(t, latest, "latestObservationId") {
		t.Fatal("latest projection erased or retargeted the arrival tag")
	}
	if receptionInteger(t, later, "valueScaled") >= receptionInteger(t, first, "valueScaled") || receptionInteger(t, latest, "historyLength") != 2 || receptionInteger(t, latest, "latestIndex") != 1 {
		t.Fatal("the lower latest measurement must coexist with retained history and arrival tag")
	}
	for _, observation := range fixture.Rows["observations"] {
		if receptionInteger(t, observation, "scale") <= 0 || receptionString(t, observation, "unit") == "" || receptionString(t, observation, "recorder") == "" {
			t.Fatal("measurement has no scale, unit or issuing observer")
		}
	}
	task := receptionRow(t, fixture, "protocolTasks", "taskId", "protocol-task-1")
	if receptionString(t, task, "authorizationId") == "" || receptionString(t, task, "clinicianId") == "" || receptionString(t, task, "sourceTagId") != receptionString(t, tag, "tagId") {
		t.Fatal("a tag was substituted for explicit clinician protocol authorization")
	}
	assignment := receptionRow(t, fixture, "assignments", "assignmentId", "assignment-1")
	eligibility := receptionRow(t, fixture, "doctorEligibility", "evidenceId", receptionString(t, assignment, "eligibilityEvidenceId"))
	for _, field := range []string{"qualified", "onDuty", "available", "eligible"} {
		value := eligibility[field]
		if value.Boolean == nil || !*value.Boolean {
			t.Fatal("dispatch lacks explicit current eligibility evidence", field)
		}
	}
	acceptance := receptionRow(t, fixture, "doctorAcceptances", "acceptanceId", "acceptance-1")
	if receptionString(t, eligibility, "doctorId") != receptionString(t, assignment, "doctorId") || receptionString(t, acceptance, "doctorId") != receptionString(t, assignment, "doctorId") || receptionString(t, acceptance, "encounterId") != receptionString(t, assignment, "encounterId") || receptionInteger(t, assignment, "reservedAtMs") >= receptionInteger(t, acceptance, "acceptedAtMs") {
		t.Fatal("doctor reservation was confused with correlated receiving acceptance")
	}
}

func TestReceptionEntryRoutingLeafRetainsAndExecutesTheExactExistingBundle(t *testing.T) {
	d := receptionWorkedExample(t)
	entry := receptionDefinition(t, d, "health.reception.entry-routing")
	raw, err := os.ReadFile("../../examples/composites/reception-entry-route.json")
	if err != nil {
		t.Fatal(err)
	}
	var original model.ComponentBundle
	if err = json.Unmarshal(raw, &original); err != nil {
		t.Fatal(err)
	}
	var owned struct {
		Bundle model.ComponentBundle `json:"bundle"`
	}
	if len(entry.Aspects) != 1 || json.Unmarshal(entry.Aspects[0].Body, &owned) != nil || !reflect.DeepEqual(original, owned.Bundle) {
		t.Fatal("worked example rewrote the original entry route or its exact digest")
	}
	if original.Root.Digest != "a3b1ba4f0fd5faa449a511c9d1f168c8f11d744705f78d23abc43205b22aa1c4" {
		t.Fatal("portable entry-route identity changed")
	}
	if len(entry.Tests) != 4 || !reflect.DeepEqual(entry.Tests, original.Packages[0].Package.Tests) {
		t.Fatal("entry routing lost its independent tests")
	}
	d.Root = entry.ID
	prepared := componentdesign.Prepare(d)
	if !prepared.Check.DraftValid || !prepared.Check.ReadyToPublish || !prepared.Check.ReadyToRun || prepared.Bundle == nil {
		t.Fatalf("unrelated unfinished reception responsibilities blocked the implemented routing leaf: %+v", prepared.Check)
	}
	verdict, err := behavior.Test(context.Background(), *prepared.Bundle)
	if err != nil || !verdict.Passed || len(verdict.Cases) != 4 {
		t.Fatal("entry routing testbench did not execute", err, verdict)
	}
	for _, tc := range []struct {
		assessment, emergency bool
		route                 string
		routine               bool
	}{{false, false, "awaitAssessment", false}, {true, false, "routine", true}, {false, true, "emergency", false}, {true, true, "emergency", false}} {
		assessment, emergency := tc.assessment, tc.emergency
		out, err := behavior.Evaluate(context.Background(), *prepared.Bundle, map[string]model.TypedValue{"assessmentRecorded": {Type: "boolean", Boolean: &assessment}, "emergencyIdentified": {Type: "boolean", Boolean: &emergency}})
		if err != nil || out.Outputs["route"].String == nil || *out.Outputs["route"].String != tc.route || out.Outputs["routineAllowed"].Boolean == nil || *out.Outputs["routineAllowed"].Boolean != tc.routine {
			t.Fatal("entry routing violated emergency precedence without NationalID", tc, out.Outputs, err)
		}
	}
}

func TestReceptionObservationHistoryLeafIsEmbeddedUnchangedAndRunsItsOwnStateExperiment(t *testing.T) {
	d := receptionWorkedExample(t)
	leaf := receptionDefinition(t, d, "health.reception.observation-history")
	raw, err := os.ReadFile("../../examples/reception/vital-history.component.json")
	if err != nil {
		t.Fatal(err)
	}
	var original componentdesign.Document
	if err = json.Unmarshal(raw, &original); err != nil {
		t.Fatal(err)
	}
	if len(original.Definitions) != 1 || !reflect.DeepEqual(leaf, original.Definitions[0]) {
		t.Fatal("reception rewrote the separately reusable observation-history leaf")
	}
	d.Root = leaf.ID
	check := componentdesign.Check(d)
	if !check.DraftValid || !check.ReadyToPublish || check.ReadyToRun {
		t.Fatal("state leaf must validate independently without claiming pure hierarchy execution", check)
	}
	var run struct {
		Machine  model.StateMachineLock `json:"machine"`
		Scenario model.StateScenario    `json:"scenario"`
	}
	found := false
	for _, aspect := range leaf.Aspects {
		if aspect.Kind == "state" {
			if err = json.Unmarshal(aspect.Body, &run); err != nil {
				t.Fatal(err)
			}
			found = true
		}
	}
	if !found {
		t.Fatal("observation history has no real state body")
	}
	result, err := state.Run(context.Background(), run.Machine, run.Scenario)
	if err != nil || !result.Verified || !result.Passed || len(result.Instances) != 1 {
		t.Fatal("reusable state experiment did not execute", err, result.Expectations)
	}
	actual := result.Instances[0].State
	if actual["history"].Collection == nil || len(*actual["history"].Collection) != 3 || actual["latestIndex"].Integer == nil || *actual["latestIndex"].Integer != 1 || actual["latestObservationId"].String == nil || *actual["latestObservationId"].String != "observation2" {
		t.Fatal("history and latest projection were collapsed or overwritten", actual)
	}
}
