# Build the scheduling project yourself in SDL STUDIO

Follow this guide one exercise at a time. Each exercise gives you:

1. **Where to go** — the screen to open.
2. **What to do** — the buttons to click and values to enter.
3. **What you should see** — the expected result.
4. **Stop here** — the checkpoint to finish before continuing.

If you are continuing our current exercise after installing the four contracts,
resume at [§5.2: the practice fixture](#52-build-a-small-practice-fixture).
Keep your installed contracts and saved work; completed checkpoints stay done.

Keep the [component blueprints](SCHEDULING_PROJECT_COMPONENT_BLUEPRINTS.md)
open in a second document tab. You will use their port and wiring tables while
building your own calculations. The
[experiment walkthrough](SCHEDULING_PROJECT_ENGINEERING_WALKTHROUGH.md)
contains the supplied task files and independent results for comparison.

You will create your own scheduling graphs. The studio provides the editor,
primitive operations, exact Data types and experiment runner. Reading or
opening a supplied model is allowed; your authoring checkpoint is complete
when the experiment actually uses the models you built.

Course references refer to your **1.pdf**, *Real-Time Operating Systems*,
2026–27 printing. The relevant printed page numbers are 12 below the PDF
viewer's numbers: printed page 13 is PDF page 25. Read the short course passage
listed with each exercise, then return to the instructions.

## Contents

- [1. Decide what you will count as your own finished project](#1-decide-what-you-will-count-as-your-own-finished-project)
- [2. Read the course with a design question](#2-read-the-course-with-a-design-question)
- [3. Set up your own work and keep the windows understandable](#3-set-up-your-own-work-and-keep-the-windows-understandable)
- [4. Phase A — plan the entire project before building internals](#4-phase-a--plan-the-entire-project-before-building-internals)
- [5. Phase B — understand and establish the exact records](#5-phase-b--understand-and-establish-the-exact-records)
- [6. The calculation recipe you will reuse](#6-the-calculation-recipe-you-will-reuse)
- [7. Phase C — arithmetic, guarded operations and collection mechanics](#7-phase-c--arithmetic-guarded-operations-and-collection-mechanics)
- [8. Phase D — validate and classify](#8-phase-d--validate-and-classify)
- [9. Phase E — compare Jobs and select ready work](#9-phase-e--compare-jobs-and-select-ready-work)
- [10. Phase F — order Tasks and partition them](#10-phase-f--order-tasks-and-partition-them)
- [11. Phase G — decide what analysis can prove](#11-phase-g--decide-what-analysis-can-prove)
- [12. Phase H — justify and calculate the feasibility endpoint](#12-phase-h--justify-and-calculate-the-feasibility-endpoint)
- [13. Phase I — build the Job lifecycle](#13-phase-i--build-the-job-lifecycle)
- [14. Phase J — assemble initialization and one complete tick](#14-phase-j--assemble-initialization-and-one-complete-tick)
- [15. Phase K — create your own State owner](#15-phase-k--create-your-own-state-owner)
- [16. Phase L — integrate your models into one executable experiment](#16-phase-l--integrate-your-models-into-one-executable-experiment)
- [17. Phase M — run your experiments with little repeated entry](#17-phase-m--run-your-experiments-with-little-repeated-entry)
- [18. Course exercises to explain rather than merely reproduce](#18-course-exercises-to-explain-rather-than-merely-reproduce)
- [19. Draw and inspect the actual execution](#19-draw-and-inspect-the-actual-execution)
- [20. Final project gate and handoff](#20-final-project-gate-and-handoff)

## 1. Decide what you will count as your own finished project

**Where to go:** Keep this guide open. No studio action is needed yet.

**What to do:**

1. Read the following completion list.
2. Keep a copy of the list in your learning notes.
3. Leave an item unchecked until you have built and tested it.

| Finished item | What you must have |
| --- | --- |
| Responsibility design | A connected process drawing with named decision routes |
| Data | The correct Task, Job, Request, Core, Analysis, Interval and result types |
| Calculations | Your validation, selection, partitioning, analysis, interval and execution graphs |
| State owner | Your seven owned slots and two commands calling your own handlers |
| Executable experiment | A plan pinned to your preparation roots and State owner |
| Evidence | Independent tests, saved dataset results and charts for actual simulation |
| Explanation | Your own account of the assumptions and course results used |

You can temporarily keep an unbuilt reference stage in the experiment while
testing the stage you just finished. Record that it is still a reference.
The final checkpoint requires your four preparation roots and both execution
handlers, including the scheduling helpers that they call.

**What you should see:** You have a short completion list. You have not
started a test or changed a model.

**Stop here:** You can distinguish “I opened a reference model” from
“I built a model and my saved experiment used it.”

### 1.1 Your learning log

Use one row per phase. You do not need a separate row for every dataset:
the saved experiment suite will keep those results.

| Phase | My saved file | My test result | Reference dependencies still present |
| --- | --- | --- | --- |
| Planning | | | |
| Data | | | |
| Arithmetic and validation | | | |
| Selection | | | |
| Partitioning | | | |
| Analysis and intervals | | | |
| Initialization and tick | | | |
| State owner | | | |
| Complete experiment | | | |

After a phase:

1. Export the file named in that exercise.
2. Write its filename in this table.
3. Record whether its tests passed.
4. Note any scheduling helper you are still borrowing.

### 1.2 Build order

Follow the sections in this order:

1. **Sections 3–4:** create and connect your responsibility design.
2. **Section 5:** install the shared Data contracts once and validate sample rows.
3. **Section 6:** practise creating, testing and publishing one small calculation.
4. **Sections 7–14:** build the scheduling calculations, one dependency group at
   a time.
5. **Section 15:** assemble and test your State owner.
6. **Section 16:** connect your own models to the executable experiment.
7. **Sections 17–20:** run the campaign, inspect charts and export your project.

If you already completed a checkpoint, use its saved file. You do not need to
repeat its data entry.

### 1.3 Locate the exact components for each phase

When an exercise names a C-number:

1. Open the linked blueprint.
2. Read its **Inputs**, **Outputs** and node table.
3. Build any listed child component first.
4. Return to the parent and add **your published child** from the library.
5. Bind the parent outputs and run its tests.

| Exercise group | Blueprint to open first |
| --- | --- |
| Validation | [C001](SCHEDULING_PROJECT_COMPONENT_BLUEPRINTS.md#component-c001); public root [C008](SCHEDULING_PROJECT_COMPONENT_BLUEPRINTS.md#component-c008) |
| GCD, LCM and partitioning | [C009](SCHEDULING_PROJECT_COMPONENT_BLUEPRINTS.md#component-c009); public root [C026](SCHEDULING_PROJECT_COMPONENT_BLUEPRINTS.md#component-c026) |
| Core facts and analytical conversion | [C027](SCHEDULING_PROJECT_COMPONENT_BLUEPRINTS.md#component-c027) |
| Response-time analysis | [C036](SCHEDULING_PROJECT_COMPONENT_BLUEPRINTS.md#component-c036); full analysis [C044](SCHEDULING_PROJECT_COMPONENT_BLUEPRINTS.md#component-c044) |
| Proof decisions | [C045](SCHEDULING_PROJECT_COMPONENT_BLUEPRINTS.md#component-c045) |
| Busy period, Sn and intervals | [C048](SCHEDULING_PROJECT_COMPONENT_BLUEPRINTS.md#component-c048); public root [C057](SCHEDULING_PROJECT_COMPONENT_BLUEPRINTS.md#component-c057) |
| Final preparation result | [C058](SCHEDULING_PROJECT_COMPONENT_BLUEPRINTS.md#component-c058); public root [C064](SCHEDULING_PROJECT_COMPONENT_BLUEPRINTS.md#component-c064) |
| Execution validation | [C065](SCHEDULING_PROJECT_COMPONENT_BLUEPRINTS.md#component-c065) |
| Releases and initialization | [C076](SCHEDULING_PROJECT_COMPONENT_BLUEPRINTS.md#component-c076); public root [C085](SCHEDULING_PROJECT_COMPONENT_BLUEPRINTS.md#component-c085) |
| Job integrity and tick admission | [C086](SCHEDULING_PROJECT_COMPONENT_BLUEPRINTS.md#component-c086) |
| Selection and execution | [C093](SCHEDULING_PROJECT_COMPONENT_BLUEPRINTS.md#component-c093) |
| Miss selection and complete tick | [C099](SCHEDULING_PROJECT_COMPONENT_BLUEPRINTS.md#component-c099); public root [C101](SCHEDULING_PROJECT_COMPONENT_BLUEPRINTS.md#component-c101) |

The complete reference uses 101 reusable packages. You will not create 101
placeholder cards in the planning document. You will publish smaller tested
calculations and reuse them in larger ones. A calculation bundle can carry
its dependencies even when they were authored in separate workspaces.

## 2. Read the course with a design question

**Where to go:** Open your course PDF beside the guide.

**What to do now:**

1. Open printed pages 13–19, which are PDF pages 25–31.
2. Read Task/Job definitions, deadline classes and execution assumptions.
3. Write one sentence explaining a Task and one explaining a Job.
4. Read the short assumptions table below.
5. Return to the studio only after you understand the first two distinctions
   in §2.2.

For later phases, use this reading table. You do not have to read every passage
before creating your first component.

| Phase | Course reading | Printed / PDF pages | Question |
| --- | --- | --- | --- |
| Data | §§2.5.1,2.5.3–2.5.4; Definitions 5–7 | 13–15 / 25–27 | Which values belong to a Task, and which belong to a Job? |
| Model assumptions | §§2.5.6–2.5.12 | 16–20 / 28–32 | What do utilization, preemption and a deadline mean? |
| WCET | §2.6.1 | 21–22 / 33–34 | What does the input execution demand assume? |
| RM and response time | §3.3; Lemma 25; Theorem 29 | 24–29 / 36–41 | When is the response-time recurrence exact? |
| DM | §3.4; Theorem 35 | 30–31 / 42–43 | Why is its key the relative deadline? |
| Overlapping Jobs | §3.5; Theorems 39–40 | 31–33 / 43–45 | Why can a Task have more than one unfinished Job? |
| Offset FTP intervals | §3.6.1; Theorems 44–45; Corollary 46 | 35–36 / 47–48 | How do priority and offsets affect the endpoint? |
| EDF analysis | §§4.1.1–4.1.2; Theorems 52–55 | 41–43 / 53–55 | What do optimality and implicit utilization prove? |
| EDF intervals | Corollary 59; Theorem 61; Corollary 63 | 44–46 / 56–58 | Which bound applies, and what is its premise? |
| Cores and partitioning | §§6.2.1–6.2.3,7.1–7.1.1 | 51–54,57 / 63–66,69 | What stays on one core, and what does a packing heuristic guarantee? |

**What you should see:** The printed and PDF page numbers lead to the same
passage. For example, printed p.29 is PDF p.41.

**Stop here:** You can explain why period and deadline are separate values.

### 2.1 Assumptions you must put in the project description

Enter this short purpose statement when creating the design in §3:

> Model independent periodic tasks on identical unit-speed cores, with integer
> time, fully preemptive execution, zero switching cost and permanent
> partitioning. Stop on the first unfinished deadline.

The statement is a description to enter in your own component, not a quotation
from the course. Its assumptions have these consequences:

| Assumption | What you will implement | Course reference |
| --- | --- | --- |
| Discrete time | One tick represents [now,now+1) | §2.5.9, p.18 / PDF 30 |
| Independent work | No I/O waiting, locks, shared-resource blocking or precedence in this exercise | §2.5.9 |
| Fully preemptive with zero switching cost | Re-select at each boundary without adding an extra CPU unit | §§2.5.8–2.5.9 |
| Work-conserving on a core | Execute a ready assigned Job when one exists | Definition 26, p.26 / PDF 38 |
| Hard deadlines | Reject a schedule when a Job remains unfinished at its deadline | §2.5.9 |
| Safe WCET input | Give each Job C units of work; this model does not measure C | §2.6.1 |
| Identical cores | Each core supplies one unit of work per unit of model time | §6.2.2 |
| Permanent partitioning | Copy a Task's coreId to all its Jobs; no migration or stealing | §6.2.3 |
| Sequential Job execution | No Job runs on two cores at once; overlapping FTP Jobs stay FIFO | §3.5 and §6.2.1 |

Keep these project choices in a separate note:

- File rows generate IDs T1,T2,… and original order1,2,….
- Equal Task-priority keys use original row order; the next same-task tie uses
  smaller Job number.
- Revisions, exact type digests, receipts, checkpoints and chart colours are
  studio mechanisms.
- The reference's limits—16 Tasks, 64 unfinished Jobs and bounded arithmetic/
  evidence—are operational limits, not schedulability theorems.

If all offsets equal a nonzero value, you can shift the common origin when
using a synchronous theorem. Keep that origin in the interval metadata.
Different offsets must stay different.

### 2.2 Four distinctions to explain aloud

Before continuing, answer these without looking at a running simulation:

1. A **Task** is a recurring description; a **Job** is one release with its own
   remaining work and absolute deadline.
2. **T** determines release separation; **D** determines the completion limit.
   D>T is a valid case.
3. An observed miss rejects a schedule. A short successful trace needs an
   applicable theorem before it proves lifetime feasibility.
4. U≤1 is necessary for one core. It is exact for implicit EDF, and is not a
   general positive certificate for RM or arbitrary-deadline scheduling.

In the implementation, choose the most specific deadline branch:
all D=T is implicit; otherwise all D≤T is constrained; otherwise some D>T.
The course's mathematical deadline classes are nested (§2.5.7).

## 3. Set up your own work and keep the windows understandable

**Where to go:** Main left sidebar → **Engineering plane → Components →
Interface & behavior**.

**What to do:**

1. Sign in with your Engineer or Admin account.
2. If a component is open, click **← Home**.
3. Open **Document → Export workspace**. Save the downloaded file so you can
   return to your earlier work.
4. Click **New component**. The Home card **Plan responsibilities** opens the
   same creation dialog.
5. In **Create component**, enter:

| Field | Enter |
| --- | --- |
| Component name | My periodic scheduler |
| Purpose & expected outcome | Model independent periodic tasks on identical unit-speed cores, with integer time, fully preemptive execution, zero switching cost and permanent partitioning. Stop on the first unfinished deadline. |
| Starting task | Plan responsibilities |

6. Click **Create component**.
7. Click **Design**, then **Process flow**.

**What you should see:** An empty process canvas with tools including **Start**,
**Responsibility**, **Decision** and **End**. Your component is named
**My periodic scheduler**.

The creation dialog assigns a local identity. It has no Namespaced ID field.
You will set native calculation package IDs later in their own editor.

**Stop here:** You have your own empty planning component and your previous
workspace export. Continue to §4 to place its first flow element.

### 3.1 Recognize which controls are available

Check the toolbar before following a button instruction:

| If you see | You are in | Use it for |
| --- | --- | --- |
| Design / Implement / Verify | A component's contextual editor | Responsibility design and owned aspects |
| File / Structure / Behavior / Execution | A full native editor | Calculation/Data/State definitions and their export/install actions |
| Plan & models / Datasets & matrix / Runs & evidence | Project experiments | Model integration and saved campaigns |

This guide uses one main route for each task:

- Planning: **Interface & behavior**.
- Shared contracts and sample rows: the **full Data editor** (§5).
- New reusable calculations: the **full Calculation editor** (§6).
- Final owner: the **full State editor** (§15).
- Runs and charts: **Project experiments** (§§16–19).

If you cannot find **File** while viewing Data inside a component, return to
the full Data editor using §5.1. Its contextual toolbar intentionally shows
different commands. Do not change the model to make a missing File tab appear.

### 3.2 Save a recoverable phase at a time

**What to do:**

1. Create a folder called `my-scheduler` wherever you keep your project files.
2. Inside it, create these folders:

```text
02-contracts
03-math
04-validation
05-selection
06-partition
07-analysis-and-intervals
08-execution
evidence
```

3. Save your design exports in `my-scheduler`.
4. Save each calculation bundle in its phase folder.
5. Later save `09-owner.state.json` and `10-experiment-input-draft.json` beside
   those folders.

Export at these points:

| When you finish | Click | Save as |
| --- | --- | --- |
| A design phase | Document → Export workspace | 01-responsibility-design.workspace.json |
| A reusable calculation | File → Export bundle | Its own name, for example my-gcd-step.bundle.json |
| The owner | State File → Export state machine | 09-owner.state.json |
| Experiment setup | Project experiments → Export input draft | 10-experiment-input-draft.json |

**What you should see:** You can find your exported files without opening a
previously saved experiment.

**Stop here:** You know where to save the next download. This folder setup
does not change the studio or execute a scheduler.

### 3.3 Preserve compatibility without reusing the algorithms

You will install four exact schema contracts in §5. Their record identities
let your own components use the supplied dataset expectations.

**What to do:**

1. Keep the four downloaded contract files unchanged.
2. Give your native calculation packages personal IDs, for example
   `practice.sdl.scheduling.project.gcd-step`.
3. Keep a small map: blueprint C-number → your ID/version/exported file.
4. When adding a child, select the child you published under your own ID.

The contract schemas provide data structure. They do not contain RM, DM,
EDF or partitioning behavior. You will create that behavior yourself.

**What you should see:** Your calculation names and IDs distinguish your work
from a supplied reference, while its record ports use the required shared types.

## 4. Phase A — plan the entire project before building internals

**Where to go:** Open **My periodic scheduler → Design → Process flow**.

You are drawing responsibility order now. This picture does not execute the
algorithms. You will connect the executable models in §16.

### Place the Start and responsibility cards

1. Click **Start** in the canvas palette.
2. Click an empty area of the canvas.
3. Select the Start card. In its inspector, set **Step label** to `Start`.
4. Click **Set as entry** if the card is not already the entry.
5. Click **Responsibility**, then click another empty canvas area.
6. Select the new card. Enter `Read request` in **Step label** and
   **Responsibility name**.
7. Repeat steps 5–6 for the remaining names in this table:

| Responsibility name and Step label |
| --- |
| Validate |
| Partition |
| Analyse each core |
| Plan intervals |
| Simulate |
| Produce result |
| Show evidence |

8. Drag overlapping cards apart. Use **Fit** after placing more cards than
   fit in the visible area.

**What you should see:** Start and eight named responsibility cards.
Responsibility cards may say **unresolved**. That is expected before you
build their implementations.

### Place the decision and ending cards

1. Click **Decision**, then click the canvas.
2. Select it and enter `Input valid?` in **Step label**.
3. Repeat for `Placement complete?`, `Analysis result?` and
   `Simulation result?`.
4. Click **End**, place it, and set **Step label** to `Finished`.
5. Add two more End cards labelled `Invalid input` and `Incomplete`.

**What you should see:** Four decisions and three different endings. You have
not written conditions that the computer evaluates; the labels document the
planned routes.

### Connect the cards

Make the first connector as follows:

1. Click **↗ Connect** in the canvas palette.
2. In the inspector, set **From** to `Start` and **To** to `Read request`.
3. Set **Kind** to `sequence`.
4. Set **Condition / handoff label** to `start`.
5. Click **Add flow arrow**.

An arrow should appear from Start to Read request.

Repeat those five actions for each remaining row:

| From | To | Kind | Condition / handoff label |
| --- | --- | --- | --- |
| Read request | Validate | sequence | request ready |
| Validate | Input valid? | sequence | validation result |
| Input valid? | Partition | branch | valid and within bounds |
| Input valid? | Invalid input | branch | invalid input |
| Input valid? | Incomplete | branch | operational bound exceeded |
| Partition | Placement complete? | sequence | placement result |
| Placement complete? | Analyse each core | branch | every task assigned |
| Placement complete? | Produce result | branch | partition failed: code 1 |
| Placement complete? | Incomplete | branch | placement calculation incomplete |
| Analyse each core | Analysis result? | sequence | analysis and interval plan |
| Analysis result? | Produce result | branch | every core proved: code 0 |
| Analysis result? | Produce result | branch | negative proof: code 3 |
| Analysis result? | Produce result | branch | unsupported scope: code 2 |
| Analysis result? | Plan intervals | branch | supported simulation required |
| Analysis result? | Incomplete | branch | analysis or planning incomplete |
| Plan intervals | Simulate | sequence | justified endpoints ready |
| Simulate | Simulation result? | sequence | one tick completed |
| Simulation result? | Simulate | repeat | continue |
| Simulation result? | Produce result | branch | first miss: code 4 |
| Simulation result? | Produce result | branch | all intervals complete: code 0 |
| Simulation result? | Incomplete | branch | execution or evidence limit |
| Produce result | Show evidence | sequence | result ready |
| Show evidence | Finished | sequence | evidence saved |

The native per-core model later computes both analysis and interval planning.
The separate planning cards show responsibilities; they do not require you
to compute the same interval twice.

For one core, assignment is to core 1 and an overloaded core is an analytical
rejection, code 3. For multiple cores, failure of the requested packing
heuristic/order is code 1. You will implement that distinction later.

### Check and save your design

1. Click an arrow. Verify that its **From**, **To**, **Kind** and label match
   the row you intended.
2. Check at least one successful path, one rejection path and the repeat path.
3. Click **Check design** to inspect structural issues. Unimplemented
   responsibilities are still work to complete; the drawing is not executable
   scheduling evidence.
4. Open **Document → Export workspace**.
5. Save as `01-responsibility-design.workspace.json`.

**What you should see:** A connected design with a route directly from
analysis to the result and another route through simulation.

**Stop A:** Explain these two paths in your own words. Do not move on if your
only successful path forces a simulation after an analytical proof.

## 5. Phase B — understand and establish the exact records

Read course §§2.5.1 and2.5.3–2.5.4: printed pp.13–15 / PDF pp.25–27.

A **record** defines fields. An **entity** defines keys for rows of a record.
A **fixture** supplies sample rows. A **Data contract** contains those schemas.
Installing the contract once and embedding it in a new calculation are
different actions.

### 5.1 Establish the contracts

#### Download the four contracts — once

**Where to go:** Main sidebar → **Engineering → Simulation → Project
experiments → Plan & models**.

1. Scroll to **Exact data contracts**, below **Reusable models**.
2. Locate each contract in the following table.
3. Click its **Download data contract** button.
4. Save the four downloaded files in `my-scheduler/02-contracts`.

| Alias used in blueprints | Contract ID |
| --- | --- |
| P | sdl.scheduling.project |
| A | sdl.scheduling.project.preparation |
| T | sdl.scheduling.tasks |
| R | sdl.scheduling.analysis |

**What you should see:** Four JSON files. Each contains a `contract` object
and a `digest`. They describe data, not implemented scheduling algorithms.

If these files are already downloaded, use them and skip this download.

#### Install the four contracts — once

**Where to go:** Main sidebar → **Engineering → Design → Inspection lab**.

1. In the top **Engine** dropdown, choose `data`. If the dropdown is hidden,
   click **Show commands**.
2. Select any Data exercise in the left list.
3. Click **Open design in data**.
4. In the full Data editor, click **File**.
5. Click **Import data contract**.
6. Select the file whose contract ID is `sdl.scheduling.project`.
7. Check that the opened contract's ID is `sdl.scheduling.project` and its
   version is `1.0.0`.
8. Click **Install data contract**.
9. Repeat steps 5–8 for A, T and R from the table above.

**What you should see:** The contract is installed, and the **Installed
contracts** dropdown can list its exact version. If the command area is
folded, click **Show commands**. The File panel may itself scroll.

**Stop here:** All four contracts are installed. You will not reinstall them
for every new component.

If you already installed them successfully, skip straight to §5.2.

#### Embed a required contract — in each new calculation that needs it

Do this when you are creating a new calculation in §6. You are not entering
fixture rows here.

**Where to go:** A full **Calculation editor → File**.

1. Scroll **inside the File command panel**.
2. Expand **Structured data & contracts**.
3. Click **Enable structured data** if the button appears.
4. Under **Installed data contract**, select the required contract ID.
5. Click **Embed data contract**.
6. Repeat steps 4–5 for the other contracts used by that calculation's port,
   Make record node or literal.

**What you should see:** Each embedded contract appears below the picker,
with its ID, version and digest. Its record/collection choices become available
in the calculation's type picker.

If the dropdown is empty:

1. Click the circular **Refresh component workbench** control in the File area.
2. Open **Structured data & contracts** again.
3. Select and embed the installed contract.

A scalar-only calculation, such as your Add exercise in §6, needs no Data
contract. A reused helper carries its own exact type dependencies; a contract
already available through that dependency need not be embedded twice.

**Stop here:** You understand the timing:

| Action | Do it when |
| --- | --- |
| Install the four contracts in Data | Once for the studio |
| Embed needed contracts in a calculation | While creating that calculation |
| Enter rows in a fixture | When testing sample data in §5.2 |

#### If you are inside a component's embedded Data view

The **Implement → Data** view uses its component toolbar and hides the native
File import/install controls. For this guide, use the full editor route above.

That contextual component can own one Data facet. To attach a downloaded
contract there, use **Advanced JSON**, paste only the lock's raw `contract`
object, click **Validate & apply data JSON**, then return to **Inputs &
calculations → Attach owned data**. For a helper needing several different
contracts, continue with the full Calculation editor and its multi-contract
picker. Do not repeatedly replace the component's one Data facet.

#### Records and keys to inspect

Leave the installed contracts unchanged. You can inspect a record on the
**Structure** canvas without editing it.

| Record | Fields; unmarked fields are integer |
| --- | --- |
| Task | taskId:string; order; offset; wcet; deadline; period; rank; coreId |
| Job | taskId:string; taskOrder; jobNumber; coreId; releaseTime; absoluteDeadline; remainingTime; period; relativeDeadline |
| Core | coreId; loadUnits |
| Request | algorithm:string; coreCount; heuristic:string; sortOrder:string |
| Analysis | coreId; status:string; complete:boolean; taskOrder; responseTime; iterations; reason:string |
| Interval | supported:boolean; complete:boolean; requiresSimulation:boolean; coreId; start; end; origin; method:string; reason:string |
| PreparationResult | status:string; exitCode; complete:boolean; simulationRequired:boolean; reason:string |
| RunStatus | initialized:boolean; stopped:boolean; deadlineMiss:boolean; status:string; exitCode; simulationUsed:boolean; firstMissTime; missCoreId; missTaskId:string; missJobNumber; message:string |

The imported P contract already has:

| Entity | Primary key | Additional unique key |
| --- | --- | --- |
| Tasks | taskId | order |
| Jobs | taskId, jobNumber | None |
| Cores | coreId | None |
| Intervals | coreId | None |

For a separate schema-authoring practice copy, create the records/fields from
the table, then select an entity and open **Entity & keys**. Enter the primary
key fields separated by commas. Use **Add unique key** for Task order.
Do not change P's installed definition for this separate exercise.

### 5.2 Build a small practice fixture

**Where to go:** The full **Data editor** used to install the contracts.

You will use the imported P contract. Task, Job and their keys already exist.
You will add sample rows, not new record types.

1. Click **File**.
2. Under **Installed contracts**, choose `sdl.scheduling.project @ 1.0.0`.
3. Click **Open contract**.
4. Click **Execution**, then **Fixture validation**.
5. Set **Fixture name** to `Scheduler practice`.
6. Set **Entity rows** to `Tasks`.
7. Click **Add fixture row** twice.
8. Fill the two rows exactly:

| Field | Tasks · row 1 | Tasks · row 2 |
| --- | --- | --- |
| taskId | T1 | T2 |
| order | 1 | 2 |
| offset | 0 | 0 |
| wcet | 1 | 3 |
| deadline | 4 | 6 |
| period | 4 | 6 |
| rank | 0 | 0 |
| coreId | 0 | 0 |

9. Leave Jobs, Cores and Intervals empty for this exercise.
10. Click **Validate & record fixture** below the rows.

**What you should see:** The evidence heading says **Fixture valid**.

Now test the Task key:

1. In **Tasks · row 2**, change **taskId** from `T2` to `T1`.
2. Leave **order** equal to `2`. This isolates the taskId duplicate.
3. Click **Validate & record fixture** again.

**What you should see:** The heading says **Constraint violations**.
An issue reports that two Tasks have the same key.

Restore the valid data:

1. Change row 2's **taskId** back to `T2`.
2. Click **Validate & record fixture**.
3. Confirm **Fixture valid**.
4. Click **Export fixture** and save it as `scheduler-practice.fixture.json`.

The earlier invalid result remains in validation history. Exporting the fixture
saves the rows; it does not embed those rows into every later calculation.

**Stop B:** You have seen both the valid result and the deliberate duplicate
error, and your current fixture is valid again.

#### Optional: prove that Job identity uses two fields

1. In **Entity rows**, choose `Jobs`.
2. Click **Add fixture row** twice.
3. Enter all fields below. Keep the existing Task rows.

| Field | Jobs · row 1 | Jobs · row 2 |
| --- | --- | --- |
| taskId | T2 | T2 |
| taskOrder | 2 | 2 |
| jobNumber | 1 | 2 |
| coreId | 1 | 1 |
| releaseTime | 0 | 6 |
| absoluteDeadline | 6 | 12 |
| remainingTime | 1 | 3 |
| period | 6 | 6 |
| relativeDeadline | 6 | 6 |

4. Click **Validate & record fixture**. Expect **Fixture valid**.
5. Change row 2's jobNumber from `2` to `1`.
6. Validate again. Expect **Constraint violations** for the duplicate Job key.
7. Restore jobNumber `2` and validate again.

This is a Data-key exercise. It checks record shape and uniqueness, not whether
these rows form a reachable complete scheduler State snapshot. The later State
tests check scheduling invariants.

## 6. The calculation recipe you will reuse

This section teaches the exact authoring controls once. Later component
exercises tell you which ports, nodes and values to enter with those controls.

### 6.1 Open a blank definition and set its interface

First create a small scalar Add component. It needs no Data embedding.

**Where to go:** Main sidebar → **Engineering → Simulation → Project
experiments → Plan & models**.

1. Select the stage **Validate task records and options**.
2. Click **Open native editor**.
3. If another editable native calculation must be kept, export it first through
   **File → Export bundle**.
4. Click **File → New definition**.
5. Click **Contract**. Expand **Definition identity & description** if it is closed.
6. Enter these metadata values:

| Field | Enter |
| --- | --- |
| Namespaced ID | practice.scheduling.add-practice |
| Exact version | 1.0.0 |
| Display name | My Add practice |
| Author | Your name |
| License | MIT |
| Design level | Component |
| Description | Add two integer inputs so I can practise ports, bindings and tests. |

7. Click **Structure → Typed interface**.
8. Under **Public inputs**, click **Add input** twice.
9. Set the input rows as follows:

| Input row | Port name | Port type |
| --- | --- | --- |
| 1 | left | integer |
| 2 | right | integer |

10. Under **Public outputs**, click **Add output** once.
11. Set its **Port name** to `sum` and **Port type** to `integer`.
12. Click **Behavior → Composition**.

**What you should see:** A blank calculation canvas, two declared integer
inputs and one declared integer output. There is no reference scheduler graph
in your new definition.

**Stop here:** The interface has exactly left, right and sum. Remove any
unrelated default ports before continuing.

For each later calculation, use the same New definition/metadata/port actions,
but enter the name and interface supplied for that particular component.
If it has records or collections, embed its required contracts through §5.1
before choosing those types.

### 6.2 Add and connect nodes

**Where to go:** **Behavior → Composition** in **My Add practice**.

1. Click **Show library** if the component library is hidden.
2. Click **Show inspector** if the right inspector is hidden.
3. In the library's **Search parts…** box, enter `Add`.
4. Click **Add** on the primitive named **Add**.
5. Click the new node on the canvas.
6. In its inspector, set **Local node ID** to `add1` and click outside the field.
7. Under **Required inputs**, find `add1.left`.
8. In its source dropdown, choose **Input · left**.
9. For `add1.right`, choose **Input · right**.
10. Scroll within the right inspector to **Public output bindings**.
11. For **Output sum**, choose **add1.result** as its source.
12. Click **Validate composition**.

**What you should see:** The Add node receives left and right; public output
sum comes from add1.result. Validation reports no issues. The source picker
may append a type label such as “integer” to each source name.

**Stop here:** You can point to both node inputs and the public output
binding. If sum is still unbound, fix it before testing.

#### Add a Record field node in later components

When an exercise asks you to extract a field:

1. Search the library for **Record field** and click **Add**.
2. Select the node. Enter the requested **Local node ID**.
3. Under its required input `value`, choose the named record source.
4. Open **Field to extract**.
5. Choose the field named in the exercise, such as `period`.

**Expected:** The node's result has that field's scalar type. An error saying
record_get requires a declared scalar field means step 4–5 is unfinished.

#### Add a Make record node in later components

1. Search for **Make record** and click **Add**.
2. Select it and enter the requested **Local node ID**.
3. Under **Constructed record type**, choose the required exact record.
4. Fill every generated required field binding from the exercise's table.
5. Bind the record result to its consumer/public output.

**Expected:** Every field is supplied. Updating one field means constructing
a complete new record, including unchanged fields.

#### Enter a typed literal in later components

1. Select the destination node.
2. In the relevant input's source dropdown, choose **Typed literal**.
3. If **Literal type** appears, select the requested scalar, record or collection.
4. Enter the value from the exercise.
5. For a structured record, fill every field. For an empty collection, retain
   its exact record type and add no records.

**Expected:** The destination's required type and the literal's stored type
match. A visible port label does not convert a previously stored Boolean into
an integer; explicitly enter the replacement value.

#### Add a published helper in later components

1. Search **Component library** for the helper's name.
2. Check its package ID and version against your own published child.
3. Click **Add** on that helper.
4. Select its occurrence and bind its public inputs.

**Expected:** The new node calls your exact helper. **Import bundle** is used
to replace a root draft; using Add creates a call inside the current graph.

#### Configure repetition in later components

1. Select the published helper's call occurrence.
2. Set **Execution mode** to **Repeat until done** or **Fold collection**,
   as the exercise specifies.
3. Enter its **Maximum iterations**.
4. Bind initial `value` and fixed context; for a fold also bind `values`.
5. Set **Iteration evidence** as stated by the exercise.
6. Bind from the occurrence's `result` and inspect `completed`.

**Expected:** The occurrence exposes result, completed and iterations.
Until needs a step with input value and outputs value/done:boolean.
Fold needs value/item:record inputs and only value output. A disabled mode
means that the helper's interface must be corrected before it can be used
as that kind of step.

For blueprint tables, translate operation names with this list:

| Blueprint operation | Library name |
| --- | --- |
| identity / equal | Identity / Equal |
| less_than / less_or_equal | Less than / Less or equal |
| and / or / not / select | And / Or / Not / Select |
| add / subtract / multiply | Add / Subtract / Multiply |
| divide / ceil_divide | Integer divide / Ceiling divide |
| record_get / record_make | Record field / Make record |
| collection_count / collection_at / collection_append | Collection count / Collection item / Append record |

### 6.3 Validate, test, publish and reuse

**Where to go:** **My Add practice** in the full Calculation editor.

#### Enter two independent definition tests

1. Click **Execution → Evaluate & test**.
2. Click **Add test case**.
3. Enter `Positive sum` in **Test name**.
4. Enter every input and expected output in this row:

| Test | Test input left | Test input right | Expected sum |
| --- | --- | --- | --- |
| Positive sum | 2 | 3 | 5 |

5. Click **Add test case** again.
6. Set **Test name** to `Signed sum`.
7. Enter:

| Test | Test input left | Test input right | Expected sum |
| --- | --- | --- | --- |
| Signed sum | -2 | 3 | 1 |

8. Click **Run definition tests**.

**What you should see:** Both cases pass. These expected answers came from
arithmetic you could do before pressing Run.

If a test fails, select it under **Selected test** and check:

- its left and right stored values;
- its Expected sum;
- the node's two input bindings;
- Output sum's binding to add1.result.

`Evaluate & record` records one calculation result. Use **Run definition
tests** when you want the independent expectations checked.

#### Publish and export the tested component

1. Click **File → Install bundle**.
2. If installation fails, fix the listed issues and run the two tests again.
3. Click **File → Export bundle**.
4. Save the download as `my-add-practice.bundle.json` under `03-math`.

**What you should see:** The component is installed as
`practice.scheduling.add-practice @ 1.0.0` and you have its bundle file.

If you are using an embedded calculation, the equivalent buttons are
**Component library → Reuse & sharing → Publish to this studio** and
**Export current bundle**.

#### Confirm you can reuse it

1. Keep the exported Add file.
2. Click **File → New definition**.
3. In Contract, use ID `practice.scheduling.add-reuse-practice`,
   version `1.0.0` and name `My Add reuse practice`.
4. Add the same left/right integer inputs and sum integer output.
5. Open **Behavior → Composition**.
6. Search the library for **My Add practice**.
7. If it is absent, click the circular **Refresh component workbench** button
   in File, then return to the graph.
8. Click **Add** on your installed component.
9. Bind its left to **Input · left** and right to **Input · right**.
10. Bind public sum from that call's sum output.
11. Validate, add a 2+3→5 test, and run definition tests.
12. Export the reuse practice if you want to keep it. Then start the first real
    scheduling helper in §7 from another **File → New definition**.

**What you should see:** A parent calculation calls your tested child.
Installing a child does not automatically change old parent pins. After
changing installed content, use a new exact version, update the parent call,
and export the changed parent before replacing it in an experiment.

### 6.4 Three rules that prevent misleading tests

Keep these rules beside the canvas:

1. **Select is eager.** An unused branch's value was already computed.
   Guard Divide's denominator before Divide; do not place an invalid operation
   behind a Select and expect it to be skipped.
2. **Empty collections still have exact types.** An empty Job collection and
   an empty Task collection are different values.
3. **Check completed.** A repeated computation that stopped at its maximum
   without finishing has not produced a final mathematical answer.

**Stop C:** You created, tested, installed and reused My Add practice. Continue
only when you can perform that cycle without opening an example graph.

## 7. Phase C — arithmetic, guarded operations and collection mechanics

**You are about to build:** your first reusable calculation, then a checked
hyperperiod step. Complete one lesson at a time.

**Where to go:** **Engineering → Simulation → Project experiments → Plan &
models → select a calculation stage → Open native editor**. Once the native
calculation editor is open, use **File → New definition** for each new helper.
You do not need to reopen Project experiments for every helper.

Keep [the component lessons](SCHEDULING_PROJECT_COMPONENT_BLUEPRINTS.md) open
beside this guide. Each C-number now has its own creation, port, node, binding,
test and export instructions. These are instructions for building your graph.

### 7.1 Build GcdStep node by node

This helper performs one Euclidean step. It does not run the whole GCD
recurrence until you place it inside a repeated call.

**A. Create the blank definition**

1. In the native Calculation editor, click **File → New definition**.
2. Click **Contract** and expand **Definition identity & description**.
3. Enter:

| Field | Enter |
| --- | --- |
| Namespaced ID | `practice.sdl.scheduling.project.gcd-step` |
| Exact version | `1.0.0` |
| Display name | `My C009 · Euclidean GCD step` |
| Author | Your name |
| License | `MIT` |
| Description | `One guarded Euclidean step over a pair of nonnegative integers.` |

4. Click **File**. Scroll inside the File command panel and expand
   **Structured data & contracts**.
5. Click **Enable structured data** if shown.
6. In **Installed data contract**, choose `sdl.scheduling.project @ 1.0.0`;
   click **Embed data contract**.
7. Choose `sdl.scheduling.project.preparation @ 1.0.0`; click
   **Embed data contract**.
8. Check that both appear below the picker. If the list is empty, use
   **Refresh component workbench**, then return to this picker.

**Expected:** a blank calculation with your own identity and the two embedded
Data locks. The records have not been copied into the canvas as algorithm nodes.

**B. Declare its ports**

1. Click **Structure → Typed interface**.
2. Under **Public inputs**, click **Add input** once. Set its name to `value`
   and choose the **record** `GcdPair` from
   `sdl.scheduling.project.preparation`.
3. Under **Public outputs**, click **Add output** twice.
4. Fill the output rows:

| Direction | Port name | Port type |
| --- | --- | --- |
| Input | value | record GcdPair from the preparation contract |
| Output | value | the same exact record GcdPair |
| Output | done | boolean |

Choose a record, not a collection of GcdPair records.

**Expected:** one input and two outputs. Input value and output value display
the same exact record identity.

**C. Add the eleven nodes**

1. Click **Behavior → Composition**.
2. Click **Show library** or **Show inspector** if either panel is hidden.
3. For each row below, search the **Component library**, click **Add**, select
   the new node, and set its **Local node ID** to the ID in column 1.
4. Configure that node's input-source dropdowns as shown. For a constant,
   choose **Typed literal** and enter its integer value. For a node output,
   choose that node's `result` output.
5. For **Record field**, bind `value` first; then select **Field to extract**.
6. For **Make record**, choose **Constructed record type → GcdPair** before
   assigning its fields.

| Local node ID | Search and add | Enter these settings and sources |
| --- | --- | --- |
| a | Record field | value source **Input · value**; Field to extract **a** |
| b | Record field | value source **Input · value**; Field to extract **b** |
| zero | Equal | left **b.result**; right integer literal **0** |
| safe | Select | condition **zero.result**; trueValue integer **1**; falseValue **b.result** |
| quotient | Integer divide | left **a.result**; right **safe.result** |
| product | Multiply | left **quotient.result**; right **safe.result** |
| remainder | Subtract | left **a.result**; right **product.result** |
| nextA | Select | condition **zero.result**; trueValue **a.result**; falseValue **b.result** |
| nextB | Select | condition **zero.result**; trueValue integer **0**; falseValue **remainder.result** |
| next | Make record | exact preparation **GcdPair**; field a **nextA.result**; field b **nextB.result** |
| done | Equal | left **nextB.result**; right integer **0** |

7. In the inspector, open **Execution limits** and choose
   **Execution profile → Collection processing**.
8. Under **Public output bindings**, set output `value` to `next.result` and
   output `done` to `done.result`.
9. Click **Validate composition**.

**Expected:** a notice beginning **Valid typed composition**. An unbound
source or missing Field to extract must be corrected before testing.

**D. Enter two independent definition tests**

1. Open **Execution → Evaluate & test**.
2. Click **Add test case**. Set **Test name** to `Euclidean first step`.
3. In **Test input value**, enter a=12 and b=18.
4. In **Expected value**, enter a=18 and b=12.
5. Set **Expected done** to false.
6. Click **Add test case** again. Name it `Already finished pair`.
7. Enter input a=6,b=0; expected value a=6,b=0; expected done=true.
8. Click **Run definition tests**.

| Test | Input value.a | Input value.b | Expected value.a | Expected value.b | Expected done |
| --- | ---: | ---: | ---: | ---: | --- |
| Euclidean first step | 12 | 18 | 18 | 12 | false |
| Already finished pair | 6 | 0 | 6 | 0 | true |

**Expected:** both cases pass. The second case confirms that your graph does
not divide by zero.

**E. Publish and save**

1. Click **File → Install bundle**, or **Component library → Reuse & sharing →
   Publish to this studio**.
2. Click **Export bundle** / **Export current bundle**.
3. Save it as `C009-gcd-step.bundle.json` in your math folder.

**STOP:** continue only when both tests pass and your own C009 is installed.
Do not choose the reference C009 when adding its call in the next lesson.

### 7.2 Compute exact utilization

First build the checked LCM step [C010](SCHEDULING_PROJECT_COMPONENT_BLUEPRINTS.md#component-c010).

**Where to go:** the same native Calculation editor.

1. Click **File → New definition**.
2. Follow C010's creation card. Use its personal ID, display name, exact P/A
   contracts and port table.
3. Create its nodes in row order. When you reach the `gcd` call:
   - Search **My C009** and add your installed definition.
   - Set **Local node ID → gcd**.
   - Set **Execution mode → Repeat until done**.
   - Set **Maximum iterations → 32**.
   - Set **Iteration evidence → Summary only**.
   - Bind its initial `value` from `pair.result`.
4. Finish every remaining C010 node and its public output binding.
5. Click **Validate composition**.
6. In **Execution → Evaluate & test**, add a case named `LCM of 4 and6`.
7. Enter these complete inputs and expected output:

| Value | Enter |
| --- | --- |
| Input value.h | 4 |
| Input value.complete | true |
| Input item.taskId | T2 |
| Input item.order | 2 |
| Input item.offset | 0 |
| Input item.wcet | 3 |
| Input item.deadline | 6 |
| Input item.period | 6 |
| Input item.rank | 0 |
| Input item.coreId | 0 |
| Expected value.h | 12 |
| Expected value.complete | true |

8. Run the definition test. Install/export your C010 after it passes.

**Expected:** the returned accumulator has h=12 and complete=true.

For the first two Tasks, write this calculation in your phase log before
running the partitioner:

```text
H = lcm(4,6) = 12
T1 loadUnits = 1 × (12/4) = 3
T2 loadUnits = 3 × (12/6) = 6
total loadUnits = 9
U = 9/12 = 3/4
```

You will see this same H and core load in the partition test in §10. It is
an independent arithmetic expectation, not a number copied from a result.

**Why this design:** utilization is C/T (course §2.5.6, printed 16/PDF 28).
Integer load units avoid rounded floating-point admission decisions. Comparing
two utilizations uses cross-products. A core's load units use global H, while
its interval uses its own local H; keep those denominators distinct.

### 7.3 Build safe conditional append without an eager overflow

**Where to go:** the native Calculation editor.

1. Open [C079](SCHEDULING_PROJECT_COMPONENT_BLUEPRINTS.md#component-c079).
   Create its blank personal definition, declare its ports and add its single
   Append record node. Bind the public output; validate and publish it.
2. Open [C080](SCHEDULING_PROJECT_COMPONENT_BLUEPRINTS.md#component-c080).
   Create its personal definition and ports.
3. Add the nodes listed in its construction table. The singleton is made by
   appending to an **empty** exact Job collection.
4. Select the call to your C079 and set **Execution mode → Fold collection**,
   **Maximum iterations → 1**, **Iteration evidence → Summary only**.
5. Bind the selected zero-or-one-item list and the original destination list
   exactly as the C080 table shows.
6. Bind C080's public output, validate, install and export it.

**Expected:** both definitions validate. If you have not added local test cases,
their local test status remains Unverified; the public initializer/tick tests
later exercise their behavior. A valid composition notice is not a passed test.

**Why this design:** Select is eager. Selecting between Append(full,item) and
full still computes the invalid append. The zero-item fold performs no append
callback when keep=false.

**STOP for Phase C:** keep your installed C009, C010, C079 and C080 exports.
Keep the GCD and LCM passing reports. You can now reuse these children without
recreating their nodes.

## 8. Phase D — validate and classify

**What you will build:** the public validation root C008 and the smaller
components it calls. This root runs before unsafe arithmetic or simulation.

**Where to go:** the native Calculation editor.

### 8.1 Required validation

1. Open the component lessons at
   [C001](SCHEDULING_PROJECT_COMPONENT_BLUEPRINTS.md#component-c001).
2. Create C001 from **File → New definition**, using that lesson's exact
   personal metadata, contracts and ports.
3. Add its nodes. Set every Local node ID and source as the construction
   table specifies.
4. Validate, then install/export it.
5. Repeat for C002 through C007, in numerical order. Each call occurrence
   must select your already installed personal child.
6. Keep the exported files in your validation folder.

Do not add a divide node to validate a zero period. These components check
fields and return flags; they do not run the scheduler.

**Expected:** seven installed personal helpers. A helper with no definition
tests remains locally Unverified until you add tests or exercise it through
the tested parent.

### 8.2 Classification

You will finish per-core classification in §11. For now, write these conditions
in the project description so the purpose of the later flags is clear:

| Flag | True when |
| --- | --- |
| implicit | Every Task has D=T |
| constrained | Every Task has D≤T |
| sameOffset | Every Task has the same O |
| origin | Common O when offsets are equal, otherwise0 |
| maxOffset | Greatest Task offset |
| maxDeadline | Greatest Task relative deadline |

**Course explanation:** §2.5.7 (printed 16–17/PDF 28–29) distinguishes deadline
and offset classes. The course's synchronous system has all O=0. A common
nonzero O can be shifted to 0 when applying a theorem, then shifted back in
the evidence. Unequal offsets cannot be erased.

**Expected:** you can classify a Task set without looking at its filename.
Folder labels in the ZIP do not override the numerical values.

### 8.3 Assemble your public validation stage

1. Create a new blank definition using
   [C008](SCHEDULING_PROJECT_COMPONENT_BLUEPRINTS.md#component-c008).
2. Add its exact public interface:

| Direction | Port | Type |
| --- | --- | --- |
| Input | tasks | collection of P.Task |
| Input | request | P.Request record |
| Output | valid | boolean |
| Output | complete | boolean |
| Output | reason | string |
| Output | taskCount | integer |
| Output | proceed | boolean |
| Output | result | P.PreparationResult record |

3. Add its nodes and your own helper calls from the C008 lesson.
4. Bind every output and click **Validate composition**.
5. Open **Execution → Evaluate & test**.
6. Add the three cases printed under C008, one at a time. Use each case's
   exact test name, complete input values and **every** expected output.
7. When a cell links a named literal, click that link and fill its scalar
   fields or collection rows in the typed value editor. The literal is a
   field specification; you do not type its alias such as L004 as the value.
8. Click **Run definition tests**.

| Case | Result you should understand |
| --- | --- |
| Valid task records and request | valid=true, complete=true, proceed=true; still no schedulability verdict |
| A zero period is invalid without dividing | valid=false, complete=true, proceed=false |
| A resource bound is inconclusive | valid=true, complete=false, proceed=false |

9. After all three pass, install/export your C008.

**Why this distinction:** C>D is valid input but infeasible on one core;
D>T is a valid arbitrary-deadline input. Period0 is invalid. Exceeding an
implemented work or numeric bound is incomplete, not a theorem proving
failure. System 109 in the course exercises (printed 112/PDF 124) includes C=0.

**STOP for Phase D:** your three validation tests pass. Do not integrate an
untested validation root.

## 9. Phase E — compare Jobs and select ready work

**Course:** RM §3.3 (printed 24/PDF 36), DM §3.4 (printed 30–31/PDF 42–43), and
EDF §2.5.11 (printed 19/PDF 31).

**Where to go:** the native Calculation editor.

### 9.1 Define Job creation before comparing Jobs

For now, write this small contract in the phase log. You will build the Job
constructor in §13:

```text
releaseTime      = offset + (jobNumber−1)×period
absoluteDeadline = releaseTime + relativeDeadline
remainingTime    = Task's initial wcet at release
```

Do not create one mutable Job per Task. Different jobNumber values identify
different releases, including two unfinished Jobs of the same Task.

**Expected:** you can explain why a Task's relative deadline and a Job's
absolute deadline are different fields.

### 9.2 Build JobBefore

**A. Construct the comparator**

1. Open [C093](SCHEDULING_PROJECT_COMPONENT_BLUEPRINTS.md#component-c093).
2. Click **File → New definition**.
3. Follow its creation card. The ID is
   `practice.sdl.scheduling.project.job-before`, version 1.0.0.
4. Embed P and declare:

| Direction | Port | Type |
| --- | --- | --- |
| Input | left | P.Job record |
| Input | right | P.Job record |
| Input | algorithm | string |
| Output | leftWins | boolean |

5. Click **Behavior → Composition**.
6. Follow C093's node construction table, n1 through n23. For each row, click
   Add on the named primitive, set its Local node ID, then set its sources.
7. Bind public output leftWins to n23.result.
8. Choose Collection processing and click **Validate composition**.

**Expected:** a valid typed composition. RM chooses the smaller period,
DM the smaller relativeDeadline, EDF the smaller absoluteDeadline. Task order
and then Job number make ties deterministic.

**B. Enter the first three tests**

1. Open **Execution → Evaluate & test**.
2. Click **Add test case**. Name it `RM chooses shorter period`.
3. Fill both complete Job inputs from this table:

| Field | Input left | Input right |
| --- | --- | --- |
| taskId | T1 | T2 |
| taskOrder | 1 | 2 |
| jobNumber | 1 | 1 |
| coreId | 1 | 1 |
| releaseTime | 10 | 10 |
| absoluteDeadline | 16 | 14 |
| remainingTime | 1 | 1 |
| period | 10 | 20 |
| relativeDeadline | 6 | 4 |

4. Enter algorithm=RM and Expected leftWins=true.
5. Add a case named `DM chooses shorter relative deadline` with the same Jobs,
   algorithm=DM and Expected leftWins=false.
6. Add a case named `EDF chooses earlier absolute deadline` with the same Jobs,
   algorithm=EDF and Expected leftWins=false.
7. Click **Run definition tests**.

**Expected:** all three pass. These Jobs can arise from Tasks
T1=(O10,C1,D6,T10), T2=(O10,C1,D4,T20), at time10.

**C. Check that EDF is really different from DM**

1. Add another case named `EDF uses absolute deadline`.
2. Use the same right Job.
3. In the left Job change releaseTime to 6 and absoluteDeadline to 12; keep
   every other left field as above.
4. Enter algorithm=EDF; set Expected leftWins=true.
5. Add the corresponding DM case with those same Jobs; Expected leftWins=false.
6. Run the tests again.

**Expected:** five passing cases. The second snapshot is consistent with
Task T1=(O6,C5,D6,T10) after four units executed in [6,10). Changing only the
absolute deadline would have broken deadline=release+D.

7. Install/export your own C093.

### 9.3 Build SelectReadyJob as a fold

The reference implements the selection step as C094, then uses it in a fold
inside C096. There is no separate SelectReadyJob package you must search for.

1. Open [C094](SCHEDULING_PROJECT_COMPONENT_BLUEPRINTS.md#component-c094).
2. Create its personal definition and exact ports from the lesson.
3. Build its nodes n1 through n14.
4. At its call n9, search **My C093** and select your installed comparator.
5. Bind output value to n14.result; validate and install/export C094.
6. Write the eligibility rule in the phase log:

```text
remainingTime>0 AND releaseTime≤now AND coreId=requested core
```

7. In §13, when you build C096, configure its call to your C094 as **Fold
   collection**, maximum 64, with the exact empty-candidate Job from the lesson.

The typed sentinel uses taskOrder=0 and an empty taskId. It is a comparison
marker, not a real released Job. The fold keeps earlier unfinished Jobs and
does not index into an empty collection.

**Expected:** C093 has five independent passing tests; C094 validates and calls
your C093. The later initializer/tick tests exercise the folded selection.

**STOP for Phase E:** your own comparator uses all three distinct keys. Keep
the passing comparator report and both exported helpers.

## 10. Phase F — order Tasks and partition them

**Course:** identical cores and partitioned scheduling, printed 52–54/PDF 64–66;
greedy packing, §7.1.1, printed 57/PDF 69.

**Where to go:** the native Calculation editor.

### 10.1 Build stable utilization ranking

1. Open [C011](SCHEDULING_PROJECT_COMPONENT_BLUEPRINTS.md#component-c011).
2. Create its personal definition, embed P/A, and add its left/right Task
   inputs, sortOrder string input and before boolean output.
3. Build the node table. The two products compare Cleft×Tright and
   Cright×Tleft; the equality branch compares original order.
4. Validate and install/export C011.
5. Repeat the creation cards for C012 and C013, selecting your own C011/C012
   when their call nodes appear.

**Expected:** ranking can change while Task.order remains the original file
row number. The separate rank field records utilization order.

### 10.2 Build ChooseCore

1. Create and publish C014 through C020 in order, using their individual
   lessons. Reuse your earlier children rather than importing a reference root.
2. Inspect the C019 heuristic selector's literals. They must be the uppercase
   strings FF, NF, BF and WF.
3. Inspect C020's fits test. It must compare load+taskUnits≤hyperperiod.
4. Write the search rule beside those nodes:

| Heuristic | Rule to check in your constructed graph |
| --- | --- |
| FF | First fitting core in ascending ID |
| NF | Begin at the current cursor and move only forward |
| BF | Fitting core with greatest current load |
| WF | Fitting core with least current load |

**Expected:** your C020 calls your C019 and uses the same global denominator
for its loads and capacity. Core-count optimization materializes at most
min(requested m,Task count) descriptors.

**Why this design:** the assignment admits a packed core up to utilization1,
then checks its actual scheduler. The course's introductory RM bin capacity
ln2 is a sufficient conservative admission rule, not a necessary condition.
Packing against1 alone does not prove RM feasibility.

### 10.3 Build the assignment fold

1. Create C021 through C025 in order, following their creation cards.
2. At every call node choose your personal earlier helper.
3. In C021, check the chosen-core failure value is 0. Its false placement path
   retains the Task with coreId0 instead of dropping it.
4. Create the public root
   [C026](SCHEDULING_PROJECT_COMPONENT_BLUEPRINTS.md#component-c026).
5. Add the exact tasks/request inputs and all outputs in its interface table.
6. Add its nodes and iteration settings, then bind every public output.
7. Click **Validate composition**.

**Expected:** a valid public partition root. The root's restored output order
is original row order even though placement occurred in utilization order.

### 10.4 Your first partition tests

1. Open C026's **Execution → Evaluate & test**.
2. Add the case **Placement rank preserves original row order** from C026.
3. Enter all the input and expected rows printed there, including the linked
   complete literals for assigned Tasks, Core, Request and PreparationResult.
4. Before running, check this independently computed part:

| Value | Expected |
| --- | --- |
| hyperperiod | 12 |
| T1 rank / coreId | 2 / 1 |
| T2 rank / coreId | 1 / 1 |
| Core1 loadUnits | 9 |
| failed | false |
| complete | true |

5. Add **Failed packing retains the unplaced task**, again entering every
   expected public output from the complete C026 case.
6. Check that the three C3/T5 Tasks on two cores leave the third Task at coreId0,
   the two used core loads at 3 each, failed=true, result.exitCode1.
7. Click **Run definition tests**.
8. Install/export C026 after both cases pass.

**Expected:** two passing cases. The failed placement is a passing test
because the expected result is failure of the requested packing method.

**STOP for Phase F:** your root preserves every Task, load units are exact, and
the two complete-output tests pass. Do not treat a fitting RM partition as a
schedulability proof.

## 11. Phase G — decide what analysis can prove

**Course:** necessary/sufficient/exact tests, printed 19–20/PDF 31–32; critical
instant and synchronous constrained RTA, Theorem 29, printed 28–29/PDF 40–41.

**Where to go:** the native Calculation editor.

### 11.1 Build the direct checks

1. Create C027 through C035 using the individual component lessons.
2. Use your own already published validation and load helpers at their calls.
3. Validate/publish each child after its port/node/output checks.
4. In C033, inspect the core subset produced by your C029 and the facts
   calculated by your C032.
5. Write these four proof cases in the phase log:

| Case | Correct conclusion |
| --- | --- |
| local U>1 | Negative proof |
| any C>D | Negative proof |
| all C=0 | Positive proof |
| implicit EDF and U≤1 | Positive proof |

At this point you have not assembled all proof branches. Do not publish a
placeholder full per-core stage as a completed proof.

### 11.2 Build the response-time recurrence

1. Create [C036](SCHEDULING_PROJECT_COMPONENT_BLUEPRINTS.md#component-c036)
   through C043 in numerical order.
2. Embed the contracts shown on each creation card. The RTA helpers use
   **T.PeriodicTask**, not P.Task, and **R** accumulator types.
3. For C040's interference fold, copy every scalar/context binding from its
   node table. In particular, higher priority means a smaller priority key
   or an equal key with earlier input position.
4. For C041's repeated step, bind value to the current response estimate and
   stop at a fixed point or after crossing the relative deadline.
5. For C042, set its C041 call to **Repeat until done**, maximum 16.
6. Preserve the table's trace settings; C044's per-task results remain
   inspectable.
7. Create the public analytical helper
   [C044](SCHEDULING_PROJECT_COMPONENT_BLUEPRINTS.md#component-c044).
8. Build its complete node/output tables and validate it.

**Expected:** C044 has tasks of exact T.PeriodicTask collection type and a
policy string input. It returns the full per-task results plus status and
completion/control outputs.

### 11.3 Work this recurrence on paper before entering its test

For T1=(0,1,4,4), T2=(0,3,6,6), calculate:

```text
R(T1)=1
R0(T2)=3
R1(T2)=3+ceil(3/4)×1=4
R2(T2)=3+ceil(4/4)×1=4
```

Then:

1. Open C044's **Execution → Evaluate & test**.
2. Add **Original RM pair**, the second complete native case under C044
   in the component lessons.
3. Enter its two T.PeriodicTask inputs and policy.
4. Under expected results, use **Add record** for each ResponseResult and
   fill all its fields from the case table, not just responseTime.
5. Fill every remaining expected public output—supported, completion flags,
   counts, capacity and iteration limit—from that same complete case.
6. Add the remaining eleven supplied C044 cases in the same way, using the test
   table names and full values.
7. Click **Run definition tests**.
8. When all twelve pass, install/export C044.

**Expected:** twelve passing analytical-helper cases. On **Original RM pair**,
the lower response converges to 4. If the first Task's C is 2, the lower
recurrence is 3→5→7, crossing D6.

**Why the scope matters:** the test is exact for synchronous constrained FTP.
A passing synchronous critical-instant envelope also proves actual
asynchronous constrained offsets feasible. A failing envelope is unknown
for those offsets. For D>T, first-Job RTA is not an exact general test.

### 11.4 Optional EDF positive shortcut

1. Create C045, C046 and C047, using your own C044 at its call.
2. In C047, inspect the selected proofPolicy. It is DM for EDF requests.
3. Inspect its conversion helper C035: the analysis copy has O0 and
   D'=min(D,T), and omits zero-work Tasks from CPU interference.
4. Check that a failed EDF envelope does not enter the FTP negative branch.
5. Validate and install/export the three helpers.

**Expected:** a positive DM envelope may prove EDF success; a failed or
incomplete envelope leaves EDF unknown unless an independent direct negative
condition applies.

**Course explanation:** this shortcut is derived from RTA (Theorem 29),
EDF optimality (Theorem 52), the synchronous EDF offset result (Theorem 55),
and relaxing the strengthened deadlines. It is not a separate theorem
claiming that DM and EDF are the same scheduler.

### 11.5 Build your public per-core stage

Do not create the complete C057 yet. You first need its interval helpers
in §12.

1. In your phase log, write its required interface:

| Direction | Port | Type |
| --- | --- | --- |
| Input | tasks | collection<P.Task> |
| Input | request | P.Request |
| Input | core | P.Core |
| Input | hyperperiod | integer |
| Output | analysis | P.Analysis |
| Output | interval | P.Interval |
| Output | complete | boolean |

2. Check that your C033 facts, C035 conversion, C044 RTA and C047 proof
   decision are installed.
3. Keep their export files in your analysis folder.

**Expected:** proof helpers are available for the planner. The complete root
will be built in §12 after its remaining dependencies exist.

The reference Analysis record is a core summary. Its responseTime and
iterations fields remain0 in that wrapper; actual per-task bounds are in
the RTA ResponseResult collection. A zero summary field does not mean
instantaneous responses.

**STOP for Phase G:** C044's twelve cases pass. You can explain why an unknown
offset envelope is different from a negative proof.

## 12. Phase H — justify and calculate the feasibility endpoint

**Course:** FTP Corollary 32 (printed 29/PDF 41), Theorem 40 (33/45),
Theorems 44–45/Corollary 46 (35–36/47–48); EDF Theorem 53/Corollary 54 (42–43/54–55),
Corollary 59 (44/56), Theorem 61/Corollary 63 (45–46/57–58).

**Where to go:** the native Calculation editor.

### 12.1 Build the busy-period recurrence

1. Open [C048](SCHEDULING_PROJECT_COMPONENT_BLUEPRINTS.md#component-c048).
2. Create its personal definition, ports and five arithmetic nodes as the
   lesson specifies. Install/export it after validation.
3. Create [C049](SCHEDULING_PROJECT_COMPONENT_BLUEPRINTS.md#component-c049).
4. At its demand call, select your C048 and use **Fold collection**, maximum 16.
5. Bind the result and done outputs exactly as shown, then validate and publish.

Write the recurrence in the phase log:

```text
initial B = sum of all local C
next B    = sum of ceil(current B / Ti) × Ci
stop when next B = current B
```

**Expected arithmetic:** for C/T=(1/4,3/6),4→4; for (2/4,3/6),
5→7→10→12→12.

Use this scope table while building the later choice helper:

| Actual local class | RM/DM | EDF |
| --- | --- | --- |
| Synchronous implicit | Positive RTA or min(Dmax,B) | Exact utilization certificate |
| Synchronous constrained | Exact RTA or min(Dmax,B) | B when not already positively proved |
| Synchronous with D>T | B | B |
| Asynchronous implicit | Positive RTA envelope or min(Sn+H,Omax+2H) | Exact utilization certificate |
| Asynchronous constrained | Positive envelope or min(Sn+H,Omax+2H) | Omax+2H after U≤1 |
| Asynchronous with D>T | Explicit unsupported scope when no direct universal proof decides it | Omax+2H after U≤1 |

For a common nonzero origin, translate the synchronous bound back to original
time. These are applicable course bounds, not a claim that one formula is
globally minimal for every Task set.

### 12.2 Build Sn using actual priority order

1. Create C050, C051 and C052 in numerical order. They compare and rank
   Tasks under RM/DM priority, not utilization order.
2. Create C053. Its A.GcdPair accumulator has a different documented use:
   a=number of ranks processed; b=current S.
3. Copy every node source from C053's construction table. Set its task-finding
   call to your already published C016.
4. Create C054 and C055 using their lessons. Check that intervalHyperperiod,
   where used, receives the local core H, while loadUnits still use global H.
5. Create C056.
6. Finally create the public root
   [C057](SCHEDULING_PROJECT_COMPONENT_BLUEPRINTS.md#component-c057), adding
   its three result bindings and its complete dependency closure.
7. Click **Validate composition**.

The recurrence is:

```text
S1 = first Task's offset
Si = Oi + ceil(max(previous S − Oi,0)/Ti)×Ti
```

**Expected:** a valid per-core root. The course's System 47 (printed 36/PDF 48)
uses an imposed priority order and gives244. Actual RM/DM reorders its
periods10,16,15 into10,15,16 and gives256. Preserve scheduler priority order.

### 12.3 Build the local-H regression yourself

1. Open C057's **Execution → Evaluate & test**.
2. Add all three complete cases printed under C057.
3. Fill every input and every expected output from those cases, including the
   Analysis and Interval records.
4. Before running the third case, check the following independently:

| Task | O | C | D | T | Core |
| --- | ---: | ---: | ---: | ---: | ---: |
| T1 | 0 | 2 | 2 | 4 | 1 |
| T2 | 1 | 2 | 3 | 4 | 1 |
| T3 | 0 | 1 | 5 | 5 | 2 |

Global H20; core1 local H4; its global loadUnits20 represents U1.
For RM/DM the endpoint is 5. With the same data under EDF the theorem endpoint
is 9. Using global H would incorrectly lengthen them to 21/41; comparing
global loadUnits20 directly against local H4 would falsely report overload.

5. Click **Run definition tests**.
6. Install/export C057 after all three reference cases pass.

**Expected:** three passing per-core cases, including the RM local-H
regression with end5. The EDF9 endpoint is an additional independently
computed cross-check if you add that policy case.

### 12.4 EDF preconditions and endpoint semantics

1. In your constructed C057 dependencies, inspect C055's interval selection.
2. Confirm the asynchronous EDF path is reached only after local utilization
   admission and applicable proof handling.
3. Write this check in the phase log: **Omax+2H requires U≤1 for the simple
   Corollary 63 certificate.**
4. Inspect the owner/tick design in §14: deadlines at the interval endpoint
   are checked after the final execution unit; simulation starts from 0 rather
   than discarding earlier carry-in Jobs at Omax.

System 62 (printed 45/PDF 57) has U=5/4. No miss in a short prefix is insufficient
to declare success. The more general Theorem 61 additionally checks normalized
configuration equality.

**Expected:** incomplete recurrences remain incomplete; unsupported scope is
separate from resource exhaustion; complete plan does not mean completed
simulation.

**STOP for Phase H:** your C057's three cases pass, and every simulated path
has a named applicable interval method. Continue to the execution components
only after saving its export.

## 13. Phase I — build the Job lifecycle

**You will finish this phase with:** your own Job creation, release, execution
and update helpers.

**Course:** §2.5.4, printed p.15 / PDF p.27; §3.5, printed pp.31–32 /
PDF pp.43–44. Chapter 16 then turns these concepts into a step simulator:
§§16.1–16.3, printed pp.117–118 / PDF pp.129–130, Algorithm 8 and
Exercises 22–26.

Keep the [component construction catalogue](SCHEDULING_PROJECT_COMPONENT_BLUEPRINTS.md)
open beside the studio. Each C-number below opens the exact ports, concrete
node actions and bindings for that component. Use your own published child
when a lesson calls another component.

### 13.1 Create and release Jobs

**Where to go:** your full Calculation editor, opened as shown in §6.

Start with **C078 · create-job**:

1. Click **File → New definition**.
2. Under **Contract → Definition identity & description**, enter:
   - Namespaced ID: `practice.sdl.scheduling.project.create-job`.
   - Exact version: `1.0.0`.
   - Display name: `My C078 · create-job`.
3. Under **File → Structured data & contracts**, embed contract **P** if it is
   not already available.
4. Open **Structure → Typed interface**. Add these ports:

| Direction | Port name | Type to choose |
| --- | --- | --- |
| Input | task | Record Task from sdl.scheduling.project |
| Input | releaseTime | integer |
| Input | jobNumber | integer |
| Output | job | Record Job from sdl.scheduling.project |

5. Open **Behavior → Composition**. Open
   [C078](SCHEDULING_PROJECT_COMPONENT_BLUEPRINTS.md#component-c078) in the
   catalogue and add its eight nodes. For each Record field node, choose its
   field explicitly. For the last Make record node, bind all nine Job fields.
6. Set the public output `job` to the Make record node's `result`.
7. Click **Validate composition**.
8. Open **Execution → Evaluate & test** and click **Add test case**.
9. Enter Test name `Second release creates Job 2`. Enter the full input below.

| Input | Field | Value |
| --- | --- | --- |
| task | taskId | T2 |
| task | order | 2 |
| task | offset | 0 |
| task | wcet | 4 |
| task | deadline | 10 |
| task | period | 7 |
| task | rank | 0 |
| task | coreId | 1 |
| releaseTime | scalar value | 7 |
| jobNumber | scalar value | 2 |

10. Fill **Expected job** with all of these values:

| Job field | Expected value |
| --- | --- |
| taskId | T2 |
| taskOrder | 2 |
| jobNumber | 2 |
| coreId | 1 |
| releaseTime | 7 |
| absoluteDeadline | 17 |
| remainingTime | 4 |
| period | 7 |
| relativeDeadline | 10 |

11. Click **Run definition tests**.
12. When the test passes, click **File → Install bundle**, then **Export bundle**.
    Save the file in your execution-helper folder.

**Expected:** the Job's absolute deadline is `7+10=17`. Its period remains 7;
its relative deadline remains 10.

Now create the release helpers. Complete these catalogue lessons in this order,
using **File → New definition** for each one:

| Next lesson | Your package ID | What to check before publishing |
| --- | --- | --- |
| [C076 · core-active-step](SCHEDULING_PROJECT_COMPONENT_BLUEPRINTS.md#component-c076) | practice.sdl.scheduling.project.core-active-step | The endpoint comparison uses the clock supplied by the caller |
| [C077 · core-active](SCHEDULING_PROJECT_COMPONENT_BLUEPRINTS.md#component-c077) | practice.sdl.scheduling.project.core-active | Its fold calls your C076; the bound is 16 and completed is checked |
| [C081 · release-jobs-step](SCHEDULING_PROJECT_COMPONENT_BLUEPRINTS.md#component-c081) | practice.sdl.scheduling.project.release-jobs-step | Its calls use your C077, C078 and safe append helper C080 |

For each lesson, declare the listed ports, follow its numbered canvas actions,
click **Validate composition**, then install/export the result. If one of your
child definitions does not appear in Component library, refresh that workbench
before adding the call.

**Why:** for release k, the Job has
`release=O+(k−1)T` and `absoluteDeadline=release+D`. A later release adds a
separate Job. It cannot overwrite an unfinished earlier Job of the Task.

**STOP:** continue only when your C078 test passes and the exported C081 bundle
contains your own creation, active-core and append helpers.

### 13.2 Execute one selected Job

**Where to go:** the full Calculation editor.

1. Click **File → New definition**.
2. Set Namespaced ID to `practice.sdl.scheduling.project.execute-job-unit`,
   version `1.0.0` and Display name `My C095 · execute-job-unit`.
3. Embed contract **P**.
4. Open
   [C095 · execute-job-unit](SCHEDULING_PROJECT_COMPONENT_BLUEPRINTS.md#component-c095).
   Add its four inputs, two outputs and twenty nodes using the construction
   lesson.
5. Bind both public outputs: `updated` and `executed`.
6. Click **Validate composition**.
7. Open **Execution → Evaluate & test → Add test case**.
8. Name the case `Ready Job consumes one unit`. Enter:

| Input | Value |
| --- | --- |
| now | 1 |
| coreId | 1 |
| allowed | true |

For input `item`, enter every field:

| Field | Input item | Expected updated |
| --- | --- | --- |
| taskId | T1 | T1 |
| taskOrder | 1 | 1 |
| jobNumber | 1 | 1 |
| coreId | 1 | 1 |
| releaseTime | 0 | 0 |
| absoluteDeadline | 4 | 4 |
| remainingTime | 2 | 1 |
| period | 4 | 4 |
| relativeDeadline | 4 | 4 |

9. Set **Expected executed** to `true` and fill Expected updated from the
   table's final column.
10. Add one more test named `Disallowed execution preserves the Job`. Use the
    same input values, with `allowed=false`. Expected executed is `false`;
    Expected updated has every original item field, including remainingTime2.
11. Click **Run definition tests**, then install/export the passing bundle.

**Expected:** the first case changes only remainingTime, from 2 to 1. The second
case changes no Job field.

Leave this execution component visible in evidence. When a parent calls it,
do not hide its events by placing the whole execution scan in **Summary only**
mode. The chart later needs this exact call as its CPU-work witness.

**STOP:** both output fields pass their tests. An `executed=true` result with
the wrong updated record is not a passing execution helper.

### 13.3 Update, check and retire

**Where to go:** the full Calculation editor.

1. Create, validate and publish
   [C097 · find-update-step](SCHEDULING_PROJECT_COMPONENT_BLUEPRINTS.md#component-c097)
   under ID `practice.sdl.scheduling.project.find-update-step`.
2. In that graph, check the two identity comparisons: taskId **and** jobNumber.
   The same Task can have several unfinished Jobs.
3. Create
   [C098 · apply-updates-step](SCHEDULING_PROJECT_COMPONENT_BLUEPRINTS.md#component-c098)
   under ID `practice.sdl.scheduling.project.apply-updates-step`.
4. Add your published C097 and C080 where its lesson specifies calls.
5. Check the final keep condition: updated remainingTime must be greater than 0.
   Completed Jobs are omitted from the returned active collection.
6. Validate, install and export C098.
7. Create
   [C099 · miss-before](SCHEDULING_PROJECT_COMPONENT_BLUEPRINTS.md#component-c099),
   then
   [C100 · find-miss-step](SCHEDULING_PROJECT_COMPONENT_BLUEPRINTS.md#component-c100),
   using the same `practice.` prefix on their reference IDs.
8. In C100, verify the deadline comparison uses the post-execution clock:
   remainingTime>0 and absoluteDeadline≤nextNow.
9. Validate, install and export both helpers.

**Expected:** update matching uses the full Job identity. Completed Jobs are
retired even when a different Job misses at the same boundary. After a miss,
the complete tick will suppress **new releases**, not undo completed work.

**Why:** a Job that receives its last unit during [d−1,d) finishes at d and is
on time. A Job still needing work at d is the missed-deadline witness.

**STOP:** explain which two fields identify a Job and why the deadline test
must inspect the remaining work **after** the preceding unit was executed.

### 13.4 Your mandatory overlap fixture

**Where to go:** first your learning note; later **Project experiments** after
you finish §16. This is a longer integrated test, not seven manually appended
State commands.

1. Create a plain text file named `overlap-rm.txt`.
2. Put exactly these two lines in it, without a header:

```text
0;2;5;5
0;4;10;7
```

3. In your learning note, write `RM, one core; expect both T2 Jobs below at time7`.
4. Use the following independently worked trace to check your calculation:

| Span | Running Job |
| --- | --- |
| [0,2) | T1#1 |
| [2,5) | T2#1 |
| [5,7) | T1#2 |
| [7,8) | T2#1 |
| [8,10) | T2#2 |
| [10,12) | T1#3 |
| [12,14) | T2#2 |

At the time7 boundary, fill this expected snapshot in the learning note:

| Field | T2#1 | T2#2 |
| --- | --- | --- |
| taskId | T2 | T2 |
| taskOrder | 2 | 2 |
| jobNumber | 1 | 2 |
| coreId | 1 | 1 |
| releaseTime | 0 | 7 |
| absoluteDeadline | 10 | 17 |
| remainingTime | 1 | 4 |
| period | 7 | 7 |
| relativeDeadline | 10 | 10 |

5. After §16, import this file using the custom-dataset steps in §17.5.
6. Run RM with coreCount=1, FF and DU.
7. In its evidence, select the tick whose nextNow is 7. Expand its changed
   owned-state values and inspect `jobs`.
8. Compare both complete Job identities and their remaining work with the table.

**Expected:** T2#1 remains present when T2#2 is added. The busy-period recurrence
is `6→8→12→14→14`. With the catalogue's synchronous arbitrary-deadline route,
the simulation completes its justified interval at 14 without a miss.

**STOP:** do not accept a result that contains only the newer T2#2 at time7.
That would have discarded unfinished work.

## 14. Phase J — assemble initialization and one complete tick

**You will finish this phase with:** your own complete initializer and tick
bundles, ready to become State command handlers.

**Where to go:** the full Calculation editor used in §6.

The component catalogue supplies the complete construction actions for these
roots and their dependencies. Use the `practice.` prefix on every reference
package ID, and add **your own** published versions of their children.

### 14.1 Build initialization

1. Complete these construction lessons that you have not already published:

| Lessons | Role |
| --- | --- |
| [C065–C075](SCHEDULING_PROJECT_COMPONENT_BLUEPRINTS.md#component-c065) | Range checks, request, assigned Tasks, Cores and Interval plans |
| [C082](SCHEDULING_PROJECT_COMPONENT_BLUEPRINTS.md#component-c082) | Determine whether any simulation interval remains active |
| [C083](SCHEDULING_PROJECT_COMPONENT_BLUEPRINTS.md#component-c083) | Recognize a labelled diagnostic interval |
| [C084](SCHEDULING_PROJECT_COMPONENT_BLUEPRINTS.md#component-c084) | Construct every RunStatus field |

2. Click **File → New definition**.
3. Enter ID `practice.sdl.scheduling.project.initialize`, version `1.0.0` and
   Display name `My C085 · initialize`.
4. Follow
   [C085 · initialize](SCHEDULING_PROJECT_COMPONENT_BLUEPRINTS.md#component-c085).
   Its input and output names must be exactly:

| Direction | Ports |
| --- | --- |
| Inputs | tasks, cores, jobs, intervals, request, now, status |
| Outputs | newJobs, nextNow, newStatus, accepted, complete, reason, stopped |

5. Add the lesson's calls using your children, not same-named reference cards.
6. In **Public output bindings**, bind all seven outputs.
7. Click **Validate composition**.
8. Open **Execution → Evaluate & test**. Enter C085's three complete native
   cases from the catalogue, one **Add test case** at a time. Each case lists
   every input and expected output.
9. Click **Run definition tests**.
10. Install and export the passing root. Save its downloaded file as
    `08-initialize.bundle.json`.

**Expected:** a fresh start returns time0 with eligible time-zero Jobs. A
second fresh initialization request returns accepted=false and preserves the
existing owned values. Initialization does not execute a CPU unit.

**STOP:** all three initializer cases pass. Keep the exported bundle; you will
import this exact file into the State owner.

### 14.2 Build the tick in this order

1. Complete the remaining admission lessons
   [C086–C092](SCHEDULING_PROJECT_COMPONENT_BLUEPRINTS.md#component-c086).
   These check existing Jobs before a tick can execute.
2. Complete
   [C096 · execute-core-step](SCHEDULING_PROJECT_COMPONENT_BLUEPRINTS.md#component-c096)
   using your ready-job selector and execution leaf.
3. Click **File → New definition**.
4. Enter ID `practice.sdl.scheduling.project.tick`, version `1.0.0` and
   Display name `My C101 · tick`.
5. Follow
   [C101 · tick](SCHEDULING_PROJECT_COMPONENT_BLUEPRINTS.md#component-c101)
   to add its ports and thirty nodes.
6. As you connect each call, check that its operation belongs to the following
   sequence:

| Order | What the call does | What must remain true |
| --- | --- | --- |
| 1 | Admit a valid running owner | Initialized, not stopped, valid complete state |
| 2 | Find active cores using the before clock | now is less than each active core's end |
| 3 | Select/execute from the same before-Jobs snapshot | At most one unit per active core |
| 4 | Merge updates and retire completed Jobs | No unfinished Job is dropped |
| 5 | Advance nextNow once | Every core shares now+1 |
| 6 | Audit unfinished deadlines at nextNow | Include deadlines exactly at the endpoint |
| 7 | On a miss, keep witness and suppress new releases | The miss transition is accepted and stops |
| 8 | Otherwise add due boundary releases | New Jobs have their actual release identity |
| 9 | Test all required endpoints | Finished-core snapshots remain frozen |

7. Set the per-core execution occurrence's evidence as shown in the catalogue.
   Search folds may be **Summary only**; the actual execution leaf must remain
   visible.
8. Bind all seven public outputs and click **Validate composition**.
9. Install only after completing the tests in §14.3.

**Expected:** two active cores can each execute one unit while the public clock
increases by only1. A completed core is not executed, released or deadline-checked
during another core's later ticks.

**Why this order:** course Algorithm 8 checks deadlines at the start of each
loop. This model initializes time-zero releases separately, then audits each
post-execution boundary, including the final endpoint. It is the same discrete
CPU-time convention with an explicit final boundary check and a committed
first-miss record.

**STOP:** find the single `now+1` operation in your root. If the clock is
incremented once per core, correct it before testing.

### 14.3 Small tests for your complete pure tick

**Where to go:** **Execution → Evaluate & test** in your own tick definition.

1. Click **Add test case**.
2. Enter the first complete C101 case,
   **Idle before an offset still advances one global unit**.
3. Fill all seven inputs from that case. Fill all seven expected outputs.
4. Add the other three C101 cases:

| Test name | The behavior you should observe |
| --- | --- |
| Completion exactly at the deadline succeeds and retires | The completed Job disappears; no miss |
| First deadline miss commits its unfinished witness | accepted=true and stopped=true, with code 4 |
| Stopped miss is denied while its evidence remains complete | accepted=false; Jobs, time and witness preserved |

5. Click **Run definition tests**.
6. Inspect each failed output if any case fails. Keep its independent expected
   value; correct the node or binding that produced the wrong actual value.
7. When all four pass, click **File → Install bundle → Export bundle**.
8. Save the downloaded file as `08-tick.bundle.json`.
9. In your learning log, record the root's ID, version and actual digest.

**Expected:** complete=true says that a particular decision calculation
completed. It does not mean the task set is feasible: an ordinary running tick
can be complete=true, stopped=false and exitCode−1.

Your later integrated tests also check two cores, first-miss release
suppression, overlap and completed-core freezing. You do not need to re-enter
those campaign inputs in the native editor for every edit.

**STOP:** your own initializer and tick files are exported, both roots' tests
pass, and all their scheduling children are your recorded implementations or
explicitly declared reuse.

## 15. Phase K — create your own State owner

**You will finish this phase with:** a State machine that owns the prepared
values and commits proposals from your own two pure handlers.

The State owner adds commits, revision guards and receipts. It does not need
another implementation of the scheduling algorithms.

### Open a blank State editor

1. Open **Engineering → Simulation → Project experiments → Plan & models**.
2. Select **Create the prepared simulation owner** in the stage graph.
3. Click **Open native editor**.
4. If this editor contains work you need, click **File → Export state machine**
   before replacing it. Scenario exports are under **Behavior → Scenario &
   expectations → Export state scenario**.
5. Click **File → New state machine**.
6. Click **Structure → Ownership & handlers**.
7. Below the canvas, expand **Machine identity and description**.
8. Enter:

| Field | Value |
| --- | --- |
| Namespaced ID | practice.sdl.scheduling.project.execution |
| Version | 1.0.0 |
| Display name | My periodic scheduling execution |
| Author | Your own name |
| License | MIT |
| Description | Owns prepared scheduling inputs and commits my initializer and tick decisions. |

9. On the State canvas, click **Commands → Add command**.
10. Set **Command name** to `initialize`.
11. Click **Import handler bundle** and select your
    `08-initialize.bundle.json` file.
12. Wait for the handler's exact ID/version/digest to appear.

**Expected:** the imported handler makes contract P's Task, Job, Core, Request,
Interval and RunStatus types available to the State editor.

Do not validate this unfinished machine yet. Add its slots, then return to
complete the command bindings.

### 15.1 Declare the owned slots

**Where to go:** the same State editor, **Structure → Ownership & handlers**.

1. Click **Owned state**.
2. Click **Add state slot** once for each row in this table.
3. For each slot, enter its **Slot name**, select its **Type**, and set
   **Restart policy → Durable · preserve on restart**.

| Slot name | Exact type |
| --- | --- |
| tasks | Collection of Task from sdl.scheduling.project |
| cores | Collection of Core from sdl.scheduling.project |
| jobs | Collection of Job from sdl.scheduling.project |
| intervals | Collection of Interval from sdl.scheduling.project |
| request | Record Request from sdl.scheduling.project |
| now | integer |
| status | Record RunStatus from sdl.scheduling.project |

The catalogue writes these as P.Task, P.Job, etc. In the picker, P is the actual
contract `sdl.scheduling.project`; it is not a contract named “P”.

4. Under **Default tasks**, click **Add record to Default tasks** twice.
5. Enter every field:

| Task field | First record | Second record |
| --- | --- | --- |
| taskId | T1 | T2 |
| order | 1 | 2 |
| offset | 0 | 0 |
| wcet | 1 | 3 |
| deadline | 4 | 6 |
| period | 4 | 6 |
| rank | 0 | 0 |
| coreId | 1 | 1 |

6. Under **Default cores**, add one record and enter:

| Core field | Value |
| --- | --- |
| coreId | 1 |
| loadUnits | 9 |

7. Under **Default jobs**, click **Add record to Default jobs** once, then
   click **Remove record 1**. This writes an actual empty Job collection with
   the selected exact type. Changing the slot's Type alone may leave its old
   integer initial value behind, even when the form displays zero rows.
8. Under **Default intervals**, add one record and enter:

| Interval field | Value |
| --- | --- |
| supported | true |
| complete | true |
| requiresSimulation | true |
| coreId | 1 |
| start | 0 |
| end | 12 |
| origin | 0 |
| method | bounded_demonstration |
| reason | bounded_demonstration |

9. Under **Default request**, enter:

| Request field | Value |
| --- | --- |
| algorithm | RM |
| coreCount | 1 |
| heuristic | FF |
| sortOrder | DU |

10. Set **Default now** to `0`.
11. Under **Default status**, enter all eleven fields:

| RunStatus field | Value |
| --- | --- |
| initialized | false |
| stopped | false |
| deadlineMiss | false |
| status | not_initialized |
| exitCode | -1 |
| simulationUsed | false |
| firstMissTime | 0 |
| missCoreId | 0 |
| missTaskId | Empty string |
| missJobNumber | 0 |
| message | initialize before ticking |

For **Default status.missTaskId**, type a temporary character and then delete
it. This creates a real empty-string value rather than leaving that required
field uninitialized. Enter every other zero/false value explicitly as well.

12. Click **Execution limits** on the State canvas.
13. Set **Execution profile** to **Collection processing**.

**Expected:** seven durable slots are present. The default clock is 0, Jobs are
empty, and initialized is false. These defaults define a short diagnostic
scenario. The integrated experiment will later supply its independently
prepared values instead.

If a type is missing, return to **Commands**, select initialize and confirm its
handler was imported. Do not choose a Boolean or a same-shaped record from
another contract.

**STOP:** check all initial fields against the tables. A missing message,
wrong record identity or missing empty collection is a real input error.

### 15.2 Configure both commands and commit mappings

**Where to go:** **Commands** on the State canvas.

Configure initialize first:

1. In **Selected command**, choose `initialize`.
2. Expand **Public command inputs and outputs**.
3. On the first handler import, the studio copies its seven inputs into
   **Caller inputs**. Remove them: click **Remove command input 1** seven
   times, until Caller inputs is empty. You will bind those handler inputs
   from owned state instead.
4. The import also creates seven **Returned outputs**. Find the row named
   `newJobs` and click its **Remove command output** button. Find the row named
   `newStatus` and change its Name to `runStatus`. Keep its exact RunStatus
   type. Do not click Add command output six times: six needed rows already
   remain after these edits.
5. Check that the six remaining names and exact types match this table. Their
   display order can differ; their names and types must agree:

| Output name | Type |
| --- | --- |
| accepted | boolean |
| nextNow | integer |
| runStatus | Record RunStatus from sdl.scheduling.project |
| stopped | boolean |
| complete | boolean |
| reason | string |

6. Under **Decision inputs**, choose the following source in each dropdown:

| Handler input | Source to choose |
| --- | --- |
| tasks | Owned state · tasks |
| cores | Owned state · cores |
| jobs | Owned state · jobs |
| intervals | Owned state · intervals |
| request | Owned state · request |
| now | Owned state · now |
| status | Owned state · status |

7. Set **Acceptance output** to `accepted`.
8. Under **State writes on acceptance**, choose:

| Owned slot | Handler output |
| --- | --- |
| jobs | newJobs |
| now | nextNow |
| status | newStatus |
| tasks | Keep current value |
| cores | Keep current value |
| intervals | Keep current value |
| request | Keep current value |

9. Under **Public returned values**, choose:

| Command output | Handler output |
| --- | --- |
| accepted | accepted |
| nextNow | nextNow |
| runStatus | newStatus |
| stopped | stopped |
| complete | complete |
| reason | reason |

Scroll below those mappings. The removed/renamed ports can leave warnings
**Unresolved returned port: newJobs** and **Unresolved returned port: newStatus**.
Click **Remove unresolved result** for each old name. Keep the new
**Return runStatus → newStatus** mapping from the table.

10. Click **Add command** and set its name to `tick`.
11. Click **Import handler bundle** and select `08-tick.bundle.json`.
12. Repeat steps3–9 for tick, including removing its copied caller inputs,
    removing returned newJobs, renaming newStatus and deleting their old
    unresolved result mappings. It has the same six returned outputs, seven
    owned input bindings and three state writes.
13. Click **Validate** or **File → Validate state machine**.
14. Correct any reported missing source, output or exact type.
15. When valid, click **File → Install state machine**, then
    **File → Export state machine**.
16. Save the exported lock as `09-owner.state.json`.

**Expected:** the machine has exactly two commands, initialize and tick. Both
read the complete owned state; neither accepts a caller-supplied clock or Jobs
collection.

A first missed deadline has accepted=true so that its witness is committed.
A later tick after stopping has accepted=false and keeps the stored witness.
No effects or external calls are needed.

**STOP:** validate the complete machine successfully and keep its exported
lock. A component-workspace export is not this native machine-lock file.

### 15.3 First manual State scenario: initialization and four ticks

**Where to go:** your State editor, **Behavior → Scenario & expectations**.

Use the defaults you entered in §15.1. They already contain the two Tasks,
one Core, diagnostic endpoint12 and fresh status, so you can avoid entering
them a second time.

1. Set **Scenario name** to `First four ticks`.
2. In **Instances & initial overrides**, click **Add state instance**.
3. Set **Instance ID** to `cpuLab` and **Display name** to `My scheduler CPU`.
4. Leave the initial-override checkboxes unchecked when the machine defaults
   match §15.1. If you intentionally changed a default, tick **Override SLOT**
   and enter the corresponding §15.1 values.
5. Under **Ordered steps**, click **Add command step** five times.
6. For each step, choose target instance `cpuLab` and enter:

| Step | Command | Command ID | Expected revision | Failure injection |
| --- | --- | --- | --- | --- |
| 1 | initialize | init | 0 | No injected failure |
| 2 | tick | tick1 | 1 | No injected failure |
| 3 | tick | tick2 | 2 | No injected failure |
| 4 | tick | tick3 | 3 | No injected failure |
| 5 | tick | tick4 | 4 | No injected failure |

There are no caller inputs to fill.

7. Scroll to the final expectations and click **Add expectation for cpuLab**.
8. Set these counters:

| Field | Value |
| --- | --- |
| Expected cpuLab revision | 5 |
| Expected cpuLab receipts | 5 |
| Expected cpuLab effects | 0 |

9. The expectation form initially copies the instance's baseline. Leave
   expected tasks, cores, intervals and request equal to the §15.1 values.
10. Set **Expected cpuLab.now** to `4`.
11. In **Expected cpuLab.jobs**, click **Add record to Expected cpuLab.jobs**
    once. Fill the single expected Job:

| Job field | Value |
| --- | --- |
| taskId | T1 |
| taskOrder | 1 |
| jobNumber | 2 |
| coreId | 1 |
| releaseTime | 4 |
| absoluteDeadline | 8 |
| remainingTime | 1 |
| period | 4 |
| relativeDeadline | 4 |

12. Set **Expected cpuLab.status** to these complete values:

| RunStatus field | Expected value |
| --- | --- |
| initialized | true |
| stopped | false |
| deadlineMiss | false |
| status | running |
| exitCode | -1 |
| simulationUsed | true |
| firstMissTime | 0 |
| missCoreId | 0 |
| missTaskId | Empty string |
| missJobNumber | 0 |
| message | tick committed |

13. Click **Run scenario**.
14. Open **Execution → State evidence** if the run does not open it for you.
15. Confirm the result says the independent final expectations passed.
16. Inspect the five transitions. The first initializes at time0; the next
    four reach times1,2,3,4.
17. Return to **Behavior → Scenario & expectations** and click
    **Export state scenario**. Save `first-four-ticks.scenario.json`.

**Expected:** T1#1 ran during [0,1); T2#1 ran during [1,4) and completed exactly
at time4. The next T1 Job was released at 4 but has not executed yet. It is the
only active Job. Revision and receipt count are both5.

**Why four ticks:** this full reference owner exceeds the finite State
Scenario's aggregate decision-work budget before initialization plus twelve
ticks completes, even with Collection processing. The editor's 64-step count
ceiling does not guarantee that 64 large commands fit.

The twelve-unit trace remains a valid paper or chunked diagnostic:
T1[4,5), idle[5,6), T2[6,8), T1[8,9), T2[9,10), idle[10,12).
It is not an instruction to append twelve ticks to this finite Scenario.

**STOP:** all seven expected slots and the three counters pass. Do not change
the expectation to a just-observed incorrect value to obtain a green result.

### 15.4 Protocol tests

**Where to go:** **Behavior → Scenario & expectations** in your State editor.

Keep your saved `first-four-ticks.scenario.json`. Each exercise below starts by
clicking **Import state scenario** and selecting that file. This restores the
known five-command case; you do not re-enter its initial values.

**Exercise A — replay the original initialization**

1. Import the saved four-tick scenario.
2. Change **Scenario name** to `Replay original initialization`.
3. Click **Add command step** once.
4. Set target `cpuLab`, command `initialize`, Command ID `init` and expected
   revision `0`. Leave Failure injection at **No injected failure**.
5. Keep the final expectations exactly as in the saved four-tick scenario.
6. Click **Run scenario**.
7. Select the last transition in the evidence.

**Expected:** its status is `replayed`. The final owner still has now=4,
revision=5 and receipts=5. The original initialization receipt can report its
original nextNow=0; it does not reset the current owned clock to 0.

**Exercise B — reject a changed request reusing an ID**

1. Import the saved four-tick scenario.
2. Name it `Reject reused ID with changed command`.
3. Add one command step.
4. Set target `cpuLab`, command `tick`, Command ID `init` and expected revision=0.
5. Keep all final expectations unchanged.
6. Run and select the final transition.

**Expected:** `id_conflict`. The reused ID identifies a different request.
The final state, revision=5 and receipts=5 remain unchanged.

**Exercise C — reject a stale revision**

1. Import the saved four-tick scenario.
2. Name it `Reject stale revision`.
3. Add one command step.
4. Set target `cpuLab`, command `tick`, Command ID `staleTick` and expected
   revision=0.
5. Keep all final expectations unchanged.
6. Run and inspect the last transition.

**Expected:** `revision_conflict` because the current revision is 5.
No new work or receipt is committed.

**STOP:** inspect each final transition's actual status as well as the passing
final-state expectation. An unchanged final state alone would not distinguish
replay from an ID or revision conflict.

## 16. Phase L — integrate your models into one executable experiment

**You will finish this phase with:** the generic coordinator calling your own
four preparation roots and your own State machine.

The coordinator supplies stage execution and repetition. You supply the
scheduling components. Use the existing nine-stage shape as scaffolding;
replacing its algorithms remains your work.

**First finish your preparation finalizer in the Calculation editor:**

1. Complete the following construction lessons in order. Use **File → New
   definition** for each, add the lesson's exact ports and canvas nodes, then
   validate and publish it under the shown personal ID.

| Lesson | Your package ID |
| --- | --- |
| [C058](SCHEDULING_PROJECT_COMPONENT_BLUEPRINTS.md#component-c058) | practice.sdl.scheduling.project.analysis-summary-step |
| [C059](SCHEDULING_PROJECT_COMPONENT_BLUEPRINTS.md#component-c059) | practice.sdl.scheduling.project.interval-summary-step |
| [C060](SCHEDULING_PROJECT_COMPONENT_BLUEPRINTS.md#component-c060) | practice.sdl.scheduling.project.count-core-Analysis |
| [C061](SCHEDULING_PROJECT_COMPONENT_BLUEPRINTS.md#component-c061) | practice.sdl.scheduling.project.count-core-Interval |
| [C062](SCHEDULING_PROJECT_COMPONENT_BLUEPRINTS.md#component-c062) | practice.sdl.scheduling.project.summary-structure-step |
| [C063](SCHEDULING_PROJECT_COMPONENT_BLUEPRINTS.md#component-c063) | practice.sdl.scheduling.project.final-preparation-verdict |
| [C064](SCHEDULING_PROJECT_COMPONENT_BLUEPRINTS.md#component-c064) | practice.sdl.scheduling.project.finalize |

2. In your C064 root, open **Execution → Evaluate & test**.
3. Enter its two complete native cases from the construction lesson:
   **Every core has a positive certificate** and **A supported unfinished
   proof proceeds to simulation**. Fill every listed input and expected output.
4. Click **Run definition tests**.
5. When both pass, install and export the finalizer bundle.

**Expected:** every used core needs a valid certificate. A complete interval
plan can request simulation; it is not already a completed simulation proof.

**STOP:** keep your own passing C064 bundle before replacing the finalizer
stage below. This completes the last of the four preparation roots.

### 16.1 Match the stage interfaces

**Where to go:** **Engineering → Simulation → Project experiments → Plan & models**.

1. Click **Export input draft** first if this workbench already contains edits
   you want to preserve.
2. Click **Open scheduling reference** to obtain the known coordinator shape.
3. Click each stage below on **Execution stages**.
4. Read **Exact native model → Inputs / Outputs** in the right inspector.
5. Compare the shown public names/types to the corresponding file you built:

| Stage ID | Displayed responsibility | Your file |
| --- | --- | --- |
| validate | Validate task records and options | Your C008 validation bundle |
| partition | Rank and partition tasks | Your C026 partition bundle |
| analyseCores | Analyse and plan each assigned core | Your C057 per-core bundle |
| finalize | Choose analytical result or simulation | Your C064 finalizer bundle |
| owner | Create the prepared simulation owner | 09-owner.state.json |

6. Check that your State machine's slots are tasks, cores, jobs, intervals,
   request, now and status, and its command names are initialize and tick.

**Expected:** retained stage bindings can use your models without renaming
ports in the coordinator.

**STOP:** do not replace a stage with a raw package or a design-workspace
JSON file. The four pure stages need complete native bundles; owner needs the
native State machine lock.

### 16.2 Replace your four preparation stages

**Where to go:** **Project experiments → Plan & models**.

Complete the following actions for validate first, then repeat for partition,
analyseCores and finalize.

1. Click the stage's rectangle in the graph.
2. In **Exact native model**, click **Replace model**.
3. Choose your own complete bundle for that stage.
4. Wait for the notice **Native model replaced and all retained bindings checked.**
5. Expand **Typed input bindings** and **Output assignments**.
6. Check the exact values in §16.3.
7. Click **Test all component models** under **Reusable models**.
8. Check that the row for your newly replaced root has tests and that they pass.
9. Record that stage's new exact model digest in your learning log.
10. Click **Export input draft** to save this integration checkpoint.

If replacement fails, keep the earlier valid plan and correct the named
missing port, exact type or dependency in your bundle. Re-export the corrected
root and repeat the replacement. Do not repair a wrong Task identity by
choosing a Boolean or a same-shaped record.

**Expected:** your four preparation model IDs use your `practice.` namespace.
A reference stage still present is a remaining integration task.

**STOP:** the validation, partition, analysis and finalizer stages all point
to your exports. Their public-model test rows pass.

### 16.3 Inspect the coordinator's control and State bindings

**Where to go:** click one stage at a time in **Plan & models**.

1. Click `validate`. Expand **Typed input bindings**.
2. For port tasks choose **Input tasks**; for request choose **Input request**.
3. Enable/check **Conditional route** and choose Boolean variable
   `validationProceed`, When true `partition`, When false `endPreparation`.
4. Repeat for the remaining stages using this table. Expand **Output
   assignments** to check each listed experiment variable.

| Stage | Inputs / initial bindings | Output assignments / route |
| --- | --- | --- |
| validate | tasks←Input tasks; request←Input request | validationProceed←proceed; preparationResult←result; branch as step3 |
| partition | tasks←Input tasks; request←Input request | assignedTasks←assignedTasks; cores←cores; hyperperiod←hyperperiod; partitionProceed←proceed; preparationResult←result; true→analyseCores, false→endPreparation |
| analyseCores | tasks←Variable assignedTasks; request←Input request; hyperperiod←Variable hyperperiod; item core comes from cores | Collect analyses←analysis and intervals←interval; next→finalize |
| finalize | analyses←Variable analyses; intervals←Variable intervals | preparationResult←result; preparationProceed←proceed; preparationComplete←complete; simulationRequired←simulationRequired; true→owner, false→endPreparation |
| owner | Prepared assignedTasks, cores, intervals; Input request; empty Jobs; now=0; fresh status | next→initialize |
| initialize | Owner simulation; command initialize; no caller inputs | runStatus←runStatus; simulationNow←nextNow; simulationStopped←stopped; simulationComplete←complete; commandAccepted←accepted; commandReason←reason; next→simulate |
| simulate | Owner simulation; command tick; no caller inputs | Same six assignments; Repeat until simulationStopped; next→endSimulation |

5. On `simulate`, set **Repeat until** to `simulationStopped`. Keep
   **Maximum commands** at `3000000` for the reference-capacity plan.
6. Leave variables not explicitly assigned at **Keep current value**.
7. Click **Export plan**. If form edits changed the plan, exporting validates
   and prepares its exact pin.

**Expected:** a false proceed flag goes to endPreparation. The experiment
repeats tick until your State owner says stopped; it does not run an arbitrary
number of ticks and call that a proof.

Adding/removing stages, changing their kinds, declaring variables and editing
the timeline mapping currently use **Edit complete plan JSON**. There is no
Add stage button. The complete literal bindings and End-stage outputs are in
the [experiment plan blueprint](SCHEDULING_PROJECT_COMPONENT_BLUEPRINTS.md#final-executable-experiment-blueprint).

**STOP:** the plan exports successfully and the displayed exact pin changes
after actual model/binding edits.

### 16.4 Replace your State owner and update timeline provenance

**Where to go:** **Project experiments → Plan & models**.

This order avoids a stale chart reference preventing your owner replacement.

1. Click **Export input draft** to keep the current valid plan.
2. Open your own `08-tick.bundle.json` in a text editor.
3. In its packages list, find package ID
   `practice.sdl.scheduling.project.execute-job-unit`.
4. Copy that lock's package.id, package.version and digest into your learning
   log. These are the execution leaf's identity. Do not use the tick root's digest.
5. Return to **Plan & models** and click **Edit complete plan JSON**.
6. In **Native experiment definition**, find the top-level `timeline` array.
7. Replace the whole array value temporarily with `[]`, leaving the property
   `"timeline": []` and preserving the rest of the definition.
8. Click **Validate & pin plan**.
9. Select **Create the prepared simulation owner** in the stage graph.
10. Click **Replace model** and select `09-owner.state.json`.
11. Wait for the successful replacement notice.
12. Click **Edit complete plan JSON** again to show the current definition.
13. Replace its empty timeline array with the following entry. Substitute the
    three strings from step4 with your actual execution leaf values.

```json
"timeline": [{
  "owner": "simulation",
  "clockSlot": "now",
  "component": {
    "packageId": "practice.sdl.scheduling.project.execute-job-unit",
    "version": "1.0.0",
    "digest": "PASTE_YOUR_ACTUAL_EXECUTION_LEAF_DIGEST"
  },
  "activityOutput": "executed",
  "itemInput": "item",
  "identityFields": ["taskId", "jobNumber"],
  "laneInput": "coreId",
  "startInput": "now",
  "duration": 1,
  "itemSlot": "jobs",
  "releaseField": "releaseTime",
  "deadlineField": "absoluteDeadline",
  "flagSlot": "status.deadlineMiss"
}]
```

This is the timeline property inside the existing full definition, not an
independent JSON file. Keep the surrounding definition's braces and commas.

14. Click **Validate & pin plan**.
15. Click **Test all component models**.
16. Click **Export plan**, then **Export input draft**.
17. Keep both downloads with `09-owner.state.json` and your two handler bundles.

**Expected:** the plan validates with your owner and your own exact execution
leaf. The mapping reads actual execution, release/deadline and miss evidence.

If validation says the component is missing, check that the chosen package is
inside your owner's tick-handler closure. If the plan is valid but bars are
missing later, check that the execution leaf's events were not summarized away.

**STOP:** the owner model and timeline reference both use your recorded exact
identities. A chart still referring to the old reference leaf is unfinished.

### 16.5 Your result contract

**Where to go:** your learning log and the **Runs & evidence** view used in §17.

1. Add these five result meanings to your log.
2. When inspecting a case, read its actual exitCode, complete, simulationUsed
   and reason before interpreting its colour or chart.
3. Keep invalid-input, resource-limit and execution-error results separate.

| Code | Meaning you may claim |
| --- | --- |
| 0 | An applicable positive proof or complete justified simulation |
| 1 | The selected greedy partition/order could not place the Tasks |
| 2 | This course-based catalogue lacks the required applicable theorem |
| 3 | A valid negative analytical proof |
| 4 | A real simulated unfinished deadline |

**Expected:** an operational limit does not become code 2 or code 3. A
mathematically expected negative can pass its independent test.

**STOP:** explain the result's method and scope, not only its numeric code.

### 16.6 Link your finished models back to the responsibility design

**Where to go:** **Engineering → Components → Interface & behavior → Home**.

1. Open **My periodic scheduler**, the design you made in Phase A.
2. Open **Design → Process flow**.
3. Select the **Validate** responsibility.
4. In its canvas inspector, choose **Calculate**, or click **Open responsibility**
   if its calculation already exists.
5. Open **Implement → Inputs & calculations → Calculations**.
6. Open **Component library → Reuse & sharing → Import bundle**.
7. Choose your own C008 validation root bundle.
8. Click **Validate composition**.
9. Open **Component properties** and click **Use calculation interface**.
10. Repeat steps3–9 for Partition, Analyse each core and the finalizer/result
    responsibility, choosing your corresponding root export.
11. For Simulate, select its responsibility and choose **Remember state**.
12. While **Implement** is selected in that contextual owner, click
    **Advanced JSON**.
13. From your exported State lock, copy its raw `machine` object, excluding the
    outer `{machine,digest}` wrapper. Paste it into the machine source.
14. Click **Validate & apply State JSON**.
15. Return to the project root and click **Check design**.
16. Inspect the remaining placeholders and route labels. Identify file import
    and evidence display as platform boundaries; do not imply that unresolved
    cards execute algorithms.
17. Click **Document → Export workspace**.

**Expected:** your planning responsibilities now reference the models you
actually constructed. Your per-core analysis root includes interval planning;
record that relationship rather than adding an unimplemented second planner.

Use **Design → Value connections** to show public typed values between owned
parts when their public boundaries are defined. A mixed design hierarchy with
State does not execute the whole scheduler through the pure component
evaluator. Your actual final execution is the exact Project experiments plan.

**STOP:** keep this updated design export alongside the plan and native files.
They explain one project from intent through executable evidence.

## 17. Phase M — run your experiments with little repeated entry

**You will finish this phase with:** saved outcomes from your models, first
for a small case and then for the required matrix.

### 17.1 Keep three levels of tests

**Where to go:** your learning log, your native Calculation editor and
**Project experiments → Plan & models**.

1. In a helper's native editor, retain its few discriminating definition tests
   before you publish it.
2. For each of your six public calculation roots, enter its complete native
   cases from the construction catalogue.
3. In **Plan & models**, click **Test all component models** after replacing
   those roots and the owner.
4. Read each model row. Correct any failed case; add tests to an unverified root.
5. Run the nested response-time component's tests once in its own native editor:
   [C044](SCHEDULING_PROJECT_COMPONENT_BLUEPRINTS.md#component-c044).

**Expected:** the reference catalogue contains29 complete vectors:17 cases on
the six public roots and12 on the nested C044 RTA root. Test all component
models runs the public roots represented in the plan; it does not recursively
run every helper's separate test list.

After an installed helper changes, repin/re-export its enclosing root before
replacing that root in the plan. An old saved suite retains its old exact pin.

**STOP:** every public model row is verified and passing. “Unverified” is not
a successful test result.

### 17.2 Import once

**Where to go:** **Project experiments → Datasets & matrix**.

1. Click **Use supplied task sets**.
2. Wait for the message that60 supplied datasets were loaded.
3. In the list, click the filename
   `tests/synchronous/constrained/taskset-7` to preview its typed rows.
4. Confirm the Task fields have generated IDs T1/T2 and original orders1/2,
   with the following timing values:

| Task | offset | wcet | deadline | period |
| --- | --- | --- | --- | --- |
| T1 | 0 | 1 | 1 | 5 |
| T2 | 0 | 3 | 3 | 5 |

5. Click **Use reference expectations**.
6. Confirm the interface reports4,320 input-hash expectations loaded.
7. Click **Export input draft** to save the plan, datasets, expectations and axes.

If using the supplied ZIP instead, click **Import delimited file or ZIP** and
choose it. Each member becomes a typed dataset under the configured O;C;D;T
mapping. Do not enter60 separate native fixtures.

**Expected:** the same exact primary contract P lets the supplied expectations
match your unchanged typed input values even though your model pins differ.

**STOP:** preview the timing fields, not just a filename. Some archive folder
names do not match the numerical deadline class.

### 17.3 Grow the campaign gradually

**Where to go:** **Datasets & matrix**.

Run the first three-policy exercise:

1. Click **Clear selection**.
2. In **Find datasets**, enter `synchronous/constrained/taskset-7`.
3. Tick only the exact checkbox
   `tests/synchronous/constrained/taskset-7`. The search also matches the word
   “asynchronous”; leave that other path unchecked.
4. Under **Matrix preset**, choose **One core · three policies**.
5. Click **Apply matrix preset**.
6. Check the preview: **3 selected**. It can still show180 cases as the
   all-dataset total when the full list remains imported.
7. Set **Suite name** to `My first three-policy check`.
8. Click **Run selected datasets**.
9. Wait in **Runs & evidence** until all three cases are terminal.
10. Expand that dataset's case group and compare:

| Policy | Normal result for the catalogue construction | Why |
| --- | --- | --- |
| RM | code 3 | Exact synchronous RTA proves a negative result |
| DM | code 3 | The same exact negative proof applies |
| EDF | code 4, firstMissTime3 | T2#1 still needs one unit at its absolute deadline3 |

11. Confirm that each case says **Expectations passed**.
12. Click **Inspect** for the code 4 case. Confirm its runStatus/request show EDF,
    firstMissTime3 and the actual unfinished Job.

Then run all 180 one-core cases:

13. Return to **Datasets & matrix**.
14. Clear the search and click **Select all**.
15. Keep **One core · three policies**, then click **Apply matrix preset**.
16. Check the preview is 180 selected cases.
17. Name the suite `My one-core acceptance` and click **Run selected datasets**.
18. Wait for all 180 terminal results. Inspect failed or incomplete rows before
    running a larger matrix.

Then check multicore combinations:

19. Return to **Datasets & matrix** with all 60 files selected.
20. Choose **Two-core partition matrix → Apply matrix preset**.
21. Check the preview is 1,440 selected cases; name and run the suite.
22. After its cases are accounted for, choose **Full 1/2/4-core matrix → Apply
    matrix preset**.
23. Check4,320 selected cases; name the suite `My full scheduling acceptance`
    and run it.
24. Export the suite from **Runs & evidence**.

**Expected:** each case has its own actual result. A passed expected negative
or unsupported outcome is a successful test; it is not a positive
schedulability result.

To pause, resume or cancel a campaign, open its saved suite in **Runs &
evidence** and use **Pause suite**, **Resume suite** or **Cancel unfinished
cases**. Completed evidence is retained. **Rerun failed** and **Rerun incomplete**
use that suite's original pin and inputs. After editing a model, submit a new
suite from the edited plan instead.

**STOP:** every case is passed, explicitly unsupported, failed for
investigation, or operationally incomplete. Do not count missing evidence as
success.

### 17.4 Long execution

**Where to go:** **Datasets & matrix** using your integrated plan.

1. Click **Clear selection**.
2. In **Find datasets**, enter `asynchronous/constrained/taskset-6`.
3. Select its exact supplied path.
4. Choose **One core · three policies → Apply matrix preset**.
5. Confirm3 selected cases.
6. Keep the supplied independent expectations loaded.
7. Name the suite `My long offset scheduling witness`.
8. Click **Run selected datasets**.
9. In **Runs & evidence**, wait until the cases finish, then Inspect each:

| Policy | Independent expected miss time | Missed Job |
| --- | --- | --- |
| RM | 77 | T1#3 |
| DM | 77 | T1#3 |
| EDF | 158 | T1#6 |

10. In an inspected run, expand **Current variables and owned state**. Check
    the saved owner revision, receipt count and actual stopping clock.
11. Load the later evidence pages to reach the final tick and its miss marker.
12. Export one complete run.

**Expected:** the runner has repeated and checkpointed the commands itself.
You did not add158 steps to a finite State Scenario. A continued chunk retains
the whole owner, baseline, revisions and receipt journal; it does not recreate
one current Job per Task from the clock alone.

The included reference campaign also has a successful actually simulated
endpoint of 1211. Use the campaign evidence for long-run coverage; no manual
1,211-step Scenario is required.

**STOP:** identify the real unfinished Job at the miss boundary and confirm
that no CPU execution occurred after the stopping time.

### 17.5 Add your own course-derived dataset and independent expectation

**Where to go:** a plain text editor, then **Datasets & matrix**.

Use System 108 from the next section:

1. Before running, write this expected conclusion in your learning log:
   “RM feasible; response bounds1,3,4,14 meet D. Expected complete=true,
   exitCode0.”
2. Create a plain text file named `course-system108.txt`.
3. Paste exactly these four rows and save:

```text
0;1;5;5
0;2;8;8
0;1;10;10
0;5;20;20
```

4. Click **Import delimited file or ZIP** and choose that file.
5. Select only this dataset.
6. Under common inputs set request.coreCount=1, heuristicFF and sortOrderDU.
7. In the `request.algorithm` axis, retain one value `RM`. Use the corresponding
   **Remove value** buttons to remove DM and EDF for this first case.
8. Check that the preview is 1 selected case.
9. Name the suite `System 108 input identity` and click **Run selected datasets**.
10. If this input has no matching expectation, it is correctly **Unverified**.
    Inspect it and click **Export run**.
11. Open that exported JSON. Copy `run.checkpoint.inputDigest`. This copies an
    input identity, not an observed answer.
12. Create `course-system108.expectations.json`. Paste the following and replace
    its key with the actual64-character digest:

```json
{
  "PASTE_THE_ACTUAL_INPUT_DIGEST_HERE": {
    "outputs": {
      "complete": {"type": "boolean", "boolean": true},
      "exitCode": {"type": "integer", "integer": 0}
    }
  }
}
```

13. Click **Import expectations JSON** and choose that file.
14. Set Suite name `My independently verified System 108`.
15. Submit a new suite from the same plan/inputs.
16. Confirm **Expectations passed**.
17. Click **Export input draft**. Keep it with the dataset and expectation file.

**Expected:** the expected value came from the course calculation in step1,
before you read the run's output. Package-pin changes can reuse this expectation
when the actual typed inputs and primary Data identity remain unchanged.

For known negative verdicts that can validly be proved analytically or by
simulation, the format also supports an `anyOf` list for exitCode3/4.
Use your small native tests for precise route and whole-state assertions.
There is no graphical per-case batch-expectation editor; the expectation JSON
is data configuration, not a scheduling program.

**STOP:** retain the mathematical derivation beside the expectation file.
Do not use a model's observed answer as its own independent oracle.

## 18. Course exercises to explain rather than merely reproduce

Use the following lessons after your integrated plan passes its small cases.
You will create a small input file once, record a paper expectation, import
it, and reuse the saved input draft when retesting.

### 18.1 System 108 — a sufficient bound fails while exact RTA passes

**Course:** §15.1, printed p.111 / PDF p.123.

**Where to go:** your learning log, then the §17.5 import/expectation workflow.

1. Use the exact `course-system108.txt` rows from §17.5.
2. In the log, calculate utilization:

```text
U = 1/5 + 2/8 + 1/10 + 5/20 = 4/5 = 0.8
```

3. Write the four-Task Liu–Layland sufficient bound, approximately0.756828.
   Record its conclusion as **inconclusive**, because U exceeds that sufficient
   positive threshold.
4. Calculate fixed-priority responses in RM order T1,T2,T3,T4. Write
   `1,3,4,14`.
5. For the fourth Task, write each recurrence value:
   `5→9→12→14→14`.
6. Compare each response to its Task deadline.
7. Run the saved System 108 dataset under RM with one core.
8. Inspect the analytical result.

**Expected:** complete=true, exitCode0. Under the construction in this guide,
analysis proves it without simulation. H is 40; the first busy period is 14.
Neither number requires a normal analytical-only run to draw CPU bars.

**STOP:** explain why failure of the sufficient utilization bound did not
justify exitCode3.

### 18.2 System 110 — DM uses D, not T

**Course:** §15.2, printed p.112 / PDF p.124.

**Where to go:** your plain text editor, learning log and **Datasets & matrix**.

1. Create `course-system110.txt` with:

```text
0;1;5;5
0;2;4;8
0;1;3;10
0;5;15;20
```

2. Write the DM order `T3,T2,T1,T4`, using relative deadlines3,4,5,15.
3. Write the independently computed responses in that order: `1,3,4,14`.
4. Import the file and select only it.
5. Set one core and retain only `DM` in the algorithm axis.
6. Run it using §17.5 to obtain its input digest and attach the independently
   expected complete=true, exitCode0.
7. Inspect its per-core analytical reason and export the passing run.

**Expected:** DM is feasible. The smallest completed applicable FTP simulation
candidate here is min(Dmax=15,B=14)=14, but the normal analytical proof can decide
the request before simulation. Its original row order stays1,2,3,4; its scheduler
priority order is T3,T2,T1,T4.

**STOP:** point to the relative-deadline comparison in your selector and explain
why utilization rank is a different ordering.

### 18.3 System 112 — arbitrary deadlines

**Course:** §15.3, printed p.113 / PDF p.125.

**Where to go:** your text editor, then **Datasets & matrix**.

1. Create `course-system112.txt`:

```text
0;1;5;5
0;2;4;8
0;1;15;10
0;5;22;20
```

2. In the log, mark the Tasks with D>T.
3. Compute the busy recurrence `9→12→14→14`.
4. Write the expected RM route: a synchronous arbitrary-deadline first-busy-period
   simulation through 14, not first-job-only constrained RTA.
5. Import/select this file. Set one core and algorithm `RM`.
6. Attach complete=true, exitCode0 as an independent custom expectation using
   §17.5.
7. Run and inspect its Interval and execution evidence.
8. Load the final evidence page and confirm the bound was completed without a miss.

**Expected:** the catalogue construction chooses B=14 under the applicable
synchronous FTP theorem. Active Jobs retain separate jobNumber values.
An EDF implementation may use its separately justified positive envelope;
do not assume every policy must take the same decision route.

**STOP:** identify the theorem supporting a finite positive result for the
infinite periodic system.

### 18.4 System 113 — use the declared priority policy

**Course:** §15.4, printed p.113 / PDF p.125.

**Where to go:** your learning log and your per-core calculation in the native
Calculation editor.

1. Record these Task rows:

```text
10;1;2;3
5;2;5;5
0;3;10;15
```

2. Specify the tested priority policy as `RM` or `DM`. For these rows both give
   T1,T2,T3.
3. Write H=15 and Omax=10.
4. Calculate the priority-ordered S values:

| Value | Calculation | Result |
| --- | --- | --- |
| S1 | O1 | 10 |
| S2 | 5+ceil(max(10−5,0)/5)×5 | 10 |
| S3 | 0+ceil(max(10−0,0)/15)×15 | 15 |

5. Compare Sn+H=30 with Omax+2H40; write the chosen candidate30.
6. In your per-core root's **Execution → Evaluate & test**, add a native case
   named `System 113 priority-ordered interval`.
7. Enter all three Tasks assigned to core 1 with order1,2,3 and rank0. Set the
   Request to RM, coreCount=1, FF, DU; set Core to coreId=1/loadUnits=14 and
   hyperperiod=15.
8. Fill the expected Analysis as inconclusive/complete=false, with coreId=1,
   taskOrder=0, responseTime=0, iterations=0 and reason `simulation_required`.
9. Fill the expected Interval with supported=true, complete=true,
   requiresSimulation=true, coreId=1, start=0, end=30, origin=0,
   method `ftp_asynchronous_periodic` and reason `simulation_required`.
10. Set the public expected complete output to true.
11. Run definition tests.

**Expected:** the interval's endpoint is 30. This native case checks planning;
it does not claim that an interval record alone is an already completed
simulation.

The course section also studies Audsley priority assignment. Its resulting
priorities are not automatically RM/DM. Keep the chosen priority order in
your test description.

**STOP:** explain why Sn must follow the actual scheduler priority order.

### 18.5 Systems115/116 — check the premise first

**Course:** §15.5, printed p.114 / PDF p.126.

**Where to go:** your text editor and learning log, then **Datasets & matrix**.

1. Create `course-system115.txt` with:

```text
1;1;2;2
2;2;4;8
3;1;3;4
4;5;15;16
```

2. Create `course-system116.txt` with:

```text
1;1;5;2
2;2;15;8
3;1;3;4
4;5;15;16
```

3. For each file, write the same utilization calculation:
   `1/2+2/8+1/4+5/16=21/16>1`.
4. Record the independent expectation: one core, EDF, complete=true, exitCode3,
   simulationUsed=false.
5. Import one file, retain EDF only, and use §17.5 to attach its own expectation.
6. Run it, then repeat for the other file.
7. Inspect each result's analytical reason.

**Expected:** overload is rejected before simulation. Corollary 63's simple
Omax+2H bound has premise U≤1, which fails here. A short no-miss prefix could
not override the overload proof.

**STOP:** identify the failed theorem premise before computing a proposed
positive interval.

## 19. Draw and inspect the actual execution

**Where to go:** **Project experiments → Runs & evidence**.

Use the EDF miss at 3 or the longer EDF miss at 158 from §17, so there is actual
simulation evidence to draw.

1. In **Saved suites**, select the suite you want to inspect.
2. Expand its dataset group.
3. Click **Inspect** for the intended case.
4. Read complete, exitCode, simulationUsed, firstMissTime and reason first.
5. Scroll to **Recorded activities**.
6. Click **Load next evidence page** until the relevant final transition is
   loaded. The view states how many transitions are currently loaded.
7. Find the task-colour legend, CPU lane and red miss marker.
8. Hover a coloured bar to read its full Job identity and [start,end) time.
9. Click that bar. Inspect the selected transition's assignments, changed State
   and receipt below the chart.
10. Expand **Exact transition JSON** if you need the original recorded values.
11. Click **Export visible timeline SVG**.
12. Click **Export run** separately for the full model, inputs and chunked evidence.
13. Save both downloads with the suite's exported summary.

**Expected:** the short EDF fixture shows T1[0,1), T2[1,3), then a miss at 3.
The long fixture shows the real miss at 158 after its later pages are loaded.
An analytical-only result has proof evidence without fabricated CPU bars.

**Course diagram convention:** §2.5.2, printed pp.13–14 / PDF pp.25–26, labels
occupied units. SDL uses half-open spans: units3 and4 occupy [3,5). A bar at t
lasting one unit is [t,t+1). Completion at a Job's deadline is on time.

If the chart is empty, first check simulationUsed. If it is true, check that
you loaded execution transitions and that §16.4 pins the exact visible execution
leaf in your owner's handler closure. Do not redraw missing execution by hand.

**STOP:** every chart you keep identifies its real saved run and loaded
evidence window. A partial visible chart does not prove that the full run
completed.

## 20. Final project gate and handoff

### 20.1 Authoring completeness

**Where to go:** your exported phase folder, learning log and **Plan & models**.

1. Open your final experiment input draft in Project experiments.
2. Click each of the four preparation stages and record its exact root ID,
   version and digest.
3. Click owner and compare its machine identity to your own exported lock.
4. Open that lock's two handlers and compare their transitive package lists
   with your `C-number → my ID/version/digest` map.
5. Mark every scheduling helper as either authored by you or explicitly reused.
6. Check the final timeline entry against your recorded execution leaf.
7. Return to the responsibility design and export its latest document.

Tick these boxes only after those checks:

- [ ] All four preparation roots and both handlers are my models.
- [ ] Any remaining reused algorithm is clearly declared.
- [ ] My data keys, assumption list and theorem scopes are documented.
- [ ] The design points to the same native models that the experiment executes.
- [ ] The timeline uses my own correct execution-leaf pin.

**Expected:** a renamed root with unchanged reference children remains declared
as a mixed implementation. The generic runner, primitive operations and unchanged
Data locks can remain shared tools.

**STOP:** your final package list agrees with your learning log.

### 20.2 Evidence completeness

**Where to go:** **Runs & evidence** and the native model test views.

1. Open the suite that tested your final plan pin.
2. Confirm the requested180/1,440/4,320 cases are accounted for.
3. Inspect every failed/incomplete/unsupported group and record the reason.
4. Open representative cases for a positive proof, analytical negative,
   simulated miss, overlap and a long continued run.
5. Export the suite summary and those selected full runs.
6. Export at least one actual execution SVG.
7. Retain the small native fixtures covering ties, zero work, partition failure,
   invalid input, exact deadline, endpoint freezing and protocol conflicts.
8. Recheck that saved evidence points to the same final pins from §20.1.

**Expected:** each positive claim has a complete applicable certificate.
Unsupported scope and resource limitations stay visible. Expected rejections
may have passing independent tests.

**STOP:** leave untested, incomplete or unexplained rows visibly unfinished.

### 20.3 Your explanation/report outline

**Where to go:** a new plain text or Markdown document named `explanation.md`
inside your export folder.

1. Add heading **Model and assumptions**. State O/C/D/T, Task versus Job,
   discrete time, independence, zero preemption cost, WCET, identical cores
   and permanent partitioning. Add the course section/page beside each.
2. Add heading **Component design**. List your public roots and explain the
   responsibility of each. Include your own responsibility diagram.
3. Add heading **Algorithms and theory**. Give priority keys/ties, all four
   partition heuristics, RTA scope and the feasibility table.
4. Add heading **Evidence**. Insert a representative saved case ID/pin for each
   result path, the overlap snapshot and a real miss chart.
5. Add heading **Limits and remaining work**. Distinguish operational bounds
   from theory limitations and list any remaining uncompleted phase.
6. Review the assignment's later code/CLI/PDF submission requirements
   separately. This guide completes the engineering model and experiments;
   a later runtime adapter must preserve their interfaces and assumptions.

**Expected:** you can explain why each result is justified, using your own
components and saved evidence rather than a screenshot alone.

**STOP:** another reader can find the exact model and run behind each claim.

### 20.4 Questions for your own final review

**Where to go:** your explanation, course PDF and saved models.

1. Answer each question below in one or two sentences.
2. For each answer, add the relevant course page and the component or case
   where you demonstrated it.
3. Reopen the named model/evidence if you cannot yet explain the answer.

| Question | What your answer must distinguish |
| --- | --- |
| Why is DM's key relative and EDF's absolute? | Task priority versus one Job's deadline |
| Why can an asynchronous RTA envelope fail while the real schedule succeeds? | A sufficient envelope versus an exact actual-offset negative |
| Why does utilization1 packing not prove RM feasibility? | Admission versus local scheduling |
| Why does another core's period not change my core's bound? | Global load denominator versus local H |
| Why does a twelve-tick diagnostic not prove lifetime feasibility? | Observation versus applicable theorem |
| Why can two Jobs share taskId? | Recurring Task versus composite Job identity |
| What proves the experiment used my model? | Exact recorded root/handler/leaf pins |
| What changes if I add I/O waits or switching cost? | The assumptions behind the borrowed theorem |

**Final stop:** you have constructed the models, independently tested them,
run the integrated project and explained the assumptions. Keep the exported
files and evidence together before beginning a later code implementation.
