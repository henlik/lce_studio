# Design levels and composition flow

## The distinction to preserve

LCE has two different coordinates: **what boundary is being designed** and **which view of that boundary is open**. Data, behavior, state, collaboration, deployment and evidence describe different aspects. They are not rungs on a hierarchy.

A useful design pyramid is:

| Level | Responsibility | Example |
| --- | --- | --- |
| Primitive | An operation whose semantics are directly defined by the engine | Equality, integer addition, record field access |
| Component | A reusable contract and its internal implementation; may contain other components | Access decision, reservation owner |
| Application | An independently runnable application with an operational boundary | Pharmacy management |
| System | Applications coordinated to achieve a larger purpose | Hospital information system |
| System of systems | Independently governed systems collaborating through agreements and interfaces | National exchange involving healthcare, education and agriculture |

These are responsibility levels, not five compulsory nesting depths. A reusable component can contain several layers of components. A system may reference an existing shared service without containing or duplicating it. An entire system can eventually be exposed as a reusable unit at a larger boundary while preserving its ownership and operational independence.

A **primitive made from primitives** is a *composite operation* or *composite component*. Calling it a new engine primitive would hide the distinction between composition and extending the kernel. A **component of components** remains a component at a deeper nesting level. Display kind, containment depth and execution capabilities separately.

An authorization capability is a component, not an engine primitive. Authentication establishes identity; authorization evaluates whether a subject may act on a resource in a context. Profiles, roles, permissions and scopes are authored domain concepts or policy data. Their presence in a diagram alone does not establish a working identity or security mechanism.

## Top-down design

1. Declare the target boundary and purpose: for example, a hospital ecosystem or reusable reservation component.
2. Define the public contract, ownership, assumptions and independent acceptance criteria.
3. Decompose responsibilities into smaller units. Reuse compatible definitions and identify the parts still needing design.
4. Refine each part until it is expressible through supported primitives or explicit external adapters.
5. Verify the parts, assemble exact versions, and verify the original larger contract.

Unimplemented parts are visibly marked as placeholders in the component workspace. A placeholder helps planning but blocks preparation and execution. There is no automatic inference of an implementation from its name.

## Bottom-up design

1. Select primitives, types or existing tested components.
2. Compose a useful behavior and define its public interface.
3. Test it against independent expectations and publish an exact reusable version.
4. Instantiate it inside a larger boundary and bind its ports explicitly.
5. Repeat, adding state ownership, message contracts and operational boundaries where required.

The two flows meet at the same contract. A team can plan the larger system top-down while implementing and testing its parts bottom-up. Neither direction requires hiding the reusable catalog.

## Shared component workspace

**Engineering → Components → Interface & behavior** opens one graphical component
document organized around **Design**, **Implement** and **Verify**. Each task
shows one canvas or editor for the selected component. The
existing aspect editors remain available for independent inspection exercises;
their standalone drafts are not overwritten by edits inside a component.

The workspace home, **Your work**, lists the components in this document and
supports search by name, purpose or ID. **Home** in the editor returns to this
list; **Continue working** restores the current component and task. **New
component** stays visible in the workspace header and adds a component without
clearing existing work. A new workspace starts at Home; returning or reloading
preserves the last Home/editor screen. Older drafts retain their editor context.
The list contains this account's current browser workspace, rather than
published catalog releases or separate project files.

Each Home card offers **Lock/Unlock** and **Delete**. A lock protects that
component and its owned parts, including shared definitions used elsewhere.
Protected parts identify the component that must be unlocked before editing.
Locked components can still be opened, inspected, exported and reused by an
unlocked design. Lock state is retained in workspace exports and recovery copies.

Delete is available after unlocking and removing references from other
components. Confirmation removes only the chosen definition; its reusable parts
remain. Deleting the main design lets you choose its replacement. A complete
pre-delete recovery checkpoint retains the model and unapplied editor buffers;
**Document → Recover earlier draft** restores that whole earlier workspace.
Opening another workspace or restoring a checkpoint uses that snapshot's lock
state. Viewer accounts can inspect work but cannot lock, unlock or delete it.

**This design** follows the design opened in the editor. Opening a different
component from Home or **Reusable components** shows its own hierarchy; drilling
into an owned part keeps that design's parent and sibling occurrences available.
Names, added/removed parts and the active occurrence update with the current
design, including after reload. **Reusable components** remains the complete
workspace library. This navigation does not change the document's declared root.

| Task | Purpose and tools |
| --- | --- |
| Design | **Process flow** plans responsibility calls, conditions, waits and handoffs; **Value connections** wires typed public and owned-part values |
| Implement | Choose calculations, owned data, state, messages or an executable workflow; only authored capabilities appear as tools, with **Add capability** for others |
| Verify | **Overview** groups checks and available experiments; **Process walkthrough** reviews explicit design choices; **Component contract** holds independent hierarchy expectations; model experiments keep their own scenarios |

The empty workspace offers **Plan responsibilities** and **Build reusable part**.
Both open a dialog for name, purpose and starting task. **Component properties**
contains the purpose, public inputs/outcomes and advanced definition identity.
The suggested next action and Working sequence guide support both directions;
they do not lock navigation into a wizard. The outline switches between
**This design** and **Reusable components**.

The document contains a reusable definition library and identifies its root.
Each definition owns its public ports, aspect bodies, child instances and typed
connections. A child references a definition in that library, or retains an
explicit placeholder boundary until one is selected. Referencing one definition
twice creates two instances, not two copies of its implementation. Editing that
definition affects both occurrences. An instance identifier is retained when a
placeholder is fulfilled.

Definitions may also own an authored **control flow**: start/end steps, calls to
child occurrences, decisions, waits, and directed sequence/branch/repeat/interrupt
edges. **Design → Process flow** is the process-authoring view; **Design → Value
connections** contains ownership and typed value connections. Both are saved in the same
document. The Reception example includes flows at the root and within each
composed responsibility.
**Verify → Process walkthrough** highlights explicit reader choices and waits; it does
not execute child effects or evaluate conditions. A reachable control flow blocks
the pure hierarchy adapter until an execution implementation supports its
semantics. Independent leaf engines remain available.

Author **Design → Process flow** inside the canvas, following the Data editor's palette
and contained settings pattern. Choose a step type and place or drop it, drag
steps to arrange them, and connect output/input handles to draw routes. Selecting
a step or arrow opens its settings inside the canvas. Placing a **Responsibility**
creates its owned placeholder in the same action. Its panel offers **Calculate**,
**Remember state**, **Coordinate tasks**, **Route messages**, **Define data** or
**Decompose**; the selected action opens the corresponding child implementation.
**+ Successor** adds and connects a next step. **Reuse component** adds a new
owned occurrence from a library definition, or another call to an existing
owned responsibility. These are distinct identities. Use the breadcrumbs or
**Return to parent** to return to the containing occurrence.

Condition and handoff labels stay attached to their connector while steps move.
When a label needs space beside the route, a thin dashed guide marks its exact
attachment point. Hovering a label highlights its route; selecting it opens that
arrow's settings. Labels render above connector strokes so other routes cannot
draw over their text.

In **Value connections**, select or drag producer/receiver handles to connect
typed values, or use **Connect values** in the contained inspector. **Component
boundary** exposes public bindings; selecting a child exposes its declared ports,
reuse and implementation choices. Drag card headers to arrange public boundaries,
owned components and model slots. Select a wire to move its bend handles; its ends
stay attached to their ports. Automatic routes avoid cards, and hovering a wire
highlights only its actual endpoints. **Reset wire route** restores automatic
routing for the selected wire; **Arrange automatically** resets the whole value
layout.

Scalar wires and their ports share the producer's colour; connected scalar pins
are filled. A black pin identifies an exact record or collection identity. This
declares the type, while an input still needs a value source: its tooltip reports
whether one is connected. Red dashed wires indicate an existing connection that
needs attention, including a port whose type has changed.

Each definition saves its process layout under `editor.flowPositions` and its
value layout under `editor.connectionPositions` and `editor.connectionRoutes`.
These coordinates do not affect semantic hashes, readiness results or existing
model evidence. They travel in workspace/recovery exports and autosave with the
draft. Locked components and Viewer accounts can inspect these layouts.

Selection, viewport, task context and valid walkthrough progress are also
recovered per definition. A changed process plan invalidates its previous
walkthrough path. Field changes commit when the edited control changes; pending
Advanced JSON still requires explicit application.

When a component owns several models of the same kind, **Owned model** selects
the exact slot. Experiment links, pending-source review and validation targets
open that slot. Its selection and editor buffers survive navigation and reload.
Verification reviews pending source in the selected component and its reachable
parts; the Document menu retains the complete workspace's pending-source list.

**Implement → Workflow implementation** contains the executable workflow editor,
with its own tasks and provider bindings; **Verify** opens its scenarios and
evidence. The process plan stays in Design. Creating a plan does not create or
convert an executable workflow implementation.

The aspect editors write through to this document. Model export and import
capture the complete hierarchy, aspect closures and authored scenarios together.
Browser recovery also retains editor buffers and experiment inputs. **Document**
contains Open, Import, examples, workspace export and recovery actions. Apply
pending JSON before exporting a model, or use **Document → Export recovery copy** to retain
those unapplied buffers. These drafts
are account-scoped browser documents; they are not installed shared hierarchy
releases. Existing immutable artifact catalogs continue to use their established
installation and versioning rules.

Validation distinguishes three obligations:

- **Draft validity:** the document has a coherent, bounded structure. Declared
  but unresolved placeholders and unbound interfaces are allowed while designing.
- **Publication readiness:** references, typed contracts and aspect closures are
  complete. This is a validation result, not a publication action.
- **Execution readiness:** the selected definition and all reached descendants
  can be lowered to a supported executable bundle. Unresolved or unsupported
  combinations block execution, with diagnostics attached to their paths.

Supported pure hierarchies lower to the existing recursive component engine.
Each invocation retains its instance path. Independent test expectations belong
to the definition being tested; testing a parent does not run every child's test
suite. Data, state, message and workflow aspects can be authored and checked in
context, and their own engines remain available in their editors. Joint
hierarchical state/message/workflow execution still requires explicit ownership
and provider bindings; attaching those aspects alone does not supply such
semantics. The existing flat System architecture execution remains available.

The configuration language is a subsequent integration stage. Its current
experimental source workspace and immutable definition manifests are retained;
they do not yet round-trip this new graphical document.

### Try both design directions

For top-down design:

1. Choose **Plan responsibilities**, record the purpose and create the component.
   Open **Component properties** to declare its public inputs and outcomes.
2. Place responsibility steps in **Design → Process flow**. Each already owns a
   placeholder. Select one and choose its implementation task, or use **Reuse
   component** to add a compatible existing definition.
3. Use **Decompose** when a part needs smaller responsibilities. Use **Value
   connections → Add owned component** when composing a typed value hierarchy
   without a process plan. Declare occurrence boundaries in the contained inspector.
4. Choose **Check design**. **Verify → Overview** groups incomplete obligations
   by responsibility; **Fix here** opens the relevant node, port or editor field.
   **Process walkthrough** reviews paths without executing them.

For bottom-up reuse:

1. Choose **Build reusable part**, then **Calculate values**, **Remember
   information**, **Define data**, **Exchange messages** or **Coordinate tasks**.
   A pure calculation can start without creating a process plan.
2. Build and check the chosen implementation in **Implement**. From **Component
   properties**, **Use calculation interface** exposes validated calculation ports.
3. Open **Verify** for model scenarios or **Component contract** for independent
   hierarchy expectations. Run each supported level explicitly. A parent's test
   does not substitute for its children's tests.
4. Add the definition to another component through the reusable library or
   **Reuse component**. Exact boundary checks preserve occurrence identity and
   reject incompatible nominal types. **Value connections** binds its public values.
5. Add optional capabilities only when needed. **Attach owned data** embeds the
   component's prepared exact data contracts into calculations, State or Workflow
   without a catalog installation. Existing references and expectations remain
   explicit. **Component properties → Identity, reuse & advanced actions → Extract
   calculation as reusable part** can extract a local calculation into a child.

The local definition library contains one editable version per definition ID.
Immutable shared hierarchy releases and multi-version distribution remain a
separate publication step.

## Broader hierarchy direction

The eventual creation flow should ask **what are you designing?**, then start with an empty artifact of that kind. It should keep these visible:

- Artifact kind and supported capabilities: design, evaluate, simulate, generate or deploy only when implemented.
- Current containment path, such as `National exchange / Health ecosystem / Pharmacy / Reservation`.
- Public interface of the current boundary and a separate view of its internals.
- Definition versus instance, exact version references, and references to independently owned external services.
- Top-down placeholders versus implemented parts, with unresolved obligations visible before verification.
- A catalog available at every level, filtered by compatibility rather than an artificial rule that only adjacent levels may connect.

The component workspace now supplies reusable component definitions and child
instances. The broader path above remains a target for applications and
independently governed systems. Shared published hierarchy releases, project
memberships, application/system contracts and external-service ownership still
need explicit models. Project membership must not imply shared ownership or copy
a shared service into every parent.

## Earlier standalone editor behavior

- The design-context strip states the actual artifact or view currently open and provides both design-flow explanations.
- New application projects, pure components, data contracts, state machines and message models start empty. Examples are loaded explicitly. Required metadata and ordinary experiment settings remain; no sample design is injected.
- The main navigation and design/deployment side panels can be collapsed. Diagrams have expand/restore controls, and Escape restores the normal view. These presentation choices do not modify artifacts or execution semantics.
- Existing component, data, state and message catalogs remain shared and available. Those workbench drafts are currently separate from an application project; creating a project does not silently delete an unrelated draft or catalog entry. Use the corresponding New action for a new definition.

Nested pure components are executable within the existing depth and work bounds. State machines use pure command decisions. Message models connect state owners through explicit typed delivery. The older timed application/deployment model remains a separate model. Reusable generated application/system packages, a common project tree and navigation through recursively nested systems are not yet implemented.

## Workflow composition in v0.8

Workflows add a concrete reusable root contract that contains typed task nodes and exact references to pure decisions and owned-state components. Its execution follows declared control flow, pauses for explicit responses, and accepts declared interrupt signals. The workbench exposes the workflow, referenced decisions, their nested definitions and primitive operations for inspection. Exported dependencies can be reused separately; the whole workflow can be instantiated with different inputs and scenarios.

This is a workflow-local composition boundary. It does not create a common parent/child project registry, imply nested workflow calls, execute external medical services or generate applications. The [reception replication guide](HOSPITAL_RECEPTION_REPLICATION.md) distinguishes the working reference from those future capabilities.

The shared component document extends these identities into a common authoring
hierarchy. Further execution integration precedes coupling that hierarchy to
hardware, networks and power simulation. See
[COMPOSITION_ARCHITECTURE.md](COMPOSITION_ARCHITECTURE.md) for the broader
architecture and the individual execution contracts for current limits.
