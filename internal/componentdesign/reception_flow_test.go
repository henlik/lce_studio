package componentdesign_test

import (
	"reflect"
	"strings"
	"testing"

	"software-studio/internal/componentdesign"
)

func receptionFlow(t *testing.T, d componentdesign.Document, id string) componentdesign.Flow {
	t.Helper()
	definition := receptionDefinition(t, d, id)
	if definition.Flow == nil {
		t.Fatal("missing authored process flow", id)
	}
	return *definition.Flow
}

// This follows explicitly selected arrows in the authored example. It is a
// diagram assertion, not an execution of tasks, conditions or child effects.
func receptionFlowPath(t *testing.T, flow componentdesign.Flow, choices ...string) []componentdesign.FlowNode {
	t.Helper()
	nodes := map[string]componentdesign.FlowNode{}
	edges := map[string]componentdesign.FlowEdge{}
	for _, node := range flow.Nodes {
		nodes[node.ID] = node
	}
	for _, edge := range flow.Edges {
		edges[edge.ID] = edge
	}
	current := flow.Entry
	path := []componentdesign.FlowNode{nodes[current]}
	for _, choice := range choices {
		edge, ok := edges[choice]
		if !ok || edge.Source != current {
			t.Fatalf("%s is not an outgoing authored choice from %s", choice, current)
		}
		current = edge.Target
		path = append(path, nodes[current])
	}
	return path
}

func receptionFlowCalls(path []componentdesign.FlowNode) []string {
	children := []string{}
	for _, node := range path {
		if node.Kind == "component" {
			children = append(children, node.ChildID)
		}
	}
	return children
}

func receptionFlowEdge(t *testing.T, flow componentdesign.Flow, id string) componentdesign.FlowEdge {
	t.Helper()
	for _, edge := range flow.Edges {
		if edge.ID == id {
			return edge
		}
	}
	t.Fatal("missing explicit control-flow edge", id)
	return componentdesign.FlowEdge{}
}

func TestReceptionFlowsAreCompleteDesignsWithoutClaimingRuntimeExecution(t *testing.T) {
	d := receptionWorkedExample(t)
	check := componentdesign.Check(d)
	if !check.DraftValid || check.ReadyToPublish || check.ReadyToRun {
		t.Fatal("unfinished reception must remain a draft with explicit execution obligations", check)
	}
	want := map[string]bool{"health.reception": true, "health.reception.routine-intake": true, "health.reception.clinical-readiness": true, "health.reception.consultation-dispatch": true, "health.reception.emergency-handoff": true}
	for _, definition := range d.Definitions {
		if (definition.Flow != nil) != want[definition.ID] {
			t.Fatal("only composed reception responsibilities should carry walkthroughs; independent leaves retain their engines", definition.ID)
		}
		if len(definition.Connections) != 0 {
			t.Fatal("control order was encoded as pure dataflow wires", definition.ID)
		}
	}
	for _, issue := range check.Issues {
		if strings.Contains(issue.Path, ".flow") && issue.Phase != "run" {
			t.Fatal("the authored example flow has an unresolved structure or publication defect", issue)
		}
	}
}

func TestReceptionRootFlowSeparatesRoutineEmergencyAndAssessmentWait(t *testing.T) {
	f := receptionFlow(t, receptionWorkedExample(t), "health.reception")
	routine := receptionFlowPath(t, f, "screenArrival", "assessRoute", "routeRoutine", "intakeBeforeClinical", "clinicalBeforeDispatch", "acceptedConsultation")
	if got := receptionFlowCalls(routine); !reflect.DeepEqual(got, []string{"EntryRouting", "RoutineIntake", "ClinicalReadiness", "ConsultationDispatch"}) || routine[len(routine)-1].ID != "consultationAccepted" {
		t.Fatal("routine sequence or receiving-acceptance outcome changed", got)
	}
	emergency := receptionFlowPath(t, f, "screenArrival", "assessRoute", "routeEmergency", "acceptedEmergency")
	if got := receptionFlowCalls(emergency); !reflect.DeepEqual(got, []string{"EntryRouting", "EmergencyHandoff"}) {
		t.Fatal("emergency requires an administrative or routine clinical step", got)
	}
	wait := receptionFlowPath(t, f, "screenArrival", "assessRoute", "routeAwaitAssessment", "repeatScreening")
	if wait[3].Kind != "wait" || wait[4].ID != "entryRouting" || receptionFlowEdge(t, f, "repeatScreening").Kind != "repeat" {
		t.Fatal("missing assessment became an implicit route or an invisible loop", wait)
	}
	for source, id := range map[string]string{"entryRouting": "interruptScreening", "routineIntake": "interruptIntake", "clinicalReadiness": "interruptClinical", "consultationDispatch": "interruptDispatch"} {
		edge := receptionFlowEdge(t, f, id)
		if edge.Source != source || edge.Target != "emergencyHandoff" || edge.Kind != "interrupt" {
			t.Fatal("an active root responsibility lost its direct emergency path", edge)
		}
	}
}

func TestReceptionRoutineFlowShowsConditionalRegistrationAndPolicyBeforeVitals(t *testing.T) {
	f := receptionFlow(t, receptionWorkedExample(t), "health.reception.routine-intake")
	beforeLookup := []string{"beginTicket", "ticketBeforeCall", "callBeforeIdentity", "identityBeforeLookup", "classifyLookup"}
	existing := receptionFlowPath(t, f, append(append([]string{}, beforeLookup...), "recordFound", "encounterBeforePolicy", "classifyPaymentPolicy", "paymentPermits")...)
	if got := receptionFlowCalls(existing); !reflect.DeepEqual(got, []string{"Ticketing", "CalledBooth", "IdentityPresentation", "MedicalRecordLookup", "EncounterCreation", "PaymentPolicyAttachment"}) {
		t.Fatal("existing-patient path no longer follows ticket, booth, ID, lookup, encounter and policy", got)
	}
	created := receptionFlowPath(t, f, append(append([]string{}, beforeLookup...), "recordConfirmedAbsent", "recordBeforeEncounter", "encounterBeforePolicy", "classifyPaymentPolicy", "paymentPermits")...)
	if got := receptionFlowCalls(created); !reflect.DeepEqual(got, []string{"Ticketing", "CalledBooth", "IdentityPresentation", "MedicalRecordLookup", "MedicalRecordCreation", "EncounterCreation", "PaymentPolicyAttachment"}) {
		t.Fatal("confirmed absence does not visibly precede creation and encounter opening", got)
	}
	for _, choice := range []struct{ edge, retry string }{{"recordAmbiguous", "reviewIdentityAgain"}, {"recordLookupFailed", "retryRegistry"}} {
		path := receptionFlowPath(t, f, append(append([]string{}, beforeLookup...), choice.edge, choice.retry)...)
		if path[len(path)-2].Kind != "wait" || receptionFlowEdge(t, f, choice.retry).Kind != "repeat" {
			t.Fatal("unresolved identity is not a visible wait/retry", path)
		}
		for _, child := range receptionFlowCalls(path) {
			if child == "MedicalRecordCreation" || child == "EncounterCreation" {
				t.Fatal("failed or ambiguous lookup implicitly created a patient record or encounter", path)
			}
		}
	}
	if edge := receptionFlowEdge(t, f, "recordConfirmedAbsent"); !strings.Contains(edge.Label, "Successful lookup confirms") {
		t.Fatal("registration branch no longer distinguishes absence from failure", edge)
	}
}

func TestReceptionClinicalFlowRepeatsCaptureWithoutRetaggingOrAutomaticRelease(t *testing.T) {
	f := receptionFlow(t, receptionWorkedExample(t), "health.reception.clinical-readiness")
	path := receptionFlowPath(t, f,
		"beginPresentingCapture", "recordPresentingObservation", "assessPresentingObservation", "arrivalFeverIdentified", "tagBeforeAuthorization", "checkProtocolAuthorization",
		"protocolNotAuthorized", "retryAuthorization", "checkProtocolAuthorization", "protocolAuthorized", "protocolTaskDisposition", "protocolFollowedByReassessment", "recordReassessment", "assessReassessment",
		"furtherClinicalReview", "checkProtocolAuthorization", "protocolAuthorized", "protocolTaskDisposition", "protocolFollowedByReassessment", "recordReassessment", "assessReassessment", "considerClinicalRelease", "checkClinicalRelease",
		"clinicianNotReleased", "reviewClinicalRelease", "checkClinicalRelease", "clinicianReleased")
	counts := map[string]int{}
	for _, child := range receptionFlowCalls(path) {
		counts[child]++
	}
	if counts["EncounterTagging"] != 1 || counts["VitalsCapture"] != 3 || counts["ObservationHistory"] != 3 || counts["ProtocolAuthorization"] != 3 || counts["ClinicalReleaseGate"] != 2 {
		t.Fatal("reassessment lost history ownership, recreated the arrival tag or bypassed clinician release", counts)
	}
	if path[len(path)-1].ID != "clinicalReady" {
		t.Fatal("clinical review has no explicit released outcome", path)
	}
	for _, edge := range f.Edges {
		if edge.Target == "tagFeverArrival" && edge.ID != "arrivalFeverIdentified" {
			t.Fatal("a reassessment can recreate or retarget the historical arrival tag", edge)
		}
	}
	if edge := receptionFlowEdge(t, f, "clinicianNotReleased"); !strings.Contains(edge.Label, "lower reading alone is insufficient") {
		t.Fatal("temperature normalization replaced an explicit clinical disposition", edge)
	}
}

func TestReceptionDispatchFlowRequiresReservationAcceptanceAndReleaseBeforeReselection(t *testing.T) {
	d := receptionWorkedExample(t)
	f := receptionFlow(t, d, "health.reception.consultation-dispatch")
	path := receptionFlowPath(t, f,
		"checkAdmission", "classifyAdmission", "admissionAllowed", "classifyAvailability", "noDoctorAvailable", "recordNoCandidate", "retryAvailability",
		"classifyAvailability", "doctorAvailable", "classifyReservation", "reservationRejected", "retryAfterReservationFailure",
		"classifyAvailability", "doctorAvailable", "classifyReservation", "reservationGranted", "classifyAcceptance", "doctorAcceptancePending", "retryReceivingAcceptance", "classifyAcceptance", "doctorDeclined", "classifyRelease", "releaseUnconfirmed", "retryRelease", "classifyRelease", "releaseConfirmed",
		"classifyAvailability", "doctorAvailable", "classifyReservation", "reservationGranted", "classifyAcceptance", "doctorAccepted")
	if path[len(path)-1].ID != "dispatchAccepted" {
		t.Fatal("dispatch has no receiving-acceptance outcome", path)
	}
	releaseCalls := 0
	for _, child := range receptionFlowCalls(path) {
		if child == "ReleaseDoctorReservation" {
			releaseCalls++
		}
	}
	if releaseCalls != 2 || receptionFlowEdge(t, f, "releaseConfirmed").Kind != "repeat" {
		t.Fatal("declined reservation was not explicitly released/reconciled before routine retry", releaseCalls)
	}
	for _, edge := range f.Edges {
		if edge.Target == "dispatchAccepted" && edge.ID != "doctorAccepted" {
			t.Fatal("reservation was mistaken for receiving acceptance", edge)
		}
	}
	definition := receptionDefinition(t, d, "health.reception.consultation-dispatch")
	found := false
	for _, child := range definition.Children {
		if child.ID == "ReleaseDoctorReservation" {
			found = true
			if child.DefinitionID != "" || len(child.Ports) != 5 {
				t.Fatal("reservation release must remain an explicit typed implementation obligation", child)
			}
		}
	}
	if !found {
		t.Fatal("release responsibility was hidden in a label")
	}
	interrupted := receptionFlowPath(t, f, "checkAdmission", "classifyAdmission", "admissionAllowed", "classifyAvailability", "doctorAvailable", "classifyReservation", "reservationGranted", "classifyAcceptance", "doctorAcceptancePending", "emergencyWhileAcceptancePending", "recordEmergencyCleanup")
	if interrupted[len(interrupted)-1].ID != "dispatchInterrupted" || receptionFlowEdge(t, f, "emergencyWhileAcceptancePending").Kind != "interrupt" {
		t.Fatal("pending doctor acceptance blocked explicit emergency interruption", interrupted)
	}
}

func TestReceptionEmergencyFlowTransfersBeforeAcceptanceAndDefersAdministration(t *testing.T) {
	f := receptionFlow(t, receptionWorkedExample(t), "health.reception.emergency-handoff")
	path := receptionFlowPath(t, f, "directECU", "requestEmergencyAcceptance", "classifyEmergencyAcceptance", "unitUnavailable", "retryEmergencyAcceptance", "classifyEmergencyAcceptance", "unitAccepted", "scheduleDeferredAdministration")
	if got := receptionFlowCalls(path); !reflect.DeepEqual(got, []string{"DirectECUTransfer", "ECUAcceptance", "ECUAcceptance", "DeferredAdministration"}) || path[len(path)-1].Kind != "end" {
		t.Fatal("emergency transfer was blocked by ordinary administration or silently reported accepted", got)
	}
	if edge := receptionFlowEdge(t, f, "scheduleDeferredAdministration"); !strings.Contains(edge.Label, "do not await routine paperwork") {
		t.Fatal("deferred follow-up became an administrative prerequisite", edge)
	}
}
