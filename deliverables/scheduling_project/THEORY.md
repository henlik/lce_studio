# Scheduling model and justification

These notes explain the independent Python implementation. They paraphrase the supplied *Real-Time Operating Systems* course, Goossens et al., 2026–27 printing (cover dated 11 May 2026), and the INFO-F-404 project brief. Page references give **printed page / one-based PDF viewer page** so they can be located in `1.pdf`. The mathematical results are distinguished from implementation choices below.

## 1. Model and assumptions

A periodic task is `(O, C, D, T)`: offset, worst-case execution time, relative deadline and period. Job `k ≥ 1` is released at

```text
r(k) = O + (k − 1) T
d(k) = r(k) + D
```

It needs C units of service by its absolute deadline d(k). A task is a recurring description; a job is one occurrence. See §2.5.1, Definition 7 and §§2.5.3–2.5.4, printed 13–15 / PDF 25–27.

The implementation assumes discrete integer time, independent jobs, a safe supplied WCET, hard deadlines, fully preemptive execution, work conservation and zero dispatch/preemption/context-switch cost. Identical cores execute one unit per unit of time. Jobs do not migrate and a single job never runs on two cores. This excludes I/O waits, locks, precedence constraints and heterogeneous processor speeds. See §2.5.9, printed 18 / PDF 30; §2.6.1, printed 21–22 / PDF 33–34; §§6.2.1–6.2.3, printed 51–54 / PDF 63–66.

O and C may be zero; D and T must be positive. Zero-C jobs need no CPU service (compare course System 109, printed 112 / PDF 124). The simulation consumes the supplied WCET; it does not estimate machine execution time.

Implicit deadlines mean D=T for every task. Constrained means D≤T; in the table below “constrained” selects the remaining case with some D<T. “Arbitrary” selects the remaining case with some D>T. These disjoint implementation branches do not change the mathematically nested categories. Unequal offsets mean asynchronous. If every offset equals the same o, shift the origin by o and apply a synchronous result, retaining o in the reported endpoint; the course itself defines synchronous using zero offsets. See §2.5.7, printed 16–17 / PDF 28–29.

## 2. Priority and partition choices

| Policy | Primary priority key | Meaning |
|---|---|---|
| RM | Task period T, smaller first | Fixed task priority. |
| DM | Task relative deadline D, smaller first | Fixed task priority. |
| EDF | Job absolute deadline d, smaller first | Fixed job priority. |

The original task row breaks equal primary keys, then job number breaks ties within a task. This is a deterministic engineering convention; the course requires permanent FTP tie resolution but does not prescribe original row order. Within a task, older unfinished jobs remain eligible ahead of newer siblings. Keeping **multiple active jobs per task** is essential when D>T. See RM §3.3, printed 24 / PDF 36; DM §3.4, printed 30–31 / PDF 42–43; EDF Definition 12, printed 19 / PDF 31; arbitrary deadlines §3.5, printed 31–32 / PDF 43–44.

For m>1, sort tasks by exact utilization C/T in increasing (IU) or decreasing (DU) order, preserving input order for equal values. Permanently place each task using:

- **FF:** first fitting core in core-ID order.
- **NF:** current core if it fits; otherwise move forward, never revisiting earlier cores.
- **BF:** fitting core with the greatest current utilization.
- **WF:** fitting core with the smallest current utilization.

Equal BF/WF loads choose the smaller core ID. Every placement must leave utilization ≤1. A requested core count larger than the task count need not materialize unused cores. For m=1, bypass greedy packing and analyze the given uniprocessor system directly.

Course §7.1 illustrates conservative implicit RM packing against the sufficient capacity ln 2. The project brief instead specifies rejection when processor utilization exceeds 1. This implementation follows the brief's capacity **1** for all heuristics and checks each resulting core using its actual scheduling policy. Packing success is not an RM/DM certificate; heuristic failure is not proof that every conceivable partition fails. See §§7.1–7.1.1, printed 57 / PDF 69, and project §§3.5, 4.2.

## 3. Analysis before simulation

Each used core is an independent uniprocessor problem. Its utilization is

```text
U = Σ C_i / T_i
```

Fractions and ceiling divisions use exact arithmetic. Tests separate **positive proof**, **negative proof**, **unknown**, and **operationally incomplete**.

- U>1 proves infeasibility (Lemma 14, printed 20 / PDF 32).
- C_i>D_i proves infeasibility: a single unit-speed processor cannot supply C_i service in the D_i available units.
- All-zero demand is directly feasible.
- For implicit EDF, U≤1 is an exact positive certificate (Theorem 53 / Corollary 54, printed 42–43 / PDF 54–55).
- U≤1 alone does not certify RM/DM, constrained EDF or arbitrary EDF.

### Fixed-priority response-time analysis

In actual scheduler priority order, compute for each task i:

```text
R_i(0)   = C_i
R_i(q+1) = C_i + Σ_(j higher priority than i) ceil(R_i(q) / T_j) C_j
```

A fixed point ≤D_i is positive. For a synchronous constrained task set, exceeding D_i proves failure; all-task success proves feasibility. This is the exact scope of Theorem 29, equations (3.1)–(3.2), printed 28–29 / PDF 40–41.

For unequal-offset constrained tasks, the synchronous critical-instant envelope gives a **sufficient positive** certificate (Lemma 25, printed 25–26 / PDF 37–38). Failure of that envelope does not prove the actual offset system fails; continue to the applicable interval. A first-job recurrence is not a general exact test for arbitrary deadlines (§3.5, printed 31–32 / PDF 43–44).

Reaching an iteration limit is neither convergence nor a mathematical failure. The RM Liu–Layland bound `n(2^(1/n)−1)` is another sufficient positive test in its stated implicit scope; exceeding it is inconclusive (Theorem 33 / Corollary 34, printed 30 / PDF 42). The exact recurrence is generally more useful here.

### Derived sufficient EDF shortcut

One optional positive envelope strengthens each deadline to `D'_i=min(D_i,T_i)`, removes offsets, and runs constrained DM response-time analysis. If this succeeds:

1. Theorem 29 supplies a feasible DM schedule of the strengthened synchronous task set.
2. EDF can schedule that feasible job set by Theorem 52 (printed 41–42 / PDF 53–54).
3. Theorem 55 extends synchronous EDF feasibility to the other offset phasings (printed 43 / PDF 55).
4. Relaxing D' back to the original D cannot remove feasibility.

This chain is a **derived sufficient certificate**, not an identity between DM and EDF analysis. A failed or exhausted DM envelope must never become a negative EDF verdict.

## 4. Feasibility intervals

Compute every quantity from the tasks on the **individual core**. Zero-work tasks may first be removed from the scheduling analysis because they neither consume CPU nor miss deadlines; the implementation uses this safe reduction for task classification and interval calculation. Let H be the remaining tasks' least common multiple of periods (the course writes P), Omax their greatest offset and Dmax their greatest relative deadline. A period on another core must not lengthen this core's interval. “Smallest” below means the minimum of the applicable, successfully computed course candidates; it does not claim a globally minimal input-specific horizon.

The synchronous first global busy endpoint B is the least fixed point of

```text
b(0)   = Σ C_i
b(q+1) = Σ ceil(b(q) / T_i) C_i
```

Use an actual fixed point, not a selected number of iterations. Test U>1 and zero demand before this computation. Theorems 39–40 justify the synchronous FTP busy bound, printed 32–33 / PDF 44–45; EDF uses Theorems 57–58 / Corollary 59, printed 44 / PDF 56.

For constrained asynchronous FTP, index tasks by **actual decreasing scheduler priority** and calculate:

```text
S_1 = O_1
S_i = O_i + ceil(max(S_(i−1) − O_i, 0) / T_i) T_i
```

The candidate endpoint is S_n+H (Theorem 45 / Corollary 46, printed 35–36 / PDF 47–48), alongside Omax+2H (Theorem 44, printed 35 / PDF 47). This order is neither utilization order nor automatically input order.

| Local class | RM / DM | EDF |
|---|---|---|
| Synchronous implicit | Prefer exact response-time analysis; applicable simulation endpoint `min(Dmax,B)`. | Exact U≤1 certificate. |
| Synchronous constrained | Exact response-time analysis; applicable fallback `min(Dmax,B)`. | Positive certificate if available; otherwise B. |
| Synchronous arbitrary | B. | Positive certificate if available; otherwise B. |
| Asynchronous implicit | Positive critical-instant certificate, otherwise `min(S_n+H,Omax+2H)`. | Exact U≤1 certificate. |
| Asynchronous constrained | Positive critical-instant certificate, otherwise `min(S_n+H,Omax+2H)`. | Positive certificate if available, otherwise Omax+2H after U≤1. |
| Asynchronous arbitrary | No general justified FTP interval in the supplied course; explicit unsupported result if direct analysis cannot decide it. | Positive certificate if available, otherwise Omax+2H after U≤1. |

FTP's Dmax bound is Corollary 32, printed 29 / PDF 41; it must not be transferred to EDF. A shared nonzero synchronous offset o translates a synchronous endpoint by +o. Incomplete B computation cannot invalidate an independent applicable Dmax bound.

For EDF asynchronous arbitrary tasks, Theorem 61 uses both no miss and equality of normalized configurations at Omax+H and Omax+2H (printed 45 / PDF 57). Corollary 63 permits the simpler Omax+2H bound **under U≤1** (printed 46 / PDF 58). Omitting that premise is unsafe; System 62 illustrates the problem. Simulate from the true beginning, not an empty state at Omax, because earlier jobs can carry in.

RM/DM can execute asynchronous arbitrary tasks as a scheduling policy, but execution alone does not supply the missing lifetime certification theorem. Exit 2 describes that unsupported proof scope, not a claim that such task sets are inherently infeasible.

## 5. Simulation and boundary semantics

The course presents a constant-step simulator (§§16.1–16.3, Algorithm 8, printed 117–119 / PDF 129–131). The independent engine uses **event-driven jumps** between the next release, completion, active-job deadline or certified core endpoint. All event times remain integers. Between these boundaries the ready set and selected priority cannot change, so the chosen job receives exactly the same service as repeated unit ticks. Adjacent execution is merged into segments for compact evidence.

At a boundary t, service over the preceding half-open span `[previous,t)` is committed first. A job completed at t=d is on time. Audit deadlines using post-service remaining work, then process releases at t if the run has not stopped. A positive unfinished amount at its deadline is a miss. Audit the final endpoint too; do not accidentally omit a miss occurring exactly there.

Each job has its own task ID, job number, release, deadline and remaining work. New releases never overwrite unfinished jobs. EDF compares absolute deadlines. RM/DM choose the highest-priority ready task and FIFO within it.

All active cores share one global clock. Each executes its assigned selection over the same elapsed span. The first real deadline miss anywhere stops the entire simulation; simultaneous witnesses use deterministic ordering. A core whose certified endpoint has been reached is frozen, while other cores finish their own intervals. Jobs beyond a completed core's proof interval must not create spurious later misses.

The visualization draws half-open spans `[start,end)`, with separate release and miss markers. Course diagrams sometimes label the occupied discrete slots inclusively: occupied units 3 and 4 correspond to our span `[3,5)`. This changes notation, not execution.

## 6. Results, termination and limitations

Every used core needs a sound certificate for overall exit 0. A single negative analytical certificate gives exit 3; a real simulated miss gives exit 4. Greedy placement failure gives exit 1; unavailable theorem scope gives exit 2. Finite diagnostics give no positive lifetime verdict, even if every displayed job meets its deadline.

Integers and rational comparisons have no floating-point rounding threshold. There are no SDL STUDIO fixed task-count/job-count restrictions. However, huge hyperperiods, large traces and slow fixed-point convergence can require substantial work. Explicit event and iteration limits guarantee an operational stop; exhaustion is reported as **incomplete**, exit 5, rather than inventing schedulability, infeasibility or unsupported mathematics. The normal assignment meanings remain 0–4.

## 7. Small examples to explain by hand

### Implicit RM and EDF

For `(0,1,4,4)` and `(0,3,6,6)`, U=3/4. RM's lower task response iterates `3→4→4`, so both deadlines hold. H=12 and B=4. A 12-unit diagnostic shows a useful repeating picture, but the response-time certificate is why the normal program may finish without simulation.

Increasing the first task's C to 2 makes U=1. RM's lower response iterates `3→5→7`, exceeding deadline 6; this proves RM failure in this synchronous implicit case. EDF still has its exact implicit U≤1 certificate. This separates policy feasibility from utilization alone.

### RM and DM differ

For `(0,3,6,10)` and `(0,2,4,20)`, RM runs the first task first, causing the second to miss deadline 4. DM executes the second during `[0,2)`, then the first during `[2,5)`, meeting both deadlines. Period and relative deadline answer different questions.

### Sufficient versus exact

Course System 108 (§15.1, printed 111 / PDF 123) has rows `0;1;5;5`, `0;2;8;8`, `0;1;10;10`, `0;5;20;20`. Its U=4/5 exceeds the four-task Liu–Layland sufficient bound (about 0.7568), so that bound is inconclusive. Exact RM response times are 1, 3, 4 and 14; every deadline holds. The last recurrence is `5→9→12→14→14`.

### Priority order matters for S_n

Course System 47 uses an explicitly imposed task order. Its printed endpoint 244 must not be copied as an RM result: actual RM period order changes S_n and yields endpoint 256 (H=240, S_n=16). This illustrates why theorem symbols must be evaluated for the policy actually being tested (printed 36 / PDF 48).

## Source map for the report

| Report topic | Course location, printed / PDF pages |
|---|---|
| Task/job model and categories | §§2.5.1–2.5.9, 13–18 / 25–30 |
| Necessary, sufficient and exact tests | §2.5.12, 19–20 / 31–32 |
| FTP critical instant, RTA and intervals | §§3.3–3.6, 24–36 / 36–48 |
| EDF optimality and feasibility | §§4.1–4.2, 41–46 / 53–58 |
| Partitioning assumptions and heuristics | §§6.2–7.1.1, 51–57 / 63–69 |
| Additional model examples | §§15.1–15.5, 111–114 / 123–126 |
| Constant-step simulator to compare against | §§16.1–16.3, 117–119 / 129–131 |

The independent report should state which results are implemented, show representative measured results from the delivered notebook/evidence, and justify the event-driven and resource-limit design choices. These notes are source material for that report; they are not a completed PDF submission.
