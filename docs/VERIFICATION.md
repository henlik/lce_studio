# Verification

## SDL STUDIO branding — 20 November 2026

- Applied the supplied logo and favicon to the full/compact sidebar, sign-in
  screen and browser metadata. Visible product branding now reads SDL STUDIO.
  Original assets are served unchanged from the frontend public directory.
- Added shared navy/amber theme tokens and updated navigation, account controls,
  component Home, task/view controls, canvas tools and native editor chrome.
  Graph wire/port colours, exact-record black pins and result-state colours keep
  their semantic palettes. Existing account, draft and artifact identifiers stay
  compatible with saved work.
- Passed all **200 frontend tests**, TypeScript checks and the production build.
  The component workspace browser regression passed, including native authoring,
  data ownership, navigation, reload and checkpoint recovery. Chrome preview
  checks verified the title and original image bytes; desktop/mobile captures
  cover sign-in, Home, process flow, value connections and calculations, with no
  page errors or mobile horizontal overflow. Captures were visually inspected.
- The isolated preview server and database container were removed afterward;
  the existing studio and database containers remained running.

## Movable value connections — 20 November 2026

- Value connections now supports dragging public boundaries, owned component
  cards and model cards, plus editable wire bends. Endpoints remain attached
  during movement at non-unit zoom. Automatic routes avoid cards; hovering a
  wire highlights its actual source and target. A bend dropped over a different
  input changes only the layout. Resetting a route or arranging automatically
  changes only saved presentation metadata.
- Wires and connected scalar pins share their producer's colour. Connected
  scalar pins are filled; exact record and collection identities are black,
  with a separate connected flag and an explicit missing-source tooltip.
  Existing incompatible wires show a red dashed route and diagnostic instead
  of appearing valid after a port's type changes.
- Per-definition card positions and routes survive Home, reload, workspace and
  recovery exports, and restoration through the real IndexedDB checkpoint
  selector. Layout edits preserve canonical semantic hashes and independent
  hierarchy expectations. Effective locks and Viewer access prevent layout
  changes, including stale gestures.
- Passed **200 frontend tests**, TypeScript checks and the production build.
  The new wiring layout browser suite and existing journey, workspace and
  component-view suites passed in Chrome. Mounted canvas tests exercise real
  geometry, pointer capture, Escape cancellation, owner replacement, read-only
  changes, endpoint highlighting and presentation-only reset operations.
  Desktop/mobile captures were inspected; CI includes the new browser suite.
- The temporary verification server and isolated database container were removed
  after testing. Existing application services remained running.

## Workspace home Lock and Delete — 18 November 2026

- Added separate Open, Lock/Unlock and Delete controls to Home cards. A lock
  protects its definition and owned parts, including descendants shared by other
  designs. Protected cards identify their locking parent. Lock metadata survives
  export/recovery without changing semantic hashes; unlocked designs can still
  reference protected components.
- Effective locks guard parent mutations, layout writes, native editor bodies
  and snapshots, and delayed interface/data preparation callbacks. Read-only
  editors use the actual lock reason. Lock changes retain pending buffers while
  preventing stale native state from becoming a later edit after unlocking.
- Deletion rejects locked or externally referenced definitions, confirms the
  named target and captures its replacement main design. It saves the complete
  current recovery state before replacing the document, which archives the
  exact pre-delete snapshot including unapplied JSON. Only the chosen definition
  and its editor caches are removed; reusable descendants remain. Root/selection
  repair and deleting the final component return safely to Home. Restoring a
  checkpoint restores the whole earlier workspace, including its lock state.
- Passed **189 frontend tests**, TypeScript checks and the production build.
  Six browser suites passed: management, Home, component views, outline, flow
  authoring and workspace. Real Engineer interactions cover native read-only
  fields and drag protection, inherited/shared protection, protected reuse,
  unlock/editability, pending-buffer retention, cancel, explicit root replacement,
  exact IndexedDB checkpoint recovery and final-component deletion. Viewer
  management controls remain disabled and inspected documents unchanged.
  Desktop/mobile captures were inspected; CI includes the management suite.
- The temporary server and isolated database container were removed after
  verification; existing application services remained running.

## Current-design outline — 18 November 2026

- **This design** now starts from the active design context instead of always
  using the workspace's declared root. Opening or creating another design shows
  its own hierarchy. Drilling into an owned component keeps its parent and
  siblings, while direct Home/library opens show the selected component's tree.
- Tree, breadcrumbs and active highlighting use one validated occurrence path.
  Separate references to a shared definition retain distinct row identities.
  Names and added/removed parts update reactively; context survives reload.
  Stale ancestry falls back safely, and cycle/depth/row limits remain bounded.
  Internal experiment, diagnostic and pending-source links preserve their
  occurrence context. Navigation leaves canonical documents and roots unchanged.
- Passed **181 frontend tests**, TypeScript checks and the production build.
  Six browser suites passed: the new outline regression, workspace, Home,
  guided journey, connected flow and canvas authoring. The regression creates a
  second design alongside Hospital reception, switches through Home/library,
  adds/renames/removes parts, opens two shared occurrences and an experiment,
  reloads, and verifies exact context and unchanged semantic hashes. Viewer
  navigation also preserves the model. Captures were inspected; CI includes
  the outline regression.
- The temporary server and isolated database container were removed after
  verification; existing application services remained running.

## Attached condition and handoff labels — 18 November 2026

- Condition and handoff labels now use the midpoint along their actual rendered
  connector, for both automatic and manually arranged flows. Moving a source,
  target or intervening card recomputes the route and its attachment together.
  Labels no longer switch to whichever connector segment happens to be longest.
- Bounded placement keeps badges clear of cards and other badges. An offset
  label has a dashed guide from its exact route anchor to its badge border;
  shared geometry supplies rendering dimensions and canvas bounds. Route paths,
  handles, authored semantics and stored position formats remain unchanged.
- Labels render after connector strokes. Hovering a badge highlights its own
  route, and clicking it opens the same arrow inspector. Decorative guides and
  anchor dots ignore pointer events; the route retains keyboard access.
- Passed **169 frontend tests**, TypeScript checks and the production build.
  Three Chrome suites passed: extended canvas authoring, connected flows and
  component views. The regression measures native SVG path attachment while a
  source or target is held and dragged, after release, and after reload. It also
  checks an eight-node, eleven-edge bidirectional fixture, unchanged semantic
  hashes, mobile layouts and Viewer inspection. Desktop/mobile captures were
  inspected.
- The temporary verification server and isolated database container were
  removed after checks; existing application services stayed running.

## Component workspace home — 18 November 2026

- Added **Home → Your work** as the beginning for an empty component workspace,
  with searchable component cards, purpose, last view and pending-source counts.
  **Home** is visible inside a component, **New component** remains in the header,
  and **Continue working** resumes the current component. New components are
  added to the existing document without clearing its root or earlier work.
- Home/editor navigation is saved separately from the canonical model. Existing
  drafts retain their editor context. The editor stays mounted on Home, retaining
  unapplied source, independent evidence, interactive workflow sessions and unsent
  responses. Canvas view state is captured before leaving; stale writes from a
  hidden previous component cannot replace its saved viewport.
- Returning Home releases an expanded canvas and restores page scrolling.
  Finishing a background hierarchy experiment records evidence while retaining
  the user's Home screen. Viewer browsing preserves the canonical document;
  creation and replacement controls remain disabled.
- Passed **166 frontend tests**, TypeScript checks, the production build and all
  seven component browser suites. The dedicated Home suite checks fresh entry,
  search, creation/cancellation, unchanged canonical documents, exact native
  editor identity, nonzero viewport restoration, expanded-canvas exit, delayed
  experiment completion, pending source/evidence retention and an unsent real
  workflow response through Home and reload. Account isolation and Viewer
  nonmutation are checked in the same browser. Desktop/mobile captures were
  inspected; CI includes the Home suite.
- The isolated verification server and temporary database container were
  removed after testing. Existing application and database services remained up.

## Guided component working sequence — 18 November 2026

- Organized Interface & behavior around **Design**, **Implement** and **Verify**,
  with one selected canvas or native model editor at a time. The revisitable
  sequence is define responsibility → design or reuse → implement a part →
  connect contracts → verify, return and share. Management and recovery actions
  live in **Document**; the suggested next action follows the current component.
- Top-down placement creates a responsibility and its owned placeholder together.
  Implementation choices attach only the selected capability, while direct reuse
  retains the shared definition. Bottom-up creation opens implementation without
  fabricating a process plan. Typed value connections and public bindings are
  authored through real canvas handles and contained properties.
- Embedded native editors use compact task controls and retain their owner,
  experiment inputs, evidence and workflow session across Implement/Verify.
  Saved navigation retains per-definition task, selected model slot, canvas
  selection, viewport and valid walkthrough progress. Pending-source review is
  scoped to the selected hierarchy and opens the exact owned model.
- Verify groups actual checks by responsibility and links to the relevant field,
  route or model. Process walkthroughs review design paths; independent model
  experiments retain their own scenarios. Unsupported combined execution is
  explained before offering a run action. Viewer inspection preserves canonical
  documents and semantic hashes.
- Delayed calculation-interface checks preserve newer public-boundary edits.
  Extraction rejects definition/child limits before mutation. Native diagnostic
  focus cancels stale requests when navigation clears or replaces their target.
- Passed all **166 frontend tests**, TypeScript checks, production and Docker
  frontend builds, and all six component browser suites: workspace, hospital
  reception, connected flow, canvas authoring, exclusive views and the guided
  journey. Real Chrome interactions cover click/drag wiring with independently
  expected results, native model experiments, workflow response retention,
  pending-source recovery and exact same-kind model routing. Live restoration
  of a version-one IndexedDB checkpoint migrates navigation without changing its
  model or buffers; existing version-two explicit views remain preserved.
  Desktop/mobile captures were inspected. CI includes the guided journey suite.
- Verification used a temporary database and server on separate ports. Both
  were stopped and the temporary database container removed; the existing
  application, database and procurement viewer services remained running.

## Clear component views — 17 November 2026

- Replaced overlapping/duplicated canvases with eight explicit views, each with
  a purpose note. **Process flow** opens the process plan; **Inputs &
  calculations** contains public ports and pure value logic; **Components &
  wiring** contains the ownership diagram and typed connections. Data, State,
  Messages, Workflow implementation and Tests & evaluation retain their own
  editors. The process plan appears only in Process flow; executable workflows
  remain separately authored in Workflow implementation.
- New components, child implementations and the reception example open Process
  flow. Opening an implemented pure child opens Inputs & calculations. Readiness
  diagnostics select the corresponding view. Old saved navigation migrates
  without changing the document, evidence, positions or pending facet buffers;
  explicit current view selections survive recovery.
- Passed all **129 frontend tests**, TypeScript checks, production and Docker
  frontend builds. Chrome acceptance uses a definition owning both flow and
  calculations to prove only one authoring context appears at a time. It edits
  real calculation logic, process routes and owned data; checks pending JSON
  across all views, owner changes and reload; and verifies stable semantic hashes
  for view-only changes and a single account-scoped draft writer. Existing
  component authoring, reception flow, workspace/recovery and hospital-engine
  browser suites pass. Desktop/mobile captures were inspected.
- Verification services used isolated ports and were stopped after checks.

## Direct component canvas authoring — 17 November 2026

- Component Flow now opens a drawable canvas for a new component. The contained
  palette places start, responsibility, decision, wait and end steps. Nodes drag
  at the current zoom; output/input handles draw connectors. Selecting a step
  or arrow opens contained settings, and a quick successor action adds a
  connected step. Responsibility placeholders, names, implementation creation
  and reusable-definition resolution are available in that same canvas panel.
  Structure retains occurrence ports and typed value wiring.
- Manual arrows attach to their visible output/input handles and route around
  card interiors when a free orthogonal path is available. Manual condition
  badges avoid node interiors and earlier badges. Automatic layout retains its
  existing layering and return/interrupt lanes.
- Manual coordinates persist per definition as `editor.flowPositions`, through
  autosave, reload, workspace/recovery export and checkpoint restoration. Semantic
  stamps now ignore only the same designated metadata as the backend, so layout
  changes preserve checked readiness and earlier test evidence. Business data
  fields named `editor` or `stamp` remain semantic. Legacy evidence stamps are
  normalized when comparing them with the current draft.
- Canvas controls support zoom, fit, expand, Escape cancellation/focus return and
  deletion while not typing. Palette height reserves space in the viewport,
  including when buttons wrap on mobile. Settings stay bounded inside the canvas.
  Viewer inspection and design walkthroughs remain available without authoring
  controls or mutation through pointer gestures.
- Passed all **125 frontend tests**, TypeScript checks, production and Docker frontend
  builds, and component-design Go race tests. Chrome acceptance covers fresh
  in-canvas authoring, child implementation/refinement/reuse, pointer-created
  branch/repeat routes, zoomed movement, unchanged semantic hashes, saved layout
  reload, mobile panel bounds, entry visibility and Viewer nonmutation. Existing
  connected-flow, component-workspace/recovery and hospital-reception browser
  regressions pass. Desktop/mobile canvas captures were inspected.
- Verification used a temporary database and server on separate ports; those
  services were removed after the checks.

## Connected component control flows — 17 November 2026

- Replaced the reception example's disconnected default cards with authored
  control-flow diagrams. Root, Routine intake, Clinical readiness, Consultation
  dispatch and Emergency handoff now show start/end steps, child responsibilities,
  labeled decisions, explicit waits, repeats and emergency interruptions. Structure
  remains available for containment and typed data connections.
- Added canonical optional `Definition.flow`, retained through import/export,
  autosave and semantic hashing. Backend checks bounded references, child ownership,
  entry/end reachability, labeled outcomes, successors and explicit cycles.
  Incomplete flows remain draft-saveable; the pure adapter cannot silently execute
  their control semantics. Existing routing and observation-history leaves retain
  their own unchanged execution formats.
- Added a general flow editor and design walkthrough with current/visited step
  and arrow highlighting, explicit branch choices, wait acknowledgement, and child
  navigation. The walkthrough does not evaluate conditions or execute model effects.
  Reassessment is clinician-directed; arrival tagging is outside the repeat path.
  Dispatch shows release before reselection and non-blocking emergency cleanup.
- Diagram labels wrap, arrows meet node boundaries, loops/interruptions use outside
  lanes, and the entry centers in a scrollable mobile viewport. Viewer permissions
  explicitly permit diagram inspection/walkthrough while hiding flow authoring.
  Older saved Reception drafts can load the updated bundled example, preserving
  their prior document in a recovery checkpoint.
- Passed: component-design and state package race suites, `go vet ./...`, all
  **111 frontend tests**, TypeScript checks, production build and the complete
  Docker build. Chrome acceptance covers visible arrows, routine/emergency paths,
  waits, repeats and interrupts, nested navigation, optional clinical reassessment,
  editable arrow persistence/reload, fresh-component flow authoring, Viewer
  browsing, and mobile entry visibility. Desktop/mobile captures were inspected.
  The reception loader/recovery and independent-engine browser regression also
  passes with the connected document.

## Hospital reception top-down worked example — 17 November 2026

- Added an explicit **Hospital reception example** loader and a portable closed
  document with seven definitions. The root decomposes entry routing, routine
  intake, clinical readiness, consultation dispatch and emergency handoff. Typed
  placeholders remain visible; root State/Messages/Workflow are uncreated design
  obligations. The full root correctly reports valid draft structure with
  publication/execution still unavailable.
- The example records queue → called booth → National-ID/medical-record lookup →
  encounter/payment-policy attachment → repeated vitals → clinician-directed
  fever review → doctor reservation and acceptance. Emergency intake bypasses
  routine administration, with later reconciliation. Its valid synthetic data
  contract has 26 flat records and 33 relationships, including absent links for
  facts not yet known and separate historical encounter tags/latest observations.
- The existing Entry routing bundle executes four independent cases unchanged.
  The new Observation history leaf owns exact data/decision/state closures and
  executes three accepted observations, duplicate receipt replay and modeled
  restart. Latest selects measurement time then accepted append order; late older
  readings stay in history. Tests also cover stream isolation, wrong encounter or
  code, invalid representation and budget failure without partial state commits.
  No clinical threshold, prescription, live storage or engine behavior was added.
- Example loading protects pending JSON, flushes a current recovery checkpoint,
  rejects edits that race loading, and clears prior input/evidence/editor caches.
  Production/Docker bundling includes the external canonical JSON; the Vite dev
  server can resolve it as well. Existing reference workflows are retained and
  explicitly distinguished from this updated intake order and observation model.
- Passed: component-design and state package race suites, targeted `go vet`,
  portable state/decision CLI runs, all **99 frontend tests**, TypeScript checks,
  production build and Docker frontend build. Real Chrome acceptance covers
  opt-in loading, pending-buffer recovery, checkpoint preservation, hierarchy
  inspection, honest root readiness and execution of both implemented leaves.
  The updated walkthrough and all local documentation links were checked.
- Guide: [HOSPITAL_RECEPTION_DESIGN.md](HOSPITAL_RECEPTION_DESIGN.md). The full
  reception workflow, hospital adapters and clinical authorization remain design
  obligations; this example does not claim a deployed hospital application.

## Shared graphical component document — 17 November 2026

- Added a closed schema-1 component authoring document with one root, reusable
  definitions, distinct child occurrences, public typed boundaries, owned aspect
  bodies, connections and independent definition tests. Draft placeholders remain
  saveable; publication completeness and supported execution readiness are
  separate diagnostics. Selected pure hierarchies lower to existing exact
  component bundles. Repeated definitions retain separate invocation paths.
- Component navigation now opens contextual Interface & behavior, Data, State,
  Messages, Workflow and Subcomponents views. Embedded graphical editors write
  through to one account-scoped recovery document without replacing standalone
  workbench drafts. Placeholder fulfillment preserves occurrence IDs and wiring;
  behavior extraction redirects bindings and preserves parent expectations.
  Explicit **Attach owned data** prepares and embeds local exact contracts into
  behavior, state or workflow facets without a catalog installation.
- Protected owner identity across editor unmounts and asynchronous replies;
  checkpoint restoration remounts same-ID editors. Imported inputs and
  expected-only workflow scenarios survive editing. Structured test contracts
  remain available after readiness invalidation. Model export retains complete
  artifact closures and scenarios; recovery export also retains pending buffers.
  Loading indicators clear when their editor is unmounted.
- Backend checks cover nominal record/collection boundaries, input fanout,
  conflicting artifact identities across facets, dangling references, cycles,
  bounded shared-DAG traversal and expanded-instance budgets. Design hashes
  exclude designated editor metadata while retaining business fields with the
  same names. Authenticated check/prepare APIs do not install or persist models;
  Viewer checks are tested against an unchanged application database hash.
- Passed locally: complete Go race suite against disposable PostgreSQL 17,
  final targeted hierarchy/API/Viewer race tests, `go vet ./...`, all **99
  frontend tests**, Vue/TypeScript checks and the production build. Live API
  acceptance runs independent cases at all three hierarchy levels. Real Chrome
  acceptance covers top-down boundaries, compatible placeholder fulfillment,
  repeated reuse, hierarchy tests, all five contextual editors, graphical data
  edits, exact owned-data attachment, owner isolation, real IndexedDB reload and
  checkpoint recovery, and desktop/mobile layout. Captures were inspected.
- Drafts remain browser-local. Shared immutable hierarchy publication, combined
  hierarchical state/message/workflow execution and configuration-language
  round trips remain subsequent work. Existing flat system execution and
  configuration workspaces retain their established formats. No database schema
  changes or roadmap completion claims were introduced. See
  [design hierarchy and usage](DESIGN_HIERARCHY.md).

## Local accounts, RBAC and editor/evidence corrections — 17 November 2026

- Mandatory local accounts with Admin, Engineer and Viewer roles. Operator-token
  first-admin setup and the database-access administrator CLI have no default
  password or runtime authentication bypass. API checks enforce roles, current
  account/session state, same-origin requests and CSRF tokens independently of UI
  controls. Admin-only operations include account administration and backup reads,
  reset and restore. Viewer inspection endpoints are explicitly allowlisted and
  tested against the complete application database hash to prove no persistence.
- Salted standard-library PBKDF2-SHA256 (600,000 iterations), hashed opaque session
  tokens, stable derived CSRF, twelve-hour absolute/thirty-minute idle expiry,
  persistent account/source throttles, atomic session replacement, credential/role
  revocation and concurrent last-admin protection. Credential tables survive
  application reset/restore; browser archives exclude credentials.
- Keyed authenticated workspaces, per-user browser drafts, safe legacy draft
  claiming and nonce-only cross-tab session notifications. Stale response
  generations and mismatched response identities are rejected. Voluntary sign-out
  checks draft saving; reset/restore preserves other accounts' local drafts.
- System and Component Definition entry points now share one configuration editor.
  Recovery loading blocks editing, and timing replay hides/stops outside timing
  workspaces. Actual IndexedDB browser regression retains exact source files and
  the active file across Definitions → System → Definitions with one editor and
  no stale-writer conflict.
- Workflow transitions capture their own status, variables, task and owner state
  rather than an end-of-drain snapshot. New unified plans/reports use
  `system-dataflow-6` / `system-scenario-5`. Genuine older saved executions and
  portable configuration packages still reproduce through the version-5/4 legacy
  renderer; changed assertions, forged evidence and unsupported versions fail.
- Passed locally: complete `go test -race -count=1 ./...` against isolated
  PostgreSQL 17 schemas, `go vet ./...`, 79 frontend tests, Vue/TypeScript checks,
  production build, Compose configuration validation and all eleven authenticated
  API acceptance suites. The same eleven suites also passed against the final
  Docker image built with Go 1.25 and Node 22.
- Real Chrome browser acceptance passed for setup/sign-in, wrong credentials,
  account creation/role/activation/password-reset controls, last-admin protection,
  Engineer writes, Viewer UI/API restrictions, password/session revocation,
  account draft isolation, cross-tab fencing and mobile layout. The final Docker
  image passed first-admin setup and the complete authentication suite, plus the
  configuration suite with real cross-entry draft retention. Maintenance checks
  passed backup failure/stale snapshots, interrupted-operation recovery, old-tab
  fencing, damaged-file rejection and preservation of another account's drafts.
  Desktop/mobile captures were inspected.
- Patched DOMPurify and minimatch overrides resolve the dependency advisories
  found during installation; the final Docker dependency audit reports zero
  vulnerabilities. The existing large Monaco bundle warning remains.
- Temporary test processes, PostgreSQL/app containers and their network were
  stopped/removed. The existing running studio and its database were untouched.
  Setup and deployment instructions: [AUTHENTICATION.md](AUTHENTICATION.md).
  Local role enforcement does not claim tenant isolation, signed releases or live
  runtime authority; existing milestone accounting is unchanged.

## Studio backup, reset and restore — 15 November 2026

- Global backup/reset/restore dialog; downloadable and retained archives include
  the 18 application tables, current-browser drafts/checkpoints and ribbon settings.
  Restore creates a safety backup before replacing data. Built-ins remain.
- Snapshot comparison, PostgreSQL request leases, API epochs and IndexedDB
  generations protect against stale writes. Durable browser intent and idempotent
  server retries recover an interrupted reset/restore.
- Local targeted PostgreSQL tests passed for all-table round trips, 64-bit values,
  unrelated-table preservation, retained history, concurrent edits, FK rollback,
  cross-instance leases, confirmation and cross-origin/stale-session rejection.
- All Go packages passed with race detection (the server package was rerun after
  preserving HTTP 408 for cancelled request leases); `go vet ./...`, 56 frontend
  tests, TypeScript checks and the production build passed locally. Chromium and
  Docker Compose checks passed on `bcf67b8` (workflow `43769348054`). Browser
  acceptance covers failed backup, stale-snapshot rejection, download, a simulated
  storage failure after server commit, reload/recovery, old-tab fencing, damaged
  file rejection, restore and retained-backup selection. Desktop/mobile captures
  were inspected; the dialog header/footer were then kept outside its scroll area.
  No user workspace was reset during development.
- Guide: `docs/BACKUP_AND_RESET.md`. **M1 100%; weighted roadmap 33%, unchanged.**

## Language tutorial and source examples — 15 November 2026

- Added a task-oriented tutorial, an example index, primitive/binding reference,
  exact model-source links and the component/extraction API request fields.
- Added complete `basics`, `counter` and `expected-failure` projects. Each component
  has its own source and testbench. Existing hierarchy, reuse and inspection
  projects are included in the documented learning sequence.
- `go test ./cmd/configcheck -count=1` and `go vet ./cmd/configcheck` pass. The new
  acceptance test reads all six actual projects: 56 positive experiments pass;
  the negative control compiles, runs, reports expected 24 versus observed 23,
  and passes after the documented expectation repair.
- Also ran the built CLI on all six projects, checked their case counts and exit
  codes, and packed, verified and replayed Counter's four experiments. Relative
  documentation links were checked against the repository files.
- Engine and UI implementations are unchanged by this documentation increment.
  **M1 100%; weighted roadmap 33%**, unchanged.

## Component creation and extraction — 15 November 2026

- Explicit **New component** creates a scalar identity starter, its own source and
  TODO testbench, and entry imports. New workspaces remain empty. **Extract
  primitive** turns an inline scalar operation into a typed child with nested
  source/testbench files, retaining parent node identity, bindings, comments,
  fixtures, position and colour. Existing test expectations are not rewritten.
- Backend tests cover all eleven scalar operations (including both select
  branches), literals, upstream component outputs, child compilation without its
  parent, unchanged parent expectations, safe names, occupied folders and stale
  hashes. The extraction adds an invocation and therefore changes trace paths,
  call counts and depth usage; it is not a formal execution-budget equivalence
  proof. Structured and parameterized extraction require explicit authoring.
- Passed locally: complete `go test -race -count=1 ./...` with PostgreSQL,
  `go vet ./...`, Go build, 56 frontend tests, Vue/TypeScript checks and production
  build, and live configuration acceptance in a disposable PostgreSQL schema.
  The live exercise starts empty, creates/extracts a hierarchy, verifies unfinished
  testbenches fail, then supplies independent parent/child expectations and passes
  both. The existing 56-artifact/43-experiment and hierarchy acceptance still pass.
- Chromium acceptance passed on code commit `7ac06fe` in workflow `43758382483`,
  including creation/extraction, editing a generated TODO testbench into a passing
  independent test, and mobile creation-form overflow checks. Desktop hierarchy
  and mobile form captures were inspected. The Docker Compose build and all
  container API checks also passed. Local browser launch remains unavailable under
  the workspace socket policy.
- Instructions: **Create your own component hierarchy** in
  `docs/CONFIGURATION_LANGUAGE.md`. **M1 100%; weighted roadmap 33%**, unchanged.

## Component authoring workspace — 15 November 2026

- Replaced the configuration textarea with locally bundled Monaco, including its
  CSS, icon font and editor worker. Added nested composition and filesystem trees,
  file tabs, breadcrumbs, Back/Forward, per-file editor state, inline diagnostics,
  contextual suggestions, definition jumps, formatting and safe rename actions.
- Added an actual three-level project with four independent testbenches. Full and
  component-scoped runs use the existing engines. Zero selected tests cannot pass;
  newly scaffolded testbenches intentionally fail until their oracle is supplied.
  Scoped evidence is rejected as a whole-package report.
- Folder organization rewrites imports, preserves comments and whole modules, and
  rejects changes to compiled content or independent expectations. Reused modules
  stay shared; explicit source conflicts remain protected.
- **Passed locally:** complete Go race suite with PostgreSQL, `go vet ./...`, Go
  build, 56 frontend tests, TypeScript/Vue production build, the live configuration
  API acceptance (56 artifacts/43 experiments plus four nested example tests),
  and the hierarchy example through the standalone CLI. Additional Go tests cover
  folder idempotence, stale hashes, scoped evidence and entry-file test scaffolds.
- **Passed in Chromium CI:** Monaco and its production CSS/worker/font under the
  Go server CSP; raw source retains typed spaces across file changes; per-file undo,
  find, three-level navigation, component/full test execution, no horizontal overflow
  at 1440×1000 and 390×844, and mobile plane icons contained within the header.
  Desktop and mobile screenshots were inspected from workflow run `43745393916`
  (code commit `2ecfa23`). Docker Compose build and all container API checks also
  passed. Manual usability review with the engineer remains separate.
- Browser testing uses Ubuntu 24.04, supported by the pinned Playwright version.
  Monaco uses its established input mode after a real-browser test reproduced
  dropped spaces with experimental EditContext. Internal compilation no longer
  emits duplicate run notifications; mobile toast height is bounded. Local Chromium
  cannot start under this workspace's Unix-socket policy, so browser evidence comes
  from CI. The lazy Monaco bundle is roughly 1 MiB compressed (Vite size warning).
- **M1 100%; weighted roadmap 33%**, unchanged by this authoring UX work.

## Configuration Language 1.0 — 15 November 2026

- Six authoring gates implemented: versioned parsing/AST and typed diagnostics;
  local modules, parameters and fixtures; all eight current artifact kinds;
  shared-engine experiments; source/canvas editing; and portable immutable packages.
- The reference project compiles **56 artifacts in 100 source files** and passes
  **43 independently expected experiments**. It includes 37 inspection exercises
  plus six shared M1 scenarios. The two-module reuse example passes two separate
  expectations. Legacy stock migration preserves all nine component test cases.
- The installed catalog and portable compiler share `internal/assembly` resolution,
  compatibility checking and execution planning. No independent runtime semantics
  were introduced. Timed deployment experiments remain separate from logical
  workflow/state/message execution.
- **Passed:** full `go test -race -count=1 ./...` against isolated PostgreSQL schemas,
  `go vet ./...`, backend and standalone CLI builds, **53 frontend tests** and Vue
  production build. Three mounted Vue checks cover empty creation, visible navigation
  despite ribbon collapse, source-backed graph edits/test execution, and stale
  response protection. Compiler fuzzing completed 3,713 executions without failure.
- All eleven live API acceptance scripts passed, including the new configuration
  suite. CLI package generation and fresh replay succeeded without PostgreSQL.
  Tests reject wrong expectations, missing observations, corrupt provenance, unknown
  fields, stale edit hashes, escaping imports, cycles and excessive fixture expansion.
- PostgreSQL tests cover transaction rollback on a later artifact conflict,
  concurrent/idempotent installation, immutable release snapshots and reopening.
  A package with evidence is re-executed before installation; structural verification
  alone is not presented as proof that its supplied test report is authentic.
- Manual browser/mobile visual review and local Docker execution remain pending;
  the existing Vite chunk-size warning remains. Source hashes are integrity metadata,
  not signing, authorization or implementation-build attestation.
- **Configuration-language gates 6/6 (100% of the bounded authoring scope).
  M1 remains 100%; overall roadmap remains 33%.**
  Review with [CONFIGURATION_LANGUAGE.md](CONFIGURATION_LANGUAGE.md).


## Complete component source and testbench — 15 November 2026

- LCE Source 0.2 compiles scalar component bodies into generated data schemas,
  pure decision packages, an owned state machine, immutable definition pins and
  a demonstration system. Existing M1 assembly remains compatible. The stock
  component has 12 generated primitive nodes; its authored testbench runs nine
  independent cases, 22 steps and 74 checks.
- Cases cover reservation/exhaustion, denied quantities and wrong owners,
  rollback, lost replies, restart/replay, stale revisions, changed requests under
  the same ID, another domain and invalid initial state. Mutation tests prove
  incorrect status, outputs, state, revision, receipt/effect counts, event payload
  and reply-loss assertions fail with source locations. Another component checks
  multiple commands, strings, Booleans, durable values and volatile reset.
- PostgreSQL integration checks compilation without installation, idempotent
  catalog installation, immutable-version conflicts and new-version publication.
  Seven default-fixture cases also execute through the installed system model;
  states, revisions, receipts and event payloads match the source testbench,
  with saved system replay matching. The two fixture-override cases run in the
  standalone testbench; overrides do not alter installed definitions.
- **Passed:** full `go test -race -count=1 ./...` with PostgreSQL, `go vet ./...`,
  backend and CGO-disabled builds, 46 frontend tests, Vue production build and
  the full live `scripts/acceptance-system.mjs` suite. The CLI checks successful
  execution and nonzero exits for failed assertions and malformed source.
  Parser fuzzing completed 41,366 executions without failure.
- Components → Component definitions → Source & testbench exposes compile,
  test, explicit install, diagnostic selection, trace inspection and evidence
  download. Browser autosave includes source and the last report; stale evidence
  is labeled. System Source retains explicit checked application to the canvas.
- Manual browser/mobile usability and local Docker execution remain unverified;
  the existing Vite chunk-size warning remains. Testbench evidence includes exact
  source and hash; existing saved system evidence does not yet include source.
  These are bounded offline checks, not production execution or formal proof.
- **M1 100%; overall roadmap 33%, unchanged.** No milestone credit is added for
  this UX experiment. Follow [COMPONENT_SOURCE_GUIDE.md](COMPONENT_SOURCE_GUIDE.md)
  for manual inspection and [SOURCE_AUTHORING_EXPERIMENT.md](SOURCE_AUTHORING_EXPERIMENT.md)
  for the supported language and limits.

## VHDL-style authoring experiment — 15 November 2026

- Separate branch `codex/vhdl-style-authoring` adds bounded LCE Assembly 0.1,
  a VHDL-inspired component-assembly frontend into the existing system model.
  Standard VHDL, component behavior bodies, generics and new runtime semantics
  are not implemented. The existing graphical and execution paths are retained.
- Source has line/column diagnostics, a CLI, pure compile/example APIs, an
  independently autosaved UI draft, file import/export, compiled JSON preview
  and explicit apply after catalog/provider preparation. Stale source or canvas
  changes block applying the prior result. Canvas edits do not rewrite source.
- The 31-line M1 source produces the exact same prepared plan and reports as the
  reference example. All six scenarios and immutable saved replays pass. Missing
  dependencies, wrong owner mappings, malformed syntax, duplicate declarations,
  unsupported generics, request shapes and source limits are checked.
- Full Go race suite against PostgreSQL, go vet, backend/static builds, Vue
  production build, all 46 frontend tests and live system API acceptance passed.
  Parser fuzzing completed 98,093 executions without failure. Existing Vite
  chunk-size warning remains. Dockerfile now includes the embedded source sample;
  local Docker/container verification is unavailable because Docker is absent.
- Browser/manual authoring acceptance remains pending. Source text is exported
  separately and is not yet attached to saved execution provenance. No milestone
  credit is added: **M1 100%; overall 33%**. See
  [SOURCE_AUTHORING_EXPERIMENT.md](SOURCE_AUTHORING_EXPERIMENT.md).

## M1 connected offline engineering model — 14 November 2026

- Workflows now use the existing system state sessions and budget. Pure decisions,
  command responses, human responses, signals, bounded loops and typed broker
  handoffs run in one scenario. Broker tasks resume only from their correlated
  acknowledgement; direct human responses cannot forge that completion.
- Added exact modeled-workflow@1.0.0 and versioned capability checks for workflow,
  state and broker bindings. Inspectors configure exact owner pins and typed
  handoffs. The scenario editor exposes workflow starts/events/delivery/retry/
  checkpoint restarts, independent final assertions and a sequential token trace.
- The M1 fixture owns all five aspects and supplies six scenarios: complete
  journey, lost acknowledgement, stock rejection, atomic rollback, review loop
  with duplicate event, and cancellation with late acknowledgement. Handwritten
  expectations check shared revisions, receipts, intents, state, task correlation
  and workflow outcomes. Store tests also check subsequent direct owner access,
  malformed bindings/inputs, reserved identities, instance limits, cancellation,
  failed expectations and portable replay after all artifact catalogs are removed.
- system-dataflow-5/system-scenario-4 preserve older plans and omitted-field report
  formats. Saved evidence retains its provider checks, portable workflow locks,
  mappings, hashes and reports; replay remains separate and immutable.
- Full Go race tests against PostgreSQL, the live API acceptance suite, all 43
  frontend tests and Vue production build passed. The final cancellation guard
  has focused systemrun/workflow race coverage; go vet and backend build passed.
  The frontend regression includes editing API scenarios whose empty optional
  assertion maps were omitted. Vite retains its existing chunk-size warning.
- **M1 100%; overall 33% (+5 percentage points)** on the unchanged weighted
  roadmap. This closes the bounded offline joint-execution gate. Manual desktop
  and mobile interaction remain pending; automated results do not establish UX
  quality. Use [M1_MANUAL_ACCEPTANCE.md](M1_MANUAL_ACCEPTANCE.md) for the complete
  joint inspection, with a pending-results table.
- Scope: supported dataflow arrows remain acyclic; workflow control uses its
  pinned node graph and explicit owner/message mappings. Model restarts do not
  test live process/disk recovery. Live providers, nested workflow calls,
  clock-driven delivery, calibrated continuum deployment, general implementation
  conformance, production security and autonomous runtime remain later work.
  Scenario assertions and exact replay do not evaluate system contract claims.

## Shared owners and offline broker — 14 November 2026

- Added pinned message actor mappings to existing system state owners; exact machine identities and provider versions are checked. Delivery reuses the same state sessions, revisions, receipts, budgets and effects as graph and owner calls.
- Added modeled-broker@1.0.0, explicit dispatch/delivery/retry/broker restart steps, typed message expectations, contextual inspector bindings and a sequential message journey. Envelopes and acknowledgements persist across modeled broker restarts.
- The 14-step stock-to-ledger exercise covers source rollback, missing intents, dropped delivery, recipient rollback, lost acknowledgement, owner/broker restart, duplicate suppression and repeated dispatch. Additional tests interleave graph calls and later direct owner writes with delivery, preserving current state while replaying historical receipts.
- New versions system-dataflow-4/system-scenario-3 preserve old reports. Frozen transport plans replay without current artifact catalogs. Invalid mappings, unsupported providers, malformed transport steps and independently wrong expectations are rejected or fail as appropriate.
- Full `go test -race -count=1 ./...` passed against PostgreSQL. After the final trace refinement, focused systemrun/delivery race tests, `go vet ./...`, backend build and Vue production build passed again. All 40 frontend tests and the full live API acceptance suite passed, including the new message exercise and replay. Browser/mobile interaction remains unverified; the environment previously blocked Chromium Unix sockets. Vite retains its existing chunk-size warning.
- Roadmap remains **28% overall; M1 80% (+0 points)**. The four message steps are implemented; workflow, continuum, live-provider and general implementation-conformance integration remain open. Walkthrough: [SYSTEM_MESSAGES.md](SYSTEM_MESSAGES.md).

## Shared multi-command owners — 14 November 2026

- System instances can select a graph entry command for each state aspect.
  Preparation checks the named slot/command and rejects connections to another
  command's interfaces. The inspector loads choices from the exact pinned state
  artifact; ambiguous owners require an explicit selection.
- Shared scenarios add explicit owner-command steps with typed inputs, command
  name, request identity, expected revision and fault. They share ownership,
  revisions and receipts with graph calls but do not traverse graph connections.
  Direct command/restart trace views focus on the targeted owner.
- The versioned stock reference adds an independently reusable pure adjustment
  decision and a second command. Its ten-step scenario exercises reserve/adjust,
  duplicate replay, lost reply, restart, cross-command identity conflict, stale
  revision, rollback and denial. Handwritten final expectations are availability
  7, revision 3, four receipts, two intents and a reset volatile counter.
- `system-dataflow-3` and `system-scenario-2` identify the new behavior. Legacy
  unselected sole-command plans and invocation/restart scenarios retain their
  previous version identifiers and report shapes. Replay verification recognizes
  both generations; store tests remove catalogs before reproducing new reports.
- Full `go test -race -count=1 ./...`, `go vet ./...`, backend build, Vue production
  build, all 37 frontend tests and the live system API acceptance suite passed.
  Tests also cover historical receipt outputs without restoring old state,
  owner isolation, invalid entry selections, wrong ports/inputs, malformed direct
  envelopes, missing expectations, immutable persistence and cancellation.
  Vite retains its existing chunk-size warning.
- Browser/mobile interaction remains unverified due to the environment's Chromium
  Unix-socket restriction. Manual checklist: install the example; load pinned
  command choices in the inspector; prepare and run both scenario modes; change
  owner/command and inspect reset inputs; inspect direct-step trace focus; try a
  mismatched entry; reload drafts/history; verify replay and export; inspect narrow layouts.
- Roadmap remains **28% overall, M1 80% (+0 points)**. Selected entries and explicit
  multi-command interleavings are implemented; message/workflow adapters, live
  provider execution and general implementation conformance remain open.
  Walkthrough: [MULTI_COMMAND_SYSTEMS.md](MULTI_COMMAND_SYSTEMS.md).

## Saved system execution replay verification — 14 November 2026

- The Execution perspective now verifies saved pure, state and shared-scenario
  reports using their pinned snapshots without querying current artifact catalogs.
  Source identity, design/input hashes, new plan/report hashes, engine/mode support
  and re-derived schedule/input requirements are checked before replay.
- Separate immutable verification records retain source snapshot identity,
  verifier version, checks, replay report and up to 32 deterministic JSON-pointer
  differences with bounded previews. Matched, mismatched and unverified results
  have distinct UI labels; failed or unverified scenario assertions are never
  promoted by exact reproduction. History and JSON export are available.
- Legacy snapshots remain replayable with an explicit missing-plan/report-hash
  limitation. Unknown snapshot/engine versions and unsupported claim semantics
  remain unverified. No signatures, live implementation checks or contract verdicts
  are introduced. The API rejects client-supplied replacement inputs/plans.
- Full `go test -race -count=1 ./...` passed against PostgreSQL. After the final
  source-identity check and additional unverified-scenario regression, focused
  replay/state/API race tests passed again. `go vet ./...`, backend build, Vue
  production build, all 34 frontend tests and the live system API acceptance
  suite passed. Vite retains its existing chunk-size warning.
- Negative checks cover changed identities/content, missing hashes, changed
  scheduling metadata, unavailable engines, invalid pinned definitions, incomplete
  inputs, report differences, bounded previews, immutable attempts, cancellation,
  missing records, invalid bodies and shared execution-capacity rejection.
  Catalog-removal tests reproduce pure, state, successful/failed/unverified
  scenarios; stored negative verification outcomes remain inspectable.
- Browser/mobile interaction checks remain unverified because system Chromium
  cannot open its required Unix socket in this environment. Manual checklist:
  open a saved execution; Verify replay; inspect original failed assertions;
  reopen Previous verifications after reload; export; switch executions during
  a pending request; inspect narrow-screen controls and mismatch tables.
- Roadmap remains **28% overall, M1 80% (+0 points)**. This makes reproducibility
  accessible, without completing joint engine or implementation-conformance gates.
  Walkthrough and API contract: [SYSTEM_REPLAY.md](SYSTEM_REPLAY.md).

## Design library and navigation correction — 14 November 2026

- Design opens System architecture, and new sessions start there. Recovered
  sessions keep their workspace and draft. The global installed-library shortcut
  opens the design library; Databases & brokers opens its Supporting services tab.
- The design library separates installed components/definitions, supporting
  services and actors/workload. Catalog kernel metadata distinguishes reusable
  behavior packages from timing profiles. Fixed conformance adapters and offline
  state providers are labelled explicitly; unavailable live integrations are not
  presented as executable services. Advanced artifact attachments remain accessible.
- Timing flow, its requirements, deployment simulation, results and history now
  live under Simulation. The old catalog is labelled Timing profile library, its
  nodes are simulation blocks, and a visible button returns to system design.
  Existing project models, saved artifacts and execution semantics are preserved.
- Vue production build and all 34 frontend tests passed, including the updated
  canonical workspace navigation checks. Focused Go race tests for System,
  Definition and Catalog in system/store/server passed against PostgreSQL, together
  with vet, backend build and the complete live system API acceptance script.
- Desktop/mobile visual verification remains incomplete: the available system
  Chromium exits during launch with `socket() failed: Operation not permitted`.
  Manual checks: select Design from Simulation; open the global installed library;
  switch all three library sections; add/configure a modeled provider; open the
  component editor; browse timing profiles; return to Design; inspect narrow layouts.
- Roadmap remains **28% overall, M1 80% (+0 points)**. This corrects navigation and
  terminology without adding engine-checkpoint credit. See [STUDIO_NAVIGATION.md](STUDIO_NAVIGATION.md).

## Shared graph scenarios — 14 November 2026

- Shared scenarios retain isolated state sessions across ordered graph invocations
  and explicit owner restarts. Envelopes carry command IDs, expected revisions and
  optional before-commit or after-commit-before-reply faults. Pure and state work
  share the execution budget; existing single-run report shapes remain compatible.
- The six-step stock example commits 5 → 3, replays without another write, rejects
  a stale revision, commits 3 → 2 with a lost reply, restarts, then replays the saved
  receipt. Final revision is 2 with two receipts, two effect intents and volatile
  counter 0. Conflicts and lost replies produce no downstream response transfers;
  consumers with missing inputs are recorded as skipped.
- Engine tests cover rollback, identity conflict, historical receipts without state
  restoration, fresh independent runs, deterministic replay, malformed envelopes,
  bounds/cancellation, failed expectations and unverified runs without assertions.
  PostgreSQL tests preserve immutable scenario snapshots, record failed verdicts,
  reject malformed runs without success records, and reproduce complete reports
  after deleting the state catalog.
- Full `go test -race -count=1 ./...`, `go vet`, backend build and live system API
  acceptance passed against PostgreSQL. Acceptance retains previous conformance,
  ownership and execution checks and adds shared-scenario continuity, blocked
  transfers, expected-state failures and mixed-body rejection. Vue production build
  and all **34 frontend tests** passed. Browser/mobile interaction checks remain
  outstanding, and the existing Vite chunk-size warning remains.
- The editor supports typed step inputs, explicit envelopes, reorder/duplicate,
  restart/fault choices, step outcomes and full final-state expectations. Drafts
  autosave per system. The report distinguishes passed, failed and unverified
  scenarios; system contract claims remain unevaluated. See
  [SHARED_SYSTEM_SCENARIOS.md](SHARED_SYSTEM_SCENARIOS.md).
- Scope: one declared interleaving and repeated invocations of each state aspect's
  single command definition. This is not exhaustive race exploration, parallel
  timing, multi-entry command selection, message delivery or live deployment.
  Roadmap remains **28% (+0 points), M1 80%**, with unchanged checkpoint weights.

## Connected state execution and offline provider bindings — 14 November 2026

- Pure tasks and single-command state aspects execute in one bounded graph through
  exact `modeled-state@1.0.0` bindings. The existing state kernel supplies atomic
  commits/denials, revision and receipt semantics, and pending effect intents.
  Shared providers preserve isolated component ownership and distinct effect IDs.
- The synthetic request → stock owner → summary example produces eight events.
  Quantity 2 changes stock 5 → 3 at revision 1 and emits one intent. Quantity 9 is
  denied at revision 0 with stock 5, one denied receipt and no intent. Each fresh
  run starts from its declared state. Missing/unknown bindings and live provider
  kinds are rejected rather than ignored.
- Full `go test -race -count=1 ./...` passed against PostgreSQL, as did `go vet`,
  the backend build and live system API acceptance. Acceptance retained all prior
  scenarios and added commit/denial, provider rejection, design persistence and
  immutable execution round trips. Store tests removed the state catalog and
  reproduced the complete saved report using its portable plan.
- Vue production build and all **32 frontend tests** passed, including provider
  import shape validation. The UI adds provider editing, provider notices and
  before/after state, revision, receipt and intent inspection at the token step.
  Browser/mobile interaction checks remain outstanding; Vite's existing chunk
  size warning remains. See [STATE_SYSTEM_EXECUTION.md](STATE_SYSTEM_EXECUTION.md).
- Pure reports retain engine `system-pure-1`; state reports use `system-dataflow-2`.
  This is offline model execution with claims unevaluated. One command per state
  aspect is supported; multi-command schedules, shared state, delivery, workflows,
  live database adapters, deployment and runtime conformance remain outside it.
- Roadmap remains **28% (+0 points), M1 80%**. The final joint-execution checkpoint
  remains open; its scope and weights are unchanged.

## Connected pure execution and token traces — 14 November 2026

- Connected pure behavior packages and behavior-only component definitions execute
  as bounded acyclic dataflow graphs. Tests cover exact typed values, deterministic
  scheduling, fan-out/fan-in, internal aspect links, input completeness, conflicting
  producers, cancellation and aggregate operation limits. Failures return no
  successful partial report.
- Successful runs persist immutable design/input snapshots, exact portable bundles,
  content hashes, outputs and ordered start/completion/transfer events in PostgreSQL.
  Regression tests remove the installed catalog and replay the saved plan, comparing
  the complete report. Duplicate execution IDs cannot overwrite existing evidence.
- Full Go race tests (`go test -race -count=1 ./...`), `go vet ./...`, backend build,
  Vue production build and all **31 frontend tests** passed. The final aggregate-budget
  regression also passed in a fresh focused race run. Live PostgreSQL/API acceptance
  passed, retaining seven conformance scenarios and adding execution preparation,
  the five-event reception handoff, immutable history and unsupported-input rejection.
- The Execution perspective provides generated input forms, task/link highlighting,
  trace stepping, saved history and JSON export. Frontend tests cover typed-value
  conversion; browser/mobile interaction and visual checks remain outstanding.
  Vite retains its existing large-chunk warning. Follow [SYSTEM_EXECUTION.md](SYSTEM_EXECUTION.md)
  for the reproducible manual walkthrough and exact limitations.
- This runner evaluates pure models only: `claimsEvaluated` is false. Cycles,
  state/message/workflow aspects, external effects, resource bindings and deployment
  plans are rejected. The example uses synthetic record pass-through boundaries,
  not the full reception workflow. UI/API replay and signed provenance remain future work.
- Roadmap v1 stays **28% (+0 points), M1 80%**. This implements the pure portion of
  the remaining M1 checkpoint; stateful integration and typed provider bindings are
  still incomplete. No checkpoint weights or acceptance scope were changed.

## System-wide static compatibility — 14 November 2026

- Optional source/target aspect ports are preserved in system design persistence
  and imports. Typed edges are scoped to exact component instances and check
  direction, scalar or nominal record identity and single-producer inputs.
  Internally bound manifest inputs reject additional external producers.
- System resolution inspects direct behavior roots, owned manifest aspects and
  legacy attachments, including transitive and embedded dependencies. Conflicting
  content for one artifact identity across instances is rejected. Untyped legacy
  connections remain readable with explicit `incomplete`/`untyped` status; they
  do not receive a typed compatibility verdict.
- Interface inspection works independently of unfinished claims, connections and
  deployment data. It returns no whole-system validity verdict. UI changes clear
  stale port options; full checks reject stale response snapshots.
- The explicit reception-to-consultation exercise installs three reusable synthetic
  record-boundary packages atomically. Matching encounter contracts pass; version
  mismatch, missing/wrong endpoints and multiple producers fail. The fixed
  conformance runner rejects this static fixture as an unsupported implementation.
- Full Go race tests (`go test -race -count=1 ./...`), vet, backend build, Vue
  production build, all 28 frontend tests and live PostgreSQL/API acceptance passed.
  Acceptance retains seven conformance scenarios and adds fixture installation,
  positive/negative typed links, incomplete-draft inspection, legacy disclosure
  and typed design round-trip persistence. Vite retains its large-chunk warning.
- Browser interaction and mobile visual checks remain outstanding. The manual
  exercise and exact limitations are in [SYSTEM_CONNECTIONS.md](SYSTEM_CONNECTIONS.md).
- Roadmap v1 is **28%**, previously **23%** (+5 points), with M1 **80%**. The
  compatibility/closure checkpoint is accepted within the declared static model;
  joint execution and provider bindings remain unfinished. No execution ordering,
  liveness, required-input completeness, clinical correctness, deployment readiness
  or formal proof is claimed by a compatible connection.

## Manifest compatibility and dependency inspection — 14 November 2026

- Optional immutable aspect links declare source and target slot/interface/port.
  Backend validation rejects missing endpoints, wrong direction, scalar or nominal
  record type mismatches and multiple producers for one input. Link-free manifest
  digests remain compatible; frontend installed comparison normalizes empty links.
- Definitions inspect catalog-resolved composite closures and validated embedded
  state/message/workflow dependencies. Conflicting content under one kind/ID/version
  is rejected across aspects. A missing transitive behavior dependency blocks
  installation and resolution of an already installed definition.
- Timing-profile roots intentionally expose no ports. A timing profile used as a
  composite's descendant is rejected, rather than silently treated as a root.
- The full Go race suite, vet, backend build and live PostgreSQL/API acceptance
  passed. After the timing-descendant fix, focused race tests for definitions,
  aspect links and catalog resolution, vet, build and live acceptance passed again.
  Vue production build and all 27 frontend tests passed. Vite retains its existing
  large-chunk warning. Browser and mobile interaction verification remains pending.
- The Connections view exposes port choices, highlights rejected link cards and
  shows dependency occurrence paths and exact digests. A reproducible manual
  exercise is in [COMPONENT_DEFINITIONS.md](COMPONENT_DEFINITIONS.md).
- Roadmap remains **23% (+0 points), M1 60%**. This increment advances the
  compatibility checkpoint but does not complete its system-wide scope. The history
  explicitly records partial progress without changing weights or awarding credit.
- Limits: no joint execution, inter-aspect scheduling, cycle/liveness guarantee,
  mandatory-input completeness, typed system-instance connections or provider
  compatibility. Type compatibility does not establish those properties.

## Versioned component ownership and roadmap progress — 14 November 2026

- Component definitions own 1–32 named exact aspect references. PostgreSQL versions
  are immutable, idempotent on identical installation and integrity-checked before
  system resolution. System evidence can expand a manifest into its pinned aspects.
- Automated tests exercise behavior, data, state, messages and workflow editor
  payloads; version conflicts; invalid/missing pins; manifest tampering; old and new
  reference kinds; and preservation of unsupported joint-execution rejection.
- Go race tests (`go test -race -count=1 ./...`), vet, backend build, Vue production
  build and all 25 frontend tests passed. The live API acceptance passed both the
  existing seven conformance scenarios and the new ownership/editor/resolution
  checks against real PostgreSQL. Vite still reports its existing large-chunk warning.
- Editor handoffs now wait for an editor's loading action and consume each request
  once. The source-component banner and return navigation are implemented. Browser
  interaction and mobile visual verification remain outstanding; this environment's
  previously recorded Chromium socket restriction prevented browser verification.
- Roadmap v1 progress is **23%**, from a retrospectively recorded **18% baseline**:
  M1 60%, M2 40%, M3–M6 0%. The UI and generated blueprint use one weighted checkpoint
  source. Tests require evidence for accepted gates and keep the score/history aligned.
  This is a scoped planning estimate, not test coverage or production readiness.
- Limits: no cross-aspect compatibility proof, joint engine execution, signed
  publisher identity, general implementation sandbox or live autonomous controller.
  The manual walkthrough is [COMPONENT_DEFINITIONS.md](COMPONENT_DEFINITIONS.md).

## Direct system catalog resolution — 14 November 2026

- System references resolve by exact kind, ID and version across component,
  data, state, message and workflow catalogs. Typed content digests and definition
  validity are checked. The built-in adapter namespace cannot be shadowed by
  installed packages.
- Tests cover all five installed kinds, missing versions, wrong kinds, ambiguous
  identities, content tampering, missing artifact error paths and unavailable
  storage. Unresolved references cannot start conformance execution; incomplete
  designs remain saveable as structurally valid drafts.
- New conformance evidence records resolved identities and digests. Older runs
  remain readable without this metadata. The reference library exposes installed
  definitions and explicit attachment to a selected component instance.
- Full Go race tests, vet, backend build and live system API acceptance passed.
  Frontend production build and all 21 frontend tests passed. Browser visual
  verification remains outstanding under the previously recorded restriction.
- This checks direct reference availability/integrity, not complete external
  dependency closure, connection type compatibility or executable provenance.

## Engineering/runtime navigation and blueprint — 14 November 2026

- Hierarchical navigation preserves all eleven existing workspace destinations,
  groups component aspects under Engineering → Components and system planning
  under Engineering → Design, and adds planned runtime/foundation destinations.
- The shared capability catalog contains 29 scoped entries: 7 available,
  9 partial and 13 planned. Each entry includes current scope, next work,
  dependencies and an acceptance condition; six milestone gates describe the
  implementation sequence. These counts do not measure product completion.
- Frontend production build and 21 frontend tests pass. New checks cover existing
  route reachability, planned-runtime non-executability, dependency integrity and
  the distinction between independent artifact editors and unified ownership.
- Existing backend behavior is unchanged. The prior full backend/conformance
  verification is recorded below. Interactive browser/mobile verification remains
  outstanding because Chromium startup was blocked by the environment's socket
  permissions in this session.

## Unified system and reception conformance increment — 14 November 2026

Verified with PostgreSQL 17.11, Go 1.25.5 and Node.js 24.22.1.

- Full `go test -race -count=1 ./...`, `go vet ./...`, and backend build passed.
- Frontend production build and all 17 frontend tests passed, including empty designs and safe import/nullable API normalization.
- Live `scripts/acceptance-system.mjs` passed: design persistence, seven scenario expectations, model/implementation verdicts, immutable evidence retrieval after design edits, and unsupported claim rejection.
- CLI execution of `examples/system/reception-intake.system.json` passed all seven scenario expectations against PostgreSQL. Deliberately faulty deduplication violates its contract; missing evidence is inconclusive.
- Browser smoke testing was attempted but Chromium startup was blocked by a socket permission restriction. No new visual/mobile-browser verification is claimed.
- CI now runs the new API acceptance script in both native and Compose jobs; remote CI status is separate from these local results.

This is the bounded reference adapter described in [SYSTEM_CONFORMANCE.md](SYSTEM_CONFORMANCE.md). Existing engine tests remain green; cross-engine execution, catalog resolution, signed implementation provenance, real process crashes and production orchestration are not supplied by this increment.

## v0.8 executable task workflows and reception reference — 12 November 2026

Verified with PostgreSQL 17.11, Go 1.25.5, Node.js 24.22.1, npm 11.9.0 and the production Vue build.

- Full `go test -race -count=1 ./...`, `go vet ./...` and backend build passed. Vue TypeScript checking and production build passed without new dependencies. The existing main JavaScript chunk advisory remains.
- All eight live API suites pass **122 acceptance groups**: the existing 101 plus 21 independent workflow/reception groups. Existing pure/data, state, delivery and timed simulation schema/digest fixtures remain valid.
- Nineteen handwritten reference scenarios pass: eighteen reception cases and one nonclinical service-desk reuse case. Forty-seven portable artifacts include raw definitions, exact locks, run files, decisions, state owners and a nominal data contract. The original EntryRoute digest remains unchanged.
- Reception normal completion requires explicit identity confirmation, current clinical release, payment disposition, an atomic owner reservation and receiving-doctor acceptance. Numeric tickets, new-patient registration, confirmed-no-affiliation, unresolved identity/affiliation, fever review, missing observations, stale release, no-doctor and reservation-denial paths are checked independently.
- Emergency interruption is checked at all eleven routine task activations. It cancels the exact task, releases a held routine reservation and waits for explicit ECU acceptance. An unavailable unit remains pending; a late physician response cannot restart routine routing. Separate arrivals can reuse a patient while retaining distinct encounter/case identities.
- Generic protocol checks cover exact dependency/type validation, rejected-event receipts, same-ID replay/conflict, structured snapshot isolation, simultaneous signal assignments, ordinary command error routes, immutable catalogs and complete failed/unverified evidence. Bound violations create no partial saved result.
- Exact limits are exercised: 256 transitions with 64 tasks and 64 event receipts succeeds; a 257th transition rejects. Shared pure/owned work reaches 4,096 operations and 160 component invocations before the next loop rejects. Context, task fan-out, package closure and complete-evidence byte limits are also tested.

### Production browser checks

- The Workflows workspace initially contained zero steps. Examples loaded only on request. Starting Interactive used root inputs with zero scripted events, paused at initial screening, then issued ticket 100 and waited for its call. Replaying the screening event left the same ticket/task active.
- An interactive emergency signal cancelled that queue task, waited for receiving acceptance and completed only after explicit synthetic ECU acceptance. Saving retained the trace as **unverified**.
- The complete ordinary scenario passed with eleven completed tasks, 152 pure operations and 24 component invocations. Changing its expected completed count to ten produced a saved failed verdict with `Expected 10, got 11.` Opening earlier passing evidence preserved the edited scenario.
- The fever scenario passed while waiting at `feverReview`, with no reservation. The post-reservation emergency scenario passed with the physician task cancelled and its late response rejected.
- Inspected EntryRoute down to its four primitive nodes. Hierarchy/inspector collapse, workflow expansion and Escape restore worked. Installed the exact workflow, exported it and reimported it through canonical server validation.
- No application-origin browser warnings or errors were observed. Mobile-specific visual verification remains incomplete because viewport resizing is not exposed by the available browser API.

### Implemented boundary

This is a bounded, deterministic task-workflow experiment runner. Interactive continuation reruns the declared event sequence from its initial owner configuration. PostgreSQL stores definitions and experiment evidence, not live patient sessions. Registry/affiliation/workforce/payment responses and professional assessments are explicit synthetic task responses. Queue numbering is scoped to a single-case experiment; doctor owners model individual slots. No live staff authentication, treatment automation, payment execution, persistent multi-patient scheduling, nested workflow calls or coupling to hardware/network/power simulation is claimed. These remain separate runtime integration work. See [TASK_WORKFLOW_CONTRACT.md](TASK_WORKFLOW_CONTRACT.md) and [HOSPITAL_RECEPTION_REPLICATION.md](HOSPITAL_RECEPTION_REPLICATION.md).

## v0.7.1 empty workspaces and canvas usability — 12 November 2026

Verified against PostgreSQL 17.11 with Go 1.25.5, Node.js 24.22.1 and npm 11.9.0.

- Full Go race tests, vet, production backend build and all seven live API suites pass: **101 acceptance groups**. Vue TypeScript checking and the production web build pass without new dependencies. The existing initial JavaScript chunk size advisory remains.
- Fresh application, component, data, state and message editors start empty. In the production browser, each definition editor's New action returned to an empty definition after explicitly loading an example. Refresh did not inject examples. An empty application project saved and reopened with zero components, connections and requirements.
- Collapsing the main navigation and both Design panels increased the measured application canvas width from 694 to 1,284 pixels at the tested desktop size. A node name survived hiding/reopening its inspector; a component operation survived changing workspaces and returning. An edited application prompted before replacement, while pristine blank drafts opened examples directly.
- Expand, zoom, Fit and Restore/Escape were exercised for application, pure component, data, state, message and deployment canvases. Expansion filled the viewport and released page scroll locking on restore. Deployment topology and geography both supported fitting; selecting a resource reopened its hidden inspector.
- The design guide displays the current artifact/view, explains top-down and bottom-up composition, and explicitly labels the unified hierarchy as planned. It does not change an artifact's kind or claim a stored parent/child tree.
- Read-only review identified and resolved scroll locking when a conditional canvas disappears, and an expanded-canvas minimum-height conflict on short mobile layouts. Mobile-specific visual verification remains incomplete because viewport resizing is not exposed by the available browser API.

This patch changes authoring defaults and presentation only. Application version is 0.7.1; delivery remains 0.7.0, state 0.6.0, pure/data 0.5.0 and timed simulation 0.3.0. Runtime schemas and canonical digest fixtures are unchanged. Component/data/state/message drafts remain separate artifacts; creating a new application project does not erase another workbench's draft or shared catalog. See [DESIGN_HIERARCHY.md](DESIGN_HIERARCHY.md) for the intended common hierarchy and current limits.

## v0.7 typed delivery between owned machines — 12 November 2026

Verified against PostgreSQL 17.11 with Go 1.25.5, Node.js 24.22.1 and npm 11.9.0.

- Full Go race tests, vet and the production backend build passed. Additional completed state-session/delivery tests passed with race detection. The Vue TypeScript and production build passed without new dependencies; Messages loads as a separate approximately 70 kB uncompressed chunk. The existing large initial JavaScript chunk advisory remains.
- Seven live API suites pass **101 acceptance groups**: 13 legacy, 11 continuum, 12 workflow, 12 scalar composite, 16 data/structured, 19 state and 18 delivery. The new suite uses independently calculated outcomes, hashes and capacity boundaries rather than copying engine results into expectations.
- The shared pharmacy/library model passes both 19-step reference scenarios at 172 primitive operations and eight component invocations. Six delivery attempts produce three recipient commits. A separate 27-step relay oracle checks downstream dispatch before upstream acknowledgement, explicit cycles, fanout, denial, immutable stale revisions and retry faults.
- Delivery checks distinguish dispatch from execution, drops from rollback, committed acknowledgement loss from acceptance, historical receipt replay from current state, and already acknowledged no-ops from additional attempts. Acknowledgement loss applies to replayed receipts too. Frozen input maps and target revisions remain unchanged across retries and redispatch conflicts.
- State sessions reuse the existing kernel, retain no growing history, isolate definitions/initial values and share conservative work, receipt and effect budgets. Both complete canonical v0.6 result digests remain unchanged after the refactor.
- Boundaries include 8 owners, 16 routes, 32 messages, 64 receipts, 128 effects, 4,096 operations/invocations, model-wide unions of 64 component and 32 data locks, 64 KiB mapped values and 2 MiB complete evidence. A 4,096-operation experiment across distinct machine sessions succeeds; the next command aborts. Failed work consumes shared reservations. Mapping and evidence amplification reject before retained copies or publication.
- Strict raw decoding checks explicit message attempt counts, safe revisions, unsupported fields, null maps and trailing input. Original raw JSON reaches Go before browser canonicalization. Model/scenario/body byte limits, cancellation and shared computation admission prevent rejected work from producing saved evidence.
- PostgreSQL checks cover an independent immutable model catalog, concurrent installation, version conflicts/capacity, complete run snapshots and newest-50 summaries. Installing delivery models does not populate other catalogs. Repeated run submissions initialize fresh simulated owners and transport state.
- The offline delivery checker validates raw models and exact locks, runs both portable examples without PostgreSQL, emits independent failed verdicts with a nonzero exit status, and explicitly labels empty expectation lists unverified.

### Production browser workflow

- Ran both reference experiments and inspected acknowledgement loss followed by receipt replay after restart. The historical recipient counter remains 11 while current state remains 10. The first envelope stays frozen at recipient revision zero.
- Added a graphical redispatch and an absent-message expectation: the resulting 20-step scenario passed with unchanged 172-operation work. New dispatch defaults reuse the existing alias/revision for the same selector; undeclared assertion aliases default to absent.
- Fractional revision text survives step reordering and blocks execution/duplication. Fractional attempt counts block export. Nonfinite coordinates remain visible across owner selection and block validation.
- Changed an expected attempt count and observed a failed saved verdict. A recipient tenant mismatch with empty assertion lists produced an unverified run showing the first message acknowledged and its business receipt denied; later stale messages remained pending.
- Opening immutable history preserved the graphical draft and hidden pending JSON. Applying JSON after a newer graphical edit prompted; cancelling preserved both. A confirmed scenario import replaced the scenario and cleared pending JSON only after canonical validation succeeded.
- Installed the original model, rejected changed content under the existing version, installed that edit as 1.0.1, and reimported the original exact 1.0.0 export. Exported/reimported the scenario and reproduced the passing result.
- Removed and graphically rebuilt the nominal notice-to-command route, then reproduced the reference verdict. Dragging the source owner changed its coordinates from (70, 100) to (124, 172), with the route following its new position.
- Imported a valid CLI-generated negative-zero lock: the browser displayed an explicit limitation and preserved the current route and coordinates. The retained draft still ran successfully. No application-origin browser warnings or errors were observed; browser-extension messages are outside this statement.

### Implemented boundary

Messages are explicit finite correctness experiments, with transport metadata assumed durable across modeled owner restarts. There is no broker, automatic retry/routing, wall clock, external message delivery, distributed transaction or generated application. Coupling owned transitions and delivery to the existing hardware/network/power simulator requires a later scheduling contract. PostgreSQL retains definitions and experiment evidence, not live business instances. Delivery/app version is 0.7.0; state remains 0.6.0, pure/data remain 0.5.0 and timed application simulation remains 0.3.0. Existing schemas/digests are unchanged. Native and Docker Compose CI run all seven acceptance suites.

The browser rejects exact locks containing negative-zero coordinates before cloning, since JavaScript JSON serialization would change their hashes. The CLI can retain those artifacts; a graphical edit requires a new version with ordinary zero coordinates. Desktop browser verification is recorded above; mobile-specific visual verification remains incomplete because viewport resizing is not exposed by the available browser API.

## v0.6 owned state, receipts and recovery — 12 November 2026

Verified against PostgreSQL 17.11 with Go 1.25.5, Node.js 24.22.1 and npm 11.9.0.

- Full Go race tests, vet and production backend build passed. The Vue TypeScript and production build passed without new dependencies. Vite reports its advisory for the approximately 531 kB uncompressed JavaScript chunk.
- Six live API suites pass 83 acceptance groups: 13 legacy, 11 continuum, 12 workflow, 12 scalar composite, 16 data/structured and 19 state groups. The state suite includes 20 independently calculated pharmacy/library reservation cases.
- Independent protocol checks distinguish accepted commits, denied receipts, pre-commit rollback, committed reply loss, identical replay, command-ID conflicts, revision conflicts, ordinary decision errors and explicit restart. Historical replies never restore their old values into current state. Same command IDs remain independent across instances.
- SHA-256 receipt fingerprints and effect identities match independently constructed references. Structured snapshots, receipts and effect payloads remain isolated from later writes and caller mutations. Volatile restart values use each instance's effective initialization, including overrides.
- Boundaries include 64 distinct component locks, 32 distinct data locks, 64 receipts, 128 intents, 4,096 operation/invocation work budgets, 64 KiB public value maps, 512 KiB machine/scenario artifacts and 2 MiB complete evidence. Failed pure evaluations consume conservative global work reservations while public counters include only completed decision traces. Amplified snapshots and mapped values reject before successful evidence is saved.
- PostgreSQL tests cover independent immutable machine versions, concurrent installs, catalog capacity, complete run snapshots and reopening persisted evidence. Repeated HTTP submissions start fresh simulations. Machine installation does not populate the separate component/data catalogs.
- Raw decoding rejects absent/null expectation counts, unsafe or fractional integers, unknown fields and trailing JSON. Mixed-case supported field names return canonical values. Both check/run endpoints apply the shared admission limit and deadline to semantic validation and execution; rejected work creates no evidence.
- The offline state checker validates raw machines and exact locks, executes both portable examples without PostgreSQL, reports failed independent expectations with complete evidence, and labels an empty expectation list unverified.

### Production browser workflow

- Ran both 18-step reference scenarios. Each passed both instance expectations with 189 primitive operations and 9 component invocations. Inspected rollback snapshots, nested pure traces, restart outcomes and replay after restart, distinguishing current volatile state from the historical receipt.
- Added a duplicate command through the scenario editor: the resulting 19-step scenario still passed with unchanged work and effect counts. Reordering a step preserved invalid local revision text; duplicating that invalid revision remained disabled. Fractional expected counts were rejected before submission.
- Changed initial availability and observed earlier evidence become stale, followed by an independently failing verdict. Removing all final expectations produced an explicitly unverified result.
- Pending JSON survived hide/reopen. Applying it after a newer graphical edit prompted before replacement; cancelling retained both drafts. Opening earlier immutable history preserved the graphical scenario name and pending JSON.
- Installed and exported a machine, rejected changed content under its existing version, installed the edit as 1.0.1, and imported the original 1.0.0 export. Exported/reimported its scenario and reproduced the passing 189-operation result through the canonical server representation.
- Authored a new integer pass-through decision with Boolean acceptance in Components, installed it, and selected its exact version in a newly created State machine. Graphically bound its result to an owned quantity and a typed effect payload. An injected lost reply followed by restart passed an independently entered quantity 7 / revision 1 / receipt 1 / effect 1 expectation. Changing the slot to volatile and the expected quantity to 0 also passed; the retained effect payload remained 7.
- Inspected the ownership diagram, read/write directions, typed controls and production layout. No application-origin browser warnings or errors were observed. Mobile-specific visual verification remains incomplete because viewport resizing is not exposed by the available browser API.

### Implemented boundary

The runner models serialized ownership and atomic commit under explicit assumptions. Effects are retained intentions with no delivery or acknowledgement. PostgreSQL stores definitions and experiment evidence, not live business instances. State execution is not yet coupled to simulated hosts, network links or power outages and does not generate or deploy applications. State/app version is 0.6.0; pure/data engines remain 0.5.0, timed application simulation remains 0.3.0, and existing schemas/digests are preserved. GitHub Actions checks native and Docker Compose execution with all six acceptance suites.

## v0.5 data contracts and structured components — 12 November 2026

Verified against PostgreSQL 17.11 with Go 1.25.5, Node.js 24.22.1 and npm 11.9.0.

- Go race tests, vet and the production backend build passed. The Vue TypeScript and production build passed without adding dependencies.
- The five live API suites cover 64 acceptance groups: 13 legacy, 11 continuum, 12 workflow, 12 scalar composite and 16 data/structured groups.
- Independent data checks cover compound-key tuple collisions, primary/unique keys, required foreign keys, reverse cardinality, join entities, cyclic relationships, closed records, directional compatibility, deterministic diagnostics and row/byte/issue limits.
- Structured checks cover all five added operations, nominal equality and selection, empty/ordered collections, invalid indexes, capacity limits, deep-copy isolation, pre-copy value budgets, trace amplification and cancellation. Legacy package digests are pinned by regression tests; schema2 cannot transport structured values through nested calls.
- Both domain wrappers match all sixteen combinations of four access conditions. Each uses eleven primitive operations and three component invocations, retaining the exact earlier scalar policy and tenant-checker dependencies.
- Portable closure checks exercise inherited record references, repeated exact data locks, conflicting locks, eight locks per definition and thirty-two distinct locks per bundle. Catalog tests cover concurrent identical/conflicting installs, atomic capacity limits, separate component/data catalogs and reopening persisted definitions.
- Valid and invalid fixture verdicts retain immutable PostgreSQL snapshots; malformed and over-budget requests do not create evidence. The offline data CLI checks strict JSON, exact locks, fixtures and directional comparisons. Both bundled complete datasets pass with three entities and six rows.
- Additional bounded composition fuzzing completed 1,119 executions without failure during runtime review.

### Production browser workflow

- Opened both data examples and recorded valid six-row fixtures. Duplicating an organization ID produced deterministic duplicate-key and missing/ambiguous foreign-key findings. Two subjects referencing the same organization violated an edited one-to-one relationship.
- Changed a row and observed earlier evidence become stale; reopened saved valid and invalid snapshots. Installing a contract succeeded, while changing an installed ID/version returned an explicit conflict. Adding a required field produced a breaking-change comparison.
- Dragged an entity, exported its exact contract and reimported it with the changed coordinates intact. Inspected all relationship labels and the corrected direction of diagram paths.
- Verified pending JSON survives hide/reopen. Applying it after newer graphical edits prompts before replacement; cancelling preserves both pending text and graphical changes.
- Evaluated the structured healthcare wrapper as both permit and tenant-mismatch denial; a missing required Boolean returned an input error. Both healthcare and school definition suites passed five cases each.
- Built a fresh collection-count component through the graphical editor, embedded the installed organization contract, wired its nominal collection input and integer output, and obtained zero for an empty collection and one for a single record. Captured the result as a test, passed that test, and installed the component. An exact typed empty-collection literal also validated and evaluated to zero.
- Checked desktop presentation and application-origin browser logs; no application-origin console warnings or errors were observed. Browser extension messages are outside this statement. Mobile-specific visual verification remains incomplete because viewport resizing is not exposed by the browser API.

### Implemented boundary

Records contain required scalar fields; collections hold ordered records of one exact nominal type. These checks do not create SQL tables, enforce live writes, authenticate users, generate applications or deploy systems. Optional/null fields, nested records, scalar arrays, state/effects and migrations remain later increments. Package schema3 adds structured pure composition; application schemas 1–3 and timed simulation engine 0.3.0 remain unchanged. The app and pure evaluator use version 0.5.0. Docker execution is checked separately by the GitHub Actions Compose job using all five acceptance suites.

## v0.4 typed recursive components — 12 November 2026

Verified against PostgreSQL 17.11 with Go 1.25.5, Node.js 24.22.1 and npm 11.9.0.

- `go test -race -count=1 ./...`, `go vet ./...`, the production Go build and Vue TypeScript/production build passed.
- All four live API suites passed: 13 legacy, 11 continuum, 12 workflow and 12 composite acceptance groups (48 total).
- Component model tests cover exact scalar representations, safe integer bounds, type/signature compatibility, nonnull collections, graph reachability, cycles, missing/tampered/extra dependency locks, immutable schema-1 digests, 128 KiB manifests, nesting depth and repeated expansion limits.
- Evaluator tests cover all eleven operations, stable topological order, independent repeated invocations, eager selection, cancellation, overflow, bounded result/test evidence and no successful partial result. Bounded composition fuzzing completed 9,715 executions in ten seconds without failure.
- Independent flat policies and all sixteen combinations of the four Boolean access conditions were compared with nested execution in both healthcare and education examples. Outputs and primitive counts agree; nested traces retain separate instance identities.
- PostgreSQL tests verify atomic installation and rollback on dependency conflicts, concurrent installs, exact closure export and immutable evaluation persistence. API checks confirm failed evaluation creates no saved success record and portable evaluation needs no catalog lookup.
- CLI checks cover legacy profile locks, portable bundles, root tests, failed/empty suites and malformed input. Both example bundles are included under `examples/composites/`.

### Reference cases

| Controlled case | Observed result |
| --- | --- |
| Matching tenant, role, scope and active subject | `permitted: true`, six primitive executions, three component invocations |
| Any one of those four conditions fails | `permitted: false`; still a successful pure evaluation |
| Missing or invalid typed input | Explicit error; no recorded evaluation |
| Both domain wrapper test suites | Five cases each pass with shared exact policy and tenant-check locks |
| Zero-node constant-output component | Zero primitive executions, one component invocation |
| Integer overflow or oversized concatenation | Explicit error, including in an unselected eager `select` input |

### Production browser workflow

- Inspected the healthcare wrapper, nested access policy and nested tenant comparison. Evaluated permit and tenant-mismatch denial; inspected six operations, three invocations and qualified trace paths. Missing input returned an error while preserving the earlier snapshot.
- Ran both domain suites: five cases passed in each. Imported a school bundle whose JSON struct fields used alternate casing; the canonical server response safely populated the editor and passed the tests. Unknown fields and invalid locks remain rejected.
- Created a string component through the graphical interface, added concatenation, bound its public input and a literal suffix, connected the public output, and obtained `Hello from LCE`. Captured the expected output as a definition test and ran it successfully.
- Switched between Design and Components without losing the draft. Installed and exported the component, rejected conflicting content under version 1.0.0, installed the edit as 1.0.1, and reimported the original export with version 1.0.0 and its bindings intact.
- Verified that input changes, definition edits and added tests mark earlier evidence as belonging to an earlier snapshot. Test verdicts are also marked stale when the definition changes.
- Unapplied advanced JSON survived hide/reopen and triggered a discard confirmation when replacing the draft. A zero-input definition with a null test-input map remained editable after adding a public input; the updated case passed. The integer editor rejected `9007199254740990.5` before numeric conversion.

Desktop browser checks use the production Vue build and real Go/PostgreSQL backend. Mobile-specific visual verification remains incomplete because the browser API does not expose viewport resizing. Docker execution is delegated to the separate GitHub Actions Compose job, which runs all four acceptance suites.

### Implemented boundary

This release verifies finite pure composition and its separate workbench. It does not add state, effects, parallel workflow execution, authentication, production authorization enforcement, nested timed deployment or application generation. Project schemas 1–3 and simulation engine 0.3.0 remain unchanged; the pure evaluator is 0.4.0. Root test verdicts are session results, while individual successful evaluations have immutable PostgreSQL history. Content digests identify exact definitions, not trusted publishers or behavior equivalence.

## v0.3 components and exclusive workflows — 12 November 2026

Verified against PostgreSQL 17.11 with Go 1.25.5, Node.js 24.22.1, npm 11.9.0 and the production Vue build.

- `go test -race -count=1 ./...`, `go vet ./...`, the Go build and Vue TypeScript/production build passed.
- All three live API suites passed: 13 legacy, 11 continuum and 12 workflow acceptance groups (36 total).
- PostgreSQL tests exercise concurrent identical/conflicting installs, version coexistence, transactional catalog capacity and reopening persisted definitions. No catalog entry can be silently overwritten through the API.
- Simulator tests include full-run schema 1/2 golden snapshots (only engine version excluded), route vectors, nested/converging workflows, retry identity, independent node resources, shared physical resources and branch-specific faults.
- The schema 3 fuzz target completed 46,212 executions in ten seconds without failure. All 30 simulator tests and three fuzz seed suites passed with race detection.
- The offline `componentcheck` command produced a digest independently checked against Python SHA-256 and rejected unknown fields, trailing JSON, null, unsupported capabilities and oversized input. This independent test is tooling evidence, not a Python runtime dependency.

### Numerical reference cases

| Controlled fixture | Result |
| --- | --- |
| Two exclusive processing paths | 27 / 49 ms latency |
| Paths converging into one store | 29 / 49 ms; one commit per request |
| Lost first response and route-stable retry | 127 / 149 ms |
| Two routers with converging intermediate paths | 41 / 47 / 61 / 67 ms |
| Mixed terminal-store deduplication policies | 20 writes, 8 duplicates, 4 deduplicated retries |
| Shared CPU contention, one then two cores | 29 ms then 18 ms p95 |

### Production browser workflow

- The bundled branching model completed 12/12 requests at 277 ms p95. Its recorded routing table showed eight edge-path requests and four cloud-path requests for weights 3:1 and seed 42.
- Editing the edge branch weight to 1 produced six requests on each branch. Routing evidence distinguishes unique requests from retry selection events and from successful completion.
- Installed and exported the bundled worker profile. Importing changed content with the same ID/version displayed a conflict; changing to version 1.0.1 installed it. A new node used its 35 ms default and rejected 41 ms outside the 30–40 ms profile interval.
- Inspected embedded profile identity, version, digest and processing/capacity/memory bounds. Removing the test node left its valid unused package lock intact.
- Removed infrastructure and ran the portable workflow: 12/12 completions, 47 ms p95, and no invented physical-resource or energy metrics. Export retained schema 3, four package locks, six nodes and the 128 MiB worker reservation.
- Reimported that JSON, enabled infrastructure again and completed 12/12 requests. Saved/reloaded projects kept their embedded versions and placements.
- Added a profile to a fresh legacy design: schema 3 was selected while preserving its original client/service/database and adding the new profile-backed node.
- Compared earlier and later saved runs: the UI reported changes in embedded profiles, application, infrastructure and placement and retained both original model hashes and results.
- Stepped recorded replay, verified the version footer and inspected automatic canvas fitting after opening a project. All six example nodes remained visible. Ordinary property changes do not reset user zoom.

No application-origin browser console errors were observed. Mobile-specific visual verification remains incomplete because the available browser API does not expose viewport resizing. Container behavior is checked by the separate GitHub Actions Compose job, which runs all three acceptance suites.

### Implemented boundary

Packages are declarative profiles of three supported kernels, not external executable plugins. Router weights choose one path per logical request; there is no parallel fan-out/join, payload-dependent business predicate, general state machine or application generation. Resource/energy predictions remain subject to the assumptions in SIMULATION.md. The hospital remains a future reference application rather than a dependency of the kernel.

## v0.2 continuum increment — 12 November 2026

Verified with PostgreSQL 17.11, Go 1.25.5, Node.js 24.22.1, npm 11.9.0, and the production Vue build on Linux amd64.

- `go test -race -count=1 ./...` passed against a real PostgreSQL database, including legacy model, engine, HTTP and storage tests.
- `go vet ./...`, the Go production build, and `npm --prefix web run build` passed.
- `scripts/acceptance.mjs` passed all 13 legacy acceptance groups; `scripts/acceptance-continuum.mjs` passed all 11 continuum groups against the built server.
- The continuum engine fuzz target completed 46,536 executions without a failing case.
- An independent acceptance review checked scheduling, outage ordering, cancelled-event horizons, memory admission, shared-link accounting, energy integration and immutable run comparisons.
- CI runs both acceptance suites in the native-build job and the Docker Compose job. Local Docker execution is unavailable; CI is the container verification path.

### Independent numerical references

These are controlled fixtures in the acceptance suite, with inputs distinct from the interactive example.

| Scenario | Result |
| --- | --- |
| Move the same application from edge to cloud | 27 ms to 117 ms latency |
| Increase shared CPU cores under contention | 302 ms to 202 ms p95 |
| Bidirectional contention on one physical link | 3999 ms p95 |
| Retry after power interruption | 87 ms completion latency |
| CPU occupancy, idle hosts and outage energy | 19000 / 3600000 Wh total |

### Browser workflow

The actual production Vue interface was exercised with the Go backend and PostgreSQL:

- Open the continuum example; inspect placements, host resources and topology.
- Run the healthy edge placement: 12/12 completions, 44 ms p95, 0.050478 Wh (rounded).
- Move service and store to the cloud host: 12/12 completions, 262 ms p95, 0.051153 Wh (rounded).
- Compare both recorded runs and verify their original placements, model hashes and metrics remain distinct.
- Add an edge power outage `[0,5000)`: 0/12 completions, 36 bounded attempts, 36 dropped transfers, and failed completion/latency requirements.
- Exceed edge memory capacity and observe the exact 4352 MiB reservation versus 4096 MiB capacity validation error.
- Edit geographic coordinates and observe the coordinate view; save, export and reimport the schema v2 model with its sites and placements intact.
- Remove infrastructure, save a legacy model, enable infrastructure again, save and reload the new deployment.
- Verify successful import clears an earlier invalid-file error. Separate curved physical-link paths make all three example links visible.

No application-origin console errors were observed. Browser automation extension logs are excluded from this statement. Desktop visual inspection passed. Mobile-specific visual QA remains incomplete: the available browser API does not expose viewport resizing, and the app correctly blocks embedding in an iframe. No security headers were relaxed for testing.

### Scope

This verifies the bounded v0.2 pipeline/resource model, not generated production applications, arbitrary plugins or clinical systems. Geographic coordinates are metadata; energy estimates are uncalibrated. See SIMULATION.md for implemented semantics and ROADMAP.md for future milestones.

## Previous PostgreSQL update

The PostgreSQL storage update was verified on 12 November 2026 using PostgreSQL 17.11, Go 1.25.5, Node.js 24.22.1, and npm 11.9.0 on Linux amd64.

## Completed checks

- `go test -race ./...` passed for model, simulation, server, and storage packages against a real PostgreSQL database. CI uses `-count=1` to prevent cached integration test results.
- `go vet ./...` passed.
- `npm --prefix web run build` passed TypeScript checks and built the Vue production assets.
- `go build -trimpath -o bin/studio ./cmd/studio` passed.
- `node scripts/acceptance.mjs` passed all 13 acceptance groups against the built Go server and a disposable PostgreSQL database.
- A server restart preserved a saved project and its full run snapshot.
- Database shutdown caused `/api/health` to return 503; restarting PostgreSQL restored HTTP 200 without restarting the Go process.
- Missing `DATABASE_URL` caused startup to fail with an explicit configuration error.
- Storage tests verified concurrent schema initialization and writes, Unicode and escaped-control-character JSON roundtrips, duplicate run rejection, chronological ordering across time-zone offsets, and the 50-summary limit without deleting older snapshots.
- The production server returned the built Vue index at `/` while API endpoints retained JSON responses.
- Engine fuzz testing completed 61,143 executions without a failing case during the initial review.

## Numerical reference cases

| Scenario | Observed result |
| --- | --- |
| Default lost-response experiment, deduplication on | 12 completions, 24 attempts, 12 writes, 12 deduplications, p95 160 ms; 3/3 requirements pass |
| Same experiment, deduplication off | 24 writes, including 12 duplicates; no-duplicate requirement fails |
| Same experiment, retries disabled | No client completions; completion and latency requirements fail |
| One request, no response loss | 60 ms latency: 15 + 5 ms processing and 40 ms round-trip link delay |
| Three closely spaced requests, capacity 1 | p95 298 ms |
| Same queue experiment, capacity 2 | p95 198 ms |

## Browser workflow (initial Vue release)

Checked the actual Vue interface connected to the Go backend: initial model rendering, validation, successful simulation, deduplication toggle and failed result, requirement threshold edits, save, independent project creation, component addition/removal, disconnected-node errors, recorded trace stepping and node highlighting, JSON export, and import of a structurally valid incomplete draft.

A draft import issue discovered during this review was fixed by adding draft-only validation to the API. Regular simulation validation remains strict. Results from earlier model snapshots are labelled when the current design changes.

## Limits of this verification

The storage update did not change the Vue interface; its browser checks above were recorded for the initial release. Browser checks used a desktop viewport; mobile-specific visual QA is not yet recorded. Docker is unavailable in the local workspace, so the GitHub Actions workflow includes a separate job that builds the image and runs the complete API acceptance suite against the Compose stack. The release remains a local single-user prototype with the linear-pipeline semantics documented in SIMULATION.md. Existing SQLite databases and their history are not automatically migrated.
