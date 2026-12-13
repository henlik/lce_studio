<script setup lang="ts">
import { maintenanceReloading } from "./draftStorage";
import { focusField } from "./validationFocus";
import { useWorkspaceDraft } from "./composables/useWorkspaceDraft";
import { useActionFeedback } from "./composables/useNotifications";
import DraftStatus from "./components/DraftStatus.vue";
import StudioMaintenance from "./components/StudioMaintenance.vue";
import StudioNotifications from "./components/StudioNotifications.vue";
import type {AspectContext,AspectEditorRequest} from "./definitionTypes";
import {roadmapProgress} from "./implementationProgress";
const maintenanceOpen = ref(false);
const access = withDefaults(defineProps<{canMaintain?: boolean;canWrite?:boolean}>(), {canMaintain: false,canWrite:true});
const ComponentDefinitionWorkbench = defineAsyncComponent(() => import("./components/ComponentDefinitionWorkbench.vue"));
const ComponentWorkspace = defineAsyncComponent(() => import("./components/ComponentWorkspace.vue"));
import StudioNavigation from "./components/StudioNavigation.vue";
import {capabilityLocation, workspaceLocation, canOpenCapability, type StudioView} from "./studioBlueprint";
const BlueprintWorkbench = defineAsyncComponent(() => import("./components/BlueprintWorkbench.vue"));
import {
  computed,
  defineAsyncComponent,
  nextTick,
  onMounted,
  onUnmounted,
  ref,
  watch,
} from "vue";
import {
  VueFlow,
  MarkerType,
  useVueFlow,
  type Connection,
  type NodeDragEvent,
  type NodeMouseEvent,
  type EdgeMouseEvent,
} from "@vue-flow/core";
import { Background } from "@vue-flow/background";
import {
  Activity,
  ArrowDownToLine,
  ArrowUpFromLine,
  ArrowRight,
  Box,
  Check,
  CheckCircle2,
  ChevronDown,
  CircleAlert,
  CircleDot,
  Database,
  FileCheck2,
  FlaskConical,
  FolderOpen,
  GitBranch,
  LoaderCircle,
  Monitor,
  Minus,
  Pause,
  Play,
  Plus,
  RotateCcw,
  Save,
  Send,
  Server,
  Settings2,
  ShieldCheck,
  SkipForward,
  Trash2,
  X,
  XCircle,
  PanelLeftClose,
  PanelLeftOpen,
  PanelRightClose,
  PanelRightOpen,
} from "lucide-vue-next";
import StudioNode from "./components/StudioNode.vue";
import StudioRibbon from "./components/StudioRibbon.vue";
import InspectionWorkbench from "./components/InspectionWorkbench.vue";
const ConfigurationProjectEditor = defineAsyncComponent(() => import("./components/ConfigurationProjectEditor.vue"));
const SystemWorkbench = defineAsyncComponent(() => import("./components/SystemWorkbench.vue"));
import type { InspectionCase } from "./inspection";
import CanvasControls from "./components/CanvasControls.vue";
import { useCanvasFocus } from "./composables/useCanvasFocus";
import DeploymentEditor from "./components/DeploymentEditor.vue";
import InfrastructureResults from "./components/InfrastructureResults.vue";
import ComponentCatalog from "./components/ComponentCatalog.vue";
import RoutingResults from "./components/RoutingResults.vue";
import BehaviorWorkbench from "./components/BehaviorWorkbench.vue";
import DataWorkbench from "./components/DataWorkbench.vue";
import StateWorkbench from "./components/StateWorkbench.vue";
const DeliveryWorkbench = defineAsyncComponent(
  () => import("./components/DeliveryWorkbench.vue"),
);
const WorkflowWorkbench = defineAsyncComponent(
  () => import("./components/WorkflowWorkbench.vue"),
);
const ExperimentWorkbench = defineAsyncComponent(() => import("./components/ExperimentWorkbench.vue"));
import { api, APIError } from "./api";
import type {
  ComponentNode,
  Link,
  NodeKind,
  PackageLock,
  Project,
  Requirement,
  Run,
  Validation,
} from "./types";

const project = ref<Project | null>(null);
const projects = ref<Project[]>([]);
const runs = ref<Run[]>([]);
const currentRun = ref<Run | null>(null);
const view = ref<StudioView>("system");
const selectedCapability = ref("");
const conformanceRequest = ref(0);
const libraryRequest = ref<{nonce:number;section:string}>();
function openTimingCatalog(){view.value='design';showCatalog.value=true;}
const navigationContext = computed(() => capabilityLocation(view.value === 'blueprint' || view.value === 'component-workspace' ? selectedCapability.value : workspaceLocation(view.value) || ''));
const navigationBreadcrumb = computed(() => {
  const context = navigationContext.value;
  return context ? `${context.plane.label} / ${context.group.label} / ${context.capability.label}` : 'Product blueprint / Engineering, runtime and shared foundations';
});
function inspectCapability(id = '') {
  configurationOrigin.value = null;
  selectedCapability.value = id;
  view.value = 'blueprint';
  closeMobileNavigation();
}
function openCapability(id: string) {
  configurationOrigin.value = null;
  const item = capabilityLocation(id)?.capability;
  if (!item || !canOpenCapability(item)) { inspectCapability(id); return; }
  if (item.aspect) {
    selectedCapability.value = id;
    componentRequest.value = {nonce: Date.now(), aspect: item.aspect};
    view.value = 'component-workspace';
  } else if (item.action === 'catalog' || item.action === 'services') {
    view.value = 'system';
    libraryRequest.value={nonce:Date.now(),section:item.action==='services'?'services':'components'};
  } else {
    view.value = item.id === 'conformance' ? 'system' : item.view!;
    if (item.id === 'conformance') conformanceRequest.value++;
  }
  closeMobileNavigation();
}
const configurationOrigin = ref<'system'|'definitions'|null>(null);
const configurationOpened = ref(false);
const configurationCatalogRequest = ref(0);
const systemWorkbench = ref<InstanceType<typeof SystemWorkbench>|null>(null);
const configurationVisible = computed(() => configurationOrigin.value !== null && view.value === configurationOrigin.value);
function openConfiguration(origin:'system'|'definitions') {
  configurationOpened.value = true;
  configurationOrigin.value = origin;
}
function returnFromConfiguration() { configurationOrigin.value = null; }
async function openConfigurationSystem(design:any) {
  try {
    if (!systemWorkbench.value) return;
    await systemWorkbench.value.applyConfiguration(design);
    configurationOrigin.value = null;
    view.value = 'system';
  } catch (e) { fail(e); }
}
const definitionsOpened = ref(false);
const componentWorkspaceOpened = ref(false);
const componentRequest = ref<{nonce:number;aspect:'interface'|'data'|'state'|'messages'|'workflow'|'children'}>();
const aspectContext = ref<AspectContext|null>(null);
function openDefinitionAspect(request:AspectEditorRequest) {
  const workspace=request.workspace;
  if(!['components','data','state','messages','workflows'].includes(workspace))return;
  aspectContext.value=null;
  inspectionRequests.value[workspace]={nonce:Date.now(),body:{...request.body,aspectContext:request.context}};
  view.value=workspace as StudioView;
}
function aspectOpened(context:AspectContext){aspectContext.value=context;}
const inspectionOpened = ref(false);
const systemOpened = ref(true);
const inspectionRequests = ref<Record<string, {nonce: number; body: Record<string, any>}>>({});
async function openInspection(item: InspectionCase) {
 if (item.body.project) {
  if (needsProjectDiscard.value && !confirm("Replace the current draft with this inspection exercise? A recovery checkpoint is retained.")) return;
  adopt(JSON.parse(JSON.stringify(item.body.project)), false);
 } else { inspectionRequests.value[item.workspace] = { nonce: Date.now(), body: item.body }; }
 view.value = item.workspace;
}
const workbenchOpened = ref(false);
const dataOpened = ref(false);
const stateOpened = ref(false);
const messagesOpened = ref(false);
const workflowsOpened = ref(false);
const experimentsOpened = ref(false);
const experimentModelOpen = ref(false);
function openExperimentModel(kind: "component" | "state", body: unknown) {
  const workspace = kind === "state" ? "state" : "components";
  aspectContext.value = null;
  experimentModelOpen.value = true;
  inspectionRequests.value[workspace] = { nonce: Date.now(), body: kind === "state" ? { machine: body } : { bundle: body } };
  view.value = workspace;
}
function returnToExperiment() { experimentModelOpen.value = false; view.value = "experiments"; }
const definitionView = computed(
  () =>
    view.value === "components" ||
    view.value === "component-workspace" ||
    view.value === "data" ||
    view.value === "state" ||
    view.value === "messages" ||
    view.value === "definitions" || view.value === "workflows" || view.value === "inspection" || view.value === "system" || view.value === "blueprint" || view.value === "experiments",
);
watch(view, (next, previous) => {
  if (next !== previous) configurationOrigin.value = null;
  if (next === "definitions") definitionsOpened.value = true;
  if (next === "component-workspace") componentWorkspaceOpened.value = true;
  if (aspectContext.value && next !== aspectContext.value.workspace) aspectContext.value = null;
  if (next === "system") systemOpened.value = true;
  if (next === "inspection") inspectionOpened.value = true;
  if (next === "components") workbenchOpened.value = true;
  if (next === "data") dataOpened.value = true;
  if (next === "state") stateOpened.value = true;
  if (next === "messages") messagesOpened.value = true;
  if (next === "workflows") workflowsOpened.value = true;
  if (next === "experiments") experimentsOpened.value = true;
  if (!["experiments", "components", "state"].includes(next)) experimentModelOpen.value = false;
});
const inspector = ref<"properties" | "scenario">("scenario");
const selectedNodeId = ref("");
const selectedEdgeId = ref("");
const busy = ref("");
const error = ref("");
const notice = ref("");
const connected = ref(false);
const validation = ref<Validation | null>(null);
const saved = ref("");
const pristineProjectStamp = ref("");
const showProjects = ref(false);
const showRunHistory = ref(false);
const railCollapsed = ref(window.matchMedia("(max-width: 1050px)").matches);
const paletteCollapsed = ref(window.matchMedia("(max-width: 1050px)").matches);
const inspectorCollapsed = ref(window.matchMedia("(max-width: 850px)").matches);
const compactCanvas = ref(window.matchMedia("(max-width: 850px)").matches);
const designWrapper = ref<HTMLElement | null>(null);
const showCatalog = ref(false);
const importInput = ref<HTMLInputElement | null>(null);
const replayIndex = ref(-1);
const playing = ref(false);
const replaySpeed = ref(120);
const {
  fitView,
  setViewport,
  zoomIn,
  zoomOut,
  viewport,
  minZoom,
  maxZoom,
  dimensions,
  getNodes,
} = useVueFlow("studio-model");
const {
  expanded: designExpanded,
  toggleExpand: toggleDesignExpand,
  restore: restoreDesign,
  scheduleLayout: designLayoutChanged,
} = useCanvasFocus(designWrapper, requestProjectFit);
function togglePalette(force?: boolean) {
  paletteCollapsed.value =
    force === undefined ? !paletteCollapsed.value : !force;
  if (compactCanvas.value && !paletteCollapsed.value)
    inspectorCollapsed.value = true;
  designLayoutChanged();
}
function toggleInspector(force?: boolean) {
  inspectorCollapsed.value =
    force === undefined ? !inspectorCollapsed.value : !force;
  if (compactCanvas.value && !inspectorCollapsed.value)
    paletteCollapsed.value = true;
  designLayoutChanged();
}
function closeMobileNavigation() {
  if (window.matchMedia("(max-width: 600px)").matches)
    railCollapsed.value = true;
}
function updateResponsive() {
  const compact = window.matchMedia("(max-width: 850px)").matches;
  if (compact && !compactCanvas.value) {
    paletteCollapsed.value = true;
    inspectorCollapsed.value = true;
  }
  compactCanvas.value = compact;
  closeMobileNavigation();
}
watch(view, (next) => {
  if (next !== "design") restoreDesign(false);
});
watch([showCatalog, showProjects, showRunHistory], (values) => {
  if (values.some(Boolean)) restoreDesign(false);
});
watch(error, (value) => {
  if (value) restoreDesign(false);
});
watch(railCollapsed, designLayoutChanged);

let pendingProjectFit = false;
let projectFitRevision = 0;
let projectFitFrame: number | undefined;
function requestProjectFit() {
  pendingProjectFit = true;
  projectFitRevision++;
  void fitAdoptedProject();
}
async function fitAdoptedProject() {
  if (!pendingProjectFit || view.value !== "design") return;
  const revision = projectFitRevision;
  await nextTick();
  if (revision !== projectFitRevision) return;
  if (projectFitFrame !== undefined) cancelAnimationFrame(projectFitFrame);
  projectFitFrame = requestAnimationFrame(async () => {
    projectFitFrame = undefined;
    if (
      revision !== projectFitRevision ||
      !pendingProjectFit ||
      view.value !== "design" ||
      !project.value
    )
      return;
    if (!project.value.nodes.length) {
      if (!dimensions.value.width || !dimensions.value.height) return;
      const reset = await setViewport({ x: 0, y: 0, zoom: 1 });
      if (reset && revision === projectFitRevision) pendingProjectFit = false;
      return;
    }
    const nodes = getNodes.value;
    if (
      !dimensions.value.width ||
      !dimensions.value.height ||
      nodes.length !== project.value.nodes.length ||
      project.value.nodes.some(
        (n) =>
          !nodes.some(
            (rendered) =>
              rendered.id === n.id &&
              rendered.dimensions.width > 0 &&
              rendered.dimensions.height > 0,
          ),
      )
    )
      return;
    const fitted = await fitView({
      padding: 0.16,
      maxZoom: 1,
      nodes: project.value.nodes.map((n) => n.id),
    });
    if (fitted && revision === projectFitRevision) pendingProjectFit = false;
  });
}
watch(
  () => [view.value, dimensions.value.width, dimensions.value.height],
  fitAdoptedProject,
  { flush: "post" },
);
let replayTimer: ReturnType<typeof setInterval> | undefined;
let noticeTimer: ReturnType<typeof setTimeout> | undefined;
const clone = <T,>(value: T): T => JSON.parse(JSON.stringify(value));
const stableJSON = (value: unknown): string =>
  JSON.stringify(value, (_key, v) =>
    v && typeof v === "object" && !Array.isArray(v)
      ? Object.fromEntries(
          Object.entries(v).sort(([a], [b]) => a.localeCompare(b)),
        )
      : v,
  );
const uid = (prefix: string) => `${prefix}-${crypto.randomUUID().slice(0, 8)}`;
function emptyProject(): Project {
  return {
    schemaVersion: 1,
    id: uid("project"),
    name: "Untitled system",
    description: "",
    nodes: [],
    edges: [],
    requirements: [],
    scenario: {
      requestCount: 12,
      intervalMs: 40,
      timeoutMs: 100,
      maxRetries: 2,
      dropFirstResponse: false,
      jitterMs: 0,
      seed: 42,
    },
  };
}

const dirty = computed(
  () => !!project.value && stableJSON(project.value) !== saved.value,
);
const needsProjectDiscard = computed(
  () => dirty.value && stableJSON(project.value) !== pristineProjectStamp.value,
);
const selectedNode = computed(() =>
  project.value?.nodes.find((n) => n.id === selectedNodeId.value),
);
const selectedEdge = computed(() =>
  project.value?.edges.find((e) => e.id === selectedEdgeId.value),
);
const selectedProfile = computed(() => {
  const reference = selectedNode.value?.component;
  return reference
    ? project.value?.packages?.find(
        (p) =>
          p.package.id === reference.packageId &&
          p.package.version === reference.version &&
          p.digest === reference.digest,
      )
    : undefined;
});
const selectedEdgeFromRouter = computed(
  () =>
    project.value?.nodes.find((n) => n.id === selectedEdge.value?.source)
      ?.type === "router",
);
const routeShare = computed(() => {
  if (!selectedEdge.value || !selectedEdgeFromRouter.value) return 0;
  const total = project
    .value!.edges.filter((e) => e.source === selectedEdge.value!.source)
    .reduce((sum, e) => sum + (Number(e.routeWeight) || 1), 0);
  return (100 * (Number(selectedEdge.value.routeWeight) || 1)) / total;
});
const runStale = computed(
  () =>
    !!currentRun.value &&
    !!project.value &&
    stableJSON(currentRun.value.project) !== stableJSON(project.value),
);
const timingReplayVisible = computed(() => !!currentRun.value && !definitionView.value && view.value !== 'plan');
watch(timingReplayVisible, visible => { if (!visible) pause(); });
const currentEvent = computed(
  () => currentRun.value?.events?.[replayIndex.value],
);
const passCount = computed(
  () => currentRun.value?.verdicts.filter((v) => v.passed).length || 0,
);
function focusProjectIssue(path: string) {
  const node = path.match(/^nodes\[(\d+)\]/),
    edge = path.match(/^edges\[(\d+)\]/);
  if (node || edge) {
    view.value = "design";
    inspectorCollapsed.value = false;
    inspector.value = "properties";
    selectedNodeId.value = node
      ? project.value?.nodes[Number(node[1])]?.id || ""
      : "";
    selectedEdgeId.value = edge
      ? project.value?.edges[Number(edge[1])]?.id || ""
      : "";
    focusField(
      document.querySelector(".studio-shell"),
      ".inspector-content input",
    );
  } else if (
    path.startsWith("infrastructure") ||
    path.startsWith("placements")
  ) {
    view.value = "deployment";
    focusField(
      document.querySelector(".studio-shell"),
      ".deployment-workspace input",
    );
  } else if (path.startsWith("scenario")) {
    view.value = "design";
    inspectorCollapsed.value = false;
    inspector.value = "scenario";
    focusField(
      document.querySelector(".studio-shell"),
      ".inspector-content input",
    );
  } else {
    view.value = "plan";
    focusField(
      document.querySelector(".studio-shell"),
      ".plan-workspace input, .plan-workspace textarea",
    );
  }
}
const flowNodes = computed(
  () =>
    project.value?.nodes.map((n, index) => ({
      id: n.id,
      type: n.type,
      position: n.position,
      data: {
        node: n,
        active: !runStale.value && currentEvent.value?.nodeId === n.id,
      },
      selected: n.id === selectedNodeId.value,
      class: validation.value?.issues.some(
        (i) =>
          i.path === `nodes[${index}]` || i.path.startsWith(`nodes[${index}].`),
      )
        ? "invalid-definition-node"
        : "",
    })) || [],
);
const flowEdges = computed(
  () =>
    project.value?.edges.map((e) => ({
      id: e.id,
      source: e.source,
      target: e.target,
      type: "smoothstep",
      label: `${project.value?.nodes.find((n) => n.id === e.source)?.type === "router" ? `w${e.routeWeight || 1} · ` : ""}${e.latencyMs} ms`,
      markerEnd: MarkerType.ArrowClosed,
      selected: e.id === selectedEdgeId.value,
      style: {
        stroke:
          e.id === selectedEdgeId.value ||
          (!runStale.value && currentEvent.value?.edgeId === e.id)
            ? "#0d9488"
            : "#718399",
        strokeWidth:
          e.id === selectedEdgeId.value ||
          (!runStale.value && currentEvent.value?.edgeId === e.id)
            ? 2.5
            : 1.6,
      },
      labelStyle: { fill: "#4b6075", fontSize: 11 },
      labelBgStyle: { fill: "#f2f6fa", fillOpacity: 0.95 },
      labelBgPadding: [6, 3] as [number, number],
    })) || [],
);
const visibleEvents = computed(() => {
  const events = currentRun.value?.events || [];
  const at = replayIndex.value < 0 ? 0 : Math.max(0, replayIndex.value - 6);
  return events.slice(at, at + 18);
});
const ruleLabels: Record<string, string> = {
  no_duplicates: "No duplicate writes",
  all_complete: "All requests complete",
  latency_p95: "P95 latency limit",
};
const selectedLabel = computed(
  () =>
    selectedNode.value?.name || selectedEdge.value?.id || "Model properties",
);
const numberFormat = (n: number | undefined) =>
  new Intl.NumberFormat("en", { maximumFractionDigits: 1 }).format(n || 0);
const runTime = (s: string) =>
  new Date(s).toLocaleTimeString([], {
    hour: "2-digit",
    minute: "2-digit",
    second: "2-digit",
  });
const clearSelection = () => {
  selectedNodeId.value = "";
  selectedEdgeId.value = "";
};
function notify(text: string) {
  notice.value = text;
  clearTimeout(noticeTimer);
  noticeTimer = setTimeout(() => (notice.value = ""), 4000);
}
function fail(e: unknown) {
  error.value = e instanceof Error ? e.message : String(e);
  if (e instanceof APIError && e.issues.length)
    validation.value = { valid: false, issues: e.issues };
}
async function action(name: string, work: () => Promise<void>) {
  if (busy.value) return;
  busy.value = name;
  error.value = "";
  try {
    await work();
  } catch (e) {
    fail(e);
  } finally {
    busy.value = "";
  }
}
function adopt(p: Project, isSaved = true) {
  pristineProjectStamp.value = "";
  project.value = clone(p);
  requestProjectFit();
  saved.value = isSaved ? stableJSON(project.value) : "";
  clearSelection();
  validation.value = null;
  currentRun.value = null;
  pause();
  replayIndex.value = -1;
}
async function refreshRuns() {
  if (project.value?.id)
    runs.value = await api<Run[]>(
      `/runs?projectId=${encodeURIComponent(project.value.id)}`,
    );
  else runs.value = [];
}
function startEmptyProject() {
  const p = emptyProject();
  adopt(p, false);
  pristineProjectStamp.value = stableJSON(p);
}
async function connect() {
  await action("connect", async () => {
    if (!project.value) startEmptyProject();
    await api("/health");
    connected.value = true;
    projects.value = await api<Project[]>("/projects");
    await refreshRuns();
  });
}
async function loadProject(p: Project) {
  if (
    needsProjectDiscard.value &&
    !confirm("Discard unsaved changes and open this project?")
  )
    return;
  await action("open", async () => {
    adopt(await api<Project>(`/projects/${encodeURIComponent(p.id)}`));
    view.value = "design";
    showProjects.value = false;
    await refreshRuns();
    notify("Project opened");
  });
}
async function saveProject() {
  if (!project.value) return;
  await action("save", async () => {
    const snapshot = clone(project.value!);
    const p = await api<Project>("/projects", "POST", snapshot);
    project.value!.id = p.id;
    saved.value = stableJSON(p);
    projects.value = await api<Project[]>("/projects");
    notify("Project saved");
  });
}
async function newProject() {
  if (
    needsProjectDiscard.value &&
    !confirm("Discard unsaved changes and create a new project?")
  )
    return;
  await action("new", async () => {
    startEmptyProject();
    runs.value = [];
    view.value = "design";
    showProjects.value = false;
    notify("New project created; save to keep it");
  });
}
async function saveCopy() {
  if (!project.value) return;
  await action("copy", async () => {
    const copy = clone(project.value!);
    copy.id = uid("project");
    copy.name = `${copy.name} — copy`.slice(0, 120);
    const p = await api<Project>("/projects", "POST", copy);
    adopt(p);
    projects.value = await api<Project[]>("/projects");
    runs.value = [];
    showProjects.value = false;
    notify("Project copy saved");
  });
}
async function resetExample() {
  if (
    needsProjectDiscard.value &&
    !confirm("Discard unsaved changes and open the example?")
  )
    return;
  await action("example", async () => {
    adopt(await api<Project>("/example"), false);
    await refreshRuns();
    showProjects.value = false;
    notify("Example loaded");
  });
}
async function loadContinuumExample() {
  if (
    needsProjectDiscard.value &&
    !confirm("Discard unsaved changes and open the continuum example?")
  )
    return;
  await action("example", async () => {
    adopt(await api<Project>("/example?template=continuum"), false);
    await refreshRuns();
    showProjects.value = false;
    view.value = "deployment";
    notify(
      "Continuum example loaded. Compare placements, network links, and power outages.",
    );
  });
}
async function loadBranchingExample() {
  if (
    needsProjectDiscard.value &&
    !confirm("Discard unsaved changes and open the branching example?")
  )
    return;
  await action("example", async () => {
    adopt(await api<Project>("/example?template=branching"), false);
    await refreshRuns();
    showProjects.value = false;
    view.value = "design";
    notify(
      "Branching example loaded. Each request follows one weighted route; retries reuse it.",
    );
  });
}
async function validateModel() {
  if (!project.value) return;
  await action("validate", async () => {
    validation.value = await api<Validation>(
      "/validate",
      "POST",
      project.value,
    );
    if (validation.value.valid) notify("Model is ready to simulate");
  });
}
async function simulate() {
  if (!project.value) return;
  await action("run", async () => {
    pause();
    const result = await api<Run>("/runs", "POST", {
      project: clone(project.value!),
    });
    currentRun.value = result;
    replayIndex.value = -1;
    validation.value = { valid: true, issues: [] };
    await refreshRuns();
    view.value = "results";
    notify(
      `Run complete · ${result.verdicts.filter((v) => v.passed).length}/${result.verdicts.length} checks passed`,
    );
  });
}
async function openRun(run: Run) {
  await action("history", async () => {
    currentRun.value = await api<Run>(`/runs/${encodeURIComponent(run.id)}`);
    pause();
    replayIndex.value = -1;
    view.value = "results";
    showRunHistory.value = false;
  });
}
function openRunModel() {
  if (!currentRun.value) return;
  if (
    needsProjectDiscard.value &&
    !confirm("Replace your unsaved design with this run’s model snapshot?")
  )
    return;
  project.value = clone(currentRun.value.project);
  requestProjectFit();
  saved.value = "";
  clearSelection();
  validation.value = null;
  view.value = "design";
  notify("Run snapshot opened as an unsaved design");
}
function onConnect(c: Connection) {
  if (!project.value || !c.source || !c.target) return;
  if (project.value.edges.length >= 30) {
    notify("A project supports up to 30 connections");
    return;
  }
  if (c.source === c.target) {
    notify("A component cannot connect to itself");
    return;
  }
  if (
    project.value.edges.some(
      (e) => e.source === c.source && e.target === c.target,
    )
  ) {
    notify("This connection already exists");
    return;
  }
  project.value.edges.push({
    id: uid("link"),
    source: c.source,
    target: c.target,
    latencyMs: 10,
    ...(project.value.nodes.find((n) => n.id === c.source)?.type === "router"
      ? { routeWeight: 1 }
      : {}),
  });
  validation.value = null;
}
function onNodeClick(e: NodeMouseEvent) {
  selectedNodeId.value = e.node.id;
  selectedEdgeId.value = "";
  inspector.value = "properties";
}
function onEdgeClick(e: EdgeMouseEvent) {
  selectedEdgeId.value = e.edge.id;
  selectedNodeId.value = "";
  inspector.value = "properties";
}
function onDrag(e: NodeDragEvent) {
  for (const item of e.nodes) {
    const n = project.value?.nodes.find((n) => n.id === item.id);
    if (n)
      n.position = {
        x: Math.round(item.position.x),
        y: Math.round(item.position.y),
      };
  }
}
function addNode(type: NodeKind, profile?: PackageLock) {
  if (!project.value) return;
  if (project.value.nodes.length >= 30) {
    notify("A project supports up to 30 components");
    return;
  }
  if (profile) {
    const existing = project.value.packages?.find(
      (p) =>
        p.package.id === profile.package.id &&
        p.package.version === profile.package.version,
    );
    if (existing && existing.digest !== profile.digest) {
      error.value =
        "This project already locks different content at the same package ID and version.";
      return;
    }
    if (!existing && (project.value.packages?.length || 0) >= 50) {
      notify("A project supports up to 50 embedded package versions");
      return;
    }
    if (!existing)
      (project.value.packages ||= []).push(
        clone({ package: profile.package, digest: profile.digest }),
      );
  }
  const upgraded =
    (type === "router" || !!profile) && project.value.schemaVersion < 3;
  if (type === "router" || profile) project.value.schemaVersion = 3;
  const n: ComponentNode = {
    id: uid(type),
    type,
    name:
      profile?.package.name ||
      (type === "client"
        ? "Client"
        : type === "service"
          ? "New service"
          : type === "router"
            ? "Exclusive router"
            : "Database"),
    position: {
      x: 150 + (project.value.nodes.length % 3) * 260,
      y: 80 + Math.floor(project.value.nodes.length / 3) * 180,
    },
    config: {
      processingMs:
        profile?.package.config.processingMs.default ??
        (type === "client" ? 0 : 10),
      capacity: profile?.package.config.capacity.default ?? 1,
      deduplicate: profile?.package.config.deduplicate ?? type === "database",
      ...(profile ? { memoryMb: profile.package.config.memoryMb.default } : {}),
    },
    ...(profile
      ? {
          component: {
            packageId: profile.package.id,
            version: profile.package.version,
            digest: profile.digest,
          },
        }
      : {}),
  };
  project.value.nodes.push(n);
  selectedNodeId.value = n.id;
  selectedEdgeId.value = "";
  inspector.value = "properties";
  view.value = "design";
  if (compactCanvas.value) paletteCollapsed.value = true;
  requestProjectFit();
  showCatalog.value = false;
  validation.value = null;
  if (upgraded)
    notify(
      "Upgraded to schema 3, preserving your design. Exclusive routing and embedded component profiles are now available.",
    );
  else if (profile)
    notify(
      `${profile.package.name} added from ${profile.package.id} @ ${profile.package.version}`,
    );
}
function removeSelected() {
  if (!project.value) return;
  if (selectedNode.value) {
    const id = selectedNodeId.value;
    project.value.nodes = project.value.nodes.filter((n) => n.id !== id);
    project.value.edges = project.value.edges.filter(
      (e) => e.source !== id && e.target !== id,
    );
    if (project.value.infrastructure)
      project.value.infrastructure.placements =
        project.value.infrastructure.placements.filter((p) => p.nodeId !== id);
  } else if (selectedEdge.value)
    project.value.edges = project.value.edges.filter(
      (e) => e.id !== selectedEdgeId.value,
    );
  clearSelection();
  validation.value = null;
}
function addRequirement() {
  if (!project.value || project.value.requirements.length >= 50) return;
  project.value.requirements.push({
    id: uid("req"),
    text: "New acceptance criterion",
    rule: "all_complete",
    targetMs: 300,
  });
}
function exportProject() {
  if (!project.value) return;
  const blob = new Blob([JSON.stringify(project.value, null, 2)], {
    type: "application/json",
  });
  const url = URL.createObjectURL(blob);
  const a = document.createElement("a");
  a.href = url;
  a.download = `${project.value.name.replace(/[^a-z0-9_-]+/gi, "-").toLowerCase() || "project"}.json`;
  a.click();
  URL.revokeObjectURL(url);
  notify("Project exported");
}
async function importProject(e: Event) {
  const input = e.target as HTMLInputElement;
  const file = input.files?.[0];
  if (!file) return;
  try {
    if (!file.name.toLowerCase().endsWith(".json"))
      throw new Error("Choose a project file with the .json extension.");
    if (file.size > 2 * 1024 * 1024)
      throw new Error("Project files must be smaller than 2 MiB.");
    const p: unknown = JSON.parse(await file.text());
    if (!p || typeof p !== "object")
      throw new Error("Choose a valid project JSON file.");
    const candidate = p as Project;
    if (
      ![1, 2, 3].includes(candidate.schemaVersion) ||
      !Array.isArray(candidate.nodes) ||
      !Array.isArray(candidate.edges) ||
      !Array.isArray(candidate.requirements) ||
      !candidate.scenario ||
      typeof candidate.name !== "string"
    )
      throw new Error(
        "This file does not match a supported SDL STUDIO project format (v1, v2 or v3).",
      );
    const checked = await api<Validation>(
      "/validate?draft=true",
      "POST",
      candidate,
    );
    if (!checked.valid)
      throw new APIError(
        "Import rejected. Fix the reported invalid fields before importing.",
        checked.issues,
      );
    if (
      needsProjectDiscard.value &&
      !confirm("Discard unsaved changes and import this project?")
    )
      return;
    adopt(candidate, false);
    error.value = "";
    view.value = "design";
    await refreshRuns();
    notify("Project imported; save to keep it");
  } catch (e) {
    fail(e);
  } finally {
    input.value = "";
  }
}
function pause() {
  playing.value = false;
  if (replayTimer) clearInterval(replayTimer);
  replayTimer = undefined;
}
function step() {
  pause();
  if (!timingReplayVisible.value) return;
  const total = currentRun.value?.events?.length || 0;
  if (total) replayIndex.value = Math.min(total - 1, replayIndex.value + 1);
}
function toggleReplay() {
  if (playing.value) {
    pause();
    return;
  }
  const total = currentRun.value?.events?.length || 0;
  if (!timingReplayVisible.value || !total) return;
  if (replayIndex.value >= total - 1) replayIndex.value = -1;
  playing.value = true;
  replayTimer = setInterval(() => {
    replayIndex.value++;
    if (replayIndex.value >= total - 1) pause();
  }, replaySpeed.value);
}
function resetReplay() {
  pause();
  replayIndex.value = -1;
}
function seek(e: Event) {
  pause();
  replayIndex.value = Number((e.target as HTMLInputElement).value);
}
function beforeUnload(e: BeforeUnloadEvent) {
  if (maintenanceReloading) return;
  if (autosave.unsaved()) {
    e.preventDefault();
    e.returnValue = "";
  }
}
watch(
  () => project.value,
  () => {
    validation.value = null;
  },
  { deep: true },
);
watch(replaySpeed, () => {
  if (playing.value) {
    pause();
    toggleReplay();
  }
});
const autosave = useWorkspaceDraft("project", {
  project,
  view,
  selectedCapability,
  saved,
  pristineProjectStamp,
  railCollapsed,
  paletteCollapsed,
  inspectorCollapsed,
  selectedNodeId,
  selectedEdgeId,
});
useActionFeedback("Project", busy, notice, error);
onMounted(async () => {
  await autosave.ready;
  updateResponsive();
  if (compactCanvas.value) {
    paletteCollapsed.value = true;
    inspectorCollapsed.value = true;
  }
  connect();
  window.addEventListener("beforeunload", beforeUnload);
  window.addEventListener("resize", updateResponsive);
});
onUnmounted(() => {
  pause();
  if (projectFitFrame !== undefined) cancelAnimationFrame(projectFitFrame);
  clearTimeout(noticeTimer);
  window.removeEventListener("beforeunload", beforeUnload);
  window.removeEventListener("resize", updateResponsive);
});
</script>

<template>
  <StudioNotifications />
  <StudioMaintenance v-if="access.canMaintain" v-model:open="maintenanceOpen" />
  <div
    class="studio-shell"
    :inert="maintenanceOpen || autosave.status.value === 'loading'"
    :class="{
      'rail-collapsed': railCollapsed,
      'rail-expanded': !railCollapsed,
      'canvas-expanded': designExpanded,
    }"
  >
    <aside class="app-rail" aria-label="Main navigation">
      <div class="rail-header">
        <a
          class="brand sdl-brand"
          href="#"
          @click.prevent="inspectCapability()"
          aria-label="SDL STUDIO home"
          ><span class="brand-mark"><img src="/logo.png" alt="SDL STUDIO logo" width="512" height="512" /></span
          ><span class="sdl-brand-wordmark">SDL <span>STUDIO</span><small class="version">v0.8.1</small></span></a
        >
        <button
          class="rail-toggle"
          :aria-label="
            railCollapsed ? 'Expand main sidebar' : 'Collapse main sidebar'
          "
          :title="
            railCollapsed ? 'Expand main sidebar' : 'Collapse main sidebar'
          "
          :aria-expanded="!railCollapsed"
          @click="railCollapsed = !railCollapsed"
        >
          <PanelLeftOpen v-if="railCollapsed" :size="18" /><PanelLeftClose
            v-else
            :size="18"
          />
        </button>
      </div>
      <StudioNavigation :view="view" :selected-capability="selectedCapability" :collapsed="railCollapsed" @select="openCapability" @blueprint="inspectCapability()" @expand="railCollapsed = false" @projects="showProjects = true; closeMobileNavigation()" @history="showRunHistory = true; closeMobileNavigation()" />
      <div class="rail-bottom">
        <span class="small-logo sdl-footer-logo"><img src="/logo.png" alt="" width="512" height="512" /></span
        ><strong>SDL STUDIO</strong>
        <p>Design with intent.<br />Verify with evidence.</p>
        <div class="engine-status" :class="{ offline: !connected }">
          <i />{{ connected ? "Go engine connected" : "Engine offline" }}
        </div>
        <button v-if="!connected" class="text-link" @click="connect">
          Reconnect</button
        ><span class="local-label">LOCAL WORKSPACE · V0.8.1</span>
      </div>
    </aside>
    <button
      v-if="!railCollapsed"
      class="rail-scrim"
      aria-label="Close main sidebar"
      @click="railCollapsed = true"
    />

    <main class="main-shell">
      <header class="topbar">
        <div class="project-heading">
          <span class="breadcrumb">{{navigationBreadcrumb}}</span>
          <div class="project-title">
            <input
              v-if="project && !definitionView"
              v-model="project.name"
              aria-label="Project name"
              maxlength="120"
            />
            <h1 v-else>{{ view === 'blueprint' ? (navigationContext?.capability.label || 'Product blueprint') : navigationContext?.capability.label || 'SDL STUDIO' }}</h1>
            <span
              class="dirty-dot"
              v-if="dirty && !definitionView"
              title="Unsaved changes"
            /><span class="draft-tag" v-if="!definitionView">{{
              dirty ? "Draft" : "Saved"
            }}</span>
          </div>
        </div>
        <button v-if="access.canMaintain" class="button quiet studio-storage-button" @click="maintenanceOpen = true">Backup &amp; reset</button>
        <input
          ref="importInput"
          class="hidden"
          type="file"
          accept="application/json,.json"
          @change="importProject"
        />
      </header>
      <div v-if="!definitionView" class="project-ribbon"><div class="simulation-context"><span><strong>Timing simulation</strong> · Separate processing and resource model</span><button class="button quiet" @click="openCapability('system-model')">Open system design</button></div>
        <StudioRibbon workspace="project" :active="view" :structure='["plan","deployment"]' :behavior='["design"]' :execution='["results"]' @select="view = $event as typeof view">
          <template #status><DraftStatus :draft="autosave" /></template>
          <template #file>        <div class="topbar-actions">
          <button
            class="icon-button"
            @click="importInput?.click()"
            title="Import project JSON"
            aria-label="Import project JSON"
          >
            <ArrowUpFromLine :size="17" /></button
          ><button
            class="icon-button"
            @click="exportProject"
            :disabled="!project"
            title="Export project JSON"
            aria-label="Export project JSON"
          >
            <ArrowDownToLine :size="17" /></button
          ><span class="action-divider" /><button
            class="button secondary save-button"
            @click="saveProject"
            :disabled="!!busy || !project"
          >
            <LoaderCircle v-if="busy === 'save'" class="spin" :size="15" /><Save
              v-else
              :size="15"
            />
            Save project</button
          ><button
            class="button primary"
            @click="simulate"
            :disabled="!!busy || !project"
          >
            <LoaderCircle v-if="busy === 'run'" class="spin" :size="15" /><Play
              v-else
              :size="15"
            />{{ busy === "run" ? "Simulating…" : "Run simulation" }}
          </button>
        </div>
<button class="button secondary" @click="showProjects = true">Open projects</button></template>
          <template #help><p>Plan requirements, compose application behavior, place it on computing resources, then inspect simulation evidence.</p></template>
          <button v-if="view === 'plan' || view === 'deployment'" class="button secondary" :aria-pressed="view === 'plan'" @click="view='plan'">Requirements</button>
          <button v-if="view === 'plan' || view === 'deployment'" class="button secondary" :aria-pressed="view === 'deployment'" @click="view='deployment'">Deployment</button>
          <button v-if="view === 'plan'" class="button secondary" :disabled="!project" @click="addRequirement">Add requirement</button>
          <button v-if="view === 'design' || view === 'deployment'" class="button secondary" :disabled="!!busy || !project" @click="validateModel">Validate model</button>
          <button class="button secondary" :disabled="!!busy || !project" @click="saveProject">Save project</button>
          <button class="button primary" :disabled="!!busy || !project" @click="simulate">{{ busy === 'run' ? 'Simulating…' : 'Run simulation' }}</button>
          <button class="button secondary" @click="showRunHistory=true">Run history</button>
        </StudioRibbon>
      </div>
      <div v-if="error && !definitionView" class="alert error" role="alert">
        <CircleAlert :size="18" /><span>{{ error }}</span
        ><button @click="error = ''" aria-label="Dismiss error">
          <X :size="16" />
        </button>
      </div>
      <div
        v-if="validation && !validation.valid && !definitionView"
        class="validation-alert"
      >
        <div>
          <CircleAlert :size="17" /><strong>Model needs attention</strong
          ><button @click="validation = null" aria-label="Dismiss validation">
            <X :size="15" />
          </button>
        </div>
        <ul>
          <li v-for="(issue, i) in validation.issues" :key="i">
            <button class="issue-link" @click="focusProjectIssue(issue.path)">
              <code>{{ issue.path }}</code> {{ issue.message }}
              <strong>Fix →</strong>
            </button>
          </li>
        </ul>
      </div>

      <div v-if="aspectContext && view===aspectContext.workspace" class="aspect-context-banner"><span>Source component: <strong>{{aspectContext.name}} · {{aspectContext.version}}</strong> / {{aspectContext.slot}}. Install the changed artifact as a new version, then replace its pin in the component definition.</span><button class="button secondary" @click="view='definitions'">Return to component definition</button></div>
      <div v-if="experimentModelOpen && (view==='components' || view==='state')" class="aspect-context-banner"><span>Project experiment model · save or export the changed native definition, then replace its exact pin in the experiment. Your dataset and matrix draft stays open.</span><button class="button secondary" @click="returnToExperiment">Return to project experiments</button></div>
      <ExperimentWorkbench v-if="experimentsOpened" v-show="view==='experiments'" :readonly="!access.canWrite" @open-model="openExperimentModel" />
      <ComponentDefinitionWorkbench v-if="definitionsOpened" v-show="view==='definitions' && !configurationVisible" :catalog-request="configurationCatalogRequest" @configuration="openConfiguration('definitions')" @open-aspect="openDefinitionAspect" @component-workspace="openCapability('component-behavior')" />
      <ComponentWorkspace v-if="componentWorkspaceOpened" v-show="view==='component-workspace'" :request="componentRequest" :read-only="!access.canWrite" />
      <BlueprintWorkbench v-if="view === 'blueprint'" :selected="selectedCapability" @inspect="inspectCapability" @open="openCapability" />
      <SystemWorkbench ref="systemWorkbench" v-if="systemOpened" v-show="view === 'system' && !configurationVisible" :catalog-request="configurationCatalogRequest" @configuration="openConfiguration('system')" :conformance-request="conformanceRequest" :library-request="libraryRequest" @components="openCapability('component-context')" @simulation="openTimingCatalog" />
      <section v-if="configurationOpened" v-show="configurationVisible" class="shared-configuration-workspace">
        <div class="aspect-context-banner"><span>Configuration workspace · shared source project</span><button class="button secondary" @click="returnFromConfiguration">Return to {{ configurationOrigin === 'definitions' ? 'component definition' : 'system design' }}</button></div>
        <ConfigurationProjectEditor @catalog="configurationCatalogRequest++" @system="openConfigurationSystem" />
      </section>
      <InspectionWorkbench v-if="inspectionOpened" v-show="view === 'inspection'" @open="openInspection" />
      <DeliveryWorkbench @aspect-opened="aspectOpened" :inspection-request="inspectionRequests.messages" v-if="messagesOpened" v-show="view === 'messages'" />
      <WorkflowWorkbench @aspect-opened="aspectOpened" :inspection-request="inspectionRequests.workflows" v-if="workflowsOpened" v-show="view === 'workflows'" />
      <StateWorkbench @aspect-opened="aspectOpened" :inspection-request="inspectionRequests.state" v-if="stateOpened" v-show="view === 'state'" />
      <DataWorkbench @aspect-opened="aspectOpened" :inspection-request="inspectionRequests.data" v-if="dataOpened" v-show="view === 'data'" />
      <BehaviorWorkbench @aspect-opened="aspectOpened" :inspection-request="inspectionRequests.components"
        v-if="workbenchOpened"
        v-show="view === 'components'"
      />
      <div v-if="!project && !definitionView" class="welcome-state">
        <span class="welcome-icon"><GitBranch :size="36" /></span>
        <h2>
          {{
            busy
              ? "Opening your workspace…"
              : "Connect your engineering workspace"
          }}
        </h2>
        <p>
          The Vue editor connects to the Go engine for models, simulations, and
          saved projects.
        </p>
        <button class="button primary" :disabled="!!busy" @click="connect">
          <LoaderCircle v-if="busy" class="spin" :size="16" /> Reconnect to
          engine
        </button>
      </div>

      <template v-if="project">
        <DeploymentEditor
          v-if="view === 'deployment'"
          :project="project"
          :busy="!!busy"
          :active-host-id="!runStale ? currentEvent?.hostId : undefined"
          :active-link-id="!runStale ? currentEvent?.linkId : undefined"
          :replay-time-ms="!runStale ? currentEvent?.timeMs : undefined"
          @load-example="loadContinuumExample"
        />

        <section
          ref="designWrapper"
          v-show="view === 'design'"
          class="design-workspace"
          :class="{
            'palette-collapsed': paletteCollapsed,
            'inspector-collapsed': inspectorCollapsed,
            'canvas-focus--expanded': designExpanded,
          }"
          aria-label="Timing simulation workspace"
        >
          <aside
            id="design-component-palette"
            class="component-palette"
            v-show="!paletteCollapsed"
          >
            <div class="panel-heading">
              <span>COMPONENTS</span
              ><button
                class="icon-button panel-collapse"
                aria-label="Collapse components panel"
                title="Collapse components panel"
                @click="togglePalette(false)"
              >
                <PanelLeftClose :size="16" />
              </button>
            </div>
            <p class="panel-caption">
              Add an abstract timing block.<br />Reusable components are in System design.
            </p>
            <button class="palette-card" @click="addNode('client')">
              <span class="palette-icon client"><Monitor :size="19" /></span
              ><span
                ><strong>Workload source</strong><small>Generate simulated requests</small></span
              ><Plus :size="15" /></button
            ><button class="palette-card" @click="addNode('service')">
              <span class="palette-icon service"><Server :size="19" /></span
              ><span
                ><strong>Service</strong
                ><small>Process & queue work</small></span
              ><Plus :size="15" /></button
            ><button class="palette-card" @click="addNode('database')">
              <span class="palette-icon database"><Database :size="19" /></span
              ><span
                ><strong>Database</strong
                ><small>Persist & deduplicate</small></span
              ><Plus :size="15" />
            </button>
            <button
              class="palette-card"
              @click="addNode('router')"
              aria-label="Add exclusive router"
            >
              <span class="palette-icon router"><GitBranch :size="19" /></span
              ><span
                ><strong>Routing model</strong><small>Choose one simulated output</small></span
              ><Plus :size="15" />
            </button>
            <button
              class="button secondary full catalog-open-button"
              @click="showCatalog = true"
            >
              <Box :size="14" /> Timing profile library
            </button>
            <div class="palette-note">
              <GitBranch :size="17" /><strong>{{
                project.schemaVersion === 3
                  ? "One selected path per request"
                  : "Pipelines & exclusive branches"
              }}</strong>
              <p>
                {{
                  project.schemaVersion === 3
                    ? "Routers choose one weighted output. Paths may converge; no parallel fan-out or join."
                    : "Client → services → database. Adding a router or profile upgrades this design to schema 3."
                }}
              </p>
              <button
                class="palette-example-link"
                @click="loadBranchingExample"
                :disabled="!!busy"
              >
                Open branching example <ArrowRight :size="12" />
              </button>
            </div>
            <div class="panel-heading model-heading">
              <span>MODEL TREE</span><span>{{ project.nodes.length }}</span>
            </div>
            <button
              v-for="n in project.nodes"
              :key="n.id"
              class="tree-row"
              :class="{ selected: selectedNodeId === n.id }"
              @click="
                selectedNodeId = n.id;
                selectedEdgeId = '';
                inspector = 'properties';
              "
            >
              <Monitor v-if="n.type === 'client'" :size="14" /><Database
                v-else-if="n.type === 'database'"
                :size="14"
              /><GitBranch v-else-if="n.type === 'router'" :size="14" /><Server
                v-else
                :size="14"
              /><span>{{ n.name }}</span>
            </button>
          </aside>
          <div class="canvas-area">
            <div class="canvas-ribbon">
              <span
                ><CircleDot :size="13" /> SYSTEM MODEL
                <small class="schema-label"
                  >v{{ project.schemaVersion }}</small
                ></span
              >
              <div
                class="canvas-panel-controls"
                role="group"
                aria-label="Design panel visibility"
              >
                <button
                  class="canvas-panel-toggle"
                  :class="{ active: !paletteCollapsed }"
                  :aria-label="
                    paletteCollapsed
                      ? 'Show components panel'
                      : 'Hide components panel'
                  "
                  :aria-expanded="!paletteCollapsed"
                  aria-controls="design-component-palette"
                  @click="togglePalette()"
                >
                  <PanelLeftOpen :size="15" /><span>Components</span>
                </button>
                <button
                  class="canvas-panel-toggle"
                  :class="{ active: !inspectorCollapsed }"
                  :aria-label="
                    inspectorCollapsed
                      ? 'Show inspector panel'
                      : 'Hide inspector panel'
                  "
                  :aria-expanded="!inspectorCollapsed"
                  aria-controls="design-inspector"
                  @click="toggleInspector()"
                >
                  <PanelRightOpen :size="15" /><span>Inspector</span>
                </button>
              </div>
            </div>
            <VueFlow
              id="studio-model"
              :nodes="flowNodes"
              :edges="flowEdges"
              :min-zoom="0.2"
              :max-zoom="2"
              :default-viewport="{ x: 10, y: 30, zoom: 0.8 }"
              :delete-key-code="null"
              @init="fitAdoptedProject"
              @nodes-initialized="fitAdoptedProject"
              @connect="onConnect"
              @node-click="onNodeClick"
              @edge-click="onEdgeClick"
              @node-drag-stop="onDrag"
              @pane-click="clearSelection"
              ><template #node-client="props"
                ><StudioNode v-bind="props" /></template
              ><template #node-service="props"
                ><StudioNode v-bind="props" /></template
              ><template #node-database="props"
                ><StudioNode v-bind="props" /></template
              ><template #node-router="props"
                ><StudioNode v-bind="props" /></template
              ><Background pattern-color="#c7d3df" :gap="20" :size="1"
            /></VueFlow>
            <div class="design-view-controls">
              <CanvasControls
                label="application canvas"
                :zoom="viewport.zoom"
                :min-zoom="minZoom"
                :max-zoom="maxZoom"
                :expanded="designExpanded"
                @zoom-in="zoomIn()"
                @zoom-out="zoomOut()"
                @fit="requestProjectFit"
                @expand="toggleDesignExpand"
              />
            </div>
            <div class="canvas-legend">
              <span><i class="legend-client" />Client</span
              ><span><i class="legend-service" />Service</span
              ><span><i class="legend-db" />Database</span>
              <span><i class="legend-router" />Router</span>
            </div>
            <div class="canvas-empty" v-if="!project.nodes.length">
              <Box :size="30" />
              <h3>Your project starts empty</h3>
              <p>
                Add the first building block, then connect its ports. Examples
                are optional starting points.
              </p>
              <div class="canvas-empty-actions">
                <button class="button secondary" @click="togglePalette(true)">
                  <Plus :size="14" /> Add a component</button
                ><button class="button quiet" @click="showProjects = true">
                  Browse examples
                </button>
              </div>
            </div>
          </div>
          <aside
            id="design-inspector"
            class="inspector"
            v-show="!inspectorCollapsed"
          >
            <div class="inspector-panel-heading">
              <span>INSPECTOR</span
              ><button
                class="icon-button panel-collapse"
                aria-label="Collapse inspector panel"
                title="Collapse inspector panel"
                @click="toggleInspector(false)"
              >
                <PanelRightClose :size="16" />
              </button>
            </div>
            <div class="inspector-tabs">
              <button
                :class="{ active: inspector === 'properties' }"
                @click="inspector = 'properties'"
              >
                Properties</button
              ><button
                :class="{ active: inspector === 'scenario' }"
                @click="inspector = 'scenario'"
              >
                Scenario
              </button>
            </div>
            <div class="inspector-content" v-if="inspector === 'properties'">
              <div class="inspector-title">
                <Settings2 :size="16" /><strong>{{ selectedLabel }}</strong>
              </div>
              <template v-if="selectedNode"
                ><span class="type-chip">{{ selectedNode.type }}</span>
                <div v-if="selectedNode.component" class="profile-inspector">
                  <span>PINNED COMPONENT PROFILE</span>
                  <strong>{{ selectedNode.component.packageId }}</strong>
                  <small
                    >Version {{ selectedNode.component.version }} ·
                    {{ selectedProfile?.package.kernel || selectedNode.type }}
                    kernel</small
                  >
                  <code :title="selectedNode.component.digest"
                    >SHA-256
                    {{ selectedNode.component.digest.slice(0, 12) }}…</code
                  >
                  <p v-if="selectedProfile">
                    Property bounds come from this embedded profile. Exported
                    projects preserve the full definition.
                  </p>
                  <p v-else class="profile-missing">
                    The embedded definition is missing or mismatched. Validation
                    will reject this component.
                  </p>
                </div>
                <label class="field"
                  >Name<input
                    v-model="selectedNode.name"
                    maxlength="120" /></label
                ><template v-if="selectedNode.type !== 'client'"
                  ><label class="field"
                    >Processing time <span>ms</span
                    ><input
                      type="number"
                      v-model.number="selectedNode.config.processingMs"
                      :min="
                        selectedProfile?.package.config.processingMs.min ?? 0
                      "
                      :max="
                        selectedProfile?.package.config.processingMs.max ??
                        60000
                      "
                      aria-label="Processing time milliseconds"
                      step="1"
                  /></label>
                  <p v-if="selectedProfile" class="property-bound">
                    Profile range:
                    {{ selectedProfile.package.config.processingMs.min }}–{{
                      selectedProfile.package.config.processingMs.max
                    }}
                    ms
                  </p>
                  <label class="field"
                    >Concurrent capacity<input
                      type="number"
                      v-model.number="selectedNode.config.capacity"
                      :min="selectedProfile?.package.config.capacity.min ?? 1"
                      :max="selectedProfile?.package.config.capacity.max ?? 100"
                      aria-label="Concurrent capacity"
                      step="1"
                  /></label>
                  <p v-if="selectedProfile" class="property-bound">
                    Profile range:
                    {{ selectedProfile.package.config.capacity.min }}–{{
                      selectedProfile.package.config.capacity.max
                    }}
                    slots
                  </p>
                  <p class="help-text">
                    Requests wait in a FIFO queue when all processing slots are
                    busy.
                  </p>
                  <p v-if="selectedNode.type === 'router'" class="router-help">
                    Chooses one output by relative weight. Connect at least two
                    outputs, then select each link to edit its weight. Retries
                    reuse the same route.
                  </p></template
                ><label
                  v-if="selectedProfile || project.infrastructure"
                  class="field"
                  >Memory reservation <span>MiB</span
                  ><input
                    type="number"
                    v-model.number="selectedNode.config.memoryMb"
                    :min="selectedProfile?.package.config.memoryMb.min ?? 0"
                    :max="
                      selectedProfile?.package.config.memoryMb.max ?? 1048576
                    "
                    placeholder="64"
                    step="1"
                    aria-label="Component memory MiB"
                /></label>
                <p v-if="selectedProfile" class="property-bound">
                  Profile range:
                  {{ selectedProfile.package.config.memoryMb.min }}–{{
                    selectedProfile.package.config.memoryMb.max
                  }}
                  MiB. Reservation applies when infrastructure is modelled.
                </p>
                <label
                  v-if="selectedNode.type === 'database'"
                  class="toggle-card"
                  ><input
                    type="checkbox"
                    v-model="selectedNode.config.deduplicate"
                  /><span
                    ><strong>Deduplicate writes</strong
                    ><small>One write per logical request ID.</small></span
                  ></label
                >
                <div class="inspector-footer">
                  <code>{{ selectedNode.id }}</code><button
                    class="button danger"
                    @click="removeSelected"
                  >
                    <Trash2 :size="14" /> Remove component
                  </button>
                </div></template
              ><template v-else-if="selectedEdge"
                ><label class="field"
                  >Link latency <span>ms</span
                  ><input
                    type="number"
                    v-model.number="selectedEdge.latencyMs"
                    min="0"
                    max="60000"
                    step="1"
                /></label>
                <template v-if="selectedEdgeFromRouter">
                  <label class="field"
                    >Route weight<input
                      type="number"
                      v-model.number="selectedEdge.routeWeight"
                      min="1"
                      max="100"
                      step="1"
                      placeholder="1"
                      aria-label="Route weight"
                  /></label>
                  <p class="router-help">
                    Relative weight {{ selectedEdge.routeWeight || 1 }} ·
                    {{ numberFormat(routeShare) }}% of this router’s total.
                    Exactly one output is selected per request; small samples
                    may differ from this share. Retries keep the same route.
                  </p>
                </template>
                <div class="connection-detail">
                  <span>{{
                    project.nodes.find((n) => n.id === selectedEdge?.source)
                      ?.name
                  }}</span><ArrowRight :size="16" /><span>{{
                    project.nodes.find((n) => n.id === selectedEdge?.target)
                      ?.name
                  }}</span>
                </div>
                <p class="help-text">
                  Latency applies in each direction. Scenario jitter is added
                  independently to each traversal.
                </p>
                <button class="button danger" @click="removeSelected">
                  <Trash2 :size="14" /> Remove connection
                </button></template
              >
              <div class="inspector-empty" v-else>
                <Box :size="28" />
                <h3>Inspect your design</h3>
                <p>Select a component or connection to edit its properties.</p>
                <button class="button quiet" @click="inspector = 'scenario'">
                  Configure scenario <ArrowRight :size="14" />
                </button>
              </div>
            </div>
            <div class="inspector-content" v-else>
              <div class="inspector-title">
                <FlaskConical :size="16" /><strong>Experiment setup</strong>
              </div>
              <p class="help-text intro-help">
                A repeatable workload for this model. All times are virtual
                milliseconds.
              </p>
              <div class="field-pair">
                <label class="field"
                  >Requests<input
                    type="number"
                    v-model.number="project.scenario.requestCount"
                    min="1"
                    max="200"
                    step="1" /></label
                ><label class="field"
                  >Interval · ms<input
                    type="number"
                    v-model.number="project.scenario.intervalMs"
                    min="1"
                    max="60000"
                    step="1"
                /></label>
              </div>
              <div class="field-pair">
                <label class="field"
                  >Timeout · ms<input
                    type="number"
                    v-model.number="project.scenario.timeoutMs"
                    min="1"
                    max="60000"
                    step="1" /></label
                ><label class="field"
                  >Max retries<input
                    type="number"
                    v-model.number="project.scenario.maxRetries"
                    min="0"
                    max="5"
                    step="1"
                /></label>
              </div>
              <div class="field-pair">
                <label class="field"
                  >Jitter · ms<input
                    type="number"
                    v-model.number="project.scenario.jitterMs"
                    min="0"
                    max="1000"
                    step="1" /></label
                ><label class="field"
                  >Random seed<input
                    type="number"
                    v-model.number="project.scenario.seed"
                    min="0"
                    max="2147483647"
                    step="1"
                /></label>
              </div>
              <div class="inspector-separator" />
              <span class="section-eyebrow">FAULT INJECTION</span
              ><label class="toggle-card fault"
                ><input
                  type="checkbox"
                  v-model="project.scenario.dropFirstResponse"
                /><span
                  ><strong>Lose first response</strong
                  ><small
                    >Drop the first successful response for each request to
                    exercise retries.</small
                  ></span
                ></label
              >
              <div class="info-note">
                <ShieldCheck :size="16" />
                <p>
                  Same model, seed, and engine version reproduce the same event
                  trace.
                </p>
              </div>
              <button
                class="button primary full"
                @click="simulate"
                :disabled="!!busy"
              >
                <Play :size="15" /> Run this scenario
              </button>
            </div>
          </aside>
        </section>

        <section v-if="view === 'plan'" class="plan-workspace">
          <div class="plan-overview">
            <span class="section-eyebrow">PROJECT BRIEF</span>
            <h3>A clear plan. A testable design.</h3>
            <label class="field"
              >Purpose & assumptions<textarea
                v-model="project.description"
                rows="4"
                maxlength="4000"
                placeholder="Describe the system, its purpose, and assumptions…"
              />
            </label>
            <div class="info-note">
              <FileCheck2 :size="18" />
              <p>
                Every requirement below becomes an executable check against your
                simulation. Results remain linked by requirement ID.
              </p>
            </div>
          </div>
          <div class="requirements-panel">
            <div class="section-title">
              <h3>
                Acceptance criteria
                <span>{{ project.requirements.length }}</span>
              </h3>
              <button
                class="button quiet"
                @click="addRequirement"
                :disabled="project.requirements.length >= 50"
              >
                <Plus :size="15" /> Add
              </button>
            </div>
            <div
              class="requirement-card"
              v-for="(r, i) in project.requirements"
              :key="r.id"
            >
              <div class="requirement-header">
                <span class="req-number"
                  >REQ {{ String(i + 1).padStart(2, "0") }}</span
                ><code>{{ r.id }}</code
                ><button
                  class="icon-button"
                  @click="
                    project.requirements = project.requirements.filter(
                      (x) => x.id !== r.id,
                    )
                  "
                  aria-label="Remove requirement"
                >
                  <Trash2 :size="15" />
                </button>
              </div>
              <input
                class="requirement-text"
                v-model="r.text"
                aria-label="Requirement description"
                maxlength="500"
              />
              <div class="rule-row">
                <label
                  >Check<select v-model="r.rule">
                    <option value="no_duplicates">No duplicate writes</option>
                    <option value="all_complete">All requests complete</option>
                    <option value="latency_p95">P95 latency limit</option>
                  </select></label
                ><label v-if="r.rule === 'latency_p95'"
                  >Maximum · ms<input
                    type="number"
                    v-model.number="r.targetMs"
                    min="0"
                    max="3600000"
                    step="1"
                /></label>
              </div>
            </div>
            <div v-if="!project.requirements.length" class="empty-inline">
              <FileCheck2 :size="25" />
              <p>No acceptance criteria yet.</p>
              <button class="button secondary" @click="addRequirement">
                Add your first requirement
              </button>
            </div>
          </div>
        </section>

        <section v-if="view === 'results'" class="results-workspace">
          <template v-if="currentRun"
            ><div class="run-summary">
              <div>
                <span class="section-eyebrow">{{
                  runStale
                    ? "SAVED RUN · DESIGN HAS CHANGED"
                    : "LATEST EXPERIMENT"
                }}</span>
                <h3>
                  <span
                    class="run-state"
                    :class="{ failed: passCount < currentRun.verdicts.length }"
                    ><CheckCircle2
                      v-if="
                        passCount === currentRun.verdicts.length &&
                        currentRun.verdicts.length
                      "
                      :size="20" /><CircleAlert v-else :size="20" /></span
                  >{{ passCount }} of {{ currentRun.verdicts.length }} checks
                  passed
                </h3>
                <p>
                  {{ runTime(currentRun.createdAt) }} · Seed
                  {{ currentRun.seed }} · Engine {{ currentRun.engineVersion }}
                </p>
              </div>
              <div class="run-summary-actions">
                <button class="button secondary" @click="openRunModel">
                  <GitBranch :size="15" /> Open run model</button
                ><button class="button quiet" @click="view = 'design'">
                  Back to canvas <ArrowRight :size="15" />
                </button>
              </div>
            </div>
            <div class="metric-grid">
              <div class="metric-card">
                <span>COMPLETED</span
                ><strong
                  >{{ currentRun.metrics.completed
                  }}<small> / {{ currentRun.metrics.requests }}</small></strong
                >
                <p>Requests acknowledged</p>
              </div>
              <div
                class="metric-card"
                :class="{ bad: currentRun.metrics.duplicateWrites > 0 }"
              >
                <span>DUPLICATE WRITES</span
                ><strong>{{ currentRun.metrics.duplicateWrites }}</strong>
                <p>
                  {{ currentRun.metrics.deduplicated }} retries deduplicated
                </p>
              </div>
              <div class="metric-card">
                <span>P95 LATENCY</span
                ><strong
                  >{{ numberFormat(currentRun.metrics.p95LatencyMs)
                  }}<small> ms</small></strong
                >
                <p>Completed requests only</p>
              </div>
              <div class="metric-card">
                <span>VIRTUAL DURATION</span
                ><strong
                  >{{ numberFormat(currentRun.metrics.durationMs)
                  }}<small> ms</small></strong
                >
                <p>{{ currentRun.metrics.attempts }} total attempts</p>
              </div>
            </div>
            <RoutingResults :run="currentRun" />
            <InfrastructureResults :run="currentRun" :history="runs" />
            <div class="results-columns">
              <div class="verdict-panel">
                <div class="section-title">
                  <h3>Requirement checks</h3>
                  <FileCheck2 :size="18" />
                </div>
                <div
                  class="verdict-row"
                  v-for="v in currentRun.verdicts"
                  :key="v.requirementId"
                >
                  <CheckCircle2
                    v-if="v.passed"
                    class="text-green"
                    :size="19"
                  /><XCircle v-else class="text-red" :size="19" />
                  <div>
                    <strong>{{ v.text }}</strong>
                    <p>{{ v.message }}</p>
                    <code>{{ v.requirementId }}</code>
                  </div>
                  <span class="status-chip" :class="{ fail: !v.passed }">{{
                    v.passed ? "PASS" : "FAIL"
                  }}</span>
                </div>
                <p class="help-text" v-if="!currentRun.verdicts.length">
                  This run has no acceptance criteria. Add requirements in Plan.
                </p>
              </div>
              <div class="run-details">
                <div class="section-title">
                  <h3>Run evidence</h3>
                  <ShieldCheck :size="18" />
                </div>
                <dl>
                  <dt>Failed requests</dt>
                  <dd>{{ currentRun.metrics.failed }}</dd>
                  <dt>Total writes</dt>
                  <dd>{{ currentRun.metrics.writes }}</dd>
                  <dt>Mean latency</dt>
                  <dd>
                    {{ numberFormat(currentRun.metrics.averageLatencyMs) }} ms
                  </dd>
                  <dt>Recorded events</dt>
                  <dd>{{ currentRun.events.length }}</dd>
                  <dt>Model fingerprint</dt>
                  <dd>
                    <code :title="currentRun.modelHash"
                      >{{ currentRun.modelHash.slice(0, 16) }}…</code
                    >
                  </dd>
                </dl>
                <p class="help-text">
                  Results describe this model and scenario. They do not execute
                  or certify your application code.
                </p>
              </div>
            </div></template
          >
          <div v-else class="experiment-empty">
            <span class="welcome-icon"><FlaskConical :size="34" /></span
            ><span class="section-eyebrow">YOUR FIRST EXPERIMENT</span>
            <h3>Put your design to the test.</h3>
            <p>
              Run the model to inspect request flow, retries, latency, and
              whether your requirements hold.
            </p>
            <div class="experiment-steps">
              <span><GitBranch :size="17" /> Design</span
              ><ArrowRight :size="16" /><span
                ><FlaskConical :size="17" /> Simulate</span
              ><ArrowRight :size="16" /><span
                ><FileCheck2 :size="17" /> Verify</span
              >
            </div>
            <button class="button primary" @click="simulate" :disabled="!!busy">
              <Play :size="15" /> Run simulation</button
            ><button
              class="button quiet"
              @click="
                view = 'design';
                inspector = 'scenario';
              "
            >
              Configure scenario
            </button>
          </div>
        </section>

        <section class="trace-panel" v-if="timingReplayVisible && currentRun">
          <div class="trace-toolbar">
            <div class="trace-title">
              <Activity :size="17" /><strong>Event replay</strong
              ><span class="event-count"
                >{{ currentRun.events.length }} events</span
              ><span class="snapshot-warning" v-if="runStale"
                >Design changed · viewing saved trace</span
              >
            </div>
            <div class="replay-controls">
              <button
                class="icon-button"
                @click="resetReplay"
                aria-label="Reset replay"
                title="Reset replay"
              >
                <RotateCcw :size="15" /></button
              ><button
                class="icon-button play-control"
                @click="toggleReplay"
                :aria-label="playing ? 'Pause replay' : 'Play replay'"
              >
                <Pause v-if="playing" :size="15" /><Play
                  v-else
                  :size="15"
                /></button
              ><button
                class="icon-button"
                @click="step"
                aria-label="Step to next event"
                title="Step to next event"
              >
                <SkipForward :size="15" /></button
              ><select v-model.number="replaySpeed" aria-label="Replay speed">
                <option :value="400">Slow</option>
                <option :value="120">Normal</option>
                <option :value="25">Fast</option></select
              ><span class="virtual-clock"
                >{{ numberFormat(currentEvent?.timeMs)
                }}<small> ms</small></span
              >
            </div>
          </div>
          <input
            class="replay-range"
            type="range"
            min="-1"
            :max="Math.max(-1, currentRun.events.length - 1)"
            :value="replayIndex"
            @input="seek"
            aria-label="Seek event replay"
          />
          <div class="event-table-wrap">
            <table class="event-table">
              <thead>
                <tr>
                  <th>TIME</th>
                  <th>EVENT</th>
                  <th>COMPONENT</th>
                  <th>REQUEST</th>
                  <th>DETAIL</th>
                </tr>
              </thead>
              <tbody>
                <tr
                  v-for="e in visibleEvents"
                  :key="e.sequence"
                  :class="{ highlight: e.sequence === currentEvent?.sequence }"
                  @click="
                    pause();
                    replayIndex = currentRun.events.findIndex(
                      (x) => x.sequence === e.sequence,
                    );
                  "
                >
                  <td class="mono">{{ e.timeMs }} <small>ms</small></td>
                  <td>
                    <span
                      class="event-kind"
                      :class="{
                        'event-fault': /drop|fail|timeout/.test(e.kind),
                      }"
                      >{{ e.kind.replaceAll("_", " ") }}</span
                    >
                  </td>
                  <td>
                    {{
                      currentRun.project.nodes.find((n) => n.id === e.nodeId)
                        ?.name ||
                      currentRun.project.infrastructure?.hosts.find(
                        (h) => h.id === e.hostId,
                      )?.name ||
                      e.linkId ||
                      e.nodeId ||
                      "—"
                    }}
                  </td>
                  <td class="mono">{{ e.requestId || "—" }}</td>
                  <td>{{ e.message }}</td>
                </tr>
              </tbody>
            </table>
          </div>
        </section>
        <div
          v-if="!currentRun && view === 'design' && project.nodes.length > 0"
          class="getting-started-strip"
        >
          <span class="strip-icon"><FlaskConical :size="20" /></span>
          <div>
            <strong>Your design is ready for an experiment.</strong>
            <p>
              Validate the model, configure a scenario, and run your first
              simulation.
            </p>
          </div>
          <button class="button quiet" @click="view = 'plan'">
            Review requirements <ArrowRight :size="15" />
          </button>
        </div>
      </template>
      <footer class="statusbar">
        <span
          ><span class="status-indicator" />{{
            view === "blueprint"
              ? "Blueprint · implementation scope and next steps"
              : definitionView
              ? "Engineering definition workspace"
              : validation?.valid
                ? "Model validated"
                : dirty
                  ? "Project draft · save to publish changes"
                  : "Workspace ready"
          }}</span
        ><span
          >Roadmap {{roadmapProgress.total}}% <span class="footer-dot">·</span> Vue + Go <span class="footer-dot">·</span> Discrete-event simulation
          <span class="footer-dot">·</span> v0.8.1</span
        >
      </footer>
    </main>

    <div
      v-if="showProjects || showRunHistory"
      class="modal-backdrop"
      @click.self="
        showProjects = false;
        showRunHistory = false;
      "
    >
      <section
        class="modal"
        role="dialog"
        aria-modal="true"
        :aria-label="showProjects ? 'Projects' : 'Run history'"
      >
        <div class="modal-heading">
          <div>
            <span class="section-eyebrow">WORKSPACE</span>
            <h2>{{ showProjects ? "Your projects" : "Experiment history" }}</h2>
          </div>
          <button
            class="icon-button"
            @click="
              showProjects = false;
              showRunHistory = false;
            "
            aria-label="Close dialog"
          >
            <X :size="20" />
          </button>
        </div>
        <template v-if="showProjects"
          ><div class="project-dialog-actions">
            <button
              class="button primary"
              @click="newProject"
              :disabled="!!busy"
            >
              <Plus :size="15" /> New project</button
            ><button
              class="button secondary"
              @click="saveCopy"
              :disabled="!!busy || !project"
            >
              <Save :size="15" /> Save a copy
            </button>
          </div>
          <div class="modal-list">
            <button data-readonly-action
              class="project-item"
              v-for="p in projects"
              :key="p.id"
              @click="loadProject(p)"
            >
              <span class="item-icon"><FolderOpen :size="20" /></span
              ><span
                ><strong>{{ p.name }}</strong
                ><small
                  >{{ p.nodes.length }} components ·
                  {{ p.requirements.length }} requirements</small
                ></span
              ><ArrowRight :size="16" />
            </button>
            <div v-if="!projects.length" class="empty-inline">
              <FolderOpen :size="28" />
              <p>Your saved projects will appear here.</p>
            </div>
          </div>
          <button
            class="button secondary full"
            @click="resetExample"
            :disabled="!!busy"
          >
            <RotateCcw :size="16" /> Open retry example
          </button>
          <button
            class="button secondary full continuum-example-button"
            @click="loadContinuumExample"
            :disabled="!!busy"
          >
            <Server :size="16" /> Open continuum example
          </button>
          <button
            class="button secondary full continuum-example-button"
            @click="loadBranchingExample"
            :disabled="!!busy"
          >
            <GitBranch :size="16" /> Open branching example
          </button></template
        ><template v-else
          ><p class="help-text">
            Saved simulations for the current project. Each run includes its
            model snapshot.
          </p>
          <div class="modal-list">
            <button data-readonly-action
              v-for="r in runs"
              :key="r.id"
              class="project-item"
              @click="openRun(r)"
            >
              <span class="item-icon"><Activity :size="20" /></span
              ><span
                ><strong>{{ new Date(r.createdAt).toLocaleString() }}</strong
                ><small
                  >{{ r.verdicts.filter((v) => v.passed).length }}/{{
                    r.verdicts.length
                  }}
                  passed · Seed {{ r.seed }} ·
                  {{ r.metrics.completed }} completed</small
                ></span
              ><ArrowRight :size="16" />
            </button>
            <div v-if="!runs.length" class="empty-inline">
              <FlaskConical :size="28" />
              <p>No runs yet. Run a simulation to create evidence.</p>
            </div>
          </div></template
        >
      </section>
    </div>
    <ComponentCatalog
      v-if="showCatalog && project"
      :project="project"
      @close="showCatalog = false"
      @add="(profile) => addNode(profile.package.kernel, profile)"
    />
  </div>
</template>

<style scoped>
.rail-header .sdl-brand{gap:10px;letter-spacing:.03em}
.rail-header .sdl-brand .brand-mark{width:44px;height:42px;overflow:hidden;border:1px solid var(--brand-border,#cdd4ef);border-radius:9px;background:#fff;flex-shrink:0}
.sdl-brand .brand-mark img{display:block;width:60px;height:60px;max-width:none;flex-shrink:0}
.sdl-brand-wordmark{font-size:15px;font-weight:750;line-height:1.2;white-space:nowrap;color:#fff}
.sdl-brand-wordmark>span{color:var(--brand-amber,#ffb600)}
.sdl-brand-wordmark .version{display:block;margin:5px 0 0;font-size:10px;font-weight:500;letter-spacing:.07em;color:#c6cee9}
.rail-collapsed .rail-header{flex-direction:column;gap:10px}
.rail-collapsed .rail-header .sdl-brand{display:flex;flex:none;padding:0}
.rail-collapsed .sdl-brand .sdl-brand-wordmark{display:none}
.rail-collapsed .rail-header .sdl-brand .brand-mark{width:36px;height:34px;border-radius:7px}
.rail-collapsed .sdl-brand .brand-mark img{width:50px;height:50px}
.sdl-footer-logo{display:flex;align-items:center;justify-content:center;width:42px;height:30px;overflow:hidden;border-radius:6px;background:#fff}
.sdl-footer-logo img{display:block;width:56px;height:56px;max-width:none;flex-shrink:0}
@media(max-width:600px){.studio-shell.rail-collapsed .rail-header{flex:0 0 auto;flex-direction:row;gap:5px}.rail-collapsed .rail-header .sdl-brand .brand-mark{width:34px;height:32px}.rail-collapsed .sdl-brand .brand-mark img{width:46px;height:46px}}
.simulation-context{display:flex;align-items:center;justify-content:space-between;gap:8px;flex-wrap:wrap;font-size:12px;margin-bottom:10px;padding:8px 12px;background:#fff8e5;border:1px solid #e9d8a5;border-radius:6px}

.continuum-example-button {
  margin-top: 10px;
}
.catalog-open-button {
  padding: 10px 6px;
  font-size: 10px;
  gap: 6px;
}
.palette-example-link {
  display: flex;
  align-items: center;
  gap: 4px;
  color: #3a9585;
  font-size: 9px;
  padding: 0;
  margin-top: 12px;
  background: transparent;
  text-align: left;
  line-height: 1.6;
}
.schema-label {
  font-size: 8px;
  padding: 3px 5px;
  border-radius: 3px;
  background: #eaf3f1;
  color: #519c8e;
  margin-left: 4px;
}
.profile-inspector {
  border: 1px solid #dcebe6;
  background: #f7fbf9;
  border-radius: 6px;
  padding: 11px;
  margin: 13px 0 17px;
  overflow-wrap: anywhere;
}
.profile-inspector > span {
  font-size: 8px;
  letter-spacing: 0.6px;
  color: #7f9c91;
  display: block;
}
.profile-inspector strong {
  color: #467d70;
  font-size: 11px;
  display: block;
  margin-top: 7px;
}
.profile-inspector small {
  display: block;
  font-size: 10px;
  color: #7e958c;
  margin-top: 6px;
}
.profile-inspector code {
  display: block;
  font-size: 8px;
  color: #91a59d;
  margin-top: 7px;
}
.profile-inspector p {
  font-size: 9px;
  color: #8ca096;
  line-height: 1.7;
  margin: 8px 0 0;
}
.profile-inspector .profile-missing {
  color: #b66e56;
}
.property-bound {
  font-size: 9px;
  color: #869b92;
  margin: -7px 0 16px;
  line-height: 1.6;
}
.router-help {
  font-size: 10px;
  line-height: 1.7;
  color: #9a824f;
  background: #fcf8ed;
  border-radius: 5px;
  padding: 10px;
  margin: 10px 0 18px;
}
</style>
