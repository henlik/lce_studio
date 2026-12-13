"""Reproducible campaign across every supplied task set and project option."""
import csv
import hashlib
import itertools
import json
from collections import Counter, defaultdict
from pathlib import Path

from scheduler import Request, parse_task_file, run_project


def run_supplied_campaign(project_dir=".", output_dir="evidence"):
    """Check 60 files × 3 policies × 3 core counts × 4 heuristics × 2 orders.

    Compare with independently prepared, allowed reference verdicts. Negative
    proof codes 3 and 4 may differ if either proves the same infeasibility.
    No trace is retained for the bulk run; detailed examples are separate.
    """
    base = Path(project_dir)
    out = Path(output_dir)
    if not out.is_absolute():
        out = base / out
    out.mkdir(parents=True, exist_ok=True)
    expected = json.loads((base / "testdata" / "project_expectations.json").read_text(encoding="utf-8"))
    task_files = sorted((base / "tests").glob("*/*/taskset-*"))
    if len(task_files) != 60:
        raise ValueError("expected the 60 supplied task files, found {}".format(len(task_files)))
    rows, mismatches, input_hashes = [], [], {}
    counts, by_algorithm = Counter(), defaultdict(Counter)
    for task_path in task_files:
        relative = task_path.relative_to(base / "tests").as_posix()
        input_hashes[relative] = hashlib.sha256(task_path.read_bytes()).hexdigest()
        tasks = parse_task_file(task_path)
        for algorithm, cores, heuristic, sort_order in itertools.product(
                ("RM", "DM", "EDF"), (1, 2, 4), ("FF", "NF", "BF", "WF"), ("DU", "IU")):
            result = run_project(tasks, Request(algorithm, cores, heuristic, sort_order), collect_trace=False)
            reference = expected["verdicts"][relative][algorithm]["{}/{}/{}".format(cores, heuristic, sort_order)]
            if result.exit_code not in reference:
                mismatches.append({"task_file": relative, "request": result.as_dict()["request"],
                                   "expected_codes": reference, "actual_code": result.exit_code,
                                   "reason": result.reason})
            counts[result.exit_code] += 1
            by_algorithm[algorithm][result.exit_code] += 1
            miss = result.first_miss or {}
            rows.append({
                "task_file": relative, "algorithm": algorithm, "cores": cores,
                "heuristic": heuristic, "sort_order": sort_order,
                "exit_code": result.exit_code, "status": result.status,
                "simulation_used": result.simulation_used, "end_time": result.end_time,
                "event_count": result.event_count, "first_miss_time": miss.get("time", ""),
                "first_missed_job": "{}#{}".format(miss["task_id"], miss["job_number"]) if miss else "",
                "core_methods": "; ".join("{}:{}".format(plan.core_id, plan.analysis.method) for plan in result.cores),
                "core_intervals": "; ".join("{}:[{},{}] {}".format(plan.core_id, plan.interval.start,
                    plan.interval.end, plan.interval.method) for plan in result.cores if plan.interval),
                "assignments": "; ".join("{}:{}".format(task, core) for task, core in result.assignments.items()),
            })
    summary = {
        "supplied_task_files": len(task_files), "requests": len(rows),
        "reference_comparisons_passed": len(rows) - len(mismatches),
        "mismatches": mismatches,
        "exit_code_counts": {str(code): counts[code] for code in sorted(counts)},
        "by_algorithm": {policy: {str(code): amount for code, amount in sorted(count.items())}
                         for policy, count in by_algorithm.items()},
        "simulated_requests": sum(row["simulation_used"] for row in rows),
        "max_simulated_time": max(row["end_time"] for row in rows),
        "scope_note": "Unsupported code 2 is a deliberate course-scope result, not a scheduling failure. Codes 3 and 4 both prove infeasibility.",
    }
    (out / "validation_summary.json").write_text(json.dumps(summary, indent=2) + "\n", encoding="utf-8")
    (out / "input_sha256.json").write_text(json.dumps(input_hashes, indent=2) + "\n", encoding="utf-8")
    with (out / "all_project_results.csv").open("w", newline="", encoding="utf-8") as handle:
        writer = csv.DictWriter(handle, fieldnames=list(rows[0]))
        writer.writeheader()
        writer.writerows(rows)
    return summary, rows


if __name__ == "__main__":
    directory = Path(__file__).resolve().parent
    summary, _ = run_supplied_campaign(directory)
    print(json.dumps(summary, indent=2))
    raise SystemExit(0 if not summary["mismatches"] else 1)
