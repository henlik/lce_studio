# Periodic scheduling project — independent Python and Jupyter edition

This folder contains the code part of the INFO-F-404 scheduling project: RM, DM and EDF, permanent multiprocessor partitioning, analytical checks, bounded feasibility simulation and Gantt diagrams. It runs independently of SDL STUDIO, Docker, a database or an internet connection after notebook dependencies have been installed.

**Author:** fill in your name and student ID before submission.

## Start here

1. Copy or extract the **whole `scheduling_project` folder** to your preferred location. Keep the notebook, Python files and `tests` folder together.
2. Open a terminal in that folder. Check that `python3 --version` reports **Python 3.9 or later**.
3. Run the independent checks, which need only Python's standard library:

   ```sh
   python3 -m unittest -v test_scheduler
   ```

4. Run a supplied task set through the required command-line interface:

   ```sh
   ./project tests/synchronous/implicit/taskset-0 -a rm
   ```

   If an archive extractor removed executable permissions, run `chmod +x project`, or use `python3 cli.py` in place of `./project`.
5. Open the notebook as described below. Run its cells from top to bottom before changing inputs.

The notebook explains the model, algorithms and experiments and contains the scheduler code directly. The command-line program uses `scheduler.py`. Both implementations are delivered together so the notebook can be read and rerun interactively while the assignment's required terminal interface remains available.

## Open and use the notebook

Create a virtual environment **inside your extracted project folder**:

```sh
python3 -m venv .venv
source .venv/bin/activate
python -m pip install -r requirements.txt
python -m jupyter lab scheduling_project.ipynb
```

On Windows, activate with `.venv\Scripts\activate` instead. In JupyterLab, choose **Kernel → Restart Kernel and Run All Cells**. The notebook uses relative paths; launch Jupyter from this folder so `tests/`, `evidence/` and `exports/` resolve correctly. Select the environment's Python kernel if Jupyter prompts you.

For your first changes, edit the small task text and algorithm choices in the experiment cells, then rerun the affected cells. The supplied dataset section processes the 60 task files copied from `tests (1).zip`. The notebook also demonstrates diagnostic traces, multiprocessor partitions and the distinction between a proof and a finite execution.

The requirements install JupyterLab, a Python kernel and notebook execution support. The scheduler, unit tests, JSON export and SVG chart writer use only the Python standard library; Matplotlib is unnecessary. For terminal-only use, skip the virtual environment and dependency installation.

## Task-file format

Each nonempty row contains four nonnegative/positive **integers**, separated by semicolons, in this order:

```text
offset;wcet;deadline;period
```

For example, save this as `my_tasks.txt`:

```text
0;1;4;4
0;3;6;6
```

This defines T1 with one execution unit every four units, and T2 with three execution units every six units. Offset and WCET may be zero; deadline and period must be strictly positive. Do not add a header. Task IDs T1, T2, … follow file row order. Times are abstract integer CPU-time units, not wall-clock milliseconds.

The input model assumes independent periodic tasks on identical unit-speed cores, full preemption, hard deadlines and zero scheduling/context-switch cost. It does not model I/O, blocking, dependencies or processor migration. See [THEORY.md](THEORY.md) for the mathematical assumptions and theorem scopes.

## Command-line interface

```text
./project <task_file> -a rm|dm|edf [-m <positive integer>] [-h ff|nf|bf|wf] [-s du|iu]
```

| Option | Meaning | Default |
|---|---|---|
| `-a` | RM, DM or EDF policy | Required |
| `-m` | Number of identical cores | `1` |
| `-h` | First Fit, Next Fit, Best Fit or Worst Fit | `ff` |
| `-s` | Decreasing or increasing task utilization | `du` |
| `--help` | Display usage | — |

Here `-h` selects a partition heuristic, as the assignment requires. Use the long form `--help` for help.

Examples:

```sh
./project my_tasks.txt -a rm
./project my_tasks.txt -a dm -m 2 -h bf -s du
./project tests/asynchronous/arbitrary/taskset-0 -a edf -m 2 -h ff -s iu
```

With one core, the task set goes directly to uniprocessor analysis. With multiple cores, the selected heuristic packs tasks into cores at exact utilization capacity 1; each resulting core is then checked under the requested policy. A successful placement alone does not certify RM or DM schedulability.

Optional extensions:

| Option | Purpose |
|---|---|
| `--json result.json` | Write a machine-readable result and the analytical/interval evidence. |
| `--trace` | Retain execution segments and event markers in the result. |
| `--plot execution.svg` | Write a portable SVG Gantt diagram; enables retained trace data. |
| `--diagnostic-horizon N` | Run a finite trace to time N rather than claim a lifetime certificate. |
| `--max-events N` | Bound simulation work; default 2,000,000. |
| `--max-analysis-iterations N` | Bound analytical fixed-point work; default 100,000. |

A normal run can finish analytically without producing execution bars. To see the example's execution even when analysis already proves it feasible, request an explicit diagnostic:

```sh
./project my_tasks.txt -a rm --diagnostic-horizon 12 --plot exports/my_rm.svg --json exports/my_rm.json
```

**A no-miss diagnostic returns exit 5, not 0.** It is a finite witness, not a theorem covering all future releases. Its JSON `complete` field is false for lifetime certification. A real miss found during a diagnostic still returns 4. Opening the SVG in a browser shows each core's execution, releases and any first deadline miss. Bars use half-open intervals: a bar ending at a deadline completes on time.

## Interpret results correctly

| Exit | Meaning |
|---:|---|
| `0` | Every used core has a valid schedulability certificate. |
| `1` | The chosen greedy partition/order could not fit the tasks. |
| `2` | The task-model/policy combination lacks an implemented justified feasibility interval. |
| `3` | An analytical test proves infeasibility. |
| `4` | Simulation found an unfinished job at its deadline. |
| `5` | Operational/incomplete result: invalid input, resource limit, or a no-miss finite diagnostic. |

Codes **0–4** implement the assignment's meanings. Code **5** is an explicit extension so an execution limit or invalid invocation cannot be mistaken for a mathematical answer. On Unix shells, inspect the last process status with `echo $?` immediately after running the program.

A failed *sufficient* positive test is inconclusive; the program continues to a justified interval when one is available. Unequal-offset RM/DM with arbitrary deadlines is explicitly unsupported when direct analysis cannot decide it: the supplied course does not give the needed general FTP interval. EDF supports that category through its justified interval under the required utilization premise.

Large integer periods can yield a very large least common multiple. Task and job counts have no SDL STUDIO-specific fixed capacity. The published work limits guard actual computation and produce an explicit incomplete outcome when reached. Increasing a limit authorizes more computation; it does not add a theorem or convert a partial run into a proof.

## Files and reproducibility

| File/directory | Purpose |
|---|---|
| `scheduling_project.ipynb` | Explanations, embedded scheduler source, experiments and executed output. |
| `scheduler.py` | Reusable standard-library scheduling engine. |
| `project`, `cli.py` | Required executable entry point and argument handling. |
| `plotting.py` | Standard-library SVG Gantt chart writer. |
| `experiments.py` | Reproduce the complete 4,320-request campaign and evidence exports. |
| `test_scheduler.py` | Automated checks, including independent scheduling comparisons. |
| `tests/` | All 60 supplied semicolon task files. |
| `testdata/` | Fixed expected classifications and verdicts used by the checks. |
| `requirements.txt` | Optional notebook dependencies. |
| `THEORY.md` | Assumptions, proofs used, feasibility matrix and course references. |
| `evidence/` | Recorded verification and experiment results. |
| `exports/` | Generated SVG diagrams and JSON results. |

Before relying on a result, rerun the tests and **Restart Kernel and Run All Cells**. Results depend only on task rows and explicit parameters; task ordering, policy ties and heuristic ties are deterministic. Exact integer arithmetic and rational utilization comparisons avoid floating-point admission errors.

The delivered automated suite checks all 60 files across 4,320 policy/core/heuristic/order requests, compares 180 uniprocessor verdict references, and compares seeded execution traces with an independent unit-tick simulator. It also checks parsing, exact partitioning, theorem boundaries, overlapping jobs, deadline endpoints and explicit resource limits. See the source and recorded evidence for the detailed assertions.

The executed notebook's complete campaign produced these observed results, with **4,320/4,320 reference comparisons passing**:

| Exit | Observed requests | Interpretation |
|---:|---:|---|
| `0` | 3,228 | Certified feasible for the requested policy and partition. |
| `2` | 378 | Unsupported course proof scope; neither a feasible nor an infeasible verdict. |
| `3` | 327 | Infeasibility proved analytically. |
| `4` | 387 | Infeasibility witnessed by a simulated miss. |

This grid uses core counts 1, 2 and 4, all three algorithms, four heuristics and two utilization orders for each supplied file. It has no exit-1 or exit-5 results; separate examples and tests exercise partition failure and explicit incomplete limits. These are counts of parameterized requests, not counts of distinct task sets. Reproduce the campaign without Jupyter using:

```sh
python3 experiments.py
```

Inspect `evidence/validation_summary.json` for the counts, `evidence/all_project_results.csv` for every request, and `evidence/input_sha256.json` for the original input checksums. The supplied folder labels are preserved, but task classification is computed from the rows; some labels do not describe the actual deadline category. Execution charts in `exports/` record real simulated spans. Diagnostic charts remain finite witnesses even when a separate normal result certifies feasibility.

Useful checks before the oral defense:

- Explain why RM uses period, DM uses relative deadline and EDF uses each job's absolute deadline.
- Explain why a second job cannot overwrite an unfinished earlier job of the same task.
- Identify the theorem behind each core's interval or analytical verdict.
- Explain why no miss in an arbitrary twelve-tick trace is insufficient for exit 0.
- Explain why a completed job at exactly its deadline is on time.
- Distinguish partition failure, infeasibility, unsupported scope and a resource limit.

## Prepare the hand-in

The user requested the **code part**. The assignment also requires a **separate PDF report**; this folder does not claim to replace it. Use these materials to write a short project description (the brief limits that description to three pages), a user guide and the justification of design choices. Verify the current course submission instructions and your own deadline before uploading.

Check that the final archive includes the notebook, all Python source, executable wrapper, 60 task files, tests and their `testdata`, requirements, this guide, the theory notes and reproducible result evidence. Add your completed PDF report and author/student ID. Exclude `.git`, `.venv`, editor files, `__pycache__` and notebook checkpoints. Test the archive after extracting it into a fresh folder.

AI assistance was used to prepare this implementation and its documentation. Review and adapt the code and explanations so you can defend the actual algorithms and theorem assumptions yourself; disclose assistance according to the course's current instructions.
