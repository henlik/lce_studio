"""Independent periodic-task scheduling project (Python 3.9+, standard library).

Assumptions: independent periodic tasks, integer time, fully preemptive,
work-conserving identical unit-speed processors, zero dispatch overhead and
permanent partitioning. The course references below use printed page numbers
in the supplied 2026--27 ``1.pdf``; add 12 for its PDF-viewer page number.

This module contains no SDL STUDIO dependency. Event jumps preserve the same
schedule as a unit-step simulator: selection can change only at a release,
completion, deadline or end of a justified feasibility interval.
"""

# %% Imports and mathematical data models
from dataclasses import dataclass, field, asdict, is_dataclass, replace
from fractions import Fraction
from pathlib import Path
from typing import Any, Dict, Iterable, List, Optional, Sequence, Tuple
import heapq
import math
import re


class InputError(ValueError):
    """Malformed input or a value outside the periodic-task model."""


class ResourceLimit(RuntimeError):
    """Operational exhaustion, which is never a scheduling verdict."""


def _integer(value: Any, name: str, minimum: int = 0) -> int:
    if isinstance(value, bool) or not isinstance(value, int) or value < minimum:
        raise InputError("{} must be an integer >= {}".format(name, minimum))
    return value


def _choice(value: Any, name: str, choices: Sequence[str]) -> str:
    if not isinstance(value, str) or value.upper() not in choices:
        raise InputError("{} must be one of {}".format(name, ", ".join(choices)))
    return value.upper()


@dataclass(frozen=True)
class Task:
    task_id: str
    order: int
    offset: int
    wcet: int
    deadline: int
    period: int

    def __post_init__(self) -> None:
        if not isinstance(self.task_id, str) or not self.task_id.strip():
            raise InputError("task_id must be a nonempty string")
        _integer(self.order, "order", 1)
        _integer(self.offset, "offset")
        _integer(self.wcet, "wcet")
        _integer(self.deadline, "deadline", 1)
        _integer(self.period, "period", 1)

    @property
    def utilization(self) -> Fraction:
        return Fraction(self.wcet, self.period)

    def as_dict(self) -> Dict[str, Any]:
        return asdict(self)


@dataclass
class Job:
    """One release, retained separately even if a later sibling is released."""
    task: Task
    number: int
    release: int
    deadline: int
    remaining: int
    core_id: int = 1

    def as_dict(self) -> Dict[str, Any]:
        return {
            "task_id": self.task.task_id,
            "task_order": self.task.order,
            "job_number": self.number,
            "core_id": self.core_id,
            "release_time": self.release,
            "absolute_deadline": self.deadline,
            "remaining_time": self.remaining,
            "period": self.task.period,
            "relative_deadline": self.task.deadline,
        }


@dataclass(frozen=True)
class Request:
    algorithm: str
    cores: int = 1
    heuristic: str = "ff"
    sort_order: str = "du"

    def __post_init__(self) -> None:
        object.__setattr__(self, "algorithm", _choice(self.algorithm, "algorithm", ("RM", "DM", "EDF")))
        object.__setattr__(self, "heuristic", _choice(self.heuristic, "heuristic", ("FF", "NF", "BF", "WF")))
        object.__setattr__(self, "sort_order", _choice(self.sort_order, "sort_order", ("IU", "DU")))
        _integer(self.cores, "cores", 1)


@dataclass(frozen=True)
class Limits:
    """Practical guards, not assumptions used by any feasibility theorem."""
    max_events: int = 2_000_000
    max_analysis_iterations: int = 100_000

    def __post_init__(self) -> None:
        _integer(self.max_events, "max_events", 1)
        _integer(self.max_analysis_iterations, "max_analysis_iterations", 1)


@dataclass
class Analysis:
    status: str
    method: str
    reason: str
    utilization: Fraction = Fraction(0)
    responses: List[Dict[str, Any]] = field(default_factory=list)
    iterations: int = 0

    @property
    def complete(self) -> bool:
        return self.status in ("schedulable", "unschedulable", "unsupported")


@dataclass(frozen=True)
class Interval:
    start: int
    end: int
    origin: int
    method: str
    source: str


@dataclass
class CorePlan:
    core_id: int
    tasks: List[Task]
    analysis: Analysis
    interval: Optional[Interval] = None

    @property
    def requires_simulation(self) -> bool:
        return self.interval is not None


@dataclass
class Partition:
    assignments: Dict[str, int]
    cores: Dict[int, List[Task]]
    loads: Dict[int, Fraction]
    failed_task: Optional[Task] = None

    @property
    def failed(self) -> bool:
        return self.failed_task is not None

    def as_dict(self) -> Dict[str, Any]:
        return _jsonable(self)


@dataclass
class ProjectResult:
    status: str
    exit_code: Optional[int]
    complete: bool
    simulation_used: bool
    reason: str
    request: Request
    assignments: Dict[str, int] = field(default_factory=dict)
    cores: List[CorePlan] = field(default_factory=list)
    first_miss: Optional[Dict[str, Any]] = None
    segments: List[Dict[str, Any]] = field(default_factory=list)
    markers: List[Dict[str, Any]] = field(default_factory=list)
    final_jobs: List[Dict[str, Any]] = field(default_factory=list)
    end_time: int = 0
    event_count: int = 0

    def as_dict(self) -> Dict[str, Any]:
        """JSON-safe evidence; exact utilization fractions are strings."""
        return _jsonable(self)


def _jsonable(value: Any) -> Any:
    if isinstance(value, Fraction):
        return str(value)
    if is_dataclass(value):
        result = {name: _jsonable(getattr(value, name)) for name in value.__dataclass_fields__}
        if isinstance(value, Analysis):
            result["complete"] = value.complete
        if isinstance(value, CorePlan):
            result["requires_simulation"] = value.requires_simulation
        if isinstance(value, Partition):
            result["failed"] = value.failed
        return result
    if isinstance(value, dict):
        return {str(key): _jsonable(item) for key, item in value.items()}
    if isinstance(value, (tuple, list)):
        return [_jsonable(item) for item in value]
    return value


# %% Strict task-file parsing and semantic validation

def validate_tasks(tasks: Iterable[Task], allow_empty: bool = False) -> List[Task]:
    values = list(tasks)
    if not values and not allow_empty:
        raise InputError("a task set must contain at least one task")
    if any(not isinstance(task, Task) for task in values):
        raise InputError("tasks must contain Task instances")
    if len({task.task_id for task in values}) != len(values):
        raise InputError("task IDs must be unique")
    if len({task.order for task in values}) != len(values):
        raise InputError("task row orders must be unique")
    return sorted(values, key=lambda task: task.order)


def parse_task_text(text: str, source: str = "<text>") -> List[Task]:
    """Read O;C;D;T rows. Blank lines are ignored; other malformed rows fail.

    IDs T1,T2,... and original row order are generated from nonblank rows.
    Negative offsets/WCET, nonpositive D/T, decimals and missing columns fail.
    C>D and D>T remain valid task descriptions for analytical handling.
    """
    if not isinstance(text, str):
        raise InputError("task-file contents must be text")
    tasks: List[Task] = []
    for line_number, line in enumerate(text.lstrip("\ufeff").splitlines(), 1):
        if not line.strip():
            continue
        fields = [field.strip() for field in line.split(";")]
        if len(fields) != 4 or any(not re.fullmatch(r"[+-]?[0-9]+", field) for field in fields):
            raise InputError("{}:{}: expected four integers O;C;D;T".format(source, line_number))
        order = len(tasks) + 1
        try:
            tasks.append(Task("T{}".format(order), order, *map(int, fields)))
        except InputError as error:
            raise InputError("{}:{}: {}".format(source, line_number, error)) from error
    return validate_tasks(tasks)


def parse_task_file(path: Any) -> List[Task]:
    filename = Path(path)
    try:
        text = filename.read_text(encoding="utf-8-sig")
    except (OSError, UnicodeError) as error:
        raise InputError("cannot read task file {}: {}".format(filename, error)) from error
    return parse_task_text(text, str(filename))


# %% Priorities and exact greedy partitioning

def task_priority(task: Task, algorithm: str) -> Tuple[int, int]:
    policy = _choice(algorithm, "algorithm", ("RM", "DM"))
    return (task.period if policy == "RM" else task.deadline, task.order)


def job_priority(job: Job, algorithm: str) -> Tuple[int, int, int]:
    """Fixed Task priorities for RM/DM; absolute Job deadlines for EDF.

    Original row order resolves Task-key ties; Job number preserves FIFO for
    equal fixed priority within one Task. The course leaves this stable tie
    convention to the implementation (§§3.3--3.5, pp.24--32).
    """
    policy = _choice(algorithm, "algorithm", ("RM", "DM", "EDF"))
    primary = job.task.period if policy == "RM" else job.task.deadline if policy == "DM" else job.deadline
    return (primary, job.task.order, job.number)


def partition_tasks(tasks: Iterable[Task], request: Request) -> Partition:
    """Exact-Fraction IU/DU + FF/NF/BF/WF, capacity one (§7.1.1, p.57).

    Capacity-one packing is the assignment's admission rule. RM/DM feasibility
    is tested separately; a failed heuristic is not proof that no partition
    exists. One core bypasses packing, so overload later returns analytical3.
    """
    values = validate_tasks(tasks)
    if not isinstance(request, Request):
        raise InputError("request must be a Request")
    count = min(request.cores, len(values))
    cores = {core: [] for core in range(1, count + 1)}
    loads = {core: Fraction(0) for core in cores}
    assignments = {task.task_id: 0 for task in values}
    if request.cores == 1:
        cores[1] = list(values)
        loads[1] = sum((task.utilization for task in values), Fraction(0))
        return Partition({task.task_id: 1 for task in values}, cores, loads)
    ranked = sorted(values, key=lambda task: ((-task.utilization if request.sort_order == "DU" else task.utilization), task.order))
    cursor = 1
    for task in ranked:
        fitting = [core for core in cores if loads[core] + task.utilization <= 1]
        if request.heuristic == "NF":
            fitting = [core for core in fitting if core >= cursor]
            chosen = min(fitting) if fitting else None
            if chosen is not None:
                cursor = chosen
        elif request.heuristic == "BF":
            chosen = min(fitting, key=lambda core: (-loads[core], core)) if fitting else None
        elif request.heuristic == "WF":
            chosen = min(fitting, key=lambda core: (loads[core], core)) if fitting else None
        else:
            chosen = min(fitting) if fitting else None
        if chosen is None:
            return Partition(assignments, cores, loads, task)
        assignments[task.task_id] = chosen
        cores[chosen].append(task)
        loads[chosen] += task.utilization
    for core in cores:
        cores[core].sort(key=lambda task: task.order)
    return Partition(assignments, cores, loads)


# %% Analytical certificates and theorem-backed feasibility plans

def utilization(tasks: Iterable[Task]) -> Fraction:
    return sum((task.utilization for task in tasks), Fraction(0))


def hyperperiod(tasks: Iterable[Task]) -> int:
    """Local LCM, with arbitrary-precision integers and no studio-size cap."""
    result = 1
    for task in tasks:
        result = math.lcm(result, task.period)
    return result


def response_time_analysis(tasks: Iterable[Task], algorithm: str, limits: Optional[Limits] = None) -> Analysis:
    """Constrained-deadline synchronous critical-instant analysis.

    Theorem29 (pp.28--29) is exact for synchronous constrained FTP. On actual
    asynchronous offsets, passing is a sufficient certificate (Lemma25), but
    a failed envelope is inconclusive. Arbitrary deadlines are not subjected
    to an invalid first-Job-only exact test. Zero demand adds no interference.
    """
    limits = limits or Limits()
    values = validate_tasks(tasks, allow_empty=True)
    policy = _choice(algorithm, "algorithm", ("RM", "DM"))
    work = [task for task in values if task.wcet > 0]
    u = utilization(work)
    if not work:
        return Analysis("schedulable", "zero_work", "No positive CPU demand.", u)
    if any(task.deadline > task.period for task in work):
        return Analysis("inconclusive", "rta_out_of_scope", "First-Job constrained RTA is not an exact arbitrary-deadline test.", u)
    synchronous = len({task.offset for task in work}) == 1
    ordered = sorted(work, key=lambda task: task_priority(task, policy))
    responses: List[Dict[str, Any]] = []
    total_iterations = 0
    higher: List[Task] = []
    for task in ordered:
        response = task.wcet
        completed = False
        met = False
        iterations = 0
        for iterations in range(1, limits.max_analysis_iterations + 1):
            next_response = task.wcet + sum(((response + other.period - 1) // other.period) * other.wcet for other in higher)
            if next_response > task.deadline:
                response = next_response
                completed = True
                break
            if next_response == response:
                completed, met = True, True
                break
            response = next_response
        total_iterations += iterations
        responses.append({"task_id": task.task_id, "response_time": response, "deadline": task.deadline,
                          "iterations": iterations, "complete": completed, "meets_deadline": met,
                          "bound_is_exact": completed and met and synchronous})
        if not completed:
            return Analysis("inconclusive", "response_time_iteration_limit", "The response-time recurrence exhausted its operational iteration guard.", u, responses, total_iterations)
        if not met:
            if synchronous:
                return Analysis("unschedulable", "response_time_synchronous", "A synchronous constrained FTP response exceeds its relative deadline (Theorem29).", u, responses, total_iterations)
            return Analysis("inconclusive", "response_time_envelope_failed", "The synchronous envelope failed; the actual unequal offsets still require simulation.", u, responses, total_iterations)
        higher.append(task)
    return Analysis("schedulable", "response_time_synchronous" if synchronous else "response_time_sufficient_envelope",
                    "All constrained FTP response bounds meet deadlines." if synchronous else "A passing critical-instant envelope proves the actual offsets feasible.",
                    u, responses, total_iterations)


def first_busy_period(tasks: Iterable[Task], limits: Optional[Limits] = None) -> Tuple[int, int]:
    """Least fixed point b=sum ceil(b/T_i)C_i (Thm40/Cor59, pp.33/44)."""
    limits = limits or Limits()
    work = [task for task in tasks if task.wcet > 0]
    if not work:
        return 0, 0
    if utilization(work) > 1:
        raise InputError("a feasibility busy-period bound requires U <= 1")
    current = sum(task.wcet for task in work)
    for iteration in range(1, limits.max_analysis_iterations + 1):
        following = sum(((current + task.period - 1) // task.period) * task.wcet for task in work)
        if following == current:
            return current, iteration
        current = following
    raise ResourceLimit("the first-busy-period recurrence did not converge within {} iterations".format(limits.max_analysis_iterations))


def asynchronous_ftp_start(tasks: Iterable[Task], algorithm: str) -> int:
    """S_n in actual descending scheduler priority (Thm45/Cor46, pp.35--36)."""
    values = sorted(tasks, key=lambda task: task_priority(task, algorithm))
    if not values:
        return 0
    current = values[0].offset
    for task in values[1:]:
        delta = max(current - task.offset, 0)
        current = task.offset + ((delta + task.period - 1) // task.period) * task.period
    return current


def plan_core(tasks: Iterable[Task], algorithm: str, core_id: int = 1, limits: Optional[Limits] = None) -> CorePlan:
    """Prefer applicable analysis; otherwise return a scoped finite interval.

    Each core uses ONLY its own positive-work Tasks for H/classification.
    Removing zero-work Tasks is safe because they cannot consume CPU or miss.
    Missing course scope is distinct from an operational calculation limit.
    """
    limits = limits or Limits()
    values = validate_tasks(tasks, allow_empty=True)
    policy = _choice(algorithm, "algorithm", ("RM", "DM", "EDF"))
    _integer(core_id, "core_id", 1)
    work = [task for task in values if task.wcet > 0]
    u = utilization(work)
    def decided(status: str, method: str, reason: str) -> CorePlan:
        return CorePlan(core_id, values, Analysis(status, method, reason, u))
    if not work:
        return decided("schedulable", "zero_work" if values else "empty_core", "This core has no positive CPU demand.")
    if any(task.wcet > task.deadline for task in work):
        return decided("unschedulable", "own_wcet_exceeds_deadline", "A Job cannot receive C>D units in its [release,deadline) window.")
    if u > 1:
        return decided("unschedulable", "utilization_overload", "Exact local utilization exceeds one (Lemma14, p.20).")
    implicit = all(task.deadline == task.period for task in work)
    constrained = all(task.deadline <= task.period for task in work)
    synchronous = len({task.offset for task in work}) == 1
    origin = work[0].offset if synchronous else 0
    if policy == "EDF" and implicit:
        return decided("schedulable", "edf_implicit_utilization", "U<=1 is exact for implicit EDF, including offsets (Thm53/Cor54, pp.42--43).")
    if policy in ("RM", "DM") and constrained:
        analysis = response_time_analysis(work, policy, limits)
        if analysis.status in ("schedulable", "unschedulable"):
            return CorePlan(core_id, values, analysis)
    elif policy == "EDF":
        strengthened = [replace(task, offset=0, deadline=min(task.deadline, task.period)) for task in work]
        analysis = response_time_analysis(strengthened, "DM", limits)
        if analysis.status == "schedulable":
            return CorePlan(core_id, values, Analysis("schedulable", "edf_strengthened_dm_envelope",
                "Derived sufficient certificate: stricter synchronous DM RTA, EDF optimality, offset theorem, then deadline relaxation (Thm29,52,55).",
                u, analysis.responses, analysis.iterations))
    if policy in ("RM", "DM") and not synchronous and not constrained:
        return decided("unsupported", "asynchronous_arbitrary_ftp_not_in_catalogue",
                       "The supplied course catalogue gives no general FTP feasibility interval for unequal offsets with D>T; no direct proof decided this core.")
    unknown = Analysis("inconclusive", "simulation_required", "No applicable analytical certificate decided this core.", u)
    if synchronous:
        if policy in ("RM", "DM") and constrained:
            dmax = max(task.deadline for task in work)
            try:
                busy, _ = first_busy_period(work, limits)
            except ResourceLimit:
                busy = None
            if busy is not None and busy < dmax:
                bound, method, source = busy, "first_busy_period_ftp", "Theorem40, p.33"
            else:
                bound, method, source = dmax, "ftp_synchronous_dmax", "Corollary32, p.29"
        else:
            bound, _ = first_busy_period(work, limits)
            method = "first_busy_period_edf" if policy == "EDF" else "first_busy_period_ftp"
            source = "Corollary59, p.44" if policy == "EDF" else "Theorem40, p.33"
        return CorePlan(core_id, values, unknown, Interval(origin, origin + bound, origin, method, source))
    local_h = hyperperiod(work)
    max_offset = max(task.offset for task in work)
    broad = max_offset + 2 * local_h
    if policy == "EDF":
        interval = Interval(0, broad, 0, "edf_asynchronous_periodic", "Corollary63, p.46; U<=1 checked")
    else:
        tight = asynchronous_ftp_start(work, policy) + local_h
        interval = Interval(0, min(tight, broad), 0, "ftp_asynchronous_periodic", "Theorem44 and Theorem45/Corollary46, pp.35--36")
    return CorePlan(core_id, values, unknown, interval)


# %% Event-driven, partitioned execution with retained overlapping Jobs

class _EventBudget:
    def __init__(self, maximum: int) -> None:
        self.maximum = maximum
        self.count = 0

    def use(self) -> None:
        if self.count >= self.maximum:
            raise ResourceLimit("simulation exceeded its {}-event operational guard".format(self.maximum))
        self.count += 1


def _simulate(plans: List[CorePlan], request: Request, assignments: Dict[str, int], limits: Limits,
              collect_trace: bool, diagnostic: bool = False) -> ProjectResult:
    """Execute only cores with intervals; every active core shares one clock.

    At a boundary: finish work, retire completed Jobs, check deadlines, then
    release new Jobs. First misses are audited before same-boundary releases.
    Jobs released exactly at a completed interval endpoint may remain as a
    frozen final snapshot; they never execute or cause a later false miss.
    """
    result = ProjectResult("running", None, False, True, "Simulation in progress.", request, dict(assignments), plans)
    ends = {plan.core_id: plan.interval.end for plan in plans if plan.interval is not None}
    active = {core for core, end in ends.items() if end > 0}
    jobs: Dict[int, Dict[Tuple[int, int], Job]] = {core: {} for core in ends}
    releases: List[Tuple[int, int, int, Task]] = []
    for plan in plans:
        if plan.core_id not in active:
            continue
        for task in plan.tasks:
            if task.wcet > 0 and task.offset <= ends[plan.core_id]:
                heapq.heappush(releases, (task.offset, task.order, plan.core_id, task))
    budget = _EventBudget(limits.max_events)
    last_segment: Dict[int, int] = {}
    now = 0

    def snapshot() -> None:
        result.end_time = now
        result.event_count = budget.count
        result.final_jobs = [job.as_dict() for core in sorted(jobs) for _, job in sorted(jobs[core].items())]
        result.segments.sort(key=lambda segment: (segment["start"], segment["core_id"], segment["end"]))

    def release_due() -> None:
        while releases and releases[0][0] == now:
            _, _, core, task = heapq.heappop(releases)
            if core not in active:
                continue
            budget.use()
            number = (now - task.offset) // task.period + 1
            job = Job(task, number, now, now + task.deadline, task.wcet, core)
            jobs[core][(task.order, number)] = job
            if collect_trace:
                identity = {"core_id": core, "task_id": task.task_id, "job_number": number}
                result.markers.append(dict(identity, kind="release", time=now))
                result.markers.append(dict(identity, kind="deadline", time=job.deadline))
            following = now + task.period
            if following <= ends[core]:
                heapq.heappush(releases, (following, task.order, core, task))

    def append_span(core: int, job: Optional[Job], end: int) -> None:
        if not collect_trace:
            return
        span = {"kind": "execution" if job else "idle", "start": now, "end": end, "core_id": core,
                "task_id": job.task.task_id if job else None, "job_number": job.number if job else None}
        if job:
            span.update(release_time=job.release, absolute_deadline=job.deadline)
        previous = last_segment.get(core)
        if previous is not None:
            old = result.segments[previous]
            if old["end"] == now and all(old[key] == span[key] for key in ("kind", "task_id", "job_number")):
                old["end"] = end
                return
        result.segments.append(span)
        last_segment[core] = len(result.segments) - 1

    try:
        release_due()
        while active:
            running = {core: min(jobs[core].values(), key=lambda job: job_priority(job, request.algorithm), default=None) for core in active}
            candidates = [ends[core] for core in active]
            candidates.extend(now + job.remaining for job in running.values() if job is not None)
            candidates.extend(job.deadline for core in active for job in jobs[core].values())
            if releases:
                candidates.append(releases[0][0])
            following = min(candidates)
            if following <= now:
                raise RuntimeError("internal event ordering failed to advance the clock")
            budget.use()
            delta = following - now
            for core in sorted(active):
                job = running[core]
                append_span(core, job, following)
                if job is not None:
                    job.remaining -= delta
                jobs[core] = {key: value for key, value in jobs[core].items() if value.remaining > 0}
            now = following
            missed = [job for core in active for job in jobs[core].values() if job.deadline <= now]
            if missed:
                witness = min(missed, key=lambda job: (job.deadline, job.core_id, job.task.order, job.number))
                result.first_miss = dict(witness.as_dict(), time=now)
                if collect_trace:
                    result.markers.append({"kind": "miss", "time": now, "core_id": witness.core_id,
                                           "task_id": witness.task.task_id, "job_number": witness.number})
                result.status, result.exit_code, result.complete = "unschedulable_simulated", 4, True
                result.reason = "An unfinished Job reached its absolute deadline; all simulation stopped before boundary releases."
                snapshot()
                return result
            release_due()
            active = {core for core in active if now < ends[core]}
        result.status = "witness_complete" if diagnostic else "schedulable"
        result.exit_code = None if diagnostic else 0
        result.complete = not diagnostic
        result.reason = ("Finite diagnostic prefix completed without a miss; this is not a lifetime feasibility proof."
                         if diagnostic else "Every required per-core theorem-backed feasibility interval completed without a miss.")
    except ResourceLimit as error:
        result.status, result.exit_code, result.complete = "resource_limit", 5, False
        result.reason = str(error) + "; no scheduling verdict is inferred from this incomplete prefix."
    snapshot()
    return result


# %% Public project and finite-diagnostic runners

def run_project(tasks: Iterable[Task], request: Request, limits: Optional[Limits] = None,
                collect_trace: bool = True) -> ProjectResult:
    """Return assignment codes0..4; operational exhaustion is separate code5.

    All cores are planned before any simulation. A valid analytical negative
    is decisive; otherwise unsupported course scope stops before partial CPU
    simulation can be mistaken for a complete project result.
    """
    values = validate_tasks(tasks)
    limits = limits or Limits()
    partition = partition_tasks(values, request)
    if partition.failed:
        return ProjectResult("partition_failed", 1, True, False,
                             "The selected {} / {} greedy partition could not place {}.".format(request.heuristic, request.sort_order, partition.failed_task.task_id),
                             request, partition.assignments)
    plans: List[CorePlan] = []
    for core, core_tasks in partition.cores.items():
        try:
            plans.append(plan_core(core_tasks, request.algorithm, core, limits))
        except ResourceLimit as error:
            plans.append(CorePlan(core, core_tasks, Analysis("inconclusive", "analysis_resource_limit", str(error), utilization(core_tasks))))
    negative = next((plan for plan in plans if plan.analysis.status == "unschedulable"), None)
    if negative is not None:
        return ProjectResult("unschedulable_analytical", 3, True, False,
                             "Core {}: {}".format(negative.core_id, negative.analysis.reason), request, partition.assignments, plans)
    unsupported = next((plan for plan in plans if plan.analysis.status == "unsupported"), None)
    if unsupported is not None:
        return ProjectResult("unsupported", 2, True, False,
                             "Core {}: {}".format(unsupported.core_id, unsupported.analysis.reason), request, partition.assignments, plans)
    incomplete = next((plan for plan in plans if plan.analysis.status == "inconclusive" and plan.interval is None), None)
    if incomplete is not None:
        return ProjectResult("resource_limit", 5, False, False,
                             "Core {}: {}".format(incomplete.core_id, incomplete.analysis.reason), request, partition.assignments, plans)
    if not any(plan.requires_simulation for plan in plans):
        return ProjectResult("schedulable", 0, True, False, "All materialized cores have positive analytical certificates.", request, partition.assignments, plans)
    return _simulate(plans, request, partition.assignments, limits, collect_trace)


def simulate_diagnostic(tasks: Iterable[Task], request: Request, horizon: int = 12,
                        limits: Optional[Limits] = None, collect_trace: bool = True) -> ProjectResult:
    """Draw an explicit finite prefix even when analysis could skip execution.

    A real missed deadline is a valid code4 witness. No miss by an arbitrary
    horizon returns exit_code=None, complete=False, status=witness_complete.
    This prevents a learning plot from becoming a false lifetime certificate.
    """
    _integer(horizon, "horizon", 1)
    values = validate_tasks(tasks)
    limits = limits or Limits()
    partition = partition_tasks(values, request)
    if partition.failed:
        return ProjectResult("partition_failed", 1, True, False,
                             "The requested greedy partition failed; no diagnostic schedule was generated.", request, partition.assignments)
    plans = [CorePlan(core, rows, Analysis("inconclusive", "diagnostic", "Analytical shortcuts intentionally bypassed for a finite witness.", utilization(rows)),
                      Interval(0, horizon, 0, "bounded_diagnostic", "User-selected finite horizon; not a feasibility theorem"))
             for core, rows in partition.cores.items()]
    return _simulate(plans, request, partition.assignments, limits, collect_trace, diagnostic=True)
