"""Assignment command-line entry point. Algorithms live in scheduler.py."""
import argparse
import json
import sys
from pathlib import Path

from scheduler import InputError, Limits, Request, parse_task_file, run_project, simulate_diagnostic
from plotting import plot_gantt_svg


class ProjectParser(argparse.ArgumentParser):
    def error(self, message):
        self.print_usage(sys.stderr)
        self.exit(5, "{}: input error: {}\n".format(self.prog, message))


def _positive(value):
    try:
        integer = int(value)
    except ValueError:
        raise argparse.ArgumentTypeError("must be a positive integer")
    if integer < 1:
        raise argparse.ArgumentTypeError("must be a positive integer")
    return integer


def build_parser():
    parser = ProjectParser(prog="project", add_help=False,
        description="Independent periodic scheduling: RM / DM / EDF and greedy partitioning.",
        epilog="Exit codes: 0 feasible, 1 greedy partition failure, 2 unsupported course scope, "
               "3 analytically infeasible, 4 observed miss, 5 invalid input / operational limit / incomplete diagnostic.")
    parser.add_argument("--help", action="help", help="show this help (-h is reserved for the packing heuristic)")
    parser.add_argument("task_file", type=Path, help="semicolon-separated offset;wcet;deadline;period rows")
    parser.add_argument("-a", required=True, type=str.lower, choices=("rm", "dm", "edf"), help="scheduling algorithm")
    parser.add_argument("-m", type=_positive, default=1, metavar="CORES", help="identical processors (default: 1)")
    parser.add_argument("-h", type=str.lower, choices=("ff", "bf", "nf", "wf"), default="ff", help="packing heuristic (default: ff)")
    parser.add_argument("-s", type=str.lower, choices=("du", "iu"), default="du", help="utilization order (default: du)")
    parser.add_argument("--json", type=Path, metavar="PATH", help="write full result as JSON")
    parser.add_argument("--plot", type=Path, metavar="PATH.svg", help="write actual recorded execution as SVG")
    parser.add_argument("--trace", action="store_true", help="retain all execution spans and release/deadline markers in JSON")
    parser.add_argument("--max-events", type=_positive, default=2_000_000, help="operational event guard")
    parser.add_argument("--max-analysis-iterations", type=_positive, default=100_000, help="operational recurrence guard")
    parser.add_argument("--diagnostic-horizon", type=_positive, metavar="TIME",
                        help="bypass analysis for a finite chart; no miss alone is not a feasibility proof")
    return parser


def describe_result(result):
    data = result.as_dict()
    print("{}: {}".format(data["status"], data["reason"]))
    print("Algorithm={}  cores={}  partition={}/{}".format(
        result.request.algorithm, result.request.cores, result.request.heuristic, result.request.sort_order))
    if data["assignments"]:
        print("Assignments: " + ", ".join("{}→{}".format(task, "CPU{}".format(core) if core else "unassigned")
                                           for task, core in data["assignments"].items()))
    for plan in data["cores"]:
        analysis = plan["analysis"]
        detail = "CPU {}: U={}, {} ({})".format(plan["core_id"], analysis["utilization"], analysis["status"], analysis["method"])
        if plan["interval"] is not None:
            interval = plan["interval"]
            detail += "; interval [{}, {}], {}".format(interval["start"], interval["end"], interval["source"])
        print(detail)
    if data["first_miss"] is not None:
        miss = data["first_miss"]
        print("First miss: CPU{} {}#{} at t={} (remaining={})".format(
            miss["core_id"], miss["task_id"], miss["job_number"], miss["time"], miss["remaining_time"]))
    print("Exit code: {}".format(5 if result.exit_code is None else result.exit_code))


def main(argv=None):
    args = build_parser().parse_args(argv)
    try:
        tasks = parse_task_file(args.task_file)
        request = Request(args.a, args.m, args.h, args.s)
        limits = Limits(args.max_events, args.max_analysis_iterations)
        keep_trace = args.trace or args.plot is not None
        if args.diagnostic_horizon is None:
            result = run_project(tasks, request, limits, collect_trace=keep_trace)
        else:
            result = simulate_diagnostic(tasks, request, args.diagnostic_horizon, limits, collect_trace=keep_trace)
        describe_result(result)
        if args.json is not None:
            args.json.parent.mkdir(parents=True, exist_ok=True)
            args.json.write_text(json.dumps(result.as_dict(), indent=2) + "\n", encoding="utf-8")
            print("JSON: {}".format(args.json))
        if args.plot is not None:
            plot_gantt_svg(result, args.plot, title="{} — {}".format(request.algorithm, args.task_file.name))
            print("SVG: {}".format(args.plot))
        return 5 if result.exit_code is None else result.exit_code
    except (InputError, OSError, ValueError) as error:
        print("Input/output error: {}".format(error), file=sys.stderr)
        return 5
    except KeyboardInterrupt:
        print("Interrupted; no scheduling conclusion is inferred.", file=sys.stderr)
        return 5


if __name__ == "__main__":
    sys.exit(main())
