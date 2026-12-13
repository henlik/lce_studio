`scheduling-project-tasksets.json` transcribes all 60 supplied task files. Each
row is `[offset, wcet, relativeDeadline, period]`; IDs and priority ties follow
original row order. No test reads files from a developer's Downloads folder.

`scheduling-project-verdicts.json` records independent one-core expected
verdicts and first-miss times. These were obtained with an event-driven oracle
that retains overlapping jobs and proves positive cases by exact normalized
state repetition. A separate unit-tick implementation checked all 180 prefixes
through time 2000. These references are independent of the portable component
graphs; fixture-specific repetition is not a general course feasibility bound.
