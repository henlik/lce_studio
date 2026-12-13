import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { parseComponentDocument, type ComponentDesignFlow } from '../src/componentDesignTypes.ts';
import { acknowledgeFlowWait, advanceFlowWalkthrough, componentFlowLayout, flowWalkChoices, startFlowWalkthrough, type FlowWalkthrough } from '../src/componentFlow.ts';

const fixture=()=>parseComponentDocument(readFileSync(new URL('../../examples/component-designs/hospital-reception.json',import.meta.url),'utf8'));
const flowFor=(id:string):ComponentDesignFlow=>{
  const definition=fixture().definitions.find(d=>d.id===id);
  assert.ok(definition?.flow,'Missing authored control flow for '+id);
  return definition.flow;
};
function follow(flow:ComponentDesignFlow,choices:string[]):FlowWalkthrough {
  let walk=startFlowWalkthrough(flow);
  for(const choice of choices){
    // These scripted diagram tests explicitly acknowledge human/dependency
    // waits; they do not evaluate a condition or run a child implementation.
    if(flow.nodes.find(n=>n.id===walk.steps.at(-1)?.nodeId)?.kind==='wait')walk=acknowledgeFlowWait(flow,walk);
    walk=advanceFlowWalkthrough(flow,walk,choice);
  }
  return walk;
}
const calls=(flow:ComponentDesignFlow,walk:FlowWalkthrough)=>walk.steps.flatMap(step=>{
  const node=flow.nodes.find(n=>n.id===step.nodeId);
  return node?.kind==='component'?[node.childId]:[];
});

test('the portable example keeps control-flow arrows separate from typed wires and exact reusable leaves',()=>{
  const document=fixture();
  assert.deepEqual(parseComponentDocument(JSON.stringify(document)),document);
  const withFlow=document.definitions.filter(d=>d.flow).map(d=>d.id);
  assert.deepEqual(withFlow,['health.reception','health.reception.routine-intake','health.reception.clinical-readiness','health.reception.consultation-dispatch','health.reception.emergency-handoff']);
  for(const definition of document.definitions){
    assert.equal(definition.connections.length,0,'task sequence must not be mislabeled as pure value-flow');
    if(!definition.flow)continue;
    for(const node of definition.flow.nodes){
      if(node.kind==='component')assert.ok(definition.children.some(c=>c.id===node.childId),'component step must retain its owned child '+node.id);
    }
    const layout=componentFlowLayout(definition.flow);
    assert.equal(layout.arrows.length,definition.flow.edges.length,'every branch, repeat and interrupt must be visible');
    for(const edge of definition.flow.edges){
      const arrow=layout.arrows.find(a=>a.edge.id===edge.id)!;
      assert.equal(arrow.kind,edge.kind||'sequence');
      assert.equal(arrow.path.includes('NaN'),false);
      if(edge.label)assert.ok(arrow.labelLines.length,'conditions must remain readable');
    }
  }
  const reusable=parseComponentDocument(readFileSync(new URL('../../examples/reception/vital-history.component.json',import.meta.url),'utf8'));
  assert.deepEqual(document.definitions.find(d=>d.id===reusable.root),reusable.definitions[0],'process design must not rewrite the independently executable state leaf');
});

test('root walkthrough chooses routine or direct emergency and preserves explicit assessment waiting',()=>{
  const flow=flowFor('health.reception');
  const routine=follow(flow,['screenArrival','assessRoute','routeRoutine','intakeBeforeClinical','clinicalBeforeDispatch','acceptedConsultation']);
  assert.deepEqual(calls(flow,routine),['EntryRouting','RoutineIntake','ClinicalReadiness','ConsultationDispatch']);
  assert.equal(routine.steps.at(-1)?.nodeId,'consultationAccepted');
  assert.deepEqual(flowWalkChoices(flow,routine),[]);
  const emergency=follow(flow,['screenArrival','assessRoute','routeEmergency','acceptedEmergency']);
  assert.deepEqual(calls(flow,emergency),['EntryRouting','EmergencyHandoff']);
  let waiting=follow(flow,['screenArrival','assessRoute','routeAwaitAssessment']);
  assert.throws(()=>advanceFlowWalkthrough(flow,waiting,'repeatScreening'),/Acknowledge this wait/);
  waiting=acknowledgeFlowWait(flow,waiting);
  assert.equal(advanceFlowWalkthrough(flow,waiting,'repeatScreening').steps.at(-1)?.nodeId,'entryRouting');
  assert.throws(()=>advanceFlowWalkthrough(flow,startFlowWalkthrough(flow),'acceptedConsultation'),/outgoing arrow/);
  for(const [source,id] of [['entryRouting','interruptScreening'],['routineIntake','interruptIntake'],['clinicalReadiness','interruptClinical'],['consultationDispatch','interruptDispatch']]){
    const edge=flow.edges.find(e=>e.id===id)!;
    assert.equal(edge.source,source);assert.equal(edge.target,'emergencyHandoff');assert.equal(edge.kind,'interrupt');
  }
});

test('routine walkthrough distinguishes confirmed absence from failed and ambiguous registry lookups',()=>{
  const flow=flowFor('health.reception.routine-intake');
  const prefix=['beginTicket','ticketBeforeCall','callBeforeIdentity','identityBeforeLookup','classifyLookup'];
  const existing=follow(flow,[...prefix,'recordFound','encounterBeforePolicy','classifyPaymentPolicy','paymentPermits']);
  assert.deepEqual(calls(flow,existing),['Ticketing','CalledBooth','IdentityPresentation','MedicalRecordLookup','EncounterCreation','PaymentPolicyAttachment']);
  const created=follow(flow,[...prefix,'recordConfirmedAbsent','recordBeforeEncounter','encounterBeforePolicy','classifyPaymentPolicy','paymentPermits']);
  assert.deepEqual(calls(flow,created),['Ticketing','CalledBooth','IdentityPresentation','MedicalRecordLookup','MedicalRecordCreation','EncounterCreation','PaymentPolicyAttachment']);
  for(const choice of ['recordAmbiguous','recordLookupFailed']){
    const unresolved=follow(flow,[...prefix,choice]);
    assert.equal(flow.nodes.find(n=>n.id===unresolved.steps.at(-1)?.nodeId)?.kind,'wait');
    assert.equal(calls(flow,unresolved).includes('MedicalRecordCreation'),false);
    assert.equal(calls(flow,unresolved).includes('EncounterCreation'),false);
  }
});

test('clinical walkthrough repeats observation capture while retaining one arrival tag and explicit clinician release',()=>{
  const flow=flowFor('health.reception.clinical-readiness');
  const walk=follow(flow,[
    'beginPresentingCapture','recordPresentingObservation','assessPresentingObservation','arrivalFeverIdentified','tagBeforeAuthorization','checkProtocolAuthorization',
    'protocolNotAuthorized','retryAuthorization','checkProtocolAuthorization','protocolAuthorized','protocolTaskDisposition','protocolFollowedByReassessment','recordReassessment','assessReassessment',
    'furtherClinicalReview','checkProtocolAuthorization','protocolAuthorized','protocolTaskDisposition','protocolFollowedByReassessment','recordReassessment','assessReassessment','considerClinicalRelease','checkClinicalRelease',
    'clinicianNotReleased','reviewClinicalRelease','checkClinicalRelease','clinicianReleased',
  ]);
  const children=calls(flow,walk);
  assert.equal(children.filter(id=>id==='EncounterTagging').length,1);
  assert.equal(children.filter(id=>id==='VitalsCapture').length,3);
  assert.equal(children.filter(id=>id==='ObservationHistory').length,3);
  assert.equal(children.filter(id=>id==='ClinicalReleaseGate').length,2);
  assert.equal(walk.steps.at(-1)?.nodeId,'clinicalReady');
  assert.deepEqual(flow.edges.filter(e=>e.target==='tagFeverArrival').map(e=>e.id),['arrivalFeverIdentified']);
  assert.match(flow.edges.find(e=>e.id==='clinicianNotReleased')!.label!,/lower reading alone is insufficient/);
  const releasedWithoutRepeat=follow(flow,['beginPresentingCapture','recordPresentingObservation','assessPresentingObservation','arrivalFeverIdentified','tagBeforeAuthorization','checkProtocolAuthorization','protocolAuthorized','protocolTaskDisposition','protocolReviewForRelease','checkClinicalRelease','clinicianReleased']);
  assert.equal(calls(flow,releasedWithoutRepeat).filter(id=>id==='VitalsCapture').length,1,'reassessment is clinician-directed rather than an automatic extra measurement');
  assert.equal(releasedWithoutRepeat.steps.at(-1)?.nodeId,'clinicalReady');
});

test('dispatch waits for receiving acceptance, explicitly releases declined reservations and permits immediate interrupts from waits',()=>{
  const flow=flowFor('health.reception.consultation-dispatch');
  const prefix=['checkAdmission','classifyAdmission','admissionAllowed','classifyAvailability','doctorAvailable','classifyReservation','reservationGranted','classifyAcceptance'];
  const declined=follow(flow,[...prefix,'doctorDeclined','classifyRelease','releaseUnconfirmed','retryRelease','classifyRelease','releaseConfirmed']);
  assert.equal(declined.steps.at(-1)?.nodeId,'selectEligible');
  assert.equal(calls(flow,declined).filter(c=>c==='ReleaseDoctorReservation').length,2);
  assert.deepEqual(flow.edges.filter(e=>e.target==='dispatchAccepted').map(e=>e.id),['doctorAccepted']);
  const pending=follow(flow,[...prefix,'doctorAcceptancePending']);
  assert.throws(()=>advanceFlowWalkthrough(flow,pending,'retryReceivingAcceptance'),/Acknowledge this wait/);
  const interrupted=advanceFlowWalkthrough(flow,pending,'emergencyWhileAcceptancePending');
  assert.equal(interrupted.steps.at(-1)?.nodeId,'releaseForEmergency','urgent interruption must not await the ordinary response');
  const cleanup=advanceFlowWalkthrough(flow,interrupted,'recordEmergencyCleanup');
  assert.equal(cleanup.steps.at(-1)?.nodeId,'dispatchInterrupted');
  assert.match(flow.nodes.find(n=>n.id==='releaseForEmergency')!.label,/without delaying direct ECU/);
});

test('emergency walkthrough transfers before administrative follow-up and makes unavailable receiving care visible',()=>{
  const flow=flowFor('health.reception.emergency-handoff');
  let walk=follow(flow,['directECU','requestEmergencyAcceptance','classifyEmergencyAcceptance','unitUnavailable']);
  assert.equal(flow.nodes.find(n=>n.id===walk.steps.at(-1)?.nodeId)?.kind,'wait');
  assert.throws(()=>advanceFlowWalkthrough(flow,walk,'retryEmergencyAcceptance'),/Acknowledge this wait/);
  walk=acknowledgeFlowWait(flow,walk);
  walk=advanceFlowWalkthrough(flow,walk,'retryEmergencyAcceptance');
  for(const edge of ['classifyEmergencyAcceptance','unitAccepted','scheduleDeferredAdministration'])walk=advanceFlowWalkthrough(flow,walk,edge);
  assert.deepEqual(calls(flow,walk),['DirectECUTransfer','ECUAcceptance','ECUAcceptance','DeferredAdministration']);
  assert.equal(walk.steps.at(-1)?.nodeId,'emergencyAccepted');
  assert.deepEqual(flowWalkChoices(flow,walk),[]);
});
