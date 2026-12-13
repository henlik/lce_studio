# Arithmetic, bounded calculations and execution timelines

Calculations can now multiply and divide integers, repeat a pinned calculation
step, and fold a bounded ordered record collection. State Evidence can draw a
configurable execution timeline from an already recorded run. These features
are general modelling tools: no scheduler, patient-routing policy or machine
allocation rule is embedded in the calculation engine.

## Arithmetic on the calculation canvas

In **Implement → Inputs & calculations → Calculations**, search the component
library for **Multiply**, **Integer divide** or **Ceiling divide**. Bind integer `left`
and `right` inputs; each primitive returns integer `result`. Adding these
operators enables the extended calculation format automatically.

- Multiply rejects a result outside the exact browser integer range
  `[-9007199254740991, 9007199254740991]`, checking before multiplication.
- Divide returns the signed integer quotient truncated toward zero:
  `7 / 3 = 2` and `-7 / 3 = -2`.
- Ceiling divide returns the mathematical ceiling of the signed quotient:
  `7 / 3 = 3` and `-7 / 3 = -2`. It uses integer arithmetic throughout.
- Both division operators reject a zero divisor. There is no implicit rounding
  to floating point and no fallback answer after an arithmetic error.

Existing scalar definitions and their exact package digests remain compatible.
The original schema-2 primitive catalog is unchanged; these arithmetic operators
belong to schema 3.

## Repeat until done

Build and publish a pure **step** component with:

- input `value`, the accumulator;
- any additional fixed context inputs;
- exactly two outputs: `value` of the same exact type as its input, and
  `done:boolean`.

Place that component on a calculation canvas. Select its node and choose
**Execution mode → Repeat until done**, then set **Maximum iterations** to a
whole number from 1 through 64. Bind the initial value and the context inputs.
The context stays fixed while the returned value becomes the next step's input.
The step runs at least once and stops when its `done` output becomes true.

The node exposes:

| Output | Meaning |
| --- | --- |
| `result` | Last accumulator value |
| `completed` | The step returned `done=true` within the bound |
| `iterations` | Number of step invocations actually performed |

When the limit is reached without `done`, `completed=false` and `result` is
partial. A caller must check completion before treating that value as a final
answer. Completion means the step's stopping condition was satisfied; the
application's separate verdict still determines success, failure or a proof.

## Fold collection

Build a step with input `value`, input `item` of an exact record type, any fixed
context inputs, and exactly one output `value` of the accumulator's exact type.
The name `values` is reserved for the collection supplied to the fold node.

Select **Execution mode → Fold collection** on an occurrence of that step.
The node receives `value`, an ordered `values` collection of the `item` type,
and fixed context. It passes each record to the step once, carrying the returned
accumulator forward. Outputs are again `result`, `completed` and `iterations`.
An empty collection completes with the initial value and zero invocations.
A collection longer than the bound yields a partial result and `completed=false`.

For example, a clinic can fold a collection of available doctors into a selected
candidate; a manufacturing model can fold order lines into a material total.
The step only calculates values. State and Workflow retain responsibility for
committing changes and coordinating effects.

Iteration descriptors are stored on the pinned component node:

```json
"iteration": { "mode": "until", "maxIterations": 16 }
```

`mode` is `until` or `fold`; omission means `until`. Iteration is bounded within
the existing acyclic component graph. The engine validates worst-case expanded
work, depth and type identities, including every possible step invocation.
Standard limits of 256 primitive operations, 256 component invocations and eight
nested levels still apply, so a 64-iteration bound is not a promise that every
step of arbitrary size will fit. State and Workflow work reservations include
the bound. Evidence records each actual invocation at an `iterationN` path and
an iteration summary containing the last result and completion status.

## Separate analytical scheduling examples

The component library offers two portable, inspectable examples, also available
under `examples/analysis/` and `GET /api/components/analysis-examples`:

- **Two-task RM / DM response time analysis** iterates
  `Rnext = lowC + ceil(R / highT) × highC` until a fixed point, a deadline
  crossing, or its 16-step limit.
- **Two-task EDF implicit-deadline analysis** compares
  `C1×T2 + C2×T1 ≤ T1×T2` exactly, without floating-point utilization rounding.

Their scalar inputs are `c1,d1,t1,o1,c2,d2,t2,o2`; the fixed-priority example
also takes `algorithm`, exactly `RM` or `DM`. They model two independent,
fully preemptive periodic tasks on one processor with zero overhead and zero
offsets. C, D and T are positive integers no greater than 1,000,000. RM/DM
supports constrained deadlines `D≤T`; the EDF example requires `D=T`.
These are explicit bounds of these examples, not general feasibility-interval
support for arbitrary task sets, offsets, deadlines or processor counts.

Results distinguish `schedulable`, `unschedulable`, `unsupported` and, for
bounded response-time iteration, `inconclusive`. Exhausting the iteration budget
does not prove a deadline failure. Unsupported inputs are classified before
their original values reach division or multiplication; eager calculations use
safe placeholders whose values are not advertised as analytical answers.

For A(C=1,D=T=4) and B(C=3,D=T=6), B's response bounds are `3 → 4 → 4`,
so RM succeeds. Increasing A's C to 2 gives `3 → 5 → 7`, crossing B's
deadline of 6. The EDF example accepts this same full-utilization task set.

Add the examples from **Component library**, or import a portable bundle into a
new calculation and run its independent definition tests. Adding or importing
an example is explicit; upgrading the studio does not replace an authored model
or install example versions into the shared catalog automatically.

## Draw a timeline from State Evidence

Open a saved State run under **Verify → Evidence** and find **Execution
timeline → Timeline mapping**. Review the suggested fields, configure the
mapping, and click **Draw timeline**:

| Mapping | Scheduler example |
| --- | --- |
| Clock state value | `now` |
| Execution source | Exact published **Execute job unit** component, all occurrences |
| Activity output | `executed` |
| Item input | `job` |
| Item identity fields | `taskId` and `jobNumber` |
| Resource lanes | State instance |
| Release field | `releaseTime` |
| Deadline field | `absoluteDeadline` |
| Item marker slots | `jobA` and `jobB` |
| Flag marker | `deadlineMiss` |

The mapping can instead name patients, orders, machines or deliveries. It is
presentation configuration and does not change the saved run, its hashes, the
model, or its expectations. Viewers and locked models can inspect and export it.

Only complete mapped calls whose activity flag is true become activity bars in
accepted, advancing State transitions. Eagerly evaluated but inactive calls do
not become work. Idle is shown only when every complete mapped call on the lane
reports false. Missing or ambiguous evidence produces a notice and an
unclassified gap, rather than invented idle time. Denials, receipt replays and
nonadvancing transitions do not add execution intervals.

Separate spans preserve preemption; resource lanes can come from a State
instance or a scalar execution input. Optional release/deadline fields and a
Boolean state flag add markers. Reading exact-typed item records from owned
state also makes a release at the final recorded time visible even when the new
job has not executed. Click a bar or marker to select its existing transition
trace. **Export SVG** downloads a standalone chart with its run identity and
mapping metadata.

For the twelve-unit RM example, the recorded CPU intervals should be A1 0–1,
B1 1–4, A2 4–5, idle 5–6, B2 6–8, A3 8–9, B2 9–10 and idle 10–12.
The chart visualizes the finite evidence; analytical schedulability remains the
separate calculation above.

For variable task counts, see [collection-based RM/DM scheduling](COLLECTION_SCHEDULING.md).
Those models use an explicit collection-processing profile with larger checked
work/evidence budgets, per-task analytical results and owned collection markers.
