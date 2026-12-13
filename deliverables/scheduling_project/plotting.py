"""Dependency-free SVG execution charts for the standalone scheduler.

Bars are drawn only from recorded CPU execution; analytical results do not
invent a schedule. SVGs are viewable in a browser and directly in Jupyter.
"""
from pathlib import Path
from hashlib import sha256
import colorsys
import xml.etree.ElementTree as ET


def _task_color(task_id):
    # Parser-generated IDs get separated hues, rather than nearby hash colors.
    palette = ("#426da8", "#b06c21", "#218452", "#b44252", "#7653a3",
               "#237f90", "#8b6445", "#a65386", "#8e7a20", "#526b81")
    name = str(task_id)
    if name.startswith("T") and name[1:].isdigit():
        return palette[(int(name[1:]) - 1) % len(palette)]
    hue = int(sha256(str(task_id).encode("utf-8")).hexdigest()[:8], 16) / 0xFFFFFFFF
    rgb = colorsys.hsv_to_rgb(hue, 0.53, 0.72)
    return "#" + "".join("{:02x}".format(round(channel * 255)) for channel in rgb)


def gantt_svg(result, title="Periodic task execution", width=1250,
              time_window=None, max_segments=5000):
    """Return a standalone SVG string from ProjectResult or its JSON dict.

    Optional time_window=(left,right) clips the view, never the evidence.
    A display cap is explicitly stated; the caller's result is untouched.
    """
    data = result.as_dict() if hasattr(result, "as_dict") else result
    if not isinstance(data, dict):
        raise TypeError("result must be a ProjectResult or dictionary")
    if width < 400 or max_segments < 1:
        raise ValueError("width must be >=400 and max_segments positive")
    segments = data.get("segments", [])
    cores = sorted({segment["core_id"] for segment in segments})
    end_time = data.get("end_time", 0)
    left, right = (0, max(1, end_time)) if time_window is None else time_window
    if left < 0 or right <= left:
        raise ValueError("time_window must satisfy 0 <= left < right")
    visible = [span for span in segments if span["end"] > left and span["start"] < right]
    omitted = max(0, len(visible) - max_segments)
    visible = visible[:max_segments]
    task_ids = sorted({span["task_id"] for span in visible if span.get("task_id") is not None})
    legend_rows = (len(task_ids) + 7) // 8
    lane_height = 72
    top, bottom, x0, x1 = 110, 85 + 25 * legend_rows, 90, width - 35
    height = top + max(1, len(cores)) * lane_height + bottom
    namespace = "http://www.w3.org/2000/svg"
    ET.register_namespace("", namespace)
    root = ET.Element("{" + namespace + "}svg", {
        "width": str(width), "height": str(height),
        "viewBox": "0 0 {} {}".format(width, height), "role": "img",
        "aria-label": str(title),
    })

    def add(tag, attrs=None, text=None, parent=None):
        element = ET.SubElement(root if parent is None else parent,
                                "{" + namespace + "}" + tag,
                                {key: str(value) for key, value in (attrs or {}).items()})
        if text is not None:
            element.text = str(text)
        return element

    def label(x, y, value, **attrs):
        return add("text", dict({"x": x, "y": y, "font-size": 13,
                                 "fill": "#24364b", "font-family": "sans-serif"}, **attrs), value)

    def scale(time):
        # Form the ratio first to avoid float conversion of enormous Python ints.
        return x0 + (x1 - x0) * ((time - left) / (right - left))

    add("rect", {"width": width, "height": height, "fill": "#ffffff"})
    label(24, 30, title, **{"font-size": 20, "font-weight": "bold"})
    request = data.get("request", {})
    code = data.get("exit_code")
    subtitle = "{} | {} | exit {} | {} events".format(
        request.get("algorithm", ""), data.get("status", ""),
        "none" if code is None else code, data.get("event_count", 0))
    label(24, 54, subtitle)
    if data.get("status") == "witness_complete":
        label(24, 78, "Finite diagnostic prefix: no miss here does not prove lifetime feasibility.", fill="#8a4b08")
    if omitted:
        label(24, 94, "Display limited to {} spans; {} further spans omitted. JSON evidence is unchanged.".format(max_segments, omitted), fill="#8a4b08")
    elif time_window is not None:
        label(24, 94, "Visible time window: [{}, {}]. Full evidence is unchanged.".format(left, right))
    if not segments:
        label(24, top + 20, "No CPU trace was recorded. See the analytical certificate or request a diagnostic run.")
        label(24, top + 46, "No execution bars are inferred from a schedulability result.")
        return ET.tostring(root, encoding="unicode")
    lane_y = {core: top + index * lane_height for index, core in enumerate(cores)}
    for core, y in lane_y.items():
        label(18, y + 26, "CPU {}".format(core), **{"font-weight": "bold"})
        add("rect", {"x": x0, "y": y, "width": x1 - x0, "height": 40,
                     "fill": "#f4f7f9", "stroke": "#dce4eb"})
    # Evenly spaced rational tick positions work for arbitrary-size integer time.
    for index in range(11):
        time = left + (right - left) * index // 10
        x = scale(time)
        add("line", {"x1": x, "x2": x, "y1": top - 8,
                     "y2": top + len(cores) * lane_height - 20,
                     "stroke": "#dbe4eb", "stroke-dasharray": "3 4"})
        if index == 0 or time != left + (right - left) * (index - 1) // 10:
            label(x, top + len(cores) * lane_height + 3, time, **{"text-anchor": "middle", "font-size": 11})
    for span in visible:
        core = span["core_id"]
        y = lane_y[core]
        start, end = max(left, span["start"]), min(right, span["end"])
        x, bar_width = scale(start), max(0.2, scale(end) - scale(start))
        task = span.get("task_id")
        idle = task is None
        name = "Idle" if idle else "{}#{}".format(task, span["job_number"])
        rect = add("rect", {"x": x, "y": y + 1, "width": bar_width, "height": 38,
                            "fill": "#e3e9ed" if idle else _task_color(task), "stroke": "#ffffff"})
        add("title", text="CPU {} {} [{}, {})".format(core, name, span["start"], span["end"]), parent=rect)
        if bar_width > max(26, len(name) * 7):
            label(x + bar_width / 2, y + 25, name,
                  **{"text-anchor": "middle", "font-size": 12,
                     "fill": "#536575" if idle else "white"})
    # Dense marker sets remain in JSON. Cap only the visual overlay explicitly.
    local_ends = {plan["core_id"]: plan["interval"]["end"]
                  for plan in data.get("cores", []) if plan.get("interval")}
    markers = [marker for marker in data.get("markers", [])
               if left <= marker["time"] <= min(right, local_ends.get(marker["core_id"], right))
               and marker["core_id"] in lane_y]
    marker_cap = max_segments * 2
    ordinary = [marker for marker in markers if marker["kind"] != "miss"]
    shown = ordinary[:marker_cap] + [marker for marker in markers if marker["kind"] == "miss"]
    for marker in shown:
        x, y = scale(marker["time"]), lane_y[marker["core_id"]]
        kind = marker["kind"]
        color = "#c61e35" if kind == "miss" else _task_color(marker["task_id"])
        if kind == "release":
            shape = add("path", {"d": "M {},{} l -4,-8 h 8 z".format(x, y - 1), "fill": color})
        elif kind == "deadline":
            shape = add("path", {"d": "M {},{} l -4,7 h 8 z".format(x, y + 42), "fill": color})
        else:
            shape = add("line", {"x1": x, "x2": x, "y1": y - 12, "y2": y + 53,
                                 "stroke": color, "stroke-width": 3})
            label(min(x + 5, x1 - 130), y + 64,
                  "MISS {}#{} @ {}".format(marker["task_id"], marker["job_number"], marker["time"]),
                  fill=color, **{"font-size": 11, "font-weight": "bold"})
        add("title", text="{} {}#{} at {}".format(kind, marker["task_id"], marker["job_number"], marker["time"]), parent=shape)
    footer_y = top + len(cores) * lane_height + 29
    label(24, footer_y, "Time →   |   top triangle: release   |   bottom triangle: deadline   |   red line: missed deadline", **{"font-size": 11})
    if len(ordinary) > marker_cap:
        label(24, footer_y + 17, "{} ordinary markers omitted from this view; inspect full JSON evidence.".format(len(ordinary) - marker_cap), fill="#8a4b08", **{"font-size": 10})
    for index, task in enumerate(task_ids):
        x, y = 28 + (index % 8) * ((width - 50) / 8), footer_y + 29 + (index // 8) * 25
        add("rect", {"x": x, "y": y - 11, "width": 12, "height": 12, "fill": _task_color(task)})
        label(x + 18, y, task, **{"font-size": 11})
    return ET.tostring(root, encoding="unicode")


def plot_gantt_svg(result, path, title="Periodic task execution", **options):
    """Write an SVG and return its Path; creates parent export folders."""
    destination = Path(path)
    destination.parent.mkdir(parents=True, exist_ok=True)
    destination.write_text(gantt_svg(result, title=title, **options), encoding="utf-8")
    return destination
