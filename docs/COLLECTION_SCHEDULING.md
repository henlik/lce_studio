# RM/DM scheduling with task collections

For the complete assignment with EDF, offsets, overlapping jobs, partitioning
and long saved runs, use [Project experiments and the full
walkthrough](SCHEDULING_PROJECT_ENGINEERING_WALKTHROUGH.md). This guide describes
the smaller synchronous RM/DM teaching models and their original State scenarios.

The collection models accept a task list and an RM or DM policy. Adding tasks
changes experiment data rather than adding ports, State slots or graph nodes.
They are ordinary portable calculation and State models; the engine contains no
native RM/DM scheduling kernel. Existing two-task examples remain separate and
retain their original exact data contracts and results.

## Checked scope

- 1–16 independent periodic tasks on one fully preemptive processor, with zero
  scheduling overhead.
- Synchronous releases: every task's offset is zero.
- Positive integer WCET, relative deadline and period, each at most 1,000,000.
- Constrained deadlines: `D <= T`. `C > D` is allowed so a real deadline failure
  can be analysed and observed.
- Unique nonempty task IDs. Input row order breaks equal-priority ties.
- RM compares periods; DM compares **relative** deadlines. Absolute job
  deadlines belong to runtime checking, not DM priority assignment.

Empty lists, more than sixteen tasks, duplicate IDs, unknown policies, nonzero
offsets and deadlines exceeding periods are explicitly unsupported by these
models. Supporting `D > T` requires a separate active-job collection because jobs
of a task can overlap. These examples do not calculate a general feasibility
interval or implement multiprocessor partitioning.

The platform's 128-record collection storage bound is not a claim that every
128-task calculation or scenario can run. Callback work, iteration bounds,
scenario length and evidence size are all checked separately.

## Import without replacing existing work

The complete reference workspace is:

`examples/scheduling/collection-fixed-priority.workspace.json`

Use **Interface & behavior → Document → Import reusable components** to merge
its definitions into the current workspace. Then open **Home → Collection RM/DM
scheduling**. The workspace includes owned task/runtime data, the State
experiment, and separate initializer, tick and analytical calculation definitions.

**Open workspace JSON** is also available when deliberately replacing the
current editable document with a previously exported workspace. Export current
work first when choosing that operation.

Pure bundles can be imported into a new calculation through **Component
library → Reuse & sharing → Import bundle**:

- `examples/scheduling/initialize-collection.bundle.json`
- `examples/scheduling/tick-collection.bundle.json`
- `examples/analysis/collection-response-time.bundle.json`

They are also offered as built-in component-library entries. Loading an example
is explicit and does not install it into the shared catalog.

## Run the reference State experiment

Open **Implement → State**, then **Verify → Scenario**. The included baseline
has one `initialize` command followed by twelve `tick` commands.

The State owner has six slots:

| Slot | Meaning |
| --- | --- |
| `tasks` | Ordered input task collection |
| `runtimeTasks` | Task parameters, current jobs and next-release counters |
| `policy` | Exactly `RM` or `DM` |
| `now` | Discrete model time |
| `deadlineMiss` | Latched first-miss flag |
| `initialized` | Successful initialization guard |

Initialization reads the owned `tasks` and `policy` slots. Its command has no
caller inputs. It validates the complete list, assigns stable task order and
creates the first job of every task. A second initialization is denied.

Each tick selects a ready task, executes at most one unit, checks deadlines
after execution, then installs any due releases. The first deadline miss commits
the unfinished job as evidence and blocks replacement releases. Subsequent ticks
are denied and leave model time and state unchanged. A completed job at its
deadline is on time. Idle ticks advance time normally.

The baseline tasks A(C=1,D=T=4) and B(C=3,D=T=6) have this expected final state:

| Value | At time 12 |
| --- | --- |
| `now` | 12 |
| A's job | number 4, release 12, deadline 16, remaining 1, next release 16 |
| B's job | number 3, release 12, deadline 18, remaining 3, next release 18 |
| `deadlineMiss` | false |
| Revision / receipts / effects | 13 / 13 / 0 |

There are thirteen accepted commands because initialization counts separately.
The two new jobs at time twelve have not executed inside `[0,12)`.

## Add a third task through the UI

In **Instances & initial overrides**, edit **Initial cpu.tasks**. The provided
scenario already enables this override. Click **Add record to Initial cpu.tasks**
and enter C: `taskId=C`, `offset=0`, `wcet=1`, `deadline=12`, `period=12`.
The Data fixture is a separate reference list; the State scenario uses this
explicit owned-state override as its workload.

Update the independent expectation for `cpu.tasks` with the same task. In
`cpu.runtimeTasks`, add the following expected record:

| Field | Expected C record after twelve ticks |
| --- | --- |
| taskId | C |
| offset | 0 |
| wcet | 1 |
| deadline | 12 |
| period | 12 |
| order | 3 |
| jobNumber | 2 |
| releaseTime | 12 |
| absoluteDeadline | 24 |
| remainingTime | 1 |
| nextRelease | 24 |

A and B's final records and the command counts stay as in the baseline. C
executes during `[5,6)`, using previously idle time. The new C job released at
twelve is ready for the next tick. The unchanged graph and machine hash, paired
with a changed scenario hash, show that only experiment data changed.

## Compare RM and DM

Change the scenario's `policy` override and its expected final `policy` to `DM`.
When `D=T`, RM and DM have the same priorities. To see a difference, the supplied
relative-deadline examples use:

| Task | C | D | T |
| --- | --- | --- | --- |
| A | 3 | 6 | 10 |
| B | 2 | 4 | 20 |

RM runs A first and B misses its deadline at four. DM runs B first; B completes
at two and A completes at five, meeting both deadlines. Both scenarios use the
same immutable machine and change only task/policy overrides. Separate portable
State examples are provided under `examples/scheduling/`.

## Analyse a collection without CPU ticks

The collection response-time component takes `tasks` and `policy`. It validates
the whole input, then applies this recurrence to each task:

`Rnext = Ci + sum(ceil(R / Tj) * Cj)` over strictly higher-priority tasks.

The outer collection traversal and each response-time iteration are bounded at
sixteen. Every per-task result includes its task ID, order, parameters,
priority key, response-time bound, iteration count, status and completion flag.
Results retain input order.

Overall outputs distinguish:

- `schedulable`: all task response-time checks completed within their deadlines.
- `unschedulable`: at least one task has a proven deadline failure.
- `inconclusive`: no failure was proved, but at least one recurrence exhausted
  its iteration allowance.
- `unsupported`: the input is outside the declared scope; public results are
  empty and no analytical claim is made.

`analysisComplete` describes the overall conclusion. A proven failure can settle
the overall verdict even while another task remains inconclusive;
`allTasksComplete` reports whether every individual task analysis finished.
A recurrence stopped after crossing a deadline reports its last bound, not a
claim that this is its exact eventual response time.

## Inspect the collection timeline

In **State Evidence → Execution timeline**, review the mapping and draw:

| Mapping | Value |
| --- | --- |
| Clock | `now` |
| Execution source | Exact **Execute one selected runtime unit** component |
| Activity output | `executed` |
| Item input | `item` |
| Identity | `taskId`, `jobNumber` |
| Resource lanes | State instance |
| Release / deadline | `releaseTime` / `absoluteDeadline` |
| Owned marker collection | `runtimeTasks` |
| Flag marker | `deadlineMiss` |

The execution leaf is outside structural folds and is invoked once per tick.
Structural folds retain summaries; the actual leaf's explicit activity flag
remains visible. Markers can read exact-typed record collections in owned state,
including jobs released at the final recorded time. Initialization, denial and
receipt replay do not create execution bars. The chart and SVG export remain
presentation-only.

## Execution profiles and retained evidence

Select **Collection processing** under the calculation canvas inspector's
**Execution limits** or the State canvas's **Execution limits** button.
The examples opt in explicitly.

| Bound | Standard pure | Collection pure | Standard State | Collection State |
| --- | ---: | ---: | ---: | ---: |
| Primitive operations | 256 | 131,072 | 4,096 | 1,048,576 |
| Component calls | 256 | 32,768 | 4,096 | 262,144 |
| Result bytes | 1 MiB | 8 MiB | 2 MiB | 16 MiB |

Pure depth remains eight; an iteration still permits at most 64 callback steps.
Worst-case declared work, actual work, cancellation, data sizes and evidence
sizes all remain checked. A nested component cannot enlarge its caller's
profile. Externally supplied shared budgets remain protective. Configuration
experiments retain their 24 MiB aggregate report cap.

Collection profiles omit individual primitive events while retaining calls and
iteration summaries; omitted work still counts. **Iteration evidence → Summary
only** additionally omits that loop's inner events, retaining its result and
completion count. This reduces evidence size without changing numerical work.
New profile/summary evidence uses engine 0.7.0. Older calculations and State
examples retain their prior versions and canonical results.

Large immutable collection runs stay in server History. Editable browser drafts
and portable workspaces retain their run ID instead of copying megabytes of
evidence into the document. Reloading fetches the same saved run. A workspace
imported into a different studio retains its model/scenario; its old run ID is
local to the original studio, so reproduce the experiment there or run it again
in the new studio.
