"""Independent regression tests for the standalone scheduling assignment.

Run ``python3 -m unittest -v test_scheduler`` from this directory.  The small
unit-tick oracle below deliberately does not use scheduler implementation
helpers.  The supplied-file expectations were generated independently before
this Python implementation and are checked in as ordinary JSON fixtures.
"""

import json
import random
import tempfile
import unittest
from collections import Counter
from fractions import Fraction
from pathlib import Path

from scheduler import (
    Job, Limits, Request, Task, job_priority, parse_task_file, parse_task_text,
    partition_tasks, plan_core, response_time_analysis, run_project,
    simulate_diagnostic,
)


HERE = Path(__file__).resolve().parent
POLICIES = ("RM", "DM", "EDF")
HEURISTICS = ("FF", "NF", "BF", "WF")
ORDERS = ("DU", "IU")


def tasks_from_rows(rows):
    return [Task("T%d" % (i + 1), i + 1, *row)
            for i, row in enumerate(rows)]


def independent_partition(tasks, cores, heuristic, sort_order):
    """Exact rational bin packing, including Next Fit's closed-bin rule."""
    if cores == 1:
        return {t.task_id: 1 for t in tasks}, None
    ordered = sorted(tasks, key=lambda t: (
        -Fraction(t.wcet, t.period) if sort_order == "DU"
        else Fraction(t.wcet, t.period), t.order))
    # Only the number of nonempty/used cores can matter, even for m=10**9.
    loads = [Fraction(0) for _ in range(min(cores, max(1, len(tasks))))]
    assigned, cursor = {t.task_id: 0 for t in tasks}, 0
    for task in ordered:
        load = Fraction(task.wcet, task.period)
        feasible = [i for i, old in enumerate(loads)
                    if old + load <= 1 and (heuristic != "NF" or i >= cursor)]
        if not feasible:
            return assigned, task.task_id
        if heuristic == "BF":
            chosen = min(feasible, key=lambda i: (-loads[i], i))
        elif heuristic == "WF":
            chosen = min(feasible, key=lambda i: (loads[i], i))
        else:
            chosen = feasible[0]
        assigned[task.task_id] = chosen + 1
        loads[chosen] += load
        if heuristic == "NF":
            cursor = chosen
    return assigned, None


def tick_oracle(tasks, algorithm, assignments, horizon):
    """Slow, independent integral-time scheduler for short randomized cases.

    At time t, work in [t-1,t) has already completed; check old deadlines before
    releasing at t.  Endpoint releases are retained when there is no miss.
    A miss on any core freezes all cores before any new release at that time.
    """
    pending = []
    slots = {}
    active_cores = sorted(set(assignments.values()))
    for now in range(horizon + 1):
        pending = [j for j in pending if j["remaining_time"] > 0]
        missed = [j for j in pending if j["absolute_deadline"] <= now]
        if missed:
            first = min(missed, key=lambda j: (
                j["absolute_deadline"], j["core_id"], j["task_order"],
                j["release_time"], j["job_number"]))
            return slots, dict(first, time=now), pending, now
        for task in tasks:
            if now >= task.offset and (now - task.offset) % task.period == 0:
                if task.wcet:
                    pending.append({
                        "task_id": task.task_id, "task_order": task.order,
                        "job_number": (now - task.offset) // task.period + 1,
                        "core_id": assignments[task.task_id],
                        "release_time": now,
                        "absolute_deadline": now + task.deadline,
                        "remaining_time": task.wcet,
                        "period": task.period,
                        "relative_deadline": task.deadline,
                    })
        if now == horizon:
            return slots, None, pending, now
        for core in active_cores:
            ready = [j for j in pending if j["core_id"] == core]
            def priority(j):
                leading = (j["period"] if algorithm == "RM" else
                           j["relative_deadline"] if algorithm == "DM" else
                           j["absolute_deadline"])
                return (leading, j["task_order"], j["release_time"],
                        j["job_number"])
            chosen = min(ready, key=priority) if ready else None
            slots[(core, now)] = ((chosen["task_id"], chosen["job_number"])
                                  if chosen else None)
            if chosen:
                chosen["remaining_time"] -= 1
    raise AssertionError("oracle did not finish")


def expanded_trace(result, core_ids, end):
    """Absent segments and explicit idle segments both denote idle time."""
    slots = {(core, t): None for core in core_ids for t in range(end)}
    for segment in result.segments:
        if segment["core_id"] not in core_ids:
            continue
        chosen = ((segment["task_id"], segment["job_number"])
                  if segment.get("task_id") else None)
        for t in range(segment["start"], min(segment["end"], end)):
            slots[(segment["core_id"], t)] = chosen
    return slots


class ParserAndRequests(unittest.TestCase):
    def test_whitespace_bom_blank_lines_and_file(self):
        text = "\ufeff0;1;4;4\r\n\r\n  2 ;\t0 ; 3; 6  \n"
        parsed = parse_task_text(text)
        self.assertEqual([(t.offset, t.wcet, t.deadline, t.period)
                          for t in parsed], [(0, 1, 4, 4), (2, 0, 3, 6)])
        self.assertEqual([t.order for t in parsed], [1, 2])
        self.assertEqual(len({t.task_id for t in parsed}), 2)
        with tempfile.TemporaryDirectory() as name:
            path = Path(name) / "tasks.txt"
            path.write_text(text, encoding="utf-8")
            self.assertEqual(parse_task_file(path), parsed)

    def test_malformed_rows_and_invalid_task_parameters(self):
        for text in ("0;1;4", "0;1;4;4;8", "0;1.5;4;4", "0;x;4;4",
                     "-1;1;4;4", "0;-1;4;4", "0;1;0;4", "0;1;4;0",
                     "0;1;-2;4", "0;1;4;-2", "0;1;4;4\n0;nope;2;2",
                     "0 1 4 4", "0;;4;4", "0;1;4;4;", "0;１;4;4"):
            with self.subTest(text=text), self.assertRaises(ValueError):
                parse_task_text(text, source="fixture.txt")

    def test_empty_task_file_is_rejected(self):
        with self.assertRaises(ValueError):
            parse_task_text(" \n\t\n")

    def test_normalization_and_invalid_request(self):
        req = Request("rm", 2, "nf", "iu")
        self.assertEqual((req.algorithm, req.heuristic, req.sort_order),
                         ("RM", "NF", "IU"))
        for arguments in (("FIFO",), ("RM", 0), ("RM", -1), ("RM", True),
                          ("RM", 1.5), ("RM", 1, "BOGUS"),
                          ("RM", 1, "FF", "BOGUS")):
            with self.subTest(arguments=arguments), self.assertRaises(ValueError):
                Request(*arguments)

    def test_arbitrary_integer_precision_and_more_than_sixteen_tasks(self):
        huge = 10 ** 30 + 57
        task = parse_task_text("%d;1;%d;%d" % (huge, huge, huge))[0]
        self.assertEqual(task.offset, huge)
        self.assertEqual(run_project([task], Request("EDF")).exit_code, 0)
        many = tasks_from_rows([(0, 1, 1000, 1000)] * 25)
        result = run_project(many, Request("RM"))
        self.assertEqual(result.exit_code, 0)
        self.assertFalse(result.simulation_used)


class PriorityAndExecution(unittest.TestCase):
    def test_rm_dm_and_edf_priorities_use_the_correct_deadline(self):
        a = Task("A", 1, 6, 5, 6, 10)
        b = Task("B", 2, 10, 1, 4, 20)
        ja = Job(a, 1, 6, 12, 1, 1)
        jb = Job(b, 1, 10, 14, 1, 1)
        self.assertLess(job_priority(ja, "RM"), job_priority(jb, "RM"))
        self.assertLess(job_priority(jb, "DM"), job_priority(ja, "DM"))
        self.assertLess(job_priority(ja, "EDF"), job_priority(jb, "EDF"))

    def test_rm_and_dm_produce_different_schedules(self):
        tasks = tasks_from_rows([(0, 3, 6, 10), (0, 2, 4, 20)])
        rm = simulate_diagnostic(tasks, Request("RM"), horizon=5)
        dm = simulate_diagnostic(tasks, Request("DM"), horizon=5)
        self.assertEqual(rm.exit_code, 4)
        self.assertEqual(rm.first_miss["time"], 4)
        self.assertIsNone(dm.first_miss)
        self.assertEqual(expanded_trace(dm, [1], 5), {
            (1, 0): ("T2", 1), (1, 1): ("T2", 1),
            (1, 2): ("T1", 1), (1, 3): ("T1", 1), (1, 4): ("T1", 1)})

    def test_baseline_trace_and_endpoint_releases(self):
        tasks = tasks_from_rows([(0, 1, 4, 4), (0, 3, 6, 6)])
        result = simulate_diagnostic(tasks, Request("RM"), horizon=12)
        expected, miss, pending, end = tick_oracle(tasks, "RM", {"T1": 1, "T2": 1}, 12)
        self.assertIsNone(miss)
        self.assertFalse(result.complete)
        self.assertIsNone(result.exit_code)
        self.assertEqual(expanded_trace(result, [1], end), expected)
        self.assertEqual(sorted((j["task_id"], j["job_number"])
                                for j in result.final_jobs), [("T1", 4), ("T2", 3)])

    def test_completion_at_deadline_is_on_time(self):
        tasks = tasks_from_rows([(0, 1, 1, 3)])
        result = simulate_diagnostic(tasks, Request("EDF"), horizon=1)
        self.assertIsNone(result.first_miss)
        self.assertEqual(result.end_time, 1)
        self.assertEqual(result.final_jobs, [])

    def test_first_miss_freezes_before_new_boundary_release(self):
        tasks = tasks_from_rows([(0, 3, 2, 2)])
        result = simulate_diagnostic(tasks, Request("RM"), horizon=10)
        self.assertEqual(result.exit_code, 4)
        self.assertTrue(result.complete)
        self.assertEqual(result.end_time, 2)
        self.assertEqual(result.first_miss["time"], 2)
        self.assertEqual(result.first_miss["task_id"], "T1")
        self.assertEqual(result.first_miss["job_number"], 1)
        self.assertEqual([(j["job_number"], j["remaining_time"])
                          for j in result.final_jobs], [(1, 1)])
        self.assertTrue(all(s["end"] <= 2 for s in result.segments))

    def test_multiple_live_jobs_from_one_task(self):
        tasks = tasks_from_rows([(0, 2, 5, 5), (0, 4, 10, 7)])
        result = simulate_diagnostic(tasks, Request("RM"), horizon=7)
        self.assertIsNone(result.first_miss)
        b_jobs = sorted((j["job_number"], j["release_time"],
                         j["absolute_deadline"], j["remaining_time"])
                        for j in result.final_jobs if j["task_id"] == "T2")
        self.assertEqual(b_jobs, [(1, 0, 10, 1), (2, 7, 17, 4)])
        full = run_project(tasks, Request("RM"))
        self.assertEqual(full.exit_code, 0)
        self.assertTrue(full.simulation_used)

    def test_offset_idle_time_and_zero_work(self):
        tasks = tasks_from_rows([(2, 1, 4, 4), (0, 0, 1, 1)])
        result = simulate_diagnostic(tasks, Request("EDF"), horizon=5)
        slots = expanded_trace(result, [1], 5)
        self.assertEqual([slots[(1, t)] for t in range(5)],
                         [None, None, ("T1", 1), None, None])
        self.assertFalse(any(j["task_id"] == "T2" for j in result.final_jobs))
        zero = tasks_from_rows([(0, 0, 5, 999983), (10 ** 20, 0, 7, 999979)])
        self.assertEqual(run_project(zero, Request("RM")).exit_code, 0)

    def test_operational_event_limit_is_not_an_infeasibility_proof(self):
        tasks = tasks_from_rows([(0, 1, 4, 4), (0, 3, 6, 6)])
        try:
            result = simulate_diagnostic(tasks, Request("RM"), horizon=100,
                                         limits=Limits(max_events=1))
        except RuntimeError as exc:
            self.assertIn("limit", str(exc).lower())
        else:
            self.assertEqual(result.exit_code, 5)
            self.assertFalse(result.complete)
            self.assertIsNone(result.first_miss)


class PartitionAndAnalysis(unittest.TestCase):
    def test_all_partitioners_match_independent_exact_rational_math(self):
        rng = random.Random(78219)
        rows = [[(0, rng.randrange(0, 8), 30, rng.randrange(2, 15))
                 for _ in range(rng.randrange(1, 12))] for _ in range(45)]
        rows.append([(0, 3, 5, 5), (0, 1, 2, 2),
                     (0, 2, 5, 5), (0, 2, 5, 5)])
        for sample, taskrows in enumerate(rows):
            tasks = tasks_from_rows(taskrows)
            for heuristic in HEURISTICS:
                for order in ORDERS:
                    for cores in (1, 2, 4):
                        with self.subTest(sample=sample, heuristic=heuristic,
                                          order=order, cores=cores):
                            expected, failed = independent_partition(tasks, cores, heuristic, order)
                            actual = partition_tasks(tasks, Request("EDF", cores, heuristic, order))
                            self.assertEqual(actual.failed_task.task_id if actual.failed_task else None, failed)
                            self.assertEqual(actual.assignments, expected)
                            for core_id, assigned in actual.cores.items():
                                self.assertEqual(actual.loads[core_id], sum(
                                    (Fraction(t.wcet, t.period) for t in assigned), Fraction(0)))

    def test_next_fit_failure_does_not_prove_no_partition_exists(self):
        tasks = tasks_from_rows([(0, 3, 5, 5), (0, 1, 2, 2),
                                (0, 2, 5, 5), (0, 2, 5, 5)])
        nf = run_project(tasks, Request("EDF", 2, "NF", "DU"))
        ff = run_project(tasks, Request("EDF", 2, "FF", "DU"))
        self.assertEqual(nf.exit_code, 1)
        self.assertEqual(ff.exit_code, 0)
        overload = tasks_from_rows([(0, 3, 5, 5)] * 2)
        self.assertEqual(run_project(overload, Request("RM", 1)).exit_code, 3)
        failed = tasks_from_rows([(0, 3, 5, 5)] * 3)
        self.assertEqual(run_project(failed, Request("EDF", 2)).exit_code, 1)

    def test_large_requested_core_count_is_not_materialized(self):
        tasks = tasks_from_rows([(0, 1, 4, 4)] * 5)
        result = run_project(tasks, Request("EDF", 10 ** 9, "WF"))
        self.assertEqual(result.exit_code, 0)
        self.assertLessEqual(len(result.cores), len(tasks))

    def test_response_time_proof_and_asynchronous_envelope_limitation(self):
        baseline = tasks_from_rows([(0, 1, 4, 4), (0, 3, 6, 6)])
        self.assertEqual(response_time_analysis(baseline, "RM").status, "schedulable")
        impossible = tasks_from_rows([(0, 1, 1, 5), (0, 3, 3, 5)])
        result = run_project(impossible, Request("RM"))
        self.assertEqual(result.exit_code, 3)
        self.assertFalse(result.simulation_used)
        # Their synchronous critical-instant envelope fails, but these actual
        # offsets are feasible.  A sufficient-test failure must stay unknown.
        staggered = tasks_from_rows([(10, 1, 19, 34), (16, 4, 5, 9), (3, 1, 3, 3)])
        for policy in ("RM", "DM"):
            self.assertNotEqual(response_time_analysis(staggered, policy).status, "schedulable")
            actual = run_project(staggered, Request(policy))
            self.assertEqual(actual.exit_code, 0)
            self.assertTrue(actual.simulation_used)

    def test_intervals_use_core_local_hyperperiod(self):
        # This core has H=4.  A task on another core with T=5 would make the
        # global H=20; that global value must not inflate this core's theorem.
        local = tasks_from_rows([(0, 2, 2, 4), (1, 2, 3, 4)])
        for policy in ("RM", "DM"):
            plan = plan_core(local, policy, core_id=1)
            self.assertIsNotNone(plan.interval)
            self.assertEqual(plan.interval.end, 5)
        self.assertEqual(plan_core(local, "EDF", core_id=1).interval.end, 9)
        other = [Task("other", 3, 0, 1, 5, 5)]
        self.assertEqual(run_project(other, Request("EDF")).exit_code, 0)

    def test_asynchronous_arbitrary_ftp_scope_and_edf_overload(self):
        arbitrary = tasks_from_rows([(0, 1, 8, 5), (1, 1, 10, 7)])
        for policy in ("RM", "DM"):
            self.assertEqual(run_project(arbitrary, Request(policy)).exit_code, 2)
        self.assertEqual(run_project(arbitrary, Request("EDF")).exit_code, 0)
        # Omax+2H=10 has no miss, but this U=5/4 system misses at 21.
        # The finite EDF theorem cannot certify an overloaded task set.
        overloaded = tasks_from_rows([(0, 2, 4, 4), (2, 3, 7, 4)])
        short = simulate_diagnostic(overloaded, Request("EDF"), horizon=10)
        self.assertIsNone(short.first_miss)
        full = run_project(overloaded, Request("EDF"))
        self.assertEqual(full.exit_code, 3)
        self.assertFalse(full.simulation_used)
        witness = simulate_diagnostic(overloaded, Request("EDF"), horizon=30)
        self.assertEqual(witness.first_miss["time"], 21)


class IndependentOracleChecks(unittest.TestCase):
    def test_seeded_random_single_core_execution(self):
        rng = random.Random(20261124)
        for sample in range(100):
            tasks = tasks_from_rows([
                (rng.randrange(5), rng.randrange(4), rng.randrange(1, 11), rng.randrange(2, 9))
                for _ in range(rng.randrange(1, 6))])
            for policy in POLICIES:
                with self.subTest(sample=sample, policy=policy):
                    self.check_oracle(tasks, Request(policy), 30)

    def test_seeded_random_partitioned_execution_and_global_stop(self):
        rng = random.Random(61531)
        tested = 0
        for sample in range(80):
            tasks = tasks_from_rows([
                (rng.randrange(5), rng.randrange(1, 4), rng.randrange(1, 10), rng.randrange(4, 12))
                for _ in range(rng.randrange(2, 8))])
            heuristic, order = HEURISTICS[sample % 4], ORDERS[sample % 2]
            assigned, failed = independent_partition(tasks, 3, heuristic, order)
            if failed:
                continue
            for policy in POLICIES:
                with self.subTest(sample=sample, policy=policy, heuristic=heuristic, order=order):
                    self.check_oracle(tasks, Request(policy, 3, heuristic, order), 25)
                    tested += 1
        self.assertGreater(tested, 100)

    def check_oracle(self, tasks, request, horizon):
        assigned, failed = independent_partition(tasks, request.cores, request.heuristic, request.sort_order)
        self.assertIsNone(failed)
        expected, miss, pending, end = tick_oracle(tasks, request.algorithm, assigned, horizon)
        actual = simulate_diagnostic(tasks, request, horizon=horizon)
        self.assertEqual(actual.assignments, assigned)
        self.assertEqual(actual.end_time, end)
        self.assertEqual(expanded_trace(actual, set(assigned.values()), end), expected)
        if miss:
            self.assertEqual(actual.exit_code, 4)
            self.assertTrue(actual.complete)
            for key in ("time", "core_id", "task_id", "job_number"):
                self.assertEqual(actual.first_miss[key], miss[key])
        else:
            self.assertIsNone(actual.first_miss)
            self.assertIsNone(actual.exit_code)
            self.assertFalse(actual.complete)
        def jobs_key(j):
            return (j["core_id"], j["task_id"], j["job_number"], j["release_time"],
                    j["absolute_deadline"], j["remaining_time"])
        self.assertEqual(sorted(map(jobs_key, actual.final_jobs)),
                         sorted(map(jobs_key, pending)))


class SuppliedProjectFixtures(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.expectations = json.loads((HERE / "testdata" / "project_expectations.json").read_text())
        cls.truth = json.loads((HERE / "testdata" / "single_core_verdicts.json").read_text())
        cls.tasksets = {name: parse_task_file(HERE / "tests" / name)
                        for name in cls.expectations["verdicts"]}

    def test_all_sixty_supplied_files_and_180_single_core_verdicts(self):
        self.assertEqual(len(self.tasksets), 60)
        self.assertEqual(set(self.tasksets), set(self.truth))
        counts = Counter()
        for name, tasks in self.tasksets.items():
            for policy in POLICIES:
                with self.subTest(file=name, policy=policy):
                    result = run_project(tasks, Request(policy), collect_trace=False)
                    allowed = self.expectations["verdicts"][name][policy]["1/FF/DU"]
                    self.assertIn(result.exit_code, allowed)
                    self.assertTrue(result.complete)
                    expected = self.truth[name][policy]
                    if result.exit_code != 2:
                        self.assertEqual(result.exit_code == 0, expected["schedulable"])
                    if result.exit_code == 4:
                        self.assertEqual(result.first_miss["time"], expected["firstMiss"])
                    counts[policy] += 1
        self.assertEqual(counts, Counter({"RM": 60, "DM": 60, "EDF": 60}))

    def test_all_4320_supplied_project_requests(self):
        checked = 0
        for name, tasks in self.tasksets.items():
            for policy, requests in self.expectations["verdicts"][name].items():
                for request_key, allowed in requests.items():
                    cores, heuristic, order = request_key.split("/")
                    with self.subTest(file=name, policy=policy, request=request_key):
                        request = Request(policy, int(cores), heuristic, order)
                        result = run_project(tasks, request, collect_trace=False)
                        self.assertTrue(result.complete)
                        self.assertIn(result.exit_code, allowed)
                        expected_assignment, failed = independent_partition(tasks, request.cores, heuristic, order)
                        self.assertIsNone(failed)
                        self.assertEqual(result.assignments, expected_assignment)
                    checked += 1
        self.assertEqual(checked, 4320)
        self.assertEqual(checked, self.expectations["case_count"])


if __name__ == "__main__":
    unittest.main(verbosity=2)
