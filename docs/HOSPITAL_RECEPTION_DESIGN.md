# Hospital reception: top-down reusable design guide

Worked example updated: 18 November 2026. Open **Engineering → Components →
Interface & behavior → Document → Hospital reception example**, or import
[hospital-reception.json](../examples/component-designs/hospital-reception.json)
with **Document → Open workspace JSON**. Export an existing model first if you want a
separate copy; pending editor buffers must be applied or retained through
**Document → Export recovery copy** before replacing the workspace.

The example opens in **Design → Process flow**. **Design**, **Implement** and
**Verify** retain one canvas or editor for the selected responsibility. Task,
selection, viewport and valid walkthrough progress are restored when you return.

This example starts with the reception contract and decomposes it into smaller
responsibilities. Entry routing and the observation-history state owner have
independent executable examples. The complete reception remains a design draft:
clinical tasks, external database operations, queue/booth integration and joint
hierarchical orchestration are explicit implementation obligations. Use
synthetic patients only. Treatment choices remain clinician-authorized actions
under hospital policy; the example specifies no drug, dose or fever threshold.

## Walkthrough: design this reception from the outside in

### Step 1 — State the component's responsibility

Select **Hospital reception**, choose **Component properties**, and read
**Purpose & expected outcome**. Its responsibility is:

> Accept an arrival and maintain responsibility until an ECU handoff, an accepted
> consultation handoff, or an explicit alternative disposition is recorded.

The root starts from an arrival/case reference and a clinical assessment. National
ID is collected later in routine intake. An emergency must be able to enter
before identity, payment or normal registration is complete. Acuity-based
prioritization is the clinical input to this software design, rather than a
diagnosis inferred by the routing component. See [WHO's triage tool](https://www.who.int/tools/triage).

Keep **patient**, **medical record**, **reception case**, **queue ticket** and
**encounter** distinct. One patient can have many encounters, and one encounter
can have many observations. ECU is the configured emergency receiving unit in
this example; its actual service and acceptance process belong to the hospital.

### Step 2 — Declare the two routes before their internals

```mermaid
flowchart TD
  A[Arrival and clinical assessment] --> B{Emergency identified?}
  B -->|Yes| E[Immediate ECU handoff]
  E --> EA[Deferred identity, encounter and payment administration]
  B -->|No| Q[Issue ticket and wait]
  Q --> C[Call number and assign booth]
  C --> I[Patient presents ID at that booth]
  I --> M{Medical record lookup}
  M -->|One confirmed match| N[Use existing patient and medical record]
  M -->|Confirmed no match| R[Register from validated National ID]
  M -->|Unavailable or ambiguous| X[Retry or assisted identity review]
  N --> O[Create encounter]
  R --> O
  O --> P[Attach applicable payment policy]
  P --> V[Append vital observations and update latest view]
  V --> F{Fever identified by clinical assessment?}
  F -->|Yes| T[Record encounter fever-arrival tag]
  T --> H[Clinician-authorized fever protocol task]
  F -->|No| D[Clinical disposition for consultation]
  H --> D
  H -->|Reassessment when requested| V
  D --> S[Reserve eligible available doctor]
  S -->|None available| W[Wait with explicit reason and reassess]
  W --> S
  S -->|Reservation accepted| K[Receiving doctor accepts handoff]
```

These arrows are present in **Design → Process flow**. Each
responsibility step references a child occurrence; decision diamonds show labeled outcomes,
wait steps show pauses, and repeat/interrupt arrows show revisits and emergency
preemption. **Design → Value connections** contains ownership and typed value
connections. **Implement → Workflow implementation** opens a separately authored executable
workflow, with its own task/provider bindings. Emergency escalation must also
be possible while waiting, identifying the patient, taking vitals or awaiting a doctor.
It cancels or releases obsolete routine work without erasing its history.

Open **Verify → Process walkthrough** and choose **Start design walkthrough**
to highlight a path. This mode is read-only. At a decision, choose
the outcome you want to explore. At a wait, choose **Acknowledge wait** before
following its continuation; an explicit emergency interrupt can bypass that
pause. The chosen path is shown below the diagram. This walkthrough inspects
the authored design; it does not evaluate conditions or execute clinical tasks.

Select a responsibility step and choose **Open responsibility**, or choose
**Open current responsibility** from the walkthrough, to inspect its own task.
Use **Design → Process flow** for its detailed plan. Routine intake shows conditional medical-record creation;
Clinical readiness shows observation/reassessment loops; Consultation dispatch
shows availability, reservation, acceptance and release; Emergency handoff shows
ECU acceptance and deferred administration.

For a component you create yourself, choose **Plan responsibilities**, enter its
name and purpose, and select **Create component**. **Design → Process flow** opens an empty canvas.
Choose **Start**, **Responsibility**, **Decision**, **Wait** or **End** in the
canvas palette, then click where the step belongs; dragging from the palette
also places a step. Drag a step to rearrange it. Select a step to edit its label,
kind and owned responsibility in the panel inside the canvas. Placing a
**Responsibility** already creates its owned placeholder; there is no second
creation step. The panel offers **Calculate**, **Remember state**, **Coordinate
tasks**, **Route messages**, **Define data** and **Decompose**. The selected task
opens the child's implementation directly. **Decompose** starts a smaller process
plan; **Calculate** starts its pure calculation editor.

Use the canvas **Reuse component** picker to add a new owned occurrence from a
reusable definition. **Call an owned responsibility** instead adds another step
for an existing occurrence, as with repeated vital capture. Linking or resolving
a definition preserves the occurrence's identity and declared boundary.

Drag a step's output handle to another step's input handle to draw an arrow.
You can also select an output handle and then select the target. Select the
arrow to configure its condition label and sequence, branch, repeat or interrupt
kind. **+ Successor** on a selected step adds a connected next step. Escape
cancels a placement/connection or closes the panel. Delete removes the selected
step or arrow when you are not typing. **Settings → Arrange automatically**
resets the layout; zoom, fit and expand controls remain above the canvas. Field
changes commit when the control changes; pending Advanced JSON requires its
own explicit application.

Flow nodes and edges are saved and exported with the component document.
Positions are editor metadata: moving a step does not change routing, semantic
hashes or the validity of existing test evidence. **Design → Value connections**
shows occurrence boundaries, public bindings and typed connection handles.

The deferred emergency-administration task stays open after care has started.
It later reconciles provisional identity/encounter information and attaches the
payment policy. Sending a request to ECU is distinct from a receiving team's
acceptance; an unavailable receiving unit requires an explicit alternate process.

### Step 3 — Decompose the component

Open **Design → Value connections** to inspect ownership. The supplied document has
these responsibility boundaries:

```text
Hospital reception
├── Entry routing                       implemented pure decision
├── Routine intake
│   ├── Ticket issuance                  placeholder
│   ├── Booth call                       placeholder
│   ├── Identity presentation            placeholder
│   ├── Medical record lookup            placeholder
│   ├── Medical record registration      placeholder
│   ├── Encounter creation               placeholder
│   └── Payment policy attachment        placeholder
├── Clinical readiness
│   ├── Capture vitals                   placeholder
│   ├── Observation history              implemented bounded state experiment
│   ├── Fever-arrival tag                placeholder
│   ├── Clinician protocol authorization placeholder
│   └── Clinical release                 placeholder
├── Consultation dispatch
│   └── Eligibility, reservation, acceptance, waiting and dispatch responsibilities
└── Emergency handoff
    └── Direct ECU handoff, receiving acceptance and deferred administration
```

Return to **Design → Process flow**, select a step, then choose **Open
responsibility** to descend. In **Value connections**, select its card and choose
**Open responsibility**. Use the breadcrumbs or **Return to parent** to return.
The **Reusable components** outline opens a definition directly; editing it
affects every occurrence that references it. Each definition retains its last
task and canvas context. New implementations open the capability you chose.

Unresolved responsibilities are intentional. Their names and declared ports
describe what must be supplied; they do not execute a hidden implementation.
Select its flow step and choose an implementation task in the canvas panel,
or choose a reusable definition and **Resolve responsibility**. For occurrence
ports and typed wires, use **Design → Value connections**. Its child inspector
contains the declared ports, reusable definition and **Choose implementation**
action. Resolution preserves its occurrence ID and wires.

### Step 4 — Implement only the capabilities each boundary needs

Choose **Implement → Add capability** to add a capability to the current owner.
These capabilities describe the same component, rather than separate levels:

| View | Reception example |
| --- | --- |
| Inputs & calculations | Public arrival/assessment inputs and handoff outputs; pure routing and readiness calculations |
| Data | Arrival, patient link, medical-record reference, ticket, booth call, encounter, policy binding, observations, encounter tags and doctor assignment |
| State | Current stage, ticket/call status, identity resolution, encounter reference, append-only observation history, latest projection and outstanding administration |
| Messages | Ticket issued/called, identity resolved, encounter opened, policy attached, vitals recorded, clinical review requested, emergency escalated and handoff accepted |
| Workflow implementation | A separately authored executable task workflow with provider bindings and independent scenarios |

Open **Implement → Data** on the root to inspect the supplied records. Add State,
Messages or Workflow only when implementing their responsibilities. The authored
process plan is available in **Design → Process flow**, while implementation obligations
remain in the root description. A child only needs the aspects relevant
to its responsibility. For example, the pure Entry routing leaf needs no owned
clinical history, while Observation history owns measurements and revisions.

### Step 5 — Refine routine intake

Write these commands and outcomes into the relevant child contracts before
implementing their adapters:

1. `IssueTicket(caseId, requestId)` returns one ticket. The public display number
   is local to its queue/session, rather than a patient identifier.
2. `CallTicket(ticketId, boothId)` records the appointed booth. The patient waits
   until called and presents at that booth before identity capture.
3. `ResolveIdentity(issuer, nationalId)` distinguishes **one confirmed match**,
   **confirmed no match**, **ambiguous** and **lookup unavailable**. Only confirmed
   absence enters duplicate-safe registration. A database timeout cannot create
   a new patient as though no record existed. If the patient is already known but
   lacks a local medical record, create that record linked to the same patient.
4. `OpenEncounter(caseId, patientRef, requestId)` creates or returns the encounter
   for this arrival. Repeating the request must not create another encounter.
5. `AttachPaymentPolicy(encounterRef, policyId, policyVersion, disposition)`
   records the applicable decision **before routine vitals capture**. Selecting
   a payment policy is separate from collecting payment. Unresolved policy work
   has an explicit status and cannot block emergency escalation.

The patient registry is an external dependency. Reception owns its case and
references the patient's medical record; it does not copy or own the entire
hospital record database.

### Step 6 — Refine repeated vital signs

Navigate to **Clinical readiness → Observation history → State**. Choose the
**Execution** ribbon and **Run scenario** to run the supplied independent state
experiment. The companion machine/scenario is also portable under
`examples/reception/vital-history*.json`.

Run it without a server or database:

```sh
go run ./cmd/statecheck --run examples/reception/vital-history.run.json
```

To reuse this leaf in a different design, choose **Import reusable components**
and select
[vital-history.component.json](../examples/reception/vital-history.component.json).
Its data contract, decision dependency and state scenario travel with it.

The storage contract is append-only: recording a new reading does not overwrite
the earlier observation. For this example, latest means greatest measurement
time, with accepted append order breaking equal-time ties. A late-arriving older
reading is retained without replacing a newer measurement in the main view.
Recorded time and measurement time are separate facts.

| Observation event | Retained history | Main view |
| --- | --- | --- |
| First temperature observation A | A | A |
| Newer temperature observation B | A, B | B |
| Observation C arrives later but was measured before B | A, B, C | B |
| Retry the same accepted command | A, B, C | B |

The bounded state example uses one stream per encounter and observation code.
Repeat the pattern for temperature, pulse and other codes; the main vitals panel
selects the latest valid reading for **each** code. The doctor can open the
encounter's full history, including measurement time, unit, recorder and ordering.
There is no fabricated zero reading before the first observation. This experiment
has finite collection/state budgets; it supplies no live database or arbitrary
query engine.

### Step 7 — Separate a fever-arrival fact from the latest reading

The Fever review and protocol child declares the following behavior:

1. Record the observation and an explicit clinical assessment.
2. When the presenting assessment identifies fever, add an encounter-scoped tag
   such as `fever_on_arrival`, referencing the source observation and assessor.
   Add it once for that encounter/assessment. Fever first identified later has
   its own time-scoped assessment rather than rewriting the arrival history.
3. Request the hospital's approved fever/stabilization protocol task and record
   clinician authorization, protocol version, actions and disposition.
4. Append reassessment observations when requested.
5. Retain the arrival tag even if a later reading no longer indicates fever.

`fever_on_arrival` describes why this encounter began; the latest temperature
describes the current measured value. Neither is a permanent patient attribute.
The workflow records a clinician's decision about consultation or escalation;
it does not prescribe from a temperature value or require automatic temperature
normalization before consultation.

### Step 8 — Refine consultation dispatch

The dispatch contract first selects an **eligible** doctor for the required
service, then reserves available capacity atomically, then obtains the receiving
doctor's acceptance. A displayed "available" flag is insufficient when two
receptions are assigning patients concurrently.

If nobody is available, retain the patient in an explicit waiting state with a
reason. If a reservation fails, refresh availability and retry or request manual
dispatch. If the patient becomes an emergency during this wait, use the emergency
interrupt and release any obsolete reservation. Reception completes on accepted
handoff, rather than merely sending a notification.

### Step 9 — Test an implemented leaf while its parent remains a draft

Select **Entry routing**, open **Verify → Overview**, and choose **Check design**.
Then open **Component contract → Run component tests**. Its four
independent expectations are:

| Assessment recorded | Emergency identified | Route | Routine allowed |
| --- | --- | --- | --- |
| No | No | awaitAssessment | No |
| Yes | No | routine | Yes |
| No | Yes | emergency | No |
| Yes | Yes | emergency | No |

From **Hospital reception → Verify → Overview**, open **Observation history ·
State experiment** to run that owner's scenario separately. On **Hospital
reception**, **Check design** should report a structurally valid draft and visible
publication/execution obligations. The full root is not a runnable pure hierarchy;
root workflow execution is not implied by passing leaf tests.

Write further acceptance cases before implementing the remaining children:
existing patient, genuinely new patient, ambiguous identity, registry outage,
duplicate requests, emergency at arrival, emergency while waiting, repeated
vitals, late observations, retained fever tag after reassessment, unavailable
doctors, and concurrent attempts to reserve the same doctor.

### Step 10 — Continue downward, then assemble upward

Choose the next placeholder, define its boundary, add only its relevant aspects,
implement through supported primitives or explicit human/adapter contracts, and
test it independently. Resolve the placeholder without replacing its occurrence.
Repeat up through Routine intake, Clinical readiness and the Reception root.
That is where top-down design meets bottom-up reuse.

Use **Document → Export workspace** for the complete component model and scenarios,
and **Document → Export recovery copy** for unapplied editor buffers and saved
task/canvas context. Configuration-language
round trips and a deployed hospital application are later work.

## Architecture reference and earlier workflow

The remaining sections give the broader architecture behind this example. The
earlier [executable workflow replication guide](HOSPITAL_RECEPTION_REPLICATION.md)
is a separate reference: it accepts identity earlier, represents vitals by
references/assessment flags, and applies payment policy later. It does not yet
implement the repeated-observation history or this exact routine-intake order.
Its standalone editor paths remain reference instructions; use the walkthrough
above for the shared component workspace.

## 1. Name the boundary before drawing the process

Create the conceptual target **HospitalReception**, a reusable workflow capability. Its parent can be a clinic application, hospital system or multi-hospital ecosystem. Its definition does not contain a particular hospital's name, database URL, doctors or payment rules. Those belong to instance configuration and external bindings.

Use these coordinates:

- Kind: component, with stateful workflow behavior.
- Definition: `health.reception`, version `1.0.0` when its first contract is tested and ready to freeze.
- Instance example: `hospitalA.outpatientReception`.
- Purpose: take responsibility for an arrival until a consultation handoff, emergency handoff or explicit alternative disposition is recorded.
- Outside this boundary: consultation, diagnosis, actual treatment, hospital-wide patient identity, insurance adjudication, monetary settlement and ECU bed management. Reception calls their interfaces and records outcomes.

The process owns a **reception case**, not the patient's complete medical record. A patient, an arrival, a queue ticket, a reception case and a clinical encounter have different identities. A repeat visit must not accidentally reuse an earlier encounter just because the patient ID is the same.

At every level use the same component card:

| Contract field | What to specify |
| --- | --- |
| Identity and kind | Namespaced definition ID, version and behavior/state/workflow/adapter kind |
| Inputs and commands | Typed values, required context and preconditions |
| Outputs and events | Success, pending, rejection and failure outcomes; correlation IDs |
| Owned state | What only this component may change, and what must survive restart |
| Dependencies | Exact component definitions and required external interfaces |
| Policy parameters | Versioned configuration, accepted values and units |
| Guarantees | Invariants, duplicate handling, concurrency and cancellation rules |
| Evidence | Independently specified normal, boundary and failure tests |

**Completion criterion:** a consumer can understand and test the component without opening its internals.

## 2. Define the public reception contract

| Area | Proposed contract |
| --- | --- |
| Start | `StartReception(arrivalId, facilityId, serviceId, requestId)`; a patient ID is not required at arrival |
| Human/system inputs | Present identity, confirm identity match, provide affiliation evidence, record observations, record clinical disposition, record payment disposition, request dispatch, confirm receiving-doctor acceptance |
| Interrupt | `EscalateEmergency(caseId, assessmentRef, actorRef, requestId)` at any active stage |
| Other lifecycle inputs | Cancel/leave, reconcile identity, retry a pending operation, release a reservation |
| Normal result | `ConsultationHandoffAccepted(caseId, patientRef, encounterRef, assignmentRef)` |
| Emergency result | `EmergencyHandoffAccepted(caseId, provisionalOrConfirmedIdentityRef, emergencyEncounterRef, receivingUnitRef)` |
| Other outcomes | Waiting with an explicit reason, unresolved identity, pending verification, cancelled/left, failed dependency or manual intervention required |
| Configured dependencies | Queue, patient registry, affiliation provider, encounter service, clinical task service, payment-policy service, workforce/assignment service and audit/access services |

Do not report completion merely because a message was sent or acknowledged by software. A receiving professional's acceptance is a distinct business event.

Proposed invariants:

1. An emergency escalation cannot be blocked by a queue number, identity lookup, registration, affiliation or payment.
2. Routine dispatch requires an encounter, accepted observation status, clinical release and a payment-policy disposition that permits this workflow to proceed.
3. Unknown affiliation is not confirmed absence of affiliation. A timeout is not a negative lookup result.
4. A repeated request does not create a second ticket, patient, encounter, bill or assignment.
5. A doctor cannot be assigned beyond the capacity reserved by the authoritative assignment owner.
6. Every observation, decision, override and handoff has an actor/source, time and relevant policy/version reference.
7. Tenant and facility identifiers alone do not confer access. Cross-organization access requires explicit authorization.

## 3. Draw the normal route and its interrupt separately

The user's queue-first process gains an initial clinical screening point. WHO describes acuity-based triage as distinguishing patients requiring immediate intervention from those who can wait. Our resulting software requirement is that administrative work must not become a prerequisite for emergency escalation. Clinical assessment and treatment remain professional tasks under local protocols, not invented software rules. See source [1].

```mermaid
flowchart TD
  A[Arrival and initial screening] --> B{Emergency identified?}
  B -->|Yes| E[Emergency handoff]
  B -->|No| Q[Issue and call queue ticket]
  Q --> I[Resolve identity and affiliation]
  I --> P[Open encounter and attach payment policy]
  P --> N[Append vitals and update latest view]
  N --> C{Clinical release?}
  C -->|Pending| R[Clinical review and reassessment]
  R --> C
  C -->|Released| D[Reserve doctor and obtain handoff acceptance]
  R -->|Emergency escalation| E
```

This is a conceptual process diagram, not executable BPMN. In addition to the illustrated branch, emergency escalation can interrupt **every active stage**, including waiting, registration, finance and dispatch. The review loop ends through release, escalation or another explicit disposition; it must not spin automatically or wait indefinitely without an escalation policy.

For fever, the workflow records an observation/alert, requests clinical review and records interventions and reassessments. A clinician records whether normal dispatch may resume. No treatment, medication, universal temperature threshold or rule requiring temperature normalization is specified here. The observation and any active alert are time-scoped and linked to the encounter; they are not a permanent `patient.hasFever` Boolean.

Treat ECU as the configured emergency receiving unit. Immediate care and provisional documentation must be possible without waiting for the ordinary registration path; identity reconciliation can follow. A request to an unavailable ECU is not a successful admission: retain a pending escalation and invoke the facility's alternate handoff process.

## 4. Decompose the root into reusable capabilities

These are logical responsibilities, not a requirement to deploy ten services. Several can be modules in one application while retaining their contracts.

| ID / capability | Subcomponents | Public result and reuse boundary |
| --- | --- | --- |
| R0 ReceptionCoordinator | Stage transition, prerequisite check, correlation, interrupt routing, cancellation/recovery | Owns case progress; orchestrates the other capabilities without owning their records |
| R1 ArrivalQueue | Ticket issuance, waiting-line policy, call/recall, attendance/no-show | Ticket and called/served/left events; reuse in laboratories, pharmacies and public service desks |
| R2 PatientIdentity | Registry lookup, match classification, clerk confirmation, registration, provisional identity/reconciliation | Confirmed or provisional patient reference; reusable party-resolution core with a healthcare wrapper |
| R3 Affiliation | Evidence retrieval, validity policy, affiliation classification, review/refresh | Verified, confirmed-none or unresolved disposition; configurable for employer, insurer or membership schemes |
| R4 EncounterOpening | Episode-key check, open/reuse decision, encounter creation, patient association | One encounter reference for the intended visit/episode; reuse across outpatient departments |
| R5 VitalSigns | Capture task, measurement validation, observation recording, missing/refused status | Observation references and completion/review status; reusable measurement capture with clinical configuration |
| R6 ClinicalReadiness | Clinical screening task, alert assessment, fever review, reassessment, release decision | Release, review or emergency disposition; generic review lifecycle with professionally governed content |
| R7 EmergencyHandoff | Preemption, provisional case support, receiving-unit request, acceptance/alternate route, later reconciliation | Accepted emergency handoff or explicit pending escalation; reusable urgent escalation lifecycle |
| R8 PaymentDisposition | Policy evaluation, coverage/waiver/defer checks, financial-task request, disposition recording | Proceed, defer, waive, routine administrative review or policy error; actual payment is a separate operation |
| R9 ConsultationDispatch | Eligible-provider discovery, ranking, dispatcher choice, atomic reservation, notification, acceptance/release | Accepted assignment or waiting/reselection; reusable capacity allocation with healthcare eligibility rules |

Every row can have its own component card and independent tests. Reusing R1 never requires importing R2–R9. Reusing the whole root requires providing its declared dependencies, not copying their implementations into every hospital.

## 5. Define shared data contracts and ownership

Define these before connecting ports. Keep records small and refer to separately owned records by typed IDs.

| Record / owner | Minimum design information |
| --- | --- |
| Arrival / Reception | Arrival ID, facility, service, arrival time, correlation ID |
| ReceptionCase / Coordinator | Case ID, arrival reference, current stage, interruption status, revision, disposition |
| QueueTicket / Queue | Internal ticket ID, queue ID, session/day, display number, status, issued time |
| Patient and IdentityEvidence / Registry | Stable patient ID, identifier issuer/value, identity status, verification provenance |
| CasePatientLink / Coordinator | Case reference, patient reference, link status and reconciliation provenance |
| AffiliationAssessment / Affiliation | Patient, scheme/provider, verified/none/unresolved status, validity period, evidence source and checked time |
| Encounter / Encounter service | Encounter ID, patient reference, facility, visit/episode key, lifecycle and encounter type |
| Observation / Clinical record service | Subject/encounter, code, value and unit, observation status, measured time and recorder |
| ClinicalReview / Clinical task service | Case/encounter, reason, requested/active/completed status, reviewer and disposition |
| ClinicalAlert / Clinical record service | Patient/encounter reference, source observation, active/resolved status and times |
| PaymentDecision / Finance | Case/encounter, policy version, disposition, currency/amount if relevant, reasons and evidence references |
| ProviderSlot / Assignment owner | Provider, facility/service eligibility, shift/availability, capacity and revision |
| Assignment / Assignment owner | Encounter, reserved slot/provider, lifecycle, reservation token and receiving acceptance |
| AuditEntry / Audit service | Actor, operation, subject references, outcome, policy, time and correlation; omit unnecessary clinical content |

Patient identifiers need an issuer/namespace; names alone are not an identity key. Queue display numbers are local labels, not globally unique patient or encounter IDs. An affiliation decision is separate from a payment decision.

FHIR's distinction between Patient, Encounter and Observation is a useful interoperability reference [2–3]. These proposed records are not FHIR-conformant resources. An explicit versioned mapping/adapter is a later deliverable.

**Current LCE encoding:** Data records support required Boolean, integer and string fields, plus typed collections of flat records. Use explicit status strings and validation components for allowed statuses. For optional links, use a separate link entity with zero rows until known, rather than a fake patient foreign key. Use scaled integers with documented units for measurements and integer minor units plus currency for money. The engine does not automatically validate timestamps, status enumerations, clinical units or currency policy. Missing observations need explicit status/absence records; never represent a missing temperature as zero.

## 6. Separate reusable decision components from effects and people

| Leaf family | Examples | How it executes |
| --- | --- | --- |
| Pure decision | Lookup classification, affiliation eligibility, dispatch prerequisites | Explicit inputs to a deterministic Components definition |
| Owned-state operation | Issue a ticket, change case stage, reserve capacity | Decision plus guarded atomic commit, revision and idempotency semantics |
| External adapter | Query registry, persist encounter, payment provider, send notification | Implemented integration with declared failure/retry contracts |
| Human task | Confirm identity, take vitals, assess emergency, manage fever, accept handoff | Request, authorized actor action, recorded completion or escalation |

A human task is not a primitive that magically performs care. A pure `select` cannot execute a database write. Decomposition stops at explicitly supported engine semantics, or at a clearly marked adapter/human boundary requiring implementation.

## 7. Trace every capability down to its leaves

The operation names below match current pure primitives where shown in code formatting. State, adapter and task leaves are separate from the pure primitive catalog.

| Capability | Reusable decision leaves → pure primitives | Other required leaves |
| --- | --- | --- |
| R0 Coordinator | StageEquals → `equal`; CanAdvance → `and`, `not`; NextStage → `select`; case payload → `record_make` | Revision-checked state transition, durable receipt, conditional effect, task cancellation and explicit interrupt protocol |
| R1 Queue | CanIssue/CanCall → `equal`, `and`, `not`; IncrementSequence → `add`; StablePriorityChoice → `less_than`, `equal`, `and`, `or`, `select` | Atomic queue owner; collision-safe ticket ID; display/printer/call adapter; authorized call/no-show task; future clock/scheduling |
| R2 Identity | MatchCount → `collection_count`; ClassifyLookup → `equal`, `select`; SameIdentifier → `equal`, `and`; allowed registration → `and`, `not` | Registry query, duplicate-safe registration transaction, clerk confirmation and reconciliation |
| R3 Affiliation | WithinValidity → `less_or_equal`, `and`; SchemeMatches → `equal`; classify verified/none/unresolved → `and`, `not`, `select` | Evidence query, verification task, versioned policy, time supplied explicitly |
| R4 Encounter | SameEpisode → `equal`, `and`; OpenOrReuse → `select`; EncounterRequest → `record_make` | Idempotent encounter owner/adapter; uniqueness by agreed episode key; provisional emergency linkage |
| R5 Vitals | UnitMatches → `equal`; WithinRepresentationBounds → `less_or_equal`, `and`; RecordObservation → `record_make`; read fields → `record_get` | Human/device capture, observation persistence, unit conversion adapter, provenance and absence handling |
| R6 Readiness | ThresholdComparison → `less_or_equal`; ReviewRequired/CanRelease → `and`, `or`, `not`, `equal`, `select` | Approved protocol data; clinician assessment, intervention/reassessment tasks; encounter-scoped alert lifecycle |
| R7 Emergency | IsEmergencyDisposition → `equal`; RouteEmergency → `select`; suppress routine readiness → `not`, `and` | Preemptive workflow transition, cancel/release pending routine work, request emergency handoff, professional acceptance and reconciliation |
| R8 Payment | PolicyCondition → `equal`, `less_or_equal`, `and`, `or`, `not`; ChooseDisposition → `select`; simple totals where applicable → `add`, `subtract` | Authoritative policy/coverage inputs; billing and payment adapters; waiver/defer authorization; currency rules |
| R9 Dispatch | CandidateEligible → `equal`, `less_than`, `and`; BetterCandidate → `less_than`, `equal`, `and`, `or`, `select`; HasCapacity → `less_than` | Workforce query, dispatcher action, atomic reservation and release, receiving acceptance, future expiry timer |
| Shared access/audit | ScopeMatches → `equal`, `and`; DecisionEnvelope → `record_make`; selected fields → `record_get` | Identity/authentication adapter, enforced authorization at operation boundaries, append-only audit/storage policy |

This table covers the behavior leaves but does not turn integrations into available LCE features. General database queries, arbitrary filtering/sorting/folding of collections, automatic human workflows and wall-clock timers are not supplied by the current pure evaluator.

## 8. Author the first pure component: EntryRoute

This is a software routing decision based on a professionally supplied assessment; it does not diagnose an emergency.

An importable [EntryRoute bundle](../examples/composites/reception-entry-route.json) accompanies this guide. Its four independently specified truth-table tests pass with the current Go component checker. You can either build it using the steps below or choose **Components → Import bundle** and select that file, then inspect **Composition** and **Evaluate & test**. If you change an already installed definition, including its saved layout, use a new version rather than overwriting its immutable identity.

1. Open **Components → New definition**.
2. Set ID `health.reception.entry-route` and name `Entry route`. Keep the definition local until tested.
3. In **Typed interface**, add inputs `assessmentRecorded:boolean` and `emergencyIdentified:boolean`.
4. Add outputs `route:string` and `routineAllowed:boolean`.
5. In **Composition**, use the left-side **Component library → Primitives** to drag or add two Select nodes, one Not node and one And node. Select each placed node and configure its required bindings in the right inspector. Bind the graph as follows:

| Node | Operation and bindings |
| --- | --- |
| knownRoute | `select(condition=assessmentRecorded, trueValue="routine", falseValue="awaitAssessment")` |
| finalRoute | `select(condition=emergencyIdentified, trueValue="emergency", falseValue=knownRoute.result)` |
| noEmergency | `not(value=emergencyIdentified)` |
| allowRoutine | `and(left=assessmentRecorded, right=noEmergency.result)` |

6. Bind `route` to `finalRoute.result` and `routineAllowed` to `allowRoutine.result`.
7. In **Evaluate & test**, enter independent expected values:

| Assessment recorded | Emergency identified | Expected route | Routine allowed |
| --- | --- | --- | --- |
| false | false | awaitAssessment | false |
| true | false | routine | true |
| false | true | emergency | false |
| true | true | emergency | false |

8. Validate, evaluate every row, then install/export the tested version. Call this component from larger decision definitions through its exact version.

To repeat the supplied bundle check without a database:

```sh
go run ./cmd/componentcheck --test examples/composites/reception-entry-route.json
```

The emergency input represents a trusted assessment/escalation signal. Missing final paperwork must not suppress that signal. Actor authorization and escalation recording belong to the task/adapter and owning state machine.

## 9. Build the other small decisions before their stateful wrappers

### IdentityLookupDisposition

Inputs: `lookupCompleted:boolean`, `matchCount:integer`. Output: `action:string` and `inputValid:boolean`.

- `inputValid = less_or_equal(0, matchCount)`.
- `countIsZero = equal(matchCount, 0)`; `countIsOne = equal(matchCount, 1)`.
- Nested `select` nodes return `register`, `confirmMatch` or `resolveAmbiguity` for a completed valid lookup; otherwise `retryOrManualReview` or `invalidInput`.
- Test zero, one, several and negative counts, and failed lookup with zero count. Failed lookup must never automatically become permission to register.

A query returning one record still needs the configured identity verification. Do not use `collection_at(0)` on an empty collection and expect a Select node to protect it: Select is eager. Keep extraction in a separately invoked valid-result stage, or supply an already validated candidate.

### AffiliationDisposition

Inputs include verification outcome, matching scheme and explicit validity facts/time. Outputs include `status:string`, `noAffiliation:boolean` and `reviewRequired:boolean`.

Use `equal`, `less_or_equal`, `and`, `not` and `select`. Only a confirmed-none outcome sets `noAffiliation=true`; unknown, unavailable, contradictory and expired evidence have explicit policy-dependent outcomes. An expired membership does not silently prove absence of all affiliation. Test validity endpoints and pending verification separately.

### ReviewRequirement and ClinicalRelease

Separate measurement validation, configurable threshold comparison and clinician disposition. `less_or_equal(policyThresholdScaled, measuredValueScaled)` is a reusable inclusive-threshold comparison; it is not a fever diagnosis. Its caller must supply compatible units and an approved applicable policy. The final clinical disposition is supplied by an authorized professional. Test missing/invalid measurement, review pending, release, escalation and reopening after a new assessment.

### RoutineDispatchReady

Inputs: `identityResolved`, `encounterOpen`, `observationsAccepted`, `clinicalRelease`, `financialProceed`, `emergencyActive`, all Boolean. Output:

```
ready = identityResolved AND encounterOpen AND observationsAccepted
        AND clinicalRelease AND financialProceed AND NOT emergencyActive
```

Implement this with five `and` nodes and one `not` node. Test the all-ready case, each missing prerequisite and emergency precedence. `observationsAccepted` is a governed workflow disposition: an authorized reason for missing measurement can be represented without inventing a measurement. `financialProceed` can mean covered, paid, waived or deferred according to policy; it is not synonymous with cash received.

### CandidateEligible and ChooseBetterCandidate

Eligibility compares facility/service compatibility, qualifications supplied by the workforce authority, duty status and remaining capacity. Prefer an eligible candidate over an ineligible one, then apply the configured ranking, then an explicit stable integer tie-break rank. Build the comparisons from `equal`, `less_than`, `and`, `or` and `select`.

For the first bounded prototype, compare two explicitly supplied candidates. Validate nonnegative capacity and unique tie-break ranks. Return `candidateAvailable=false` when neither is eligible. A general roster query and unbounded ranking loop require an adapter or new bounded collection execution support; do not claim they exist because a two-candidate selector works.

Selection is a proposal. The authoritative owner must reserve capacity before an assignment is reported. A stale revision requires reading current state and making a new decision/request; replaying the old command must retain its original request and result.

### PaymentDisposition

For the initial model, consume an explicit policy result: `proceed`, `defer`, `waive`, `reviewRoutine` or `policyError`. Validate it with equality/Boolean operations and derive `financialProceed`. A richer configurable decision table can be composed later. Do not invent prices, coverage guarantees, legal rules or a requirement to withhold care. Emergency routing bypasses this routine gate.

## 10. Wrap decisions in owned-state components

For each owner, define commands as **inputs → pure decision → accepted writes/effects**. Use LCE's existing revision checks and receipt replay rather than implementing a fake transaction with visual arrows.

| Owner | State and commands to design | Independent checks |
| --- | --- | --- |
| Queue owner | Counter/ticket status; Issue, Call, Recall, MarkServed, MarkLeft | Duplicate Issue returns the same ticket; concurrent issue cannot reuse the committed sequence |
| Reception case | Stage, linked IDs/statuses, emergency state, handoff status; Start, RecordResult, Escalate, Cancel | Invalid transition denied; interrupt precedence; late routine results cannot reopen a completed/emergency case |
| Encounter owner | Episode key, encounter reference/lifecycle; OpenForVisit, LinkIdentity | Same episode/request cannot create duplicates; separate visits remain separate |
| Clinical task owner | Review status, assessment version, disposition; RequestReview, RecordAssessment, Release, Escalate | Release requires the authorized current review; new assessment can invalidate an old release |
| Assignment owner | Capacity, reservation and acceptance status; Reserve, Accept, Release | Two competing reservations cannot overbook; acceptance and cancellation races have explicit outcomes |

The production registry and finance owners are separate authoritative dependencies. Tests may provide explicit synthetic responses, marked as test adapters. Do not merge independently owned hospital records merely to fit a diagram.

In State, choose **New state machine**, declare slots/commands, select exact tested decisions, bind owned state and command inputs, and map accepted results to writes/effects. Use durable slots for the facts that must survive modeled restart. Supply your own expected final state, revisions, receipts and effects.

The current runner tests serialized command order and explicit restarts. It does not establish real distributed concurrency, durable production sessions, database transactions or authorization merely by simulating them.

## 11. Specify interruption and handoff races

Give each pending task/reservation a case reference and generation/assessment revision. On emergency escalation, the coordinator commits emergency state and stops authorizing routine transitions. It requests cancellation/release of outstanding routine work; recipients must reject stale task generations or reconcile already-committed work explicitly.

Test both orderings of dispatch versus escalation. A cancelled notification is not proof that a doctor never received it. Keep a distinct record of reservation release, receiving acceptance and emergency handoff. The clinical team must be alerted if conflicting handoffs occurred.

Business request IDs survive retries. A retry of the same request uses the same ID and payload. A genuinely changed request after a revision conflict gets a new ID and remains linked to the original attempt. This prevents both accidental duplicate effects and silent mutation of historical requests.

## 12. Connect small collaboration experiments

In **Messages**, pin the required State definitions, create owners and map effect payloads to typed command inputs. Use explicit dispatch and delivery steps, then independent expected owner and message outcomes.

Begin with two separate experiments:

1. Queue ticket issued → reception case records ticket. Lose the acknowledgement after the receiver commits; retry and verify one recorded ticket.
2. Dispatch request → assignment reservation → reception assignment result. Interleave emergency escalation and verify the stale routine path cannot complete normally.

These are contract experiments, not an automatic reception workflow. v0.7 has explicit ordered delivery, a bounded eight-owner model and no automatic scheduling, human-task UI, clock or external transport. A larger diagram must be split into focused experiments or await additional execution support; increasing visual size does not remove the engine's bounds. Test duplicate business requests as well as duplicate transport delivery, since they are not the same guarantee.

## 13. Verify reusable parts and the whole reception contract

| Scenario | Expected evidence |
| --- | --- |
| Existing patient, verified affiliation, routine release, doctor available | One intended encounter and one accepted consultation handoff |
| New patient with successful zero-match lookup | Registration accepted once, then one encounter; no duplicate registration on retry |
| Several possible patients | Identity review; no automatic merge or arbitrary first match |
| Registry unavailable | Explicit unresolved lookup; no false not-found result |
| Confirmed no affiliation | Time-scoped none disposition and flag; configured payment policy runs |
| Affiliation unavailable/expired/contradictory | Distinct review outcome; not converted to confirmed-none |
| Missing or invalid observation | Reason/review recorded; no fabricated zero value |
| Fever review pending | Routine dispatch not released; clinical review is visible |
| Authorized clinical release | Routine process may resume if other prerequisites hold |
| Emergency before ticket, during registration, finance or dispatch | Routine gates bypassed; emergency handoff requested; no false success before acceptance |
| ECU unavailable | Pending escalation and alternate handoff action; no invented bed/admission |
| No eligible doctor | Waiting/reselection with a defined escalation policy; no invented assignment |
| Two dispatchers compete for one remaining slot | At most one reservation commits; other request sees conflict or rejection |
| Duplicate click, lost reply or lost acknowledgement | Same business result; no duplicate clinical record, charge, ticket or assignment |
| Restart after commit | Durable modeled facts/receipts survive; no duplicate effects on replay |
| Late result after emergency/cancellation | Retained as evidence or reconciled; cannot reactivate a stale routine stage |
| Unauthorized actor or another tenant without permission | Operation rejected at the enforcing boundary; denial auditable without exposing the record |

Define expected counts and state **before** executing tests. A green primitive truth table is not evidence that an external database, human task or entire hospital workflow works.

To prove reuse, configure the same Queue and Assignment definitions for a pharmacy desk or laboratory. Their contracts and implementation should remain unchanged; only configuration and domain adapters should differ. Then instantiate HospitalReception for two facilities with different affiliation/payment policies and separate state.

## 14. Package from the bottom back upward

The design direction was top-down. Implementation/testing naturally comes back upward:

1. Freeze the data contract and smallest tested pure decisions.
2. Compose larger decisions from exact installed versions.
3. Wrap decisions in owned-state capabilities and test restart/conflict/replay.
4. Verify collaboration contracts and independent handoff outcomes.
5. Bind real adapters and human tasks only when their implementations exist and pass tests.
6. Publish the reusable Reception contract with dependency locks, policy requirements and supported capabilities.
7. Instantiate it inside a hospital application; bind existing shared registry/finance/workforce services by reference.

Do not label an unresolved placeholder executable. A future application or system package can encapsulate this entire capability, but shared services keep their own ownership and identity.

## 15. What can be done in LCE now

| Work | Current path | Limit |
| --- | --- | --- |
| Top-down component design | Document → Hospital reception example → Design → Process flow | Shared component document, declared boundaries and child placeholders; joint stateful hierarchy execution remains unavailable |
| Workflow contracts | Implement → Workflow implementation, then Verify; standalone Workflows inspection also remains | Independently authored workflow-local execution; no automatic process-plan conversion, nested workflow calls or live clinical services |
| Shared types and relationship fixtures | Implement → Data, then Verify for fixtures | Flat required scalar records; no SQL generation or live patient database |
| Pure rules and nested reuse | Implement → Inputs & calculations; Verify for local or component contract tests | Sixteen pure operations; bounded acyclic composition, no effects |
| Owned transitions and retries | Implement → State, then Verify for scenario/expectations | Bounded finite experiments, not deployed state services |
| Human/adapter tasks and workflow routing | Implement → Workflow implementation, then Verify for explicit responses and interrupts | Finite synthetic experiments, no live clinical services or authorization enforcement |
| Owner-to-owner handoff failures | Implement → Messages, then Verify for delivery scenarios | Explicit steps and bounded owners; no automatic broker |
| Resource/deployment experiments | Design, Deployment and Experiments | Separate timed model; not coupled to these reception decisions yet |

The complete pure leaf catalog is: `identity`, `equal`, `less_than`, `less_or_equal`, `and`, `or`, `not`, `select`, `add`, `subtract`, `concat`, `record_make`, `record_get`, `collection_count`, `collection_at`, `collection_append`. Literals, ports, bindings and nested component calls are modeling constructs, not extra pure primitive operations.

The shared component document now gives these responsibilities a common authoring
identity and hierarchy. The existing workflow engine connects tasks, pure
decisions and modeled ownership in one independent executable artifact. A broader
project/system registry, live external adapters, nested workflow calls and
generated applications remain separate capabilities. This reference design
supplies acceptance criteria for extending them.

## Sources and implementation contracts

1. WHO, [Interagency Integrated Triage Tool](https://www.who.int/tools/triage), checked 17 November 2026. Supports acuity prioritization; the software interruption model above is our engineering design derived from that requirement.
2. HL7 FHIR R5, [Encounter](https://hl7.org/fhir/R5/encounter.html). Reference for distinguishing the care interaction from the patient identity.
3. HL7 FHIR R5, [Observation](https://hl7.org/fhir/R5/observation.html). Reference for separately represented measurements and observations.
4. LCE [design hierarchy](DESIGN_HIERARCHY.md), [composition](COMPOSITION_CONTRACT.md), [data](DATA_CONTRACT.md), [state](STATE_CONTRACT.md), [delivery](DELIVERY_CONTRACT.md), and [component authoring](COMPONENT_SDK.md) contracts. These and the source code define current execution support.
