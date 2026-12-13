The JSON files are independent regression references, not scheduler outputs.

`single_core_verdicts.json` retains 180 native scheduling-oracle verdicts and
first-miss times for the 60 supplied task files. A mathematical verdict can be
known to the oracle while remaining outside the project's supported finite
simulation theorem; the project then reports code 2.

`project_expectations.json` contains 4,320 course-scoped requests: all 60 files,
RM/DM/EDF, 1/2/4 cores, FF/NF/BF/WF and DU/IU. Each permitted-code list contains
either one exact result, or `[3, 4]` for an infeasible schedule: an analytical
negative and a first observed miss both demonstrate failure. Packing and
analytical reference decisions used exact integer arithmetic. Unknown supported
cases were decided by an independent event scheduler using per-core finite
intervals. True asynchronous arbitrary-deadline fixed-task-priority cases are
unsupported unless a direct mathematical negative already resolves them.

The references were created by the project's pre-existing independent test
oracles before the standalone Python implementation. The 4,320 original typed
input hashes were matched exactly once and converted to readable keys
`core-count/heuristic/order`; only this portable JSON is needed at runtime. No
SDL STUDIO code, installed components, application state, or network connection
is used by the standalone tests.

The Python suite additionally includes an independent unit-tick oracle and
exact rational partitioner for seeded randomized checks. These do not call the
production scheduler's priority, simulation, or partition helpers.
