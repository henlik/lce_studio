# Scheduling project: complete engineering-plane walkthrough

To author the project yourself from planning through final evidence, start with
the [build-it-yourself learning guide](SCHEDULING_PROJECT_BUILD_IT_YOURSELF.md).
Its [complete component blueprints](SCHEDULING_PROJECT_COMPONENT_BLUEPRINTS.md)
give every port, node binding and native test vector. This document remains the
reference run guide and the archive of all supplied task files.

This manual takes you from a first verified run to authoring the complete
scheduling project inside SDL STUDIO. RM, DM, EDF, partitioning, analysis,
feasibility planning, job execution and the result are editable component
models. The generic experiment runner executes them; a separate handwritten
scheduler program is not needed for these engineering experiments.

The reference project and its native tests are included. Start with the quick
exercise below, then work through chapters 1–14 to understand or rebuild each
model. Use the same imported datasets and independent expectations while
changing one model at a time. You do **not** need to enter sixty task lists,
write hundreds of command steps, or copy observed outputs into expected fields.

Sources: the supplied `project (3).pdf` (§§3–4 and §8), the supplied course book
`1.pdf`, and `tests (1).zip`. Appendix A preserves all 60 task files (201 tasks).
Appendix B gives independent one-core schedule outcomes. The workbench also
includes independent expectations for 4,320 requests.

The existing short State/Workflow editors keep their original limits.
**Engineering → Simulation → Project experiments** is the integrated execution
workspace. Its checked repetition, persistent checkpoints, immutable receipt
journal, cancellation and paged evidence support long experiments without
constructing a long hand-written State Scenario.

## Start here: your first three verified runs

### A. Load the updated platform

From the repository directory, rebuild your existing studio and refresh the
browser:

```sh
docker compose up -d --build --no-deps studio
```

This command assumes your development database is already running. Sign in
with an Admin or Engineer account to author and run experiments. Viewers can
inspect saved results and export evidence.

Before opening a native model over an earlier editor draft, export that draft
if you want a separate copy. The experiment workspace does not replace your
existing manually authored two-task components.

### B. Import once and choose one exercise

1. Open **Engineering → Simulation → Project experiments**.
2. Open **Datasets & matrix**. The scheduling reference is loaded as a pinned
   plan. **Open scheduling reference** restores it deliberately when needed.
3. Click **Use supplied task sets**. All 60 files become separate typed datasets.
   Alternatively click **Import delimited file or ZIP** and choose your archive.
4. Click **Clear selection**.
5. In **Find datasets**, enter `synchronous/constrained/taskset-7`.
   The text also occurs inside `asynchronous`, so select the exact
   `tests/synchronous/constrained/taskset-7` checkbox. You can click its filename
   to inspect the two records.
6. Under **Matrix preset**, select **One core · three policies**, then click
   **Apply matrix preset**. Leave the common request at RM, 1, FF, DU; the matrix
   supplies RM/DM/EDF in turn.
7. Confirm the preview ends in **3 selected**. The all-dataset total still says
   **180 cases** when all 60 imported files remain in the workspace. Only the
   selected dataset is submitted by **Run selected datasets**.
8. Click **Use reference expectations**. The expectation map is indexed by exact
   typed input hashes. You do not have to type a hash or an expected Job record.
9. Name the suite `First scheduling check`, then click **Run selected datasets**.

### C. Read the result

The interface switches to **Runs & evidence** and polls the saved suite. You can
leave the page or close the browser: the server continues queued work. Reopen
Project experiments and select the saved suite to resume viewing it.

For this file, expect:

| Algorithm | Normal result | Explanation |
| --- | ---: | --- |
| RM | 3 | Exact synchronous response-time analysis proves failure |
| DM | 3 | The same negative analytical proof applies |
| EDF | 4 | A simulated T2#1 misses at time 3 with 1 unit remaining |

Each should say **Expectations passed**. That phrase means the recorded output
matches the independent expectation. It does not mean that every task set is
schedulable: an expected rejection is a passing test.

Expand the dataset's case group and click **Inspect** on the row whose output
is `exitCode=4`; this is EDF in this exercise. In the selected run, expand
**Current variables and owned state** to confirm `request.algorithm` when
needed. Inspect its outputs, recorded State changes and activity plot. T1
executes 0–1, T2 executes 1–3, and the deadline-miss flag changes at 3.
Analytical RM/DM results correctly have no invented CPU-execution bars.

## Test repeatedly without repeating the setup

Use this routine after changing a model:

1. In **Plan & models**, click **Test all component models**. The six public
   calculation roots (four preparation models and two State handlers) contain
   native definition tests. Inspect any failed row before running a campaign.
   A model with zero tests is labelled **Unverified**, never silently passed.
2. Return to **Datasets & matrix**. Keep the imported datasets. Select only the
   file relevant to the edit, apply a preset, and run the selected cases.
3. Once those pass, use **One core · three policies** with all 60 datasets for
   **180 cases**.
4. Use **Two-core partition matrix** for **1,440 cases**, or
   **Full 1/2/4-core matrix** for **4,320 cases**. These execute every selected
   request independently. Larger campaigns take longer; the preview shows the
   workload before you start.
5. In Runs & evidence, **Rerun failed** or **Rerun incomplete** creates
   a new suite with the original exact plan, inputs, expectations and budgets.
   Original evidence remains available. If you changed the model itself, create
   a new suite from the edited plan so its new pin is actually tested.
6. **Pause suite**, **Resume suite** and **Cancel unfinished cases** control all
   eligible cases together. Completed evidence stays unchanged. Individual-run
   controls are also available.
7. Export the suite summary for your ledger; export a selected run for its
   definition, inputs, checkpoint and hash-chained evidence. Downloads stream
   without collecting a long run into a browser textarea.

**Resume suite** resumes paused work. Cancelled cases need a new run through
**Rerun incomplete** or a newly submitted suite. Retry buttons retain the
original budgets. To increase a budget after a resource-limit result, use
**Load pinned inputs**, edit **Execution limits**, and submit a new suite.

The included reference accepts code 3 or 4 for independently known negative
cases when different valid analytical shortcuts are possible. Dedicated model
checks still verify the individual proof routes. True asynchronous arbitrary
RM/DM cases use the documented unsupported route when no implemented direct
proof applies. An operational budget exhaustion is a separate incomplete
result, not that unsupported mathematical route.

**Changing a supplied task's values changes its input hash.** An unmatched case
remains unverified until you provide independent expectations. Use **Import
expectations JSON** for your own fixture map, or edit the advanced expectation
JSON. Never use a just-observed output as its own independent expected result.

### What each experiment screen does

| Screen | Work done here |
| --- | --- |
| **Plan & models** | Inspect execution stages; edit routes, typed bindings and repetition; test, open, download or replace exact native models |
| **Datasets & matrix** | Import once; select datasets; set common inputs, matrix axes, expectations and execution limits |
| **Runs & evidence** | Follow saved work; inspect results, State changes and execution spans; control runs/suites; rerun or export |
| **Open native editor** | Edit a calculation or State model in its existing specialized canvas; use **Return to project experiments** afterward |

Use **Export input draft** to save the editable plan, import mapping, datasets,
matrix, expectations, budgets and any pending source buffers. Browser metadata
retains the selected saved suite/run; it does not silently persist megabytes of
editable inputs or evidence. Saved suites retain their submitted inputs on the
server. Unsubmitted changes need an input-draft export if you want a separate
recoverable copy.

## Model-authoring chapters

1. [Project boundary and acceptance contract](#1-project-boundary-and-acceptance-contract)
2. [Studio navigation and the repeated component recipe](#2-studio-navigation-and-the-repeated-component-recipe)
3. [Top-down design](#3-top-down-design)
4. [Data contracts](#4-data-contracts)
5. [Arithmetic and collection tools](#5-arithmetic-and-collection-tools)
6. [Validate and classify task sets](#6-validate-and-classify-task-sets)
7. [RM, DM and EDF job selection](#7-rm-dm-and-edf-job-selection)
8. [Multiprocessor partitioning](#8-multiprocessor-partitioning)
9. [Analysis without simulation](#9-analysis-without-simulation)
10. [Feasibility-interval planning](#10-feasibility-interval-planning)
11. [Job releases and job lifecycle](#11-job-releases-and-job-lifecycle)
12. [One complete simulation tick](#12-one-complete-simulation-tick)
13. [State owner and scenario construction](#13-state-owner-and-scenario-construction)
14. [Project result and orchestration](#14-project-result-and-orchestration)
15. [Execute the supplied test sets](#15-execute-the-supplied-test-sets)
16. [Execution graph and evidence](#16-execution-graph-and-evidence)
17. [Engineering-plane completion gate](#17-engineering-plane-completion-gate)
18. [Export and later implementation choices](#18-export-and-later-implementation-choices)
19. [Appendix A: all supplied task sets](#appendix-a-all-supplied-task-sets)
20. [Appendix B: independent reference outcomes](#appendix-b-independent-reference-outcomes)

## 1. Project boundary and acceptance contract

### 1.1 What the project requires

Create a checklist with these rows in your exercise notes:

| Requirement | Engineering artifact | Evidence required |
| --- | --- | --- |
| Read `offset;wcet;deadline;period` | Input boundary and Task contract | Correct records and malformed-input examples |
| RM priority assignment | Job comparator and selector | Smaller period wins |
| DM priority assignment | Job comparator and selector | Smaller relative deadline wins |
| EDF priority assignment | Job comparator and selector | Smaller absolute job deadline wins |
| Multiple jobs of the same task | Active Job collection | An earlier unfinished job survives the next release |
| Appropriate feasibility interval | Planner with an explicit theorem per supported combination | Correct scope, endpoint and termination |
| Decide without simulation when possible | Analytical result component | Exact positive/negative proof, or explicit fallback |
| First Fit / Next Fit / Best Fit / Worst Fit | Partitioner | Different placements and failed placement |
| Increasing/decreasing utilization order | Stable task ranking | Exact ordering, including ties |
| One or more identical cores | Assigned tasks and per-core simulation | No job migration; at most one running job per core |
| Stop at the first deadline miss | Tick and project result | Committed first-miss witness; no later work |
| Deterministic termination | Bounded operators, proved interval and operational limits | Identical reruns; no incomplete result advertised as final |
| CLI and exit codes | Request/result contracts | Complete mapping below |
| Optional execution visualization | State evidence timeline | CPU lanes, job identities and clear miss marker |
| Explanation for oral defense | Component descriptions and saved experiments | Explain the priority, interval and verdict |

The later program boundary is:

```text
./project <task_file> -a edf|rm|dm [-m <#cores>] [-h ff|bf|nf|wf] [-s du|iu]
```

Defaults: `m=1`, `heuristic=ff`, `sort=du`. Algorithm is mandatory. The original
project's output codes are:

| Code | Meaning |
| ---: | --- |
| 0 | Schedulable, proved by an applicable analytical test or a completed simulation |
| 1 | Partitioning failed |
| 2 | Task-model / algorithm combination is unsupported, with a reason |
| 3 | Unschedulable, established without simulation |
| 4 | Unschedulable, established by a simulated missed deadline |

Keep `invalid_input`, `inconclusive` and `execution_error` as separate engineering
statuses. The assignment does not allocate codes for malformed syntax or an
exhausted studio budget. Do not disguise either as a mathematical proof or
silently map a budget failure to code 2. Resolve operational CLI errors when
implementing the actual program; retain them separately in this engineering
ledger now.

### 1.2 Task and job semantics

Each file row describes one periodic task:

```text
Oi;Ci;Di;Ti
```

Assign stable IDs `T1`, `T2`, … and `order=1`, `order=2`, … from file row order.
For job number `k`, starting at **1**:

```text
release(k)          = Oi + (k - 1) × Ti
absoluteDeadline(k) = release(k) + Di
initialRemaining(k) = Ci
```

Task deadlines are **relative**. Job deadlines are **absolute**. `D>T` does not
mean that a task is invalid. It means that multiple jobs of that task may be
active at once. A task is not a single mutable job record.

Use these modelling assumptions throughout: independent periodic tasks,
integer time, fully preemptive execution, identical unit-speed cores, zero
dispatch/context-switch overhead, partitioned scheduling with no migration,
and sequential execution of a task's jobs in release order under FTP.

Use deterministic tie-breaking throughout. This manual chooses task row order,
then earlier release / smaller job number. The project does not prescribe a tie
rule, so document this choice in the later report and test it explicitly.

**Checkpoint 1:** explain the difference between Task, Job, priority key,
feasibility endpoint and observed time. Do not continue until these are distinct.

## 2. Studio navigation and the repeated component recipe

### 2.1 Protect the work you already have

1. Open **Interface & behavior**.
2. Open **Document → Export workspace** and keep a dated recovery copy.
3. Return to **Home**. Use **New component** for this project; do not repurpose
   your earlier two-task exercises.
4. Name the root `Periodic scheduling project`, version `1.0.0`. The contextual
   creation dialog assigns its local identity automatically; it has no
   namespaced-ID field. Set personal native package IDs in the standalone
   calculation editor later, as shown in the learning guide.
5. Use Home to return to the list and resume work. Lock completed components and
   their owned parts only after the related tests pass; unlock deliberately
   before changing an installed design.

The existing reference and its guide remain useful:

- [Collection RM/DM guide](COLLECTION_SCHEDULING.md).
- [Reference workspace](../examples/scheduling/collection-fixed-priority.workspace.json).
- [Existing collection response-time analysis](../examples/analysis/collection-response-time.bundle.json).

Import the workspace with **Document → Import reusable components** when you
want its definitions alongside existing work. **Open workspace JSON** replaces
the current editable document. Save the current workspace before using that
operation.

### 2.2 Which screen does what

| Place | Use it for |
| --- | --- |
| **Design → Process flow** | Plan responsibility order, decisions and handoffs |
| **Design → Value connections** | Wire owned components' public typed values |
| **Implement → Inputs & calculations** | Build a pure executable data-flow graph |
| **Implement → Data** | Define exact records, entities, keys and fixtures |
| **Implement → State** | Declare owned values, commands and commit mappings |
| **Implement → Workflow implementation** | Optional explicit orchestration within its supported bounds |
| **Verify → Current model experiment / Inputs & tests** | Inputs, expected outputs and tests of the selected calculation |
| **Verify → Scenario** within State | Instances, initial overrides, command steps and final expectations |
| **Verify → Evidence** within State | Saved transitions, receipts and execution timeline |

A process arrow plans sequence. A calculation wire carries a value. The process
diagram does not execute an arbitrary hierarchy of Data, State and Workflow
aspects automatically. Build and test the native calculation or State aspect
that implements each responsibility.

If **Current model experiment** is missing, select the calculation component
itself rather than the enclosing State component. To test a State owner, use its
own **Scenario** view.

### 2.3 Use this recipe for each pure component below

This recipe is for creating a new helper or deliberately rebuilding a model.
For the supplied models, use **Test all component models** and the existing
independent dataset expectations. Edit one native model, replace its pin and
rerun the affected cases; do not re-enter the reference's tests every time.

1. Open **Home → New component** and enter the component's name and purpose.
2. Open **Implement → Inputs & calculations**. Add the facet if it is absent.
3. Open **Calculation interface** and add every input/output from the relevant
   table below. Choose the scalar type, exact record, or exact record collection.
4. Open **Calculations**. Show the component library and add the indicated
   primitives or previously tested component bundles.
5. Select every **Record field** node and explicitly choose the field to extract.
   Selecting a record input alone does not select its field.
6. Configure each node's input bindings from a public input, another node's
   output, or a correctly typed literal. Bind every public output.
7. For repeated or collection-heavy roots, choose **Execution limits → Collection
   processing**. Select the State profile separately later.
8. Click **Validate composition**. Fix every error before running tests.
9. Open **Verify → Current model experiment**. Add each independent test case,
   fill all inputs and all expected public outputs, then run definition tests.
10. Publish/install the valid version, or export its complete native bundle.
    When reusing it, select the exact version and digest. Do not retype or invent
    a digest.
11. Return Home and export the workspace at the end of the phase.

For an installed component, changing its content requires a new version. Exact
Data identity includes contract ID, version, digest and record name. Two records
with matching field names are not automatically interchangeable.

### 2.4 How to translate the formulas in this manual into nodes

Formulas below are wiring specifications, not text to paste into an expression
box. The calculation editor does not provide a general expression-language box.

| Formula | Canvas construction |
| --- | --- |
| `record.field` | **Record field**; connect record and select `field` |
| `a+b`, `a-b` | **Add**, **Subtract** |
| `a×b` | **Multiply** |
| `floor(a/b)` for nonnegative values | **Integer divide** |
| `ceil(a/b)` | **Ceiling divide** |
| `a<b`, `a=b` | **Less than**, **Equal** |
| `a<=b` | **Less or equal**, or Less than + Equal + **Or** |
| `p AND q`, `NOT p` | **And**, **Not** (Boolean inputs) |
| `if p then x else y` | **Select**, with exactly matching `x` and `y` types |
| New record with one changed field | Extract required fields; **Make record** with all fields bound |
| Reduce a collection | A published step component in **Fold collection** mode |
| Iterate a recurrence | A published step component in **Repeat until done** mode |

**Select is eager.** Both branches have already been evaluated. Guard a divisor
before connecting it to Divide. Do not put an invalid array access or overflow
in an unselected branch and expect Select to hide it.

For an until-step, inputs include `value` and fixed context; outputs must be
exactly `value` and `done:boolean`. A fold-step has `value`, `item` and context;
its only output is `value`. Configure the **occurrence** of the step to repeat or
fold. Check the resulting `completed` output before trusting `result`.

Use **Iteration evidence → Summary only** for structural scans. Keep the actual
job execution leaf visible so the timeline has an explicit activity witness.

### 2.5 Keep workspaces and bundles small

One editable component document supports at most 32 local definitions. Use
separate saved workspaces for `Contracts & arithmetic`, `Priority selection`,
`Partitioning`, `Analysis` and `Simulation` when necessary. Install/export tested
native bundles and reuse them rather than copying every public design wrapper
into one document. A calculation bundle supports at most 50 packages; a State
machine supports at most 64 distinct package locks across its commands.

Do not raise a limit mentally: if preparation rejects a graph, first simplify
or split it, then record a platform requirement if it still cannot fit.

### 2.6 Public interfaces of the supplied models

These are the actual replaceable calculation roots. The names used for smaller
helpers later in the manual describe the rebuilding exercise; they are not all
separate public stages in the project plan.

| Root ID suffix after `sdl.scheduling.project.` | Inputs | Public outputs |
| --- | --- | --- |
| `validate` | `tasks:collection<Task>`, `request:Request` | `valid`, `complete`, `reason`, `taskCount`, `proceed`, `result:PreparationResult` |
| `partition` | `tasks:collection<Task>`, `request:Request` | `assignedTasks`, `cores`, `hyperperiod`, `valid`, `complete`, `failed`, `reason`, `proceed`, `result:PreparationResult` |
| `analyse-core` | `tasks:collection<Task>`, `request:Request`, `core:Core`, `hyperperiod:integer` | `analysis:Analysis`, `interval:Interval`, `complete:boolean` |
| `finalize` | `analyses:collection<Analysis>`, `intervals:collection<Interval>` | `result:PreparationResult`, `simulationRequired`, `complete`, `proceed` |
| `initialize` and `tick` | The seven owned slots in §13 | `newJobs`, `nextNow`, `newStatus`, `accepted`, `complete`, `reason`, `stopped` |

The plan's **For each** stage supplies one `core` record to `analyse-core` and
collects its `analysis`/`interval` outputs. The State owner is
`sdl.scheduling.project.execution`; its two commands expose the six public
outputs documented in §13. Keep these boundaries and exact record identities
when replacing a supplied model. The canvas inspector shows the pinned model's
actual port names and types before replacement.

## 3. Top-down design

1. Select the project root and open **Design → Process flow**.
2. Add owned responsibilities with these names, in this order:
   `Read request`, `Validate and classify`, `Partition tasks`, `Analyse cores`,
   `Plan intervals`, `Simulate remaining cores`, `Produce result`, `Show evidence`.
3. Connect the ordinary successful path.
4. Add failure branches for invalid input, unsupported combination, failed
   partition, analytical rejection and simulated miss.
5. Add an analytical-success path directly to `Produce result`. Do not force a
   simulation merely to draw a chart.
6. Label the paths with actual conditions: `unsupported`, `partitionFailed`,
   `provedInfeasible`, `allCoresProved`, `needsSimulation`, `firstMiss` and
   `intervalsComplete`.
7. Open each responsibility and write its inputs, outputs and success condition
   before building its internals.

```mermaid
flowchart TD
  A[Task records and request] --> B[Validate and classify]
  B -->|invalid input| BAD[Input error and reason]
  B --> C[Partition if m > 1]
  C -->|cannot place| Y[Result 1]
  C --> D[Analyse every assigned core]
  D -->|unsupported per-core combination| X[Result 2 and reason]
  D -->|negative proof| Z[Result 3]
  D -->|all cores proved| OK[Result 0]
  D -->|remaining cores| E[Plan justified intervals]
  E --> F[Simulate each remaining core]
  F -->|first missed deadline| M[Result 4 and witness]
  F -->|all intervals complete| OK
  F -->|resource or driver incomplete| I[Inconclusive engineering evidence]
  OK --> G[Save evidence]
  M --> G
```

For one core, bypass the bin-packing partitioner and assign every task to core
1. This makes an overloaded uniprocessor task set an analytical rejection
(code 3), rather than a multiprocessor placement failure (code 1). State this
precedence in the eventual implementation.

**Checkpoint 3:** every terminal path has a distinct reason. The picture alone
does not count as an executable project integration test.

## 4. Data contracts

For this project, reuse the exact primary contract
`sdl.scheduling.project@1.0.0`. In **Plan & models → Exact data contracts**, download its
lock, then import/install it through the **standalone** Data workbench if you
are building new components that need the type picker. Follow the
[exact contract setup steps](SCHEDULING_PROJECT_BUILD_IT_YOURSELF.md#51-establish-the-contracts);
the embedded Data editor hides the File import/install actions.
Do not recreate an equal-shaped contract
under another ID and expect its ports to connect automatically.

The following field names are case-sensitive; unspecified field types are
`integer`. The primary contract owns Task, Job, Core, Request, Interval,
RunStatus, Analysis and PreparationResult. Internal helper records can live in a
separate auxiliary contract, which is already embedded in the reference models.
Create your own auxiliary types when rebuilding helpers; keep the public primary
contract unchanged so you can replace a stage without rebuilding all consumers.

### 4.1 Task and job records

| Record | Fields |
| --- | --- |
| `Task` | `taskId:string`, `order`, `offset`, `wcet`, `deadline`, `period`, `rank`, `coreId` |
| `Job` | `taskId:string`, `taskOrder`, `jobNumber`, `coreId`, `releaseTime`, `absoluteDeadline`, `remainingTime`, `period`, `relativeDeadline` |
| `Core` | `coreId`, `loadUnits` |
| `Request` | `algorithm:string`, `coreCount`, `heuristic:string`, `sortOrder:string` |

Use `rank=0`, `coreId=0` for an input Task that has not yet been ranked or
assigned. Actual core IDs start at 1. The `Core.loadUnits` denominator is the
shared integer hyperperiod used by the partitioning calculation.

The primary contract already declares entities `Tasks` keyed by `taskId`,
`Jobs` keyed by `taskId,jobNumber`, and `Cores` keyed by `coreId`, plus a unique
Task `order`. Inspect these keys rather than modifying the installed contract.
Use the same key design in a separate practice contract. Do not key Jobs by
`taskId` alone.

### 4.2 Scalar-only accumulator and result records

| Record | Fields |
| --- | --- |
| `GcdPair` | `a`, `b` |
| `Audit` | `valid:boolean`, `count`, `implicit:boolean`, `constrained:boolean`, `sameOffset:boolean`, `firstOffset`, `maxOffset`, `maxDeadline`, `totalWcet` |
| `Candidate` | `found:boolean`, `taskOrder`, `jobNumber`, `releaseTime`, `priority`, `index` |
| `CoreChoice` | `found:boolean`, `coreId`, `loadUnits` |
| `IterationState` | `value`, `iterations`, `done:boolean` |
| `Analysis` | `coreId`, `status:string`, `complete:boolean`, `taskOrder`, `responseTime`, `iterations`, `reason:string` |
| `Interval` | `supported:boolean`, `complete:boolean`, `requiresSimulation:boolean`, `coreId`, `start`, `end`, `origin`, `method:string`, `reason:string` |
| `RunStatus` | `initialized:boolean`, `stopped:boolean`, `deadlineMiss:boolean`, `status:string`, `exitCode`, `simulationUsed:boolean`, `firstMissTime`, `missCoreId`, `missTaskId:string`, `missJobNumber`, `message:string` |
| `PreparationResult` | `status:string`, `exitCode`, `complete:boolean`, `simulationRequired:boolean`, `reason:string` |

The integrated experiment returns final scalar ports `status`, `exitCode`,
`complete`, `simulationUsed`, `firstMissTime`, `missCoreId`, `missTaskId`,
`missJobNumber`, `reason`, plus assigned Tasks, Cores, Analyses and Intervals.
A separate ProjectResult record is unnecessary for the supplied stage interface;
you may define one in your own adapter if it helps a consuming design.

Records cannot contain other records or collections. Keep Tasks, Jobs, Cores,
Intervals and per-core analytical results in separate collections. A fold's
accumulator may itself be a collection. Use multiple public ports to return a
collection plus a scalar result; do not invent a nested-record field.

The first table and the primary records above describe the implemented public
schema. The auxiliary accumulator names describe the manual helper exercise;
the reference may use equivalent private accumulator records. Use the exact
embedded auxiliary lock when editing the supplied helper. Changing a public
contract changes its nominal identities and requires updating every consumer.

### 4.3 First Data fixture

1. Download and import the primary Data lock as described above.
2. Open **Implement → Data** and inspect Task, Job and Core on the structure canvas.
3. Confirm Task's ID/order keys and Job's compound taskId/jobNumber key.
4. If learning Data authoring from scratch, create equivalent records in a
   separate practice contract; those are separate nominal types, not replacements
   for the reference project contract.
5. In the fixture view, add two Task rows:

| taskId | order | offset | wcet | deadline | period | rank | coreId |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| T1 | 1 | 0 | 1 | 4 | 4 | 0 | 0 |
| T2 | 2 | 0 | 3 | 6 | 6 | 0 | 0 |

6. Validate the fixture. Install the unchanged exact primary contract for reuse.
7. Make a deliberately duplicated `taskId` fixture and confirm validation fails.
8. Restore the valid fixture.

A Data fixture is an example dataset. It does not automatically populate a
native calculation input or a State Scenario override. Enter those values only
for the small manual exercises below. The project runner's dataset importer
already supplies Task records to every matrix case; do not copy its files into
separate native fixtures or overrides.

**Checkpoint 4:** the valid fixture passes; duplicate identity fails; two Jobs
with the same `taskId` and different `jobNumber` are valid distinct jobs.

## 5. Arithmetic and collection tools

### 5.1 `GcdStep` and `GCD`

Create `GcdStep`: input `value:GcdPair`; outputs `value:GcdPair`, `done:boolean`.

| Node | Binding / setting |
| --- | --- |
| Read `a`, read `b` | Record field from public `value` |
| `bIsZero` | Equal: `b`, literal `0` |
| `safeB` | Select: condition `bIsZero`, true `1`, false `b` |
| `quotient` | Integer divide: `a / safeB` |
| `product` | Multiply: `quotient × safeB` |
| `remainder` | Subtract: `a - product` |
| `nextA` | Select: `bIsZero ? a : b` |
| `nextB` | Select: `bIsZero ? 0 : remainder` |
| `nextPair` | Make GcdPair: `a=nextA`, `b=nextB` |
| `done` | Equal: `nextB`, `0` |

Bind output `value=nextPair`. Test `(a=12,b=18)` gives `(18,12),done=false`;
`(6,0)` gives `(6,0),done=true` without division by zero.

Create `GCD`: inputs `a,b:integer`; outputs `gcd:integer`, `completed:boolean`.
Make the initial pair, add GcdStep, select **Repeat until done**, maximum 64,
and extract `result.a`. Propagate its `completed` output. Select Collection
processing on GCD: its declared 64-step work exceeds the standard pure budget.

Tests: `GCD(12,18)=6`, `GCD(7,13)=1`, `GCD(8,8)=8`. Scope: nonnegative inputs,
at least one positive. Reject an incomplete result.

### 5.2 Hyperperiod

Create a Task fold-step with `value:integer`, `item:Task`; output `value:integer`.
Compute `g=GCD(value,item.period)`, then `(value/g) × item.period`. Divide before
multiplying. Fold over Tasks with initial `1` to obtain hyperperiod `H`.

Do not silently discard GCD incompletion: the task-domain bound and tested
GCD bound must establish completion; otherwise use an explicit checked wrapper
that returns an inconclusive status rather than publishing the LCM.

Tests: periods `(4,6)` → `12`; `(5,10,15)` → `30`; `(30,30)` → `30`.

Partitioning can use the whole task set's H as an exact utilization denominator.
For feasibility planning, recompute H from the tasks assigned to **that core**.
An unrelated task on another core must not lengthen its simulation interval.
Keep the utilization denominator and the interval's local H distinct.

### 5.3 Exact utilization

For the supplied task sets, use a checked hyperperiod `H` as common denominator:

```text
taskUnits(i) = Ci × (H / Ti)
loadUnits   = sum(taskUnits(i))
U <= 1      iff loadUnits <= H
```

Build a fold with integer accumulator starting at 0. Read each task's C and T,
divide `H/T`, multiply by C, and add to the accumulator. H must already be a
valid positive multiple of every period. Test `C/T=(1/4,3/6)` → `H=12`,
`loadUnits=9`, so U=9/12.

For comparing two task utilizations without rounding, compare `Ca×Tb` with
`Cb×Ta`. No floating-point approximation or truncated integer quotient is
needed. Guard overflow on general inputs; SDL safe integers are bounded by
`9007199254740991`. The supplied archive's small periods fit, which is not a
proof that arbitrary future input products fit.

For a checked nonnegative multiplication `a×b`, first compute
`safeA=Select(a=0,1,a)` and `fits=(b<=MAX/safeA)`. Feed
`safeB=Select(fits,b,0)` to Multiply and return both product and `fits`.
Propagate `fits=false` as an operational limitation. Merely calculating `fits`
beside an unguarded Multiply does not protect an eager graph.

### 5.4 Safe conditional append and filter

Create a normal Append fold-step: inputs `value:collection<Job>`, `item:Job`;
output `value=Append record(value,item)`.

To implement `AppendIf(values,item,keep)` safely:

1. Make a singleton collection by appending `item` to an **empty** exact Job
   collection.
2. Select that singleton when `keep=true`, otherwise select an empty collection.
3. Fold the Append step over this zero-or-one-item collection, starting at the
   public `values`, with maximum 1.
4. Return the fold result and check completion.

The false branch performs zero append callbacks, including when the existing
collection is full. A true append beyond capacity is an operational failure,
never permission to drop a job. Use the same construction for Task collections.

Filtering and updating can now be built by folding the original collection
into an empty one. Append only retained items; append a reconstructed item when
its fields change. This preserves stable order without requiring a new filter
primitive.

**Checkpoint 5:** arithmetic tests pass; empty folds complete with zero
iterations; a deliberately insufficient until bound reports incomplete.

## 6. Validate and classify task sets

### 6.1 Input validation

Create `ValidateTasks` with inputs `tasks:collection<Task>`, `request:Request`;
outputs `valid:boolean`, `complete:boolean`, `audit:Audit`, `reason:string`.

Build a Task fold-step with accumulator Audit. Initial values:

```text
valid=true; count=0; implicit=true; constrained=true; sameOffset=true;
firstOffset=0; maxOffset=0; maxDeadline=0; totalWcet=0
```

For each Task:

1. Extract its fields.
2. Check nonempty ID, `order>=1`, `offset>=0`, `wcet>=0`, `deadline>0`,
   `period>0`. Zero WCET is an immediate-completion task in the target design;
   the current reference example intentionally has the narrower `C>0` scope.
3. Use an inner counting fold over the full input list to check exactly one
   matching task ID and exactly one matching order. Require `order<=taskCount`.
4. AND the checks into `valid`; increment `count`.
5. AND `deadline=period` into `implicit`; AND `deadline<=period` into
   `constrained`.
6. On the first item, store its offset as `firstOffset`. On later items, compare
   their offset with that first offset and AND into `sameOffset`.
7. Use Less than + Select to update maxima; add WCET into `totalWcet`.
8. Construct the next Audit from all fields and return it.

Split this step into tested `CheckTaskBounds`, `CheckTaskUniqueness`,
`UpdateAuditValidity`, `UpdateAuditClassification` and `UpdateAuditTotals`
helpers as needed. Each helper reconstructs the same Audit while changing its
own fields. The fold-step calls the Audit-update helpers in sequence. Do not
try to fit every field extraction, Boolean test and record construction into
one graph exceeding the 32-node limit.

After the fold, require a nonempty task collection, completed traversal, valid
request values and positive core count. Normalize the later CLI's lower-case
options to the internal strings `RM/DM/EDF`, `FF/NF/BF/WF`, `DU/IU` at the input
boundary. Unknown options are invalid input, not a silently chosen default.

Separate semantic validity from the bounded exercise's capacity. For example,
a valid seventeenth task is outside the existing reference model's capacity;
it is not mathematically an invalid periodic task.

### 6.2 Classification

Classify **values**, not folder names:

| Condition | Classification |
| --- | --- |
| All `D=T` | Implicit |
| All `D<=T`, but not all equal | Constrained |
| At least one `D>T` | Arbitrary-deadline case |
| All offsets equal | Synchronous after a common time shift |
| Offsets differ | Asynchronous |

The common time shift must be retained as `origin`. A proof of `[0,B)` on the
shifted tasks corresponds to the original time interval beginning at origin,
with endpoint `origin+B`; original time before the first release contains no
work. Never erase the shift from the evidence description.

### 6.3 Tests

| Test | Expected |
| --- | --- |
| Empty task list | Invalid input |
| Period 0 | Invalid input; no divide-by-zero evaluation |
| Duplicate ID or duplicate order | Invalid input |
| `C=0,D=4,T=4` | Valid target task; releases need no execution |
| `C=5,D=2,T=10` | Valid task, independently impossible deadline |
| All offsets 18 | Common origin 18; synchronous after shifting |
| Offsets 0 and 2 | Asynchronous |
| `0;2;4;5` and `0;2;4;5` | Constrained, despite being in an archive's arbitrary folder |

**Checkpoint 6:** bad inputs cannot reach unsafe arithmetic; incomplete
validation cannot return a valid complete result.

## 7. RM, DM and EDF job selection

Build and test the selectors before adding any time or state.

### 7.1 `JobBefore`

Inputs: `left:Job`, `right:Job`, `algorithm:string`. Output:
`leftWins:boolean`. This helper compares two valid ready jobs. Eligibility and
empty-selection handling belong to the caller.

1. Extract period, relative deadline, absolute deadline, task order and job
   number from both inputs.
2. Equal nodes identify `algorithm=RM`, `DM`, or `EDF`; validation rejects other
   algorithms before this helper is used.
3. Select each primary key using the table below.
4. Create Less than and Equal nodes for the primary keys.
5. Create Less than and Equal nodes for task orders.
6. Compare job numbers.
7. Wire the result:

```text
leftWins = leftKey < rightKey
        OR (leftKey = rightKey AND left.taskOrder < right.taskOrder)
        OR (leftKey = rightKey AND left.taskOrder = right.taskOrder
            AND left.jobNumber <= right.jobNumber)
```

| Policy | Primary key |
| --- | --- |
| RM | Task period |
| DM | Task relative deadline |
| EDF | Job absolute deadline |

The final `<=` keeps the left candidate when comparing a job with itself. Under
RM/DM, task row order gives a fixed priority between equal-key tasks; job number
implements FIFO between jobs of the same task.

Use this discriminating test, not just equal-deadline examples:

| Job | period | relativeDeadline | absoluteDeadline | taskOrder |
| --- | ---: | ---: | ---: | ---: |
| T1#1 | 10 | 6 | 16 | 1 |
| T2#1 | 20 | 4 | 14 | 2 |

Expected winners: RM → T1; DM → T2; EDF → T2. For a second valid snapshot,
use T1 release6, relative deadline6, absolute deadline12 and remaining1, from
Task(O6,C5,D6,T10) after four executed units. Keep T2 release10, relative
deadline4, absolute deadline14 and remaining1. At now10, EDF → T1 while DM
remains T2. The [learning guide's complete Job fixtures](SCHEDULING_PROJECT_BUILD_IT_YOURSELF.md#92-build-jobbefore)
give every field. Swap left/right and check again.

### 7.2 `ChooseJobStep` and `SelectReadyJob`

Fold-step inputs: `value:Job`, `item:Job`, `now:integer`, `coreId:integer`,
`algorithm:string`. Output: `value:Job`.

Use a complete sentinel Job with `taskOrder=0`, `taskId=""`, `jobNumber=0`
and other integer fields 0 as the initial candidate. It is a selection marker,
not a real active job. Valid input tasks always have positive row order.

For each item:

```text
eligible = item.remainingTime > 0
       AND item.releaseTime <= now
       AND item.coreId = coreId
takeItem = eligible AND (value.taskOrder = 0 OR JobBefore(item,value))
nextValue = Select(takeItem, item, value)
```

The comparison helper must remain safe on the sentinel's integer fields. It
contains comparisons, not a division by the sentinel's period.

`SelectReadyJob` folds that step over the Jobs collection and returns
`job:Job`, `found:boolean` (`job.taskOrder>0`) and `complete:boolean`.

Add tests for empty list, no ready job, wrong core, future release, zero
remaining time, a later job of the same task, all policies, and stable ties.
Do not filter out an overdue unfinished job to make it disappear; invalid
starting states or real misses must be handled explicitly.

**Checkpoint 7:** selectors pass with both left/right orientations and a
three-job collection. Graph structure does not change with collection length.

## 8. Multiprocessor partitioning

Partition once before scheduling. The partitioner assigns **tasks** to cores;
the scheduler chooses **jobs** within each core. A utilization fit does not prove
the resulting RM/DM schedule feasible.

Start the manual prototype with at most five tasks and two cores, which covers
the archive's task counts and gives useful two-core tests. Use explicit fold
bounds matching that experiment; expand only after preparation and cost checks.
The project's requested `m` can be any positive safe integer. The reference
materializes at most `min(m,taskCount)` cores, because at most one additional
empty core per task is useful under these heuristics and their lowest-ID ties.
Omitted empty cores are vacuously schedulable. This preserves requested m in the
Request while avoiding a huge list of unused cores.

### 8.1 Stable utilization ranking

Build `UtilizationBefore(left:Task,right:Task,sortOrder:string)` returning a
Boolean. Compare `left.wcet × right.period` with
`right.wcet × left.period`. For IU choose smaller utilization; for DU choose
larger. For equality, smaller `order` comes first.

To rank without a Sort primitive:

1. For each Task, fold the whole original list into an integer count.
2. Increment for each other Task that comes before it under the comparator.
3. Set the task's `rank=1+count` using Make record; preserve all other fields.
4. Fold those reconstructed Tasks into an initially empty Task collection.

Ranks must be exactly `1..n`. The collection may stay in original row order;
the partitioner selects rank 1, then rank 2, etc. This avoids confusing row order
with placement order.

Test C/T values `1/2,1/4,1/4`: DU ranks are `1,2,3`; IU ranks are `3,1,2`.

### 8.2 Core loads and `ChooseCore`

Enter the Core list as a small fixture: IDs `1..min(m,taskCount)`, each initial
loadUnits=0. Require the materialized length and unique IDs to match that
expression. For the first two-task/two-core exercise, create IDs 1 and 2. The
original requested count remains in Request even when unused cores are omitted.

For a candidate Task and a partial collection of already assigned Tasks,
compute each core's load by folding assignments whose `coreId` equals that core.
Use the exact `loadUnits` / H representation from §5.

```text
fits(core) = currentLoad(core) + taskUnits <= H
```

Create a core-choice fold with initial `found=false`. Replace the candidate when
the core fits and the following policy prefers it:

| Heuristic | Choice among feasible cores |
| --- | --- |
| FF | Smallest core ID |
| BF | Largest current load; smaller core ID on ties |
| WF | Smallest current load; smaller core ID on ties |
| NF | Current core if it fits, otherwise the next unopened core; never return to a previous core |

For NF, derive the current core from the last successfully assigned task, or 1
before the first placement. Check the last-item index safely before collection
access. Since every empty core can accept a task with utilization at most one,
the ordinary NF step moves to the next core when the current one cannot fit.
If that exceeds m, placement fails. This is the NF convention used here.

Example independent choice test, H=100, current loads `[60,20]`, new load 30:

| Policy | Expected core |
| --- | ---: |
| FF | 1 |
| BF | 1 |
| WF | 2 |
| NF with cursor 2 | 2 |

### 8.3 `PartitionStep` and `PartitionTasks`

Use the partial assigned Task collection as the until accumulator. Fixed
context contains the ranked Tasks, request, H and the Core list.

1. Count already processed assignments.
2. Find the original task with rank `processed+1` using a bounded scan.
3. Call ChooseCore with the current assignments.
4. Make a copy of that Task with the chosen core ID.
5. Append it to the accumulator. If no core fits, append it with `coreId=0`
   solely as a placement-failure witness.
6. Return `done=true` when all tasks were processed or placement failed.
7. Guard the already-done case so an eager call cannot append an extra sentinel.

The public wrapper returns assigned Tasks, final Core loads, `success`,
`failed` and `complete`. A completed until-loop can mean completed **failure**;
its `completed` output is not the same as `success`.

If the pure nested graph exceeds its cost profile, preserve the same decision
as one State command `placeTask`: it atomically commits assignments and cursor
after each placement. Five tasks need at most five placement commands. Do not
silently reduce traversal bounds to make a failing test appear to pass.

### 8.4 Full partition tests

Use tasks with utilization `1/2,3/10,1/5`, m=2, DU, stable row order:

| Heuristic | Expected core IDs in original task order |
| --- | --- |
| FF | `1,1,1` |
| NF | `1,1,1` |
| BF | `1,1,1` |
| WF | `1,2,2` |

Use DU tasks `3/5,3/5,3/5`, m=2: the third cannot be assigned under any of the
four heuristics. Expect partition failure, code 1, no simulation.

Use `3/5,1/2,2/5,2/5`, m=2, DU: FF/BF/WF can place all four; NF fills core 1
with 3/5, then core 2 with 1/2 and 2/5, and fails on the last task because it
does not revisit core 1. This distinguishes NF from FF.

Finally test IU and equal-utilization ties. An empty core is valid and needs no
CPU simulation. The exact one-core path assigns every task to core 1 and
bypasses these bin-packing decisions.

**Checkpoint 8:** all eight heuristic/order combinations are deterministic;
every successful task has one core; no core exceeds utilization one; failure
retains the unplaced task identity.

## 9. Analysis without simulation

Run analysis separately for each core's assigned subset. Do not apply a
uniprocessor utilization or response-time theorem to the combined utilization
of all cores.

### 9.1 Analytical decision order

1. Validate task records and the request.
2. Partition when `m>1`; stop on placement failure. Classify each assigned
   subset. A global asynchronous set can become synchronous subsets after
   partitioning.
3. For each nonempty core, check universal negative conditions: `Ucore>1` or
   any `Ci>Di`. Either proves infeasibility on that unit-speed core.
4. All-zero-WCET or empty subsets are trivially schedulable.
5. For remaining cores, check policy-specific theorem support; reject a missing
   required interval/theorem before attempting that scheduling method. Universal
   proofs in steps 3–4 do not require an interval. This is the chosen precedence
   when a request has both a trivial proof and a missing policy-specific bound.
6. For implicit-deadline EDF, exact `Ucore<=1` proves schedulability, including
   nonzero offsets. For other EDF cases, the reference additionally tries a
   sufficient positive certificate: copy positive-work tasks with O=0 and
   D'=min(D,T), run DM response-time analysis on that stricter envelope, then
   apply EDF optimality. Passing proves EDF feasible for the original, weaker
   deadlines and actual offsets. Failure or incomplete iteration stays unknown
   and requests the appropriate simulation. This is not a negative EDF test.
7. For constrained-deadline RM/DM, run the response-time test below.
8. For other supported cases, or incomplete analysis, request the applicable
   feasibility plan and simulate. Additional proved analytical tests can be
   added later with their own scope and tests.

In the project's `Analysis` record, `complete=true` means a valid conclusion was
reached. The older collection-analysis component uses the separate public port
name `analysisComplete`.
`status=inconclusive` means no applicable proof completed. It does not mean
unschedulable. A failed sufficient utilization bound is not a negative proof.

### 9.2 Constrained-deadline response-time analysis

For each positive-WCET task i in decreasing task-priority order:

```text
R0    = Ci
Rnext = Ci + sum(ceil(R / Tj) × Cj) over strictly higher-priority tasks j
```

Create a sum fold-step: `value:integer`, `item:Task`, plus fixed `R` and target
task. Compare the item and target under RM/DM including row-order ties. Add
interference only for a higher-priority item.

Create a response until-step that computes Rnext and sets done when
`Rnext=R` or `Rnext>Di`. Its wrapper returns the last bound, iteration count,
completion and verdict. Apply the wrapper to each task with a bounded outer
fold. All-zero tasks bypass this calculation; zero-WCET tasks can be omitted
from interference after validation because they consume no processor work.

For synchronous constrained tasks, completed tests for all tasks give an exact
RM/DM result. A deadline crossing is a negative proof. For genuinely
asynchronous constrained tasks, the synchronous critical-instant envelope is
only a **sufficient positive test** for the supplied offsets: passing proves
the actual task set schedulable; failing requests simulation with the original
offsets. Never report code 3 just because the envelope failed.

You can reuse the supplied collection analysis for this positive envelope:

1. Preserve the original assigned Task records for simulation and the original
   input-row sequence for analysis.
2. Remove zero-WCET tasks from the analysis copy; if none remain, use the direct
   all-zero certificate. Scan the original input rows in increasing Task.order,
   selecting positive-WCET tasks assigned to this core. Build a separate
   collection of the reference `PeriodicTask` type in that exact order. Use
   Make record; copy ID/C/D/T and set its offset to 0. Check the reference's
   capacity and parameter range before invoking it; an inapplicable reference
   helper leaves the general analysis inconclusive.
3. Run the existing RM/DM analysis on that collection.
4. Promote `schedulable` to a positive certificate for the original offsets.
5. Promote its negative result only when all original offsets were equal.
   Otherwise return `inconclusive` and retain the negative envelope as context.

The reference analysis still has a 16-step convergence allowance. Exhausting it
is not a mathematical failure. Its input Data identity differs from the target
Task contract; explicit conversion is required.

The reference resolves ties by collection position. Partitioning's accumulator
is in utilization order, so copying it blindly would change priorities. Test
equal-period tasks with different relative deadlines after both DU and IU
placement; analysis and simulation must still agree on the original row-order
tie policy.

Use `asynchronous/constrained/taskset-1` as a regression against promoting an
envelope failure incorrectly: its middle-priority task has O=16,C=4,D=5,T=9,
and its higher-priority task has O=3,C=1,D=T=3. The synchronous envelope gives
response 6>5, but the actual phase permits two units of work, one unit of
preemption, then two units of work: response 5 meets the deadline. The complete
offset task set is feasible. A simulation plan uses endpoint 350, not a
negative envelope verdict.

### 9.3 Analytical tests to enter

| Tasks `(O,C,D,T)` / condition | Expected analytical result |
| --- | --- |
| `(0,1,4,4)`, `(0,3,6,6)` under RM | Schedulable; lower R evolves `3→4→4` |
| `(0,2,4,4)`, `(0,3,6,6)` under RM | Unschedulable; lower R crosses 6 |
| Same second task set under EDF | Schedulable, U=1; no simulation |
| One task `(0,5,2,10)` | Unschedulable without simulation despite U<1 |
| One task `(0,11,20,10)` | Unschedulable from U>1 |
| Any valid all-zero-WCET set | Schedulable without simulation |
| Async envelope fails | Inconclusive for the actual offsets; simulation required |
| Until bound exhausted | Inconclusive; no fabricated response-time answer |

Archive cross-check: all twenty actual implicit-deadline files pass the
synchronous-envelope RM/DM test and the exact EDF utilization test. This is why
the project should analyse before simulating potentially enormous hyperperiods.

**Checkpoint 9:** positive proofs, negative proofs, unsupported inputs and
incomplete work have distinct outputs. Preserve the theorem/method in `reason`.

## 10. Feasibility-interval planning

Treat interval planning as a distinct calculation, not a user-selected arbitrary
number of ticks.
Its input is a core's task subset and policy. Its output is Interval, including
the method and support reason. Interval.complete means the **plan calculation**
completed; it does not mean its simulation has already executed. Bounds below refer to one independent,
fully preemptive unit-speed core under the assumptions in §1.

In the supplied project, this planner is inside the public `analyse-core`
bundle, which returns both Analysis and Interval. Open that native model to
inspect its planner helpers; there is no additional top-level planner stage to
configure in Project experiments.

### 10.1 Course-supported matrix

Let `H=lcm(Ti)`, `Omax=max(Oi)`, `Dmax=max(Di)`. For synchronous tasks with a
common nonzero origin, shift to origin 0 when applying the synchronous rows,
then add the origin back to the endpoint.

| Actual task model | RM / DM | EDF |
| --- | --- | --- |
| Synchronous implicit | Exact RTA often avoids simulation; otherwise constrained FTP bound below | Exact U<=1 test; no simulation needed |
| Synchronous constrained | `[0,Dmax)`; also first busy period B is valid, so use the smaller completed applicable bound | `[0,B)` |
| Synchronous with some D>T | `[0,B)` | `[0,B)` |
| Asynchronous implicit | Positive envelope RTA may avoid simulation; otherwise constrained FTP bound below | Exact U<=1 test; no simulation needed |
| Asynchronous constrained | `[0,min(Sn+H,Omax+2H))` | `[0,Omax+2H)` after verifying U<=1, unless a positive proof bypasses simulation |
| Asynchronous with some D>T | When no direct universal proof applies, explicitly unsupported in this course-based catalogue; explain missing justified FTP interval and return 2 | `[0,Omax+2H)` after verifying U<=1 |

These are justified course bounds, not a claim that one formula is globally
minimal for every possible input. Choose the smallest of the applicable proved
bounds you actually computed, record the rationale, and explain any tighter
model-specific bound in the oral defense. Do not substitute H everywhere.

Course references, using **printed page numbers** in `1.pdf`:

- Corollary 32, pp. 29–30: synchronous constrained FTP, Dmax.
- Theorems 39–40, pp. 32–33: synchronous arbitrary FTP, first busy period.
- Theorems 44–45 / Corollary 46, pp. 35–36: asynchronous constrained FTP.
- Theorem 29, pp. 28–29; Theorem 52, pp. 41–42; Theorem 55, p. 43:
  a derived sufficient EDF shortcut. RTA proves a stricter synchronous DM
  system feasible, EDF optimality covers that system, the synchronous EDF
  result covers offsets, and relaxing deadlines preserves feasibility.
- Theorem 53 / Corollary 54, pp. 42–43: implicit EDF utilization criterion.
- Corollary 59, p. 44: synchronous arbitrary EDF, first busy period.
- Theorem 61 and Corollary 63, pp. 45–46: asynchronous arbitrary EDF.

The PDF viewer's page index is twelve pages ahead of the printed numbering in
this supplied book. For example, printed 45–46 are PDF pages 57–58.

The project's unsupported-combination route is intentional: it asks for a
meaningful error when the required combination lacks a justified interval.
The absence of a bound in this catalogue is not proof that no result exists in
the research literature. Supporting asynchronous arbitrary RM/DM later requires
a separately sourced, proved and tested method; do not invent one here.

### 10.2 Compute the first busy period B

For U<=1 and at least one positive-WCET task:

```text
B0    = sum(Ci)
Bnext = sum(ceil(B / Ti) × Ci)
```

1. Reuse the interference-sum pattern, including every task rather than only
   higher-priority ones.
2. Make a step with `value:integer`, fixed Tasks, output `value=Bnext` and
   `done=(Bnext=B)`.
3. Use Repeat until done with an explicit bound, initially 32 for these exercises.
4. Return the result only when completed. If not completed, retain
   `Interval.complete=false` and report the execution limitation.
5. Reject U>1 analytically before relying on this recurrence. All-zero work
   already has a direct positive result and needs no positive busy period.

Tests: `(C,T)=(1,4),(3,6)` → `4→4`, B=4. `(2,4),(3,6)` → `5→7→10→12→12`,
B=12. Equality at an idle **point** is sufficient; a whole idle CPU unit is not
required.

For synchronous constrained FTP, if B is incomplete but Dmax is available,
Dmax remains a proved fallback. Do not say the chosen interval was minimized
using an uncomputed B.

### 10.3 Compute Sn for asynchronous constrained FTP

First rank tasks in decreasing RM/DM task priority, with the row-order tie rule.
This ranking is distinct from the utilization ranking used for partitioning.

```text
S1 = O1
Si = Oi + ceil(max(Sprevious - Oi,0) / Ti) × Ti
```

1. Extract each next task in priority-rank order.
2. Subtract its offset from Sprevious.
3. Clamp the difference to zero with Less than + Select.
4. Ceiling divide by the task's validated positive period.
5. Multiply by its period; add its offset.
6. Repeat through all tasks. Compute both `Sn+H` and `Omax+2H`; choose the
   smaller. Sn+H is not always numerically smaller than the other candidate.

Course check: tasks `(O,C,D,T)` = `(0,7,10,10)`, `(0,1,16,16)`,
`(4,3,15,15)` give H=240. The course imposes a generic FTP order T1>T2>T3:
under that imposed order Sn=4 and the endpoint is 244. Under actual **RM or DM**,
the order is T1>T3>T2 because 15<16; Sn=16 and the endpoint is **256**. The
alternative Omax+2H is 484. Test both the generic recurrence and the real policy
ordering so an otherwise correct planner does not appear to fail.

### 10.4 EDF offset and endpoint safeguards

Do not state `Omax+2H` without its scope. For the course's asynchronous arbitrary
EDF corollary, first prove U<=1. With U>1, analytical rejection already applies.
The more general theorem also uses equality of canonical configurations;
merely running to Omax+2H without the applicable assumptions is insufficient.

Keep this adversarial course example in the test design:

```text
T1: O=0, C=2, D=4, T=4
T2: O=2, C=3, D=7, T=4
```

Here U=5/4. The short prefix to Omax+2H=10 has no miss, but a miss occurs at 21.
The correct analytical path rejects U>1 before declaring any successful short
prefix a proof.

Execute `[0,end)` and check unfinished deadlines **at end** after the final
execution interval. This catches a job that misses exactly at the endpoint.
Never begin at Omax with an empty Jobs collection: earlier jobs may still be
pending. Simulate the prefix from 0, or use a formally justified time shift with
the correct initial state.

### 10.5 Interval tests

Add a test for every matrix cell, including explicit unsupported true-async
D>T RM/DM. Test common offset 18 separately from unequal offsets. Test an
empty core, all-zero work, incomplete busy-period iteration and arithmetic
overflow. A resource rejection does not establish unsupported mathematical
scope.

**Checkpoint 10:** every supported simulation has a finite justified endpoint;
every unsupported cell has a precise reason; every incomplete calculation
remains incomplete. Review the “smallest” requirement using the applicable
course bounds rather than a guessed constant.

## 11. Job releases and job lifecycle

Build this collection-based lifecycle in a new component. Do not add more
`jobA`, `jobB`, `jobC` slots and do not extend a one-current-job-per-task record.

### 11.1 `CreateJob`

Inputs: `task:Task`, `releaseTime:integer`, `jobNumber:integer`.
Output: `job:Job`.

Use Record field nodes and one Make record:

| Job field | Source |
| --- | --- |
| taskId | task.taskId |
| taskOrder | task.order |
| jobNumber | public jobNumber |
| coreId | task.coreId |
| releaseTime | public releaseTime |
| absoluteDeadline | releaseTime + task.deadline |
| remainingTime | task.wcet |
| period | task.period |
| relativeDeadline | task.deadline |

Test Task `T2,O=0,C=4,D=10,T=7,coreId=1`, release 7, number 2:
expect Job T2#2, release 7, deadline 17, remaining 4.

### 11.2 `ReleaseJobs`

Fold over the assigned Task collection with accumulator `collection<Job>`.
Fixed context: `now:integer`. Start from the existing retained Jobs.

For each task:

```text
elapsed = now - offset
q       = IntegerDivide(elapsed, safePositivePeriod)
rem     = elapsed - q × safePositivePeriod
due     = now >= offset AND rem = 0
number  = q + 1
keep    = due AND wcet > 0
```

The root accepts only validated positive periods; use a safe period of 1 for
an invalid eager path and prevent its result from being accepted. Create the
Job at releaseTime=now and append it only when keep is true. A zero-WCET job
completes immediately and never enters the active Jobs collection.

This function must be called once per release boundary: initialize at time 0,
then once after each time advance. It does not “catch up” missing releases when
an arbitrary warm start jumps from 0 to 20. A future event-driven driver must
explicitly visit all relevant release boundaries.

In the multicore project, pass only the tasks eligible for that boundary under
the active-core rule in §12.3. Analytically proved or already frozen cores must
not keep releasing unsimulated jobs.

### 11.3 `ExecuteJobUnit`

Inputs: `item:Job`, `now:integer`, `coreId:integer`, `allowed:boolean`.
Outputs: `updated:Job`, `executed:boolean`.

```text
executed = allowed AND item.taskOrder > 0
        AND item.remainingTime > 0
        AND item.releaseTime <= now AND item.coreId = coreId
remaining = Select(executed, item.remainingTime - 1, item.remainingTime)
```

Construct the updated Job from all original fields and this remaining value.
The explicit `executed` output supplies chart evidence. Testing the subtraction
alone is not enough: test denied/not-ready/idle calls retain all fields.

### 11.4 Update, deadline check and retirement

Create `ApplyUpdates`: fold original Jobs into an empty collection; for each
Job, find the matching update by **both taskId and jobNumber**, replace only that
record, and retain original collection order. A task cannot have updates on two
different cores; a valid assignment gives each task one core.

Create `FindFirstMiss`: fold the current tick's eligible Jobs with a candidate that initially has
`taskOrder=0`. An item is a miss when:

```text
remainingTime > 0 AND absoluteDeadline <= nextNow
```

Choose deterministically by earliest deadline, then core ID, task order and job
number if several miss at the same boundary. Return `found`, the Job and a
completion flag. A completed job at its deadline does not miss.

Create `RetainUnfinished`: rebuild the collection, keeping only records with
remainingTime>0. Run it after checking the updated job set for misses. On a
miss, retain the unfinished witness and stop; do not replace it with a newly
released job.

### 11.5 Required overlapping-job test

Use RM on one core:

| Task | O | C | D | T |
| --- | ---: | ---: | ---: | ---: |
| T1 | 0 | 2 | 5 | 5 |
| T2 | 0 | 4 | 10 | 7 |

U=34/35. Expected prefix:

```text
0–2: T1#1
2–5: T2#1, leaving 1 unit
5–7: T1#2
at 7: release T2#2 while T2#1 is still unfinished
7–8: T2#1, completing it
```

At time 7, the active Jobs collection must contain both:

| Job | release | deadline | remaining |
| --- | ---: | ---: | ---: |
| T2#1 | 0 | 10 | 1 |
| T2#2 | 7 | 17 | 4 |

At time 8, T2#1 is retired; T2#2 remains with 4 units. A result with just a
single overwritten T2 record fails this engineering requirement.

**Checkpoint 11:** separate jobs coexist, exact identity survives every update,
zero work is handled, and completing exactly at a deadline succeeds.

## 12. One complete simulation tick

Create `TickProject`, with inputs matching the seven State slots in §13.
Outputs: `newJobs:collection<Job>`, `nextNow:integer`, `newStatus:RunStatus`,
`accepted:boolean`, `complete:boolean`, `reason:string`, `stopped:boolean`.
This is a pure proposal; State owns the commit. Here `complete` means the
handler calculation and owned-state checks completed, not that the complete
schedule is finished. `stopped` mirrors `newStatus.stopped` and controls the
project runner's repeated command.

### 12.1 First build `ExecuteCores`

Fold over cores whose intervals still require simulation and have not ended.
Use an initially empty Job collection as accumulator; fixed context is the
same original ready Jobs snapshot, current time and algorithm.

For each active Core:

1. SelectReadyJob for that core using the original Jobs snapshot.
2. Call ExecuteJobUnit exactly once with its selected Job or the safe selection
   sentinel, and `allowed=found`.
3. Append the updated Job to the accumulator only if executed is true.
4. Keep the outer core fold's execution calls visible in evidence. Inner search
   folds may use Summary only. Setting Summary only on the outer fold would
   hide the leaf calls that the chart needs.

No two cores choose the same Job because every Job has one assigned core. All
cores execute in the same model interval `[now,now+1)`; the clock advances once,
not once per core.

Bound completeness is essential. For a first prototype, declare and validate
at most five Tasks, two Cores and sixteen active Jobs, with fold bounds 5, 2 and
16 respectively. If a public helper omits a completion output inside a fold,
the caller must independently establish that its entire input fits the declared
bound. Otherwise redesign the helper to preserve failure rather than using a
partial collection. A prototype bound is not the standalone program's domain.

### 12.2 Wire the full tick in this exact order

| Stage | Inputs | Output / consequence |
| --- | --- | --- |
| Check protocol and invariants | Current status, tasks, jobs, cores, intervals | Initialized, not stopped, valid owned state |
| Select and execute | Same pre-tick Jobs, now, active cores | At most one updated Job per active core |
| Apply updates and retire completed jobs | Original Jobs + selected updates | Keep unfinished Jobs on both miss/no-miss branches |
| Advance time | now | nextNow=now+1 |
| Check deadlines | Updated Jobs, nextNow | First unfinished job with deadline<=nextNow |
| If a miss | Retained Jobs and miss witness | Latch status, stop; no boundary releases |
| Release | Retained Jobs, assigned Tasks, nextNow | Append due jobs at nextNow |
| Check endpoints | Interval plans, nextNow | Stop when every required interval is complete |
| Return proposal | New Jobs, clock and status | accepted=true for a valid running tick |

The first missed deadline is a valid accepted transition. Its state and witness
must commit. Setting accepted=false for that transition would discard the
evidence of failure. Later ticks are denied and do not advance time.

Use these exact status conventions so expected records are reproducible:

| Case | RunStatus fields |
| --- | --- |
| Ordinary tick | initialized=true, stopped=false, deadlineMiss=false, status=`running`, exitCode=-1, simulationUsed=true; miss fields zero/empty; message=`tick committed` |
| First miss | initialized=true, stopped=true, deadlineMiss=true, status=`unschedulable_simulated`, exitCode=4, simulationUsed=true; copy time/core/task/job from the witness; message=`unfinished job at absolute deadline` |
| All theorem-backed intervals end | initialized=true, stopped=true, deadlineMiss=false, status=`simulated_complete`, exitCode=0, simulationUsed=true; miss fields zero/empty; message=`all required feasibility intervals completed` |
| Diagnostic bound ends | initialized=true, stopped=true, deadlineMiss=false, status=`witness_complete`, exitCode=-1, simulationUsed=true; miss fields zero/empty; message=`bounded diagnostic run completed` |
| Denied tick | accepted=false; return current owned values and current status |

The last two successful termination rows must not be merged. The coordinator
accepts a proof endpoint only from verified planner output. A diagnostic bound
merely ends a witness. Status construction can be its own tested helper to keep
TickProject below the graph's node limit.

On a denial, keep owned values. On an operational collection/work/evidence
failure, the experiment is incomplete; do not truncate Jobs and commit a
seemingly successful simulation.

### 12.3 Per-core endpoints under one global clock

Define `activeBefore(core)` as requiresSimulation=true and
`before.now < interval.end`. Use the **same set** consistently:

1. Execute only activeBefore cores.
2. Check deadlines only for their Jobs, including when nextNow equals the
   core's endpoint. This includes its final required boundary check.
3. After a no-miss tick, release at nextNow only for those cores, with
   nextNow<=their endpoint. This manual retains jobs released exactly at the
   endpoint as a final boundary snapshot; they receive no execution beyond it.
4. Once the endpoint is reached, freeze that core's unfinished snapshot.
   Subsequent global ticks neither execute nor release nor deadline-check its
   frozen Jobs. Their presence cannot create a false later miss.
5. Analytically proved cores never enter this simulation set and need no Jobs
   to be generated for this witness engine.
6. On any real miss, suppress all new boundary releases and stop the whole run.

At initialization, release time-0 jobs only for required simulation cores whose
endpoints are positive. A global run ends when every required core endpoint has
been audited. Add a two-core regression in which one core finishes its proof
early while another continues: frozen Jobs must not produce a later false miss.

### 12.4 Owned-state invariants to validate

- Every Job belongs to a declared assigned Task and its assigned core.
- Job identities are unique; jobNumber is positive.
- `release=O+(jobNumber-1)T`; `absoluteDeadline=release+D`.
- Remaining work is between 0 and the Task's WCET.
- No future Job is in the active list.
- A running warm start has no already overdue unfinished Job on an active core
  hidden in state; frozen-core snapshots are excluded from later scheduling.
- No release boundary is skipped or applied twice.
- Completed core intervals receive no later simulated execution calls.
- There is no migration, parallel execution of a task's jobs, or more than one
  running Job per core in a unit interval.

Warm-started chunks need the complete continuation contract in §15; setting an
arbitrary clock and reconstructing one Job per Task is not continuation.

### 12.5 Tick experiments

1. **Ordinary work:** one ready job decreases by exactly one.
2. **Idle:** no ready job; nextNow increases by one; future releases wait for
   their actual boundary.
3. **Release:** a job appears at its offset and every period thereafter.
4. **Preemption:** the higher-priority newly released job runs next tick.
5. **Exact deadline:** remaining 1 before a final tick at deadline-1 becomes 0
   and succeeds at the deadline.
6. **Miss:** remaining 2 in that same position becomes 1 and commits a miss.
7. **Overlapping jobs:** reproduce §11.5 without overwriting T2#1.
8. **Two cores:** each ready core executes one unit, while global now advances
   only one; an idle core cannot borrow a task from another core.
9. **After stop:** tick is denied, clock/revision unchanged.

**Checkpoint 12:** pure TickProject tests pass with independent expected Job
collections and first-miss fields before connecting it to State.

## 13. State owner and scenario construction

This chapter is a small, optional exercise in State authoring and protocol
evidence. The project runner already initializes the owner, creates unique
command IDs/revisions and repeats ticks. Do not build a hand-written Scenario
for every file or matrix case. You can open/download the reference's owner
model from **Plan & models** instead of reconstructing it.

### 13.1 Create the owner

1. Create component `Scheduling experiment` and open **Implement → State**.
2. Open **State model → Execution limits** and select **Collection processing**.
3. Open **Owned state** and add these durable slots:

| Slot | Type | Initial value |
| --- | --- | --- |
| tasks | collection<Task> | Assigned tasks for the experiment |
| cores | collection<Core> | Core IDs and checked loads |
| jobs | collection<Job> | Empty |
| intervals | collection<Interval> | Independently prepared per-core plans |
| request | Request | Algorithm, core count, heuristic, sort |
| now | integer | 0 |
| status | RunStatus | initialized=false, stopped=false, status=`not_initialized`, exitCode=-1, no miss |

This uses seven of the eight supported slots. Set deadlineMiss=false, all remaining RunStatus
integer fields to 0, missTaskId to empty string, simulationUsed=false, and a
meaningful message. Do not omit required fields.

The State experiment is a simulation witness engine. A hand-entered Interval
record is not itself a proof that its endpoint is correct. Before a project
verdict, match it to saved validation, partitioning, analysis and planner
evidence. The final coordinator must pass those outputs directly rather than
trusting an arbitrary user-entered endpoint.

### 13.2 Initialize command

Build and test `InitializeExperiment` first. Inputs are the same seven owned
slots; outputs are `newJobs:collection<Job>`, `nextNow:integer`,
`newStatus:RunStatus`, `accepted:boolean`, `complete:boolean`, `reason:string`,
`stopped:boolean`, matching TickProject. Preserve these extra completion/control
ports when replacing the reference handler.

| Stage | Wiring / expected value |
| --- | --- |
| Valid start | status.initialized=false, now=0, initial jobs empty; assigned tasks, cores and plans consistent |
| Initial releases | ReleaseJobs(empty, eligible assigned tasks, time 0) |
| Clock | nextNow=0 |
| Status | initialized=true, deadlineMiss=false; running unless no simulation core remains |
| No simulated cores | stopped=true; positive result only with actual saved positive certificates |
| Invalid or repeated start | accepted=false; proposed owned values retain their current values |

Make newStatus from every required field. Test both a task released at 0 and a
task first released later. Preserve the distinction between a demonstration
plan and a theorem-backed project plan when constructing the final status.

In **Commands → Add command**:

1. Name the command `initialize`.
2. Choose the tested handler and click **Use locked handler**, or import its
   exported native bundle.
   A first import mirrors its ports into the command. Follow the
   [explicit port cleanup and mappings](SCHEDULING_PROJECT_BUILD_IT_YOURSELF.md#152-configure-both-commands-and-commit-mappings)
   in the learning guide: remove the copied caller inputs, remove returned
   newJobs, rename newStatus to runStatus and clear their stale result mappings.
3. Bind its inputs to the identically named **owned state** slots.
4. Choose Boolean output `accepted` as command acceptance.
5. Map **Write jobs → newJobs**, **Write now → nextNow**,
   **Write status → newStatus**. Keep configuration slots unchanged.
6. Keep/configure the six public outputs `accepted:boolean`, `nextNow:integer`,
   `runStatus:RunStatus`, `stopped:boolean`, `complete:boolean`, `reason:string`.
   Map `runStatus` to handler `newStatus`; map every other output to its
   identically named handler output.
7. Keep public command inputs empty: the configuration is owned state.

A repeated fresh initialize is denied. A receipt replay of the same initialize
command ID returns its original receipt without initializing again.

### 13.3 Tick command

1. Add command `tick` and choose TickProject's exact bundle.
2. Bind all seven owned inputs explicitly.
3. Acceptance output: `accepted`.
4. Writes: jobs→newJobs, now→nextNow, status→newStatus.
5. Public outputs: accepted, nextNow, runStatus, stopped, complete, reason.
   Map runStatus to newStatus; map the others by their identical names.
6. Validate and install the machine.

Do not bind a public caller input over the owned clock or Jobs collection.
There are no effect intents needed for a pure scheduling experiment.

### 13.4 Enter the first scenario, one screen at a time

1. Open **Verify → Scenario** inside this State component.
2. In **Instances & initial overrides**, add instance `cpuLab`.
3. Enable the relevant initial overrides for tasks, cores, intervals and request.
4. Enter the Task rows into **Initial cpuLab.tasks**, using **Add record**.
   The Data fixture alone does not supply them.
5. Enter cores and the independently checked interval plan. For the first
   ordinary visualization exercise, use an explicitly labelled
   `method=bounded_demonstration`, end 12, requiresSimulation=true.
6. In **Ordered steps**, click **Add command step**. Select cpuLab, command
   initialize, command ID `init`, expected revision 0. No inputs are needed.
7. Add **four** tick steps: IDs `tick1`…`tick4`; expected revisions 1…4.
8. Add an expectation for cpuLab. Fill all seven final owned values, revision
   5, receipts 5, effects 0.
9. Run the scenario and inspect the first transition before reading the final
   expectation result.

For T1(C=1,D=T=4), T2(C=3,D=T=6), both O=0, the active Job after time 4 is:

| Task/job | core | release | absolute deadline | remaining |
| --- | ---: | ---: | ---: | ---: |
| T1#2 | 1 | 4 | 8 | 1 |

Retired jobs are absent from active Jobs but remain visible in recorded
transitions. Other immutable owned values stay identical to the input.
At time4 the status is `running`, initialized=true, stopped=false,
deadlineMiss=false, simulationUsed=true, exitCode=-1, miss fields zero/empty,
message=`tick committed`. The diagnostic endpoint12 has not yet been reached.
Use the [learning guide's full initial/final values](SCHEDULING_PROJECT_BUILD_IT_YOURSELF.md#153-first-manual-state-scenario-initialization-and-four-ticks)
when filling the expectation.

The complete reference owner is too expensive for initialization plus twelve
ticks in one finite State Scenario: its global decision-work budget is reached
before the end, even with Collection processing. The 64-step editor ceiling
does not guarantee that 64 large commands fit. Use this four-tick exercise to
learn the protocol; use chunked Project experiments for longer runs.

If the same diagnostic is continued to12 in the chunked runner, its boundary
Jobs are T1#4(release12,deadline16,remaining1) and
T2#3(release12,deadline18,remaining3), with revision13/receipts13/effects0.
Its status is then `witness_complete`, stopped=true, exitCode=-1. This is a
diagnostic ending, not a lifetime schedulability proof.

### 13.5 Proof-oriented and protocol scenarios

Run the short protocol cases as separate saved State scenarios. Use Project
experiments for the longer feasibility runs, including the B=14 case. Do not
change a passing expected value to whatever the last run happened to return:

| Scenario | Expected |
| --- | --- |
| §11.5 arbitrary-deadline RM set, busy-period plan B=14 | Run to 14 without miss; first busy period completes; project simulation proof succeeds |
| T1=(0,1,1,5), T2=(0,3,3,5), same-row tie rule | First miss at 3, T2#1 remaining 1 |
| Initialize + three accepted ticks in that miss case | now=3, revision=4, receipts=4, effects=0 |
| Add one more fresh tick after that miss | Denied; same state and revision=4; receipts=5 |
| Retry an identical committed tick ID | Original receipt; no new work or receipt |
| Fresh tick with stale expected revision | Revision conflict, no work and no receipt |
| One task O=2,C=1,D=T=4 | Idle 0–2, release at 2, execute 2–3 |
| Same task set under RM and DM where D=T | Matching execution |
| A=(0,3,6,10), B=(0,2,4,20) | RM misses B at 4; DM completes B at 2, A at 5 |

Fixed State scenarios do not dynamically remove later steps after a miss.
They can deliberately test denied ticks. The actual project coordinator must
stop issuing simulation work at the first miss; that is an additional
orchestration requirement, not a property proved by a hand-written step list.

**Checkpoint 13:** State writes match the pure proposal; the first miss commits;
subsequent denial and receipt replay preserve the clock and work correctly.

## 14. Project result and orchestration

### 14.1 Final scalar result and optional adapter

Reduce per-core Analysis, Interval and simulation statuses into the final
public outputs in §4.2. The supplied `finalize` calculation returns
PreparationResult before simulation; the plan's End stages then bind either
that record's fields or RunStatus fields to the public scalar outputs. You do
not need to add a new primary ProjectResult record. A separate result adapter
is an optional rebuilding exercise. Keep the decision route in `reason`.

| Condition | status | exitCode | complete |
| --- | --- | ---: | --- |
| Invalid file/request | invalid_input | -1 in engineering model | false |
| Partitioner completed and failed | partition_failed | 1 | true |
| A per-core model/policy combination lacks support | unsupported | 2 | true |
| A valid negative analytical proof exists | unschedulable_analytical | 3 | true |
| Every core has a positive analytical certificate | schedulable | 0 | true |
| First simulated unfinished deadline occurs | unschedulable_simulated | 4 | true |
| Remaining cores finish their justified intervals with no miss | simulated_complete | 0 | true |
| A model-level preparation result is incomplete | inconclusive | -1 | false |

A malformed task file is rejected during import without starting a run. A
controller budget/evidence limit can stop a run with **Resource limit reached**
or **Inconclusive** before any End stage supplies final outputs. Such a run may
have no final `exitCode`; do not invent one from an incomplete checkpoint.
When different cores have different outcomes, a valid negative analytical
proof is decisive before an unsupported interval on another core.

`simulationUsed` describes whether the normal decision route actually simulated
CPU execution. Never set it just because an analytical component uses a bounded
mathematical recurrence. Supply the first-miss fields only for a real witness;
use empty ID and 0 numeric sentinels otherwise.

A system can finish with code 0 after some cores were proved analytically and
the others were simulated. Every core needs one valid certificate. Empty cores
need no ticks. Unsupported per-core scope and placement failure are distinct.

### 14.2 Run-result tests

Add one independent test for every table row. Add mixed-core cases: one proved
core plus one unfinished core must remain inconclusive; one proved core plus a
real miss must be code 4; two completed positive cores give code 0.

For synchronous constrained RM/DM, a normal project run should use an available
negative response-time proof and return 3. You can force a short simulation for
learning/visualization, but label it as a diagnostic run. Its simulated witness
does not change the expected normal project's analytical decision route.

### 14.3 The executable project plan

Open **Project experiments → Plan & models**. The supplied plan executes these
nine stages; they are not merely a process drawing:

| Stage | Kind | Action / branch |
| --- | --- | --- |
| validate | Call | Validate Task/Request; stop on invalid, resource-incomplete or direct zero-work result |
| partition | Call | Rank/assign tasks and compute checked common denominator; stop on failed placement |
| analyseCores | For each | Invoke AnalyseCore independently for each materialized Core; collect Analysis and Interval records |
| finalize | Call | Combine per-core proofs/support; proceed only when simulation is needed |
| owner | Create owner | Bind prepared Tasks/Cores/Intervals and Request into an isolated State owner |
| initialize | Command | Generate initial eligible releases |
| simulate | Repeat command | Execute tick until the returned Boolean stop condition, with a finite bound |
| endPreparation | End | Return the analytical, unsupported, invalid or incomplete preparation result |
| endSimulation | End | Return the stopped simulation result and first-miss witness |

Click a stage on the graph to inspect it. In its canvas inspector:

1. Set **Next stage**, or enable **Conditional route** and select a Boolean
   variable plus true/false targets.
2. Use **Typed input bindings** to choose public inputs, variables, record
   fields or exact literals. Matching types are checked on preparation.
3. Use **Output assignments** to choose which returned output updates each
   variable. Unassigned variables retain their values.
4. For the repeated command, choose **Repeat until** and **Maximum commands**.
5. Use **Open native editor** for a model's own calculation/State internals.
6. Export the changed native bundle or machine, return to experiments, select
   its stage and use **Replace model**. The retained bindings are validated;
   a successful edit gets a new exact plan pin.
7. Run **Test all component models**, then a small selected dataset suite.

Advanced stage/complete-plan JSON remains available when needed. It must be
applied or reset before execution. The ordinary routing, binding and repeat
changes above do not require writing JSON.

A pinned plan is an immutable run snapshot, separate from publishing an
installed catalog version. Editing a native installed component still requires
a new version before installation. Existing suites retain their exact prior
plan and inputs; replacing a stage does not upgrade them silently.

The separate legacy Workflow editor still has its bounded interactive behavior.
It is useful for human/adapter-task exercises; Project experiments supplies the
larger pure/State orchestration needed here without silently enlarging every
old workflow's budget.

**Checkpoint 14:** you can follow a real result through the executed stages and
change a typed route/binding in the inspector. Test all terminal paths before
considering your own edited plan complete.

## 15. Execute the supplied test sets

### 15.1 What is in the archive

There are 60 files, ten in each directory:

```text
tests/synchronous/implicit/
tests/synchronous/constrained/
tests/synchronous/arbitrary/
tests/asynchronous/implicit/
tests/asynchronous/constrained/
tests/asynchronous/arbitrary/
```

The files contain 201 tasks in total, two to five per file. Parameter ranges
are O=0…39, C=1…17, D=1…68, T=2…40. All sets have U<1 and all tasks have C<=D.
Consequently this archive alone does not test overload, an individually
impossible deadline, malformed input or failed packing. Add the custom tests
from earlier phases.

Actual numerical classification gives 20 implicit, 22 constrained and 18
arbitrary-deadline sets. Two directory labels are broader than their contents:

- `synchronous/arbitrary/taskset-5` is actually constrained.
- `asynchronous/arbitrary/taskset-1` is actually constrained.

Also, `asynchronous/constrained/taskset-0` has both offsets equal to 18. It is
synchronous after shifting the common origin. The legacy synchronous collection
reference rejects its nonzero offsets; the integrated project handles that
common-origin shift.

### 15.2 Import and bind the supplied files

Use **Datasets & matrix → Use supplied task sets**, or import the original ZIP
with **Import delimited file or ZIP**. The mapping is already configured:

| Input column / generated value | Task field |
| --- | --- |
| Column 1 | offset |
| Column 2 | wcet |
| Column 3 | deadline |
| Column 4 | period |
| Generated T1, T2, … | taskId |
| Generated 1, 2, … | order |
| Explicit literal 0 | rank |
| Explicit literal 0 | coreId |

Every archive member becomes one dataset. Import is atomic: a malformed file
rejects the import with its path/row/field instead of leaving a partial suite.
Source and typed hashes remain visible. Preview a file before running it.

For a custom exercise, save a small semicolon file using this same format and
import it. **Show import mapping** lets you configure another exact record
schema. Headers, generated fields and defaults are explicit. A JSON bundle
chooser is still for component JSON, not for task files.

The Dataset input selector binds the chosen collection to the plan's `tasks`
input. Common inputs provide Request; matrix axes replace selected Request
fields for each case. This replaces the manual copy from a Data fixture into
sixty separate calculation tests or State overrides.

The older constrained RM/DM reference still admits only its original 21 raw
fixtures. Use the complete **Periodic scheduling project** experiment for this
exercise; the old scope is not a limitation of the new project models.

### 15.3 First complete archive exercise

Start with `synchronous/constrained/taskset-7`:

```text
0;1;1;5
0;3;3;5
```

1. Use the already imported T1/T2 dataset, with order 1 and 2 and input
   `rank=coreId=0`. Partitioning supplies the core assignment. Only when building
   a separate native State exercise should you enter the assigned copies with
   `coreId=1` yourself.
2. Compare H=5, U=4/5, actual class constrained and synchronous.
3. Under RM, equal periods are resolved by row order: T1 first.
4. Under DM and EDF, deadline 1 gives T1 priority over deadline 3.
5. For RM/DM, response-time analysis proves T2 needs 4 units of response time
   against D=3; normal project result is code 3, without simulation.
6. To learn the lifecycle, run an explicitly diagnostic three-tick scenario:
   T1 executes 0–1, T2 executes 1–3, and T2#1 misses at 3 with one unit left.
7. Check initialize+three accepted ticks gives revision=receipts=4, no effects.
8. Under EDF, utilization alone cannot prove this constrained-deadline set.
   A normal supported simulation reaches the same miss and returns code 4,
   unless you later add an applicable exact negative demand test.

Now use the overlapping-job exercise in §11.5 and the offset exercise in §13.5.
These train the features missing from the earlier one-job-per-task model.

### 15.4 Offset-aware runs and continuation

Select `asynchronous/constrained/taskset-6`, apply the one-core three-policy
preset, load reference expectations and run the selected cases. The complete
project runner records first misses at:

| Algorithm | Time | Job |
| --- | ---: | --- |
| RM | 77 | T1#3 |
| DM | 77 | T1#3 |
| EDF | 158 | T1#6 |

These cross the legacy 64-command boundary. Do not add 158 command rows.
The runner generates unique command identities and expected revisions,
commits checkpoints/journals atomically, and continues the same owner.

For another positive continuation example, RM on
`asynchronous/constrained/taskset-5` needs simulation through endpoint **1211**
when its analytical envelope is inconclusive. The integrated reference
acceptance includes that full run; a short no-miss prefix would be insufficient.

For the hand-checkable time-45 witness, select
`asynchronous/constrained/taskset-2` under RM. T1#2 is released at 30, has
absolute deadline 45 and retains one unit at the miss. Appendix B provides the
complete unfinished Jobs collection. Inspect the saved run rather than manually
writing 45 tick commands.

### 15.5 Checked limits and persistent evidence

In **Datasets & matrix → Execution limits**, the defaults per case are:

| Limit | Default | Editable range |
| --- | ---: | --- |
| Total experiment transitions | 3,000,000 | 1…10,000,000 |
| Requested transitions per chunk | 32 | 1…64 |
| Total primitive operations | 1,000,000,000,000 | 1…10,000,000,000,000 |
| Total component calls | 100,000,000,000 | 1…10,000,000,000,000 |
| Total retained evidence | 1024 MiB = 1 GiB | 0.00390625…8192 MiB, representing whole bytes |

Expand **Execution limits** before submitting a suite. Enter whole decimal
counts; fractions and exponent notation are rejected for count fields. An
invalid budget disables execution and is not a scheduling verdict. Budgets are
saved with the submitted suite and with **Export input draft**.

A chunk can finish earlier because its State work budget is full or it yields
at a safe action boundary. Requested chunk size is an upper bound, not a promise
that every chunk has that many transitions. Changing chunk layout must preserve
business state, job execution and receipt semantics.

The current reference model's checked task capacity is 16, with at most 64
unfinished Jobs and at most 16 materialized cores. Requested core count can be
any positive safe integer; unused cores beyond min(m,N) are omitted. Task O/C
are checked in 0…1,000,000 and D/T in 1…1,000,000; checked exact hyperperiod
arithmetic has an additional safe-load bound. Those are operational bounds of
this model implementation, not a theorem that larger valid systems are
unschedulable. All supplied files fit the input capacities.

Generic record/collection, byte, graph-depth and arithmetic limits still apply.
The runner does not turn a partial calculation or truncated Job collection into
a proof. It reports **Resource limit** or **Inconclusive** separately. Inspect
the message, simplify the model or increase an applicable execution allowance,
then create a new run. A model-level capacity may require a new model version,
not just a larger total run budget.

Checkpointing preserves the model/data pins, all owned values, original restart
baselines, revision and protocol counts. Earlier receipts/effect payloads stay
in the immutable database journal; archived receipt replay is checked before
current revision. A chunk's checkpoint, fresh journal entries and evidence
commit together. Pause/cancel fences prevent a late worker from publishing over
your control request. Graceful server restart preserves the last committed
checkpoint and resumes queued work; after an abrupt worker failure its lease
must expire before another worker takes over.

Evidence is stored in hash-chained chunks and read in pages. Compact transition
evidence retains changed owned slots, root decision outputs, receipt results
and explicit activity/marker records; it omits individual primitive events.
The exact native model remains pinned and inspectable. A downloaded run can
therefore be large; the download streams rather than inserting the whole
history into an editable workspace or browser draft.

### 15.6 Acceptance ledger

Use the saved suite as your acceptance ledger. Each case retains its inputs,
expectations, result and evidence; export the suite when you need a separate
copy. You do not need to transcribe a second spreadsheet. Inspect these fields
when reviewing a case:

| Field | Record |
| --- | --- |
| Case | Full relative taskset path |
| Input | Exact Task values and request |
| Scope | Actual numerical class and per-core support |
| Partition | Exact assignments and core loads |
| Analysis | Method, conclusion and completion |
| Interval | Per-core theorem, origin and endpoint |
| Simulation | Needed? Completed? First miss? |
| Expected | Independent verdict / job witness / reason |
| Actual | Saved run ID, exact plan/machine pins and chunk hashes |
| Status | Passed / failed / unsupported as designed / blocked by platform |

The 60 files × 3 policies give **180 one-core cases** in the first preset.
The second preset runs **1,440 two-core cases**; the full preset runs **4,320**
requests over 1/2/4 cores. Use these presets and bulk controls rather than
creating a separate scenario by hand. Batch suites accept up to 8,192 cases;
individual native component definitions still keep their own smaller test-case
bounds. Source definitions and exact Data locks are stored once per pin.

Unsupported true-asynchronous D>T RM/DM cells may correctly return code 2 even
when an independent scheduling oracle found a feasible schedule. Conversely,
an operational limit in a theoretically supported cell stays blocked or
inconclusive, not “unsupported as designed.”

**Checkpoint 15:** every requested test has either actual passing evidence, a
justified unsupported result, a failure to fix, or an explicit platform block.
There are no unrecorded cases called complete by implication.

### 15.7 Validation of the included reference revision

The automated model-runner validation on 23 November 2026 executed all 4,320
supplied requests against the independent expectation map. Every expectation
passed. Of these requests, 924 used simulation; the greatest observed clock
was 1211. This reference revision produced:

| Policy | Code 0 | Code 1 | Code 2 | Code 3 | Code 4 | Total |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| RM | 941 | 0 | 189 | 166 | 144 | 1440 |
| DM | 1049 | 0 | 189 | 161 | 41 | 1440 |
| EDF | 1238 | 0 | 0 | 0 | 202 | 1440 |

These counts describe this pinned reference, not every future edited model or
an assumed completion time for a browser campaign. The independent negative
expectations permit a valid analytical or simulated route as explained above.
Run your own saved suite after changing a model; retain its actual evidence and
keep unmatched or unfinished cases visible.

## 16. Execution graph and evidence

### 16.1 Plot the saved experiment

1. Open **Runs & evidence** and select a simulation run.
2. Read its recorded outputs and owner state before inspecting the picture.
3. Load evidence pages. The plot represents the loaded window; load more pages
   to inspect later work. A partial loaded window is not a completed proof.
4. Inspect CPU lanes, distinct task/job identities, release/deadline markers and
   the changed deadline-miss flag. The reference uses stable task colours and
   an exported legend; hover or select a bar for its complete Job identity.
   Idle is grey and the miss marker is red. Missing or unclassified evidence
   stays a gap.
   Colors and the compact legend group by the first identity value (`taskId`
   in this reference). Idle is grey and the miss flag is red. Hover or select an
   activity for its complete task/job identity, including the job number.
5. Select a step or activity to read its saved changes and exact source identity.
6. Export SVG for the plotted window and export the run for its full chunked
   provenance. A currently edited unrelated plan must not supply a saved run's
   mapping or labels.

The reference mapping pins ExecuteJobUnit, `executed`, Job input `item`,
identity fields `taskId,jobNumber`, lane input `coreId`, start input `now`, and
unit duration 1. Owned Job records produce real release/deadline markers;
an idle sentinel does not become a fake job release. The miss marker
reads `status.deadlineMiss`.

Activity records have explicit start/end times. The timeline is not forced to
stretch every leaf over a whole multi-action chunk. Known execution suppresses
an overlapping false idle classification on the same resource. Chunking
preserves the individual modeled transitions and their identities.

Analytical-only results have proof evidence and no fabricated CPU bars. A
separately requested diagnostic simulation is useful for learning but does not
change the normal analytical decision route.

### 16.2 Inspect native State evidence separately

For a small manual State Scenario, the legacy State Evidence timeline remains
available with configurable mappings and SVG export. Follow
[the collection timeline guide](COLLECTION_SCHEDULING.md#inspect-the-collection-timeline)
for the old RM/DM example. Its record identity differs from the new Job schema.
This view still reads one finite State Scenario; use the new experiment evidence
view for the long project campaign.

### 16.3 Visual acceptance

Check the known twelve-unit sequence; the simultaneous T2#1/T2#2 lifecycle;
two cores working at once; initial idle before offset 2; an exact-boundary miss;
no activity after that miss; and a saved plot unchanged by unrelated draft
edits. The SVG must identify the recorded run/plan and the evidence window.

## 17. Engineering-plane completion gate

Finish in this order; leave incomplete boxes visibly unchecked:

- [ ] Project boundary and exit-code meanings are documented.
- [ ] Every task file imports into the correct exact Task records; GUI Request
      defaults and result codes are documented. A standalone CLI remains an
      optional later adapter.
- [ ] Data identity, Task/Job separation and composite Job keys are correct.
- [ ] Math helpers pass, including unsafe divisor/overflow paths.
- [ ] RM/DM/EDF selectors pass ties, readiness and multiple-job cases.
- [ ] All four partitioners and IU/DU pass success/failure examples.
- [ ] Per-core analytical tests distinguish exact, sufficient and inconclusive.
- [ ] The feasibility matrix has a justified bound/rejection in every cell.
- [ ] Interval minimization choices are explained; H is not used blindly.
- [ ] Release, execute, update, deadline and retirement models pass individually.
- [ ] One tick passes with multiple cores and overlapping Jobs.
- [ ] State commits first misses, denies later work and replays receipts safely.
- [ ] Your edited executable project plan passes every result path.
- [ ] Run the >64-command witnesses and positive endpoint1211 through the
      integrated runner; inspect their continued owner and journal evidence.
- [ ] All 180 supplied one-core cases are accounted for in the ledger.
- [ ] Multiprocessor policy/heuristic/order coverage and custom edge cases pass.
- [ ] Timeline bars and miss markers agree with saved evidence.
- [ ] Workspaces/bundles, versions, scenarios, mappings and evidence references
      are exported with no pending source buffers.
- [ ] You can explain the reasoning and trace for one case from each actual
      task-model category without copying an answer from a graph.

The platform now supplies the integrated driver and reference models. These
checkboxes are your learning/authoring acceptance gate: a changed model is not
verified merely because the earlier reference passed. Keep any newly failed,
unmatched or capacity-incomplete case visible until it is explained or fixed.

## 18. Export and later implementation choices

Once the relevant completion gates pass, you already have an executable
engineering model inside SDL STUDIO. Export the pinned plan, reusable native
models, input draft, suite summary and selected run evidence. You can continue
using that model in the platform without writing a separate scheduling kernel.

If you later choose a standalone implementation or runtime adapter, transfer
the verified contracts as follows:

| Verified engineering artifact | Later code responsibility |
| --- | --- |
| Task/Request validation | File parser and CLI options/defaults |
| Exact Task and Job records | Runtime data structures |
| JobBefore / SelectReadyJob | RM, DM and EDF policy functions |
| Utilization ranking / ChooseCore / PartitionTasks | Partitioning module |
| Analytical components | Fast schedulability checks |
| Interval planner and support matrix | Feasibility-interval module and error explanations |
| TickProject and initialization | Simulator transition semantics |
| Conditional long-run orchestration | Simulation driver and deterministic termination |
| Final scalar result ports | Exit codes, stdout/stderr and diagnostics |
| Saved independent scenarios and ledger | Automated regression fixtures |
| Timeline mapping | Optional plotting adapter |

Carry the input-row tie rule, units, boundary ordering and complete job identity
through unchanged. Do not change the model semantics to accommodate a convenient
data structure. Re-run the same tests against the actual implementation and
compare intermediate transitions, not only final codes.

Prepare the report from the engineering evidence: project description within
the requested maximum, user guide, supported/unsupported interval table and
theorem references, partitioning/tie decisions, analytical shortcuts, test
coverage, limitations, and optional visualization. Practice explaining why a
specific case terminates with each code. The project ultimately requires source
code plus a PDF report; this Markdown manual and the studio workspace prepare
those deliverables but do not replace them.

## Appendix A: all supplied task sets

These are the exact task-file contents, transcribed from the supplied archive.
For every block, the columns are `offset;wcet;deadline;period`; assign IDs
and order from the rows starting at 1. No row describes a pre-existing Job.

Archive SHA-256:

`4a266efebed497812a87ea949371e23b491ccb1e05a25d746d2614ba319efade`

### synchronous/implicit

#### `synchronous/implicit/taskset-0`

```text
0;2;23;23
0;1;6;6
0;1;10;10
0;6;19;19
0;3;22;22
```

#### `synchronous/implicit/taskset-1`

```text
0;3;4;4
0;1;20;20
```

#### `synchronous/implicit/taskset-2`

```text
0;8;33;33
0;5;9;9
```

#### `synchronous/implicit/taskset-3`

```text
0;1;3;3
0;17;37;37
```

#### `synchronous/implicit/taskset-4`

```text
0;5;23;23
0;4;21;21
0;2;9;9
0;1;6;6
```

#### `synchronous/implicit/taskset-5`

```text
0;1;8;8
0;1;17;17
0;9;26;26
0;2;13;13
0;3;26;26
```

#### `synchronous/implicit/taskset-6`

```text
0;1;17;17
0;4;33;33
0;7;16;16
0;2;11;11
```

#### `synchronous/implicit/taskset-7`

```text
0;8;39;39
0;5;18;18
0;6;19;19
```

#### `synchronous/implicit/taskset-8`

```text
0;3;8;8
0;14;33;33
```

#### `synchronous/implicit/taskset-9`

```text
0;13;35;35
0;3;7;7
```

### synchronous/constrained

#### `synchronous/constrained/taskset-0`

```text
0;13;16;30
0;11;19;30
```

#### `synchronous/constrained/taskset-1`

```text
0;3;9;31
0;7;16;36
0;3;13;20
0;2;8;29
0;2;5;7
```

#### `synchronous/constrained/taskset-2`

```text
0;1;2;4
0;3;12;25
0;4;5;17
0;1;2;5
```

#### `synchronous/constrained/taskset-3`

```text
0;1;1;6
0;3;23;37
0;8;23;31
0;11;31;37
```

#### `synchronous/constrained/taskset-4`

```text
0;5;8;19
0;7;10;32
0;1;14;14
0;1;4;4
```

#### `synchronous/constrained/taskset-5`

```text
0;5;8;8
0;3;11;17
```

#### `synchronous/constrained/taskset-6`

```text
0;2;14;17
0;13;13;19
```

#### `synchronous/constrained/taskset-7`

```text
0;1;1;5
0;3;3;5
```

#### `synchronous/constrained/taskset-8`

```text
0;3;7;38
0;1;4;7
0;6;10;13
0;2;6;17
```

#### `synchronous/constrained/taskset-9`

```text
0;10;11;19
0;3;10;11
```

### synchronous/arbitrary

#### `synchronous/arbitrary/taskset-0`

```text
0;1;1;5
0;5;5;29
0;2;11;11
0;1;12;11
0;2;5;13
```

#### `synchronous/arbitrary/taskset-1`

```text
0;4;13;11
0;7;32;16
```

#### `synchronous/arbitrary/taskset-2`

```text
0;1;33;24
0;3;43;31
0;1;1;3
0;4;30;23
0;4;34;27
```

#### `synchronous/arbitrary/taskset-3`

```text
0;6;35;19
0;1;22;20
0;7;27;26
0;1;16;8
0;1;2;25
```

#### `synchronous/arbitrary/taskset-4`

```text
0;1;9;10
0;9;67;40
0;8;9;35
0;3;15;17
0;1;15;15
```

#### `synchronous/arbitrary/taskset-5`

```text
0;2;4;5
0;2;4;5
```

#### `synchronous/arbitrary/taskset-6`

```text
0;1;12;14
0;2;3;5
0;1;16;37
0;1;2;9
0;3;28;16
```

#### `synchronous/arbitrary/taskset-7`

```text
0;3;20;10
0;1;2;2
```

#### `synchronous/arbitrary/taskset-8`

```text
0;1;27;14
0;7;68;36
0;9;22;22
0;1;4;8
```

#### `synchronous/arbitrary/taskset-9`

```text
0;10;36;23
0;4;16;19
0;2;2;13
```

### asynchronous/implicit

#### `asynchronous/implicit/taskset-0`

```text
16;8;37;37
36;3;23;23
24;1;14;14
3;1;5;5
33;2;11;11
```

#### `asynchronous/implicit/taskset-1`

```text
22;17;24;24
36;1;11;11
```

#### `asynchronous/implicit/taskset-2`

```text
31;1;15;15
31;1;8;8
26;1;4;4
11;6;25;25
22;4;33;33
```

#### `asynchronous/implicit/taskset-3`

```text
28;11;40;40
11;4;39;39
4;5;32;32
29;1;15;15
3;1;5;5
```

#### `asynchronous/implicit/taskset-4`

```text
24;13;28;28
34;1;12;12
25;1;7;7
25;4;37;37
```

#### `asynchronous/implicit/taskset-5`

```text
1;11;35;35
39;2;25;25
37;13;32;32
```

#### `asynchronous/implicit/taskset-6`

```text
28;2;17;17
35;1;4;4
21;7;25;25
37;4;27;27
```

#### `asynchronous/implicit/taskset-7`

```text
25;1;4;4
12;1;17;17
30;6;37;37
12;4;15;15
24;2;31;31
```

#### `asynchronous/implicit/taskset-8`

```text
4;7;36;36
11;13;31;31
6;3;25;25
12;1;15;15
```

#### `asynchronous/implicit/taskset-9`

```text
21;9;29;29
4;1;2;2
```

### asynchronous/constrained

#### `asynchronous/constrained/taskset-0`

```text
18;8;11;13
18;5;16;27
```

#### `asynchronous/constrained/taskset-1`

```text
10;1;19;34
16;4;5;9
3;1;3;3
```

#### `asynchronous/constrained/taskset-2`

```text
3;5;15;27
13;4;10;19
10;5;18;22
9;1;9;18
10;1;2;8
```

#### `asynchronous/constrained/taskset-3`

```text
33;1;2;14
13;1;8;9
38;12;34;35
37;11;22;40
```

#### `asynchronous/constrained/taskset-4`

```text
4;1;1;3
28;8;17;17
```

#### `asynchronous/constrained/taskset-5`

```text
22;1;9;9
31;3;10;10
38;3;10;13
15;2;7;13
```

#### `asynchronous/constrained/taskset-6`

```text
12;7;11;27
28;2;16;23
28;1;6;7
34;4;6;13
```

#### `asynchronous/constrained/taskset-7`

```text
24;2;10;13
11;1;2;9
1;7;12;13
```

#### `asynchronous/constrained/taskset-8`

```text
24;1;2;6
25;1;5;6
10;5;26;39
20;9;35;40
23;4;30;35
```

#### `asynchronous/constrained/taskset-9`

```text
37;6;12;13
29;1;1;3
```

### asynchronous/arbitrary

#### `asynchronous/arbitrary/taskset-0`

```text
8;9;21;19
2;1;2;3
```

#### `asynchronous/arbitrary/taskset-1`

```text
1;9;9;20
7;7;11;20
```

#### `asynchronous/arbitrary/taskset-2`

```text
25;7;31;29
11;1;5;7
16;5;12;12
```

#### `asynchronous/arbitrary/taskset-3`

```text
22;1;3;4
0;5;35;21
6;3;19;26
3;1;3;5
```

#### `asynchronous/arbitrary/taskset-4`

```text
26;5;27;14
32;15;22;34
```

#### `asynchronous/arbitrary/taskset-5`

```text
39;4;32;21
9;5;26;21
28;1;13;15
29;5;56;34
30;5;24;32
```

#### `asynchronous/arbitrary/taskset-6`

```text
11;11;43;27
31;1;10;14
37;1;12;14
8;1;8;4
```

#### `asynchronous/arbitrary/taskset-7`

```text
38;9;28;22
22;7;7;18
```

#### `asynchronous/arbitrary/taskset-8`

```text
17;11;30;21
34;8;57;29
```

#### `asynchronous/arbitrary/taskset-9`

```text
30;17;47;24
19;1;1;11
```

## Appendix B: independent reference outcomes

This table is an independently computed one-core scheduling oracle. The table
itself is **not saved execution evidence**; use recorded project suites for
that. Its outcomes were computed from the archive and checked against a
separate unit-tick implementation for all 180 cases through time 2000. All
observed first misses occur by 158.

Assumptions: full WCET demand, preemption, independent periodic jobs, zero
overhead, row-order ties and FIFO for the same task. Completion exactly at a
deadline succeeds; unfinished deadlines are checked before same-time releases.

`OK a→b` means the complete unfinished-job state and next-release phases,
normalized relative to time, repeat at a and b. Task configuration is unchanged;
deterministic future behavior therefore repeats. Absolute job sequence shifts
do not change the declared tie rule. These fixture-specific cycle certificates
are not a universal smallest feasibility-interval formula. The reference search
used an explicit guard; no case exhausted it.

`MISS t: Ti#k (r)` means first missed deadline at time t, identified Job and
remaining execution r. This is an expected witness if the normal project route
needs simulation. An available analytical proof can instead give code 3 before
simulating. A missing justified interval can instead produce code 2.

Class `I`=implicit, `C`=constrained with at least one D<T, `A`=some D>T.
Origin `Sx`=all offsets equal x; `Async`=unequal offsets. “Raw ref” says only
whether the existing synchronous RM/DM collection reference admits these task
inputs; it does not imply support for EDF or completion of a long scenario.

| File | N | Exact U | H | Class / origin | Legacy RM/DM ref | RM | DM | EDF |
| --- | ---: | --- | ---: | --- | --- | --- | --- | --- |
| `synchronous/implicit/taskset-0` | 5 | 116201/144210 | 144210 | I / S0 | yes | OK 0→144210 | OK 0→144210 | OK 0→144210 |
| `synchronous/implicit/taskset-1` | 2 | 4/5 | 20 | I / S0 | yes | OK 0→20 | OK 0→20 | OK 0→20 |
| `synchronous/implicit/taskset-2` | 2 | 79/99 | 99 | I / S0 | yes | OK 0→99 | OK 0→99 | OK 0→99 |
| `synchronous/implicit/taskset-3` | 2 | 88/111 | 111 | I / S0 | yes | OK 0→111 | OK 0→111 | OK 0→111 |
| `synchronous/implicit/taskset-4` | 4 | 2309/2898 | 2898 | I / S0 | yes | OK 0→2898 | OK 0→2898 | OK 0→2898 |
| `synchronous/implicit/taskset-5` | 5 | 1413/1768 | 1768 | I / S0 | yes | OK 0→1768 | OK 0→1768 | OK 0→1768 |
| `synchronous/implicit/taskset-6` | 4 | 7175/8976 | 8976 | I / S0 | yes | OK 0→8976 | OK 0→8976 | OK 0→8976 |
| `synchronous/implicit/taskset-7` | 3 | 3551/4446 | 4446 | I / S0 | yes | OK 0→4446 | OK 0→4446 | OK 0→4446 |
| `synchronous/implicit/taskset-8` | 2 | 211/264 | 264 | I / S0 | yes | OK 0→264 | OK 0→264 | OK 0→264 |
| `synchronous/implicit/taskset-9` | 2 | 4/5 | 35 | I / S0 | yes | OK 0→35 | OK 0→35 | OK 0→35 |
| `synchronous/constrained/taskset-0` | 2 | 4/5 | 30 | C / S0 | yes | MISS 19: T2#1 (5) | MISS 19: T2#1 (5) | MISS 19: T2#1 (5) |
| `synchronous/constrained/taskset-1` | 5 | 450773/566370 | 1132740 | C / S0 | yes | MISS 9: T1#1 (3) | MISS 16: T2#1 (5) | MISS 16: T2#1 (3) |
| `synchronous/constrained/taskset-2` | 4 | 1369/1700 | 1700 | C / S0 | yes | MISS 5: T3#1 (2) | MISS 5: T3#1 (2) | MISS 5: T3#1 (1) |
| `synchronous/constrained/taskset-3` | 4 | 5527/6882 | 6882 | C / S0 | yes | OK 0→6882 | OK 0→6882 | OK 0→6882 |
| `synchronous/constrained/taskset-4` | 4 | 3419/4256 | 4256 | C / S0 | yes | MISS 10: T2#1 (6) | MISS 10: T2#1 (5) | MISS 10: T2#1 (4) |
| `synchronous/constrained/taskset-5` | 2 | 109/136 | 136 | C / S0 | yes | OK 0→136 | OK 0→136 | OK 0→136 |
| `synchronous/constrained/taskset-6` | 2 | 259/323 | 323 | C / S0 | yes | MISS 13: T2#1 (2) | MISS 14: T1#1 (1) | MISS 14: T1#1 (1) |
| `synchronous/constrained/taskset-7` | 2 | 4/5 | 5 | C / S0 | yes | MISS 3: T2#1 (1) | MISS 3: T2#1 (1) | MISS 3: T2#1 (1) |
| `synchronous/constrained/taskset-8` | 4 | 47087/58786 | 58786 | C / S0 | yes | MISS 6: T4#1 (2) | MISS 10: T3#1 (3) | MISS 10: T3#1 (2) |
| `synchronous/constrained/taskset-9` | 2 | 167/209 | 209 | C / S0 | yes | MISS 11: T1#1 (2) | MISS 11: T1#1 (2) | MISS 11: T1#1 (2) |
| `synchronous/arbitrary/taskset-0` | 5 | 16567/20735 | 20735 | A / S0 | no | MISS 5: T2#1 (5), T5#1 (1) | MISS 5: T2#1 (1), T5#1 (2) | MISS 5: T2#1 (1), T5#1 (2) |
| `synchronous/arbitrary/taskset-1` | 2 | 141/176 | 176 | A / S0 | no | OK 0→176 | OK 0→176 | OK 0→176 |
| `synchronous/arbitrary/taskset-2` | 5 | 122257/154008 | 154008 | A / S0 | no | OK 0→154008 | OK 0→154008 | OK 0→154008 |
| `synchronous/arbitrary/taskset-3` | 5 | 39521/49400 | 49400 | A / S0 | no | MISS 2: T5#1 (1) | OK 0→49400 | OK 0→49400 |
| `synchronous/arbitrary/taskset-4` | 5 | 11377/14280 | 14280 | A / S0 | no | MISS 9: T3#1 (4) | OK 0→14280 | OK 0→14280 |
| `synchronous/arbitrary/taskset-5` | 2 | 4/5 | 5 | C / S0 | yes | OK 0→5 | OK 0→5 | OK 0→5 |
| `synchronous/arbitrary/taskset-6` | 5 | 148637/186480 | 186480 | A / S0 | no | MISS 2: T4#1 (1) | OK 0→186480 | OK 0→186480 |
| `synchronous/arbitrary/taskset-7` | 2 | 4/5 | 10 | A / S0 | no | OK 0→10 | OK 0→10 | OK 0→10 |
| `synchronous/arbitrary/taskset-8` | 4 | 4435/5544 | 5544 | A / S0 | no | OK 0→5544 | OK 0→5544 | OK 0→5544 |
| `synchronous/arbitrary/taskset-9` | 3 | 4540/5681 | 5681 | A / S0 | no | OK 0→5681 | OK 0→5681 | OK 0→5681 |
| `asynchronous/implicit/taskset-0` | 5 | 524149/655270 | 655270 | I / Async | no | OK 36→655306 | OK 36→655306 | OK 36→655306 |
| `asynchronous/implicit/taskset-1` | 2 | 211/264 | 264 | I / Async | no | OK 300→564 | OK 300→564 | OK 300→564 |
| `asynchronous/implicit/taskset-2` | 5 | 5299/6600 | 6600 | I / Async | no | OK 31→6631 | OK 31→6631 | OK 31→6631 |
| `asynchronous/implicit/taskset-3` | 5 | 333/416 | 6240 | I / Async | no | OK 29→6269 | OK 29→6269 | OK 29→6269 |
| `asynchronous/implicit/taskset-4` | 4 | 1241/1554 | 3108 | I / Async | no | OK 34→3142 | OK 34→3142 | OK 34→3142 |
| `asynchronous/implicit/taskset-5` | 3 | 4483/5600 | 5600 | I / Async | no | OK 39→5639 | OK 39→5639 | OK 39→5639 |
| `asynchronous/implicit/taskset-6` | 4 | 36527/45900 | 45900 | I / Async | no | OK 37→45937 | OK 37→45937 | OK 37→45937 |
| `asynchronous/implicit/taskset-7` | 5 | 938489/1169940 | 1169940 | I / Async | no | OK 30→1169970 | OK 30→1169970 | OK 30→1169970 |
| `asynchronous/implicit/taskset-8` | 4 | 22333/27900 | 27900 | I / Async | no | OK 12→27912 | OK 12→27912 | OK 12→27912 |
| `asynchronous/implicit/taskset-9` | 2 | 47/58 | 58 | I / Async | no | OK 21→79 | OK 21→79 | OK 21→79 |
| `asynchronous/constrained/taskset-0` | 2 | 281/351 | 351 | C / S18 | no | OK 18→369 | OK 18→369 | OK 18→369 |
| `asynchronous/constrained/taskset-1` | 3 | 247/306 | 306 | C / Async | no | OK 16→322 | OK 16→322 | OK 16→322 |
| `asynchronous/constrained/taskset-2` | 5 | 36275/45144 | 45144 | C / Async | no | MISS 45: T1#2 (1) | OK 13→45157 | OK 13→45157 |
| `asynchronous/constrained/taskset-3` | 4 | 2017/2520 | 2520 | C / Async | no | MISS 59: T4#1 (5) | OK 38→2558 | OK 38→2558 |
| `asynchronous/constrained/taskset-4` | 2 | 41/51 | 51 | C / Async | no | OK 28→79 | OK 28→79 | OK 28→79 |
| `asynchronous/constrained/taskset-5` | 4 | 931/1170 | 1170 | C / Async | no | OK 38→1208 | OK 38→1208 | OK 38→1208 |
| `asynchronous/constrained/taskset-6` | 4 | 45026/56511 | 56511 | C / Async | no | MISS 77: T1#3 (1) | MISS 77: T1#3 (1) | MISS 158: T1#6 (1) |
| `asynchronous/constrained/taskset-7` | 3 | 94/117 | 117 | C / Async | no | OK 24→141 | OK 24→141 | OK 24→141 |
| `asynchronous/constrained/taskset-8` | 5 | 583/728 | 10920 | C / Async | no | OK 25→10945 | OK 25→10945 | OK 25→10945 |
| `asynchronous/constrained/taskset-9` | 2 | 31/39 | 39 | C / Async | no | OK 37→76 | OK 37→76 | OK 37→76 |
| `asynchronous/arbitrary/taskset-0` | 2 | 46/57 | 57 | A / Async | no | OK 8→65 | OK 8→65 | OK 8→65 |
| `asynchronous/arbitrary/taskset-1` | 2 | 4/5 | 20 | C / Async | no | OK 7→27 | OK 7→27 | OK 7→27 |
| `asynchronous/arbitrary/taskset-2` | 3 | 1951/2436 | 2436 | A / Async | no | OK 25→2461 | OK 25→2461 | OK 25→2461 |
| `asynchronous/arbitrary/taskset-3` | 4 | 4387/5460 | 5460 | A / Async | no | OK 22→5482 | OK 22→5482 | OK 22→5482 |
| `asynchronous/arbitrary/taskset-4` | 2 | 95/119 | 238 | A / Async | no | MISS 88: T2#2 (3) | OK 32→270 | OK 32→270 |
| `asynchronous/arbitrary/taskset-5` | 5 | 45613/57120 | 57120 | A / Async | no | OK 39→57159 | OK 39→57159 | OK 39→57159 |
| `asynchronous/arbitrary/taskset-6` | 4 | 605/756 | 756 | A / Async | no | OK 37→793 | OK 37→793 | OK 37→793 |
| `asynchronous/arbitrary/taskset-7` | 2 | 79/99 | 198 | A / Async | no | OK 38→236 | OK 38→236 | OK 38→236 |
| `asynchronous/arbitrary/taskset-8` | 2 | 487/609 | 609 | A / Async | no | OK 34→643 | OK 34→643 | OK 34→643 |
| `asynchronous/arbitrary/taskset-9` | 2 | 211/264 | 264 | A / Async | no | OK 30→294 | OK 30→294 | OK 30→294 |

Totals for the independent one-core oracle:

| Policy | Schedulable | First miss |
| --- | ---: | ---: |
| RM | 44 | 16 |
| DM | 50 | 10 |
| EDF | 50 | 10 |

The nine genuinely asynchronous arbitrary-deadline files in that directory
remain code-2 cases for the course-based RM/DM interval catalogue when no direct
proof applies. Their oracle outcomes do not grant the project an unimplemented
interval theorem. The actual constrained `asynchronous/arbitrary/taskset-1`
must take the constrained branch.

### Full time-45 expected State witness

For `asynchronous/constrained/taskset-2`, RM, one core, the entire unfinished
Jobs collection at the first miss is **one** Job:

| Field | Expected value |
| --- | --- |
| taskId | T1 |
| taskOrder | 1 |
| jobNumber | 2 |
| coreId | 1 |
| releaseTime | 30 |
| absoluteDeadline | 45 |
| remainingTime | 1 |
| period | 27 |
| relativeDeadline | 15 |

All other released Jobs have completed and are retired. T4#3, due to release
at 45, is not released because the miss is checked first.

The prepared FTP interval has RM priority order T5,T4,T2,T3,T1; H=45,144;
S evolves `10→27→32→32→57`, so the chosen endpoint is 45,201 (the alternative
is 90,301). Retain this verified endpoint even though the negative run stops
early at 45.

Expected owned values: now=45; status.initialized=true, stopped=true,
deadlineMiss=true, simulationUsed=true, status=`unschedulable_simulated`,
exitCode=4, firstMissTime=45, missCoreId=1, missTaskId=T1, missJobNumber=2.
Set message=`unfinished job at absolute deadline`. Tasks, Cores,
Intervals and Request remain identical to the prepared input values.

Expected protocol counts: revision=46, receipts=46, effects=0 after initialize
plus 45 accepted ticks. A subsequent fresh denied tick adds a receipt only.

### Useful distinctions to explain aloud

1. A short no-miss prefix is an observation; a completed applicable interval
   or analytical theorem gives a verdict.
2. The `asynchronous/implicit/taskset-1` reference repeats at 300 and 564,
   not at 36 and 300. Omax+H is not a universal warm-up bound.
3. `asynchronous/constrained/taskset-1` is feasible despite failing its
   synchronous-envelope response-time test.
4. Some archive task sets fail even though all utilization values are below
   one; deadlines and priority interference still matter.
5. The archive describes Tasks; generated Jobs carry execution evidence.
