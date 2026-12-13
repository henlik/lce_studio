# Scheduling project: component construction lessons

These are the component-by-component construction lessons for [building the project yourself](SCHEDULING_PROJECT_BUILD_IT_YOURSELF.md). Read the learning guide first. These tables describe the current ordinary portable models, including validation, arithmetic adapters, retained-job execution and the State owner. They are not instructions to run a separate scheduler program.

The snapshot contains **101 distinct pure components, 1,251 behavior nodes, four Data contracts, 29 native definition tests and one State owner**. The six public calculation roots reuse smaller definitions. You can learn one responsibility at a time; you do not need to draw 101 empty cards at the start.

## Open the editor once, then follow one component lesson at a time

1. In the main sidebar, open **Engineering → Simulation → Project experiments**.
2. Click **Plan & models**, then select **Validate task records and options**.
3. Click **Open native editor**. This opens the full Calculation editor.
4. Each component lesson below begins with **File → New definition**, so you
   build its graph from blank. Export an existing draft before replacing it.
5. First install the four Data contracts using the learning guide's
   [one-time contract setup](SCHEDULING_PROJECT_BUILD_IT_YOURSELF.md#51-establish-the-contracts).
   A component's **Embed data contract** steps are done when creating that
   particular calculation; you do not reinstall the contracts each time.
6. Choose a C-number in the dependency index. Complete its six steps, publish
   it, and then add **your published child** in the next component lesson.

Every component uses a personal ID such as
`practice.sdl.scheduling.project.gcd-step` and a display name beginning
`My C009`. Those are deliberately different from the reference IDs in the
index. Different layout or metadata also changes a digest. Your goal is correct
behavior and explicit provenance, not reproducing the reference digest.

### Read a node row as an instruction

- Search the stated **palette name**, click **Add**, select the new card, then
  enter its exact **Local node ID** from the first column. That field is editable.
- Use the right inspector's named **source** dropdowns. **Input · item** means
  the public input named item. **offset.result** means that named node output.
- A source saying **Typed literal; integer 0** means choose **Typed literal**,
  select **Literal type → integer** if that selector appears, and enter0 in its
  value field. Fixed-type inputs omit the Literal type selector.
- For Boolean literals select true or false. For string literals enter the
  text without JSON quotation marks; **empty text** means a supplied empty
  string, not an omitted field.
- For **Record field**, bind value first, then choose **Field to extract**.
  For **Make record**, choose **Constructed record type** first, then bind all
  its fields. Required fields are not optional just because a value is0.
- Every call row says which **My Cxxx** child to add, and exactly which
  **Execution mode**, **Maximum iterations** and **Iteration evidence** to set.
  Choose **Inherit execution profile** when the row needs normal/full evidence;
  the dropdown does not have a separate Full trace choice.

**Select is eager.** Preserve the guarded divisors and safe collection logic.
A branch that is not selected can still have been computed. A completed
calculation, an applicable mathematical certificate and an exhausted resource
allowance are different outcomes.

### Enter a linked structured literal or test value

A link such as [L001](#literal-l001) is a field-by-field value specification,
not text to paste into a formula box.

1. For a node binding choose **Typed literal**. If asked for Literal type,
   choose the exact record or record collection using the P/A/T/R aliases.
2. For a record, fill every displayed scalar field from the linked block.
3. For a collection, click **Add record to ...** once for each listed record,
   then fill every field in row order. For `collection<P.Job>[]`, choose that
   exact collection type and leave **0 ordered records**; do not add a row.
4. In a definition test, its input/output port already determines the exact
   type. Fill **Test input NAME** or **Expected NAME** using the same procedure.
5. If a value reports a stale Boolean or a different exact record identity,
   explicitly reselect its correct type/value. A visible type label alone
   does not repair a previously stored value.

After validation you should see **Valid typed composition**. That is a
structural check. For components with supplied definition cases, the lesson
also requires those cases to pass. A helper with zero cases remains
**Unverified** until it has independent or calling-root test evidence.

Reference metadata: schema3, composite calculations. The lessons choose your
own author/name/namespace and preserve the reference's execution profile and
exact Data locks. Leave other new-definition defaults unchanged. Edited
installed content needs a new Exact version and updated parent pins.

## Public roots and learning responsibilities

| Public root | Role | Packages in its closure | Blueprint |
| --- | --- | --- | --- |
| `sdl.scheduling.project.validate` | Validate scheduling project request | 8 | [C008](#component-c008) |
| `sdl.scheduling.project.partition` | Validate and partition project tasks | 26 | [C026](#component-c026) |
| `sdl.scheduling.project.analyse-core` | Analyse and plan one project core | 43 | [C057](#component-c057) |
| `sdl.scheduling.project.finalize` | Finalize project preparation | 7 | [C064](#component-c064) |
| `sdl.scheduling.project.initialize` | initialize | 21 | [C085](#component-c085) |
| `sdl.scheduling.project.tick` | tick | 36 | [C101](#component-c101) |


The native State machine calls the two execution roots; the experiment calls the four preparation roots. Dependencies shared between roots are documented once. Work in separate saved component workspaces when needed: the editable document limit is 32 local definitions, an exported bundle may contain up to 50 packages, and this owner references 37 distinct execution packages across its two handlers. The whole 101-component reference is not one 101-definition editable document.

## Exact Data identities

Aliases below shorten port tables. Each alias denotes the complete `(contract ID, version, digest, record name)` identity. `P.Task` and `T.PeriodicTask` are different types; the analytical adapter constructs the latter explicitly. Field **order** in these schema tables follows the source contract.

| Alias | Contract ID | Version | Digest |
| --- | --- | --- | --- |
| `P` | `sdl.scheduling.project` | `1.0.0` | `0a2a144d1f34eefa6885530d50c3131095be176dfd1046efc1b8c723c02e96ed` |
| `A` | `sdl.scheduling.project.preparation` | `1.0.0` | `26bf5342c57c675a8a84cce0bc3d1c1b5175a9c10bc41914eedf0557a4b4af0a` |
| `T` | `sdl.scheduling.tasks` | `1.0.0` | `cde84a938e1f85a777769e303d6705e8c9eef50f9b9b145cedd45ac056db1abd` |
| `R` | `sdl.scheduling.analysis` | `1.0.0` | `60e7bbe1aca4d20fecb2f7597452697ed9d1a8214f029fbae71dca541811c79a` |


### Data P: Scheduling project contracts

Portable periodic task, independently retained job, partition, proof plan and run-result values. Capacities belong to components, not to these nominal record identities.

Metadata: schema 1; author `SDL Studio contributors`; license `MIT`.

| Record | Scalar fields in declaration order |
| --- | --- |
| `P.Task` | `taskId:string`; `order:integer`; `offset:integer`; `wcet:integer`; `deadline:integer`; `period:integer`; `rank:integer`; `coreId:integer` |
| `P.Job` | `taskId:string`; `taskOrder:integer`; `jobNumber:integer`; `coreId:integer`; `releaseTime:integer`; `absoluteDeadline:integer`; `remainingTime:integer`; `period:integer`; `relativeDeadline:integer` |
| `P.Core` | `coreId:integer`; `loadUnits:integer` |
| `P.Request` | `algorithm:string`; `coreCount:integer`; `heuristic:string`; `sortOrder:string` |
| `P.Interval` | `supported:boolean`; `complete:boolean`; `requiresSimulation:boolean`; `coreId:integer`; `start:integer`; `end:integer`; `origin:integer`; `method:string`; `reason:string` |
| `P.RunStatus` | `initialized:boolean`; `stopped:boolean`; `deadlineMiss:boolean`; `status:string`; `exitCode:integer`; `simulationUsed:boolean`; `firstMissTime:integer`; `missCoreId:integer`; `missTaskId:string`; `missJobNumber:integer`; `message:string` |
| `P.Analysis` | `coreId:integer`; `status:string`; `complete:boolean`; `taskOrder:integer`; `responseTime:integer`; `iterations:integer`; `reason:string` |
| `P.PreparationResult` | `status:string`; `exitCode:integer`; `complete:boolean`; `simulationRequired:boolean`; `reason:string` |


| Entity | Record | Primary key | Additional unique keys | Position |
| --- | --- | --- | --- | --- |
| `Tasks` | `P.Task` | `taskId` | `order` | `0, 0` |
| `Jobs` | `P.Job` | `taskId, jobNumber` | None | `0, 0` |
| `Cores` | `P.Core` | `coreId` | None | `0, 0` |
| `Intervals` | `P.Interval` | `coreId` | None | `0, 0` |


Relationships: none.

### Data A: Scheduling project preparation accumulators



Metadata: schema 1; author `SDL Studio contributors`; license `MIT`.

| Record | Scalar fields in declaration order |
| --- | --- |
| `A.DuplicateCounts` | `ids:integer`; `orders:integer` |
| `A.Validation` | `valid:boolean`; `bounded:boolean` |
| `A.GcdPair` | `a:integer`; `b:integer` |
| `A.LcmState` | `h:integer`; `complete:boolean` |
| `A.CoreChoice` | `found:boolean`; `coreId:integer`; `loadUnits:integer` |
| `A.CoreAudit` | `count:integer`; `implicit:boolean`; `constrained:boolean`; `sameOffset:boolean`; `firstOffset:integer`; `maxOffset:integer`; `maxDeadline:integer`; `totalWcet:integer`; `impossible:boolean` |
| `A.PreparationSummary` | `anyNegative:boolean`; `anyUnsupported:boolean`; `allProofs:boolean`; `allIntervals:boolean`; `requiresSimulation:boolean`; `count:integer`; `valid:boolean` |


Entities: none.

Relationships: none.

### Data T: Periodic scheduling task collections

Task inputs shared by collection-based scheduling models. Execution and analytical components declare their checked capacity and timing assumptions separately.

Metadata: schema 1; author `SDL Studio contributors`; license `MIT`.

| Record | Scalar fields in declaration order |
| --- | --- |
| `T.PeriodicTask` | `taskId:string`; `offset:integer`; `wcet:integer`; `deadline:integer`; `period:integer` |


| Entity | Record | Primary key | Additional unique keys | Position |
| --- | --- | --- | --- | --- |
| `Tasks` | `T.PeriodicTask` | `taskId` | None | `0, 0` |


Relationships: none.

### Data R: Task collection analytical results

Scalar fold accumulators and per-task fixed-priority response bounds. A response after a deadline crossing or an incomplete recurrence is not advertised as an exact response time.

Metadata: schema 1; author `SDL Studio contributors`; license `MIT`.

| Record | Scalar fields in declaration order |
| --- | --- |
| `R.InterferenceSum` | `sum:integer`; `index:integer` |
| `R.ResponseResult` | `taskId:string`; `order:integer`; `wcet:integer`; `deadline:integer`; `period:integer`; `priority:integer`; `responseTime:integer`; `iterations:integer`; `status:string`; `analysisComplete:boolean` |
| `R.ResponseAggregate` | `anyMiss:boolean`; `allComplete:boolean` |


| Entity | Record | Primary key | Additional unique keys | Position |
| --- | --- | --- | --- | --- |
| `ResponseResults` | `R.ResponseResult` | `taskId` | None | `0, 0` |


Relationships: none.

Task IDs and row orders must be unique, and Jobs use the composite identity `(taskId, jobNumber)`. The primary Data contract defines record shape and fixture keys; the calculation components also enforce semantic ranges, assignment consistency, release arithmetic and operational bounds. In particular, the duplicate-ID check must run for actual input collections, not only for a separate Data fixture.

## Dependency index and reference pins

| Code | Component ID / version | Reference digest | Purpose | Public roots using it |
| --- | --- | --- | --- | --- |
| [C001](#component-c001) | `sdl.scheduling.project.task-parameters @ 1.0.0` | `35691d522a5736df90874c4952dc6a2eb06b6a4035fc9c1d9137fce485bc527d` | Check project task parameters | validate, partition, analyse-core |
| [C002](#component-c002) | `sdl.scheduling.project.count-identities @ 1.0.0` | `a6c3ad768a653884b00c9626c9f131f02450cf4801e80afbea794d5cb63e3816` | Count task identities and row numbers | validate, partition, analyse-core |
| [C003](#component-c003) | `sdl.scheduling.project.validate-step @ 1.0.0` | `13e415940d26139fe802f8965aff56b3bc086ec66688983625b612519be9ffe4` | Validate one project task | validate, partition, analyse-core |
| [C004](#component-c004) | `sdl.scheduling.project.request-options @ 1.0.0` | `3f067b8471035b5c098b7853fe5b215c8c6d5582c3559b5b1abf0eecb18c3658` | Validate project options | validate, partition, analyse-core |
| [C005](#component-c005) | `sdl.scheduling.project.total-wcet-step @ 1.0.0` | `2909b151291d4cc7d2340a7b93778c63707ed9d1f5cf5d943337fdb6b23e9014` | Sum validated task work | validate, partition, analyse-core |
| [C006](#component-c006) | `sdl.scheduling.project.stage-result @ 1.0.0` | `ab87d834388efe0de4a0e00eb9f1ec070ea8c56fe045290b77b024a397265c85` | Describe preparation progress | validate, partition, analyse-core |
| [C007](#component-c007) | `sdl.scheduling.project.validation-result @ 1.0.0` | `56de0b0b5359d7992877701af660fe83447a03a014d0e58699113fdb883295a8` | Certify zero work before partitioning | validate, partition, analyse-core |
| [C008](#component-c008) | `sdl.scheduling.project.validate @ 1.0.0` | `95f9d96fe651c10ac84ae72482a055f5773cbad45e6dddf01677582e6c42243d` | Validate scheduling project request | validate, partition, analyse-core |
| [C009](#component-c009) | `sdl.scheduling.project.gcd-step @ 1.0.0` | `b4814d100b0b683a786e24dbc983efed1357658dc4370ed9bf43800ae44db2a2` | Euclidean GCD step | partition, analyse-core |
| [C010](#component-c010) | `sdl.scheduling.project.lcm-step @ 1.0.0` | `f2f45f00586e377d5c04dd5d13cd309a45426769f893b2af7ae37b2fe621400e` | Checked hyperperiod fold step | partition, analyse-core |
| [C011](#component-c011) | `sdl.scheduling.project.utilization-before @ 1.0.0` | `48a19904adc8a769993b323621ea0c0bfaf883e077d8ce4bbf2f6dc6e8265b35` | Exact stable utilization comparator | partition |
| [C012](#component-c012) | `sdl.scheduling.project.rank-count-step @ 1.0.0` | `6696ac913b8c5c32d88b2d033a04e1363fddfa5e3fd7ef21f9ad694936b47d85` | Count preceding utilization ranks | partition |
| [C013](#component-c013) | `sdl.scheduling.project.rank-tasks-step @ 1.0.0` | `31becee59a562a2dcdb9eb1b17ee575c5d055dc975d7a8213a40e0dcdd5128b4` | Assign a task utilization rank | partition |
| [C014](#component-c014) | `sdl.scheduling.project.effective-core-count @ 1.0.0` | `dc13ada624edaeea5fc252d63c628ebc984ec857fe158889aa6b80f2f9d74d8f` | Omit provably unused empty cores | partition |
| [C015](#component-c015) | `sdl.scheduling.project.core-sequence-step @ 1.0.0` | `25451632c2cd4f9f81d308cc60c3484fff6eb21c0362bc174df14c707992f9ad` | Create one core descriptor | partition |
| [C016](#component-c016) | `sdl.scheduling.project.find-task-by-rank @ 1.0.0` | `f345c689f474b4d110952e53eaaf27add7135f004334a3e7e1d4c19ddb7940b8` | Find task by rank | partition, analyse-core |
| [C017](#component-c017) | `sdl.scheduling.project.nf-cursor-step @ 1.0.0` | `ad690c8135ff8351579b92daa1d9b69da60ec29c87ebe0aa4d521bbb52cd6310` | Derive Next Fit cursor | partition |
| [C018](#component-c018) | `sdl.scheduling.project.core-load-step @ 1.0.0` | `366710925f32bcf85f30ac5b518baa95bf9615dfe25661b1b0462f28ff300c10` | Sum exact assigned core load | partition, analyse-core |
| [C019](#component-c019) | `sdl.scheduling.project.core-preference @ 1.0.0` | `2afedad8c225a4959a576dcc86019c43808f2ca1cb33ea1db754468b500800ab` | Apply partitioning heuristic | partition |
| [C020](#component-c020) | `sdl.scheduling.project.choose-core-step @ 1.0.0` | `1d12ba78e046ecf48cf4adf66f5f119ae12ee4c8d538e8f91883aa4fe900f453` | Choose a feasible destination core | partition |
| [C021](#component-c021) | `sdl.scheduling.project.place-task-step @ 1.0.0` | `ddc0aec509406312fc48461795bf93776154ac2da363755a4110f202c98d0115` | Place the next utilization-ranked task | partition |
| [C022](#component-c022) | `sdl.scheduling.project.find-task-by-order @ 1.0.0` | `8bc022484e26fe91aa8e61a3f20855356e7a009566fd31e19dd9b4554ca4501b` | Find task by order | partition |
| [C023](#component-c023) | `sdl.scheduling.project.restore-row-order-step @ 1.0.0` | `3e5144d8dc986828929785e75dec3eb032484a5ecf3436474b4a5a86b78372ec` | Restore original row ordering | partition |
| [C024](#component-c024) | `sdl.scheduling.project.final-core-load-step @ 1.0.0` | `cbf77c71153ca69d86466145852f2157243ae2f0597b9aa5dabb208a8d1d4816` | Record final physical core loads | partition |
| [C025](#component-c025) | `sdl.scheduling.project.unassigned-task-step @ 1.0.0` | `373d479190527aaf3296f2946f63635045c273c03287bb5f9e135107183c6e57` | Detect a failed placement | partition |
| [C026](#component-c026) | `sdl.scheduling.project.partition @ 1.0.0` | `24dfb73228cbd2681cdad2fd1490c8f2ec081b12df507a196269844d3b5f1394` | Validate and partition project tasks | partition |
| [C027](#component-c027) | `sdl.scheduling.project.assigned-validity-step @ 1.0.0` | `a2585bbf03eb3b5dc5f5d228aa7f16907c2ab8ceeda3f19e15e9b7e48d5d4417` | Check assigned task and denominator | analyse-core |
| [C028](#component-c028) | `sdl.scheduling.project.append-task-step @ 1.0.0` | `0fe5d770485c04e99667d475e498f8b8cd6c3a4cc06f46a10a777743ba79f662` | Append one exact project task | analyse-core |
| [C029](#component-c029) | `sdl.scheduling.project.core-tasks-step @ 1.0.0` | `ddd3deb845adba8f8edf462134fa3cf1b57e53383719abab0b4d7a901390d45d` | Select tasks assigned to one core | analyse-core |
| [C030](#component-c030) | `sdl.scheduling.project.core-audit-class-step @ 1.0.0` | `6025fa38e86a4a481eeb5830019fff6086421aec58b1a35a69e0c4e4c254a710` | Classify a core task subset | analyse-core |
| [C031](#component-c031) | `sdl.scheduling.project.core-audit-totals-step @ 1.0.0` | `ac7b5b1cc93f95a679f33619c743857be92cefc5ab578611bda842de6f00d5f8` | Accumulate core timing bounds | analyse-core |
| [C032](#component-c032) | `sdl.scheduling.project.core-audit-step @ 1.0.0` | `7d607bac4da2c6b266b4e3dae7ce2c22ecab4c0afcd9f1687129f0b4ad05cd49` | Audit one assigned task | analyse-core |
| [C033](#component-c033) | `sdl.scheduling.project.core-facts @ 1.0.0` | `a7717d7b32a72dcb5d8653f1269d6e964cfacb546adf69a171d0f342c107838a` | Validate and classify one assigned core | analyse-core |
| [C034](#component-c034) | `sdl.scheduling.project.append-analysis-task-step @ 1.0.0` | `d56af032b864866fdebcee440a20d6f2ba05315ee6af73dacc4c9c4b4459845f` | Append converted analytical task | analyse-core |
| [C035](#component-c035) | `sdl.scheduling.project.convert-analysis-task-step @ 1.0.0` | `ff0f68d81816c5d1b7676227f68bd6357dfc0033046beab9b34be63741c65f8e` | Convert positive-WCET analytical envelope | analyse-core |
| [C036](#component-c036) | `sdl.analysis.periodic-task-scope @ 1.0.0` | `e6f4d4a134fed74f0938b0eb783ef627122e21989d1fd7be96acb2b64189ae30` | Constrained periodic task scope | analyse-core |
| [C037](#component-c037) | `sdl.scheduling.count-task-identity @ 1.0.0` | `0d2c0be9b629b2bbc2f549b0b39bf7421d688ce8daef3e6e47b47d7a2cccaf6a` | Count exact task identities | analyse-core |
| [C038](#component-c038) | `sdl.scheduling.validate-task-step @ 1.0.0` | `a764ae49a1d587e81f1bd5f9618242504fd1eba131dfa7326acd7d57ea1f268c` | Validate one task in the collection | analyse-core |
| [C039](#component-c039) | `sdl.scheduling.validate-task-collection @ 1.0.0` | `658c84f0cb9b9d7a299712070bc412dfda6229063ca4dab35f1ccf39237001ec` | Validate collection scheduling inputs | analyse-core |
| [C040](#component-c040) | `sdl.analysis.collection-interference-step @ 1.0.0` | `81cf1310213d59ae25637deecccbe2421f9b2c1d7ffbd6a2ce7c6c0a880e3a84` | Sum higher-priority interference | analyse-core |
| [C041](#component-c041) | `sdl.analysis.collection-response-step @ 1.0.0` | `cc10fe34f206526ebff28edffb70e1756e7e9f05475dd78e05c913bd73a078c6` | Collection response-time recurrence | analyse-core |
| [C042](#component-c042) | `sdl.analysis.collection-task-response @ 1.0.0` | `899c9c7c28d53e4a3adf70e9d61ac3ca25f9599086c447b06deab305a593571c` | Analyse one task from a collection | analyse-core |
| [C043](#component-c043) | `sdl.analysis.collection-result-aggregate @ 1.0.0` | `90dd15418855fd8bc715a46b0b86d25450d19e2a17314f5435dc5fe987d4741f` | Combine per-task analytical verdicts | analyse-core |
| [C044](#component-c044) | `sdl.analysis.collection-response-time @ 1.0.0` | `82750474b798dd401b40d6035da21e5f306eaf23e7624d4847c0e1e4fac99284` | RM / DM task collection analysis | analyse-core |
| [C045](#component-c045) | `sdl.scheduling.project.core-proof-reason @ 1.0.0` | `8460b30a5edfc6e11089346694d8fb1f41f95991e927e4ea406c3a4fc39c4f98` | Name the applied analytical theorem | analyse-core |
| [C046](#component-c046) | `sdl.scheduling.project.core-proof-verdict @ 1.0.0` | `39b08b94b66cfa9228302adf6876639fa62999a541e566b7257377fa64ee393e` | Classify a complete core proof | analyse-core |
| [C047](#component-c047) | `sdl.scheduling.project.core-proofs @ 1.0.0` | `2f7ad5e32b9d3c53903b7e23e7fc4d34492a4f93557b9876e11c14ed5662e1e0` | Analytical project core decisions | analyse-core |
| [C048](#component-c048) | `sdl.scheduling.project.busy-demand-step @ 1.0.0` | `55f64f8f5806aa55c6ef2da62bc25d3f0383f116df17f866a5dce5978ccd9da0` | Sum synchronous busy-period demand | analyse-core |
| [C049](#component-c049) | `sdl.scheduling.project.busy-period-step @ 1.0.0` | `989050f2e525a9b215d12468fc1253144374b45608a45246de1a6b9e0b359c6c` | First busy-period recurrence | analyse-core |
| [C050](#component-c050) | `sdl.scheduling.project.task-priority-before @ 1.0.0` | `d6fbafcecf8f4c8d1aaf66e2ff2571fd15f8b6b51347186da5434f9f7767672d` | Stable RM / DM priority comparator | analyse-core |
| [C051](#component-c051) | `sdl.scheduling.project.priority-count-step @ 1.0.0` | `73f08019f0a5973d1e9d5444f8e1e5e0be8a642fd58d619fe679d3f42cbb86df` | Count preceding fixed-priority tasks | analyse-core |
| [C052](#component-c052) | `sdl.scheduling.project.priority-rank-step @ 1.0.0` | `b8702428988814a86a56a65475a3bfcef480686d16b38bfd0305c9db2e54e721` | Rank tasks for asynchronous FTP bound | analyse-core |
| [C053](#component-c053) | `sdl.scheduling.project.asynchronous-s-step @ 1.0.0` | `6d5c77aa661da3c0b516e1cea62b5e02065102846f642f4b7a989486c314e554` | Asynchronous FTP priority-prefix recurrence | analyse-core |
| [C054](#component-c054) | `sdl.scheduling.project.interval-candidates @ 1.0.0` | `3d55dcb7e30e7508610b9393a00150712fb96f9fbab6017b05f097f95560b075` | Compute justified feasibility candidates | analyse-core |
| [C055](#component-c055) | `sdl.scheduling.project.interval-choice @ 1.0.0` | `f06418ef31604b7e5d5c4f7953426351887535478e4e4b5fde8cb6006e37c337` | Choose the smallest completed applicable course bound | analyse-core |
| [C056](#component-c056) | `sdl.scheduling.project.core-result @ 1.0.0` | `92d33ba495a4e5220fb5e6dae10a25c0a2c43a697e4a379afa7f035465ab209b` | Produce per-core proof and interval records | analyse-core |
| [C057](#component-c057) | `sdl.scheduling.project.analyse-core @ 1.0.0` | `397b147eb710559743f364caa7b787d186e7fce62f968f839804323d74f8ec3c` | Analyse and plan one project core | analyse-core |
| [C058](#component-c058) | `sdl.scheduling.project.analysis-summary-step @ 1.0.0` | `c45bf90087a82c385ee8ba4497f08babd3d2b5f055092709fe6d5a1a08133212` | Combine per-core analytical decisions | finalize |
| [C059](#component-c059) | `sdl.scheduling.project.interval-summary-step @ 1.0.0` | `3ab34b5b00798315a65c15cf3f5bf71ff8fb6eb8f4ab1b8879ab7d0625b360d2` | Combine per-core interval plans | finalize |
| [C060](#component-c060) | `sdl.scheduling.project.count-core-Analysis @ 1.0.0` | `eb461d6d05c0ea2e055aae2450b01c7f7065d8432396e47a992c74d009e40a14` | Count Analysis core keys | finalize |
| [C061](#component-c061) | `sdl.scheduling.project.count-core-Interval @ 1.0.0` | `4d221a1dbd6851aaf4c031a7ed3c82ebb83ed68ebe334ac377244ac26857f011` | Count Interval core keys | finalize |
| [C062](#component-c062) | `sdl.scheduling.project.summary-structure-step @ 1.0.0` | `4da56523536608cf2957b139b5d615df3bd0558b587159c1a3cff87114ef3998` | Validate per-core summary correspondence | finalize |
| [C063](#component-c063) | `sdl.scheduling.project.final-preparation-verdict @ 1.0.0` | `1e25250d7a3180d8d743c016edd6c1971f5a2dd833227d3f7b3d9c1562d082ca` | Choose the project preparation route | finalize |
| [C064](#component-c064) | `sdl.scheduling.project.finalize @ 1.0.0` | `5a0dbd6a4b697c8f07aa5719891130182e846debe2feac33ce8637fe271a83b3` | Finalize project preparation | finalize |
| [C065](#component-c065) | `sdl.scheduling.project.range @ 1.0.0` | `73791166b9bc90139f2575cc829b34836b9f615d30cc7f98c490fc68fad7ea76` | range | initialize, tick |
| [C066](#component-c066) | `sdl.scheduling.project.valid-request @ 1.0.0` | `3dcf6f4912946e31869aa529e715b428d3cecee78d62fca55cec92a24571e5d9` | valid-request | initialize, tick |
| [C067](#component-c067) | `sdl.scheduling.project.valid-task @ 1.0.0` | `8310230d3cab9ab9c267508d2e5fa7a5177f7206057a3779ee1b0286858a7b48` | valid-task | initialize, tick |
| [C068](#component-c068) | `sdl.scheduling.project.count-task-identity-step @ 1.0.0` | `8d8aff82d88b1e06a688d2da8db9c613eafe7841535edc4d694dfd915384e0a2` | count-task-identity-step | initialize, tick |
| [C069](#component-c069) | `sdl.scheduling.project.valid-task-step @ 1.0.0` | `ea54666ae9672e6300730cffda16a5162570fa1bf4a254033e9b1ecd18aec330` | valid-task-step | initialize, tick |
| [C070](#component-c070) | `sdl.scheduling.project.count-Core-step @ 1.0.0` | `dc04d9b7a8455fc44a8b7f75956f9b652688deeeee6bca6e2169589985bc11b7` | count-Core-step | initialize, tick |
| [C071](#component-c071) | `sdl.scheduling.project.valid-core-step @ 1.0.0` | `8424367a71c738abaa36b9b785fd678534a1a4d6ae184e89c70a0f755137031e` | valid-core-step | initialize, tick |
| [C072](#component-c072) | `sdl.scheduling.project.valid-interval-method @ 1.0.0` | `c231f5bd47755c06017d936bda09a843e8be673bddd6c8a6a886ec04983f2164` | valid-interval-method | initialize, tick |
| [C073](#component-c073) | `sdl.scheduling.project.count-Interval-step @ 1.0.0` | `7892cc0a5c9d96ff0261ad47436db05dc958ef856c440a946c3515ebcd1cc8b4` | count-Interval-step | initialize, tick |
| [C074](#component-c074) | `sdl.scheduling.project.valid-interval-step @ 1.0.0` | `e8be1886e1bc7d5eae7ad62ba4c210368a59ac531356b4b3203e2ae578472f64` | valid-interval-step | initialize, tick |
| [C075](#component-c075) | `sdl.scheduling.project.valid-configuration @ 1.0.0` | `26bbc3f680ce56af2b942fccfbbc88822850d10ec7944cf38d6acf78160397d4` | valid-configuration | initialize, tick |
| [C076](#component-c076) | `sdl.scheduling.project.core-active-step @ 1.0.0` | `003286a144f0f308095ee7f6a53c00b0dc59aef850eddab843ca13d9e41e4ab2` | core-active-step | initialize, tick |
| [C077](#component-c077) | `sdl.scheduling.project.core-active @ 1.0.0` | `21fd728e5741791273c2dac8faf1e0cc14fc138dc60c8c0af214814e0f6183f3` | core-active | initialize, tick |
| [C078](#component-c078) | `sdl.scheduling.project.create-job @ 1.0.0` | `33ec764aa7b228d1aa426633025da47f3b81dcd4bc30ffac59391a6ecc609491` | create-job | initialize, tick |
| [C079](#component-c079) | `sdl.scheduling.project.append-job @ 1.0.0` | `42204418409adba5448422effa19f5130ad668180705f15457d548d2e13dca54` | append-job | initialize, tick |
| [C080](#component-c080) | `sdl.scheduling.project.append-if-job @ 1.0.0` | `dac1f226a8dd8e6901d0fccf8ec7efb11d22cb8b65c437d54a01cfea24b5dd90` | append-if-job | initialize, tick |
| [C081](#component-c081) | `sdl.scheduling.project.release-jobs-step @ 1.0.0` | `8c2789a740ad1330ac42e1cd48285147ad9c4def23c77bfb3c03c91d465c1c3a` | release-jobs-step | initialize, tick |
| [C082](#component-c082) | `sdl.scheduling.project.any-active-step @ 1.0.0` | `e611cc36695bb3a3d5f65f6f2db2de6026ede09e51edcf9870e8620be6c3f384` | any-active-step | initialize, tick |
| [C083](#component-c083) | `sdl.scheduling.project.diagnostic-step @ 1.0.0` | `7c4c2bf206725baa0740b49a4697583f1a3e286ad6587cbf0e62a320a274705a` | diagnostic-step | initialize, tick |
| [C084](#component-c084) | `sdl.scheduling.project.run-status @ 1.0.0` | `d25f214e4bf38acd8049687054d1d7fdd61115da29b9c294afbadd3ce1463ec3` | run-status | initialize, tick |
| [C085](#component-c085) | `sdl.scheduling.project.initialize @ 1.0.0` | `125aea843c1cc33ad54ef6561d7be869e567daa4f682b440f1566fa4d6c6bfe4` | initialize | initialize |
| [C086](#component-c086) | `sdl.scheduling.project.find-task-step @ 1.0.0` | `955e9a285f343d93d81c895a26acdb634bcaf580f08731883347527080625f63` | find-task-step | tick |
| [C087](#component-c087) | `sdl.scheduling.project.valid-job-identity @ 1.0.0` | `117d2a0565319946120380d0e0396383b05ee4f7315c578630bea76b4bf79f06` | valid-job-identity | tick |
| [C088](#component-c088) | `sdl.scheduling.project.valid-job-time @ 1.0.0` | `ce0678618eb4e931eb617178022e3af7b18218696393f55bef2acdcfbfc5735d` | valid-job-time | tick |
| [C089](#component-c089) | `sdl.scheduling.project.count-job-identity-step @ 1.0.0` | `935c9c4b3aa0d2689e8e4450df9a10ce8b67c41a4bc0609619adf226a038e8ff` | count-job-identity-step | tick |
| [C090](#component-c090) | `sdl.scheduling.project.valid-job-step @ 1.0.0` | `1235c341a90192c67a1a358b16ebf76b46b2ae987fd9b7a7f9cee659d657d46a` | valid-job-step | tick |
| [C091](#component-c091) | `sdl.scheduling.project.valid-jobs @ 1.0.0` | `8ea32df12ebcdd323e9349b15beb96c4a4371c37bb2781baec34c876d98f9ea6` | valid-jobs | tick |
| [C092](#component-c092) | `sdl.scheduling.project.tick-admission @ 1.0.0` | `9cb8ac3a0bb3db693e376a04b4aad4655d5814bdc35a48a2cef3346cb2826744` | tick-admission | tick |
| [C093](#component-c093) | `sdl.scheduling.project.job-before @ 1.0.0` | `e961b7684ba52395c9c89dab2e4d902d62242a3a9a46958a6cf375f16419c8ef` | job-before | tick |
| [C094](#component-c094) | `sdl.scheduling.project.choose-job-step @ 1.0.0` | `9e53863618d7197e96ec1a0c77f4bab9f21b9580ffaea533f439ef06b2b05145` | choose-job-step | tick |
| [C095](#component-c095) | `sdl.scheduling.project.execute-job-unit @ 1.0.0` | `ca8cd899227310c98d736f1473b52582409ea4f87263997f6c4f1947f25cc9f4` | execute-job-unit | tick |
| [C096](#component-c096) | `sdl.scheduling.project.execute-core-step @ 1.0.0` | `f381b041052c824751251ee34fdd5987d3b7f37946ea3879a1496c32cb2e8609` | execute-core-step | tick |
| [C097](#component-c097) | `sdl.scheduling.project.find-update-step @ 1.0.0` | `104c1adf0fa6cecd6859b1eafe5add83c20cfbffaa49666ae192d30ce7dd6683` | find-update-step | tick |
| [C098](#component-c098) | `sdl.scheduling.project.apply-updates-step @ 1.0.0` | `f713ca64180a7a3b0f7ea64601bbc870005be67e764f3f8334f6a0cf55ac3295` | apply-updates-step | tick |
| [C099](#component-c099) | `sdl.scheduling.project.miss-before @ 1.0.0` | `82f35818b8662468b72bab88cf3809cb1bd4959fe43f666ee748362e37a5cb7c` | miss-before | tick |
| [C100](#component-c100) | `sdl.scheduling.project.find-miss-step @ 1.0.0` | `facb09013a0499f05b0051f7227871ae09f9433789d586031351754bca52d1df` | find-miss-step | tick |
| [C101](#component-c101) | `sdl.scheduling.project.tick @ 1.0.0` | `b751a5e1e80a3346c8f5420e8ac6060b13556930645dfa3078388a19d9742b0e` | tick | tick |


## Pure calculation blueprints

A helper without a native-case table below has no standalone reference tests. That does not silently count as a passing component test; its public parents provide integration fixtures. Add discriminating helper tests as you build. All 29 included native cases are reproduced completely where their component is declared.

<a id="component-c001"></a>

### C001 · Check project task parameters

Reference package: `sdl.scheduling.project.task-parameters` @ `1.0.0`

Semantic task validity and the explicit bounded example domain are distinct.

Reference profile: `collections`. Exact Data contracts used: `P`, `A`.


**Step 1 — Open a blank calculation and name it**

1. In the full Calculation editor, click **File → New definition**. Keep an
   export of the previous component before replacing its draft.
2. Click **Contract → Definition identity & description**. Enter these values:

| Field | Enter |
| --- | --- |
| Namespaced ID | `practice.sdl.scheduling.project.task-parameters` |
| Exact version | `1.0.0` |
| Display name | `My C001 · Check project task parameters` |
| Author | Your own name |
| License | `MIT` |
| Design level | Component |
| Description | Explain the purpose stated immediately above in your own words |

**Expected:** the editor title identifies your personal component. The reference
package identity above is only a lookup key, not the ID to publish over.

**Step 2 — Enable its types and add its ports**

1. Click **File** and scroll inside the command panel to **Structured data &
   contracts**. Expand it. Click **Enable structured data** if it is shown.
2. In **Installed data contract**, select and **Embed data contract** for: **P** = `sdl.scheduling.project @ 1.0.0`; **A** = `sdl.scheduling.project.preparation @ 1.0.0`.
3. Confirm those contract names appear below the picker.

Click **Structure → Typed interface**. For **each row** below, click the named
**Add input** or **Add output** button, set **Port name**, then select the exact
**Port type**. **P.Task** means the Task record from P, not a collection;
**collection&lt;P.Task&gt;** means its record collection.

| Click | Set Port name | Select Port type |
| --- | --- | --- |
| **Public inputs → Add input** | `item` | `P.Task` |
| **Public inputs → Add input** | `count` | `integer` |
| **Public outputs → Add output** | `valid` | `boolean` |
| **Public outputs → Add output** | `bounded` | `boolean` |

**Expected:** the interface lists **2 inputs** and **2 outputs** with the names
above. Fix missing/unresolved types before placing nodes.

**Step 3 — Place and configure every node**

1. Click **Behavior → Composition**. If needed, click **Show library** and
   **Show inspector**.
2. In **Execution limits**, select **Execution profile → Collection processing**.
3. Work down the next table in order. Search for the stated palette item and
   click its **Add** button. Select the newly placed node.
4. Set **Local node ID** to the first column exactly; click outside the field
   to apply it. Then follow that row's field/type/mode action and every input
   source instruction. X/Y coordinates are optional layout values.
5. For a Record field, bind its record input before choosing **Field to
   extract**. For Make record, choose **Constructed record type** before
   entering its field bindings.



| Set Local node ID | Click / configure | Set these input sources | Optional X, Y |
| --- | --- | --- | --- |
| `offset` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → offset** | **value source** → **Input · item** | `0, 0` |
| `offsetValid` | Search **Less or equal** → **Add** | **left source** → **Typed literal**; integer `0`<br>**right source** → **offset.result** | `340, 0` |
| `offsetBounded` | Search **Less or equal** → **Add** | **left source** → **offset.result**<br>**right source** → **Typed literal**; integer `1000000` | `680, 0` |
| `wcet` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → wcet** | **value source** → **Input · item** | `1020, 0` |
| `wcetValid` | Search **Less or equal** → **Add** | **left source** → **Typed literal**; integer `0`<br>**right source** → **wcet.result** | `0, 200` |
| `wcetBounded` | Search **Less or equal** → **Add** | **left source** → **wcet.result**<br>**right source** → **Typed literal**; integer `1000000` | `340, 200` |
| `deadline` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → deadline** | **value source** → **Input · item** | `680, 200` |
| `deadlineValid` | Search **Less than** → **Add** | **left source** → **Typed literal**; integer `0`<br>**right source** → **deadline.result** | `1020, 200` |
| `deadlineBounded` | Search **Less or equal** → **Add** | **left source** → **deadline.result**<br>**right source** → **Typed literal**; integer `1000000` | `0, 400` |
| `period` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → period** | **value source** → **Input · item** | `340, 400` |
| `periodValid` | Search **Less than** → **Add** | **left source** → **Typed literal**; integer `0`<br>**right source** → **period.result** | `680, 400` |
| `periodBounded` | Search **Less or equal** → **Add** | **left source** → **period.result**<br>**right source** → **Typed literal**; integer `1000000` | `1020, 400` |
| `id` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → taskId** | **value source** → **Input · item** | `0, 600` |
| `order` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → order** | **value source** → **Input · item** | `340, 600` |
| `empty` | Search **Equal** → **Add** | **left source** → **id.result**<br>**right source** → **Typed literal**; string **empty text** | `680, 600` |
| `named` | Search **Not** → **Add** | **value source** → **empty.result** | `1020, 600` |
| `positiveOrder` | Search **Less than** → **Add** | **left source** → **Typed literal**; integer `0`<br>**right source** → **order.result** | `0, 800` |
| `orderInInput` | Search **Less or equal** → **Add** | **left source** → **order.result**<br>**right source** → **Input · count** | `340, 800` |
| `valid0` | Search **And** → **Add** | **left source** → **offsetValid.result**<br>**right source** → **wcetValid.result** | `680, 800` |
| `valid1` | Search **And** → **Add** | **left source** → **valid0.result**<br>**right source** → **deadlineValid.result** | `1020, 800` |
| `valid2` | Search **And** → **Add** | **left source** → **valid1.result**<br>**right source** → **periodValid.result** | `0, 1000` |
| `valid3` | Search **And** → **Add** | **left source** → **valid2.result**<br>**right source** → **named.result** | `340, 1000` |
| `valid4` | Search **And** → **Add** | **left source** → **valid3.result**<br>**right source** → **positiveOrder.result** | `680, 1000` |
| `valid5` | Search **And** → **Add** | **left source** → **valid4.result**<br>**right source** → **orderInInput.result** | `1020, 1000` |
| `bounded0` | Search **And** → **Add** | **left source** → **offsetBounded.result**<br>**right source** → **wcetBounded.result** | `0, 1200` |
| `bounded1` | Search **And** → **Add** | **left source** → **bounded0.result**<br>**right source** → **deadlineBounded.result** | `340, 1200` |
| `bounded2` | Search **And** → **Add** | **left source** → **bounded1.result**<br>**right source** → **periodBounded.result** | `680, 1200` |

**Expected:** all **27 nodes** exist and every row's input controls have a
source. A red Unbound or Unresolved control still needs correction.

**Step 4 — Bind the public outputs and validate**

In the right inspector, scroll to **Public output bindings**. Set each named
output's source as follows:



| Public output control | Choose its source |
| --- | --- |
| **Output bounded source** | **bounded2.result** |
| **Output valid source** | **valid5.result** |

Click **Validate composition**. Expect a notice beginning **Valid typed
composition**, with no validation issue list. This checks the graph's structure
and exact types; it does not by itself prove the mathematical result.



**Step 5 — Record the test status honestly**

This reference helper has **no supplied standalone definition case**. Do not
copy an observed output into Expected and call it independent verification.
You may enter a paper-derived helper example from the learning guide. Otherwise
record **structure validated; behavior awaiting parent tests**, then assemble
and test its calling public root ([C008](#component-c008), [C026](#component-c026), [C057](#component-c057)).

A zero-case test report is **Unverified**. Publishing this helper for parent
assembly does not change that status.


**Step 6 — Publish, export and stop this component lesson**

1. Click **File → Install bundle**. Expect **Exact bundle installed**.
2. Click **File → Export bundle**. Keep the downloaded JSON; optionally rename
   a saved copy to `C001-task-parameters.bundle.json`.
3. Record `C001 → practice.sdl.scheduling.project.task-parameters @ 1.0.0` and the actual exported root
   digest in your learning log. Do not copy the reference digest.
4. When a later table says **Add My C001**, search for your published display
   name and add that component. Do not import its bundle over the parent draft.

**Stop:** the required nodes, ports and output bindings are present; validation
succeeds; the helper is marked awaiting independent/parent tests; and your personal
bundle has been exported. Start the next component only after saving this one.

<a id="component-c002"></a>

### C002 · Count task identities and row numbers

Reference package: `sdl.scheduling.project.count-identities` @ `1.0.0`

Counts exact task IDs and original row numbers independently.

Reference profile: `collections`. Exact Data contracts used: `P`, `A`.


**Step 1 — Open a blank calculation and name it**

1. In the full Calculation editor, click **File → New definition**. Keep an
   export of the previous component before replacing its draft.
2. Click **Contract → Definition identity & description**. Enter these values:

| Field | Enter |
| --- | --- |
| Namespaced ID | `practice.sdl.scheduling.project.count-identities` |
| Exact version | `1.0.0` |
| Display name | `My C002 · Count task identities and row numbers` |
| Author | Your own name |
| License | `MIT` |
| Design level | Component |
| Description | Explain the purpose stated immediately above in your own words |

**Expected:** the editor title identifies your personal component. The reference
package identity above is only a lookup key, not the ID to publish over.

**Step 2 — Enable its types and add its ports**

1. Click **File** and scroll inside the command panel to **Structured data &
   contracts**. Expand it. Click **Enable structured data** if it is shown.
2. In **Installed data contract**, select and **Embed data contract** for: **P** = `sdl.scheduling.project @ 1.0.0`; **A** = `sdl.scheduling.project.preparation @ 1.0.0`.
3. Confirm those contract names appear below the picker.

Click **Structure → Typed interface**. For **each row** below, click the named
**Add input** or **Add output** button, set **Port name**, then select the exact
**Port type**. **P.Task** means the Task record from P, not a collection;
**collection&lt;P.Task&gt;** means its record collection.

| Click | Set Port name | Select Port type |
| --- | --- | --- |
| **Public inputs → Add input** | `value` | `A.DuplicateCounts` |
| **Public inputs → Add input** | `item` | `P.Task` |
| **Public inputs → Add input** | `targetId` | `string` |
| **Public inputs → Add input** | `targetOrder` | `integer` |
| **Public outputs → Add output** | `value` | `A.DuplicateCounts` |

**Expected:** the interface lists **4 inputs** and **1 outputs** with the names
above. Fix missing/unresolved types before placing nodes.

**Step 3 — Place and configure every node**

1. Click **Behavior → Composition**. If needed, click **Show library** and
   **Show inspector**.
2. In **Execution limits**, select **Execution profile → Collection processing**.
3. Work down the next table in order. Search for the stated palette item and
   click its **Add** button. Select the newly placed node.
4. Set **Local node ID** to the first column exactly; click outside the field
   to apply it. Then follow that row's field/type/mode action and every input
   source instruction. X/Y coordinates are optional layout values.
5. For a Record field, bind its record input before choosing **Field to
   extract**. For Make record, choose **Constructed record type** before
   entering its field bindings.



| Set Local node ID | Click / configure | Set these input sources | Optional X, Y |
| --- | --- | --- | --- |
| `id` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → taskId** | **value source** → **Input · item** | `0, 0` |
| `order` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → order** | **value source** → **Input · item** | `340, 0` |
| `idsSame` | Search **Equal** → **Add** | **left source** → **id.result**<br>**right source** → **Input · targetId** | `680, 0` |
| `idsDelta` | Search **Select** → **Add** | **condition source** → **idsSame.result**<br>**falseValue source** → **Typed literal**; integer `0`<br>**trueValue source** → **Typed literal**; integer `1` | `1020, 0` |
| `ids` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → ids** | **value source** → **Input · value** | `0, 200` |
| `idsNext` | Search **Add** → **Add** | **left source** → **ids.result**<br>**right source** → **idsDelta.result** | `340, 200` |
| `ordersSame` | Search **Equal** → **Add** | **left source** → **order.result**<br>**right source** → **Input · targetOrder** | `680, 200` |
| `ordersDelta` | Search **Select** → **Add** | **condition source** → **ordersSame.result**<br>**falseValue source** → **Typed literal**; integer `0`<br>**trueValue source** → **Typed literal**; integer `1` | `1020, 200` |
| `orders` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → orders** | **value source** → **Input · value** | `0, 400` |
| `ordersNext` | Search **Add** → **Add** | **left source** → **orders.result**<br>**right source** → **ordersDelta.result** | `340, 400` |
| `next` | Search **Make record** → **Add**; **Constructed record type → A.DuplicateCounts** first, then fill its fields | **ids source** → **idsNext.result**<br>**orders source** → **ordersNext.result** | `680, 400` |

**Expected:** all **11 nodes** exist and every row's input controls have a
source. A red Unbound or Unresolved control still needs correction.

**Step 4 — Bind the public outputs and validate**

In the right inspector, scroll to **Public output bindings**. Set each named
output's source as follows:



| Public output control | Choose its source |
| --- | --- |
| **Output value source** | **next.result** |

Click **Validate composition**. Expect a notice beginning **Valid typed
composition**, with no validation issue list. This checks the graph's structure
and exact types; it does not by itself prove the mathematical result.



**Step 5 — Record the test status honestly**

This reference helper has **no supplied standalone definition case**. Do not
copy an observed output into Expected and call it independent verification.
You may enter a paper-derived helper example from the learning guide. Otherwise
record **structure validated; behavior awaiting parent tests**, then assemble
and test its calling public root ([C008](#component-c008), [C026](#component-c026), [C057](#component-c057)).

A zero-case test report is **Unverified**. Publishing this helper for parent
assembly does not change that status.


**Step 6 — Publish, export and stop this component lesson**

1. Click **File → Install bundle**. Expect **Exact bundle installed**.
2. Click **File → Export bundle**. Keep the downloaded JSON; optionally rename
   a saved copy to `C002-count-identities.bundle.json`.
3. Record `C002 → practice.sdl.scheduling.project.count-identities @ 1.0.0` and the actual exported root
   digest in your learning log. Do not copy the reference digest.
4. When a later table says **Add My C002**, search for your published display
   name and add that component. Do not import its bundle over the parent draft.

**Stop:** the required nodes, ports and output bindings are present; validation
succeeds; the helper is marked awaiting independent/parent tests; and your personal
bundle has been exported. Start the next component only after saving this one.

<a id="component-c003"></a>

### C003 · Validate one project task

Reference package: `sdl.scheduling.project.validate-step` @ `1.0.0`

Rejects duplicate IDs/orders without confusing operational example bounds with invalid input.

Reference profile: `collections`. Exact Data contracts used: `P`, `A`.


**Step 1 — Open a blank calculation and name it**

1. In the full Calculation editor, click **File → New definition**. Keep an
   export of the previous component before replacing its draft.
2. Click **Contract → Definition identity & description**. Enter these values:

| Field | Enter |
| --- | --- |
| Namespaced ID | `practice.sdl.scheduling.project.validate-step` |
| Exact version | `1.0.0` |
| Display name | `My C003 · Validate one project task` |
| Author | Your own name |
| License | `MIT` |
| Design level | Component |
| Description | Explain the purpose stated immediately above in your own words |

**Expected:** the editor title identifies your personal component. The reference
package identity above is only a lookup key, not the ID to publish over.

**Step 2 — Enable its types and add its ports**

1. Click **File** and scroll inside the command panel to **Structured data &
   contracts**. Expand it. Click **Enable structured data** if it is shown.
2. In **Installed data contract**, select and **Embed data contract** for: **P** = `sdl.scheduling.project @ 1.0.0`; **A** = `sdl.scheduling.project.preparation @ 1.0.0`.
3. Confirm those contract names appear below the picker.

Click **Structure → Typed interface**. For **each row** below, click the named
**Add input** or **Add output** button, set **Port name**, then select the exact
**Port type**. **P.Task** means the Task record from P, not a collection;
**collection&lt;P.Task&gt;** means its record collection.

| Click | Set Port name | Select Port type |
| --- | --- | --- |
| **Public inputs → Add input** | `value` | `A.Validation` |
| **Public inputs → Add input** | `item` | `P.Task` |
| **Public inputs → Add input** | `tasks` | `collection<P.Task>` |
| **Public inputs → Add input** | `count` | `integer` |
| **Public outputs → Add output** | `value` | `A.Validation` |

**Expected:** the interface lists **4 inputs** and **1 outputs** with the names
above. Fix missing/unresolved types before placing nodes.

**Step 3 — Place and configure every node**

1. Click **Behavior → Composition**. If needed, click **Show library** and
   **Show inspector**.
2. In **Execution limits**, select **Execution profile → Collection processing**.
3. Work down the next table in order. Search for the stated palette item and
   click its **Add** button. Select the newly placed node.
4. Set **Local node ID** to the first column exactly; click outside the field
   to apply it. Then follow that row's field/type/mode action and every input
   source instruction. X/Y coordinates are optional layout values.
5. For a Record field, bind its record input before choosing **Field to
   extract**. For Make record, choose **Constructed record type** before
   entering its field bindings.



| Set Local node ID | Click / configure | Set these input sources | Optional X, Y |
| --- | --- | --- | --- |
| `id` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → taskId** | **value source** → **Input · item** | `0, 0` |
| `order` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → order** | **value source** → **Input · item** | `340, 0` |
| `parameters` | Search **My C001** → **Add**; use [your C001](#component-c001); **Execution mode → Once** | **count source** → **Input · count**<br>**item source** → **Input · item** | `680, 0` |
| `duplicates` | Search **My C002** → **Add**; use [your C002](#component-c002); **Execution mode → Fold collection**; **Maximum iterations → 16**; **Iteration evidence → Summary only** | **targetId source** → **id.result**<br>**targetOrder source** → **order.result**<br>**value source** → **Typed literal**; enter [L001](#literal-l001) using the literal-entry instructions above<br>**values source** → **Input · tasks** | `1020, 0` |
| `ids` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → ids** | **value source** → **duplicates.result** | `0, 200` |
| `idsUnique` | Search **Equal** → **Add** | **left source** → **ids.result**<br>**right source** → **Typed literal**; integer `1` | `340, 200` |
| `orders` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → orders** | **value source** → **duplicates.result** | `680, 200` |
| `ordersUnique` | Search **Equal** → **Add** | **left source** → **orders.result**<br>**right source** → **Typed literal**; integer `1` | `1020, 200` |
| `oldValid` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → valid** | **value source** → **Input · value** | `0, 400` |
| `oldBounded` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → bounded** | **value source** → **Input · value** | `340, 400` |
| `valid0` | Search **And** → **Add** | **left source** → **oldValid.result**<br>**right source** → **parameters.valid** | `680, 400` |
| `valid1` | Search **And** → **Add** | **left source** → **valid0.result**<br>**right source** → **duplicates.completed** | `1020, 400` |
| `valid2` | Search **And** → **Add** | **left source** → **valid1.result**<br>**right source** → **idsUnique.result** | `0, 600` |
| `valid3` | Search **And** → **Add** | **left source** → **valid2.result**<br>**right source** → **ordersUnique.result** | `340, 600` |
| `bounded0` | Search **And** → **Add** | **left source** → **oldBounded.result**<br>**right source** → **parameters.bounded** | `680, 600` |
| `next` | Search **Make record** → **Add**; **Constructed record type → A.Validation** first, then fill its fields | **bounded source** → **bounded0.result**<br>**valid source** → **valid3.result** | `1020, 600` |

**Expected:** all **16 nodes** exist and every row's input controls have a
source. A red Unbound or Unresolved control still needs correction.

**Step 4 — Bind the public outputs and validate**

In the right inspector, scroll to **Public output bindings**. Set each named
output's source as follows:



| Public output control | Choose its source |
| --- | --- |
| **Output value source** | **next.result** |

Click **Validate composition**. Expect a notice beginning **Valid typed
composition**, with no validation issue list. This checks the graph's structure
and exact types; it does not by itself prove the mathematical result.



**Step 5 — Record the test status honestly**

This reference helper has **no supplied standalone definition case**. Do not
copy an observed output into Expected and call it independent verification.
You may enter a paper-derived helper example from the learning guide. Otherwise
record **structure validated; behavior awaiting parent tests**, then assemble
and test its calling public root ([C008](#component-c008), [C026](#component-c026), [C057](#component-c057)).

A zero-case test report is **Unverified**. Publishing this helper for parent
assembly does not change that status.


**Step 6 — Publish, export and stop this component lesson**

1. Click **File → Install bundle**. Expect **Exact bundle installed**.
2. Click **File → Export bundle**. Keep the downloaded JSON; optionally rename
   a saved copy to `C003-validate-step.bundle.json`.
3. Record `C003 → practice.sdl.scheduling.project.validate-step @ 1.0.0` and the actual exported root
   digest in your learning log. Do not copy the reference digest.
4. When a later table says **Add My C003**, search for your published display
   name and add that component. Do not import its bundle over the parent draft.

**Stop:** the required nodes, ports and output bindings are present; validation
succeeds; the helper is marked awaiting independent/parent tests; and your personal
bundle has been exported. Start the next component only after saving this one.

<a id="component-c004"></a>

### C004 · Validate project options

Reference package: `sdl.scheduling.project.request-options` @ `1.0.0`

Checks the declared deterministic scheduling and partitioning options. Any positive safe-integer core count is valid; only min(requested cores,task count) cores need materialization.

Reference profile: `collections`. Exact Data contracts used: `P`, `A`.


**Step 1 — Open a blank calculation and name it**

1. In the full Calculation editor, click **File → New definition**. Keep an
   export of the previous component before replacing its draft.
2. Click **Contract → Definition identity & description**. Enter these values:

| Field | Enter |
| --- | --- |
| Namespaced ID | `practice.sdl.scheduling.project.request-options` |
| Exact version | `1.0.0` |
| Display name | `My C004 · Validate project options` |
| Author | Your own name |
| License | `MIT` |
| Design level | Component |
| Description | Explain the purpose stated immediately above in your own words |

**Expected:** the editor title identifies your personal component. The reference
package identity above is only a lookup key, not the ID to publish over.

**Step 2 — Enable its types and add its ports**

1. Click **File** and scroll inside the command panel to **Structured data &
   contracts**. Expand it. Click **Enable structured data** if it is shown.
2. In **Installed data contract**, select and **Embed data contract** for: **P** = `sdl.scheduling.project @ 1.0.0`; **A** = `sdl.scheduling.project.preparation @ 1.0.0`.
3. Confirm those contract names appear below the picker.

Click **Structure → Typed interface**. For **each row** below, click the named
**Add input** or **Add output** button, set **Port name**, then select the exact
**Port type**. Use the alias table above to identify each exact record contract.

| Click | Set Port name | Select Port type |
| --- | --- | --- |
| **Public inputs → Add input** | `algorithm` | `string` |
| **Public inputs → Add input** | `heuristic` | `string` |
| **Public inputs → Add input** | `sortOrder` | `string` |
| **Public inputs → Add input** | `coreCount` | `integer` |
| **Public outputs → Add output** | `valid` | `boolean` |
| **Public outputs → Add output** | `bounded` | `boolean` |

**Expected:** the interface lists **4 inputs** and **2 outputs** with the names
above. Fix missing/unresolved types before placing nodes.

**Step 3 — Place and configure every node**

1. Click **Behavior → Composition**. If needed, click **Show library** and
   **Show inspector**.
2. In **Execution limits**, select **Execution profile → Collection processing**.
3. Work down the next table in order. Search for the stated palette item and
   click its **Add** button. Select the newly placed node.
4. Set **Local node ID** to the first column exactly; click outside the field
   to apply it. Then follow that row's field/type/mode action and every input
   source instruction. X/Y coordinates are optional layout values.
5. For a Record field, bind its record input before choosing **Field to
   extract**. For Make record, choose **Constructed record type** before
   entering its field bindings.



| Set Local node ID | Click / configure | Set these input sources | Optional X, Y |
| --- | --- | --- | --- |
| `algorithm0` | Search **Equal** → **Add** | **left source** → **Input · algorithm**<br>**right source** → **Typed literal**; string `RM` | `0, 0` |
| `algorithm1` | Search **Equal** → **Add** | **left source** → **Input · algorithm**<br>**right source** → **Typed literal**; string `DM` | `340, 0` |
| `algorithmOr0` | Search **Or** → **Add** | **left source** → **algorithm0.result**<br>**right source** → **algorithm1.result** | `680, 0` |
| `algorithm2` | Search **Equal** → **Add** | **left source** → **Input · algorithm**<br>**right source** → **Typed literal**; string `EDF` | `1020, 0` |
| `algorithmOr1` | Search **Or** → **Add** | **left source** → **algorithmOr0.result**<br>**right source** → **algorithm2.result** | `0, 200` |
| `heuristic0` | Search **Equal** → **Add** | **left source** → **Input · heuristic**<br>**right source** → **Typed literal**; string `FF` | `340, 200` |
| `heuristic1` | Search **Equal** → **Add** | **left source** → **Input · heuristic**<br>**right source** → **Typed literal**; string `NF` | `680, 200` |
| `heuristicOr0` | Search **Or** → **Add** | **left source** → **heuristic0.result**<br>**right source** → **heuristic1.result** | `1020, 200` |
| `heuristic2` | Search **Equal** → **Add** | **left source** → **Input · heuristic**<br>**right source** → **Typed literal**; string `BF` | `0, 400` |
| `heuristicOr1` | Search **Or** → **Add** | **left source** → **heuristicOr0.result**<br>**right source** → **heuristic2.result** | `340, 400` |
| `heuristic3` | Search **Equal** → **Add** | **left source** → **Input · heuristic**<br>**right source** → **Typed literal**; string `WF` | `680, 400` |
| `heuristicOr2` | Search **Or** → **Add** | **left source** → **heuristicOr1.result**<br>**right source** → **heuristic3.result** | `1020, 400` |
| `sort0` | Search **Equal** → **Add** | **left source** → **Input · sortOrder**<br>**right source** → **Typed literal**; string `DU` | `0, 600` |
| `sort1` | Search **Equal** → **Add** | **left source** → **Input · sortOrder**<br>**right source** → **Typed literal**; string `IU` | `340, 600` |
| `sortOr0` | Search **Or** → **Add** | **left source** → **sort0.result**<br>**right source** → **sort1.result** | `680, 600` |
| `positive` | Search **Less than** → **Add** | **left source** → **Typed literal**; integer `0`<br>**right source** → **Input · coreCount** | `1020, 600` |
| `valid0` | Search **And** → **Add** | **left source** → **algorithmOr1.result**<br>**right source** → **heuristicOr2.result** | `0, 800` |
| `valid1` | Search **And** → **Add** | **left source** → **valid0.result**<br>**right source** → **sortOr0.result** | `340, 800` |
| `valid2` | Search **And** → **Add** | **left source** → **valid1.result**<br>**right source** → **positive.result** | `680, 800` |

**Expected:** all **19 nodes** exist and every row's input controls have a
source. A red Unbound or Unresolved control still needs correction.

**Step 4 — Bind the public outputs and validate**

In the right inspector, scroll to **Public output bindings**. Set each named
output's source as follows:



| Public output control | Choose its source |
| --- | --- |
| **Output bounded source** | **Typed literal**; Boolean **true** |
| **Output valid source** | **valid2.result** |

Click **Validate composition**. Expect a notice beginning **Valid typed
composition**, with no validation issue list. This checks the graph's structure
and exact types; it does not by itself prove the mathematical result.



**Step 5 — Record the test status honestly**

This reference helper has **no supplied standalone definition case**. Do not
copy an observed output into Expected and call it independent verification.
You may enter a paper-derived helper example from the learning guide. Otherwise
record **structure validated; behavior awaiting parent tests**, then assemble
and test its calling public root ([C008](#component-c008), [C026](#component-c026), [C057](#component-c057)).

A zero-case test report is **Unverified**. Publishing this helper for parent
assembly does not change that status.


**Step 6 — Publish, export and stop this component lesson**

1. Click **File → Install bundle**. Expect **Exact bundle installed**.
2. Click **File → Export bundle**. Keep the downloaded JSON; optionally rename
   a saved copy to `C004-request-options.bundle.json`.
3. Record `C004 → practice.sdl.scheduling.project.request-options @ 1.0.0` and the actual exported root
   digest in your learning log. Do not copy the reference digest.
4. When a later table says **Add My C004**, search for your published display
   name and add that component. Do not import its bundle over the parent draft.

**Stop:** the required nodes, ports and output bindings are present; validation
succeeds; the helper is marked awaiting independent/parent tests; and your personal
bundle has been exported. Start the next component only after saving this one.

<a id="component-c005"></a>

### C005 · Sum validated task work

Reference package: `sdl.scheduling.project.total-wcet-step` @ `1.0.0`

Computes only on fully validated bounded tasks; zero total work needs no hyperperiod or CPU simulation.

Reference profile: `collections`. Exact Data contracts used: `P`, `A`.


**Step 1 — Open a blank calculation and name it**

1. In the full Calculation editor, click **File → New definition**. Keep an
   export of the previous component before replacing its draft.
2. Click **Contract → Definition identity & description**. Enter these values:

| Field | Enter |
| --- | --- |
| Namespaced ID | `practice.sdl.scheduling.project.total-wcet-step` |
| Exact version | `1.0.0` |
| Display name | `My C005 · Sum validated task work` |
| Author | Your own name |
| License | `MIT` |
| Design level | Component |
| Description | Explain the purpose stated immediately above in your own words |

**Expected:** the editor title identifies your personal component. The reference
package identity above is only a lookup key, not the ID to publish over.

**Step 2 — Enable its types and add its ports**

1. Click **File** and scroll inside the command panel to **Structured data &
   contracts**. Expand it. Click **Enable structured data** if it is shown.
2. In **Installed data contract**, select and **Embed data contract** for: **P** = `sdl.scheduling.project @ 1.0.0`; **A** = `sdl.scheduling.project.preparation @ 1.0.0`.
3. Confirm those contract names appear below the picker.

Click **Structure → Typed interface**. For **each row** below, click the named
**Add input** or **Add output** button, set **Port name**, then select the exact
**Port type**. **P.Task** means the Task record from P, not a collection;
**collection&lt;P.Task&gt;** means its record collection.

| Click | Set Port name | Select Port type |
| --- | --- | --- |
| **Public inputs → Add input** | `value` | `integer` |
| **Public inputs → Add input** | `item` | `P.Task` |
| **Public outputs → Add output** | `value` | `integer` |

**Expected:** the interface lists **2 inputs** and **1 outputs** with the names
above. Fix missing/unresolved types before placing nodes.

**Step 3 — Place and configure every node**

1. Click **Behavior → Composition**. If needed, click **Show library** and
   **Show inspector**.
2. In **Execution limits**, select **Execution profile → Collection processing**.
3. Work down the next table in order. Search for the stated palette item and
   click its **Add** button. Select the newly placed node.
4. Set **Local node ID** to the first column exactly; click outside the field
   to apply it. Then follow that row's field/type/mode action and every input
   source instruction. X/Y coordinates are optional layout values.
5. For a Record field, bind its record input before choosing **Field to
   extract**. For Make record, choose **Constructed record type** before
   entering its field bindings.



| Set Local node ID | Click / configure | Set these input sources | Optional X, Y |
| --- | --- | --- | --- |
| `c` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → wcet** | **value source** → **Input · item** | `0, 0` |
| `next` | Search **Add** → **Add** | **left source** → **Input · value**<br>**right source** → **c.result** | `340, 0` |

**Expected:** all **2 nodes** exist and every row's input controls have a
source. A red Unbound or Unresolved control still needs correction.

**Step 4 — Bind the public outputs and validate**

In the right inspector, scroll to **Public output bindings**. Set each named
output's source as follows:



| Public output control | Choose its source |
| --- | --- |
| **Output value source** | **next.result** |

Click **Validate composition**. Expect a notice beginning **Valid typed
composition**, with no validation issue list. This checks the graph's structure
and exact types; it does not by itself prove the mathematical result.



**Step 5 — Record the test status honestly**

This reference helper has **no supplied standalone definition case**. Do not
copy an observed output into Expected and call it independent verification.
You may enter a paper-derived helper example from the learning guide. Otherwise
record **structure validated; behavior awaiting parent tests**, then assemble
and test its calling public root ([C008](#component-c008), [C026](#component-c026), [C057](#component-c057)).

A zero-case test report is **Unverified**. Publishing this helper for parent
assembly does not change that status.


**Step 6 — Publish, export and stop this component lesson**

1. Click **File → Install bundle**. Expect **Exact bundle installed**.
2. Click **File → Export bundle**. Keep the downloaded JSON; optionally rename
   a saved copy to `C005-total-wcet-step.bundle.json`.
3. Record `C005 → practice.sdl.scheduling.project.total-wcet-step @ 1.0.0` and the actual exported root
   digest in your learning log. Do not copy the reference digest.
4. When a later table says **Add My C005**, search for your published display
   name and add that component. Do not import its bundle over the parent draft.

**Stop:** the required nodes, ports and output bindings are present; validation
succeeds; the helper is marked awaiting independent/parent tests; and your personal
bundle has been exported. Start the next component only after saving this one.

<a id="component-c006"></a>

### C006 · Describe preparation progress

Reference package: `sdl.scheduling.project.stage-result` @ `1.0.0`

A successful intermediate stage permits continuation; it is not yet a schedulability certificate. Capacity failures never become mathematical unsupported results.

Reference profile: `collections`. Exact Data contracts used: `P`, `A`.


**Step 1 — Open a blank calculation and name it**

1. In the full Calculation editor, click **File → New definition**. Keep an
   export of the previous component before replacing its draft.
2. Click **Contract → Definition identity & description**. Enter these values:

| Field | Enter |
| --- | --- |
| Namespaced ID | `practice.sdl.scheduling.project.stage-result` |
| Exact version | `1.0.0` |
| Display name | `My C006 · Describe preparation progress` |
| Author | Your own name |
| License | `MIT` |
| Design level | Component |
| Description | Explain the purpose stated immediately above in your own words |

**Expected:** the editor title identifies your personal component. The reference
package identity above is only a lookup key, not the ID to publish over.

**Step 2 — Enable its types and add its ports**

1. Click **File** and scroll inside the command panel to **Structured data &
   contracts**. Expand it. Click **Enable structured data** if it is shown.
2. In **Installed data contract**, select and **Embed data contract** for: **P** = `sdl.scheduling.project @ 1.0.0`; **A** = `sdl.scheduling.project.preparation @ 1.0.0`.
3. Confirm those contract names appear below the picker.

Click **Structure → Typed interface**. For **each row** below, click the named
**Add input** or **Add output** button, set **Port name**, then select the exact
**Port type**. Use the alias table above to identify each exact record contract.

| Click | Set Port name | Select Port type |
| --- | --- | --- |
| **Public inputs → Add input** | `valid` | `boolean` |
| **Public inputs → Add input** | `complete` | `boolean` |
| **Public inputs → Add input** | `failed` | `boolean` |
| **Public inputs → Add input** | `reason` | `string` |
| **Public outputs → Add output** | `proceed` | `boolean` |
| **Public outputs → Add output** | `result` | `P.PreparationResult` |

**Expected:** the interface lists **4 inputs** and **2 outputs** with the names
above. Fix missing/unresolved types before placing nodes.

**Step 3 — Place and configure every node**

1. Click **Behavior → Composition**. If needed, click **Show library** and
   **Show inspector**.
2. In **Execution limits**, select **Execution profile → Collection processing**.
3. Work down the next table in order. Search for the stated palette item and
   click its **Add** button. Select the newly placed node.
4. Set **Local node ID** to the first column exactly; click outside the field
   to apply it. Then follow that row's field/type/mode action and every input
   source instruction. X/Y coordinates are optional layout values.
5. For a Record field, bind its record input before choosing **Field to
   extract**. For Make record, choose **Constructed record type** before
   entering its field bindings.



| Set Local node ID | Click / configure | Set these input sources | Optional X, Y |
| --- | --- | --- | --- |
| `notFailed` | Search **Not** → **Add** | **value source** → **Input · failed** | `0, 0` |
| `proceed0` | Search **And** → **Add** | **left source** → **Input · valid**<br>**right source** → **Input · complete** | `340, 0` |
| `proceed1` | Search **And** → **Add** | **left source** → **proceed0.result**<br>**right source** → **notFailed.result** | `680, 0` |
| `validation` | Search **Select** → **Add** | **condition source** → **Input · valid**<br>**falseValue source** → **Typed literal**; string `invalid_input`<br>**trueValue source** → **Typed literal**; string `prepared` | `1020, 0` |
| `partition` | Search **Select** → **Add** | **condition source** → **Input · failed**<br>**falseValue source** → **validation.result**<br>**trueValue source** → **Typed literal**; string `partition_failed` | `0, 200` |
| `capacity` | Search **Select** → **Add** | **condition source** → **Input · complete**<br>**falseValue source** → **Typed literal**; string `inconclusive`<br>**trueValue source** → **partition.result** | `340, 200` |
| `terminal0` | Search **And** → **Add** | **left source** → **Input · valid**<br>**right source** → **Input · complete** | `680, 200` |
| `terminal1` | Search **And** → **Add** | **left source** → **terminal0.result**<br>**right source** → **Input · failed** | `1020, 200` |
| `code` | Search **Select** → **Add** | **condition source** → **terminal1.result**<br>**falseValue source** → **Typed literal**; integer `-1`<br>**trueValue source** → **Typed literal**; integer `1` | `0, 400` |
| `result` | Search **Make record** → **Add**; **Constructed record type → P.PreparationResult** first, then fill its fields | **complete source** → **terminal1.result**<br>**exitCode source** → **code.result**<br>**reason source** → **Input · reason**<br>**simulationRequired source** → **Typed literal**; Boolean **false**<br>**status source** → **capacity.result** | `340, 400` |

**Expected:** all **10 nodes** exist and every row's input controls have a
source. A red Unbound or Unresolved control still needs correction.

**Step 4 — Bind the public outputs and validate**

In the right inspector, scroll to **Public output bindings**. Set each named
output's source as follows:



| Public output control | Choose its source |
| --- | --- |
| **Output proceed source** | **proceed1.result** |
| **Output result source** | **result.result** |

Click **Validate composition**. Expect a notice beginning **Valid typed
composition**, with no validation issue list. This checks the graph's structure
and exact types; it does not by itself prove the mathematical result.



**Step 5 — Record the test status honestly**

This reference helper has **no supplied standalone definition case**. Do not
copy an observed output into Expected and call it independent verification.
You may enter a paper-derived helper example from the learning guide. Otherwise
record **structure validated; behavior awaiting parent tests**, then assemble
and test its calling public root ([C008](#component-c008), [C026](#component-c026), [C057](#component-c057)).

A zero-case test report is **Unverified**. Publishing this helper for parent
assembly does not change that status.


**Step 6 — Publish, export and stop this component lesson**

1. Click **File → Install bundle**. Expect **Exact bundle installed**.
2. Click **File → Export bundle**. Keep the downloaded JSON; optionally rename
   a saved copy to `C006-stage-result.bundle.json`.
3. Record `C006 → practice.sdl.scheduling.project.stage-result @ 1.0.0` and the actual exported root
   digest in your learning log. Do not copy the reference digest.
4. When a later table says **Add My C006**, search for your published display
   name and add that component. Do not import its bundle over the parent draft.

**Stop:** the required nodes, ports and output bindings are present; validation
succeeds; the helper is marked awaiting independent/parent tests; and your personal
bundle has been exported. Start the next component only after saving this one.

<a id="component-c007"></a>

### C007 · Certify zero work before partitioning

Reference package: `sdl.scheduling.project.validation-result` @ `1.0.0`

Only a complete valid traversal can establish the all-zero certificate. No utilization denominator or feasibility simulation is needed.

Reference profile: `collections`. Exact Data contracts used: `P`, `A`.


**Step 1 — Open a blank calculation and name it**

1. In the full Calculation editor, click **File → New definition**. Keep an
   export of the previous component before replacing its draft.
2. Click **Contract → Definition identity & description**. Enter these values:

| Field | Enter |
| --- | --- |
| Namespaced ID | `practice.sdl.scheduling.project.validation-result` |
| Exact version | `1.0.0` |
| Display name | `My C007 · Certify zero work before partitioning` |
| Author | Your own name |
| License | `MIT` |
| Design level | Component |
| Description | Explain the purpose stated immediately above in your own words |

**Expected:** the editor title identifies your personal component. The reference
package identity above is only a lookup key, not the ID to publish over.

**Step 2 — Enable its types and add its ports**

1. Click **File** and scroll inside the command panel to **Structured data &
   contracts**. Expand it. Click **Enable structured data** if it is shown.
2. In **Installed data contract**, select and **Embed data contract** for: **P** = `sdl.scheduling.project @ 1.0.0`; **A** = `sdl.scheduling.project.preparation @ 1.0.0`.
3. Confirm those contract names appear below the picker.

Click **Structure → Typed interface**. For **each row** below, click the named
**Add input** or **Add output** button, set **Port name**, then select the exact
**Port type**. Use the alias table above to identify each exact record contract.

| Click | Set Port name | Select Port type |
| --- | --- | --- |
| **Public inputs → Add input** | `valid` | `boolean` |
| **Public inputs → Add input** | `complete` | `boolean` |
| **Public inputs → Add input** | `totalWcet` | `integer` |
| **Public inputs → Add input** | `reason` | `string` |
| **Public outputs → Add output** | `proceed` | `boolean` |
| **Public outputs → Add output** | `result` | `P.PreparationResult` |
| **Public outputs → Add output** | `reason` | `string` |

**Expected:** the interface lists **4 inputs** and **3 outputs** with the names
above. Fix missing/unresolved types before placing nodes.

**Step 3 — Place and configure every node**

1. Click **Behavior → Composition**. If needed, click **Show library** and
   **Show inspector**.
2. In **Execution limits**, select **Execution profile → Collection processing**.
3. Work down the next table in order. Search for the stated palette item and
   click its **Add** button. Select the newly placed node.
4. Set **Local node ID** to the first column exactly; click outside the field
   to apply it. Then follow that row's field/type/mode action and every input
   source instruction. X/Y coordinates are optional layout values.
5. For a Record field, bind its record input before choosing **Field to
   extract**. For Make record, choose **Constructed record type** before
   entering its field bindings.



| Set Local node ID | Click / configure | Set these input sources | Optional X, Y |
| --- | --- | --- | --- |
| `ordinary` | Search **My C006** → **Add**; use [your C006](#component-c006); **Execution mode → Once** | **complete source** → **Input · complete**<br>**failed source** → **Typed literal**; Boolean **false**<br>**reason source** → **Input · reason**<br>**valid source** → **Input · valid** | `0, 0` |
| `zero` | Search **Equal** → **Add** | **left source** → **Input · totalWcet**<br>**right source** → **Typed literal**; integer `0` | `340, 0` |
| `zeroProof0` | Search **And** → **Add** | **left source** → **zero.result**<br>**right source** → **Input · valid** | `680, 0` |
| `zeroProof1` | Search **And** → **Add** | **left source** → **zeroProof0.result**<br>**right source** → **Input · complete** | `1020, 0` |
| `certificate` | Search **Make record** → **Add**; **Constructed record type → P.PreparationResult** first, then fill its fields | **complete source** → **Typed literal**; Boolean **true**<br>**exitCode source** → **Typed literal**; integer `0`<br>**reason source** → **Typed literal**; string `zero_work`<br>**simulationRequired source** → **Typed literal**; Boolean **false**<br>**status source** → **Typed literal**; string `schedulable` | `0, 200` |
| `result` | Search **Select** → **Add** | **condition source** → **zeroProof1.result**<br>**falseValue source** → **ordinary.result**<br>**trueValue source** → **certificate.result** | `340, 200` |
| `notZero` | Search **Not** → **Add** | **value source** → **zeroProof1.result** | `680, 200` |
| `proceed` | Search **And** → **Add** | **left source** → **ordinary.proceed**<br>**right source** → **notZero.result** | `1020, 200` |
| `reason` | Search **Select** → **Add** | **condition source** → **zeroProof1.result**<br>**falseValue source** → **Input · reason**<br>**trueValue source** → **Typed literal**; string `zero_work` | `0, 400` |

**Expected:** all **9 nodes** exist and every row's input controls have a
source. A red Unbound or Unresolved control still needs correction.

**Step 4 — Bind the public outputs and validate**

In the right inspector, scroll to **Public output bindings**. Set each named
output's source as follows:



| Public output control | Choose its source |
| --- | --- |
| **Output proceed source** | **proceed.result** |
| **Output reason source** | **reason.result** |
| **Output result source** | **result.result** |

Click **Validate composition**. Expect a notice beginning **Valid typed
composition**, with no validation issue list. This checks the graph's structure
and exact types; it does not by itself prove the mathematical result.



**Step 5 — Record the test status honestly**

This reference helper has **no supplied standalone definition case**. Do not
copy an observed output into Expected and call it independent verification.
You may enter a paper-derived helper example from the learning guide. Otherwise
record **structure validated; behavior awaiting parent tests**, then assemble
and test its calling public root ([C008](#component-c008), [C026](#component-c026), [C057](#component-c057)).

A zero-case test report is **Unverified**. Publishing this helper for parent
assembly does not change that status.


**Step 6 — Publish, export and stop this component lesson**

1. Click **File → Install bundle**. Expect **Exact bundle installed**.
2. Click **File → Export bundle**. Keep the downloaded JSON; optionally rename
   a saved copy to `C007-validation-result.bundle.json`.
3. Record `C007 → practice.sdl.scheduling.project.validation-result @ 1.0.0` and the actual exported root
   digest in your learning log. Do not copy the reference digest.
4. When a later table says **Add My C007**, search for your published display
   name and add that component. Do not import its bundle over the parent draft.

**Stop:** the required nodes, ports and output bindings are present; validation
succeeds; the helper is marked awaiting independent/parent tests; and your personal
bundle has been exported. Start the next component only after saving this one.

<a id="component-c008"></a>

### C008 · Validate scheduling project request

Reference package: `sdl.scheduling.project.validate` @ `1.0.0`

Semantic validation supports nonnegative offsets/WCET, positive deadlines/periods, exact unique identities, any positive safe-integer requested core count and all three policies. The bounded example accepts 16 tasks and timing parameters <=1000000. All-zero work is certified before any unnecessary hyperperiod calculation.

Reference profile: `collections`. Exact Data contracts used: `P`, `A`.


**Step 1 — Open a blank calculation and name it**

1. In the full Calculation editor, click **File → New definition**. Keep an
   export of the previous component before replacing its draft.
2. Click **Contract → Definition identity & description**. Enter these values:

| Field | Enter |
| --- | --- |
| Namespaced ID | `practice.sdl.scheduling.project.validate` |
| Exact version | `1.0.0` |
| Display name | `My C008 · Validate scheduling project request` |
| Author | Your own name |
| License | `MIT` |
| Design level | Component |
| Description | Explain the purpose stated immediately above in your own words |

**Expected:** the editor title identifies your personal component. The reference
package identity above is only a lookup key, not the ID to publish over.

**Step 2 — Enable its types and add its ports**

1. Click **File** and scroll inside the command panel to **Structured data &
   contracts**. Expand it. Click **Enable structured data** if it is shown.
2. In **Installed data contract**, select and **Embed data contract** for: **P** = `sdl.scheduling.project @ 1.0.0`; **A** = `sdl.scheduling.project.preparation @ 1.0.0`.
3. Confirm those contract names appear below the picker.

Click **Structure → Typed interface**. For **each row** below, click the named
**Add input** or **Add output** button, set **Port name**, then select the exact
**Port type**. **P.Task** means the Task record from P, not a collection;
**collection&lt;P.Task&gt;** means its record collection.

| Click | Set Port name | Select Port type |
| --- | --- | --- |
| **Public inputs → Add input** | `tasks` | `collection<P.Task>` |
| **Public inputs → Add input** | `request` | `P.Request` |
| **Public outputs → Add output** | `valid` | `boolean` |
| **Public outputs → Add output** | `complete` | `boolean` |
| **Public outputs → Add output** | `reason` | `string` |
| **Public outputs → Add output** | `taskCount` | `integer` |
| **Public outputs → Add output** | `proceed` | `boolean` |
| **Public outputs → Add output** | `result` | `P.PreparationResult` |

**Expected:** the interface lists **2 inputs** and **6 outputs** with the names
above. Fix missing/unresolved types before placing nodes.

**Step 3 — Place and configure every node**

1. Click **Behavior → Composition**. If needed, click **Show library** and
   **Show inspector**.
2. In **Execution limits**, select **Execution profile → Collection processing**.
3. Work down the next table in order. Search for the stated palette item and
   click its **Add** button. Select the newly placed node.
4. Set **Local node ID** to the first column exactly; click outside the field
   to apply it. Then follow that row's field/type/mode action and every input
   source instruction. X/Y coordinates are optional layout values.
5. For a Record field, bind its record input before choosing **Field to
   extract**. For Make record, choose **Constructed record type** before
   entering its field bindings.



| Set Local node ID | Click / configure | Set these input sources | Optional X, Y |
| --- | --- | --- | --- |
| `count` | Search **Collection count** → **Add** | **values source** → **Input · tasks** | `0, 0` |
| `nonempty` | Search **Less than** → **Add** | **left source** → **Typed literal**; integer `0`<br>**right source** → **count.result** | `340, 0` |
| `validate` | Search **My C003** → **Add**; use [your C003](#component-c003); **Execution mode → Fold collection**; **Maximum iterations → 16**; **Iteration evidence → Summary only** | **count source** → **count.result**<br>**tasks source** → **Input · tasks**<br>**value source** → **Typed literal**; enter [L002](#literal-l002) using the literal-entry instructions above<br>**values source** → **Input · tasks** | `680, 0` |
| `semantic` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → valid** | **value source** → **validate.result** | `1020, 0` |
| `bounded` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → bounded** | **value source** → **validate.result** | `0, 200` |
| `algorithm` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → algorithm** | **value source** → **Input · request** | `340, 200` |
| `heuristic` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → heuristic** | **value source** → **Input · request** | `680, 200` |
| `sort` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → sortOrder** | **value source** → **Input · request** | `1020, 200` |
| `cores` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → coreCount** | **value source** → **Input · request** | `0, 400` |
| `request` | Search **My C004** → **Add**; use [your C004](#component-c004); **Execution mode → Once** | **algorithm source** → **algorithm.result**<br>**coreCount source** → **cores.result**<br>**heuristic source** → **heuristic.result**<br>**sortOrder source** → **sort.result** | `340, 400` |
| `valid0` | Search **And** → **Add** | **left source** → **semantic.result**<br>**right source** → **nonempty.result** | `680, 400` |
| `valid1` | Search **And** → **Add** | **left source** → **valid0.result**<br>**right source** → **request.valid** | `1020, 400` |
| `complete0` | Search **And** → **Add** | **left source** → **validate.completed**<br>**right source** → **bounded.result** | `0, 600` |
| `complete1` | Search **And** → **Add** | **left source** → **complete0.result**<br>**right source** → **request.bounded** | `340, 600` |
| `semanticReason` | Search **Select** → **Add** | **condition source** → **valid1.result**<br>**falseValue source** → **Typed literal**; string `invalid_input`<br>**trueValue source** → **Typed literal**; string `valid` | `680, 600` |
| `reason` | Search **Select** → **Add** | **condition source** → **complete1.result**<br>**falseValue source** → **Typed literal**; string `preparation_capacity_exceeded`<br>**trueValue source** → **semanticReason.result** | `1020, 600` |
| `admitted0` | Search **And** → **Add** | **left source** → **valid1.result**<br>**right source** → **complete1.result** | `0, 800` |
| `safeTasks` | Search **Select** → **Add** | **condition source** → **admitted0.result**<br>**falseValue source** → **Typed literal**; exact **collection<P.Task>**; leave **0 records**<br>**trueValue source** → **Input · tasks** | `340, 800` |
| `work` | Search **My C005** → **Add**; use [your C005](#component-c005); **Execution mode → Fold collection**; **Maximum iterations → 16**; **Iteration evidence → Summary only** | **value source** → **Typed literal**; integer `0`<br>**values source** → **safeTasks.result** | `680, 800` |
| `result` | Search **My C007** → **Add**; use [your C007](#component-c007); **Execution mode → Once** | **complete source** → **complete1.result**<br>**reason source** → **reason.result**<br>**totalWcet source** → **work.result**<br>**valid source** → **valid1.result** | `1020, 800` |

**Expected:** all **20 nodes** exist and every row's input controls have a
source. A red Unbound or Unresolved control still needs correction.

**Step 4 — Bind the public outputs and validate**

In the right inspector, scroll to **Public output bindings**. Set each named
output's source as follows:



| Public output control | Choose its source |
| --- | --- |
| **Output complete source** | **complete1.result** |
| **Output proceed source** | **result.proceed** |
| **Output reason source** | **result.reason** |
| **Output result source** | **result.result** |
| **Output taskCount source** | **count.result** |
| **Output valid source** | **valid1.result** |

Click **Validate composition**. Expect a notice beginning **Valid typed
composition**, with no validation issue list. This checks the graph's structure
and exact types; it does not by itself prove the mathematical result.



**Step 5 — Enter and run its 3 independent definition cases**

1. Click **Execution → Evaluate & test**.
2. Click **Add test case** for the first numbered case below. Set **Test name**
   to that case's title.
3. For each Input row, fill **Test input PORT**. For each Expected row, fill
   **Expected PORT**. Enter every declared field and preserve the exact record
   type; use the linked literal's field list for structured values.
4. Repeat **Add test case** for the remaining cases. **Selected test** lets you
   return to a case; the interface has no Duplicate test case button.
5. Click **Run definition tests**. Expect all **3 cases** to pass. Stop and
   inspect a failed output before installing this version.

The following values were supplied independently in the reference; they are
not copied from an evaluation of the graph you have just built.

Native definition cases (complete public inputs and expected outputs):

**1. Valid task records and request**

| Direction | Port | Value |
| --- | --- | --- |
| Input | `request` | [L003](#literal-l003) |
| Input | `tasks` | [L004](#literal-l004) |
| Expected | `complete` | `true` |
| Expected | `proceed` | `true` |
| Expected | `reason` | `"valid"` |
| Expected | `result` | [L005](#literal-l005) |
| Expected | `taskCount` | `2` |
| Expected | `valid` | `true` |


**2. A zero period is invalid without dividing**

| Direction | Port | Value |
| --- | --- | --- |
| Input | `request` | [L003](#literal-l003) |
| Input | `tasks` | [L006](#literal-l006) |
| Expected | `complete` | `true` |
| Expected | `proceed` | `false` |
| Expected | `reason` | `"invalid_input"` |
| Expected | `result` | [L007](#literal-l007) |
| Expected | `taskCount` | `1` |
| Expected | `valid` | `false` |


**3. A resource bound is inconclusive**

| Direction | Port | Value |
| --- | --- | --- |
| Input | `request` | [L003](#literal-l003) |
| Input | `tasks` | [L008](#literal-l008) |
| Expected | `complete` | `false` |
| Expected | `proceed` | `false` |
| Expected | `reason` | `"preparation_capacity_exceeded"` |
| Expected | `result` | [L009](#literal-l009) |
| Expected | `taskCount` | `1` |
| Expected | `valid` | `true` |


**Step 6 — Publish, export and stop this component lesson**

1. Click **File → Install bundle**. Expect **Exact bundle installed**.
2. Click **File → Export bundle**. Keep the downloaded JSON; optionally rename
   a saved copy to `C008-validate.bundle.json`.
3. Record `C008 → practice.sdl.scheduling.project.validate @ 1.0.0` and the actual exported root
   digest in your learning log. Do not copy the reference digest.
4. When a later table says **Add My C008**, search for your published display
   name and add that component. Do not import its bundle over the parent draft.

**Stop:** the required nodes, ports and output bindings are present; validation
succeeds; all 3 supplied cases pass; and your personal
bundle has been exported. Start the next component only after saving this one.

<a id="component-c009"></a>

### C009 · Euclidean GCD step

Reference package: `sdl.scheduling.project.gcd-step` @ `1.0.0`

Guarded integer remainder, including an already finished accumulator.

Reference profile: `collections`. Exact Data contracts used: `P`, `A`.


**Step 1 — Open a blank calculation and name it**

1. In the full Calculation editor, click **File → New definition**. Keep an
   export of the previous component before replacing its draft.
2. Click **Contract → Definition identity & description**. Enter these values:

| Field | Enter |
| --- | --- |
| Namespaced ID | `practice.sdl.scheduling.project.gcd-step` |
| Exact version | `1.0.0` |
| Display name | `My C009 · Euclidean GCD step` |
| Author | Your own name |
| License | `MIT` |
| Design level | Component |
| Description | Explain the purpose stated immediately above in your own words |

**Expected:** the editor title identifies your personal component. The reference
package identity above is only a lookup key, not the ID to publish over.

**Step 2 — Enable its types and add its ports**

1. Click **File** and scroll inside the command panel to **Structured data &
   contracts**. Expand it. Click **Enable structured data** if it is shown.
2. In **Installed data contract**, select and **Embed data contract** for: **P** = `sdl.scheduling.project @ 1.0.0`; **A** = `sdl.scheduling.project.preparation @ 1.0.0`.
3. Confirm those contract names appear below the picker.

Click **Structure → Typed interface**. For **each row** below, click the named
**Add input** or **Add output** button, set **Port name**, then select the exact
**Port type**. Use the alias table above to identify each exact record contract.

| Click | Set Port name | Select Port type |
| --- | --- | --- |
| **Public inputs → Add input** | `value` | `A.GcdPair` |
| **Public outputs → Add output** | `value` | `A.GcdPair` |
| **Public outputs → Add output** | `done` | `boolean` |

**Expected:** the interface lists **1 inputs** and **2 outputs** with the names
above. Fix missing/unresolved types before placing nodes.

**Step 3 — Place and configure every node**

1. Click **Behavior → Composition**. If needed, click **Show library** and
   **Show inspector**.
2. In **Execution limits**, select **Execution profile → Collection processing**.
3. Work down the next table in order. Search for the stated palette item and
   click its **Add** button. Select the newly placed node.
4. Set **Local node ID** to the first column exactly; click outside the field
   to apply it. Then follow that row's field/type/mode action and every input
   source instruction. X/Y coordinates are optional layout values.
5. For a Record field, bind its record input before choosing **Field to
   extract**. For Make record, choose **Constructed record type** before
   entering its field bindings.



| Set Local node ID | Click / configure | Set these input sources | Optional X, Y |
| --- | --- | --- | --- |
| `a` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → a** | **value source** → **Input · value** | `0, 0` |
| `b` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → b** | **value source** → **Input · value** | `340, 0` |
| `zero` | Search **Equal** → **Add** | **left source** → **b.result**<br>**right source** → **Typed literal**; integer `0` | `680, 0` |
| `safe` | Search **Select** → **Add** | **condition source** → **zero.result**<br>**falseValue source** → **b.result**<br>**trueValue source** → **Typed literal**; integer `1` | `1020, 0` |
| `quotient` | Search **Integer divide** → **Add** | **left source** → **a.result**<br>**right source** → **safe.result** | `0, 200` |
| `product` | Search **Multiply** → **Add** | **left source** → **quotient.result**<br>**right source** → **safe.result** | `340, 200` |
| `remainder` | Search **Subtract** → **Add** | **left source** → **a.result**<br>**right source** → **product.result** | `680, 200` |
| `nextA` | Search **Select** → **Add** | **condition source** → **zero.result**<br>**falseValue source** → **b.result**<br>**trueValue source** → **a.result** | `1020, 200` |
| `nextB` | Search **Select** → **Add** | **condition source** → **zero.result**<br>**falseValue source** → **remainder.result**<br>**trueValue source** → **Typed literal**; integer `0` | `0, 400` |
| `next` | Search **Make record** → **Add**; **Constructed record type → A.GcdPair** first, then fill its fields | **a source** → **nextA.result**<br>**b source** → **nextB.result** | `340, 400` |
| `done` | Search **Equal** → **Add** | **left source** → **nextB.result**<br>**right source** → **Typed literal**; integer `0` | `680, 400` |

**Expected:** all **11 nodes** exist and every row's input controls have a
source. A red Unbound or Unresolved control still needs correction.

**Step 4 — Bind the public outputs and validate**

In the right inspector, scroll to **Public output bindings**. Set each named
output's source as follows:



| Public output control | Choose its source |
| --- | --- |
| **Output done source** | **done.result** |
| **Output value source** | **next.result** |

Click **Validate composition**. Expect a notice beginning **Valid typed
composition**, with no validation issue list. This checks the graph's structure
and exact types; it does not by itself prove the mathematical result.



**Step 5 — Record the test status honestly**

This reference helper has **no supplied standalone definition case**. Do not
copy an observed output into Expected and call it independent verification.
You may enter a paper-derived helper example from the learning guide. Otherwise
record **structure validated; behavior awaiting parent tests**, then assemble
and test its calling public root ([C026](#component-c026), [C057](#component-c057)).

A zero-case test report is **Unverified**. Publishing this helper for parent
assembly does not change that status.


**Step 6 — Publish, export and stop this component lesson**

1. Click **File → Install bundle**. Expect **Exact bundle installed**.
2. Click **File → Export bundle**. Keep the downloaded JSON; optionally rename
   a saved copy to `C009-gcd-step.bundle.json`.
3. Record `C009 → practice.sdl.scheduling.project.gcd-step @ 1.0.0` and the actual exported root
   digest in your learning log. Do not copy the reference digest.
4. When a later table says **Add My C009**, search for your published display
   name and add that component. Do not import its bundle over the parent draft.

**Stop:** the required nodes, ports and output bindings are present; validation
succeeds; the helper is marked awaiting independent/parent tests; and your personal
bundle has been exported. Start the next component only after saving this one.

<a id="component-c010"></a>

### C010 · Checked hyperperiod fold step

Reference package: `sdl.scheduling.project.lcm-step` @ `1.0.0`

Divides before multiplication; exceeding the explicit safe common-denominator capacity is inconclusive, never unsupported mathematics.

Reference profile: `collections`. Exact Data contracts used: `P`, `A`.


**Step 1 — Open a blank calculation and name it**

1. In the full Calculation editor, click **File → New definition**. Keep an
   export of the previous component before replacing its draft.
2. Click **Contract → Definition identity & description**. Enter these values:

| Field | Enter |
| --- | --- |
| Namespaced ID | `practice.sdl.scheduling.project.lcm-step` |
| Exact version | `1.0.0` |
| Display name | `My C010 · Checked hyperperiod fold step` |
| Author | Your own name |
| License | `MIT` |
| Design level | Component |
| Description | Explain the purpose stated immediately above in your own words |

**Expected:** the editor title identifies your personal component. The reference
package identity above is only a lookup key, not the ID to publish over.

**Step 2 — Enable its types and add its ports**

1. Click **File** and scroll inside the command panel to **Structured data &
   contracts**. Expand it. Click **Enable structured data** if it is shown.
2. In **Installed data contract**, select and **Embed data contract** for: **P** = `sdl.scheduling.project @ 1.0.0`; **A** = `sdl.scheduling.project.preparation @ 1.0.0`.
3. Confirm those contract names appear below the picker.

Click **Structure → Typed interface**. For **each row** below, click the named
**Add input** or **Add output** button, set **Port name**, then select the exact
**Port type**. **P.Task** means the Task record from P, not a collection;
**collection&lt;P.Task&gt;** means its record collection.

| Click | Set Port name | Select Port type |
| --- | --- | --- |
| **Public inputs → Add input** | `value` | `A.LcmState` |
| **Public inputs → Add input** | `item` | `P.Task` |
| **Public outputs → Add output** | `value` | `A.LcmState` |

**Expected:** the interface lists **2 inputs** and **1 outputs** with the names
above. Fix missing/unresolved types before placing nodes.

**Step 3 — Place and configure every node**

1. Click **Behavior → Composition**. If needed, click **Show library** and
   **Show inspector**.
2. In **Execution limits**, select **Execution profile → Collection processing**.
3. Work down the next table in order. Search for the stated palette item and
   click its **Add** button. Select the newly placed node.
4. Set **Local node ID** to the first column exactly; click outside the field
   to apply it. Then follow that row's field/type/mode action and every input
   source instruction. X/Y coordinates are optional layout values.
5. For a Record field, bind its record input before choosing **Field to
   extract**. For Make record, choose **Constructed record type** before
   entering its field bindings.



| Set Local node ID | Click / configure | Set these input sources | Optional X, Y |
| --- | --- | --- | --- |
| `h` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → h** | **value source** → **Input · value** | `0, 0` |
| `oldComplete` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → complete** | **value source** → **Input · value** | `340, 0` |
| `period` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → period** | **value source** → **Input · item** | `680, 0` |
| `pair` | Search **Make record** → **Add**; **Constructed record type → A.GcdPair** first, then fill its fields | **a source** → **h.result**<br>**b source** → **period.result** | `1020, 0` |
| `gcd` | Search **My C009** → **Add**; use [your C009](#component-c009); **Execution mode → Repeat until done**; **Maximum iterations → 32**; **Iteration evidence → Summary only** | **value source** → **pair.result** | `0, 200` |
| `divisor` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → a** | **value source** → **gcd.result** | `340, 200` |
| `positive` | Search **Less than** → **Add** | **left source** → **Typed literal**; integer `0`<br>**right source** → **divisor.result** | `680, 200` |
| `safeDivisor` | Search **Select** → **Add** | **condition source** → **positive.result**<br>**falseValue source** → **Typed literal**; integer `1`<br>**trueValue source** → **divisor.result** | `1020, 200` |
| `unit` | Search **Integer divide** → **Add** | **left source** → **h.result**<br>**right source** → **safeDivisor.result** | `0, 400` |
| `capacity` | Search **Integer divide** → **Add** | **left source** → **Typed literal**; integer `562949953`<br>**right source** → **unit.result** | `340, 400` |
| `fits` | Search **Less or equal** → **Add** | **left source** → **period.result**<br>**right source** → **capacity.result** | `680, 400` |
| `safePeriod` | Search **Select** → **Add** | **condition source** → **fits.result**<br>**falseValue source** → **Typed literal**; integer `1`<br>**trueValue source** → **period.result** | `1020, 400` |
| `product` | Search **Multiply** → **Add** | **left source** → **unit.result**<br>**right source** → **safePeriod.result** | `0, 600` |
| `complete0` | Search **And** → **Add** | **left source** → **oldComplete.result**<br>**right source** → **positive.result** | `340, 600` |
| `complete1` | Search **And** → **Add** | **left source** → **complete0.result**<br>**right source** → **gcd.completed** | `680, 600` |
| `complete2` | Search **And** → **Add** | **left source** → **complete1.result**<br>**right source** → **fits.result** | `1020, 600` |
| `nextH` | Search **Select** → **Add** | **condition source** → **complete2.result**<br>**falseValue source** → **Typed literal**; integer `1`<br>**trueValue source** → **product.result** | `0, 800` |
| `next` | Search **Make record** → **Add**; **Constructed record type → A.LcmState** first, then fill its fields | **complete source** → **complete2.result**<br>**h source** → **nextH.result** | `340, 800` |

**Expected:** all **18 nodes** exist and every row's input controls have a
source. A red Unbound or Unresolved control still needs correction.

**Step 4 — Bind the public outputs and validate**

In the right inspector, scroll to **Public output bindings**. Set each named
output's source as follows:



| Public output control | Choose its source |
| --- | --- |
| **Output value source** | **next.result** |

Click **Validate composition**. Expect a notice beginning **Valid typed
composition**, with no validation issue list. This checks the graph's structure
and exact types; it does not by itself prove the mathematical result.



**Step 5 — Record the test status honestly**

This reference helper has **no supplied standalone definition case**. Do not
copy an observed output into Expected and call it independent verification.
You may enter a paper-derived helper example from the learning guide. Otherwise
record **structure validated; behavior awaiting parent tests**, then assemble
and test its calling public root ([C026](#component-c026), [C057](#component-c057)).

A zero-case test report is **Unverified**. Publishing this helper for parent
assembly does not change that status.


**Step 6 — Publish, export and stop this component lesson**

1. Click **File → Install bundle**. Expect **Exact bundle installed**.
2. Click **File → Export bundle**. Keep the downloaded JSON; optionally rename
   a saved copy to `C010-lcm-step.bundle.json`.
3. Record `C010 → practice.sdl.scheduling.project.lcm-step @ 1.0.0` and the actual exported root
   digest in your learning log. Do not copy the reference digest.
4. When a later table says **Add My C010**, search for your published display
   name and add that component. Do not import its bundle over the parent draft.

**Stop:** the required nodes, ports and output bindings are present; validation
succeeds; the helper is marked awaiting independent/parent tests; and your personal
bundle has been exported. Start the next component only after saving this one.

<a id="component-c011"></a>

### C011 · Exact stable utilization comparator

Reference package: `sdl.scheduling.project.utilization-before` @ `1.0.0`

Cross products avoid rounded utilization. Original input row breaks ties.

Reference profile: `collections`. Exact Data contracts used: `P`, `A`.


**Step 1 — Open a blank calculation and name it**

1. In the full Calculation editor, click **File → New definition**. Keep an
   export of the previous component before replacing its draft.
2. Click **Contract → Definition identity & description**. Enter these values:

| Field | Enter |
| --- | --- |
| Namespaced ID | `practice.sdl.scheduling.project.utilization-before` |
| Exact version | `1.0.0` |
| Display name | `My C011 · Exact stable utilization comparator` |
| Author | Your own name |
| License | `MIT` |
| Design level | Component |
| Description | Explain the purpose stated immediately above in your own words |

**Expected:** the editor title identifies your personal component. The reference
package identity above is only a lookup key, not the ID to publish over.

**Step 2 — Enable its types and add its ports**

1. Click **File** and scroll inside the command panel to **Structured data &
   contracts**. Expand it. Click **Enable structured data** if it is shown.
2. In **Installed data contract**, select and **Embed data contract** for: **P** = `sdl.scheduling.project @ 1.0.0`; **A** = `sdl.scheduling.project.preparation @ 1.0.0`.
3. Confirm those contract names appear below the picker.

Click **Structure → Typed interface**. For **each row** below, click the named
**Add input** or **Add output** button, set **Port name**, then select the exact
**Port type**. **P.Task** means the Task record from P, not a collection;
**collection&lt;P.Task&gt;** means its record collection.

| Click | Set Port name | Select Port type |
| --- | --- | --- |
| **Public inputs → Add input** | `left` | `P.Task` |
| **Public inputs → Add input** | `right` | `P.Task` |
| **Public inputs → Add input** | `sortOrder` | `string` |
| **Public outputs → Add output** | `before` | `boolean` |

**Expected:** the interface lists **3 inputs** and **1 outputs** with the names
above. Fix missing/unresolved types before placing nodes.

**Step 3 — Place and configure every node**

1. Click **Behavior → Composition**. If needed, click **Show library** and
   **Show inspector**.
2. In **Execution limits**, select **Execution profile → Collection processing**.
3. Work down the next table in order. Search for the stated palette item and
   click its **Add** button. Select the newly placed node.
4. Set **Local node ID** to the first column exactly; click outside the field
   to apply it. Then follow that row's field/type/mode action and every input
   source instruction. X/Y coordinates are optional layout values.
5. For a Record field, bind its record input before choosing **Field to
   extract**. For Make record, choose **Constructed record type** before
   entering its field bindings.



| Set Local node ID | Click / configure | Set these input sources | Optional X, Y |
| --- | --- | --- | --- |
| `lc` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → wcet** | **value source** → **Input · left** | `0, 0` |
| `lt` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → period** | **value source** → **Input · left** | `340, 0` |
| `lo` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → order** | **value source** → **Input · left** | `680, 0` |
| `rc` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → wcet** | **value source** → **Input · right** | `1020, 0` |
| `rt` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → period** | **value source** → **Input · right** | `0, 200` |
| `ro` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → order** | **value source** → **Input · right** | `340, 200` |
| `leftUnits` | Search **Multiply** → **Add** | **left source** → **lc.result**<br>**right source** → **rt.result** | `680, 200` |
| `rightUnits` | Search **Multiply** → **Add** | **left source** → **rc.result**<br>**right source** → **lt.result** | `1020, 200` |
| `less` | Search **Less than** → **Add** | **left source** → **leftUnits.result**<br>**right source** → **rightUnits.result** | `0, 400` |
| `more` | Search **Less than** → **Add** | **left source** → **rightUnits.result**<br>**right source** → **leftUnits.result** | `340, 400` |
| `equal` | Search **Equal** → **Add** | **left source** → **leftUnits.result**<br>**right source** → **rightUnits.result** | `680, 400` |
| `earlier` | Search **Less than** → **Add** | **left source** → **lo.result**<br>**right source** → **ro.result** | `1020, 400` |
| `tie` | Search **And** → **Add** | **left source** → **equal.result**<br>**right source** → **earlier.result** | `0, 600` |
| `du` | Search **Equal** → **Add** | **left source** → **Input · sortOrder**<br>**right source** → **Typed literal**; string `DU` | `340, 600` |
| `primary` | Search **Select** → **Add** | **condition source** → **du.result**<br>**falseValue source** → **less.result**<br>**trueValue source** → **more.result** | `680, 600` |
| `before` | Search **Or** → **Add** | **left source** → **primary.result**<br>**right source** → **tie.result** | `1020, 600` |

**Expected:** all **16 nodes** exist and every row's input controls have a
source. A red Unbound or Unresolved control still needs correction.

**Step 4 — Bind the public outputs and validate**

In the right inspector, scroll to **Public output bindings**. Set each named
output's source as follows:



| Public output control | Choose its source |
| --- | --- |
| **Output before source** | **before.result** |

Click **Validate composition**. Expect a notice beginning **Valid typed
composition**, with no validation issue list. This checks the graph's structure
and exact types; it does not by itself prove the mathematical result.



**Step 5 — Record the test status honestly**

This reference helper has **no supplied standalone definition case**. Do not
copy an observed output into Expected and call it independent verification.
You may enter a paper-derived helper example from the learning guide. Otherwise
record **structure validated; behavior awaiting parent tests**, then assemble
and test its calling public root ([C026](#component-c026)).

A zero-case test report is **Unverified**. Publishing this helper for parent
assembly does not change that status.


**Step 6 — Publish, export and stop this component lesson**

1. Click **File → Install bundle**. Expect **Exact bundle installed**.
2. Click **File → Export bundle**. Keep the downloaded JSON; optionally rename
   a saved copy to `C011-utilization-before.bundle.json`.
3. Record `C011 → practice.sdl.scheduling.project.utilization-before @ 1.0.0` and the actual exported root
   digest in your learning log. Do not copy the reference digest.
4. When a later table says **Add My C011**, search for your published display
   name and add that component. Do not import its bundle over the parent draft.

**Stop:** the required nodes, ports and output bindings are present; validation
succeeds; the helper is marked awaiting independent/parent tests; and your personal
bundle has been exported. Start the next component only after saving this one.

<a id="component-c012"></a>

### C012 · Count preceding utilization ranks

Reference package: `sdl.scheduling.project.rank-count-step` @ `1.0.0`

Counts tasks that precede this target under the exact requested utilization order.

Reference profile: `collections`. Exact Data contracts used: `P`, `A`.


**Step 1 — Open a blank calculation and name it**

1. In the full Calculation editor, click **File → New definition**. Keep an
   export of the previous component before replacing its draft.
2. Click **Contract → Definition identity & description**. Enter these values:

| Field | Enter |
| --- | --- |
| Namespaced ID | `practice.sdl.scheduling.project.rank-count-step` |
| Exact version | `1.0.0` |
| Display name | `My C012 · Count preceding utilization ranks` |
| Author | Your own name |
| License | `MIT` |
| Design level | Component |
| Description | Explain the purpose stated immediately above in your own words |

**Expected:** the editor title identifies your personal component. The reference
package identity above is only a lookup key, not the ID to publish over.

**Step 2 — Enable its types and add its ports**

1. Click **File** and scroll inside the command panel to **Structured data &
   contracts**. Expand it. Click **Enable structured data** if it is shown.
2. In **Installed data contract**, select and **Embed data contract** for: **P** = `sdl.scheduling.project @ 1.0.0`; **A** = `sdl.scheduling.project.preparation @ 1.0.0`.
3. Confirm those contract names appear below the picker.

Click **Structure → Typed interface**. For **each row** below, click the named
**Add input** or **Add output** button, set **Port name**, then select the exact
**Port type**. **P.Task** means the Task record from P, not a collection;
**collection&lt;P.Task&gt;** means its record collection.

| Click | Set Port name | Select Port type |
| --- | --- | --- |
| **Public inputs → Add input** | `value` | `integer` |
| **Public inputs → Add input** | `item` | `P.Task` |
| **Public inputs → Add input** | `target` | `P.Task` |
| **Public inputs → Add input** | `sortOrder` | `string` |
| **Public outputs → Add output** | `value` | `integer` |

**Expected:** the interface lists **4 inputs** and **1 outputs** with the names
above. Fix missing/unresolved types before placing nodes.

**Step 3 — Place and configure every node**

1. Click **Behavior → Composition**. If needed, click **Show library** and
   **Show inspector**.
2. In **Execution limits**, select **Execution profile → Collection processing**.
3. Work down the next table in order. Search for the stated palette item and
   click its **Add** button. Select the newly placed node.
4. Set **Local node ID** to the first column exactly; click outside the field
   to apply it. Then follow that row's field/type/mode action and every input
   source instruction. X/Y coordinates are optional layout values.
5. For a Record field, bind its record input before choosing **Field to
   extract**. For Make record, choose **Constructed record type** before
   entering its field bindings.



| Set Local node ID | Click / configure | Set these input sources | Optional X, Y |
| --- | --- | --- | --- |
| `compare` | Search **My C011** → **Add**; use [your C011](#component-c011); **Execution mode → Once** | **left source** → **Input · item**<br>**right source** → **Input · target**<br>**sortOrder source** → **Input · sortOrder** | `0, 0` |
| `delta` | Search **Select** → **Add** | **condition source** → **compare.before**<br>**falseValue source** → **Typed literal**; integer `0`<br>**trueValue source** → **Typed literal**; integer `1` | `340, 0` |
| `next` | Search **Add** → **Add** | **left source** → **Input · value**<br>**right source** → **delta.result** | `680, 0` |

**Expected:** all **3 nodes** exist and every row's input controls have a
source. A red Unbound or Unresolved control still needs correction.

**Step 4 — Bind the public outputs and validate**

In the right inspector, scroll to **Public output bindings**. Set each named
output's source as follows:



| Public output control | Choose its source |
| --- | --- |
| **Output value source** | **next.result** |

Click **Validate composition**. Expect a notice beginning **Valid typed
composition**, with no validation issue list. This checks the graph's structure
and exact types; it does not by itself prove the mathematical result.



**Step 5 — Record the test status honestly**

This reference helper has **no supplied standalone definition case**. Do not
copy an observed output into Expected and call it independent verification.
You may enter a paper-derived helper example from the learning guide. Otherwise
record **structure validated; behavior awaiting parent tests**, then assemble
and test its calling public root ([C026](#component-c026)).

A zero-case test report is **Unverified**. Publishing this helper for parent
assembly does not change that status.


**Step 6 — Publish, export and stop this component lesson**

1. Click **File → Install bundle**. Expect **Exact bundle installed**.
2. Click **File → Export bundle**. Keep the downloaded JSON; optionally rename
   a saved copy to `C012-rank-count-step.bundle.json`.
3. Record `C012 → practice.sdl.scheduling.project.rank-count-step @ 1.0.0` and the actual exported root
   digest in your learning log. Do not copy the reference digest.
4. When a later table says **Add My C012**, search for your published display
   name and add that component. Do not import its bundle over the parent draft.

**Stop:** the required nodes, ports and output bindings are present; validation
succeeds; the helper is marked awaiting independent/parent tests; and your personal
bundle has been exported. Start the next component only after saving this one.

<a id="component-c013"></a>

### C013 · Assign a task utilization rank

Reference package: `sdl.scheduling.project.rank-tasks-step` @ `1.0.0`

Retains original row order while recording a distinct stable placement rank.

Reference profile: `collections`. Exact Data contracts used: `P`, `A`.


**Step 1 — Open a blank calculation and name it**

1. In the full Calculation editor, click **File → New definition**. Keep an
   export of the previous component before replacing its draft.
2. Click **Contract → Definition identity & description**. Enter these values:

| Field | Enter |
| --- | --- |
| Namespaced ID | `practice.sdl.scheduling.project.rank-tasks-step` |
| Exact version | `1.0.0` |
| Display name | `My C013 · Assign a task utilization rank` |
| Author | Your own name |
| License | `MIT` |
| Design level | Component |
| Description | Explain the purpose stated immediately above in your own words |

**Expected:** the editor title identifies your personal component. The reference
package identity above is only a lookup key, not the ID to publish over.

**Step 2 — Enable its types and add its ports**

1. Click **File** and scroll inside the command panel to **Structured data &
   contracts**. Expand it. Click **Enable structured data** if it is shown.
2. In **Installed data contract**, select and **Embed data contract** for: **P** = `sdl.scheduling.project @ 1.0.0`; **A** = `sdl.scheduling.project.preparation @ 1.0.0`.
3. Confirm those contract names appear below the picker.

Click **Structure → Typed interface**. For **each row** below, click the named
**Add input** or **Add output** button, set **Port name**, then select the exact
**Port type**. **P.Task** means the Task record from P, not a collection;
**collection&lt;P.Task&gt;** means its record collection.

| Click | Set Port name | Select Port type |
| --- | --- | --- |
| **Public inputs → Add input** | `value` | `collection<P.Task>` |
| **Public inputs → Add input** | `item` | `P.Task` |
| **Public inputs → Add input** | `tasks` | `collection<P.Task>` |
| **Public inputs → Add input** | `sortOrder` | `string` |
| **Public outputs → Add output** | `value` | `collection<P.Task>` |

**Expected:** the interface lists **4 inputs** and **1 outputs** with the names
above. Fix missing/unresolved types before placing nodes.

**Step 3 — Place and configure every node**

1. Click **Behavior → Composition**. If needed, click **Show library** and
   **Show inspector**.
2. In **Execution limits**, select **Execution profile → Collection processing**.
3. Work down the next table in order. Search for the stated palette item and
   click its **Add** button. Select the newly placed node.
4. Set **Local node ID** to the first column exactly; click outside the field
   to apply it. Then follow that row's field/type/mode action and every input
   source instruction. X/Y coordinates are optional layout values.
5. For a Record field, bind its record input before choosing **Field to
   extract**. For Make record, choose **Constructed record type** before
   entering its field bindings.



| Set Local node ID | Click / configure | Set these input sources | Optional X, Y |
| --- | --- | --- | --- |
| `count` | Search **My C012** → **Add**; use [your C012](#component-c012); **Execution mode → Fold collection**; **Maximum iterations → 16**; **Iteration evidence → Summary only** | **sortOrder source** → **Input · sortOrder**<br>**target source** → **Input · item**<br>**value source** → **Typed literal**; integer `0`<br>**values source** → **Input · tasks** | `0, 0` |
| `rank` | Search **Add** → **Add** | **left source** → **count.result**<br>**right source** → **Typed literal**; integer `1` | `340, 0` |
| `taskId` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → taskId** | **value source** → **Input · item** | `680, 0` |
| `order` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → order** | **value source** → **Input · item** | `1020, 0` |
| `offset` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → offset** | **value source** → **Input · item** | `0, 200` |
| `wcet` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → wcet** | **value source** → **Input · item** | `340, 200` |
| `deadline` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → deadline** | **value source** → **Input · item** | `680, 200` |
| `period` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → period** | **value source** → **Input · item** | `1020, 200` |
| `ranked` | Search **Make record** → **Add**; **Constructed record type → P.Task** first, then fill its fields | **coreId source** → **Typed literal**; integer `0`<br>**deadline source** → **deadline.result**<br>**offset source** → **offset.result**<br>**order source** → **order.result**<br>**period source** → **period.result**<br>**rank source** → **rank.result**<br>**taskId source** → **taskId.result**<br>**wcet source** → **wcet.result** | `0, 400` |
| `append` | Search **Append record** → **Add** | **value source** → **ranked.result**<br>**values source** → **Input · value** | `340, 400` |

**Expected:** all **10 nodes** exist and every row's input controls have a
source. A red Unbound or Unresolved control still needs correction.

**Step 4 — Bind the public outputs and validate**

In the right inspector, scroll to **Public output bindings**. Set each named
output's source as follows:



| Public output control | Choose its source |
| --- | --- |
| **Output value source** | **append.result** |

Click **Validate composition**. Expect a notice beginning **Valid typed
composition**, with no validation issue list. This checks the graph's structure
and exact types; it does not by itself prove the mathematical result.



**Step 5 — Record the test status honestly**

This reference helper has **no supplied standalone definition case**. Do not
copy an observed output into Expected and call it independent verification.
You may enter a paper-derived helper example from the learning guide. Otherwise
record **structure validated; behavior awaiting parent tests**, then assemble
and test its calling public root ([C026](#component-c026)).

A zero-case test report is **Unverified**. Publishing this helper for parent
assembly does not change that status.


**Step 6 — Publish, export and stop this component lesson**

1. Click **File → Install bundle**. Expect **Exact bundle installed**.
2. Click **File → Export bundle**. Keep the downloaded JSON; optionally rename
   a saved copy to `C013-rank-tasks-step.bundle.json`.
3. Record `C013 → practice.sdl.scheduling.project.rank-tasks-step @ 1.0.0` and the actual exported root
   digest in your learning log. Do not copy the reference digest.
4. When a later table says **Add My C013**, search for your published display
   name and add that component. Do not import its bundle over the parent draft.

**Stop:** the required nodes, ports and output bindings are present; validation
succeeds; the helper is marked awaiting independent/parent tests; and your personal
bundle has been exported. Start the next component only after saving this one.

<a id="component-c014"></a>

### C014 · Omit provably unused empty cores

Reference package: `sdl.scheduling.project.effective-core-count` @ `1.0.0`

For N tasks, all four stable heuristics can select at most the first N cores. min(m,N) materialized cores preserve every placement; omitted empty cores are vacuously feasible.

Reference profile: `collections`. Exact Data contracts used: `P`, `A`.


**Step 1 — Open a blank calculation and name it**

1. In the full Calculation editor, click **File → New definition**. Keep an
   export of the previous component before replacing its draft.
2. Click **Contract → Definition identity & description**. Enter these values:

| Field | Enter |
| --- | --- |
| Namespaced ID | `practice.sdl.scheduling.project.effective-core-count` |
| Exact version | `1.0.0` |
| Display name | `My C014 · Omit provably unused empty cores` |
| Author | Your own name |
| License | `MIT` |
| Design level | Component |
| Description | Explain the purpose stated immediately above in your own words |

**Expected:** the editor title identifies your personal component. The reference
package identity above is only a lookup key, not the ID to publish over.

**Step 2 — Enable its types and add its ports**

1. Click **File** and scroll inside the command panel to **Structured data &
   contracts**. Expand it. Click **Enable structured data** if it is shown.
2. In **Installed data contract**, select and **Embed data contract** for: **P** = `sdl.scheduling.project @ 1.0.0`; **A** = `sdl.scheduling.project.preparation @ 1.0.0`.
3. Confirm those contract names appear below the picker.

Click **Structure → Typed interface**. For **each row** below, click the named
**Add input** or **Add output** button, set **Port name**, then select the exact
**Port type**. Use the alias table above to identify each exact record contract.

| Click | Set Port name | Select Port type |
| --- | --- | --- |
| **Public inputs → Add input** | `requested` | `integer` |
| **Public inputs → Add input** | `taskCount` | `integer` |
| **Public outputs → Add output** | `count` | `integer` |

**Expected:** the interface lists **2 inputs** and **1 outputs** with the names
above. Fix missing/unresolved types before placing nodes.

**Step 3 — Place and configure every node**

1. Click **Behavior → Composition**. If needed, click **Show library** and
   **Show inspector**.
2. In **Execution limits**, select **Execution profile → Collection processing**.
3. Work down the next table in order. Search for the stated palette item and
   click its **Add** button. Select the newly placed node.
4. Set **Local node ID** to the first column exactly; click outside the field
   to apply it. Then follow that row's field/type/mode action and every input
   source instruction. X/Y coordinates are optional layout values.
5. For a Record field, bind its record input before choosing **Field to
   extract**. For Make record, choose **Constructed record type** before
   entering its field bindings.



| Set Local node ID | Click / configure | Set these input sources | Optional X, Y |
| --- | --- | --- | --- |
| `fewer` | Search **Less than** → **Add** | **left source** → **Input · requested**<br>**right source** → **Input · taskCount** | `0, 0` |
| `count` | Search **Select** → **Add** | **condition source** → **fewer.result**<br>**falseValue source** → **Input · taskCount**<br>**trueValue source** → **Input · requested** | `340, 0` |

**Expected:** all **2 nodes** exist and every row's input controls have a
source. A red Unbound or Unresolved control still needs correction.

**Step 4 — Bind the public outputs and validate**

In the right inspector, scroll to **Public output bindings**. Set each named
output's source as follows:



| Public output control | Choose its source |
| --- | --- |
| **Output count source** | **count.result** |

Click **Validate composition**. Expect a notice beginning **Valid typed
composition**, with no validation issue list. This checks the graph's structure
and exact types; it does not by itself prove the mathematical result.



**Step 5 — Record the test status honestly**

This reference helper has **no supplied standalone definition case**. Do not
copy an observed output into Expected and call it independent verification.
You may enter a paper-derived helper example from the learning guide. Otherwise
record **structure validated; behavior awaiting parent tests**, then assemble
and test its calling public root ([C026](#component-c026)).

A zero-case test report is **Unverified**. Publishing this helper for parent
assembly does not change that status.


**Step 6 — Publish, export and stop this component lesson**

1. Click **File → Install bundle**. Expect **Exact bundle installed**.
2. Click **File → Export bundle**. Keep the downloaded JSON; optionally rename
   a saved copy to `C014-effective-core-count.bundle.json`.
3. Record `C014 → practice.sdl.scheduling.project.effective-core-count @ 1.0.0` and the actual exported root
   digest in your learning log. Do not copy the reference digest.
4. When a later table says **Add My C014**, search for your published display
   name and add that component. Do not import its bundle over the parent draft.

**Stop:** the required nodes, ports and output bindings are present; validation
succeeds; the helper is marked awaiting independent/parent tests; and your personal
bundle has been exported. Start the next component only after saving this one.

<a id="component-c015"></a>

### C015 · Create one core descriptor

Reference package: `sdl.scheduling.project.core-sequence-step` @ `1.0.0`

Creates physical cores in ascending stable ID order.

Reference profile: `collections`. Exact Data contracts used: `P`, `A`.


**Step 1 — Open a blank calculation and name it**

1. In the full Calculation editor, click **File → New definition**. Keep an
   export of the previous component before replacing its draft.
2. Click **Contract → Definition identity & description**. Enter these values:

| Field | Enter |
| --- | --- |
| Namespaced ID | `practice.sdl.scheduling.project.core-sequence-step` |
| Exact version | `1.0.0` |
| Display name | `My C015 · Create one core descriptor` |
| Author | Your own name |
| License | `MIT` |
| Design level | Component |
| Description | Explain the purpose stated immediately above in your own words |

**Expected:** the editor title identifies your personal component. The reference
package identity above is only a lookup key, not the ID to publish over.

**Step 2 — Enable its types and add its ports**

1. Click **File** and scroll inside the command panel to **Structured data &
   contracts**. Expand it. Click **Enable structured data** if it is shown.
2. In **Installed data contract**, select and **Embed data contract** for: **P** = `sdl.scheduling.project @ 1.0.0`; **A** = `sdl.scheduling.project.preparation @ 1.0.0`.
3. Confirm those contract names appear below the picker.

Click **Structure → Typed interface**. For **each row** below, click the named
**Add input** or **Add output** button, set **Port name**, then select the exact
**Port type**. Use the alias table above to identify each exact record contract.

| Click | Set Port name | Select Port type |
| --- | --- | --- |
| **Public inputs → Add input** | `value` | `collection<P.Core>` |
| **Public inputs → Add input** | `coreCount` | `integer` |
| **Public outputs → Add output** | `value` | `collection<P.Core>` |
| **Public outputs → Add output** | `done` | `boolean` |

**Expected:** the interface lists **2 inputs** and **2 outputs** with the names
above. Fix missing/unresolved types before placing nodes.

**Step 3 — Place and configure every node**

1. Click **Behavior → Composition**. If needed, click **Show library** and
   **Show inspector**.
2. In **Execution limits**, select **Execution profile → Collection processing**.
3. Work down the next table in order. Search for the stated palette item and
   click its **Add** button. Select the newly placed node.
4. Set **Local node ID** to the first column exactly; click outside the field
   to apply it. Then follow that row's field/type/mode action and every input
   source instruction. X/Y coordinates are optional layout values.
5. For a Record field, bind its record input before choosing **Field to
   extract**. For Make record, choose **Constructed record type** before
   entering its field bindings.



| Set Local node ID | Click / configure | Set these input sources | Optional X, Y |
| --- | --- | --- | --- |
| `count` | Search **Collection count** → **Add** | **values source** → **Input · value** | `0, 0` |
| `id` | Search **Add** → **Add** | **left source** → **count.result**<br>**right source** → **Typed literal**; integer `1` | `340, 0` |
| `core` | Search **Make record** → **Add**; **Constructed record type → P.Core** first, then fill its fields | **coreId source** → **id.result**<br>**loadUnits source** → **Typed literal**; integer `0` | `680, 0` |
| `append` | Search **Append record** → **Add** | **value source** → **core.result**<br>**values source** → **Input · value** | `1020, 0` |
| `done` | Search **Less or equal** → **Add** | **left source** → **Input · coreCount**<br>**right source** → **id.result** | `0, 200` |

**Expected:** all **5 nodes** exist and every row's input controls have a
source. A red Unbound or Unresolved control still needs correction.

**Step 4 — Bind the public outputs and validate**

In the right inspector, scroll to **Public output bindings**. Set each named
output's source as follows:



| Public output control | Choose its source |
| --- | --- |
| **Output done source** | **done.result** |
| **Output value source** | **append.result** |

Click **Validate composition**. Expect a notice beginning **Valid typed
composition**, with no validation issue list. This checks the graph's structure
and exact types; it does not by itself prove the mathematical result.



**Step 5 — Record the test status honestly**

This reference helper has **no supplied standalone definition case**. Do not
copy an observed output into Expected and call it independent verification.
You may enter a paper-derived helper example from the learning guide. Otherwise
record **structure validated; behavior awaiting parent tests**, then assemble
and test its calling public root ([C026](#component-c026)).

A zero-case test report is **Unverified**. Publishing this helper for parent
assembly does not change that status.


**Step 6 — Publish, export and stop this component lesson**

1. Click **File → Install bundle**. Expect **Exact bundle installed**.
2. Click **File → Export bundle**. Keep the downloaded JSON; optionally rename
   a saved copy to `C015-core-sequence-step.bundle.json`.
3. Record `C015 → practice.sdl.scheduling.project.core-sequence-step @ 1.0.0` and the actual exported root
   digest in your learning log. Do not copy the reference digest.
4. When a later table says **Add My C015**, search for your published display
   name and add that component. Do not import its bundle over the parent draft.

**Stop:** the required nodes, ports and output bindings are present; validation
succeeds; the helper is marked awaiting independent/parent tests; and your personal
bundle has been exported. Start the next component only after saving this one.

<a id="component-c016"></a>

### C016 · Find task by rank

Reference package: `sdl.scheduling.project.find-task-by-rank` @ `1.0.0`

A bounded exact-key scan uses a typed sentinel instead of unsafe empty collection indexing.

Reference profile: `collections`. Exact Data contracts used: `P`, `A`.


**Step 1 — Open a blank calculation and name it**

1. In the full Calculation editor, click **File → New definition**. Keep an
   export of the previous component before replacing its draft.
2. Click **Contract → Definition identity & description**. Enter these values:

| Field | Enter |
| --- | --- |
| Namespaced ID | `practice.sdl.scheduling.project.find-task-by-rank` |
| Exact version | `1.0.0` |
| Display name | `My C016 · Find task by rank` |
| Author | Your own name |
| License | `MIT` |
| Design level | Component |
| Description | Explain the purpose stated immediately above in your own words |

**Expected:** the editor title identifies your personal component. The reference
package identity above is only a lookup key, not the ID to publish over.

**Step 2 — Enable its types and add its ports**

1. Click **File** and scroll inside the command panel to **Structured data &
   contracts**. Expand it. Click **Enable structured data** if it is shown.
2. In **Installed data contract**, select and **Embed data contract** for: **P** = `sdl.scheduling.project @ 1.0.0`; **A** = `sdl.scheduling.project.preparation @ 1.0.0`.
3. Confirm those contract names appear below the picker.

Click **Structure → Typed interface**. For **each row** below, click the named
**Add input** or **Add output** button, set **Port name**, then select the exact
**Port type**. **P.Task** means the Task record from P, not a collection;
**collection&lt;P.Task&gt;** means its record collection.

| Click | Set Port name | Select Port type |
| --- | --- | --- |
| **Public inputs → Add input** | `value` | `P.Task` |
| **Public inputs → Add input** | `item` | `P.Task` |
| **Public inputs → Add input** | `target` | `integer` |
| **Public outputs → Add output** | `value` | `P.Task` |

**Expected:** the interface lists **3 inputs** and **1 outputs** with the names
above. Fix missing/unresolved types before placing nodes.

**Step 3 — Place and configure every node**

1. Click **Behavior → Composition**. If needed, click **Show library** and
   **Show inspector**.
2. In **Execution limits**, select **Execution profile → Collection processing**.
3. Work down the next table in order. Search for the stated palette item and
   click its **Add** button. Select the newly placed node.
4. Set **Local node ID** to the first column exactly; click outside the field
   to apply it. Then follow that row's field/type/mode action and every input
   source instruction. X/Y coordinates are optional layout values.
5. For a Record field, bind its record input before choosing **Field to
   extract**. For Make record, choose **Constructed record type** before
   entering its field bindings.



| Set Local node ID | Click / configure | Set these input sources | Optional X, Y |
| --- | --- | --- | --- |
| `actual` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → rank** | **value source** → **Input · item** | `0, 0` |
| `same` | Search **Equal** → **Add** | **left source** → **actual.result**<br>**right source** → **Input · target** | `340, 0` |
| `match` | Search **Select** → **Add** | **condition source** → **same.result**<br>**falseValue source** → **Input · value**<br>**trueValue source** → **Input · item** | `680, 0` |

**Expected:** all **3 nodes** exist and every row's input controls have a
source. A red Unbound or Unresolved control still needs correction.

**Step 4 — Bind the public outputs and validate**

In the right inspector, scroll to **Public output bindings**. Set each named
output's source as follows:



| Public output control | Choose its source |
| --- | --- |
| **Output value source** | **match.result** |

Click **Validate composition**. Expect a notice beginning **Valid typed
composition**, with no validation issue list. This checks the graph's structure
and exact types; it does not by itself prove the mathematical result.



**Step 5 — Record the test status honestly**

This reference helper has **no supplied standalone definition case**. Do not
copy an observed output into Expected and call it independent verification.
You may enter a paper-derived helper example from the learning guide. Otherwise
record **structure validated; behavior awaiting parent tests**, then assemble
and test its calling public root ([C026](#component-c026), [C057](#component-c057)).

A zero-case test report is **Unverified**. Publishing this helper for parent
assembly does not change that status.


**Step 6 — Publish, export and stop this component lesson**

1. Click **File → Install bundle**. Expect **Exact bundle installed**.
2. Click **File → Export bundle**. Keep the downloaded JSON; optionally rename
   a saved copy to `C016-find-task-by-rank.bundle.json`.
3. Record `C016 → practice.sdl.scheduling.project.find-task-by-rank @ 1.0.0` and the actual exported root
   digest in your learning log. Do not copy the reference digest.
4. When a later table says **Add My C016**, search for your published display
   name and add that component. Do not import its bundle over the parent draft.

**Stop:** the required nodes, ports and output bindings are present; validation
succeeds; the helper is marked awaiting independent/parent tests; and your personal
bundle has been exported. Start the next component only after saving this one.

<a id="component-c017"></a>

### C017 · Derive Next Fit cursor

Reference package: `sdl.scheduling.project.nf-cursor-step` @ `1.0.0`

Next Fit assignments have nondecreasing core IDs; the greatest assigned ID is the current core.

Reference profile: `collections`. Exact Data contracts used: `P`, `A`.


**Step 1 — Open a blank calculation and name it**

1. In the full Calculation editor, click **File → New definition**. Keep an
   export of the previous component before replacing its draft.
2. Click **Contract → Definition identity & description**. Enter these values:

| Field | Enter |
| --- | --- |
| Namespaced ID | `practice.sdl.scheduling.project.nf-cursor-step` |
| Exact version | `1.0.0` |
| Display name | `My C017 · Derive Next Fit cursor` |
| Author | Your own name |
| License | `MIT` |
| Design level | Component |
| Description | Explain the purpose stated immediately above in your own words |

**Expected:** the editor title identifies your personal component. The reference
package identity above is only a lookup key, not the ID to publish over.

**Step 2 — Enable its types and add its ports**

1. Click **File** and scroll inside the command panel to **Structured data &
   contracts**. Expand it. Click **Enable structured data** if it is shown.
2. In **Installed data contract**, select and **Embed data contract** for: **P** = `sdl.scheduling.project @ 1.0.0`; **A** = `sdl.scheduling.project.preparation @ 1.0.0`.
3. Confirm those contract names appear below the picker.

Click **Structure → Typed interface**. For **each row** below, click the named
**Add input** or **Add output** button, set **Port name**, then select the exact
**Port type**. **P.Task** means the Task record from P, not a collection;
**collection&lt;P.Task&gt;** means its record collection.

| Click | Set Port name | Select Port type |
| --- | --- | --- |
| **Public inputs → Add input** | `value` | `integer` |
| **Public inputs → Add input** | `item` | `P.Task` |
| **Public outputs → Add output** | `value` | `integer` |

**Expected:** the interface lists **2 inputs** and **1 outputs** with the names
above. Fix missing/unresolved types before placing nodes.

**Step 3 — Place and configure every node**

1. Click **Behavior → Composition**. If needed, click **Show library** and
   **Show inspector**.
2. In **Execution limits**, select **Execution profile → Collection processing**.
3. Work down the next table in order. Search for the stated palette item and
   click its **Add** button. Select the newly placed node.
4. Set **Local node ID** to the first column exactly; click outside the field
   to apply it. Then follow that row's field/type/mode action and every input
   source instruction. X/Y coordinates are optional layout values.
5. For a Record field, bind its record input before choosing **Field to
   extract**. For Make record, choose **Constructed record type** before
   entering its field bindings.



| Set Local node ID | Click / configure | Set these input sources | Optional X, Y |
| --- | --- | --- | --- |
| `core` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → coreId** | **value source** → **Input · item** | `0, 0` |
| `larger` | Search **Less than** → **Add** | **left source** → **Input · value**<br>**right source** → **core.result** | `340, 0` |
| `next` | Search **Select** → **Add** | **condition source** → **larger.result**<br>**falseValue source** → **Input · value**<br>**trueValue source** → **core.result** | `680, 0` |

**Expected:** all **3 nodes** exist and every row's input controls have a
source. A red Unbound or Unresolved control still needs correction.

**Step 4 — Bind the public outputs and validate**

In the right inspector, scroll to **Public output bindings**. Set each named
output's source as follows:



| Public output control | Choose its source |
| --- | --- |
| **Output value source** | **next.result** |

Click **Validate composition**. Expect a notice beginning **Valid typed
composition**, with no validation issue list. This checks the graph's structure
and exact types; it does not by itself prove the mathematical result.



**Step 5 — Record the test status honestly**

This reference helper has **no supplied standalone definition case**. Do not
copy an observed output into Expected and call it independent verification.
You may enter a paper-derived helper example from the learning guide. Otherwise
record **structure validated; behavior awaiting parent tests**, then assemble
and test its calling public root ([C026](#component-c026)).

A zero-case test report is **Unverified**. Publishing this helper for parent
assembly does not change that status.


**Step 6 — Publish, export and stop this component lesson**

1. Click **File → Install bundle**. Expect **Exact bundle installed**.
2. Click **File → Export bundle**. Keep the downloaded JSON; optionally rename
   a saved copy to `C017-nf-cursor-step.bundle.json`.
3. Record `C017 → practice.sdl.scheduling.project.nf-cursor-step @ 1.0.0` and the actual exported root
   digest in your learning log. Do not copy the reference digest.
4. When a later table says **Add My C017**, search for your published display
   name and add that component. Do not import its bundle over the parent draft.

**Stop:** the required nodes, ports and output bindings are present; validation
succeeds; the helper is marked awaiting independent/parent tests; and your personal
bundle has been exported. Start the next component only after saving this one.

<a id="component-c018"></a>

### C018 · Sum exact assigned core load

Reference package: `sdl.scheduling.project.core-load-step` @ `1.0.0`

Uses a checked shared hyperperiod denominator; only assigned tasks on the chosen core contribute.

Reference profile: `collections`. Exact Data contracts used: `P`, `A`.


**Step 1 — Open a blank calculation and name it**

1. In the full Calculation editor, click **File → New definition**. Keep an
   export of the previous component before replacing its draft.
2. Click **Contract → Definition identity & description**. Enter these values:

| Field | Enter |
| --- | --- |
| Namespaced ID | `practice.sdl.scheduling.project.core-load-step` |
| Exact version | `1.0.0` |
| Display name | `My C018 · Sum exact assigned core load` |
| Author | Your own name |
| License | `MIT` |
| Design level | Component |
| Description | Explain the purpose stated immediately above in your own words |

**Expected:** the editor title identifies your personal component. The reference
package identity above is only a lookup key, not the ID to publish over.

**Step 2 — Enable its types and add its ports**

1. Click **File** and scroll inside the command panel to **Structured data &
   contracts**. Expand it. Click **Enable structured data** if it is shown.
2. In **Installed data contract**, select and **Embed data contract** for: **P** = `sdl.scheduling.project @ 1.0.0`; **A** = `sdl.scheduling.project.preparation @ 1.0.0`.
3. Confirm those contract names appear below the picker.

Click **Structure → Typed interface**. For **each row** below, click the named
**Add input** or **Add output** button, set **Port name**, then select the exact
**Port type**. **P.Task** means the Task record from P, not a collection;
**collection&lt;P.Task&gt;** means its record collection.

| Click | Set Port name | Select Port type |
| --- | --- | --- |
| **Public inputs → Add input** | `value` | `integer` |
| **Public inputs → Add input** | `item` | `P.Task` |
| **Public inputs → Add input** | `coreId` | `integer` |
| **Public inputs → Add input** | `hyperperiod` | `integer` |
| **Public outputs → Add output** | `value` | `integer` |

**Expected:** the interface lists **4 inputs** and **1 outputs** with the names
above. Fix missing/unresolved types before placing nodes.

**Step 3 — Place and configure every node**

1. Click **Behavior → Composition**. If needed, click **Show library** and
   **Show inspector**.
2. In **Execution limits**, select **Execution profile → Collection processing**.
3. Work down the next table in order. Search for the stated palette item and
   click its **Add** button. Select the newly placed node.
4. Set **Local node ID** to the first column exactly; click outside the field
   to apply it. Then follow that row's field/type/mode action and every input
   source instruction. X/Y coordinates are optional layout values.
5. For a Record field, bind its record input before choosing **Field to
   extract**. For Make record, choose **Constructed record type** before
   entering its field bindings.



| Set Local node ID | Click / configure | Set these input sources | Optional X, Y |
| --- | --- | --- | --- |
| `core` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → coreId** | **value source** → **Input · item** | `0, 0` |
| `sameCore` | Search **Equal** → **Add** | **left source** → **core.result**<br>**right source** → **Input · coreId** | `340, 0` |
| `c` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → wcet** | **value source** → **Input · item** | `680, 0` |
| `t` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → period** | **value source** → **Input · item** | `1020, 0` |
| `periodUnits` | Search **Integer divide** → **Add** | **left source** → **Input · hyperperiod**<br>**right source** → **t.result** | `0, 200` |
| `demand` | Search **Multiply** → **Add** | **left source** → **periodUnits.result**<br>**right source** → **c.result** | `340, 200` |
| `add` | Search **Select** → **Add** | **condition source** → **sameCore.result**<br>**falseValue source** → **Typed literal**; integer `0`<br>**trueValue source** → **demand.result** | `680, 200` |
| `next` | Search **Add** → **Add** | **left source** → **Input · value**<br>**right source** → **add.result** | `1020, 200` |

**Expected:** all **8 nodes** exist and every row's input controls have a
source. A red Unbound or Unresolved control still needs correction.

**Step 4 — Bind the public outputs and validate**

In the right inspector, scroll to **Public output bindings**. Set each named
output's source as follows:



| Public output control | Choose its source |
| --- | --- |
| **Output value source** | **next.result** |

Click **Validate composition**. Expect a notice beginning **Valid typed
composition**, with no validation issue list. This checks the graph's structure
and exact types; it does not by itself prove the mathematical result.



**Step 5 — Record the test status honestly**

This reference helper has **no supplied standalone definition case**. Do not
copy an observed output into Expected and call it independent verification.
You may enter a paper-derived helper example from the learning guide. Otherwise
record **structure validated; behavior awaiting parent tests**, then assemble
and test its calling public root ([C026](#component-c026), [C057](#component-c057)).

A zero-case test report is **Unverified**. Publishing this helper for parent
assembly does not change that status.


**Step 6 — Publish, export and stop this component lesson**

1. Click **File → Install bundle**. Expect **Exact bundle installed**.
2. Click **File → Export bundle**. Keep the downloaded JSON; optionally rename
   a saved copy to `C018-core-load-step.bundle.json`.
3. Record `C018 → practice.sdl.scheduling.project.core-load-step @ 1.0.0` and the actual exported root
   digest in your learning log. Do not copy the reference digest.
4. When a later table says **Add My C018**, search for your published display
   name and add that component. Do not import its bundle over the parent draft.

**Stop:** the required nodes, ports and output bindings are present; validation
succeeds; the helper is marked awaiting independent/parent tests; and your personal
bundle has been exported. Start the next component only after saving this one.

<a id="component-c019"></a>

### C019 · Apply partitioning heuristic

Reference package: `sdl.scheduling.project.core-preference` @ `1.0.0`

FF/NF choose the earliest eligible core; BF/WF compare exact current loads with ascending core-ID ties.

Reference profile: `collections`. Exact Data contracts used: `P`, `A`.


**Step 1 — Open a blank calculation and name it**

1. In the full Calculation editor, click **File → New definition**. Keep an
   export of the previous component before replacing its draft.
2. Click **Contract → Definition identity & description**. Enter these values:

| Field | Enter |
| --- | --- |
| Namespaced ID | `practice.sdl.scheduling.project.core-preference` |
| Exact version | `1.0.0` |
| Display name | `My C019 · Apply partitioning heuristic` |
| Author | Your own name |
| License | `MIT` |
| Design level | Component |
| Description | Explain the purpose stated immediately above in your own words |

**Expected:** the editor title identifies your personal component. The reference
package identity above is only a lookup key, not the ID to publish over.

**Step 2 — Enable its types and add its ports**

1. Click **File** and scroll inside the command panel to **Structured data &
   contracts**. Expand it. Click **Enable structured data** if it is shown.
2. In **Installed data contract**, select and **Embed data contract** for: **P** = `sdl.scheduling.project @ 1.0.0`; **A** = `sdl.scheduling.project.preparation @ 1.0.0`.
3. Confirm those contract names appear below the picker.

Click **Structure → Typed interface**. For **each row** below, click the named
**Add input** or **Add output** button, set **Port name**, then select the exact
**Port type**. Use the alias table above to identify each exact record contract.

| Click | Set Port name | Select Port type |
| --- | --- | --- |
| **Public inputs → Add input** | `heuristic` | `string` |
| **Public inputs → Add input** | `coreId` | `integer` |
| **Public inputs → Add input** | `load` | `integer` |
| **Public inputs → Add input** | `oldId` | `integer` |
| **Public inputs → Add input** | `oldLoad` | `integer` |
| **Public inputs → Add input** | `cursor` | `integer` |
| **Public outputs → Add output** | `preferred` | `boolean` |
| **Public outputs → Add output** | `eligible` | `boolean` |

**Expected:** the interface lists **6 inputs** and **2 outputs** with the names
above. Fix missing/unresolved types before placing nodes.

**Step 3 — Place and configure every node**

1. Click **Behavior → Composition**. If needed, click **Show library** and
   **Show inspector**.
2. In **Execution limits**, select **Execution profile → Collection processing**.
3. Work down the next table in order. Search for the stated palette item and
   click its **Add** button. Select the newly placed node.
4. Set **Local node ID** to the first column exactly; click outside the field
   to apply it. Then follow that row's field/type/mode action and every input
   source instruction. X/Y coordinates are optional layout values.
5. For a Record field, bind its record input before choosing **Field to
   extract**. For Make record, choose **Constructed record type** before
   entering its field bindings.



| Set Local node ID | Click / configure | Set these input sources | Optional X, Y |
| --- | --- | --- | --- |
| `bf` | Search **Equal** → **Add** | **left source** → **Input · heuristic**<br>**right source** → **Typed literal**; string `BF` | `0, 0` |
| `wf` | Search **Equal** → **Add** | **left source** → **Input · heuristic**<br>**right source** → **Typed literal**; string `WF` | `340, 0` |
| `nf` | Search **Equal** → **Add** | **left source** → **Input · heuristic**<br>**right source** → **Typed literal**; string `NF` | `680, 0` |
| `smallerId` | Search **Less than** → **Add** | **left source** → **Input · coreId**<br>**right source** → **Input · oldId** | `1020, 0` |
| `greaterLoad` | Search **Less than** → **Add** | **left source** → **Input · oldLoad**<br>**right source** → **Input · load** | `0, 200` |
| `smallerLoad` | Search **Less than** → **Add** | **left source** → **Input · load**<br>**right source** → **Input · oldLoad** | `340, 200` |
| `equalLoad` | Search **Equal** → **Add** | **left source** → **Input · load**<br>**right source** → **Input · oldLoad** | `680, 200` |
| `tie` | Search **And** → **Add** | **left source** → **equalLoad.result**<br>**right source** → **smallerId.result** | `1020, 200` |
| `bfPreferred` | Search **Or** → **Add** | **left source** → **greaterLoad.result**<br>**right source** → **tie.result** | `0, 400` |
| `wfPreferred` | Search **Or** → **Add** | **left source** → **smallerLoad.result**<br>**right source** → **tie.result** | `340, 400` |
| `bfChoice` | Search **Select** → **Add** | **condition source** → **bf.result**<br>**falseValue source** → **smallerId.result**<br>**trueValue source** → **bfPreferred.result** | `680, 400` |
| `wfChoice` | Search **Select** → **Add** | **condition source** → **wf.result**<br>**falseValue source** → **bfChoice.result**<br>**trueValue source** → **wfPreferred.result** | `1020, 400` |
| `notPrevious` | Search **Less or equal** → **Add** | **left source** → **Input · cursor**<br>**right source** → **Input · coreId** | `0, 600` |
| `eligible` | Search **Select** → **Add** | **condition source** → **nf.result**<br>**falseValue source** → **Typed literal**; Boolean **true**<br>**trueValue source** → **notPrevious.result** | `340, 600` |

**Expected:** all **14 nodes** exist and every row's input controls have a
source. A red Unbound or Unresolved control still needs correction.

**Step 4 — Bind the public outputs and validate**

In the right inspector, scroll to **Public output bindings**. Set each named
output's source as follows:



| Public output control | Choose its source |
| --- | --- |
| **Output eligible source** | **eligible.result** |
| **Output preferred source** | **wfChoice.result** |

Click **Validate composition**. Expect a notice beginning **Valid typed
composition**, with no validation issue list. This checks the graph's structure
and exact types; it does not by itself prove the mathematical result.



**Step 5 — Record the test status honestly**

This reference helper has **no supplied standalone definition case**. Do not
copy an observed output into Expected and call it independent verification.
You may enter a paper-derived helper example from the learning guide. Otherwise
record **structure validated; behavior awaiting parent tests**, then assemble
and test its calling public root ([C026](#component-c026)).

A zero-case test report is **Unverified**. Publishing this helper for parent
assembly does not change that status.


**Step 6 — Publish, export and stop this component lesson**

1. Click **File → Install bundle**. Expect **Exact bundle installed**.
2. Click **File → Export bundle**. Keep the downloaded JSON; optionally rename
   a saved copy to `C019-core-preference.bundle.json`.
3. Record `C019 → practice.sdl.scheduling.project.core-preference @ 1.0.0` and the actual exported root
   digest in your learning log. Do not copy the reference digest.
4. When a later table says **Add My C019**, search for your published display
   name and add that component. Do not import its bundle over the parent draft.

**Stop:** the required nodes, ports and output bindings are present; validation
succeeds; the helper is marked awaiting independent/parent tests; and your personal
bundle has been exported. Start the next component only after saving this one.

<a id="component-c020"></a>

### C020 · Choose a feasible destination core

Reference package: `sdl.scheduling.project.choose-core-step` @ `1.0.0`

Tests physical utilization capacity one without confusing it with RM/DM deadline schedulability.

Reference profile: `collections`. Exact Data contracts used: `P`, `A`.


**Step 1 — Open a blank calculation and name it**

1. In the full Calculation editor, click **File → New definition**. Keep an
   export of the previous component before replacing its draft.
2. Click **Contract → Definition identity & description**. Enter these values:

| Field | Enter |
| --- | --- |
| Namespaced ID | `practice.sdl.scheduling.project.choose-core-step` |
| Exact version | `1.0.0` |
| Display name | `My C020 · Choose a feasible destination core` |
| Author | Your own name |
| License | `MIT` |
| Design level | Component |
| Description | Explain the purpose stated immediately above in your own words |

**Expected:** the editor title identifies your personal component. The reference
package identity above is only a lookup key, not the ID to publish over.

**Step 2 — Enable its types and add its ports**

1. Click **File** and scroll inside the command panel to **Structured data &
   contracts**. Expand it. Click **Enable structured data** if it is shown.
2. In **Installed data contract**, select and **Embed data contract** for: **P** = `sdl.scheduling.project @ 1.0.0`; **A** = `sdl.scheduling.project.preparation @ 1.0.0`.
3. Confirm those contract names appear below the picker.

Click **Structure → Typed interface**. For **each row** below, click the named
**Add input** or **Add output** button, set **Port name**, then select the exact
**Port type**. **P.Task** means the Task record from P, not a collection;
**collection&lt;P.Task&gt;** means its record collection.

| Click | Set Port name | Select Port type |
| --- | --- | --- |
| **Public inputs → Add input** | `value` | `A.CoreChoice` |
| **Public inputs → Add input** | `item` | `P.Core` |
| **Public inputs → Add input** | `assignedTasks` | `collection<P.Task>` |
| **Public inputs → Add input** | `hyperperiod` | `integer` |
| **Public inputs → Add input** | `taskUnits` | `integer` |
| **Public inputs → Add input** | `heuristic` | `string` |
| **Public inputs → Add input** | `cursor` | `integer` |
| **Public outputs → Add output** | `value` | `A.CoreChoice` |

**Expected:** the interface lists **7 inputs** and **1 outputs** with the names
above. Fix missing/unresolved types before placing nodes.

**Step 3 — Place and configure every node**

1. Click **Behavior → Composition**. If needed, click **Show library** and
   **Show inspector**.
2. In **Execution limits**, select **Execution profile → Collection processing**.
3. Work down the next table in order. Search for the stated palette item and
   click its **Add** button. Select the newly placed node.
4. Set **Local node ID** to the first column exactly; click outside the field
   to apply it. Then follow that row's field/type/mode action and every input
   source instruction. X/Y coordinates are optional layout values.
5. For a Record field, bind its record input before choosing **Field to
   extract**. For Make record, choose **Constructed record type** before
   entering its field bindings.



| Set Local node ID | Click / configure | Set these input sources | Optional X, Y |
| --- | --- | --- | --- |
| `id` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → coreId** | **value source** → **Input · item** | `0, 0` |
| `load` | Search **My C018** → **Add**; use [your C018](#component-c018); **Execution mode → Fold collection**; **Maximum iterations → 16**; **Iteration evidence → Summary only** | **coreId source** → **id.result**<br>**hyperperiod source** → **Input · hyperperiod**<br>**value source** → **Typed literal**; integer `0`<br>**values source** → **Input · assignedTasks** | `340, 0` |
| `newLoad` | Search **Add** → **Add** | **left source** → **load.result**<br>**right source** → **Input · taskUnits** | `680, 0` |
| `fits` | Search **Less or equal** → **Add** | **left source** → **newLoad.result**<br>**right source** → **Input · hyperperiod** | `1020, 0` |
| `oldFound` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → found** | **value source** → **Input · value** | `0, 200` |
| `oldId` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → coreId** | **value source** → **Input · value** | `340, 200` |
| `oldLoad` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → loadUnits** | **value source** → **Input · value** | `680, 200` |
| `preference` | Search **My C019** → **Add**; use [your C019](#component-c019); **Execution mode → Once** | **coreId source** → **id.result**<br>**cursor source** → **Input · cursor**<br>**heuristic source** → **Input · heuristic**<br>**load source** → **load.result**<br>**oldId source** → **oldId.result**<br>**oldLoad source** → **oldLoad.result** | `1020, 200` |
| `first` | Search **Not** → **Add** | **value source** → **oldFound.result** | `0, 400` |
| `better` | Search **Or** → **Add** | **left source** → **first.result**<br>**right source** → **preference.preferred** | `340, 400` |
| `replace0` | Search **And** → **Add** | **left source** → **fits.result**<br>**right source** → **preference.eligible** | `680, 400` |
| `replace1` | Search **And** → **Add** | **left source** → **replace0.result**<br>**right source** → **better.result** | `1020, 400` |
| `found` | Search **Or** → **Add** | **left source** → **oldFound.result**<br>**right source** → **replace1.result** | `0, 600` |
| `chosen` | Search **Select** → **Add** | **condition source** → **replace1.result**<br>**falseValue source** → **oldId.result**<br>**trueValue source** → **id.result** | `340, 600` |
| `chosenLoad` | Search **Select** → **Add** | **condition source** → **replace1.result**<br>**falseValue source** → **oldLoad.result**<br>**trueValue source** → **load.result** | `680, 600` |
| `next` | Search **Make record** → **Add**; **Constructed record type → A.CoreChoice** first, then fill its fields | **coreId source** → **chosen.result**<br>**found source** → **found.result**<br>**loadUnits source** → **chosenLoad.result** | `1020, 600` |

**Expected:** all **16 nodes** exist and every row's input controls have a
source. A red Unbound or Unresolved control still needs correction.

**Step 4 — Bind the public outputs and validate**

In the right inspector, scroll to **Public output bindings**. Set each named
output's source as follows:



| Public output control | Choose its source |
| --- | --- |
| **Output value source** | **next.result** |

Click **Validate composition**. Expect a notice beginning **Valid typed
composition**, with no validation issue list. This checks the graph's structure
and exact types; it does not by itself prove the mathematical result.



**Step 5 — Record the test status honestly**

This reference helper has **no supplied standalone definition case**. Do not
copy an observed output into Expected and call it independent verification.
You may enter a paper-derived helper example from the learning guide. Otherwise
record **structure validated; behavior awaiting parent tests**, then assemble
and test its calling public root ([C026](#component-c026)).

A zero-case test report is **Unverified**. Publishing this helper for parent
assembly does not change that status.


**Step 6 — Publish, export and stop this component lesson**

1. Click **File → Install bundle**. Expect **Exact bundle installed**.
2. Click **File → Export bundle**. Keep the downloaded JSON; optionally rename
   a saved copy to `C020-choose-core-step.bundle.json`.
3. Record `C020 → practice.sdl.scheduling.project.choose-core-step @ 1.0.0` and the actual exported root
   digest in your learning log. Do not copy the reference digest.
4. When a later table says **Add My C020**, search for your published display
   name and add that component. Do not import its bundle over the parent draft.

**Stop:** the required nodes, ports and output bindings are present; validation
succeeds; the helper is marked awaiting independent/parent tests; and your personal
bundle has been exported. Start the next component only after saving this one.

<a id="component-c021"></a>

### C021 · Place the next utilization-ranked task

Reference package: `sdl.scheduling.project.place-task-step` @ `1.0.0`

A core-zero task is an explicit failure witness. The one-core path bypasses bin packing so overload is diagnosed analytically.

Reference profile: `collections`. Exact Data contracts used: `P`, `A`.


**Step 1 — Open a blank calculation and name it**

1. In the full Calculation editor, click **File → New definition**. Keep an
   export of the previous component before replacing its draft.
2. Click **Contract → Definition identity & description**. Enter these values:

| Field | Enter |
| --- | --- |
| Namespaced ID | `practice.sdl.scheduling.project.place-task-step` |
| Exact version | `1.0.0` |
| Display name | `My C021 · Place the next utilization-ranked task` |
| Author | Your own name |
| License | `MIT` |
| Design level | Component |
| Description | Explain the purpose stated immediately above in your own words |

**Expected:** the editor title identifies your personal component. The reference
package identity above is only a lookup key, not the ID to publish over.

**Step 2 — Enable its types and add its ports**

1. Click **File** and scroll inside the command panel to **Structured data &
   contracts**. Expand it. Click **Enable structured data** if it is shown.
2. In **Installed data contract**, select and **Embed data contract** for: **P** = `sdl.scheduling.project @ 1.0.0`; **A** = `sdl.scheduling.project.preparation @ 1.0.0`.
3. Confirm those contract names appear below the picker.

Click **Structure → Typed interface**. For **each row** below, click the named
**Add input** or **Add output** button, set **Port name**, then select the exact
**Port type**. **P.Task** means the Task record from P, not a collection;
**collection&lt;P.Task&gt;** means its record collection.

| Click | Set Port name | Select Port type |
| --- | --- | --- |
| **Public inputs → Add input** | `value` | `collection<P.Task>` |
| **Public inputs → Add input** | `tasks` | `collection<P.Task>` |
| **Public inputs → Add input** | `cores` | `collection<P.Core>` |
| **Public inputs → Add input** | `coreCount` | `integer` |
| **Public inputs → Add input** | `hyperperiod` | `integer` |
| **Public inputs → Add input** | `heuristic` | `string` |
| **Public outputs → Add output** | `value` | `collection<P.Task>` |
| **Public outputs → Add output** | `done` | `boolean` |

**Expected:** the interface lists **6 inputs** and **2 outputs** with the names
above. Fix missing/unresolved types before placing nodes.

**Step 3 — Place and configure every node**

1. Click **Behavior → Composition**. If needed, click **Show library** and
   **Show inspector**.
2. In **Execution limits**, select **Execution profile → Collection processing**.
3. Work down the next table in order. Search for the stated palette item and
   click its **Add** button. Select the newly placed node.
4. Set **Local node ID** to the first column exactly; click outside the field
   to apply it. Then follow that row's field/type/mode action and every input
   source instruction. X/Y coordinates are optional layout values.
5. For a Record field, bind its record input before choosing **Field to
   extract**. For Make record, choose **Constructed record type** before
   entering its field bindings.



| Set Local node ID | Click / configure | Set these input sources | Optional X, Y |
| --- | --- | --- | --- |
| `count` | Search **Collection count** → **Add** | **values source** → **Input · value** | `0, 0` |
| `rank` | Search **Add** → **Add** | **left source** → **count.result**<br>**right source** → **Typed literal**; integer `1` | `340, 0` |
| `task` | Search **My C016** → **Add**; use [your C016](#component-c016); **Execution mode → Fold collection**; **Maximum iterations → 16**; **Iteration evidence → Summary only** | **target source** → **rank.result**<br>**value source** → **Typed literal**; enter [L010](#literal-l010) using the literal-entry instructions above<br>**values source** → **Input · tasks** | `680, 0` |
| `cursor` | Search **My C017** → **Add**; use [your C017](#component-c017); **Execution mode → Fold collection**; **Maximum iterations → 16**; **Iteration evidence → Summary only** | **value source** → **Typed literal**; integer `1`<br>**values source** → **Input · value** | `1020, 0` |
| `c` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → wcet** | **value source** → **task.result** | `0, 200` |
| `t` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → period** | **value source** → **task.result** | `340, 200` |
| `positive` | Search **Less than** → **Add** | **left source** → **Typed literal**; integer `0`<br>**right source** → **t.result** | `680, 200` |
| `safeT` | Search **Select** → **Add** | **condition source** → **positive.result**<br>**falseValue source** → **Typed literal**; integer `1`<br>**trueValue source** → **t.result** | `1020, 200` |
| `unitsPerC` | Search **Integer divide** → **Add** | **left source** → **Input · hyperperiod**<br>**right source** → **safeT.result** | `0, 400` |
| `units` | Search **Multiply** → **Add** | **left source** → **c.result**<br>**right source** → **unitsPerC.result** | `340, 400` |
| `choose` | Search **My C020** → **Add**; use [your C020](#component-c020); **Execution mode → Fold collection**; **Maximum iterations → 16**; **Iteration evidence → Summary only** | **assignedTasks source** → **Input · value**<br>**cursor source** → **cursor.result**<br>**heuristic source** → **Input · heuristic**<br>**hyperperiod source** → **Input · hyperperiod**<br>**taskUnits source** → **units.result**<br>**value source** → **Typed literal**; enter [L011](#literal-l011) using the literal-entry instructions above<br>**values source** → **Input · cores** | `680, 400` |
| `chosen` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → coreId** | **value source** → **choose.result** | `1020, 400` |
| `tasktaskId` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → taskId** | **value source** → **task.result** | `0, 600` |
| `taskorder` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → order** | **value source** → **task.result** | `340, 600` |
| `taskoffset` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → offset** | **value source** → **task.result** | `680, 600` |
| `taskwcet` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → wcet** | **value source** → **task.result** | `1020, 600` |
| `taskdeadline` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → deadline** | **value source** → **task.result** | `0, 800` |
| `taskperiod` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → period** | **value source** → **task.result** | `340, 800` |
| `taskrank` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → rank** | **value source** → **task.result** | `680, 800` |
| `single` | Search **Equal** → **Add** | **left source** → **Input · coreCount**<br>**right source** → **Typed literal**; integer `1` | `1020, 800` |
| `assignedCore` | Search **Select** → **Add** | **condition source** → **single.result**<br>**falseValue source** → **chosen.result**<br>**trueValue source** → **Typed literal**; integer `1` | `0, 1000` |
| `assigned` | Search **Make record** → **Add**; **Constructed record type → P.Task** first, then fill its fields | **coreId source** → **assignedCore.result**<br>**deadline source** → **taskdeadline.result**<br>**offset source** → **taskoffset.result**<br>**order source** → **taskorder.result**<br>**period source** → **taskperiod.result**<br>**rank source** → **taskrank.result**<br>**taskId source** → **tasktaskId.result**<br>**wcet source** → **taskwcet.result** | `340, 1000` |
| `append` | Search **Append record** → **Add** | **value source** → **assigned.result**<br>**values source** → **Input · value** | `680, 1000` |
| `n` | Search **Collection count** → **Add** | **values source** → **Input · tasks** | `1020, 1000` |
| `finished` | Search **Less or equal** → **Add** | **left source** → **n.result**<br>**right source** → **rank.result** | `0, 1200` |
| `failed` | Search **Equal** → **Add** | **left source** → **assignedCore.result**<br>**right source** → **Typed literal**; integer `0` | `340, 1200` |
| `done` | Search **Or** → **Add** | **left source** → **finished.result**<br>**right source** → **failed.result** | `680, 1200` |

**Expected:** all **27 nodes** exist and every row's input controls have a
source. A red Unbound or Unresolved control still needs correction.

**Step 4 — Bind the public outputs and validate**

In the right inspector, scroll to **Public output bindings**. Set each named
output's source as follows:



| Public output control | Choose its source |
| --- | --- |
| **Output done source** | **done.result** |
| **Output value source** | **append.result** |

Click **Validate composition**. Expect a notice beginning **Valid typed
composition**, with no validation issue list. This checks the graph's structure
and exact types; it does not by itself prove the mathematical result.



**Step 5 — Record the test status honestly**

This reference helper has **no supplied standalone definition case**. Do not
copy an observed output into Expected and call it independent verification.
You may enter a paper-derived helper example from the learning guide. Otherwise
record **structure validated; behavior awaiting parent tests**, then assemble
and test its calling public root ([C026](#component-c026)).

A zero-case test report is **Unverified**. Publishing this helper for parent
assembly does not change that status.


**Step 6 — Publish, export and stop this component lesson**

1. Click **File → Install bundle**. Expect **Exact bundle installed**.
2. Click **File → Export bundle**. Keep the downloaded JSON; optionally rename
   a saved copy to `C021-place-task-step.bundle.json`.
3. Record `C021 → practice.sdl.scheduling.project.place-task-step @ 1.0.0` and the actual exported root
   digest in your learning log. Do not copy the reference digest.
4. When a later table says **Add My C021**, search for your published display
   name and add that component. Do not import its bundle over the parent draft.

**Stop:** the required nodes, ports and output bindings are present; validation
succeeds; the helper is marked awaiting independent/parent tests; and your personal
bundle has been exported. Start the next component only after saving this one.

<a id="component-c022"></a>

### C022 · Find task by order

Reference package: `sdl.scheduling.project.find-task-by-order` @ `1.0.0`

A bounded exact-key scan uses a typed sentinel instead of unsafe empty collection indexing.

Reference profile: `collections`. Exact Data contracts used: `P`, `A`.


**Step 1 — Open a blank calculation and name it**

1. In the full Calculation editor, click **File → New definition**. Keep an
   export of the previous component before replacing its draft.
2. Click **Contract → Definition identity & description**. Enter these values:

| Field | Enter |
| --- | --- |
| Namespaced ID | `practice.sdl.scheduling.project.find-task-by-order` |
| Exact version | `1.0.0` |
| Display name | `My C022 · Find task by order` |
| Author | Your own name |
| License | `MIT` |
| Design level | Component |
| Description | Explain the purpose stated immediately above in your own words |

**Expected:** the editor title identifies your personal component. The reference
package identity above is only a lookup key, not the ID to publish over.

**Step 2 — Enable its types and add its ports**

1. Click **File** and scroll inside the command panel to **Structured data &
   contracts**. Expand it. Click **Enable structured data** if it is shown.
2. In **Installed data contract**, select and **Embed data contract** for: **P** = `sdl.scheduling.project @ 1.0.0`; **A** = `sdl.scheduling.project.preparation @ 1.0.0`.
3. Confirm those contract names appear below the picker.

Click **Structure → Typed interface**. For **each row** below, click the named
**Add input** or **Add output** button, set **Port name**, then select the exact
**Port type**. **P.Task** means the Task record from P, not a collection;
**collection&lt;P.Task&gt;** means its record collection.

| Click | Set Port name | Select Port type |
| --- | --- | --- |
| **Public inputs → Add input** | `value` | `P.Task` |
| **Public inputs → Add input** | `item` | `P.Task` |
| **Public inputs → Add input** | `target` | `integer` |
| **Public outputs → Add output** | `value` | `P.Task` |

**Expected:** the interface lists **3 inputs** and **1 outputs** with the names
above. Fix missing/unresolved types before placing nodes.

**Step 3 — Place and configure every node**

1. Click **Behavior → Composition**. If needed, click **Show library** and
   **Show inspector**.
2. In **Execution limits**, select **Execution profile → Collection processing**.
3. Work down the next table in order. Search for the stated palette item and
   click its **Add** button. Select the newly placed node.
4. Set **Local node ID** to the first column exactly; click outside the field
   to apply it. Then follow that row's field/type/mode action and every input
   source instruction. X/Y coordinates are optional layout values.
5. For a Record field, bind its record input before choosing **Field to
   extract**. For Make record, choose **Constructed record type** before
   entering its field bindings.



| Set Local node ID | Click / configure | Set these input sources | Optional X, Y |
| --- | --- | --- | --- |
| `actual` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → order** | **value source** → **Input · item** | `0, 0` |
| `same` | Search **Equal** → **Add** | **left source** → **actual.result**<br>**right source** → **Input · target** | `340, 0` |
| `match` | Search **Select** → **Add** | **condition source** → **same.result**<br>**falseValue source** → **Input · value**<br>**trueValue source** → **Input · item** | `680, 0` |

**Expected:** all **3 nodes** exist and every row's input controls have a
source. A red Unbound or Unresolved control still needs correction.

**Step 4 — Bind the public outputs and validate**

In the right inspector, scroll to **Public output bindings**. Set each named
output's source as follows:



| Public output control | Choose its source |
| --- | --- |
| **Output value source** | **match.result** |

Click **Validate composition**. Expect a notice beginning **Valid typed
composition**, with no validation issue list. This checks the graph's structure
and exact types; it does not by itself prove the mathematical result.



**Step 5 — Record the test status honestly**

This reference helper has **no supplied standalone definition case**. Do not
copy an observed output into Expected and call it independent verification.
You may enter a paper-derived helper example from the learning guide. Otherwise
record **structure validated; behavior awaiting parent tests**, then assemble
and test its calling public root ([C026](#component-c026)).

A zero-case test report is **Unverified**. Publishing this helper for parent
assembly does not change that status.


**Step 6 — Publish, export and stop this component lesson**

1. Click **File → Install bundle**. Expect **Exact bundle installed**.
2. Click **File → Export bundle**. Keep the downloaded JSON; optionally rename
   a saved copy to `C022-find-task-by-order.bundle.json`.
3. Record `C022 → practice.sdl.scheduling.project.find-task-by-order @ 1.0.0` and the actual exported root
   digest in your learning log. Do not copy the reference digest.
4. When a later table says **Add My C022**, search for your published display
   name and add that component. Do not import its bundle over the parent draft.

**Stop:** the required nodes, ports and output bindings are present; validation
succeeds; the helper is marked awaiting independent/parent tests; and your personal
bundle has been exported. Start the next component only after saving this one.

<a id="component-c023"></a>

### C023 · Restore original row ordering

Reference package: `sdl.scheduling.project.restore-row-order-step` @ `1.0.0`

The assigned collection retains the original task row order, independently of placement order.

Reference profile: `collections`. Exact Data contracts used: `P`, `A`.


**Step 1 — Open a blank calculation and name it**

1. In the full Calculation editor, click **File → New definition**. Keep an
   export of the previous component before replacing its draft.
2. Click **Contract → Definition identity & description**. Enter these values:

| Field | Enter |
| --- | --- |
| Namespaced ID | `practice.sdl.scheduling.project.restore-row-order-step` |
| Exact version | `1.0.0` |
| Display name | `My C023 · Restore original row ordering` |
| Author | Your own name |
| License | `MIT` |
| Design level | Component |
| Description | Explain the purpose stated immediately above in your own words |

**Expected:** the editor title identifies your personal component. The reference
package identity above is only a lookup key, not the ID to publish over.

**Step 2 — Enable its types and add its ports**

1. Click **File** and scroll inside the command panel to **Structured data &
   contracts**. Expand it. Click **Enable structured data** if it is shown.
2. In **Installed data contract**, select and **Embed data contract** for: **P** = `sdl.scheduling.project @ 1.0.0`; **A** = `sdl.scheduling.project.preparation @ 1.0.0`.
3. Confirm those contract names appear below the picker.

Click **Structure → Typed interface**. For **each row** below, click the named
**Add input** or **Add output** button, set **Port name**, then select the exact
**Port type**. **P.Task** means the Task record from P, not a collection;
**collection&lt;P.Task&gt;** means its record collection.

| Click | Set Port name | Select Port type |
| --- | --- | --- |
| **Public inputs → Add input** | `value` | `collection<P.Task>` |
| **Public inputs → Add input** | `item` | `P.Task` |
| **Public inputs → Add input** | `assignedTasks` | `collection<P.Task>` |
| **Public outputs → Add output** | `value` | `collection<P.Task>` |

**Expected:** the interface lists **3 inputs** and **1 outputs** with the names
above. Fix missing/unresolved types before placing nodes.

**Step 3 — Place and configure every node**

1. Click **Behavior → Composition**. If needed, click **Show library** and
   **Show inspector**.
2. In **Execution limits**, select **Execution profile → Collection processing**.
3. Work down the next table in order. Search for the stated palette item and
   click its **Add** button. Select the newly placed node.
4. Set **Local node ID** to the first column exactly; click outside the field
   to apply it. Then follow that row's field/type/mode action and every input
   source instruction. X/Y coordinates are optional layout values.
5. For a Record field, bind its record input before choosing **Field to
   extract**. For Make record, choose **Constructed record type** before
   entering its field bindings.



| Set Local node ID | Click / configure | Set these input sources | Optional X, Y |
| --- | --- | --- | --- |
| `order` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → order** | **value source** → **Input · item** | `0, 0` |
| `find` | Search **My C022** → **Add**; use [your C022](#component-c022); **Execution mode → Fold collection**; **Maximum iterations → 16**; **Iteration evidence → Summary only** | **target source** → **order.result**<br>**value source** → **Typed literal**; enter [L010](#literal-l010) using the literal-entry instructions above<br>**values source** → **Input · assignedTasks** | `340, 0` |
| `foundOrder` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → order** | **value source** → **find.result** | `680, 0` |
| `present` | Search **Less than** → **Add** | **left source** → **Typed literal**; integer `0`<br>**right source** → **foundOrder.result** | `1020, 0` |
| `item` | Search **Select** → **Add** | **condition source** → **present.result**<br>**falseValue source** → **Input · item**<br>**trueValue source** → **find.result** | `0, 200` |
| `append` | Search **Append record** → **Add** | **value source** → **item.result**<br>**values source** → **Input · value** | `340, 200` |

**Expected:** all **6 nodes** exist and every row's input controls have a
source. A red Unbound or Unresolved control still needs correction.

**Step 4 — Bind the public outputs and validate**

In the right inspector, scroll to **Public output bindings**. Set each named
output's source as follows:



| Public output control | Choose its source |
| --- | --- |
| **Output value source** | **append.result** |

Click **Validate composition**. Expect a notice beginning **Valid typed
composition**, with no validation issue list. This checks the graph's structure
and exact types; it does not by itself prove the mathematical result.



**Step 5 — Record the test status honestly**

This reference helper has **no supplied standalone definition case**. Do not
copy an observed output into Expected and call it independent verification.
You may enter a paper-derived helper example from the learning guide. Otherwise
record **structure validated; behavior awaiting parent tests**, then assemble
and test its calling public root ([C026](#component-c026)).

A zero-case test report is **Unverified**. Publishing this helper for parent
assembly does not change that status.


**Step 6 — Publish, export and stop this component lesson**

1. Click **File → Install bundle**. Expect **Exact bundle installed**.
2. Click **File → Export bundle**. Keep the downloaded JSON; optionally rename
   a saved copy to `C023-restore-row-order-step.bundle.json`.
3. Record `C023 → practice.sdl.scheduling.project.restore-row-order-step @ 1.0.0` and the actual exported root
   digest in your learning log. Do not copy the reference digest.
4. When a later table says **Add My C023**, search for your published display
   name and add that component. Do not import its bundle over the parent draft.

**Stop:** the required nodes, ports and output bindings are present; validation
succeeds; the helper is marked awaiting independent/parent tests; and your personal
bundle has been exported. Start the next component only after saving this one.

<a id="component-c024"></a>

### C024 · Record final physical core loads

Reference package: `sdl.scheduling.project.final-core-load-step` @ `1.0.0`

Exact loads use the same checked hyperperiod denominator as the partitioner.

Reference profile: `collections`. Exact Data contracts used: `P`, `A`.


**Step 1 — Open a blank calculation and name it**

1. In the full Calculation editor, click **File → New definition**. Keep an
   export of the previous component before replacing its draft.
2. Click **Contract → Definition identity & description**. Enter these values:

| Field | Enter |
| --- | --- |
| Namespaced ID | `practice.sdl.scheduling.project.final-core-load-step` |
| Exact version | `1.0.0` |
| Display name | `My C024 · Record final physical core loads` |
| Author | Your own name |
| License | `MIT` |
| Design level | Component |
| Description | Explain the purpose stated immediately above in your own words |

**Expected:** the editor title identifies your personal component. The reference
package identity above is only a lookup key, not the ID to publish over.

**Step 2 — Enable its types and add its ports**

1. Click **File** and scroll inside the command panel to **Structured data &
   contracts**. Expand it. Click **Enable structured data** if it is shown.
2. In **Installed data contract**, select and **Embed data contract** for: **P** = `sdl.scheduling.project @ 1.0.0`; **A** = `sdl.scheduling.project.preparation @ 1.0.0`.
3. Confirm those contract names appear below the picker.

Click **Structure → Typed interface**. For **each row** below, click the named
**Add input** or **Add output** button, set **Port name**, then select the exact
**Port type**. **P.Task** means the Task record from P, not a collection;
**collection&lt;P.Task&gt;** means its record collection.

| Click | Set Port name | Select Port type |
| --- | --- | --- |
| **Public inputs → Add input** | `value` | `collection<P.Core>` |
| **Public inputs → Add input** | `item` | `P.Core` |
| **Public inputs → Add input** | `tasks` | `collection<P.Task>` |
| **Public inputs → Add input** | `hyperperiod` | `integer` |
| **Public outputs → Add output** | `value` | `collection<P.Core>` |

**Expected:** the interface lists **4 inputs** and **1 outputs** with the names
above. Fix missing/unresolved types before placing nodes.

**Step 3 — Place and configure every node**

1. Click **Behavior → Composition**. If needed, click **Show library** and
   **Show inspector**.
2. In **Execution limits**, select **Execution profile → Collection processing**.
3. Work down the next table in order. Search for the stated palette item and
   click its **Add** button. Select the newly placed node.
4. Set **Local node ID** to the first column exactly; click outside the field
   to apply it. Then follow that row's field/type/mode action and every input
   source instruction. X/Y coordinates are optional layout values.
5. For a Record field, bind its record input before choosing **Field to
   extract**. For Make record, choose **Constructed record type** before
   entering its field bindings.



| Set Local node ID | Click / configure | Set these input sources | Optional X, Y |
| --- | --- | --- | --- |
| `id` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → coreId** | **value source** → **Input · item** | `0, 0` |
| `load` | Search **My C018** → **Add**; use [your C018](#component-c018); **Execution mode → Fold collection**; **Maximum iterations → 16**; **Iteration evidence → Summary only** | **coreId source** → **id.result**<br>**hyperperiod source** → **Input · hyperperiod**<br>**value source** → **Typed literal**; integer `0`<br>**values source** → **Input · tasks** | `340, 0` |
| `core` | Search **Make record** → **Add**; **Constructed record type → P.Core** first, then fill its fields | **coreId source** → **id.result**<br>**loadUnits source** → **load.result** | `680, 0` |
| `append` | Search **Append record** → **Add** | **value source** → **core.result**<br>**values source** → **Input · value** | `1020, 0` |

**Expected:** all **4 nodes** exist and every row's input controls have a
source. A red Unbound or Unresolved control still needs correction.

**Step 4 — Bind the public outputs and validate**

In the right inspector, scroll to **Public output bindings**. Set each named
output's source as follows:



| Public output control | Choose its source |
| --- | --- |
| **Output value source** | **append.result** |

Click **Validate composition**. Expect a notice beginning **Valid typed
composition**, with no validation issue list. This checks the graph's structure
and exact types; it does not by itself prove the mathematical result.



**Step 5 — Record the test status honestly**

This reference helper has **no supplied standalone definition case**. Do not
copy an observed output into Expected and call it independent verification.
You may enter a paper-derived helper example from the learning guide. Otherwise
record **structure validated; behavior awaiting parent tests**, then assemble
and test its calling public root ([C026](#component-c026)).

A zero-case test report is **Unverified**. Publishing this helper for parent
assembly does not change that status.


**Step 6 — Publish, export and stop this component lesson**

1. Click **File → Install bundle**. Expect **Exact bundle installed**.
2. Click **File → Export bundle**. Keep the downloaded JSON; optionally rename
   a saved copy to `C024-final-core-load-step.bundle.json`.
3. Record `C024 → practice.sdl.scheduling.project.final-core-load-step @ 1.0.0` and the actual exported root
   digest in your learning log. Do not copy the reference digest.
4. When a later table says **Add My C024**, search for your published display
   name and add that component. Do not import its bundle over the parent draft.

**Stop:** the required nodes, ports and output bindings are present; validation
succeeds; the helper is marked awaiting independent/parent tests; and your personal
bundle has been exported. Start the next component only after saving this one.

<a id="component-c025"></a>

### C025 · Detect a failed placement

Reference package: `sdl.scheduling.project.unassigned-task-step` @ `1.0.0`

Detects the retained zero-core task witness without truncating the result.

Reference profile: `collections`. Exact Data contracts used: `P`, `A`.


**Step 1 — Open a blank calculation and name it**

1. In the full Calculation editor, click **File → New definition**. Keep an
   export of the previous component before replacing its draft.
2. Click **Contract → Definition identity & description**. Enter these values:

| Field | Enter |
| --- | --- |
| Namespaced ID | `practice.sdl.scheduling.project.unassigned-task-step` |
| Exact version | `1.0.0` |
| Display name | `My C025 · Detect a failed placement` |
| Author | Your own name |
| License | `MIT` |
| Design level | Component |
| Description | Explain the purpose stated immediately above in your own words |

**Expected:** the editor title identifies your personal component. The reference
package identity above is only a lookup key, not the ID to publish over.

**Step 2 — Enable its types and add its ports**

1. Click **File** and scroll inside the command panel to **Structured data &
   contracts**. Expand it. Click **Enable structured data** if it is shown.
2. In **Installed data contract**, select and **Embed data contract** for: **P** = `sdl.scheduling.project @ 1.0.0`; **A** = `sdl.scheduling.project.preparation @ 1.0.0`.
3. Confirm those contract names appear below the picker.

Click **Structure → Typed interface**. For **each row** below, click the named
**Add input** or **Add output** button, set **Port name**, then select the exact
**Port type**. **P.Task** means the Task record from P, not a collection;
**collection&lt;P.Task&gt;** means its record collection.

| Click | Set Port name | Select Port type |
| --- | --- | --- |
| **Public inputs → Add input** | `value` | `boolean` |
| **Public inputs → Add input** | `item` | `P.Task` |
| **Public outputs → Add output** | `value` | `boolean` |

**Expected:** the interface lists **2 inputs** and **1 outputs** with the names
above. Fix missing/unresolved types before placing nodes.

**Step 3 — Place and configure every node**

1. Click **Behavior → Composition**. If needed, click **Show library** and
   **Show inspector**.
2. In **Execution limits**, select **Execution profile → Collection processing**.
3. Work down the next table in order. Search for the stated palette item and
   click its **Add** button. Select the newly placed node.
4. Set **Local node ID** to the first column exactly; click outside the field
   to apply it. Then follow that row's field/type/mode action and every input
   source instruction. X/Y coordinates are optional layout values.
5. For a Record field, bind its record input before choosing **Field to
   extract**. For Make record, choose **Constructed record type** before
   entering its field bindings.



| Set Local node ID | Click / configure | Set these input sources | Optional X, Y |
| --- | --- | --- | --- |
| `id` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → coreId** | **value source** → **Input · item** | `0, 0` |
| `zero` | Search **Equal** → **Add** | **left source** → **id.result**<br>**right source** → **Typed literal**; integer `0` | `340, 0` |
| `next` | Search **Or** → **Add** | **left source** → **Input · value**<br>**right source** → **zero.result** | `680, 0` |

**Expected:** all **3 nodes** exist and every row's input controls have a
source. A red Unbound or Unresolved control still needs correction.

**Step 4 — Bind the public outputs and validate**

In the right inspector, scroll to **Public output bindings**. Set each named
output's source as follows:



| Public output control | Choose its source |
| --- | --- |
| **Output value source** | **next.result** |

Click **Validate composition**. Expect a notice beginning **Valid typed
composition**, with no validation issue list. This checks the graph's structure
and exact types; it does not by itself prove the mathematical result.



**Step 5 — Record the test status honestly**

This reference helper has **no supplied standalone definition case**. Do not
copy an observed output into Expected and call it independent verification.
You may enter a paper-derived helper example from the learning guide. Otherwise
record **structure validated; behavior awaiting parent tests**, then assemble
and test its calling public root ([C026](#component-c026)).

A zero-case test report is **Unverified**. Publishing this helper for parent
assembly does not change that status.


**Step 6 — Publish, export and stop this component lesson**

1. Click **File → Install bundle**. Expect **Exact bundle installed**.
2. Click **File → Export bundle**. Keep the downloaded JSON; optionally rename
   a saved copy to `C025-unassigned-task-step.bundle.json`.
3. Record `C025 → practice.sdl.scheduling.project.unassigned-task-step @ 1.0.0` and the actual exported root
   digest in your learning log. Do not copy the reference digest.
4. When a later table says **Add My C025**, search for your published display
   name and add that component. Do not import its bundle over the parent draft.

**Stop:** the required nodes, ports and output bindings are present; validation
succeeds; the helper is marked awaiting independent/parent tests; and your personal
bundle has been exported. Start the next component only after saving this one.

<a id="component-c026"></a>

### C026 · Validate and partition project tasks

Reference package: `sdl.scheduling.project.partition` @ `1.0.0`

Stable exact-utilization FF/NF/BF/WF placement, with checked common denominator and original-row output order. One core bypasses packing; missing capacity remains inconclusive.

Reference profile: `collections`. Exact Data contracts used: `P`, `A`.


**Step 1 — Open a blank calculation and name it**

1. In the full Calculation editor, click **File → New definition**. Keep an
   export of the previous component before replacing its draft.
2. Click **Contract → Definition identity & description**. Enter these values:

| Field | Enter |
| --- | --- |
| Namespaced ID | `practice.sdl.scheduling.project.partition` |
| Exact version | `1.0.0` |
| Display name | `My C026 · Validate and partition project tasks` |
| Author | Your own name |
| License | `MIT` |
| Design level | Component |
| Description | Explain the purpose stated immediately above in your own words |

**Expected:** the editor title identifies your personal component. The reference
package identity above is only a lookup key, not the ID to publish over.

**Step 2 — Enable its types and add its ports**

1. Click **File** and scroll inside the command panel to **Structured data &
   contracts**. Expand it. Click **Enable structured data** if it is shown.
2. In **Installed data contract**, select and **Embed data contract** for: **P** = `sdl.scheduling.project @ 1.0.0`; **A** = `sdl.scheduling.project.preparation @ 1.0.0`.
3. Confirm those contract names appear below the picker.

Click **Structure → Typed interface**. For **each row** below, click the named
**Add input** or **Add output** button, set **Port name**, then select the exact
**Port type**. **P.Task** means the Task record from P, not a collection;
**collection&lt;P.Task&gt;** means its record collection.

| Click | Set Port name | Select Port type |
| --- | --- | --- |
| **Public inputs → Add input** | `tasks` | `collection<P.Task>` |
| **Public inputs → Add input** | `request` | `P.Request` |
| **Public outputs → Add output** | `assignedTasks` | `collection<P.Task>` |
| **Public outputs → Add output** | `cores` | `collection<P.Core>` |
| **Public outputs → Add output** | `hyperperiod` | `integer` |
| **Public outputs → Add output** | `valid` | `boolean` |
| **Public outputs → Add output** | `complete` | `boolean` |
| **Public outputs → Add output** | `failed` | `boolean` |
| **Public outputs → Add output** | `reason` | `string` |
| **Public outputs → Add output** | `proceed` | `boolean` |
| **Public outputs → Add output** | `result` | `P.PreparationResult` |

**Expected:** the interface lists **2 inputs** and **9 outputs** with the names
above. Fix missing/unresolved types before placing nodes.

**Step 3 — Place and configure every node**

1. Click **Behavior → Composition**. If needed, click **Show library** and
   **Show inspector**.
2. In **Execution limits**, select **Execution profile → Collection processing**.
3. Work down the next table in order. Search for the stated palette item and
   click its **Add** button. Select the newly placed node.
4. Set **Local node ID** to the first column exactly; click outside the field
   to apply it. Then follow that row's field/type/mode action and every input
   source instruction. X/Y coordinates are optional layout values.
5. For a Record field, bind its record input before choosing **Field to
   extract**. For Make record, choose **Constructed record type** before
   entering its field bindings.



| Set Local node ID | Click / configure | Set these input sources | Optional X, Y |
| --- | --- | --- | --- |
| `validate` | Search **My C008** → **Add**; use [your C008](#component-c008); **Execution mode → Once** | **request source** → **Input · request**<br>**tasks source** → **Input · tasks** | `0, 0` |
| `admitted0` | Search **And** → **Add** | **left source** → **validate.valid**<br>**right source** → **validate.complete** | `340, 0` |
| `safeTasks` | Search **Select** → **Add** | **condition source** → **admitted0.result**<br>**falseValue source** → **Typed literal**; exact **collection<P.Task>**; leave **0 records**<br>**trueValue source** → **Input · tasks** | `680, 0` |
| `lcm` | Search **My C010** → **Add**; use [your C010](#component-c010); **Execution mode → Fold collection**; **Maximum iterations → 16**; **Iteration evidence → Summary only** | **value source** → **Typed literal**; enter [L012](#literal-l012) using the literal-entry instructions above<br>**values source** → **safeTasks.result** | `1020, 0` |
| `h` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → h** | **value source** → **lcm.result** | `0, 200` |
| `arithmetic` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → complete** | **value source** → **lcm.result** | `340, 200` |
| `ready0` | Search **And** → **Add** | **left source** → **admitted0.result**<br>**right source** → **arithmetic.result** | `680, 200` |
| `boundedTasks` | Search **Select** → **Add** | **condition source** → **ready0.result**<br>**falseValue source** → **Typed literal**; exact **collection<P.Task>**; leave **0 records**<br>**trueValue source** → **safeTasks.result** | `1020, 200` |
| `sort` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → sortOrder** | **value source** → **Input · request** | `0, 400` |
| `rank` | Search **My C013** → **Add**; use [your C013](#component-c013); **Execution mode → Fold collection**; **Maximum iterations → 16**; **Iteration evidence → Summary only** | **sortOrder source** → **sort.result**<br>**tasks source** → **boundedTasks.result**<br>**value source** → **Typed literal**; exact **collection<P.Task>**; leave **0 records**<br>**values source** → **boundedTasks.result** | `340, 400` |
| `coreCount` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → coreCount** | **value source** → **Input · request** | `680, 400` |
| `effectiveCount` | Search **My C014** → **Add**; use [your C014](#component-c014); **Execution mode → Once** | **requested source** → **coreCount.result**<br>**taskCount source** → **validate.taskCount** | `1020, 400` |
| `safeCount` | Search **Select** → **Add** | **condition source** → **ready0.result**<br>**falseValue source** → **Typed literal**; integer `1`<br>**trueValue source** → **effectiveCount.count** | `0, 600` |
| `cores` | Search **My C015** → **Add**; use [your C015](#component-c015); **Execution mode → Repeat until done**; **Maximum iterations → 16**; **Iteration evidence → Summary only** | **coreCount source** → **safeCount.result**<br>**value source** → **Typed literal**; exact **collection<P.Core>**; leave **0 records** | `340, 600` |
| `heuristic` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → heuristic** | **value source** → **Input · request** | `680, 600` |
| `place` | Search **My C021** → **Add**; use [your C021](#component-c021); **Execution mode → Repeat until done**; **Maximum iterations → 16**; **Iteration evidence → Summary only** | **coreCount source** → **coreCount.result**<br>**cores source** → **cores.result**<br>**heuristic source** → **heuristic.result**<br>**hyperperiod source** → **h.result**<br>**tasks source** → **rank.result**<br>**value source** → **Typed literal**; exact **collection<P.Task>**; leave **0 records** | `1020, 600` |
| `restore` | Search **My C023** → **Add**; use [your C023](#component-c023); **Execution mode → Fold collection**; **Maximum iterations → 16**; **Iteration evidence → Summary only** | **assignedTasks source** → **place.result**<br>**value source** → **Typed literal**; exact **collection<P.Task>**; leave **0 records**<br>**values source** → **rank.result** | `0, 800` |
| `loads` | Search **My C024** → **Add**; use [your C024](#component-c024); **Execution mode → Fold collection**; **Maximum iterations → 16**; **Iteration evidence → Summary only** | **hyperperiod source** → **h.result**<br>**tasks source** → **restore.result**<br>**value source** → **Typed literal**; exact **collection<P.Core>**; leave **0 records**<br>**values source** → **cores.result** | `340, 800` |
| `failed` | Search **My C025** → **Add**; use [your C025](#component-c025); **Execution mode → Fold collection**; **Maximum iterations → 16**; **Iteration evidence → Summary only** | **value source** → **Typed literal**; Boolean **false**<br>**values source** → **restore.result** | `680, 800` |
| `complete0` | Search **And** → **Add** | **left source** → **validate.complete**<br>**right source** → **arithmetic.result** | `1020, 800` |
| `complete1` | Search **And** → **Add** | **left source** → **complete0.result**<br>**right source** → **place.completed** | `0, 1000` |
| `placementReason` | Search **Select** → **Add** | **condition source** → **failed.result**<br>**falseValue source** → **Typed literal**; string `prepared`<br>**trueValue source** → **Typed literal**; string `partition_failed` | `340, 1000` |
| `completeReason` | Search **Select** → **Add** | **condition source** → **complete1.result**<br>**falseValue source** → **Typed literal**; string `preparation_capacity_exceeded`<br>**trueValue source** → **placementReason.result** | `680, 1000` |
| `reason` | Search **Select** → **Add** | **condition source** → **validate.valid**<br>**falseValue source** → **validate.reason**<br>**trueValue source** → **completeReason.result** | `1020, 1000` |
| `result` | Search **My C006** → **Add**; use [your C006](#component-c006); **Execution mode → Once** | **complete source** → **complete1.result**<br>**failed source** → **failed.result**<br>**reason source** → **reason.result**<br>**valid source** → **validate.valid** | `0, 1200` |

**Expected:** all **25 nodes** exist and every row's input controls have a
source. A red Unbound or Unresolved control still needs correction.

**Step 4 — Bind the public outputs and validate**

In the right inspector, scroll to **Public output bindings**. Set each named
output's source as follows:



| Public output control | Choose its source |
| --- | --- |
| **Output assignedTasks source** | **restore.result** |
| **Output complete source** | **complete1.result** |
| **Output cores source** | **loads.result** |
| **Output failed source** | **failed.result** |
| **Output hyperperiod source** | **h.result** |
| **Output proceed source** | **result.proceed** |
| **Output reason source** | **reason.result** |
| **Output result source** | **result.result** |
| **Output valid source** | **validate.valid** |

Click **Validate composition**. Expect a notice beginning **Valid typed
composition**, with no validation issue list. This checks the graph's structure
and exact types; it does not by itself prove the mathematical result.



**Step 5 — Enter and run its 2 independent definition cases**

1. Click **Execution → Evaluate & test**.
2. Click **Add test case** for the first numbered case below. Set **Test name**
   to that case's title.
3. For each Input row, fill **Test input PORT**. For each Expected row, fill
   **Expected PORT**. Enter every declared field and preserve the exact record
   type; use the linked literal's field list for structured values.
4. Repeat **Add test case** for the remaining cases. **Selected test** lets you
   return to a case; the interface has no Duplicate test case button.
5. Click **Run definition tests**. Expect all **2 cases** to pass. Stop and
   inspect a failed output before installing this version.

The following values were supplied independently in the reference; they are
not copied from an evaluation of the graph you have just built.

Native definition cases (complete public inputs and expected outputs):

**1. Placement rank preserves original row order**

| Direction | Port | Value |
| --- | --- | --- |
| Input | `request` | [L003](#literal-l003) |
| Input | `tasks` | [L004](#literal-l004) |
| Expected | `assignedTasks` | [L013](#literal-l013) |
| Expected | `complete` | `true` |
| Expected | `cores` | [L014](#literal-l014) |
| Expected | `failed` | `false` |
| Expected | `hyperperiod` | `12` |
| Expected | `proceed` | `true` |
| Expected | `reason` | `"prepared"` |
| Expected | `result` | [L015](#literal-l015) |
| Expected | `valid` | `true` |


**2. Failed packing retains the unplaced task**

| Direction | Port | Value |
| --- | --- | --- |
| Input | `request` | [L016](#literal-l016) |
| Input | `tasks` | [L017](#literal-l017) |
| Expected | `assignedTasks` | [L018](#literal-l018) |
| Expected | `complete` | `true` |
| Expected | `cores` | [L019](#literal-l019) |
| Expected | `failed` | `true` |
| Expected | `hyperperiod` | `5` |
| Expected | `proceed` | `false` |
| Expected | `reason` | `"partition_failed"` |
| Expected | `result` | [L020](#literal-l020) |
| Expected | `valid` | `true` |


**Step 6 — Publish, export and stop this component lesson**

1. Click **File → Install bundle**. Expect **Exact bundle installed**.
2. Click **File → Export bundle**. Keep the downloaded JSON; optionally rename
   a saved copy to `C026-partition.bundle.json`.
3. Record `C026 → practice.sdl.scheduling.project.partition @ 1.0.0` and the actual exported root
   digest in your learning log. Do not copy the reference digest.
4. When a later table says **Add My C026**, search for your published display
   name and add that component. Do not import its bundle over the parent draft.

**Stop:** the required nodes, ports and output bindings are present; validation
succeeds; all 2 supplied cases pass; and your personal
bundle has been exported. Start the next component only after saving this one.

<a id="component-c027"></a>

### C027 · Check assigned task and denominator

Reference package: `sdl.scheduling.project.assigned-validity-step` @ `1.0.0`

Every task must have a physical core and a period dividing the checked positive utilization denominator.

Reference profile: `collections`. Exact Data contracts used: `P`, `A`.


**Step 1 — Open a blank calculation and name it**

1. In the full Calculation editor, click **File → New definition**. Keep an
   export of the previous component before replacing its draft.
2. Click **Contract → Definition identity & description**. Enter these values:

| Field | Enter |
| --- | --- |
| Namespaced ID | `practice.sdl.scheduling.project.assigned-validity-step` |
| Exact version | `1.0.0` |
| Display name | `My C027 · Check assigned task and denominator` |
| Author | Your own name |
| License | `MIT` |
| Design level | Component |
| Description | Explain the purpose stated immediately above in your own words |

**Expected:** the editor title identifies your personal component. The reference
package identity above is only a lookup key, not the ID to publish over.

**Step 2 — Enable its types and add its ports**

1. Click **File** and scroll inside the command panel to **Structured data &
   contracts**. Expand it. Click **Enable structured data** if it is shown.
2. In **Installed data contract**, select and **Embed data contract** for: **P** = `sdl.scheduling.project @ 1.0.0`; **A** = `sdl.scheduling.project.preparation @ 1.0.0`.
3. Confirm those contract names appear below the picker.

Click **Structure → Typed interface**. For **each row** below, click the named
**Add input** or **Add output** button, set **Port name**, then select the exact
**Port type**. **P.Task** means the Task record from P, not a collection;
**collection&lt;P.Task&gt;** means its record collection.

| Click | Set Port name | Select Port type |
| --- | --- | --- |
| **Public inputs → Add input** | `value` | `boolean` |
| **Public inputs → Add input** | `item` | `P.Task` |
| **Public inputs → Add input** | `hyperperiod` | `integer` |
| **Public inputs → Add input** | `coreCount` | `integer` |
| **Public outputs → Add output** | `value` | `boolean` |

**Expected:** the interface lists **4 inputs** and **1 outputs** with the names
above. Fix missing/unresolved types before placing nodes.

**Step 3 — Place and configure every node**

1. Click **Behavior → Composition**. If needed, click **Show library** and
   **Show inspector**.
2. In **Execution limits**, select **Execution profile → Collection processing**.
3. Work down the next table in order. Search for the stated palette item and
   click its **Add** button. Select the newly placed node.
4. Set **Local node ID** to the first column exactly; click outside the field
   to apply it. Then follow that row's field/type/mode action and every input
   source instruction. X/Y coordinates are optional layout values.
5. For a Record field, bind its record input before choosing **Field to
   extract**. For Make record, choose **Constructed record type** before
   entering its field bindings.



| Set Local node ID | Click / configure | Set these input sources | Optional X, Y |
| --- | --- | --- | --- |
| `period` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → period** | **value source** → **Input · item** | `0, 0` |
| `coreId` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → coreId** | **value source** → **Input · item** | `340, 0` |
| `units` | Search **Integer divide** → **Add** | **left source** → **Input · hyperperiod**<br>**right source** → **period.result** | `680, 0` |
| `multiple` | Search **Multiply** → **Add** | **left source** → **units.result**<br>**right source** → **period.result** | `1020, 0` |
| `exact` | Search **Equal** → **Add** | **left source** → **multiple.result**<br>**right source** → **Input · hyperperiod** | `0, 200` |
| `positive` | Search **Less than** → **Add** | **left source** → **Typed literal**; integer `0`<br>**right source** → **coreId.result** | `340, 200` |
| `bounded` | Search **Less or equal** → **Add** | **left source** → **coreId.result**<br>**right source** → **Input · coreCount** | `680, 200` |
| `valid0` | Search **And** → **Add** | **left source** → **Input · value**<br>**right source** → **exact.result** | `1020, 200` |
| `valid1` | Search **And** → **Add** | **left source** → **valid0.result**<br>**right source** → **positive.result** | `0, 400` |
| `valid2` | Search **And** → **Add** | **left source** → **valid1.result**<br>**right source** → **bounded.result** | `340, 400` |

**Expected:** all **10 nodes** exist and every row's input controls have a
source. A red Unbound or Unresolved control still needs correction.

**Step 4 — Bind the public outputs and validate**

In the right inspector, scroll to **Public output bindings**. Set each named
output's source as follows:



| Public output control | Choose its source |
| --- | --- |
| **Output value source** | **valid2.result** |

Click **Validate composition**. Expect a notice beginning **Valid typed
composition**, with no validation issue list. This checks the graph's structure
and exact types; it does not by itself prove the mathematical result.



**Step 5 — Record the test status honestly**

This reference helper has **no supplied standalone definition case**. Do not
copy an observed output into Expected and call it independent verification.
You may enter a paper-derived helper example from the learning guide. Otherwise
record **structure validated; behavior awaiting parent tests**, then assemble
and test its calling public root ([C057](#component-c057)).

A zero-case test report is **Unverified**. Publishing this helper for parent
assembly does not change that status.


**Step 6 — Publish, export and stop this component lesson**

1. Click **File → Install bundle**. Expect **Exact bundle installed**.
2. Click **File → Export bundle**. Keep the downloaded JSON; optionally rename
   a saved copy to `C027-assigned-validity-step.bundle.json`.
3. Record `C027 → practice.sdl.scheduling.project.assigned-validity-step @ 1.0.0` and the actual exported root
   digest in your learning log. Do not copy the reference digest.
4. When a later table says **Add My C027**, search for your published display
   name and add that component. Do not import its bundle over the parent draft.

**Stop:** the required nodes, ports and output bindings are present; validation
succeeds; the helper is marked awaiting independent/parent tests; and your personal
bundle has been exported. Start the next component only after saving this one.

<a id="component-c028"></a>

### C028 · Append one exact project task

Reference package: `sdl.scheduling.project.append-task-step` @ `1.0.0`

Ordinary bounded collection append.

Reference profile: `collections`. Exact Data contracts used: `P`, `A`.


**Step 1 — Open a blank calculation and name it**

1. In the full Calculation editor, click **File → New definition**. Keep an
   export of the previous component before replacing its draft.
2. Click **Contract → Definition identity & description**. Enter these values:

| Field | Enter |
| --- | --- |
| Namespaced ID | `practice.sdl.scheduling.project.append-task-step` |
| Exact version | `1.0.0` |
| Display name | `My C028 · Append one exact project task` |
| Author | Your own name |
| License | `MIT` |
| Design level | Component |
| Description | Explain the purpose stated immediately above in your own words |

**Expected:** the editor title identifies your personal component. The reference
package identity above is only a lookup key, not the ID to publish over.

**Step 2 — Enable its types and add its ports**

1. Click **File** and scroll inside the command panel to **Structured data &
   contracts**. Expand it. Click **Enable structured data** if it is shown.
2. In **Installed data contract**, select and **Embed data contract** for: **P** = `sdl.scheduling.project @ 1.0.0`; **A** = `sdl.scheduling.project.preparation @ 1.0.0`.
3. Confirm those contract names appear below the picker.

Click **Structure → Typed interface**. For **each row** below, click the named
**Add input** or **Add output** button, set **Port name**, then select the exact
**Port type**. **P.Task** means the Task record from P, not a collection;
**collection&lt;P.Task&gt;** means its record collection.

| Click | Set Port name | Select Port type |
| --- | --- | --- |
| **Public inputs → Add input** | `value` | `collection<P.Task>` |
| **Public inputs → Add input** | `item` | `P.Task` |
| **Public outputs → Add output** | `value` | `collection<P.Task>` |

**Expected:** the interface lists **2 inputs** and **1 outputs** with the names
above. Fix missing/unresolved types before placing nodes.

**Step 3 — Place and configure every node**

1. Click **Behavior → Composition**. If needed, click **Show library** and
   **Show inspector**.
2. In **Execution limits**, select **Execution profile → Collection processing**.
3. Work down the next table in order. Search for the stated palette item and
   click its **Add** button. Select the newly placed node.
4. Set **Local node ID** to the first column exactly; click outside the field
   to apply it. Then follow that row's field/type/mode action and every input
   source instruction. X/Y coordinates are optional layout values.
5. For a Record field, bind its record input before choosing **Field to
   extract**. For Make record, choose **Constructed record type** before
   entering its field bindings.



| Set Local node ID | Click / configure | Set these input sources | Optional X, Y |
| --- | --- | --- | --- |
| `append` | Search **Append record** → **Add** | **value source** → **Input · item**<br>**values source** → **Input · value** | `0, 0` |

**Expected:** all **1 nodes** exist and every row's input controls have a
source. A red Unbound or Unresolved control still needs correction.

**Step 4 — Bind the public outputs and validate**

In the right inspector, scroll to **Public output bindings**. Set each named
output's source as follows:



| Public output control | Choose its source |
| --- | --- |
| **Output value source** | **append.result** |

Click **Validate composition**. Expect a notice beginning **Valid typed
composition**, with no validation issue list. This checks the graph's structure
and exact types; it does not by itself prove the mathematical result.



**Step 5 — Record the test status honestly**

This reference helper has **no supplied standalone definition case**. Do not
copy an observed output into Expected and call it independent verification.
You may enter a paper-derived helper example from the learning guide. Otherwise
record **structure validated; behavior awaiting parent tests**, then assemble
and test its calling public root ([C057](#component-c057)).

A zero-case test report is **Unverified**. Publishing this helper for parent
assembly does not change that status.


**Step 6 — Publish, export and stop this component lesson**

1. Click **File → Install bundle**. Expect **Exact bundle installed**.
2. Click **File → Export bundle**. Keep the downloaded JSON; optionally rename
   a saved copy to `C028-append-task-step.bundle.json`.
3. Record `C028 → practice.sdl.scheduling.project.append-task-step @ 1.0.0` and the actual exported root
   digest in your learning log. Do not copy the reference digest.
4. When a later table says **Add My C028**, search for your published display
   name and add that component. Do not import its bundle over the parent draft.

**Stop:** the required nodes, ports and output bindings are present; validation
succeeds; the helper is marked awaiting independent/parent tests; and your personal
bundle has been exported. Start the next component only after saving this one.

<a id="component-c029"></a>

### C029 · Select tasks assigned to one core

Reference package: `sdl.scheduling.project.core-tasks-step` @ `1.0.0`

Filters by exact physical core while retaining original task row order.

Reference profile: `collections`. Exact Data contracts used: `P`, `A`.


**Step 1 — Open a blank calculation and name it**

1. In the full Calculation editor, click **File → New definition**. Keep an
   export of the previous component before replacing its draft.
2. Click **Contract → Definition identity & description**. Enter these values:

| Field | Enter |
| --- | --- |
| Namespaced ID | `practice.sdl.scheduling.project.core-tasks-step` |
| Exact version | `1.0.0` |
| Display name | `My C029 · Select tasks assigned to one core` |
| Author | Your own name |
| License | `MIT` |
| Design level | Component |
| Description | Explain the purpose stated immediately above in your own words |

**Expected:** the editor title identifies your personal component. The reference
package identity above is only a lookup key, not the ID to publish over.

**Step 2 — Enable its types and add its ports**

1. Click **File** and scroll inside the command panel to **Structured data &
   contracts**. Expand it. Click **Enable structured data** if it is shown.
2. In **Installed data contract**, select and **Embed data contract** for: **P** = `sdl.scheduling.project @ 1.0.0`; **A** = `sdl.scheduling.project.preparation @ 1.0.0`.
3. Confirm those contract names appear below the picker.

Click **Structure → Typed interface**. For **each row** below, click the named
**Add input** or **Add output** button, set **Port name**, then select the exact
**Port type**. **P.Task** means the Task record from P, not a collection;
**collection&lt;P.Task&gt;** means its record collection.

| Click | Set Port name | Select Port type |
| --- | --- | --- |
| **Public inputs → Add input** | `value` | `collection<P.Task>` |
| **Public inputs → Add input** | `item` | `P.Task` |
| **Public inputs → Add input** | `coreId` | `integer` |
| **Public outputs → Add output** | `value` | `collection<P.Task>` |

**Expected:** the interface lists **3 inputs** and **1 outputs** with the names
above. Fix missing/unresolved types before placing nodes.

**Step 3 — Place and configure every node**

1. Click **Behavior → Composition**. If needed, click **Show library** and
   **Show inspector**.
2. In **Execution limits**, select **Execution profile → Collection processing**.
3. Work down the next table in order. Search for the stated palette item and
   click its **Add** button. Select the newly placed node.
4. Set **Local node ID** to the first column exactly; click outside the field
   to apply it. Then follow that row's field/type/mode action and every input
   source instruction. X/Y coordinates are optional layout values.
5. For a Record field, bind its record input before choosing **Field to
   extract**. For Make record, choose **Constructed record type** before
   entering its field bindings.



| Set Local node ID | Click / configure | Set these input sources | Optional X, Y |
| --- | --- | --- | --- |
| `core` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → coreId** | **value source** → **Input · item** | `0, 0` |
| `same` | Search **Equal** → **Add** | **left source** → **core.result**<br>**right source** → **Input · coreId** | `340, 0` |
| `singleton` | Search **Append record** → **Add** | **value source** → **Input · item**<br>**values source** → **Typed literal**; exact **collection<P.Task>**; leave **0 records** | `680, 0` |
| `values` | Search **Select** → **Add** | **condition source** → **same.result**<br>**falseValue source** → **Typed literal**; exact **collection<P.Task>**; leave **0 records**<br>**trueValue source** → **singleton.result** | `1020, 0` |
| `keep` | Search **My C028** → **Add**; use [your C028](#component-c028); **Execution mode → Fold collection**; **Maximum iterations → 1**; **Iteration evidence → Summary only** | **value source** → **Input · value**<br>**values source** → **values.result** | `0, 200` |

**Expected:** all **5 nodes** exist and every row's input controls have a
source. A red Unbound or Unresolved control still needs correction.

**Step 4 — Bind the public outputs and validate**

In the right inspector, scroll to **Public output bindings**. Set each named
output's source as follows:



| Public output control | Choose its source |
| --- | --- |
| **Output value source** | **keep.result** |

Click **Validate composition**. Expect a notice beginning **Valid typed
composition**, with no validation issue list. This checks the graph's structure
and exact types; it does not by itself prove the mathematical result.



**Step 5 — Record the test status honestly**

This reference helper has **no supplied standalone definition case**. Do not
copy an observed output into Expected and call it independent verification.
You may enter a paper-derived helper example from the learning guide. Otherwise
record **structure validated; behavior awaiting parent tests**, then assemble
and test its calling public root ([C057](#component-c057)).

A zero-case test report is **Unverified**. Publishing this helper for parent
assembly does not change that status.


**Step 6 — Publish, export and stop this component lesson**

1. Click **File → Install bundle**. Expect **Exact bundle installed**.
2. Click **File → Export bundle**. Keep the downloaded JSON; optionally rename
   a saved copy to `C029-core-tasks-step.bundle.json`.
3. Record `C029 → practice.sdl.scheduling.project.core-tasks-step @ 1.0.0` and the actual exported root
   digest in your learning log. Do not copy the reference digest.
4. When a later table says **Add My C029**, search for your published display
   name and add that component. Do not import its bundle over the parent draft.

**Stop:** the required nodes, ports and output bindings are present; validation
succeeds; the helper is marked awaiting independent/parent tests; and your personal
bundle has been exported. Start the next component only after saving this one.

<a id="component-c030"></a>

### C030 · Classify a core task subset

Reference package: `sdl.scheduling.project.core-audit-class-step` @ `1.0.0`

Classifies numeric contents rather than archive folder names; C>D is valid but independently infeasible.

Reference profile: `collections`. Exact Data contracts used: `P`, `A`.


**Step 1 — Open a blank calculation and name it**

1. In the full Calculation editor, click **File → New definition**. Keep an
   export of the previous component before replacing its draft.
2. Click **Contract → Definition identity & description**. Enter these values:

| Field | Enter |
| --- | --- |
| Namespaced ID | `practice.sdl.scheduling.project.core-audit-class-step` |
| Exact version | `1.0.0` |
| Display name | `My C030 · Classify a core task subset` |
| Author | Your own name |
| License | `MIT` |
| Design level | Component |
| Description | Explain the purpose stated immediately above in your own words |

**Expected:** the editor title identifies your personal component. The reference
package identity above is only a lookup key, not the ID to publish over.

**Step 2 — Enable its types and add its ports**

1. Click **File** and scroll inside the command panel to **Structured data &
   contracts**. Expand it. Click **Enable structured data** if it is shown.
2. In **Installed data contract**, select and **Embed data contract** for: **P** = `sdl.scheduling.project @ 1.0.0`; **A** = `sdl.scheduling.project.preparation @ 1.0.0`.
3. Confirm those contract names appear below the picker.

Click **Structure → Typed interface**. For **each row** below, click the named
**Add input** or **Add output** button, set **Port name**, then select the exact
**Port type**. **P.Task** means the Task record from P, not a collection;
**collection&lt;P.Task&gt;** means its record collection.

| Click | Set Port name | Select Port type |
| --- | --- | --- |
| **Public inputs → Add input** | `value` | `A.CoreAudit` |
| **Public inputs → Add input** | `item` | `P.Task` |
| **Public outputs → Add output** | `value` | `A.CoreAudit` |

**Expected:** the interface lists **2 inputs** and **1 outputs** with the names
above. Fix missing/unresolved types before placing nodes.

**Step 3 — Place and configure every node**

1. Click **Behavior → Composition**. If needed, click **Show library** and
   **Show inspector**.
2. In **Execution limits**, select **Execution profile → Collection processing**.
3. Work down the next table in order. Search for the stated palette item and
   click its **Add** button. Select the newly placed node.
4. Set **Local node ID** to the first column exactly; click outside the field
   to apply it. Then follow that row's field/type/mode action and every input
   source instruction. X/Y coordinates are optional layout values.
5. For a Record field, bind its record input before choosing **Field to
   extract**. For Make record, choose **Constructed record type** before
   entering its field bindings.



| Set Local node ID | Click / configure | Set these input sources | Optional X, Y |
| --- | --- | --- | --- |
| `count` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → count** | **value source** → **Input · value** | `0, 0` |
| `implicit` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → implicit** | **value source** → **Input · value** | `340, 0` |
| `constrained` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → constrained** | **value source** → **Input · value** | `680, 0` |
| `sameOffset` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → sameOffset** | **value source** → **Input · value** | `1020, 0` |
| `firstOffset` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → firstOffset** | **value source** → **Input · value** | `0, 200` |
| `maxOffset` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → maxOffset** | **value source** → **Input · value** | `340, 200` |
| `maxDeadline` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → maxDeadline** | **value source** → **Input · value** | `680, 200` |
| `totalWcet` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → totalWcet** | **value source** → **Input · value** | `1020, 200` |
| `impossible` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → impossible** | **value source** → **Input · value** | `0, 400` |
| `offset` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → offset** | **value source** → **Input · item** | `340, 400` |
| `deadline` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → deadline** | **value source** → **Input · item** | `680, 400` |
| `period` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → period** | **value source** → **Input · item** | `1020, 400` |
| `itemImplicit` | Search **Equal** → **Add** | **left source** → **deadline.result**<br>**right source** → **period.result** | `0, 600` |
| `allImplicit` | Search **And** → **Add** | **left source** → **implicit.result**<br>**right source** → **itemImplicit.result** | `340, 600` |
| `itemConstrained` | Search **Less or equal** → **Add** | **left source** → **deadline.result**<br>**right source** → **period.result** | `680, 600` |
| `allConstrained` | Search **And** → **Add** | **left source** → **constrained.result**<br>**right source** → **itemConstrained.result** | `1020, 600` |
| `first` | Search **Equal** → **Add** | **left source** → **count.result**<br>**right source** → **Typed literal**; integer `0` | `0, 800` |
| `same` | Search **Equal** → **Add** | **left source** → **firstOffset.result**<br>**right source** → **offset.result** | `340, 800` |
| `firstOrSame` | Search **Or** → **Add** | **left source** → **first.result**<br>**right source** → **same.result** | `680, 800` |
| `allSame` | Search **And** → **Add** | **left source** → **sameOffset.result**<br>**right source** → **firstOrSame.result** | `1020, 800` |
| `origin` | Search **Select** → **Add** | **condition source** → **first.result**<br>**falseValue source** → **firstOffset.result**<br>**trueValue source** → **offset.result** | `0, 1000` |
| `countNext` | Search **Add** → **Add** | **left source** → **count.result**<br>**right source** → **Typed literal**; integer `1` | `340, 1000` |
| `next` | Search **Make record** → **Add**; **Constructed record type → A.CoreAudit** first, then fill its fields | **constrained source** → **allConstrained.result**<br>**count source** → **countNext.result**<br>**firstOffset source** → **origin.result**<br>**implicit source** → **allImplicit.result**<br>**impossible source** → **impossible.result**<br>**maxDeadline source** → **maxDeadline.result**<br>**maxOffset source** → **maxOffset.result**<br>**sameOffset source** → **allSame.result**<br>**totalWcet source** → **totalWcet.result** | `680, 1000` |

**Expected:** all **23 nodes** exist and every row's input controls have a
source. A red Unbound or Unresolved control still needs correction.

**Step 4 — Bind the public outputs and validate**

In the right inspector, scroll to **Public output bindings**. Set each named
output's source as follows:



| Public output control | Choose its source |
| --- | --- |
| **Output value source** | **next.result** |

Click **Validate composition**. Expect a notice beginning **Valid typed
composition**, with no validation issue list. This checks the graph's structure
and exact types; it does not by itself prove the mathematical result.



**Step 5 — Record the test status honestly**

This reference helper has **no supplied standalone definition case**. Do not
copy an observed output into Expected and call it independent verification.
You may enter a paper-derived helper example from the learning guide. Otherwise
record **structure validated; behavior awaiting parent tests**, then assemble
and test its calling public root ([C057](#component-c057)).

A zero-case test report is **Unverified**. Publishing this helper for parent
assembly does not change that status.


**Step 6 — Publish, export and stop this component lesson**

1. Click **File → Install bundle**. Expect **Exact bundle installed**.
2. Click **File → Export bundle**. Keep the downloaded JSON; optionally rename
   a saved copy to `C030-core-audit-class-step.bundle.json`.
3. Record `C030 → practice.sdl.scheduling.project.core-audit-class-step @ 1.0.0` and the actual exported root
   digest in your learning log. Do not copy the reference digest.
4. When a later table says **Add My C030**, search for your published display
   name and add that component. Do not import its bundle over the parent draft.

**Stop:** the required nodes, ports and output bindings are present; validation
succeeds; the helper is marked awaiting independent/parent tests; and your personal
bundle has been exported. Start the next component only after saving this one.

<a id="component-c031"></a>

### C031 · Accumulate core timing bounds

Reference package: `sdl.scheduling.project.core-audit-totals-step` @ `1.0.0`

Classifies numeric contents rather than archive folder names; C>D is valid but independently infeasible.

Reference profile: `collections`. Exact Data contracts used: `P`, `A`.


**Step 1 — Open a blank calculation and name it**

1. In the full Calculation editor, click **File → New definition**. Keep an
   export of the previous component before replacing its draft.
2. Click **Contract → Definition identity & description**. Enter these values:

| Field | Enter |
| --- | --- |
| Namespaced ID | `practice.sdl.scheduling.project.core-audit-totals-step` |
| Exact version | `1.0.0` |
| Display name | `My C031 · Accumulate core timing bounds` |
| Author | Your own name |
| License | `MIT` |
| Design level | Component |
| Description | Explain the purpose stated immediately above in your own words |

**Expected:** the editor title identifies your personal component. The reference
package identity above is only a lookup key, not the ID to publish over.

**Step 2 — Enable its types and add its ports**

1. Click **File** and scroll inside the command panel to **Structured data &
   contracts**. Expand it. Click **Enable structured data** if it is shown.
2. In **Installed data contract**, select and **Embed data contract** for: **P** = `sdl.scheduling.project @ 1.0.0`; **A** = `sdl.scheduling.project.preparation @ 1.0.0`.
3. Confirm those contract names appear below the picker.

Click **Structure → Typed interface**. For **each row** below, click the named
**Add input** or **Add output** button, set **Port name**, then select the exact
**Port type**. **P.Task** means the Task record from P, not a collection;
**collection&lt;P.Task&gt;** means its record collection.

| Click | Set Port name | Select Port type |
| --- | --- | --- |
| **Public inputs → Add input** | `value` | `A.CoreAudit` |
| **Public inputs → Add input** | `item` | `P.Task` |
| **Public outputs → Add output** | `value` | `A.CoreAudit` |

**Expected:** the interface lists **2 inputs** and **1 outputs** with the names
above. Fix missing/unresolved types before placing nodes.

**Step 3 — Place and configure every node**

1. Click **Behavior → Composition**. If needed, click **Show library** and
   **Show inspector**.
2. In **Execution limits**, select **Execution profile → Collection processing**.
3. Work down the next table in order. Search for the stated palette item and
   click its **Add** button. Select the newly placed node.
4. Set **Local node ID** to the first column exactly; click outside the field
   to apply it. Then follow that row's field/type/mode action and every input
   source instruction. X/Y coordinates are optional layout values.
5. For a Record field, bind its record input before choosing **Field to
   extract**. For Make record, choose **Constructed record type** before
   entering its field bindings.



| Set Local node ID | Click / configure | Set these input sources | Optional X, Y |
| --- | --- | --- | --- |
| `count` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → count** | **value source** → **Input · value** | `0, 0` |
| `implicit` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → implicit** | **value source** → **Input · value** | `340, 0` |
| `constrained` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → constrained** | **value source** → **Input · value** | `680, 0` |
| `sameOffset` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → sameOffset** | **value source** → **Input · value** | `1020, 0` |
| `firstOffset` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → firstOffset** | **value source** → **Input · value** | `0, 200` |
| `maxOffset` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → maxOffset** | **value source** → **Input · value** | `340, 200` |
| `maxDeadline` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → maxDeadline** | **value source** → **Input · value** | `680, 200` |
| `totalWcet` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → totalWcet** | **value source** → **Input · value** | `1020, 200` |
| `impossible` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → impossible** | **value source** → **Input · value** | `0, 400` |
| `offset` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → offset** | **value source** → **Input · item** | `340, 400` |
| `deadline` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → deadline** | **value source** → **Input · item** | `680, 400` |
| `wcet` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → wcet** | **value source** → **Input · item** | `1020, 400` |
| `later` | Search **Less than** → **Add** | **left source** → **maxOffset.result**<br>**right source** → **offset.result** | `0, 600` |
| `maxO` | Search **Select** → **Add** | **condition source** → **later.result**<br>**falseValue source** → **maxOffset.result**<br>**trueValue source** → **offset.result** | `340, 600` |
| `larger` | Search **Less than** → **Add** | **left source** → **maxDeadline.result**<br>**right source** → **deadline.result** | `680, 600` |
| `maxD` | Search **Select** → **Add** | **condition source** → **larger.result**<br>**falseValue source** → **maxDeadline.result**<br>**trueValue source** → **deadline.result** | `1020, 600` |
| `sumC` | Search **Add** → **Add** | **left source** → **totalWcet.result**<br>**right source** → **wcet.result** | `0, 800` |
| `ownMiss` | Search **Less than** → **Add** | **left source** → **deadline.result**<br>**right source** → **wcet.result** | `340, 800` |
| `anyOwnMiss` | Search **Or** → **Add** | **left source** → **impossible.result**<br>**right source** → **ownMiss.result** | `680, 800` |
| `next` | Search **Make record** → **Add**; **Constructed record type → A.CoreAudit** first, then fill its fields | **constrained source** → **constrained.result**<br>**count source** → **count.result**<br>**firstOffset source** → **firstOffset.result**<br>**implicit source** → **implicit.result**<br>**impossible source** → **anyOwnMiss.result**<br>**maxDeadline source** → **maxD.result**<br>**maxOffset source** → **maxO.result**<br>**sameOffset source** → **sameOffset.result**<br>**totalWcet source** → **sumC.result** | `1020, 800` |

**Expected:** all **20 nodes** exist and every row's input controls have a
source. A red Unbound or Unresolved control still needs correction.

**Step 4 — Bind the public outputs and validate**

In the right inspector, scroll to **Public output bindings**. Set each named
output's source as follows:



| Public output control | Choose its source |
| --- | --- |
| **Output value source** | **next.result** |

Click **Validate composition**. Expect a notice beginning **Valid typed
composition**, with no validation issue list. This checks the graph's structure
and exact types; it does not by itself prove the mathematical result.



**Step 5 — Record the test status honestly**

This reference helper has **no supplied standalone definition case**. Do not
copy an observed output into Expected and call it independent verification.
You may enter a paper-derived helper example from the learning guide. Otherwise
record **structure validated; behavior awaiting parent tests**, then assemble
and test its calling public root ([C057](#component-c057)).

A zero-case test report is **Unverified**. Publishing this helper for parent
assembly does not change that status.


**Step 6 — Publish, export and stop this component lesson**

1. Click **File → Install bundle**. Expect **Exact bundle installed**.
2. Click **File → Export bundle**. Keep the downloaded JSON; optionally rename
   a saved copy to `C031-core-audit-totals-step.bundle.json`.
3. Record `C031 → practice.sdl.scheduling.project.core-audit-totals-step @ 1.0.0` and the actual exported root
   digest in your learning log. Do not copy the reference digest.
4. When a later table says **Add My C031**, search for your published display
   name and add that component. Do not import its bundle over the parent draft.

**Stop:** the required nodes, ports and output bindings are present; validation
succeeds; the helper is marked awaiting independent/parent tests; and your personal
bundle has been exported. Start the next component only after saving this one.

<a id="component-c032"></a>

### C032 · Audit one assigned task

Reference package: `sdl.scheduling.project.core-audit-step` @ `1.0.0`

Separately visible classification and arithmetic accumulation preserve all audit fields.

Reference profile: `collections`. Exact Data contracts used: `P`, `A`.


**Step 1 — Open a blank calculation and name it**

1. In the full Calculation editor, click **File → New definition**. Keep an
   export of the previous component before replacing its draft.
2. Click **Contract → Definition identity & description**. Enter these values:

| Field | Enter |
| --- | --- |
| Namespaced ID | `practice.sdl.scheduling.project.core-audit-step` |
| Exact version | `1.0.0` |
| Display name | `My C032 · Audit one assigned task` |
| Author | Your own name |
| License | `MIT` |
| Design level | Component |
| Description | Explain the purpose stated immediately above in your own words |

**Expected:** the editor title identifies your personal component. The reference
package identity above is only a lookup key, not the ID to publish over.

**Step 2 — Enable its types and add its ports**

1. Click **File** and scroll inside the command panel to **Structured data &
   contracts**. Expand it. Click **Enable structured data** if it is shown.
2. In **Installed data contract**, select and **Embed data contract** for: **P** = `sdl.scheduling.project @ 1.0.0`; **A** = `sdl.scheduling.project.preparation @ 1.0.0`.
3. Confirm those contract names appear below the picker.

Click **Structure → Typed interface**. For **each row** below, click the named
**Add input** or **Add output** button, set **Port name**, then select the exact
**Port type**. **P.Task** means the Task record from P, not a collection;
**collection&lt;P.Task&gt;** means its record collection.

| Click | Set Port name | Select Port type |
| --- | --- | --- |
| **Public inputs → Add input** | `value` | `A.CoreAudit` |
| **Public inputs → Add input** | `item` | `P.Task` |
| **Public outputs → Add output** | `value` | `A.CoreAudit` |

**Expected:** the interface lists **2 inputs** and **1 outputs** with the names
above. Fix missing/unresolved types before placing nodes.

**Step 3 — Place and configure every node**

1. Click **Behavior → Composition**. If needed, click **Show library** and
   **Show inspector**.
2. In **Execution limits**, select **Execution profile → Collection processing**.
3. Work down the next table in order. Search for the stated palette item and
   click its **Add** button. Select the newly placed node.
4. Set **Local node ID** to the first column exactly; click outside the field
   to apply it. Then follow that row's field/type/mode action and every input
   source instruction. X/Y coordinates are optional layout values.
5. For a Record field, bind its record input before choosing **Field to
   extract**. For Make record, choose **Constructed record type** before
   entering its field bindings.



| Set Local node ID | Click / configure | Set these input sources | Optional X, Y |
| --- | --- | --- | --- |
| `class` | Search **My C030** → **Add**; use [your C030](#component-c030); **Execution mode → Once** | **item source** → **Input · item**<br>**value source** → **Input · value** | `0, 0` |
| `totals` | Search **My C031** → **Add**; use [your C031](#component-c031); **Execution mode → Once** | **item source** → **Input · item**<br>**value source** → **class.value** | `340, 0` |

**Expected:** all **2 nodes** exist and every row's input controls have a
source. A red Unbound or Unresolved control still needs correction.

**Step 4 — Bind the public outputs and validate**

In the right inspector, scroll to **Public output bindings**. Set each named
output's source as follows:



| Public output control | Choose its source |
| --- | --- |
| **Output value source** | **totals.value** |

Click **Validate composition**. Expect a notice beginning **Valid typed
composition**, with no validation issue list. This checks the graph's structure
and exact types; it does not by itself prove the mathematical result.



**Step 5 — Record the test status honestly**

This reference helper has **no supplied standalone definition case**. Do not
copy an observed output into Expected and call it independent verification.
You may enter a paper-derived helper example from the learning guide. Otherwise
record **structure validated; behavior awaiting parent tests**, then assemble
and test its calling public root ([C057](#component-c057)).

A zero-case test report is **Unverified**. Publishing this helper for parent
assembly does not change that status.


**Step 6 — Publish, export and stop this component lesson**

1. Click **File → Install bundle**. Expect **Exact bundle installed**.
2. Click **File → Export bundle**. Keep the downloaded JSON; optionally rename
   a saved copy to `C032-core-audit-step.bundle.json`.
3. Record `C032 → practice.sdl.scheduling.project.core-audit-step @ 1.0.0` and the actual exported root
   digest in your learning log. Do not copy the reference digest.
4. When a later table says **Add My C032**, search for your published display
   name and add that component. Do not import its bundle over the parent draft.

**Stop:** the required nodes, ports and output bindings are present; validation
succeeds; the helper is marked awaiting independent/parent tests; and your personal
bundle has been exported. Start the next component only after saving this one.

<a id="component-c033"></a>

### C033 · Validate and classify one assigned core

Reference package: `sdl.scheduling.project.core-facts` @ `1.0.0`

Rechecks request, nominal records, assignments and exact utilization denominator before any public proof can be trusted.

Reference profile: `collections`. Exact Data contracts used: `P`, `A`.


**Step 1 — Open a blank calculation and name it**

1. In the full Calculation editor, click **File → New definition**. Keep an
   export of the previous component before replacing its draft.
2. Click **Contract → Definition identity & description**. Enter these values:

| Field | Enter |
| --- | --- |
| Namespaced ID | `practice.sdl.scheduling.project.core-facts` |
| Exact version | `1.0.0` |
| Display name | `My C033 · Validate and classify one assigned core` |
| Author | Your own name |
| License | `MIT` |
| Design level | Component |
| Description | Explain the purpose stated immediately above in your own words |

**Expected:** the editor title identifies your personal component. The reference
package identity above is only a lookup key, not the ID to publish over.

**Step 2 — Enable its types and add its ports**

1. Click **File** and scroll inside the command panel to **Structured data &
   contracts**. Expand it. Click **Enable structured data** if it is shown.
2. In **Installed data contract**, select and **Embed data contract** for: **P** = `sdl.scheduling.project @ 1.0.0`; **A** = `sdl.scheduling.project.preparation @ 1.0.0`.
3. Confirm those contract names appear below the picker.

Click **Structure → Typed interface**. For **each row** below, click the named
**Add input** or **Add output** button, set **Port name**, then select the exact
**Port type**. **P.Task** means the Task record from P, not a collection;
**collection&lt;P.Task&gt;** means its record collection.

| Click | Set Port name | Select Port type |
| --- | --- | --- |
| **Public inputs → Add input** | `tasks` | `collection<P.Task>` |
| **Public inputs → Add input** | `request` | `P.Request` |
| **Public inputs → Add input** | `core` | `P.Core` |
| **Public inputs → Add input** | `hyperperiod` | `integer` |
| **Public outputs → Add output** | `coreTasks` | `collection<P.Task>` |
| **Public outputs → Add output** | `audit` | `A.CoreAudit` |
| **Public outputs → Add output** | `loadUnits` | `integer` |
| **Public outputs → Add output** | `ready` | `boolean` |

**Expected:** the interface lists **4 inputs** and **4 outputs** with the names
above. Fix missing/unresolved types before placing nodes.

**Step 3 — Place and configure every node**

1. Click **Behavior → Composition**. If needed, click **Show library** and
   **Show inspector**.
2. In **Execution limits**, select **Execution profile → Collection processing**.
3. Work down the next table in order. Search for the stated palette item and
   click its **Add** button. Select the newly placed node.
4. Set **Local node ID** to the first column exactly; click outside the field
   to apply it. Then follow that row's field/type/mode action and every input
   source instruction. X/Y coordinates are optional layout values.
5. For a Record field, bind its record input before choosing **Field to
   extract**. For Make record, choose **Constructed record type** before
   entering its field bindings.



| Set Local node ID | Click / configure | Set these input sources | Optional X, Y |
| --- | --- | --- | --- |
| `validate` | Search **My C008** → **Add**; use [your C008](#component-c008); **Execution mode → Once** | **request source** → **Input · request**<br>**tasks source** → **Input · tasks** | `0, 0` |
| `hPositive` | Search **Less than** → **Add** | **left source** → **Typed literal**; integer `0`<br>**right source** → **Input · hyperperiod** | `340, 0` |
| `hBounded` | Search **Less or equal** → **Add** | **left source** → **Input · hyperperiod**<br>**right source** → **Typed literal**; integer `562949953` | `680, 0` |
| `hValid0` | Search **And** → **Add** | **left source** → **hPositive.result**<br>**right source** → **hBounded.result** | `1020, 0` |
| `safeH` | Search **Select** → **Add** | **condition source** → **hValid0.result**<br>**falseValue source** → **Typed literal**; integer `1`<br>**trueValue source** → **Input · hyperperiod** | `0, 200` |
| `admitted0` | Search **And** → **Add** | **left source** → **validate.valid**<br>**right source** → **validate.complete** | `340, 200` |
| `admitted1` | Search **And** → **Add** | **left source** → **admitted0.result**<br>**right source** → **hValid0.result** | `680, 200` |
| `safeTasks` | Search **Select** → **Add** | **condition source** → **admitted1.result**<br>**falseValue source** → **Typed literal**; exact **collection<P.Task>**; leave **0 records**<br>**trueValue source** → **Input · tasks** | `1020, 200` |
| `coreCount` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → coreCount** | **value source** → **Input · request** | `0, 400` |
| `id` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → coreId** | **value source** → **Input · core** | `340, 400` |
| `idPositive` | Search **Less than** → **Add** | **left source** → **Typed literal**; integer `0`<br>**right source** → **id.result** | `680, 400` |
| `idBounded` | Search **Less or equal** → **Add** | **left source** → **id.result**<br>**right source** → **coreCount.result** | `1020, 400` |
| `assignments` | Search **My C027** → **Add**; use [your C027](#component-c027); **Execution mode → Fold collection**; **Maximum iterations → 16**; **Iteration evidence → Summary only** | **coreCount source** → **coreCount.result**<br>**hyperperiod source** → **safeH.result**<br>**value source** → **Typed literal**; Boolean **true**<br>**values source** → **safeTasks.result** | `0, 600` |
| `ready0` | Search **And** → **Add** | **left source** → **admitted1.result**<br>**right source** → **assignments.result** | `340, 600` |
| `ready1` | Search **And** → **Add** | **left source** → **ready0.result**<br>**right source** → **assignments.completed** | `680, 600` |
| `ready2` | Search **And** → **Add** | **left source** → **ready1.result**<br>**right source** → **idPositive.result** | `1020, 600` |
| `ready3` | Search **And** → **Add** | **left source** → **ready2.result**<br>**right source** → **idBounded.result** | `0, 800` |
| `filter` | Search **My C029** → **Add**; use [your C029](#component-c029); **Execution mode → Fold collection**; **Maximum iterations → 16**; **Iteration evidence → Summary only** | **coreId source** → **id.result**<br>**value source** → **Typed literal**; exact **collection<P.Task>**; leave **0 records**<br>**values source** → **safeTasks.result** | `340, 800` |
| `audit` | Search **My C032** → **Add**; use [your C032](#component-c032); **Execution mode → Fold collection**; **Maximum iterations → 16**; **Iteration evidence → Summary only** | **value source** → **Typed literal**; enter [L021](#literal-l021) using the literal-entry instructions above<br>**values source** → **filter.result** | `680, 800` |
| `load` | Search **My C018** → **Add**; use [your C018](#component-c018); **Execution mode → Fold collection**; **Maximum iterations → 16**; **Iteration evidence → Summary only** | **coreId source** → **id.result**<br>**hyperperiod source** → **safeH.result**<br>**value source** → **Typed literal**; integer `0`<br>**values source** → **filter.result** | `1020, 800` |

**Expected:** all **20 nodes** exist and every row's input controls have a
source. A red Unbound or Unresolved control still needs correction.

**Step 4 — Bind the public outputs and validate**

In the right inspector, scroll to **Public output bindings**. Set each named
output's source as follows:



| Public output control | Choose its source |
| --- | --- |
| **Output audit source** | **audit.result** |
| **Output coreTasks source** | **filter.result** |
| **Output loadUnits source** | **load.result** |
| **Output ready source** | **ready3.result** |

Click **Validate composition**. Expect a notice beginning **Valid typed
composition**, with no validation issue list. This checks the graph's structure
and exact types; it does not by itself prove the mathematical result.



**Step 5 — Record the test status honestly**

This reference helper has **no supplied standalone definition case**. Do not
copy an observed output into Expected and call it independent verification.
You may enter a paper-derived helper example from the learning guide. Otherwise
record **structure validated; behavior awaiting parent tests**, then assemble
and test its calling public root ([C057](#component-c057)).

A zero-case test report is **Unverified**. Publishing this helper for parent
assembly does not change that status.


**Step 6 — Publish, export and stop this component lesson**

1. Click **File → Install bundle**. Expect **Exact bundle installed**.
2. Click **File → Export bundle**. Keep the downloaded JSON; optionally rename
   a saved copy to `C033-core-facts.bundle.json`.
3. Record `C033 → practice.sdl.scheduling.project.core-facts @ 1.0.0` and the actual exported root
   digest in your learning log. Do not copy the reference digest.
4. When a later table says **Add My C033**, search for your published display
   name and add that component. Do not import its bundle over the parent draft.

**Stop:** the required nodes, ports and output bindings are present; validation
succeeds; the helper is marked awaiting independent/parent tests; and your personal
bundle has been exported. Start the next component only after saving this one.

<a id="component-c034"></a>

### C034 · Append converted analytical task

Reference package: `sdl.scheduling.project.append-analysis-task-step` @ `1.0.0`

An explicit nominal conversion leaves original Task records unchanged.

Reference profile: `collections`. Exact Data contracts used: `T`.


**Step 1 — Open a blank calculation and name it**

1. In the full Calculation editor, click **File → New definition**. Keep an
   export of the previous component before replacing its draft.
2. Click **Contract → Definition identity & description**. Enter these values:

| Field | Enter |
| --- | --- |
| Namespaced ID | `practice.sdl.scheduling.project.append-analysis-task-step` |
| Exact version | `1.0.0` |
| Display name | `My C034 · Append converted analytical task` |
| Author | Your own name |
| License | `MIT` |
| Design level | Component |
| Description | Explain the purpose stated immediately above in your own words |

**Expected:** the editor title identifies your personal component. The reference
package identity above is only a lookup key, not the ID to publish over.

**Step 2 — Enable its types and add its ports**

1. Click **File** and scroll inside the command panel to **Structured data &
   contracts**. Expand it. Click **Enable structured data** if it is shown.
2. In **Installed data contract**, select and **Embed data contract** for: **T** = `sdl.scheduling.tasks @ 1.0.0`.
3. Confirm those contract names appear below the picker.

Click **Structure → Typed interface**. For **each row** below, click the named
**Add input** or **Add output** button, set **Port name**, then select the exact
**Port type**. Use the alias table above to identify each exact record contract.

| Click | Set Port name | Select Port type |
| --- | --- | --- |
| **Public inputs → Add input** | `value` | `collection<T.PeriodicTask>` |
| **Public inputs → Add input** | `item` | `T.PeriodicTask` |
| **Public outputs → Add output** | `value` | `collection<T.PeriodicTask>` |

**Expected:** the interface lists **2 inputs** and **1 outputs** with the names
above. Fix missing/unresolved types before placing nodes.

**Step 3 — Place and configure every node**

1. Click **Behavior → Composition**. If needed, click **Show library** and
   **Show inspector**.
2. In **Execution limits**, select **Execution profile → Collection processing**.
3. Work down the next table in order. Search for the stated palette item and
   click its **Add** button. Select the newly placed node.
4. Set **Local node ID** to the first column exactly; click outside the field
   to apply it. Then follow that row's field/type/mode action and every input
   source instruction. X/Y coordinates are optional layout values.
5. For a Record field, bind its record input before choosing **Field to
   extract**. For Make record, choose **Constructed record type** before
   entering its field bindings.



| Set Local node ID | Click / configure | Set these input sources | Optional X, Y |
| --- | --- | --- | --- |
| `append` | Search **Append record** → **Add** | **value source** → **Input · item**<br>**values source** → **Input · value** | `0, 0` |

**Expected:** all **1 nodes** exist and every row's input controls have a
source. A red Unbound or Unresolved control still needs correction.

**Step 4 — Bind the public outputs and validate**

In the right inspector, scroll to **Public output bindings**. Set each named
output's source as follows:



| Public output control | Choose its source |
| --- | --- |
| **Output value source** | **append.result** |

Click **Validate composition**. Expect a notice beginning **Valid typed
composition**, with no validation issue list. This checks the graph's structure
and exact types; it does not by itself prove the mathematical result.



**Step 5 — Record the test status honestly**

This reference helper has **no supplied standalone definition case**. Do not
copy an observed output into Expected and call it independent verification.
You may enter a paper-derived helper example from the learning guide. Otherwise
record **structure validated; behavior awaiting parent tests**, then assemble
and test its calling public root ([C057](#component-c057)).

A zero-case test report is **Unverified**. Publishing this helper for parent
assembly does not change that status.


**Step 6 — Publish, export and stop this component lesson**

1. Click **File → Install bundle**. Expect **Exact bundle installed**.
2. Click **File → Export bundle**. Keep the downloaded JSON; optionally rename
   a saved copy to `C034-append-analysis-task-step.bundle.json`.
3. Record `C034 → practice.sdl.scheduling.project.append-analysis-task-step @ 1.0.0` and the actual exported root
   digest in your learning log. Do not copy the reference digest.
4. When a later table says **Add My C034**, search for your published display
   name and add that component. Do not import its bundle over the parent draft.

**Stop:** the required nodes, ports and output bindings are present; validation
succeeds; the helper is marked awaiting independent/parent tests; and your personal
bundle has been exported. Start the next component only after saving this one.

<a id="component-c035"></a>

### C035 · Convert positive-WCET analytical envelope

Reference package: `sdl.scheduling.project.convert-analysis-task-step` @ `1.0.0`

Drops zero-WCET tasks and shifts offsets only in an independent analysis copy. For EDF only, tightens D to min(D,T) to obtain a sufficient constrained-deadline DM certificate. Original records and row-order ties remain unchanged.

Reference profile: `collections`. Exact Data contracts used: `P`, `T`.


**Step 1 — Open a blank calculation and name it**

1. In the full Calculation editor, click **File → New definition**. Keep an
   export of the previous component before replacing its draft.
2. Click **Contract → Definition identity & description**. Enter these values:

| Field | Enter |
| --- | --- |
| Namespaced ID | `practice.sdl.scheduling.project.convert-analysis-task-step` |
| Exact version | `1.0.0` |
| Display name | `My C035 · Convert positive-WCET analytical envelope` |
| Author | Your own name |
| License | `MIT` |
| Design level | Component |
| Description | Explain the purpose stated immediately above in your own words |

**Expected:** the editor title identifies your personal component. The reference
package identity above is only a lookup key, not the ID to publish over.

**Step 2 — Enable its types and add its ports**

1. Click **File** and scroll inside the command panel to **Structured data &
   contracts**. Expand it. Click **Enable structured data** if it is shown.
2. In **Installed data contract**, select and **Embed data contract** for: **P** = `sdl.scheduling.project @ 1.0.0`; **T** = `sdl.scheduling.tasks @ 1.0.0`.
3. Confirm those contract names appear below the picker.

Click **Structure → Typed interface**. For **each row** below, click the named
**Add input** or **Add output** button, set **Port name**, then select the exact
**Port type**. **P.Task** means the Task record from P, not a collection;
**collection&lt;P.Task&gt;** means its record collection.

| Click | Set Port name | Select Port type |
| --- | --- | --- |
| **Public inputs → Add input** | `value` | `collection<T.PeriodicTask>` |
| **Public inputs → Add input** | `item` | `P.Task` |
| **Public inputs → Add input** | `edf` | `boolean` |
| **Public outputs → Add output** | `value` | `collection<T.PeriodicTask>` |

**Expected:** the interface lists **3 inputs** and **1 outputs** with the names
above. Fix missing/unresolved types before placing nodes.

**Step 3 — Place and configure every node**

1. Click **Behavior → Composition**. If needed, click **Show library** and
   **Show inspector**.
2. In **Execution limits**, select **Execution profile → Collection processing**.
3. Work down the next table in order. Search for the stated palette item and
   click its **Add** button. Select the newly placed node.
4. Set **Local node ID** to the first column exactly; click outside the field
   to apply it. Then follow that row's field/type/mode action and every input
   source instruction. X/Y coordinates are optional layout values.
5. For a Record field, bind its record input before choosing **Field to
   extract**. For Make record, choose **Constructed record type** before
   entering its field bindings.



| Set Local node ID | Click / configure | Set these input sources | Optional X, Y |
| --- | --- | --- | --- |
| `taskId` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → taskId** | **value source** → **Input · item** | `0, 0` |
| `wcet` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → wcet** | **value source** → **Input · item** | `340, 0` |
| `deadline` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → deadline** | **value source** → **Input · item** | `680, 0` |
| `period` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → period** | **value source** → **Input · item** | `1020, 0` |
| `positive` | Search **Less than** → **Add** | **left source** → **Typed literal**; integer `0`<br>**right source** → **wcet.result** | `0, 200` |
| `shorterDeadline` | Search **Less than** → **Add** | **left source** → **period.result**<br>**right source** → **deadline.result** | `340, 200` |
| `tightDeadline` | Search **Select** → **Add** | **condition source** → **shorterDeadline.result**<br>**falseValue source** → **deadline.result**<br>**trueValue source** → **period.result** | `680, 200` |
| `analysisDeadline` | Search **Select** → **Add** | **condition source** → **Input · edf**<br>**falseValue source** → **deadline.result**<br>**trueValue source** → **tightDeadline.result** | `1020, 200` |
| `converted` | Search **Make record** → **Add**; **Constructed record type → T.PeriodicTask** first, then fill its fields | **deadline source** → **analysisDeadline.result**<br>**offset source** → **Typed literal**; integer `0`<br>**period source** → **period.result**<br>**taskId source** → **taskId.result**<br>**wcet source** → **wcet.result** | `0, 400` |
| `singleton` | Search **Append record** → **Add** | **value source** → **converted.result**<br>**values source** → **Typed literal**; exact **collection<T.PeriodicTask>**; leave **0 records** | `340, 400` |
| `values` | Search **Select** → **Add** | **condition source** → **positive.result**<br>**falseValue source** → **Typed literal**; exact **collection<T.PeriodicTask>**; leave **0 records**<br>**trueValue source** → **singleton.result** | `680, 400` |
| `keep` | Search **My C034** → **Add**; use [your C034](#component-c034); **Execution mode → Fold collection**; **Maximum iterations → 1**; **Iteration evidence → Summary only** | **value source** → **Input · value**<br>**values source** → **values.result** | `1020, 400` |

**Expected:** all **12 nodes** exist and every row's input controls have a
source. A red Unbound or Unresolved control still needs correction.

**Step 4 — Bind the public outputs and validate**

In the right inspector, scroll to **Public output bindings**. Set each named
output's source as follows:



| Public output control | Choose its source |
| --- | --- |
| **Output value source** | **keep.result** |

Click **Validate composition**. Expect a notice beginning **Valid typed
composition**, with no validation issue list. This checks the graph's structure
and exact types; it does not by itself prove the mathematical result.



**Step 5 — Record the test status honestly**

This reference helper has **no supplied standalone definition case**. Do not
copy an observed output into Expected and call it independent verification.
You may enter a paper-derived helper example from the learning guide. Otherwise
record **structure validated; behavior awaiting parent tests**, then assemble
and test its calling public root ([C057](#component-c057)).

A zero-case test report is **Unverified**. Publishing this helper for parent
assembly does not change that status.


**Step 6 — Publish, export and stop this component lesson**

1. Click **File → Install bundle**. Expect **Exact bundle installed**.
2. Click **File → Export bundle**. Keep the downloaded JSON; optionally rename
   a saved copy to `C035-convert-analysis-task-step.bundle.json`.
3. Record `C035 → practice.sdl.scheduling.project.convert-analysis-task-step @ 1.0.0` and the actual exported root
   digest in your learning log. Do not copy the reference digest.
4. When a later table says **Add My C035**, search for your published display
   name and add that component. Do not import its bundle over the parent draft.

**Stop:** the required nodes, ports and output bindings are present; validation
succeeds; the helper is marked awaiting independent/parent tests; and your personal
bundle has been exported. Start the next component only after saving this one.

<a id="component-c036"></a>

### C036 · Constrained periodic task scope

Reference package: `sdl.analysis.periodic-task-scope` @ `1.0.0`

Checks one synchronous task: offset 0; positive integer C, D and T no greater than 1000000; D <= T. C > D is supported so the analysis can prove a deadline failure.

Reference profile: `standard`. Exact Data contracts used: none.


**Step 1 — Open a blank calculation and name it**

1. In the full Calculation editor, click **File → New definition**. Keep an
   export of the previous component before replacing its draft.
2. Click **Contract → Definition identity & description**. Enter these values:

| Field | Enter |
| --- | --- |
| Namespaced ID | `practice.sdl.analysis.periodic-task-scope` |
| Exact version | `1.0.0` |
| Display name | `My C036 · Constrained periodic task scope` |
| Author | Your own name |
| License | `MIT` |
| Design level | Component |
| Description | Explain the purpose stated immediately above in your own words |

**Expected:** the editor title identifies your personal component. The reference
package identity above is only a lookup key, not the ID to publish over.

**Step 2 — Enable its types and add its ports**

1. Click **File** and scroll inside the command panel to **Structured data &
   contracts**. Expand it. Click **Enable structured data** if it is shown.
2. No Data contract is needed for these scalar ports. Leave the embedded-contract list empty.

Click **Structure → Typed interface**. For **each row** below, click the named
**Add input** or **Add output** button, set **Port name**, then select the exact
**Port type**. Use the alias table above to identify each exact record contract.

| Click | Set Port name | Select Port type |
| --- | --- | --- |
| **Public inputs → Add input** | `c` | `integer` |
| **Public inputs → Add input** | `d` | `integer` |
| **Public inputs → Add input** | `t` | `integer` |
| **Public inputs → Add input** | `o` | `integer` |
| **Public outputs → Add output** | `valid` | `boolean` |

**Expected:** the interface lists **4 inputs** and **1 outputs** with the names
above. Fix missing/unresolved types before placing nodes.

**Step 3 — Place and configure every node**

1. Click **Behavior → Composition**. If needed, click **Show library** and
   **Show inspector**.
2. In **Execution limits**, select **Execution profile → Standard**.
3. Work down the next table in order. Search for the stated palette item and
   click its **Add** button. Select the newly placed node.
4. Set **Local node ID** to the first column exactly; click outside the field
   to apply it. Then follow that row's field/type/mode action and every input
   source instruction. X/Y coordinates are optional layout values.
5. For a Record field, bind its record input before choosing **Field to
   extract**. For Make record, choose **Constructed record type** before
   entering its field bindings.



| Set Local node ID | Click / configure | Set these input sources | Optional X, Y |
| --- | --- | --- | --- |
| `cPositive` | Search **Less than** → **Add** | **left source** → **Typed literal**; integer `0`<br>**right source** → **Input · c** | `0, 0` |
| `cBounded` | Search **Less or equal** → **Add** | **left source** → **Input · c**<br>**right source** → **Typed literal**; integer `1000000` | `340, 0` |
| `cInRange` | Search **And** → **Add** | **left source** → **cPositive.result**<br>**right source** → **cBounded.result** | `680, 0` |
| `dPositive` | Search **Less than** → **Add** | **left source** → **Typed literal**; integer `0`<br>**right source** → **Input · d** | `1020, 0` |
| `dBounded` | Search **Less or equal** → **Add** | **left source** → **Input · d**<br>**right source** → **Typed literal**; integer `1000000` | `0, 200` |
| `dInRange` | Search **And** → **Add** | **left source** → **dPositive.result**<br>**right source** → **dBounded.result** | `340, 200` |
| `tPositive` | Search **Less than** → **Add** | **left source** → **Typed literal**; integer `0`<br>**right source** → **Input · t** | `680, 200` |
| `tBounded` | Search **Less or equal** → **Add** | **left source** → **Input · t**<br>**right source** → **Typed literal**; integer `1000000` | `1020, 200` |
| `tInRange` | Search **And** → **Add** | **left source** → **tPositive.result**<br>**right source** → **tBounded.result** | `0, 400` |
| `synchronous` | Search **Equal** → **Add** | **left source** → **Input · o**<br>**right source** → **Typed literal**; integer `0` | `340, 400` |
| `constrained` | Search **Less or equal** → **Add** | **left source** → **Input · d**<br>**right source** → **Input · t** | `680, 400` |
| `cdValid` | Search **And** → **Add** | **left source** → **cInRange.result**<br>**right source** → **dInRange.result** | `1020, 400` |
| `parametersValid` | Search **And** → **Add** | **left source** → **cdValid.result**<br>**right source** → **tInRange.result** | `0, 600` |
| `scopeValid` | Search **And** → **Add** | **left source** → **synchronous.result**<br>**right source** → **constrained.result** | `340, 600` |
| `valid` | Search **And** → **Add** | **left source** → **parametersValid.result**<br>**right source** → **scopeValid.result** | `680, 600` |

**Expected:** all **15 nodes** exist and every row's input controls have a
source. A red Unbound or Unresolved control still needs correction.

**Step 4 — Bind the public outputs and validate**

In the right inspector, scroll to **Public output bindings**. Set each named
output's source as follows:



| Public output control | Choose its source |
| --- | --- |
| **Output valid source** | **valid.result** |

Click **Validate composition**. Expect a notice beginning **Valid typed
composition**, with no validation issue list. This checks the graph's structure
and exact types; it does not by itself prove the mathematical result.



**Step 5 — Record the test status honestly**

This reference helper has **no supplied standalone definition case**. Do not
copy an observed output into Expected and call it independent verification.
You may enter a paper-derived helper example from the learning guide. Otherwise
record **structure validated; behavior awaiting parent tests**, then assemble
and test its calling public root ([C057](#component-c057)).

A zero-case test report is **Unverified**. Publishing this helper for parent
assembly does not change that status.


**Step 6 — Publish, export and stop this component lesson**

1. Click **File → Install bundle**. Expect **Exact bundle installed**.
2. Click **File → Export bundle**. Keep the downloaded JSON; optionally rename
   a saved copy to `C036-periodic-task-scope.bundle.json`.
3. Record `C036 → practice.sdl.analysis.periodic-task-scope @ 1.0.0` and the actual exported root
   digest in your learning log. Do not copy the reference digest.
4. When a later table says **Add My C036**, search for your published display
   name and add that component. Do not import its bundle over the parent draft.

**Stop:** the required nodes, ports and output bindings are present; validation
succeeds; the helper is marked awaiting independent/parent tests; and your personal
bundle has been exported. Start the next component only after saving this one.

<a id="component-c037"></a>

### C037 · Count exact task identities

Reference package: `sdl.scheduling.count-task-identity` @ `1.0.0`

Counts a supplied exact taskId without treating collection position as identity.

Reference profile: `collections`. Exact Data contracts used: `T`.


**Step 1 — Open a blank calculation and name it**

1. In the full Calculation editor, click **File → New definition**. Keep an
   export of the previous component before replacing its draft.
2. Click **Contract → Definition identity & description**. Enter these values:

| Field | Enter |
| --- | --- |
| Namespaced ID | `practice.sdl.scheduling.count-task-identity` |
| Exact version | `1.0.0` |
| Display name | `My C037 · Count exact task identities` |
| Author | Your own name |
| License | `MIT` |
| Design level | Component |
| Description | Explain the purpose stated immediately above in your own words |

**Expected:** the editor title identifies your personal component. The reference
package identity above is only a lookup key, not the ID to publish over.

**Step 2 — Enable its types and add its ports**

1. Click **File** and scroll inside the command panel to **Structured data &
   contracts**. Expand it. Click **Enable structured data** if it is shown.
2. In **Installed data contract**, select and **Embed data contract** for: **T** = `sdl.scheduling.tasks @ 1.0.0`.
3. Confirm those contract names appear below the picker.

Click **Structure → Typed interface**. For **each row** below, click the named
**Add input** or **Add output** button, set **Port name**, then select the exact
**Port type**. Use the alias table above to identify each exact record contract.

| Click | Set Port name | Select Port type |
| --- | --- | --- |
| **Public inputs → Add input** | `value` | `integer` |
| **Public inputs → Add input** | `item` | `T.PeriodicTask` |
| **Public inputs → Add input** | `target` | `string` |
| **Public outputs → Add output** | `value` | `integer` |

**Expected:** the interface lists **3 inputs** and **1 outputs** with the names
above. Fix missing/unresolved types before placing nodes.

**Step 3 — Place and configure every node**

1. Click **Behavior → Composition**. If needed, click **Show library** and
   **Show inspector**.
2. In **Execution limits**, select **Execution profile → Collection processing**.
3. Work down the next table in order. Search for the stated palette item and
   click its **Add** button. Select the newly placed node.
4. Set **Local node ID** to the first column exactly; click outside the field
   to apply it. Then follow that row's field/type/mode action and every input
   source instruction. X/Y coordinates are optional layout values.
5. For a Record field, bind its record input before choosing **Field to
   extract**. For Make record, choose **Constructed record type** before
   entering its field bindings.



| Set Local node ID | Click / configure | Set these input sources | Optional X, Y |
| --- | --- | --- | --- |
| `taskId` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → taskId** | **value source** → **Input · item** | `0, 0` |
| `same` | Search **Equal** → **Add** | **left source** → **taskId.result**<br>**right source** → **Input · target** | `340, 0` |
| `delta` | Search **Select** → **Add** | **condition source** → **same.result**<br>**falseValue source** → **Typed literal**; integer `0`<br>**trueValue source** → **Typed literal**; integer `1` | `680, 0` |
| `count` | Search **Add** → **Add** | **left source** → **Input · value**<br>**right source** → **delta.result** | `1020, 0` |

**Expected:** all **4 nodes** exist and every row's input controls have a
source. A red Unbound or Unresolved control still needs correction.

**Step 4 — Bind the public outputs and validate**

In the right inspector, scroll to **Public output bindings**. Set each named
output's source as follows:



| Public output control | Choose its source |
| --- | --- |
| **Output value source** | **count.result** |

Click **Validate composition**. Expect a notice beginning **Valid typed
composition**, with no validation issue list. This checks the graph's structure
and exact types; it does not by itself prove the mathematical result.



**Step 5 — Record the test status honestly**

This reference helper has **no supplied standalone definition case**. Do not
copy an observed output into Expected and call it independent verification.
You may enter a paper-derived helper example from the learning guide. Otherwise
record **structure validated; behavior awaiting parent tests**, then assemble
and test its calling public root ([C057](#component-c057)).

A zero-case test report is **Unverified**. Publishing this helper for parent
assembly does not change that status.


**Step 6 — Publish, export and stop this component lesson**

1. Click **File → Install bundle**. Expect **Exact bundle installed**.
2. Click **File → Export bundle**. Keep the downloaded JSON; optionally rename
   a saved copy to `C037-count-task-identity.bundle.json`.
3. Record `C037 → practice.sdl.scheduling.count-task-identity @ 1.0.0` and the actual exported root
   digest in your learning log. Do not copy the reference digest.
4. When a later table says **Add My C037**, search for your published display
   name and add that component. Do not import its bundle over the parent draft.

**Stop:** the required nodes, ports and output bindings are present; validation
succeeds; the helper is marked awaiting independent/parent tests; and your personal
bundle has been exported. Start the next component only after saving this one.

<a id="component-c038"></a>

### C038 · Validate one task in the collection

Reference package: `sdl.scheduling.validate-task-step` @ `1.0.0`

Checks task parameters and exact unique nonempty identities.

Reference profile: `collections`. Exact Data contracts used: `T`.


**Step 1 — Open a blank calculation and name it**

1. In the full Calculation editor, click **File → New definition**. Keep an
   export of the previous component before replacing its draft.
2. Click **Contract → Definition identity & description**. Enter these values:

| Field | Enter |
| --- | --- |
| Namespaced ID | `practice.sdl.scheduling.validate-task-step` |
| Exact version | `1.0.0` |
| Display name | `My C038 · Validate one task in the collection` |
| Author | Your own name |
| License | `MIT` |
| Design level | Component |
| Description | Explain the purpose stated immediately above in your own words |

**Expected:** the editor title identifies your personal component. The reference
package identity above is only a lookup key, not the ID to publish over.

**Step 2 — Enable its types and add its ports**

1. Click **File** and scroll inside the command panel to **Structured data &
   contracts**. Expand it. Click **Enable structured data** if it is shown.
2. In **Installed data contract**, select and **Embed data contract** for: **T** = `sdl.scheduling.tasks @ 1.0.0`.
3. Confirm those contract names appear below the picker.

Click **Structure → Typed interface**. For **each row** below, click the named
**Add input** or **Add output** button, set **Port name**, then select the exact
**Port type**. Use the alias table above to identify each exact record contract.

| Click | Set Port name | Select Port type |
| --- | --- | --- |
| **Public inputs → Add input** | `value` | `boolean` |
| **Public inputs → Add input** | `item` | `T.PeriodicTask` |
| **Public inputs → Add input** | `tasks` | `collection<T.PeriodicTask>` |
| **Public outputs → Add output** | `value` | `boolean` |

**Expected:** the interface lists **3 inputs** and **1 outputs** with the names
above. Fix missing/unresolved types before placing nodes.

**Step 3 — Place and configure every node**

1. Click **Behavior → Composition**. If needed, click **Show library** and
   **Show inspector**.
2. In **Execution limits**, select **Execution profile → Collection processing**.
3. Work down the next table in order. Search for the stated palette item and
   click its **Add** button. Select the newly placed node.
4. Set **Local node ID** to the first column exactly; click outside the field
   to apply it. Then follow that row's field/type/mode action and every input
   source instruction. X/Y coordinates are optional layout values.
5. For a Record field, bind its record input before choosing **Field to
   extract**. For Make record, choose **Constructed record type** before
   entering its field bindings.



| Set Local node ID | Click / configure | Set these input sources | Optional X, Y |
| --- | --- | --- | --- |
| `taskId` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → taskId** | **value source** → **Input · item** | `0, 0` |
| `offset` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → offset** | **value source** → **Input · item** | `340, 0` |
| `wcet` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → wcet** | **value source** → **Input · item** | `680, 0` |
| `deadline` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → deadline** | **value source** → **Input · item** | `1020, 0` |
| `period` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → period** | **value source** → **Input · item** | `0, 200` |
| `scope` | Search **My C036** → **Add**; use [your C036](#component-c036); **Execution mode → Once** | **c source** → **wcet.result**<br>**d source** → **deadline.result**<br>**o source** → **offset.result**<br>**t source** → **period.result** | `340, 200` |
| `duplicates` | Search **My C037** → **Add**; use [your C037](#component-c037); **Execution mode → Fold collection**; **Maximum iterations → 16**; **Iteration evidence → Summary only** | **target source** → **taskId.result**<br>**value source** → **Typed literal**; integer `0`<br>**values source** → **Input · tasks** | `680, 200` |
| `unique` | Search **Equal** → **Add** | **left source** → **duplicates.result**<br>**right source** → **Typed literal**; integer `1` | `1020, 200` |
| `empty` | Search **Equal** → **Add** | **left source** → **taskId.result**<br>**right source** → **Typed literal**; string **empty text** | `0, 400` |
| `named` | Search **Not** → **Add** | **value source** → **empty.result** | `340, 400` |
| `identityOK` | Search **And** → **Add** | **left source** → **unique.result**<br>**right source** → **named.result** | `680, 400` |
| `scopeOK` | Search **And** → **Add** | **left source** → **identityOK.result**<br>**right source** → **scope.valid** | `1020, 400` |
| `valid` | Search **And** → **Add** | **left source** → **Input · value**<br>**right source** → **scopeOK.result** | `0, 600` |

**Expected:** all **13 nodes** exist and every row's input controls have a
source. A red Unbound or Unresolved control still needs correction.

**Step 4 — Bind the public outputs and validate**

In the right inspector, scroll to **Public output bindings**. Set each named
output's source as follows:



| Public output control | Choose its source |
| --- | --- |
| **Output value source** | **valid.result** |

Click **Validate composition**. Expect a notice beginning **Valid typed
composition**, with no validation issue list. This checks the graph's structure
and exact types; it does not by itself prove the mathematical result.



**Step 5 — Record the test status honestly**

This reference helper has **no supplied standalone definition case**. Do not
copy an observed output into Expected and call it independent verification.
You may enter a paper-derived helper example from the learning guide. Otherwise
record **structure validated; behavior awaiting parent tests**, then assemble
and test its calling public root ([C057](#component-c057)).

A zero-case test report is **Unverified**. Publishing this helper for parent
assembly does not change that status.


**Step 6 — Publish, export and stop this component lesson**

1. Click **File → Install bundle**. Expect **Exact bundle installed**.
2. Click **File → Export bundle**. Keep the downloaded JSON; optionally rename
   a saved copy to `C038-validate-task-step.bundle.json`.
3. Record `C038 → practice.sdl.scheduling.validate-task-step @ 1.0.0` and the actual exported root
   digest in your learning log. Do not copy the reference digest.
4. When a later table says **Add My C038**, search for your published display
   name and add that component. Do not import its bundle over the parent draft.

**Stop:** the required nodes, ports and output bindings are present; validation
succeeds; the helper is marked awaiting independent/parent tests; and your personal
bundle has been exported. Start the next component only after saving this one.

<a id="component-c039"></a>

### C039 · Validate collection scheduling inputs

Reference package: `sdl.scheduling.validate-task-collection` @ `1.0.0`

Accepts 1–16 independent synchronous tasks with unique nonempty taskId, positive C/D/T <= 1000000, D <= T, and policy RM or DM. C > D is supported and leads to a genuine deadline miss.

Reference profile: `collections`. Exact Data contracts used: `T`.


**Step 1 — Open a blank calculation and name it**

1. In the full Calculation editor, click **File → New definition**. Keep an
   export of the previous component before replacing its draft.
2. Click **Contract → Definition identity & description**. Enter these values:

| Field | Enter |
| --- | --- |
| Namespaced ID | `practice.sdl.scheduling.validate-task-collection` |
| Exact version | `1.0.0` |
| Display name | `My C039 · Validate collection scheduling inputs` |
| Author | Your own name |
| License | `MIT` |
| Design level | Component |
| Description | Explain the purpose stated immediately above in your own words |

**Expected:** the editor title identifies your personal component. The reference
package identity above is only a lookup key, not the ID to publish over.

**Step 2 — Enable its types and add its ports**

1. Click **File** and scroll inside the command panel to **Structured data &
   contracts**. Expand it. Click **Enable structured data** if it is shown.
2. In **Installed data contract**, select and **Embed data contract** for: **T** = `sdl.scheduling.tasks @ 1.0.0`.
3. Confirm those contract names appear below the picker.

Click **Structure → Typed interface**. For **each row** below, click the named
**Add input** or **Add output** button, set **Port name**, then select the exact
**Port type**. Use the alias table above to identify each exact record contract.

| Click | Set Port name | Select Port type |
| --- | --- | --- |
| **Public inputs → Add input** | `tasks` | `collection<T.PeriodicTask>` |
| **Public inputs → Add input** | `policy` | `string` |
| **Public outputs → Add output** | `supported` | `boolean` |
| **Public outputs → Add output** | `reason` | `string` |
| **Public outputs → Add output** | `taskCount` | `integer` |

**Expected:** the interface lists **2 inputs** and **3 outputs** with the names
above. Fix missing/unresolved types before placing nodes.

**Step 3 — Place and configure every node**

1. Click **Behavior → Composition**. If needed, click **Show library** and
   **Show inspector**.
2. In **Execution limits**, select **Execution profile → Collection processing**.
3. Work down the next table in order. Search for the stated palette item and
   click its **Add** button. Select the newly placed node.
4. Set **Local node ID** to the first column exactly; click outside the field
   to apply it. Then follow that row's field/type/mode action and every input
   source instruction. X/Y coordinates are optional layout values.
5. For a Record field, bind its record input before choosing **Field to
   extract**. For Make record, choose **Constructed record type** before
   entering its field bindings.



| Set Local node ID | Click / configure | Set these input sources | Optional X, Y |
| --- | --- | --- | --- |
| `count` | Search **Collection count** → **Add** | **values source** → **Input · tasks** | `0, 0` |
| `nonempty` | Search **Less than** → **Add** | **left source** → **Typed literal**; integer `0`<br>**right source** → **count.result** | `340, 0` |
| `bounded` | Search **Less or equal** → **Add** | **left source** → **count.result**<br>**right source** → **Typed literal**; integer `16` | `680, 0` |
| `countOK` | Search **And** → **Add** | **left source** → **nonempty.result**<br>**right source** → **bounded.result** | `1020, 0` |
| `rm` | Search **Equal** → **Add** | **left source** → **Input · policy**<br>**right source** → **Typed literal**; string `RM` | `0, 200` |
| `dm` | Search **Equal** → **Add** | **left source** → **Input · policy**<br>**right source** → **Typed literal**; string `DM` | `340, 200` |
| `policyOK` | Search **Or** → **Add** | **left source** → **rm.result**<br>**right source** → **dm.result** | `680, 200` |
| `tasksValid` | Search **My C038** → **Add**; use [your C038](#component-c038); **Execution mode → Fold collection**; **Maximum iterations → 16**; **Iteration evidence → Summary only** | **tasks source** → **Input · tasks**<br>**value source** → **Typed literal**; Boolean **true**<br>**values source** → **Input · tasks** | `1020, 200` |
| `complete` | Search **And** → **Add** | **left source** → **tasksValid.completed**<br>**right source** → **tasksValid.result** | `0, 400` |
| `validCount` | Search **And** → **Add** | **left source** → **complete.result**<br>**right source** → **countOK.result** | `340, 400` |
| `supported` | Search **And** → **Add** | **left source** → **validCount.result**<br>**right source** → **policyOK.result** | `680, 400` |
| `taskReason` | Search **Select** → **Add** | **condition source** → **countOK.result**<br>**falseValue source** → **Typed literal**; string `unsupported_task_count`<br>**trueValue source** → **Typed literal**; string `unsupported_task_values` | `1020, 400` |
| `policyReason` | Search **Select** → **Add** | **condition source** → **policyOK.result**<br>**falseValue source** → **Typed literal**; string `unsupported_policy`<br>**trueValue source** → **taskReason.result** | `0, 600` |
| `reason` | Search **Select** → **Add** | **condition source** → **supported.result**<br>**falseValue source** → **policyReason.result**<br>**trueValue source** → **Typed literal**; string `supported` | `340, 600` |

**Expected:** all **14 nodes** exist and every row's input controls have a
source. A red Unbound or Unresolved control still needs correction.

**Step 4 — Bind the public outputs and validate**

In the right inspector, scroll to **Public output bindings**. Set each named
output's source as follows:



| Public output control | Choose its source |
| --- | --- |
| **Output reason source** | **reason.result** |
| **Output supported source** | **supported.result** |
| **Output taskCount source** | **count.result** |

Click **Validate composition**. Expect a notice beginning **Valid typed
composition**, with no validation issue list. This checks the graph's structure
and exact types; it does not by itself prove the mathematical result.



**Step 5 — Record the test status honestly**

This reference helper has **no supplied standalone definition case**. Do not
copy an observed output into Expected and call it independent verification.
You may enter a paper-derived helper example from the learning guide. Otherwise
record **structure validated; behavior awaiting parent tests**, then assemble
and test its calling public root ([C057](#component-c057)).

A zero-case test report is **Unverified**. Publishing this helper for parent
assembly does not change that status.


**Step 6 — Publish, export and stop this component lesson**

1. Click **File → Install bundle**. Expect **Exact bundle installed**.
2. Click **File → Export bundle**. Keep the downloaded JSON; optionally rename
   a saved copy to `C039-validate-task-collection.bundle.json`.
3. Record `C039 → practice.sdl.scheduling.validate-task-collection @ 1.0.0` and the actual exported root
   digest in your learning log. Do not copy the reference digest.
4. When a later table says **Add My C039**, search for your published display
   name and add that component. Do not import its bundle over the parent draft.

**Stop:** the required nodes, ports and output bindings are present; validation
succeeds; the helper is marked awaiting independent/parent tests; and your personal
bundle has been exported. Start the next component only after saving this one.

<a id="component-c040"></a>

### C040 · Sum higher-priority interference

Reference package: `sdl.analysis.collection-interference-step` @ `1.0.0`

One fold step includes ceil(R/Tj)*Cj only for a strictly higher-priority task. RM compares periods; DM compares relative deadlines. Equal priorities are broken by the immutable input order. Preconditions: the complete task collection passed scope validation.

Reference profile: `collections`. Exact Data contracts used: `T`, `R`.


**Step 1 — Open a blank calculation and name it**

1. In the full Calculation editor, click **File → New definition**. Keep an
   export of the previous component before replacing its draft.
2. Click **Contract → Definition identity & description**. Enter these values:

| Field | Enter |
| --- | --- |
| Namespaced ID | `practice.sdl.analysis.collection-interference-step` |
| Exact version | `1.0.0` |
| Display name | `My C040 · Sum higher-priority interference` |
| Author | Your own name |
| License | `MIT` |
| Design level | Component |
| Description | Explain the purpose stated immediately above in your own words |

**Expected:** the editor title identifies your personal component. The reference
package identity above is only a lookup key, not the ID to publish over.

**Step 2 — Enable its types and add its ports**

1. Click **File** and scroll inside the command panel to **Structured data &
   contracts**. Expand it. Click **Enable structured data** if it is shown.
2. In **Installed data contract**, select and **Embed data contract** for: **T** = `sdl.scheduling.tasks @ 1.0.0`; **R** = `sdl.scheduling.analysis @ 1.0.0`.
3. Confirm those contract names appear below the picker.

Click **Structure → Typed interface**. For **each row** below, click the named
**Add input** or **Add output** button, set **Port name**, then select the exact
**Port type**. Use the alias table above to identify each exact record contract.

| Click | Set Port name | Select Port type |
| --- | --- | --- |
| **Public inputs → Add input** | `value` | `R.InterferenceSum` |
| **Public inputs → Add input** | `item` | `T.PeriodicTask` |
| **Public inputs → Add input** | `response` | `integer` |
| **Public inputs → Add input** | `targetPriority` | `integer` |
| **Public inputs → Add input** | `targetIndex` | `integer` |
| **Public inputs → Add input** | `isDM` | `boolean` |
| **Public outputs → Add output** | `value` | `R.InterferenceSum` |

**Expected:** the interface lists **6 inputs** and **1 outputs** with the names
above. Fix missing/unresolved types before placing nodes.

**Step 3 — Place and configure every node**

1. Click **Behavior → Composition**. If needed, click **Show library** and
   **Show inspector**.
2. In **Execution limits**, select **Execution profile → Collection processing**.
3. Work down the next table in order. Search for the stated palette item and
   click its **Add** button. Select the newly placed node.
4. Set **Local node ID** to the first column exactly; click outside the field
   to apply it. Then follow that row's field/type/mode action and every input
   source instruction. X/Y coordinates are optional layout values.
5. For a Record field, bind its record input before choosing **Field to
   extract**. For Make record, choose **Constructed record type** before
   entering its field bindings.



| Set Local node ID | Click / configure | Set these input sources | Optional X, Y |
| --- | --- | --- | --- |
| `sum` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → sum** | **value source** → **Input · value** | `0, 0` |
| `index` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → index** | **value source** → **Input · value** | `340, 0` |
| `wcet` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → wcet** | **value source** → **Input · item** | `680, 0` |
| `period` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → period** | **value source** → **Input · item** | `1020, 0` |
| `deadline` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → deadline** | **value source** → **Input · item** | `0, 200` |
| `priority` | Search **Select** → **Add** | **condition source** → **Input · isDM**<br>**falseValue source** → **period.result**<br>**trueValue source** → **deadline.result** | `340, 200` |
| `smallerPriority` | Search **Less than** → **Add** | **left source** → **priority.result**<br>**right source** → **Input · targetPriority** | `680, 200` |
| `samePriority` | Search **Equal** → **Add** | **left source** → **priority.result**<br>**right source** → **Input · targetPriority** | `1020, 200` |
| `earlierInInput` | Search **Less than** → **Add** | **left source** → **index.result**<br>**right source** → **Input · targetIndex** | `0, 400` |
| `priorityTie` | Search **And** → **Add** | **left source** → **samePriority.result**<br>**right source** → **earlierInInput.result** | `340, 400` |
| `higherPriority` | Search **Or** → **Add** | **left source** → **smallerPriority.result**<br>**right source** → **priorityTie.result** | `680, 400` |
| `releasedJobs` | Search **Ceiling divide** → **Add** | **left source** → **Input · response**<br>**right source** → **period.result** | `1020, 400` |
| `demand` | Search **Multiply** → **Add** | **left source** → **releasedJobs.result**<br>**right source** → **wcet.result** | `0, 600` |
| `includedDemand` | Search **Select** → **Add** | **condition source** → **higherPriority.result**<br>**falseValue source** → **Typed literal**; integer `0`<br>**trueValue source** → **demand.result** | `340, 600` |
| `nextSum` | Search **Add** → **Add** | **left source** → **sum.result**<br>**right source** → **includedDemand.result** | `680, 600` |
| `nextIndex` | Search **Add** → **Add** | **left source** → **index.result**<br>**right source** → **Typed literal**; integer `1` | `1020, 600` |
| `accumulator` | Search **Make record** → **Add**; **Constructed record type → R.InterferenceSum** first, then fill its fields | **index source** → **nextIndex.result**<br>**sum source** → **nextSum.result** | `0, 800` |

**Expected:** all **17 nodes** exist and every row's input controls have a
source. A red Unbound or Unresolved control still needs correction.

**Step 4 — Bind the public outputs and validate**

In the right inspector, scroll to **Public output bindings**. Set each named
output's source as follows:



| Public output control | Choose its source |
| --- | --- |
| **Output value source** | **accumulator.result** |

Click **Validate composition**. Expect a notice beginning **Valid typed
composition**, with no validation issue list. This checks the graph's structure
and exact types; it does not by itself prove the mathematical result.



**Step 5 — Record the test status honestly**

This reference helper has **no supplied standalone definition case**. Do not
copy an observed output into Expected and call it independent verification.
You may enter a paper-derived helper example from the learning guide. Otherwise
record **structure validated; behavior awaiting parent tests**, then assemble
and test its calling public root ([C057](#component-c057)).

A zero-case test report is **Unverified**. Publishing this helper for parent
assembly does not change that status.


**Step 6 — Publish, export and stop this component lesson**

1. Click **File → Install bundle**. Expect **Exact bundle installed**.
2. Click **File → Export bundle**. Keep the downloaded JSON; optionally rename
   a saved copy to `C040-collection-interference-step.bundle.json`.
3. Record `C040 → practice.sdl.analysis.collection-interference-step @ 1.0.0` and the actual exported root
   digest in your learning log. Do not copy the reference digest.
4. When a later table says **Add My C040**, search for your published display
   name and add that component. Do not import its bundle over the parent draft.

**Stop:** the required nodes, ports and output bindings are present; validation
succeeds; the helper is marked awaiting independent/parent tests; and your personal
bundle has been exported. Start the next component only after saving this one.

<a id="component-c041"></a>

### C041 · Collection response-time recurrence

Reference package: `sdl.analysis.collection-response-step` @ `1.0.0`

Calculates Rnext=Ci+sum higher-priority ceil(R/Tj)*Cj. Stops at a fixed point or a deadline crossing, only after the entire validated collection was examined. Preconditions: 1..16 supported tasks and a target index belonging to that collection.

Reference profile: `collections`. Exact Data contracts used: `T`, `R`.


**Step 1 — Open a blank calculation and name it**

1. In the full Calculation editor, click **File → New definition**. Keep an
   export of the previous component before replacing its draft.
2. Click **Contract → Definition identity & description**. Enter these values:

| Field | Enter |
| --- | --- |
| Namespaced ID | `practice.sdl.analysis.collection-response-step` |
| Exact version | `1.0.0` |
| Display name | `My C041 · Collection response-time recurrence` |
| Author | Your own name |
| License | `MIT` |
| Design level | Component |
| Description | Explain the purpose stated immediately above in your own words |

**Expected:** the editor title identifies your personal component. The reference
package identity above is only a lookup key, not the ID to publish over.

**Step 2 — Enable its types and add its ports**

1. Click **File** and scroll inside the command panel to **Structured data &
   contracts**. Expand it. Click **Enable structured data** if it is shown.
2. In **Installed data contract**, select and **Embed data contract** for: **T** = `sdl.scheduling.tasks @ 1.0.0`; **R** = `sdl.scheduling.analysis @ 1.0.0`.
3. Confirm those contract names appear below the picker.

Click **Structure → Typed interface**. For **each row** below, click the named
**Add input** or **Add output** button, set **Port name**, then select the exact
**Port type**. Use the alias table above to identify each exact record contract.

| Click | Set Port name | Select Port type |
| --- | --- | --- |
| **Public inputs → Add input** | `value` | `integer` |
| **Public inputs → Add input** | `targetC` | `integer` |
| **Public inputs → Add input** | `targetD` | `integer` |
| **Public inputs → Add input** | `targetPriority` | `integer` |
| **Public inputs → Add input** | `targetIndex` | `integer` |
| **Public inputs → Add input** | `tasks` | `collection<T.PeriodicTask>` |
| **Public inputs → Add input** | `isDM` | `boolean` |
| **Public outputs → Add output** | `value` | `integer` |
| **Public outputs → Add output** | `done` | `boolean` |

**Expected:** the interface lists **7 inputs** and **2 outputs** with the names
above. Fix missing/unresolved types before placing nodes.

**Step 3 — Place and configure every node**

1. Click **Behavior → Composition**. If needed, click **Show library** and
   **Show inspector**.
2. In **Execution limits**, select **Execution profile → Collection processing**.
3. Work down the next table in order. Search for the stated palette item and
   click its **Add** button. Select the newly placed node.
4. Set **Local node ID** to the first column exactly; click outside the field
   to apply it. Then follow that row's field/type/mode action and every input
   source instruction. X/Y coordinates are optional layout values.
5. For a Record field, bind its record input before choosing **Field to
   extract**. For Make record, choose **Constructed record type** before
   entering its field bindings.



| Set Local node ID | Click / configure | Set these input sources | Optional X, Y |
| --- | --- | --- | --- |
| `interference` | Search **My C040** → **Add**; use [your C040](#component-c040); **Execution mode → Fold collection**; **Maximum iterations → 16**; **Iteration evidence → Inherit execution profile** | **isDM source** → **Input · isDM**<br>**response source** → **Input · value**<br>**targetIndex source** → **Input · targetIndex**<br>**targetPriority source** → **Input · targetPriority**<br>**value source** → **Typed literal**; enter [L022](#literal-l022) using the literal-entry instructions above<br>**values source** → **Input · tasks** | `0, 0` |
| `interferenceSum` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → sum** | **value source** → **interference.result** | `340, 0` |
| `nextResponse` | Search **Add** → **Add** | **left source** → **Input · targetC**<br>**right source** → **interferenceSum.result** | `680, 0` |
| `fixedPoint` | Search **Equal** → **Add** | **left source** → **nextResponse.result**<br>**right source** → **Input · value** | `1020, 0` |
| `deadlineCrossed` | Search **Less than** → **Add** | **left source** → **Input · targetD**<br>**right source** → **nextResponse.result** | `0, 200` |
| `stopCondition` | Search **Or** → **Add** | **left source** → **fixedPoint.result**<br>**right source** → **deadlineCrossed.result** | `340, 200` |
| `completeStop` | Search **And** → **Add** | **left source** → **stopCondition.result**<br>**right source** → **interference.completed** | `680, 200` |

**Expected:** all **7 nodes** exist and every row's input controls have a
source. A red Unbound or Unresolved control still needs correction.

**Step 4 — Bind the public outputs and validate**

In the right inspector, scroll to **Public output bindings**. Set each named
output's source as follows:



| Public output control | Choose its source |
| --- | --- |
| **Output done source** | **completeStop.result** |
| **Output value source** | **nextResponse.result** |

Click **Validate composition**. Expect a notice beginning **Valid typed
composition**, with no validation issue list. This checks the graph's structure
and exact types; it does not by itself prove the mathematical result.



**Step 5 — Record the test status honestly**

This reference helper has **no supplied standalone definition case**. Do not
copy an observed output into Expected and call it independent verification.
You may enter a paper-derived helper example from the learning guide. Otherwise
record **structure validated; behavior awaiting parent tests**, then assemble
and test its calling public root ([C057](#component-c057)).

A zero-case test report is **Unverified**. Publishing this helper for parent
assembly does not change that status.


**Step 6 — Publish, export and stop this component lesson**

1. Click **File → Install bundle**. Expect **Exact bundle installed**.
2. Click **File → Export bundle**. Keep the downloaded JSON; optionally rename
   a saved copy to `C041-collection-response-step.bundle.json`.
3. Record `C041 → practice.sdl.analysis.collection-response-step @ 1.0.0` and the actual exported root
   digest in your learning log. Do not copy the reference digest.
4. When a later table says **Add My C041**, search for your published display
   name and add that component. Do not import its bundle over the parent draft.

**Stop:** the required nodes, ports and output bindings are present; validation
succeeds; the helper is marked awaiting independent/parent tests; and your personal
bundle has been exported. Start the next component only after saving this one.

<a id="component-c042"></a>

### C042 · Analyse one task from a collection

Reference package: `sdl.analysis.collection-task-response` @ `1.0.0`

One outer fold step runs at most 16 response-time iterations and appends a per-task result. Results retain input order. The final recurrence value is a bound, not an exact response after deadline crossing or exhaustion.

Reference profile: `collections`. Exact Data contracts used: `T`, `R`.


**Step 1 — Open a blank calculation and name it**

1. In the full Calculation editor, click **File → New definition**. Keep an
   export of the previous component before replacing its draft.
2. Click **Contract → Definition identity & description**. Enter these values:

| Field | Enter |
| --- | --- |
| Namespaced ID | `practice.sdl.analysis.collection-task-response` |
| Exact version | `1.0.0` |
| Display name | `My C042 · Analyse one task from a collection` |
| Author | Your own name |
| License | `MIT` |
| Design level | Component |
| Description | Explain the purpose stated immediately above in your own words |

**Expected:** the editor title identifies your personal component. The reference
package identity above is only a lookup key, not the ID to publish over.

**Step 2 — Enable its types and add its ports**

1. Click **File** and scroll inside the command panel to **Structured data &
   contracts**. Expand it. Click **Enable structured data** if it is shown.
2. In **Installed data contract**, select and **Embed data contract** for: **T** = `sdl.scheduling.tasks @ 1.0.0`; **R** = `sdl.scheduling.analysis @ 1.0.0`.
3. Confirm those contract names appear below the picker.

Click **Structure → Typed interface**. For **each row** below, click the named
**Add input** or **Add output** button, set **Port name**, then select the exact
**Port type**. Use the alias table above to identify each exact record contract.

| Click | Set Port name | Select Port type |
| --- | --- | --- |
| **Public inputs → Add input** | `value` | `collection<R.ResponseResult>` |
| **Public inputs → Add input** | `item` | `T.PeriodicTask` |
| **Public inputs → Add input** | `tasks` | `collection<T.PeriodicTask>` |
| **Public inputs → Add input** | `isDM` | `boolean` |
| **Public outputs → Add output** | `value` | `collection<R.ResponseResult>` |

**Expected:** the interface lists **4 inputs** and **1 outputs** with the names
above. Fix missing/unresolved types before placing nodes.

**Step 3 — Place and configure every node**

1. Click **Behavior → Composition**. If needed, click **Show library** and
   **Show inspector**.
2. In **Execution limits**, select **Execution profile → Collection processing**.
3. Work down the next table in order. Search for the stated palette item and
   click its **Add** button. Select the newly placed node.
4. Set **Local node ID** to the first column exactly; click outside the field
   to apply it. Then follow that row's field/type/mode action and every input
   source instruction. X/Y coordinates are optional layout values.
5. For a Record field, bind its record input before choosing **Field to
   extract**. For Make record, choose **Constructed record type** before
   entering its field bindings.



| Set Local node ID | Click / configure | Set these input sources | Optional X, Y |
| --- | --- | --- | --- |
| `taskId` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → taskId** | **value source** → **Input · item** | `0, 0` |
| `wcet` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → wcet** | **value source** → **Input · item** | `340, 0` |
| `deadline` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → deadline** | **value source** → **Input · item** | `680, 0` |
| `period` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → period** | **value source** → **Input · item** | `1020, 0` |
| `taskIndex` | Search **Collection count** → **Add** | **values source** → **Input · value** | `0, 200` |
| `priority` | Search **Select** → **Add** | **condition source** → **Input · isDM**<br>**falseValue source** → **period.result**<br>**trueValue source** → **deadline.result** | `340, 200` |
| `response` | Search **My C041** → **Add**; use [your C041](#component-c041); **Execution mode → Repeat until done**; **Maximum iterations → 16**; **Iteration evidence → Summary only** | **isDM source** → **Input · isDM**<br>**targetC source** → **wcet.result**<br>**targetD source** → **deadline.result**<br>**targetIndex source** → **taskIndex.result**<br>**targetPriority source** → **priority.result**<br>**tasks source** → **Input · tasks**<br>**value source** → **wcet.result** | `680, 200` |
| `meetsDeadline` | Search **Less or equal** → **Add** | **left source** → **response.result**<br>**right source** → **deadline.result** | `1020, 200` |
| `deadlineVerdict` | Search **Select** → **Add** | **condition source** → **meetsDeadline.result**<br>**falseValue source** → **Typed literal**; string `unschedulable`<br>**trueValue source** → **Typed literal**; string `schedulable` | `0, 400` |
| `boundedVerdict` | Search **Select** → **Add** | **condition source** → **response.completed**<br>**falseValue source** → **Typed literal**; string `inconclusive`<br>**trueValue source** → **deadlineVerdict.result** | `340, 400` |
| `taskResult` | Search **Make record** → **Add**; **Constructed record type → R.ResponseResult** first, then fill its fields | **analysisComplete source** → **response.completed**<br>**deadline source** → **deadline.result**<br>**iterations source** → **response.iterations**<br>**order source** → **taskIndex.result**<br>**period source** → **period.result**<br>**priority source** → **priority.result**<br>**responseTime source** → **response.result**<br>**status source** → **boundedVerdict.result**<br>**taskId source** → **taskId.result**<br>**wcet source** → **wcet.result** | `680, 400` |
| `appendResult` | Search **Append record** → **Add** | **value source** → **taskResult.result**<br>**values source** → **Input · value** | `1020, 400` |

**Expected:** all **12 nodes** exist and every row's input controls have a
source. A red Unbound or Unresolved control still needs correction.

**Step 4 — Bind the public outputs and validate**

In the right inspector, scroll to **Public output bindings**. Set each named
output's source as follows:



| Public output control | Choose its source |
| --- | --- |
| **Output value source** | **appendResult.result** |

Click **Validate composition**. Expect a notice beginning **Valid typed
composition**, with no validation issue list. This checks the graph's structure
and exact types; it does not by itself prove the mathematical result.



**Step 5 — Record the test status honestly**

This reference helper has **no supplied standalone definition case**. Do not
copy an observed output into Expected and call it independent verification.
You may enter a paper-derived helper example from the learning guide. Otherwise
record **structure validated; behavior awaiting parent tests**, then assemble
and test its calling public root ([C057](#component-c057)).

A zero-case test report is **Unverified**. Publishing this helper for parent
assembly does not change that status.


**Step 6 — Publish, export and stop this component lesson**

1. Click **File → Install bundle**. Expect **Exact bundle installed**.
2. Click **File → Export bundle**. Keep the downloaded JSON; optionally rename
   a saved copy to `C042-collection-task-response.bundle.json`.
3. Record `C042 → practice.sdl.analysis.collection-task-response @ 1.0.0` and the actual exported root
   digest in your learning log. Do not copy the reference digest.
4. When a later table says **Add My C042**, search for your published display
   name and add that component. Do not import its bundle over the parent draft.

**Stop:** the required nodes, ports and output bindings are present; validation
succeeds; the helper is marked awaiting independent/parent tests; and your personal
bundle has been exported. Start the next component only after saving this one.

<a id="component-c043"></a>

### C043 · Combine per-task analytical verdicts

Reference package: `sdl.analysis.collection-result-aggregate` @ `1.0.0`

Combines proven deadline failures and completion flags. A proven miss is sufficient for overall unschedulability even if another task exhausted its iteration budget.

Reference profile: `collections`. Exact Data contracts used: `T`, `R`.


**Step 1 — Open a blank calculation and name it**

1. In the full Calculation editor, click **File → New definition**. Keep an
   export of the previous component before replacing its draft.
2. Click **Contract → Definition identity & description**. Enter these values:

| Field | Enter |
| --- | --- |
| Namespaced ID | `practice.sdl.analysis.collection-result-aggregate` |
| Exact version | `1.0.0` |
| Display name | `My C043 · Combine per-task analytical verdicts` |
| Author | Your own name |
| License | `MIT` |
| Design level | Component |
| Description | Explain the purpose stated immediately above in your own words |

**Expected:** the editor title identifies your personal component. The reference
package identity above is only a lookup key, not the ID to publish over.

**Step 2 — Enable its types and add its ports**

1. Click **File** and scroll inside the command panel to **Structured data &
   contracts**. Expand it. Click **Enable structured data** if it is shown.
2. In **Installed data contract**, select and **Embed data contract** for: **T** = `sdl.scheduling.tasks @ 1.0.0`; **R** = `sdl.scheduling.analysis @ 1.0.0`.
3. Confirm those contract names appear below the picker.

Click **Structure → Typed interface**. For **each row** below, click the named
**Add input** or **Add output** button, set **Port name**, then select the exact
**Port type**. Use the alias table above to identify each exact record contract.

| Click | Set Port name | Select Port type |
| --- | --- | --- |
| **Public inputs → Add input** | `value` | `R.ResponseAggregate` |
| **Public inputs → Add input** | `item` | `R.ResponseResult` |
| **Public outputs → Add output** | `value` | `R.ResponseAggregate` |

**Expected:** the interface lists **2 inputs** and **1 outputs** with the names
above. Fix missing/unresolved types before placing nodes.

**Step 3 — Place and configure every node**

1. Click **Behavior → Composition**. If needed, click **Show library** and
   **Show inspector**.
2. In **Execution limits**, select **Execution profile → Collection processing**.
3. Work down the next table in order. Search for the stated palette item and
   click its **Add** button. Select the newly placed node.
4. Set **Local node ID** to the first column exactly; click outside the field
   to apply it. Then follow that row's field/type/mode action and every input
   source instruction. X/Y coordinates are optional layout values.
5. For a Record field, bind its record input before choosing **Field to
   extract**. For Make record, choose **Constructed record type** before
   entering its field bindings.



| Set Local node ID | Click / configure | Set these input sources | Optional X, Y |
| --- | --- | --- | --- |
| `status` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → status** | **value source** → **Input · item** | `0, 0` |
| `completed` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → analysisComplete** | **value source** → **Input · item** | `340, 0` |
| `oldMiss` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → anyMiss** | **value source** → **Input · value** | `680, 0` |
| `oldComplete` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → allComplete** | **value source** → **Input · value** | `1020, 0` |
| `taskMiss` | Search **Equal** → **Add** | **left source** → **status.result**<br>**right source** → **Typed literal**; string `unschedulable` | `0, 200` |
| `anyMiss` | Search **Or** → **Add** | **left source** → **oldMiss.result**<br>**right source** → **taskMiss.result** | `340, 200` |
| `allComplete` | Search **And** → **Add** | **left source** → **oldComplete.result**<br>**right source** → **completed.result** | `680, 200` |
| `aggregate` | Search **Make record** → **Add**; **Constructed record type → R.ResponseAggregate** first, then fill its fields | **allComplete source** → **allComplete.result**<br>**anyMiss source** → **anyMiss.result** | `1020, 200` |

**Expected:** all **8 nodes** exist and every row's input controls have a
source. A red Unbound or Unresolved control still needs correction.

**Step 4 — Bind the public outputs and validate**

In the right inspector, scroll to **Public output bindings**. Set each named
output's source as follows:



| Public output control | Choose its source |
| --- | --- |
| **Output value source** | **aggregate.result** |

Click **Validate composition**. Expect a notice beginning **Valid typed
composition**, with no validation issue list. This checks the graph's structure
and exact types; it does not by itself prove the mathematical result.



**Step 5 — Record the test status honestly**

This reference helper has **no supplied standalone definition case**. Do not
copy an observed output into Expected and call it independent verification.
You may enter a paper-derived helper example from the learning guide. Otherwise
record **structure validated; behavior awaiting parent tests**, then assemble
and test its calling public root ([C057](#component-c057)).

A zero-case test report is **Unverified**. Publishing this helper for parent
assembly does not change that status.


**Step 6 — Publish, export and stop this component lesson**

1. Click **File → Install bundle**. Expect **Exact bundle installed**.
2. Click **File → Export bundle**. Keep the downloaded JSON; optionally rename
   a saved copy to `C043-collection-result-aggregate.bundle.json`.
3. Record `C043 → practice.sdl.analysis.collection-result-aggregate @ 1.0.0` and the actual exported root
   digest in your learning log. Do not copy the reference digest.
4. When a later table says **Add My C043**, search for your published display
   name and add that component. Do not import its bundle over the parent draft.

**Stop:** the required nodes, ports and output bindings are present; validation
succeeds; the helper is marked awaiting independent/parent tests; and your personal
bundle has been exported. Start the next component only after saving this one.

<a id="component-c044"></a>

### C044 · RM / DM task collection analysis

Reference package: `sdl.analysis.collection-response-time` @ `1.0.0`

Analytical response-time proof for 1..16 independent, fully preemptive synchronous periodic tasks on one processor with zero overhead, positive integer C/D/T <=1000000, D<=T, unique nonempty IDs. policy is RM or DM; ties follow input order. Each task uses at most 16 fixed-point iterations. Unsupported inputs yield no per-task results. A deadline crossing proves unschedulability; an exhausted recurrence stays inconclusive. This is a portable model, not a finite scheduling simulation.

Reference profile: `collections`. Exact Data contracts used: `T`, `R`.


**Step 1 — Open a blank calculation and name it**

1. In the full Calculation editor, click **File → New definition**. Keep an
   export of the previous component before replacing its draft.
2. Click **Contract → Definition identity & description**. Enter these values:

| Field | Enter |
| --- | --- |
| Namespaced ID | `practice.sdl.analysis.collection-response-time` |
| Exact version | `1.0.0` |
| Display name | `My C044 · RM / DM task collection analysis` |
| Author | Your own name |
| License | `MIT` |
| Design level | Component |
| Description | Explain the purpose stated immediately above in your own words |

**Expected:** the editor title identifies your personal component. The reference
package identity above is only a lookup key, not the ID to publish over.

**Step 2 — Enable its types and add its ports**

1. Click **File** and scroll inside the command panel to **Structured data &
   contracts**. Expand it. Click **Enable structured data** if it is shown.
2. In **Installed data contract**, select and **Embed data contract** for: **T** = `sdl.scheduling.tasks @ 1.0.0`; **R** = `sdl.scheduling.analysis @ 1.0.0`.
3. Confirm those contract names appear below the picker.

Click **Structure → Typed interface**. For **each row** below, click the named
**Add input** or **Add output** button, set **Port name**, then select the exact
**Port type**. Use the alias table above to identify each exact record contract.

| Click | Set Port name | Select Port type |
| --- | --- | --- |
| **Public inputs → Add input** | `tasks` | `collection<T.PeriodicTask>` |
| **Public inputs → Add input** | `policy` | `string` |
| **Public outputs → Add output** | `results` | `collection<R.ResponseResult>` |
| **Public outputs → Add output** | `status` | `string` |
| **Public outputs → Add output** | `supported` | `boolean` |
| **Public outputs → Add output** | `analysisComplete` | `boolean` |
| **Public outputs → Add output** | `allTasksComplete` | `boolean` |
| **Public outputs → Add output** | `taskCount` | `integer` |
| **Public outputs → Add output** | `capacity` | `integer` |
| **Public outputs → Add output** | `iterationLimit` | `integer` |

**Expected:** the interface lists **2 inputs** and **8 outputs** with the names
above. Fix missing/unresolved types before placing nodes.

**Step 3 — Place and configure every node**

1. Click **Behavior → Composition**. If needed, click **Show library** and
   **Show inspector**.
2. In **Execution limits**, select **Execution profile → Collection processing**.
3. Work down the next table in order. Search for the stated palette item and
   click its **Add** button. Select the newly placed node.
4. Set **Local node ID** to the first column exactly; click outside the field
   to apply it. Then follow that row's field/type/mode action and every input
   source instruction. X/Y coordinates are optional layout values.
5. For a Record field, bind its record input before choosing **Field to
   extract**. For Make record, choose **Constructed record type** before
   entering its field bindings.



| Set Local node ID | Click / configure | Set these input sources | Optional X, Y |
| --- | --- | --- | --- |
| `validateTasks` | Search **My C039** → **Add**; use [your C039](#component-c039); **Execution mode → Once** | **policy source** → **Input · policy**<br>**tasks source** → **Input · tasks** | `0, 0` |
| `isDM` | Search **Equal** → **Add** | **left source** → **Input · policy**<br>**right source** → **Typed literal**; string `DM` | `340, 0` |
| `safeTasks` | Search **Select** → **Add** | **condition source** → **validateTasks.supported**<br>**falseValue source** → **Typed literal**; exact **collection<T.PeriodicTask>**; leave **0 records**<br>**trueValue source** → **Input · tasks** | `680, 0` |
| `analyseTasks` | Search **My C042** → **Add**; use [your C042](#component-c042); **Execution mode → Fold collection**; **Maximum iterations → 16**; **Iteration evidence → Inherit execution profile** | **isDM source** → **isDM.result**<br>**tasks source** → **safeTasks.result**<br>**value source** → **Typed literal**; exact **collection<R.ResponseResult>**; leave **0 records**<br>**values source** → **safeTasks.result** | `1020, 0` |
| `aggregate` | Search **My C043** → **Add**; use [your C043](#component-c043); **Execution mode → Fold collection**; **Maximum iterations → 16**; **Iteration evidence → Summary only** | **value source** → **Typed literal**; enter [L023](#literal-l023) using the literal-entry instructions above<br>**values source** → **analyseTasks.result** | `0, 200` |
| `provenMiss` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → anyMiss** | **value source** → **aggregate.result** | `340, 200` |
| `allFixedPoints` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → allComplete** | **value source** → **aggregate.result** | `680, 200` |
| `allTasksTraversed` | Search **And** → **Add** | **left source** → **analyseTasks.completed**<br>**right source** → **aggregate.completed** | `1020, 200` |
| `allComplete` | Search **And** → **Add** | **left source** → **allFixedPoints.result**<br>**right source** → **allTasksTraversed.result** | `0, 400` |
| `proofAvailable` | Search **Or** → **Add** | **left source** → **provenMiss.result**<br>**right source** → **allComplete.result** | `340, 400` |
| `analysisComplete` | Search **And** → **Add** | **left source** → **validateTasks.supported**<br>**right source** → **proofAvailable.result** | `680, 400` |
| `allTasksComplete` | Search **And** → **Add** | **left source** → **validateTasks.supported**<br>**right source** → **allComplete.result** | `1020, 400` |
| `iterationStatus` | Search **Select** → **Add** | **condition source** → **allComplete.result**<br>**falseValue source** → **Typed literal**; string `inconclusive`<br>**trueValue source** → **Typed literal**; string `schedulable` | `0, 600` |
| `proofStatus` | Search **Select** → **Add** | **condition source** → **provenMiss.result**<br>**falseValue source** → **iterationStatus.result**<br>**trueValue source** → **Typed literal**; string `unschedulable` | `340, 600` |
| `status` | Search **Select** → **Add** | **condition source** → **validateTasks.supported**<br>**falseValue source** → **Typed literal**; string `unsupported`<br>**trueValue source** → **proofStatus.result** | `680, 600` |

**Expected:** all **15 nodes** exist and every row's input controls have a
source. A red Unbound or Unresolved control still needs correction.

**Step 4 — Bind the public outputs and validate**

In the right inspector, scroll to **Public output bindings**. Set each named
output's source as follows:



| Public output control | Choose its source |
| --- | --- |
| **Output allTasksComplete source** | **allTasksComplete.result** |
| **Output analysisComplete source** | **analysisComplete.result** |
| **Output capacity source** | **Typed literal**; integer `16` |
| **Output iterationLimit source** | **Typed literal**; integer `16` |
| **Output results source** | **analyseTasks.result** |
| **Output status source** | **status.result** |
| **Output supported source** | **validateTasks.supported** |
| **Output taskCount source** | **validateTasks.taskCount** |

Click **Validate composition**. Expect a notice beginning **Valid typed
composition**, with no validation issue list. This checks the graph's structure
and exact types; it does not by itself prove the mathematical result.



**Step 5 — Enter and run its 12 independent definition cases**

1. Click **Execution → Evaluate & test**.
2. Click **Add test case** for the first numbered case below. Set **Test name**
   to that case's title.
3. For each Input row, fill **Test input PORT**. For each Expected row, fill
   **Expected PORT**. Enter every declared field and preserve the exact record
   type; use the linked literal's field list for structured values.
4. Repeat **Add test case** for the remaining cases. **Selected test** lets you
   return to a case; the interface has no Duplicate test case button.
5. Click **Run definition tests**. Expect all **12 cases** to pass. Stop and
   inspect a failed output before installing this version.

The following values were supplied independently in the reference; they are
not copied from an evaluation of the graph you have just built.

Native definition cases (complete public inputs and expected outputs):

**1. One task is analysed without another input slot**

| Direction | Port | Value |
| --- | --- | --- |
| Input | `policy` | `"RM"` |
| Input | `tasks` | [L024](#literal-l024) |
| Expected | `allTasksComplete` | `true` |
| Expected | `analysisComplete` | `true` |
| Expected | `capacity` | `16` |
| Expected | `iterationLimit` | `16` |
| Expected | `results` | [L025](#literal-l025) |
| Expected | `status` | `"schedulable"` |
| Expected | `supported` | `true` |
| Expected | `taskCount` | `1` |


**2. Original RM pair**

| Direction | Port | Value |
| --- | --- | --- |
| Input | `policy` | `"RM"` |
| Input | `tasks` | [L026](#literal-l026) |
| Expected | `allTasksComplete` | `true` |
| Expected | `analysisComplete` | `true` |
| Expected | `capacity` | `16` |
| Expected | `iterationLimit` | `16` |
| Expected | `results` | [L027](#literal-l027) |
| Expected | `status` | `"schedulable"` |
| Expected | `supported` | `true` |
| Expected | `taskCount` | `2` |


**3. RM deadline failure matches the tick witness**

| Direction | Port | Value |
| --- | --- | --- |
| Input | `policy` | `"RM"` |
| Input | `tasks` | [L028](#literal-l028) |
| Expected | `allTasksComplete` | `true` |
| Expected | `analysisComplete` | `true` |
| Expected | `capacity` | `16` |
| Expected | `iterationLimit` | `16` |
| Expected | `results` | [L029](#literal-l029) |
| Expected | `status` | `"unschedulable"` |
| Expected | `supported` | `true` |
| Expected | `taskCount` | `2` |


**4. RM compares periods**

| Direction | Port | Value |
| --- | --- | --- |
| Input | `policy` | `"RM"` |
| Input | `tasks` | [L030](#literal-l030) |
| Expected | `allTasksComplete` | `true` |
| Expected | `analysisComplete` | `true` |
| Expected | `capacity` | `16` |
| Expected | `iterationLimit` | `16` |
| Expected | `results` | [L031](#literal-l031) |
| Expected | `status` | `"unschedulable"` |
| Expected | `supported` | `true` |
| Expected | `taskCount` | `2` |


**5. DM compares relative deadlines**

| Direction | Port | Value |
| --- | --- | --- |
| Input | `policy` | `"DM"` |
| Input | `tasks` | [L030](#literal-l030) |
| Expected | `allTasksComplete` | `true` |
| Expected | `analysisComplete` | `true` |
| Expected | `capacity` | `16` |
| Expected | `iterationLimit` | `16` |
| Expected | `results` | [L032](#literal-l032) |
| Expected | `status` | `"schedulable"` |
| Expected | `supported` | `true` |
| Expected | `taskCount` | `2` |


**6. Three tasks use the same model**

| Direction | Port | Value |
| --- | --- | --- |
| Input | `policy` | `"RM"` |
| Input | `tasks` | [L033](#literal-l033) |
| Expected | `allTasksComplete` | `true` |
| Expected | `analysisComplete` | `true` |
| Expected | `capacity` | `16` |
| Expected | `iterationLimit` | `16` |
| Expected | `results` | [L034](#literal-l034) |
| Expected | `status` | `"schedulable"` |
| Expected | `supported` | `true` |
| Expected | `taskCount` | `3` |


**7. An exhausted response recurrence stays inconclusive**

| Direction | Port | Value |
| --- | --- | --- |
| Input | `policy` | `"RM"` |
| Input | `tasks` | [L035](#literal-l035) |
| Expected | `allTasksComplete` | `false` |
| Expected | `analysisComplete` | `false` |
| Expected | `capacity` | `16` |
| Expected | `iterationLimit` | `16` |
| Expected | `results` | [L036](#literal-l036) |
| Expected | `status` | `"inconclusive"` |
| Expected | `supported` | `true` |
| Expected | `taskCount` | `2` |


**8. Eight task records**

| Direction | Port | Value |
| --- | --- | --- |
| Input | `policy` | `"DM"` |
| Input | `tasks` | [L037](#literal-l037) |
| Expected | `allTasksComplete` | `true` |
| Expected | `analysisComplete` | `true` |
| Expected | `capacity` | `16` |
| Expected | `iterationLimit` | `16` |
| Expected | `results` | [L038](#literal-l038) |
| Expected | `status` | `"schedulable"` |
| Expected | `supported` | `true` |
| Expected | `taskCount` | `8` |


**9. Sixteen task records with deterministic ties**

| Direction | Port | Value |
| --- | --- | --- |
| Input | `policy` | `"DM"` |
| Input | `tasks` | [L039](#literal-l039) |
| Expected | `allTasksComplete` | `true` |
| Expected | `analysisComplete` | `true` |
| Expected | `capacity` | `16` |
| Expected | `iterationLimit` | `16` |
| Expected | `results` | [L040](#literal-l040) |
| Expected | `status` | `"schedulable"` |
| Expected | `supported` | `true` |
| Expected | `taskCount` | `16` |


**10. Empty collection is unsupported**

| Direction | Port | Value |
| --- | --- | --- |
| Input | `policy` | `"RM"` |
| Input | `tasks` | `collection<T.PeriodicTask>[]` |
| Expected | `allTasksComplete` | `false` |
| Expected | `analysisComplete` | `false` |
| Expected | `capacity` | `16` |
| Expected | `iterationLimit` | `16` |
| Expected | `results` | `collection<R.ResponseResult>[]` |
| Expected | `status` | `"unsupported"` |
| Expected | `supported` | `false` |
| Expected | `taskCount` | `0` |


**11. Duplicate identities are unsupported**

| Direction | Port | Value |
| --- | --- | --- |
| Input | `policy` | `"RM"` |
| Input | `tasks` | [L041](#literal-l041) |
| Expected | `allTasksComplete` | `false` |
| Expected | `analysisComplete` | `false` |
| Expected | `capacity` | `16` |
| Expected | `iterationLimit` | `16` |
| Expected | `results` | `collection<R.ResponseResult>[]` |
| Expected | `status` | `"unsupported"` |
| Expected | `supported` | `false` |
| Expected | `taskCount` | `2` |


**12. Invalid periods never reach analytical division**

| Direction | Port | Value |
| --- | --- | --- |
| Input | `policy` | `"RM"` |
| Input | `tasks` | [L042](#literal-l042) |
| Expected | `allTasksComplete` | `false` |
| Expected | `analysisComplete` | `false` |
| Expected | `capacity` | `16` |
| Expected | `iterationLimit` | `16` |
| Expected | `results` | `collection<R.ResponseResult>[]` |
| Expected | `status` | `"unsupported"` |
| Expected | `supported` | `false` |
| Expected | `taskCount` | `1` |


**Step 6 — Publish, export and stop this component lesson**

1. Click **File → Install bundle**. Expect **Exact bundle installed**.
2. Click **File → Export bundle**. Keep the downloaded JSON; optionally rename
   a saved copy to `C044-collection-response-time.bundle.json`.
3. Record `C044 → practice.sdl.analysis.collection-response-time @ 1.0.0` and the actual exported root
   digest in your learning log. Do not copy the reference digest.
4. When a later table says **Add My C044**, search for your published display
   name and add that component. Do not import its bundle over the parent draft.

**Stop:** the required nodes, ports and output bindings are present; validation
succeeds; all 12 supplied cases pass; and your personal
bundle has been exported. Start the next component only after saving this one.

<a id="component-c045"></a>

### C045 · Name the applied analytical theorem

Reference package: `sdl.scheduling.project.core-proof-reason` @ `1.0.0`

Records whether a conclusion follows from an exact/sufficient response bound, positive stronger-deadline DM envelope plus EDF optimality, implicit EDF utilization, zero work, overload or impossible own demand.

Reference profile: `collections`. Exact Data contracts used: `P`, `A`.


**Step 1 — Open a blank calculation and name it**

1. In the full Calculation editor, click **File → New definition**. Keep an
   export of the previous component before replacing its draft.
2. Click **Contract → Definition identity & description**. Enter these values:

| Field | Enter |
| --- | --- |
| Namespaced ID | `practice.sdl.scheduling.project.core-proof-reason` |
| Exact version | `1.0.0` |
| Display name | `My C045 · Name the applied analytical theorem` |
| Author | Your own name |
| License | `MIT` |
| Design level | Component |
| Description | Explain the purpose stated immediately above in your own words |

**Expected:** the editor title identifies your personal component. The reference
package identity above is only a lookup key, not the ID to publish over.

**Step 2 — Enable its types and add its ports**

1. Click **File** and scroll inside the command panel to **Structured data &
   contracts**. Expand it. Click **Enable structured data** if it is shown.
2. In **Installed data contract**, select and **Embed data contract** for: **P** = `sdl.scheduling.project @ 1.0.0`; **A** = `sdl.scheduling.project.preparation @ 1.0.0`.
3. Confirm those contract names appear below the picker.

Click **Structure → Typed interface**. For **each row** below, click the named
**Add input** or **Add output** button, set **Port name**, then select the exact
**Port type**. Use the alias table above to identify each exact record contract.

| Click | Set Port name | Select Port type |
| --- | --- | --- |
| **Public inputs → Add input** | `sameOffset` | `boolean` |
| **Public inputs → Add input** | `zero` | `boolean` |
| **Public inputs → Add input** | `edfProof` | `boolean` |
| **Public inputs → Add input** | `edf` | `boolean` |
| **Public inputs → Add input** | `rtaPositive` | `boolean` |
| **Public inputs → Add input** | `rtaNegative` | `boolean` |
| **Public inputs → Add input** | `overload` | `boolean` |
| **Public inputs → Add input** | `impossible` | `boolean` |
| **Public outputs → Add output** | `reason` | `string` |

**Expected:** the interface lists **8 inputs** and **1 outputs** with the names
above. Fix missing/unresolved types before placing nodes.

**Step 3 — Place and configure every node**

1. Click **Behavior → Composition**. If needed, click **Show library** and
   **Show inspector**.
2. In **Execution limits**, select **Execution profile → Collection processing**.
3. Work down the next table in order. Search for the stated palette item and
   click its **Add** button. Select the newly placed node.
4. Set **Local node ID** to the first column exactly; click outside the field
   to apply it. Then follow that row's field/type/mode action and every input
   source instruction. X/Y coordinates are optional layout values.
5. For a Record field, bind its record input before choosing **Field to
   extract**. For Make record, choose **Constructed record type** before
   entering its field bindings.



| Set Local node ID | Click / configure | Set these input sources | Optional X, Y |
| --- | --- | --- | --- |
| `responseReason` | Search **Select** → **Add** | **condition source** → **Input · sameOffset**<br>**falseValue source** → **Typed literal**; string `response_time_envelope`<br>**trueValue source** → **Typed literal**; string `response_time_synchronous` | `0, 0` |
| `edfResponseReason` | Search **Select** → **Add** | **condition source** → **Input · edf**<br>**falseValue source** → **responseReason.result**<br>**trueValue source** → **Typed literal**; string `tighter_deadline_dm_envelope_edf_optimality` | `340, 0` |
| `positiveResponse` | Search **Select** → **Add** | **condition source** → **Input · rtaPositive**<br>**falseValue source** → **Typed literal**; string `simulation_required`<br>**trueValue source** → **edfResponseReason.result** | `680, 0` |
| `edf` | Search **Select** → **Add** | **condition source** → **Input · edfProof**<br>**falseValue source** → **positiveResponse.result**<br>**trueValue source** → **Typed literal**; string `edf_implicit_utilization` | `1020, 0` |
| `zero` | Search **Select** → **Add** | **condition source** → **Input · zero**<br>**falseValue source** → **edf.result**<br>**trueValue source** → **Typed literal**; string `zero_work` | `0, 200` |
| `negativeResponse` | Search **Select** → **Add** | **condition source** → **Input · rtaNegative**<br>**falseValue source** → **zero.result**<br>**trueValue source** → **Typed literal**; string `response_time_synchronous` | `340, 200` |
| `overload` | Search **Select** → **Add** | **condition source** → **Input · overload**<br>**falseValue source** → **negativeResponse.result**<br>**trueValue source** → **Typed literal**; string `utilization_overload` | `680, 200` |
| `impossible` | Search **Select** → **Add** | **condition source** → **Input · impossible**<br>**falseValue source** → **overload.result**<br>**trueValue source** → **Typed literal**; string `own_wcet_exceeds_deadline` | `1020, 200` |

**Expected:** all **8 nodes** exist and every row's input controls have a
source. A red Unbound or Unresolved control still needs correction.

**Step 4 — Bind the public outputs and validate**

In the right inspector, scroll to **Public output bindings**. Set each named
output's source as follows:



| Public output control | Choose its source |
| --- | --- |
| **Output reason source** | **impossible.result** |

Click **Validate composition**. Expect a notice beginning **Valid typed
composition**, with no validation issue list. This checks the graph's structure
and exact types; it does not by itself prove the mathematical result.



**Step 5 — Record the test status honestly**

This reference helper has **no supplied standalone definition case**. Do not
copy an observed output into Expected and call it independent verification.
You may enter a paper-derived helper example from the learning guide. Otherwise
record **structure validated; behavior awaiting parent tests**, then assemble
and test its calling public root ([C057](#component-c057)).

A zero-case test report is **Unverified**. Publishing this helper for parent
assembly does not change that status.


**Step 6 — Publish, export and stop this component lesson**

1. Click **File → Install bundle**. Expect **Exact bundle installed**.
2. Click **File → Export bundle**. Keep the downloaded JSON; optionally rename
   a saved copy to `C045-core-proof-reason.bundle.json`.
3. Record `C045 → practice.sdl.scheduling.project.core-proof-reason @ 1.0.0` and the actual exported root
   digest in your learning log. Do not copy the reference digest.
4. When a later table says **Add My C045**, search for your published display
   name and add that component. Do not import its bundle over the parent draft.

**Stop:** the required nodes, ports and output bindings are present; validation
succeeds; the helper is marked awaiting independent/parent tests; and your personal
bundle has been exported. Start the next component only after saving this one.

<a id="component-c046"></a>

### C046 · Classify a complete core proof

Reference package: `sdl.scheduling.project.core-proof-verdict` @ `1.0.0`

A negative exact proof, positive certificate, unsupported theorem scope and incomplete preparation remain distinct.

Reference profile: `collections`. Exact Data contracts used: `P`, `A`.


**Step 1 — Open a blank calculation and name it**

1. In the full Calculation editor, click **File → New definition**. Keep an
   export of the previous component before replacing its draft.
2. Click **Contract → Definition identity & description**. Enter these values:

| Field | Enter |
| --- | --- |
| Namespaced ID | `practice.sdl.scheduling.project.core-proof-verdict` |
| Exact version | `1.0.0` |
| Display name | `My C046 · Classify a complete core proof` |
| Author | Your own name |
| License | `MIT` |
| Design level | Component |
| Description | Explain the purpose stated immediately above in your own words |

**Expected:** the editor title identifies your personal component. The reference
package identity above is only a lookup key, not the ID to publish over.

**Step 2 — Enable its types and add its ports**

1. Click **File** and scroll inside the command panel to **Structured data &
   contracts**. Expand it. Click **Enable structured data** if it is shown.
2. In **Installed data contract**, select and **Embed data contract** for: **P** = `sdl.scheduling.project @ 1.0.0`; **A** = `sdl.scheduling.project.preparation @ 1.0.0`.
3. Confirm those contract names appear below the picker.

Click **Structure → Typed interface**. For **each row** below, click the named
**Add input** or **Add output** button, set **Port name**, then select the exact
**Port type**. Use the alias table above to identify each exact record contract.

| Click | Set Port name | Select Port type |
| --- | --- | --- |
| **Public inputs → Add input** | `positive` | `boolean` |
| **Public inputs → Add input** | `negative` | `boolean` |
| **Public inputs → Add input** | `edf` | `boolean` |
| **Public inputs → Add input** | `constrained` | `boolean` |
| **Public inputs → Add input** | `sameOffset` | `boolean` |
| **Public inputs → Add input** | `ready` | `boolean` |
| **Public inputs → Add input** | `certificateReason` | `string` |
| **Public outputs → Add output** | `status` | `string` |
| **Public outputs → Add output** | `complete` | `boolean` |
| **Public outputs → Add output** | `reason` | `string` |

**Expected:** the interface lists **7 inputs** and **3 outputs** with the names
above. Fix missing/unresolved types before placing nodes.

**Step 3 — Place and configure every node**

1. Click **Behavior → Composition**. If needed, click **Show library** and
   **Show inspector**.
2. In **Execution limits**, select **Execution profile → Collection processing**.
3. Work down the next table in order. Search for the stated palette item and
   click its **Add** button. Select the newly placed node.
4. Set **Local node ID** to the first column exactly; click outside the field
   to apply it. Then follow that row's field/type/mode action and every input
   source instruction. X/Y coordinates are optional layout values.
5. For a Record field, bind its record input before choosing **Field to
   extract**. For Make record, choose **Constructed record type** before
   entering its field bindings.



| Set Local node ID | Click / configure | Set these input sources | Optional X, Y |
| --- | --- | --- | --- |
| `async` | Search **Not** → **Add** | **value source** → **Input · sameOffset** | `0, 0` |
| `arbitrary` | Search **Not** → **Add** | **value source** → **Input · constrained** | `340, 0` |
| `ftp` | Search **Not** → **Add** | **value source** → **Input · edf** | `680, 0` |
| `unsupported0` | Search **And** → **Add** | **left source** → **async.result**<br>**right source** → **arbitrary.result** | `1020, 0` |
| `unsupported1` | Search **And** → **Add** | **left source** → **unsupported0.result**<br>**right source** → **ftp.result** | `0, 200` |
| `scope` | Search **Select** → **Add** | **condition source** → **unsupported1.result**<br>**falseValue source** → **Typed literal**; string `inconclusive`<br>**trueValue source** → **Typed literal**; string `unsupported` | `340, 200` |
| `positive` | Search **Select** → **Add** | **condition source** → **Input · positive**<br>**falseValue source** → **scope.result**<br>**trueValue source** → **Typed literal**; string `schedulable` | `680, 200` |
| `negative` | Search **Select** → **Add** | **condition source** → **Input · negative**<br>**falseValue source** → **positive.result**<br>**trueValue source** → **Typed literal**; string `unschedulable` | `1020, 200` |
| `status` | Search **Select** → **Add** | **condition source** → **Input · ready**<br>**falseValue source** → **Typed literal**; string `inconclusive`<br>**trueValue source** → **negative.result** | `0, 400` |
| `proved` | Search **Or** → **Add** | **left source** → **Input · positive**<br>**right source** → **Input · negative** | `340, 400` |
| `decided` | Search **Or** → **Add** | **left source** → **proved.result**<br>**right source** → **unsupported1.result** | `680, 400` |
| `complete` | Search **And** → **Add** | **left source** → **Input · ready**<br>**right source** → **decided.result** | `1020, 400` |
| `reasonScope` | Search **Select** → **Add** | **condition source** → **unsupported1.result**<br>**falseValue source** → **Typed literal**; string `simulation_required`<br>**trueValue source** → **Typed literal**; string `unsupported_async_arbitrary_ftp` | `0, 600` |
| `reasonPositive` | Search **Select** → **Add** | **condition source** → **Input · positive**<br>**falseValue source** → **reasonScope.result**<br>**trueValue source** → **Input · certificateReason** | `340, 600` |
| `reasonNegative` | Search **Select** → **Add** | **condition source** → **Input · negative**<br>**falseValue source** → **reasonPositive.result**<br>**trueValue source** → **Input · certificateReason** | `680, 600` |
| `reason` | Search **Select** → **Add** | **condition source** → **Input · ready**<br>**falseValue source** → **Typed literal**; string `invalid_or_incomplete_preparation`<br>**trueValue source** → **reasonNegative.result** | `1020, 600` |

**Expected:** all **16 nodes** exist and every row's input controls have a
source. A red Unbound or Unresolved control still needs correction.

**Step 4 — Bind the public outputs and validate**

In the right inspector, scroll to **Public output bindings**. Set each named
output's source as follows:



| Public output control | Choose its source |
| --- | --- |
| **Output complete source** | **complete.result** |
| **Output reason source** | **reason.result** |
| **Output status source** | **status.result** |

Click **Validate composition**. Expect a notice beginning **Valid typed
composition**, with no validation issue list. This checks the graph's structure
and exact types; it does not by itself prove the mathematical result.



**Step 5 — Record the test status honestly**

This reference helper has **no supplied standalone definition case**. Do not
copy an observed output into Expected and call it independent verification.
You may enter a paper-derived helper example from the learning guide. Otherwise
record **structure validated; behavior awaiting parent tests**, then assemble
and test its calling public root ([C057](#component-c057)).

A zero-case test report is **Unverified**. Publishing this helper for parent
assembly does not change that status.


**Step 6 — Publish, export and stop this component lesson**

1. Click **File → Install bundle**. Expect **Exact bundle installed**.
2. Click **File → Export bundle**. Keep the downloaded JSON; optionally rename
   a saved copy to `C046-core-proof-verdict.bundle.json`.
3. Record `C046 → practice.sdl.scheduling.project.core-proof-verdict @ 1.0.0` and the actual exported root
   digest in your learning log. Do not copy the reference digest.
4. When a later table says **Add My C046**, search for your published display
   name and add that component. Do not import its bundle over the parent draft.

**Stop:** the required nodes, ports and output bindings are present; validation
succeeds; the helper is marked awaiting independent/parent tests; and your personal
bundle has been exported. Start the next component only after saving this one.

<a id="component-c047"></a>

### C047 · Analytical project core decisions

Reference package: `sdl.scheduling.project.core-proofs` @ `1.0.0`

Uses exact universal negatives, zero-work certificates, implicit EDF utilization, and synchronous critical-instant RTA envelopes. EDF additionally accepts a positive DM proof for the tighter D=min(D,T),O=0 envelope by EDF optimality (course Theorem 52). Any failed or exhausted EDF envelope is unknown, never a negative proof.

Reference profile: `collections`. Exact Data contracts used: `P`, `A`.


**Step 1 — Open a blank calculation and name it**

1. In the full Calculation editor, click **File → New definition**. Keep an
   export of the previous component before replacing its draft.
2. Click **Contract → Definition identity & description**. Enter these values:

| Field | Enter |
| --- | --- |
| Namespaced ID | `practice.sdl.scheduling.project.core-proofs` |
| Exact version | `1.0.0` |
| Display name | `My C047 · Analytical project core decisions` |
| Author | Your own name |
| License | `MIT` |
| Design level | Component |
| Description | Explain the purpose stated immediately above in your own words |

**Expected:** the editor title identifies your personal component. The reference
package identity above is only a lookup key, not the ID to publish over.

**Step 2 — Enable its types and add its ports**

1. Click **File** and scroll inside the command panel to **Structured data &
   contracts**. Expand it. Click **Enable structured data** if it is shown.
2. In **Installed data contract**, select and **Embed data contract** for: **P** = `sdl.scheduling.project @ 1.0.0`; **A** = `sdl.scheduling.project.preparation @ 1.0.0`.
3. Confirm those contract names appear below the picker.

Click **Structure → Typed interface**. For **each row** below, click the named
**Add input** or **Add output** button, set **Port name**, then select the exact
**Port type**. **P.Task** means the Task record from P, not a collection;
**collection&lt;P.Task&gt;** means its record collection.

| Click | Set Port name | Select Port type |
| --- | --- | --- |
| **Public inputs → Add input** | `tasks` | `collection<P.Task>` |
| **Public inputs → Add input** | `audit` | `A.CoreAudit` |
| **Public inputs → Add input** | `algorithm` | `string` |
| **Public inputs → Add input** | `hyperperiod` | `integer` |
| **Public inputs → Add input** | `loadUnits` | `integer` |
| **Public inputs → Add input** | `ready` | `boolean` |
| **Public outputs → Add output** | `status` | `string` |
| **Public outputs → Add output** | `complete` | `boolean` |
| **Public outputs → Add output** | `reason` | `string` |

**Expected:** the interface lists **6 inputs** and **3 outputs** with the names
above. Fix missing/unresolved types before placing nodes.

**Step 3 — Place and configure every node**

1. Click **Behavior → Composition**. If needed, click **Show library** and
   **Show inspector**.
2. In **Execution limits**, select **Execution profile → Collection processing**.
3. Work down the next table in order. Search for the stated palette item and
   click its **Add** button. Select the newly placed node.
4. Set **Local node ID** to the first column exactly; click outside the field
   to apply it. Then follow that row's field/type/mode action and every input
   source instruction. X/Y coordinates are optional layout values.
5. For a Record field, bind its record input before choosing **Field to
   extract**. For Make record, choose **Constructed record type** before
   entering its field bindings.



| Set Local node ID | Click / configure | Set these input sources | Optional X, Y |
| --- | --- | --- | --- |
| `edf` | Search **Equal** → **Add** | **left source** → **Input · algorithm**<br>**right source** → **Typed literal**; string `EDF` | `0, 0` |
| `convert` | Search **My C035** → **Add**; use [your C035](#component-c035); **Execution mode → Fold collection**; **Maximum iterations → 16**; **Iteration evidence → Summary only** | **edf source** → **edf.result**<br>**value source** → **Typed literal**; exact **collection<T.PeriodicTask>**; leave **0 records**<br>**values source** → **Input · tasks** | `340, 0` |
| `proofPolicy` | Search **Select** → **Add** | **condition source** → **edf.result**<br>**falseValue source** → **Input · algorithm**<br>**trueValue source** → **Typed literal**; string `DM` | `680, 0` |
| `response` | Search **My C044** → **Add**; use [your C044](#component-c044); **Execution mode → Once** | **policy source** → **proofPolicy.result**<br>**tasks source** → **convert.result** | `1020, 0` |
| `totalWcet` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → totalWcet** | **value source** → **Input · audit** | `0, 200` |
| `implicit` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → implicit** | **value source** → **Input · audit** | `340, 200` |
| `constrained` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → constrained** | **value source** → **Input · audit** | `680, 200` |
| `sameOffset` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → sameOffset** | **value source** → **Input · audit** | `1020, 200` |
| `impossible` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → impossible** | **value source** → **Input · audit** | `0, 400` |
| `zero` | Search **Equal** → **Add** | **left source** → **totalWcet.result**<br>**right source** → **Typed literal**; integer `0` | `340, 400` |
| `overload` | Search **Less than** → **Add** | **left source** → **Input · hyperperiod**<br>**right source** → **Input · loadUnits** | `680, 400` |
| `negative` | Search **Or** → **Add** | **left source** → **overload.result**<br>**right source** → **impossible.result** | `1020, 400` |
| `edfProof` | Search **And** → **Add** | **left source** → **edf.result**<br>**right source** → **implicit.result** | `0, 600` |
| `positive` | Search **Or** → **Add** | **left source** → **zero.result**<br>**right source** → **edfProof.result** | `340, 600` |
| `rtaPositive` | Search **Equal** → **Add** | **left source** → **response.status**<br>**right source** → **Typed literal**; string `schedulable` | `680, 600` |
| `rtaNegative` | Search **Equal** → **Add** | **left source** → **response.status**<br>**right source** → **Typed literal**; string `unschedulable` | `1020, 600` |
| `exactNegative` | Search **And** → **Add** | **left source** → **rtaNegative.result**<br>**right source** → **sameOffset.result** | `0, 800` |
| `notEDF` | Search **Not** → **Add** | **value source** → **edf.result** | `340, 800` |
| `ftpNegativeOnly` | Search **And** → **Add** | **left source** → **exactNegative.result**<br>**right source** → **notEDF.result** | `680, 800` |
| `anyPositive` | Search **Or** → **Add** | **left source** → **positive.result**<br>**right source** → **rtaPositive.result** | `1020, 800` |
| `anyNegative` | Search **Or** → **Add** | **left source** → **negative.result**<br>**right source** → **ftpNegativeOnly.result** | `0, 1000` |
| `certificateReason` | Search **My C045** → **Add**; use [your C045](#component-c045); **Execution mode → Once** | **edf source** → **edf.result**<br>**edfProof source** → **edfProof.result**<br>**impossible source** → **impossible.result**<br>**overload source** → **overload.result**<br>**rtaNegative source** → **ftpNegativeOnly.result**<br>**rtaPositive source** → **rtaPositive.result**<br>**sameOffset source** → **sameOffset.result**<br>**zero source** → **zero.result** | `340, 1000` |
| `verdict` | Search **My C046** → **Add**; use [your C046](#component-c046); **Execution mode → Once** | **certificateReason source** → **certificateReason.reason**<br>**constrained source** → **constrained.result**<br>**edf source** → **edf.result**<br>**negative source** → **anyNegative.result**<br>**positive source** → **anyPositive.result**<br>**ready source** → **Input · ready**<br>**sameOffset source** → **sameOffset.result** | `680, 1000` |

**Expected:** all **23 nodes** exist and every row's input controls have a
source. A red Unbound or Unresolved control still needs correction.

**Step 4 — Bind the public outputs and validate**

In the right inspector, scroll to **Public output bindings**. Set each named
output's source as follows:



| Public output control | Choose its source |
| --- | --- |
| **Output complete source** | **verdict.complete** |
| **Output reason source** | **verdict.reason** |
| **Output status source** | **verdict.status** |

Click **Validate composition**. Expect a notice beginning **Valid typed
composition**, with no validation issue list. This checks the graph's structure
and exact types; it does not by itself prove the mathematical result.



**Step 5 — Record the test status honestly**

This reference helper has **no supplied standalone definition case**. Do not
copy an observed output into Expected and call it independent verification.
You may enter a paper-derived helper example from the learning guide. Otherwise
record **structure validated; behavior awaiting parent tests**, then assemble
and test its calling public root ([C057](#component-c057)).

A zero-case test report is **Unverified**. Publishing this helper for parent
assembly does not change that status.


**Step 6 — Publish, export and stop this component lesson**

1. Click **File → Install bundle**. Expect **Exact bundle installed**.
2. Click **File → Export bundle**. Keep the downloaded JSON; optionally rename
   a saved copy to `C047-core-proofs.bundle.json`.
3. Record `C047 → practice.sdl.scheduling.project.core-proofs @ 1.0.0` and the actual exported root
   digest in your learning log. Do not copy the reference digest.
4. When a later table says **Add My C047**, search for your published display
   name and add that component. Do not import its bundle over the parent draft.

**Stop:** the required nodes, ports and output bindings are present; validation
succeeds; the helper is marked awaiting independent/parent tests; and your personal
bundle has been exported. Start the next component only after saving this one.

<a id="component-c048"></a>

### C048 · Sum synchronous busy-period demand

Reference package: `sdl.scheduling.project.busy-demand-step` @ `1.0.0`

All tasks contribute ceil(B/T)*C under validated nonnegative timing bounds.

Reference profile: `collections`. Exact Data contracts used: `P`, `A`.


**Step 1 — Open a blank calculation and name it**

1. In the full Calculation editor, click **File → New definition**. Keep an
   export of the previous component before replacing its draft.
2. Click **Contract → Definition identity & description**. Enter these values:

| Field | Enter |
| --- | --- |
| Namespaced ID | `practice.sdl.scheduling.project.busy-demand-step` |
| Exact version | `1.0.0` |
| Display name | `My C048 · Sum synchronous busy-period demand` |
| Author | Your own name |
| License | `MIT` |
| Design level | Component |
| Description | Explain the purpose stated immediately above in your own words |

**Expected:** the editor title identifies your personal component. The reference
package identity above is only a lookup key, not the ID to publish over.

**Step 2 — Enable its types and add its ports**

1. Click **File** and scroll inside the command panel to **Structured data &
   contracts**. Expand it. Click **Enable structured data** if it is shown.
2. In **Installed data contract**, select and **Embed data contract** for: **P** = `sdl.scheduling.project @ 1.0.0`; **A** = `sdl.scheduling.project.preparation @ 1.0.0`.
3. Confirm those contract names appear below the picker.

Click **Structure → Typed interface**. For **each row** below, click the named
**Add input** or **Add output** button, set **Port name**, then select the exact
**Port type**. **P.Task** means the Task record from P, not a collection;
**collection&lt;P.Task&gt;** means its record collection.

| Click | Set Port name | Select Port type |
| --- | --- | --- |
| **Public inputs → Add input** | `value` | `integer` |
| **Public inputs → Add input** | `item` | `P.Task` |
| **Public inputs → Add input** | `time` | `integer` |
| **Public outputs → Add output** | `value` | `integer` |

**Expected:** the interface lists **3 inputs** and **1 outputs** with the names
above. Fix missing/unresolved types before placing nodes.

**Step 3 — Place and configure every node**

1. Click **Behavior → Composition**. If needed, click **Show library** and
   **Show inspector**.
2. In **Execution limits**, select **Execution profile → Collection processing**.
3. Work down the next table in order. Search for the stated palette item and
   click its **Add** button. Select the newly placed node.
4. Set **Local node ID** to the first column exactly; click outside the field
   to apply it. Then follow that row's field/type/mode action and every input
   source instruction. X/Y coordinates are optional layout values.
5. For a Record field, bind its record input before choosing **Field to
   extract**. For Make record, choose **Constructed record type** before
   entering its field bindings.



| Set Local node ID | Click / configure | Set these input sources | Optional X, Y |
| --- | --- | --- | --- |
| `c` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → wcet** | **value source** → **Input · item** | `0, 0` |
| `t` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → period** | **value source** → **Input · item** | `340, 0` |
| `jobs` | Search **Ceiling divide** → **Add** | **left source** → **Input · time**<br>**right source** → **t.result** | `680, 0` |
| `demand` | Search **Multiply** → **Add** | **left source** → **jobs.result**<br>**right source** → **c.result** | `1020, 0` |
| `next` | Search **Add** → **Add** | **left source** → **Input · value**<br>**right source** → **demand.result** | `0, 200` |

**Expected:** all **5 nodes** exist and every row's input controls have a
source. A red Unbound or Unresolved control still needs correction.

**Step 4 — Bind the public outputs and validate**

In the right inspector, scroll to **Public output bindings**. Set each named
output's source as follows:



| Public output control | Choose its source |
| --- | --- |
| **Output value source** | **next.result** |

Click **Validate composition**. Expect a notice beginning **Valid typed
composition**, with no validation issue list. This checks the graph's structure
and exact types; it does not by itself prove the mathematical result.



**Step 5 — Record the test status honestly**

This reference helper has **no supplied standalone definition case**. Do not
copy an observed output into Expected and call it independent verification.
You may enter a paper-derived helper example from the learning guide. Otherwise
record **structure validated; behavior awaiting parent tests**, then assemble
and test its calling public root ([C057](#component-c057)).

A zero-case test report is **Unverified**. Publishing this helper for parent
assembly does not change that status.


**Step 6 — Publish, export and stop this component lesson**

1. Click **File → Install bundle**. Expect **Exact bundle installed**.
2. Click **File → Export bundle**. Keep the downloaded JSON; optionally rename
   a saved copy to `C048-busy-demand-step.bundle.json`.
3. Record `C048 → practice.sdl.scheduling.project.busy-demand-step @ 1.0.0` and the actual exported root
   digest in your learning log. Do not copy the reference digest.
4. When a later table says **Add My C048**, search for your published display
   name and add that component. Do not import its bundle over the parent draft.

**Stop:** the required nodes, ports and output bindings are present; validation
succeeds; the helper is marked awaiting independent/parent tests; and your personal
bundle has been exported. Start the next component only after saving this one.

<a id="component-c049"></a>

### C049 · First busy-period recurrence

Reference package: `sdl.scheduling.project.busy-period-step` @ `1.0.0`

The smallest fixed point is a justified synchronous feasibility endpoint; exhaustion remains incomplete.

Reference profile: `collections`. Exact Data contracts used: `P`, `A`.


**Step 1 — Open a blank calculation and name it**

1. In the full Calculation editor, click **File → New definition**. Keep an
   export of the previous component before replacing its draft.
2. Click **Contract → Definition identity & description**. Enter these values:

| Field | Enter |
| --- | --- |
| Namespaced ID | `practice.sdl.scheduling.project.busy-period-step` |
| Exact version | `1.0.0` |
| Display name | `My C049 · First busy-period recurrence` |
| Author | Your own name |
| License | `MIT` |
| Design level | Component |
| Description | Explain the purpose stated immediately above in your own words |

**Expected:** the editor title identifies your personal component. The reference
package identity above is only a lookup key, not the ID to publish over.

**Step 2 — Enable its types and add its ports**

1. Click **File** and scroll inside the command panel to **Structured data &
   contracts**. Expand it. Click **Enable structured data** if it is shown.
2. In **Installed data contract**, select and **Embed data contract** for: **P** = `sdl.scheduling.project @ 1.0.0`; **A** = `sdl.scheduling.project.preparation @ 1.0.0`.
3. Confirm those contract names appear below the picker.

Click **Structure → Typed interface**. For **each row** below, click the named
**Add input** or **Add output** button, set **Port name**, then select the exact
**Port type**. **P.Task** means the Task record from P, not a collection;
**collection&lt;P.Task&gt;** means its record collection.

| Click | Set Port name | Select Port type |
| --- | --- | --- |
| **Public inputs → Add input** | `value` | `integer` |
| **Public inputs → Add input** | `tasks` | `collection<P.Task>` |
| **Public outputs → Add output** | `value` | `integer` |
| **Public outputs → Add output** | `done` | `boolean` |

**Expected:** the interface lists **2 inputs** and **2 outputs** with the names
above. Fix missing/unresolved types before placing nodes.

**Step 3 — Place and configure every node**

1. Click **Behavior → Composition**. If needed, click **Show library** and
   **Show inspector**.
2. In **Execution limits**, select **Execution profile → Collection processing**.
3. Work down the next table in order. Search for the stated palette item and
   click its **Add** button. Select the newly placed node.
4. Set **Local node ID** to the first column exactly; click outside the field
   to apply it. Then follow that row's field/type/mode action and every input
   source instruction. X/Y coordinates are optional layout values.
5. For a Record field, bind its record input before choosing **Field to
   extract**. For Make record, choose **Constructed record type** before
   entering its field bindings.



| Set Local node ID | Click / configure | Set these input sources | Optional X, Y |
| --- | --- | --- | --- |
| `demand` | Search **My C048** → **Add**; use [your C048](#component-c048); **Execution mode → Fold collection**; **Maximum iterations → 16**; **Iteration evidence → Summary only** | **time source** → **Input · value**<br>**value source** → **Typed literal**; integer `0`<br>**values source** → **Input · tasks** | `0, 0` |
| `done` | Search **Equal** → **Add** | **left source** → **demand.result**<br>**right source** → **Input · value** | `340, 0` |

**Expected:** all **2 nodes** exist and every row's input controls have a
source. A red Unbound or Unresolved control still needs correction.

**Step 4 — Bind the public outputs and validate**

In the right inspector, scroll to **Public output bindings**. Set each named
output's source as follows:



| Public output control | Choose its source |
| --- | --- |
| **Output done source** | **done.result** |
| **Output value source** | **demand.result** |

Click **Validate composition**. Expect a notice beginning **Valid typed
composition**, with no validation issue list. This checks the graph's structure
and exact types; it does not by itself prove the mathematical result.



**Step 5 — Record the test status honestly**

This reference helper has **no supplied standalone definition case**. Do not
copy an observed output into Expected and call it independent verification.
You may enter a paper-derived helper example from the learning guide. Otherwise
record **structure validated; behavior awaiting parent tests**, then assemble
and test its calling public root ([C057](#component-c057)).

A zero-case test report is **Unverified**. Publishing this helper for parent
assembly does not change that status.


**Step 6 — Publish, export and stop this component lesson**

1. Click **File → Install bundle**. Expect **Exact bundle installed**.
2. Click **File → Export bundle**. Keep the downloaded JSON; optionally rename
   a saved copy to `C049-busy-period-step.bundle.json`.
3. Record `C049 → practice.sdl.scheduling.project.busy-period-step @ 1.0.0` and the actual exported root
   digest in your learning log. Do not copy the reference digest.
4. When a later table says **Add My C049**, search for your published display
   name and add that component. Do not import its bundle over the parent draft.

**Stop:** the required nodes, ports and output bindings are present; validation
succeeds; the helper is marked awaiting independent/parent tests; and your personal
bundle has been exported. Start the next component only after saving this one.

<a id="component-c050"></a>

### C050 · Stable RM / DM priority comparator

Reference package: `sdl.scheduling.project.task-priority-before` @ `1.0.0`

Only original task row order breaks equal fixed priorities.

Reference profile: `collections`. Exact Data contracts used: `P`, `A`.


**Step 1 — Open a blank calculation and name it**

1. In the full Calculation editor, click **File → New definition**. Keep an
   export of the previous component before replacing its draft.
2. Click **Contract → Definition identity & description**. Enter these values:

| Field | Enter |
| --- | --- |
| Namespaced ID | `practice.sdl.scheduling.project.task-priority-before` |
| Exact version | `1.0.0` |
| Display name | `My C050 · Stable RM / DM priority comparator` |
| Author | Your own name |
| License | `MIT` |
| Design level | Component |
| Description | Explain the purpose stated immediately above in your own words |

**Expected:** the editor title identifies your personal component. The reference
package identity above is only a lookup key, not the ID to publish over.

**Step 2 — Enable its types and add its ports**

1. Click **File** and scroll inside the command panel to **Structured data &
   contracts**. Expand it. Click **Enable structured data** if it is shown.
2. In **Installed data contract**, select and **Embed data contract** for: **P** = `sdl.scheduling.project @ 1.0.0`; **A** = `sdl.scheduling.project.preparation @ 1.0.0`.
3. Confirm those contract names appear below the picker.

Click **Structure → Typed interface**. For **each row** below, click the named
**Add input** or **Add output** button, set **Port name**, then select the exact
**Port type**. **P.Task** means the Task record from P, not a collection;
**collection&lt;P.Task&gt;** means its record collection.

| Click | Set Port name | Select Port type |
| --- | --- | --- |
| **Public inputs → Add input** | `left` | `P.Task` |
| **Public inputs → Add input** | `right` | `P.Task` |
| **Public inputs → Add input** | `algorithm` | `string` |
| **Public outputs → Add output** | `before` | `boolean` |

**Expected:** the interface lists **3 inputs** and **1 outputs** with the names
above. Fix missing/unresolved types before placing nodes.

**Step 3 — Place and configure every node**

1. Click **Behavior → Composition**. If needed, click **Show library** and
   **Show inspector**.
2. In **Execution limits**, select **Execution profile → Collection processing**.
3. Work down the next table in order. Search for the stated palette item and
   click its **Add** button. Select the newly placed node.
4. Set **Local node ID** to the first column exactly; click outside the field
   to apply it. Then follow that row's field/type/mode action and every input
   source instruction. X/Y coordinates are optional layout values.
5. For a Record field, bind its record input before choosing **Field to
   extract**. For Make record, choose **Constructed record type** before
   entering its field bindings.



| Set Local node ID | Click / configure | Set these input sources | Optional X, Y |
| --- | --- | --- | --- |
| `lp` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → period** | **value source** → **Input · left** | `0, 0` |
| `ld` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → deadline** | **value source** → **Input · left** | `340, 0` |
| `lo` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → order** | **value source** → **Input · left** | `680, 0` |
| `rp` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → period** | **value source** → **Input · right** | `1020, 0` |
| `rd` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → deadline** | **value source** → **Input · right** | `0, 200` |
| `ro` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → order** | **value source** → **Input · right** | `340, 200` |
| `dm` | Search **Equal** → **Add** | **left source** → **Input · algorithm**<br>**right source** → **Typed literal**; string `DM` | `680, 200` |
| `leftPriority` | Search **Select** → **Add** | **condition source** → **dm.result**<br>**falseValue source** → **lp.result**<br>**trueValue source** → **ld.result** | `1020, 200` |
| `rightPriority` | Search **Select** → **Add** | **condition source** → **dm.result**<br>**falseValue source** → **rp.result**<br>**trueValue source** → **rd.result** | `0, 400` |
| `less` | Search **Less than** → **Add** | **left source** → **leftPriority.result**<br>**right source** → **rightPriority.result** | `340, 400` |
| `equal` | Search **Equal** → **Add** | **left source** → **leftPriority.result**<br>**right source** → **rightPriority.result** | `680, 400` |
| `earlier` | Search **Less than** → **Add** | **left source** → **lo.result**<br>**right source** → **ro.result** | `1020, 400` |
| `tie` | Search **And** → **Add** | **left source** → **equal.result**<br>**right source** → **earlier.result** | `0, 600` |
| `before` | Search **Or** → **Add** | **left source** → **less.result**<br>**right source** → **tie.result** | `340, 600` |

**Expected:** all **14 nodes** exist and every row's input controls have a
source. A red Unbound or Unresolved control still needs correction.

**Step 4 — Bind the public outputs and validate**

In the right inspector, scroll to **Public output bindings**. Set each named
output's source as follows:



| Public output control | Choose its source |
| --- | --- |
| **Output before source** | **before.result** |

Click **Validate composition**. Expect a notice beginning **Valid typed
composition**, with no validation issue list. This checks the graph's structure
and exact types; it does not by itself prove the mathematical result.



**Step 5 — Record the test status honestly**

This reference helper has **no supplied standalone definition case**. Do not
copy an observed output into Expected and call it independent verification.
You may enter a paper-derived helper example from the learning guide. Otherwise
record **structure validated; behavior awaiting parent tests**, then assemble
and test its calling public root ([C057](#component-c057)).

A zero-case test report is **Unverified**. Publishing this helper for parent
assembly does not change that status.


**Step 6 — Publish, export and stop this component lesson**

1. Click **File → Install bundle**. Expect **Exact bundle installed**.
2. Click **File → Export bundle**. Keep the downloaded JSON; optionally rename
   a saved copy to `C050-task-priority-before.bundle.json`.
3. Record `C050 → practice.sdl.scheduling.project.task-priority-before @ 1.0.0` and the actual exported root
   digest in your learning log. Do not copy the reference digest.
4. When a later table says **Add My C050**, search for your published display
   name and add that component. Do not import its bundle over the parent draft.

**Stop:** the required nodes, ports and output bindings are present; validation
succeeds; the helper is marked awaiting independent/parent tests; and your personal
bundle has been exported. Start the next component only after saving this one.

<a id="component-c051"></a>

### C051 · Count preceding fixed-priority tasks

Reference package: `sdl.scheduling.project.priority-count-step` @ `1.0.0`

A bounded rank count uses the actual selected RM or DM order.

Reference profile: `collections`. Exact Data contracts used: `P`, `A`.


**Step 1 — Open a blank calculation and name it**

1. In the full Calculation editor, click **File → New definition**. Keep an
   export of the previous component before replacing its draft.
2. Click **Contract → Definition identity & description**. Enter these values:

| Field | Enter |
| --- | --- |
| Namespaced ID | `practice.sdl.scheduling.project.priority-count-step` |
| Exact version | `1.0.0` |
| Display name | `My C051 · Count preceding fixed-priority tasks` |
| Author | Your own name |
| License | `MIT` |
| Design level | Component |
| Description | Explain the purpose stated immediately above in your own words |

**Expected:** the editor title identifies your personal component. The reference
package identity above is only a lookup key, not the ID to publish over.

**Step 2 — Enable its types and add its ports**

1. Click **File** and scroll inside the command panel to **Structured data &
   contracts**. Expand it. Click **Enable structured data** if it is shown.
2. In **Installed data contract**, select and **Embed data contract** for: **P** = `sdl.scheduling.project @ 1.0.0`; **A** = `sdl.scheduling.project.preparation @ 1.0.0`.
3. Confirm those contract names appear below the picker.

Click **Structure → Typed interface**. For **each row** below, click the named
**Add input** or **Add output** button, set **Port name**, then select the exact
**Port type**. **P.Task** means the Task record from P, not a collection;
**collection&lt;P.Task&gt;** means its record collection.

| Click | Set Port name | Select Port type |
| --- | --- | --- |
| **Public inputs → Add input** | `value` | `integer` |
| **Public inputs → Add input** | `item` | `P.Task` |
| **Public inputs → Add input** | `target` | `P.Task` |
| **Public inputs → Add input** | `algorithm` | `string` |
| **Public outputs → Add output** | `value` | `integer` |

**Expected:** the interface lists **4 inputs** and **1 outputs** with the names
above. Fix missing/unresolved types before placing nodes.

**Step 3 — Place and configure every node**

1. Click **Behavior → Composition**. If needed, click **Show library** and
   **Show inspector**.
2. In **Execution limits**, select **Execution profile → Collection processing**.
3. Work down the next table in order. Search for the stated palette item and
   click its **Add** button. Select the newly placed node.
4. Set **Local node ID** to the first column exactly; click outside the field
   to apply it. Then follow that row's field/type/mode action and every input
   source instruction. X/Y coordinates are optional layout values.
5. For a Record field, bind its record input before choosing **Field to
   extract**. For Make record, choose **Constructed record type** before
   entering its field bindings.



| Set Local node ID | Click / configure | Set these input sources | Optional X, Y |
| --- | --- | --- | --- |
| `compare` | Search **My C050** → **Add**; use [your C050](#component-c050); **Execution mode → Once** | **algorithm source** → **Input · algorithm**<br>**left source** → **Input · item**<br>**right source** → **Input · target** | `0, 0` |
| `delta` | Search **Select** → **Add** | **condition source** → **compare.before**<br>**falseValue source** → **Typed literal**; integer `0`<br>**trueValue source** → **Typed literal**; integer `1` | `340, 0` |
| `next` | Search **Add** → **Add** | **left source** → **Input · value**<br>**right source** → **delta.result** | `680, 0` |

**Expected:** all **3 nodes** exist and every row's input controls have a
source. A red Unbound or Unresolved control still needs correction.

**Step 4 — Bind the public outputs and validate**

In the right inspector, scroll to **Public output bindings**. Set each named
output's source as follows:



| Public output control | Choose its source |
| --- | --- |
| **Output value source** | **next.result** |

Click **Validate composition**. Expect a notice beginning **Valid typed
composition**, with no validation issue list. This checks the graph's structure
and exact types; it does not by itself prove the mathematical result.



**Step 5 — Record the test status honestly**

This reference helper has **no supplied standalone definition case**. Do not
copy an observed output into Expected and call it independent verification.
You may enter a paper-derived helper example from the learning guide. Otherwise
record **structure validated; behavior awaiting parent tests**, then assemble
and test its calling public root ([C057](#component-c057)).

A zero-case test report is **Unverified**. Publishing this helper for parent
assembly does not change that status.


**Step 6 — Publish, export and stop this component lesson**

1. Click **File → Install bundle**. Expect **Exact bundle installed**.
2. Click **File → Export bundle**. Keep the downloaded JSON; optionally rename
   a saved copy to `C051-priority-count-step.bundle.json`.
3. Record `C051 → practice.sdl.scheduling.project.priority-count-step @ 1.0.0` and the actual exported root
   digest in your learning log. Do not copy the reference digest.
4. When a later table says **Add My C051**, search for your published display
   name and add that component. Do not import its bundle over the parent draft.

**Stop:** the required nodes, ports and output bindings are present; validation
succeeds; the helper is marked awaiting independent/parent tests; and your personal
bundle has been exported. Start the next component only after saving this one.

<a id="component-c052"></a>

### C052 · Rank tasks for asynchronous FTP bound

Reference package: `sdl.scheduling.project.priority-rank-step` @ `1.0.0`

The interval recurrence must use RM/DM priority order, not utilization placement order.

Reference profile: `collections`. Exact Data contracts used: `P`, `A`.


**Step 1 — Open a blank calculation and name it**

1. In the full Calculation editor, click **File → New definition**. Keep an
   export of the previous component before replacing its draft.
2. Click **Contract → Definition identity & description**. Enter these values:

| Field | Enter |
| --- | --- |
| Namespaced ID | `practice.sdl.scheduling.project.priority-rank-step` |
| Exact version | `1.0.0` |
| Display name | `My C052 · Rank tasks for asynchronous FTP bound` |
| Author | Your own name |
| License | `MIT` |
| Design level | Component |
| Description | Explain the purpose stated immediately above in your own words |

**Expected:** the editor title identifies your personal component. The reference
package identity above is only a lookup key, not the ID to publish over.

**Step 2 — Enable its types and add its ports**

1. Click **File** and scroll inside the command panel to **Structured data &
   contracts**. Expand it. Click **Enable structured data** if it is shown.
2. In **Installed data contract**, select and **Embed data contract** for: **P** = `sdl.scheduling.project @ 1.0.0`; **A** = `sdl.scheduling.project.preparation @ 1.0.0`.
3. Confirm those contract names appear below the picker.

Click **Structure → Typed interface**. For **each row** below, click the named
**Add input** or **Add output** button, set **Port name**, then select the exact
**Port type**. **P.Task** means the Task record from P, not a collection;
**collection&lt;P.Task&gt;** means its record collection.

| Click | Set Port name | Select Port type |
| --- | --- | --- |
| **Public inputs → Add input** | `value` | `collection<P.Task>` |
| **Public inputs → Add input** | `item` | `P.Task` |
| **Public inputs → Add input** | `tasks` | `collection<P.Task>` |
| **Public inputs → Add input** | `algorithm` | `string` |
| **Public outputs → Add output** | `value` | `collection<P.Task>` |

**Expected:** the interface lists **4 inputs** and **1 outputs** with the names
above. Fix missing/unresolved types before placing nodes.

**Step 3 — Place and configure every node**

1. Click **Behavior → Composition**. If needed, click **Show library** and
   **Show inspector**.
2. In **Execution limits**, select **Execution profile → Collection processing**.
3. Work down the next table in order. Search for the stated palette item and
   click its **Add** button. Select the newly placed node.
4. Set **Local node ID** to the first column exactly; click outside the field
   to apply it. Then follow that row's field/type/mode action and every input
   source instruction. X/Y coordinates are optional layout values.
5. For a Record field, bind its record input before choosing **Field to
   extract**. For Make record, choose **Constructed record type** before
   entering its field bindings.



| Set Local node ID | Click / configure | Set these input sources | Optional X, Y |
| --- | --- | --- | --- |
| `count` | Search **My C051** → **Add**; use [your C051](#component-c051); **Execution mode → Fold collection**; **Maximum iterations → 16**; **Iteration evidence → Summary only** | **algorithm source** → **Input · algorithm**<br>**target source** → **Input · item**<br>**value source** → **Typed literal**; integer `0`<br>**values source** → **Input · tasks** | `0, 0` |
| `rank` | Search **Add** → **Add** | **left source** → **count.result**<br>**right source** → **Typed literal**; integer `1` | `340, 0` |
| `taskId` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → taskId** | **value source** → **Input · item** | `680, 0` |
| `order` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → order** | **value source** → **Input · item** | `1020, 0` |
| `offset` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → offset** | **value source** → **Input · item** | `0, 200` |
| `wcet` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → wcet** | **value source** → **Input · item** | `340, 200` |
| `deadline` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → deadline** | **value source** → **Input · item** | `680, 200` |
| `period` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → period** | **value source** → **Input · item** | `1020, 200` |
| `coreId` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → coreId** | **value source** → **Input · item** | `0, 400` |
| `ranked` | Search **Make record** → **Add**; **Constructed record type → P.Task** first, then fill its fields | **coreId source** → **coreId.result**<br>**deadline source** → **deadline.result**<br>**offset source** → **offset.result**<br>**order source** → **order.result**<br>**period source** → **period.result**<br>**rank source** → **rank.result**<br>**taskId source** → **taskId.result**<br>**wcet source** → **wcet.result** | `340, 400` |
| `append` | Search **Append record** → **Add** | **value source** → **ranked.result**<br>**values source** → **Input · value** | `680, 400` |

**Expected:** all **11 nodes** exist and every row's input controls have a
source. A red Unbound or Unresolved control still needs correction.

**Step 4 — Bind the public outputs and validate**

In the right inspector, scroll to **Public output bindings**. Set each named
output's source as follows:



| Public output control | Choose its source |
| --- | --- |
| **Output value source** | **append.result** |

Click **Validate composition**. Expect a notice beginning **Valid typed
composition**, with no validation issue list. This checks the graph's structure
and exact types; it does not by itself prove the mathematical result.



**Step 5 — Record the test status honestly**

This reference helper has **no supplied standalone definition case**. Do not
copy an observed output into Expected and call it independent verification.
You may enter a paper-derived helper example from the learning guide. Otherwise
record **structure validated; behavior awaiting parent tests**, then assemble
and test its calling public root ([C057](#component-c057)).

A zero-case test report is **Unverified**. Publishing this helper for parent
assembly does not change that status.


**Step 6 — Publish, export and stop this component lesson**

1. Click **File → Install bundle**. Expect **Exact bundle installed**.
2. Click **File → Export bundle**. Keep the downloaded JSON; optionally rename
   a saved copy to `C052-priority-rank-step.bundle.json`.
3. Record `C052 → practice.sdl.scheduling.project.priority-rank-step @ 1.0.0` and the actual exported root
   digest in your learning log. Do not copy the reference digest.
4. When a later table says **Add My C052**, search for your published display
   name and add that component. Do not import its bundle over the parent draft.

**Stop:** the required nodes, ports and output bindings are present; validation
succeeds; the helper is marked awaiting independent/parent tests; and your personal
bundle has been exported. Start the next component only after saving this one.

<a id="component-c053"></a>

### C053 · Asynchronous FTP priority-prefix recurrence

Reference package: `sdl.scheduling.project.asynchronous-s-step` @ `1.0.0`

Processes rank order with S_i=O_i+ceil(max(S_previous-O_i,0)/T_i)*T_i. Accumulator a is processed rank; b is S.

Reference profile: `collections`. Exact Data contracts used: `P`, `A`.


**Step 1 — Open a blank calculation and name it**

1. In the full Calculation editor, click **File → New definition**. Keep an
   export of the previous component before replacing its draft.
2. Click **Contract → Definition identity & description**. Enter these values:

| Field | Enter |
| --- | --- |
| Namespaced ID | `practice.sdl.scheduling.project.asynchronous-s-step` |
| Exact version | `1.0.0` |
| Display name | `My C053 · Asynchronous FTP priority-prefix recurrence` |
| Author | Your own name |
| License | `MIT` |
| Design level | Component |
| Description | Explain the purpose stated immediately above in your own words |

**Expected:** the editor title identifies your personal component. The reference
package identity above is only a lookup key, not the ID to publish over.

**Step 2 — Enable its types and add its ports**

1. Click **File** and scroll inside the command panel to **Structured data &
   contracts**. Expand it. Click **Enable structured data** if it is shown.
2. In **Installed data contract**, select and **Embed data contract** for: **P** = `sdl.scheduling.project @ 1.0.0`; **A** = `sdl.scheduling.project.preparation @ 1.0.0`.
3. Confirm those contract names appear below the picker.

Click **Structure → Typed interface**. For **each row** below, click the named
**Add input** or **Add output** button, set **Port name**, then select the exact
**Port type**. **P.Task** means the Task record from P, not a collection;
**collection&lt;P.Task&gt;** means its record collection.

| Click | Set Port name | Select Port type |
| --- | --- | --- |
| **Public inputs → Add input** | `value` | `A.GcdPair` |
| **Public inputs → Add input** | `tasks` | `collection<P.Task>` |
| **Public outputs → Add output** | `value` | `A.GcdPair` |
| **Public outputs → Add output** | `done` | `boolean` |

**Expected:** the interface lists **2 inputs** and **2 outputs** with the names
above. Fix missing/unresolved types before placing nodes.

**Step 3 — Place and configure every node**

1. Click **Behavior → Composition**. If needed, click **Show library** and
   **Show inspector**.
2. In **Execution limits**, select **Execution profile → Collection processing**.
3. Work down the next table in order. Search for the stated palette item and
   click its **Add** button. Select the newly placed node.
4. Set **Local node ID** to the first column exactly; click outside the field
   to apply it. Then follow that row's field/type/mode action and every input
   source instruction. X/Y coordinates are optional layout values.
5. For a Record field, bind its record input before choosing **Field to
   extract**. For Make record, choose **Constructed record type** before
   entering its field bindings.



| Set Local node ID | Click / configure | Set these input sources | Optional X, Y |
| --- | --- | --- | --- |
| `processed` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → a** | **value source** → **Input · value** | `0, 0` |
| `previous` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → b** | **value source** → **Input · value** | `340, 0` |
| `rank` | Search **Add** → **Add** | **left source** → **processed.result**<br>**right source** → **Typed literal**; integer `1` | `680, 0` |
| `find` | Search **My C016** → **Add**; use [your C016](#component-c016); **Execution mode → Fold collection**; **Maximum iterations → 16**; **Iteration evidence → Summary only** | **target source** → **rank.result**<br>**value source** → **Typed literal**; enter [L010](#literal-l010) using the literal-entry instructions above<br>**values source** → **Input · tasks** | `1020, 0` |
| `o` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → offset** | **value source** → **find.result** | `0, 200` |
| `t` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → period** | **value source** → **find.result** | `340, 200` |
| `positive` | Search **Less than** → **Add** | **left source** → **Typed literal**; integer `0`<br>**right source** → **t.result** | `680, 200` |
| `safeT` | Search **Select** → **Add** | **condition source** → **positive.result**<br>**falseValue source** → **Typed literal**; integer `1`<br>**trueValue source** → **t.result** | `1020, 200` |
| `delta` | Search **Subtract** → **Add** | **left source** → **previous.result**<br>**right source** → **o.result** | `0, 400` |
| `negative` | Search **Less than** → **Add** | **left source** → **delta.result**<br>**right source** → **Typed literal**; integer `0` | `340, 400` |
| `nonnegative` | Search **Select** → **Add** | **condition source** → **negative.result**<br>**falseValue source** → **delta.result**<br>**trueValue source** → **Typed literal**; integer `0` | `680, 400` |
| `q` | Search **Ceiling divide** → **Add** | **left source** → **nonnegative.result**<br>**right source** → **safeT.result** | `1020, 400` |
| `periods` | Search **Multiply** → **Add** | **left source** → **q.result**<br>**right source** → **safeT.result** | `0, 600` |
| `s` | Search **Add** → **Add** | **left source** → **o.result**<br>**right source** → **periods.result** | `340, 600` |
| `next` | Search **Make record** → **Add**; **Constructed record type → A.GcdPair** first, then fill its fields | **a source** → **rank.result**<br>**b source** → **s.result** | `680, 600` |
| `count` | Search **Collection count** → **Add** | **values source** → **Input · tasks** | `1020, 600` |
| `done` | Search **Less or equal** → **Add** | **left source** → **count.result**<br>**right source** → **rank.result** | `0, 800` |

**Expected:** all **17 nodes** exist and every row's input controls have a
source. A red Unbound or Unresolved control still needs correction.

**Step 4 — Bind the public outputs and validate**

In the right inspector, scroll to **Public output bindings**. Set each named
output's source as follows:



| Public output control | Choose its source |
| --- | --- |
| **Output done source** | **done.result** |
| **Output value source** | **next.result** |

Click **Validate composition**. Expect a notice beginning **Valid typed
composition**, with no validation issue list. This checks the graph's structure
and exact types; it does not by itself prove the mathematical result.



**Step 5 — Record the test status honestly**

This reference helper has **no supplied standalone definition case**. Do not
copy an observed output into Expected and call it independent verification.
You may enter a paper-derived helper example from the learning guide. Otherwise
record **structure validated; behavior awaiting parent tests**, then assemble
and test its calling public root ([C057](#component-c057)).

A zero-case test report is **Unverified**. Publishing this helper for parent
assembly does not change that status.


**Step 6 — Publish, export and stop this component lesson**

1. Click **File → Install bundle**. Expect **Exact bundle installed**.
2. Click **File → Export bundle**. Keep the downloaded JSON; optionally rename
   a saved copy to `C053-asynchronous-s-step.bundle.json`.
3. Record `C053 → practice.sdl.scheduling.project.asynchronous-s-step @ 1.0.0` and the actual exported root
   digest in your learning log. Do not copy the reference digest.
4. When a later table says **Add My C053**, search for your published display
   name and add that component. Do not import its bundle over the parent draft.

**Stop:** the required nodes, ports and output bindings are present; validation
succeeds; the helper is marked awaiting independent/parent tests; and your personal
bundle has been exported. Start the next component only after saving this one.

<a id="component-c054"></a>

### C054 · Compute justified feasibility candidates

Reference package: `sdl.scheduling.project.interval-candidates` @ `1.0.0`

Computes first busy period and both asynchronous constrained FTP bounds. The global hyperperiod remains the exact utilization denominator; only the local core hyperperiod controls periodic endpoints. U>1 cannot drive an unbounded busy recurrence.

Reference profile: `collections`. Exact Data contracts used: `P`, `A`.


**Step 1 — Open a blank calculation and name it**

1. In the full Calculation editor, click **File → New definition**. Keep an
   export of the previous component before replacing its draft.
2. Click **Contract → Definition identity & description**. Enter these values:

| Field | Enter |
| --- | --- |
| Namespaced ID | `practice.sdl.scheduling.project.interval-candidates` |
| Exact version | `1.0.0` |
| Display name | `My C054 · Compute justified feasibility candidates` |
| Author | Your own name |
| License | `MIT` |
| Design level | Component |
| Description | Explain the purpose stated immediately above in your own words |

**Expected:** the editor title identifies your personal component. The reference
package identity above is only a lookup key, not the ID to publish over.

**Step 2 — Enable its types and add its ports**

1. Click **File** and scroll inside the command panel to **Structured data &
   contracts**. Expand it. Click **Enable structured data** if it is shown.
2. In **Installed data contract**, select and **Embed data contract** for: **P** = `sdl.scheduling.project @ 1.0.0`; **A** = `sdl.scheduling.project.preparation @ 1.0.0`.
3. Confirm those contract names appear below the picker.

Click **Structure → Typed interface**. For **each row** below, click the named
**Add input** or **Add output** button, set **Port name**, then select the exact
**Port type**. **P.Task** means the Task record from P, not a collection;
**collection&lt;P.Task&gt;** means its record collection.

| Click | Set Port name | Select Port type |
| --- | --- | --- |
| **Public inputs → Add input** | `tasks` | `collection<P.Task>` |
| **Public inputs → Add input** | `audit` | `A.CoreAudit` |
| **Public inputs → Add input** | `algorithm` | `string` |
| **Public inputs → Add input** | `hyperperiod` | `integer` |
| **Public inputs → Add input** | `intervalHyperperiod` | `integer` |
| **Public inputs → Add input** | `loadUnits` | `integer` |
| **Public outputs → Add output** | `busyEnd` | `integer` |
| **Public outputs → Add output** | `busyComplete` | `boolean` |
| **Public outputs → Add output** | `ftpAsyncEnd` | `integer` |
| **Public outputs → Add output** | `edfAsyncEnd` | `integer` |

**Expected:** the interface lists **6 inputs** and **4 outputs** with the names
above. Fix missing/unresolved types before placing nodes.

**Step 3 — Place and configure every node**

1. Click **Behavior → Composition**. If needed, click **Show library** and
   **Show inspector**.
2. In **Execution limits**, select **Execution profile → Collection processing**.
3. Work down the next table in order. Search for the stated palette item and
   click its **Add** button. Select the newly placed node.
4. Set **Local node ID** to the first column exactly; click outside the field
   to apply it. Then follow that row's field/type/mode action and every input
   source instruction. X/Y coordinates are optional layout values.
5. For a Record field, bind its record input before choosing **Field to
   extract**. For Make record, choose **Constructed record type** before
   entering its field bindings.



| Set Local node ID | Click / configure | Set these input sources | Optional X, Y |
| --- | --- | --- | --- |
| `total` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → totalWcet** | **value source** → **Input · audit** | `0, 0` |
| `fits` | Search **Less or equal** → **Add** | **left source** → **Input · loadUnits**<br>**right source** → **Input · hyperperiod** | `340, 0` |
| `safeTasks` | Search **Select** → **Add** | **condition source** → **fits.result**<br>**falseValue source** → **Typed literal**; exact **collection<P.Task>**; leave **0 records**<br>**trueValue source** → **Input · tasks** | `680, 0` |
| `busy` | Search **My C049** → **Add**; use [your C049](#component-c049); **Execution mode → Repeat until done**; **Maximum iterations → 32**; **Iteration evidence → Summary only** | **tasks source** → **safeTasks.result**<br>**value source** → **total.result** | `1020, 0` |
| `rank` | Search **My C052** → **Add**; use [your C052](#component-c052); **Execution mode → Fold collection**; **Maximum iterations → 16**; **Iteration evidence → Summary only** | **algorithm source** → **Input · algorithm**<br>**tasks source** → **Input · tasks**<br>**value source** → **Typed literal**; exact **collection<P.Task>**; leave **0 records**<br>**values source** → **Input · tasks** | `0, 200` |
| `s` | Search **My C053** → **Add**; use [your C053](#component-c053); **Execution mode → Repeat until done**; **Maximum iterations → 16**; **Iteration evidence → Summary only** | **tasks source** → **rank.result**<br>**value source** → **Typed literal**; enter [L043](#literal-l043) using the literal-entry instructions above | `340, 200` |
| `sn` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → b** | **value source** → **s.result** | `680, 200` |
| `ftpEnd` | Search **Add** → **Add** | **left source** → **sn.result**<br>**right source** → **Input · intervalHyperperiod** | `1020, 200` |
| `maxO` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → maxOffset** | **value source** → **Input · audit** | `0, 400` |
| `twice` | Search **Multiply** → **Add** | **left source** → **Typed literal**; integer `2`<br>**right source** → **Input · intervalHyperperiod** | `340, 400` |
| `generalEnd` | Search **Add** → **Add** | **left source** → **maxO.result**<br>**right source** → **twice.result** | `680, 400` |
| `smaller` | Search **Less than** → **Add** | **left source** → **ftpEnd.result**<br>**right source** → **generalEnd.result** | `1020, 400` |
| `smallestAsync` | Search **Select** → **Add** | **condition source** → **smaller.result**<br>**falseValue source** → **generalEnd.result**<br>**trueValue source** → **ftpEnd.result** | `0, 600` |

**Expected:** all **13 nodes** exist and every row's input controls have a
source. A red Unbound or Unresolved control still needs correction.

**Step 4 — Bind the public outputs and validate**

In the right inspector, scroll to **Public output bindings**. Set each named
output's source as follows:



| Public output control | Choose its source |
| --- | --- |
| **Output busyComplete source** | **busy.completed** |
| **Output busyEnd source** | **busy.result** |
| **Output edfAsyncEnd source** | **generalEnd.result** |
| **Output ftpAsyncEnd source** | **smallestAsync.result** |

Click **Validate composition**. Expect a notice beginning **Valid typed
composition**, with no validation issue list. This checks the graph's structure
and exact types; it does not by itself prove the mathematical result.



**Step 5 — Record the test status honestly**

This reference helper has **no supplied standalone definition case**. Do not
copy an observed output into Expected and call it independent verification.
You may enter a paper-derived helper example from the learning guide. Otherwise
record **structure validated; behavior awaiting parent tests**, then assemble
and test its calling public root ([C057](#component-c057)).

A zero-case test report is **Unverified**. Publishing this helper for parent
assembly does not change that status.


**Step 6 — Publish, export and stop this component lesson**

1. Click **File → Install bundle**. Expect **Exact bundle installed**.
2. Click **File → Export bundle**. Keep the downloaded JSON; optionally rename
   a saved copy to `C054-interval-candidates.bundle.json`.
3. Record `C054 → practice.sdl.scheduling.project.interval-candidates @ 1.0.0` and the actual exported root
   digest in your learning log. Do not copy the reference digest.
4. When a later table says **Add My C054**, search for your published display
   name and add that component. Do not import its bundle over the parent draft.

**Stop:** the required nodes, ports and output bindings are present; validation
succeeds; the helper is marked awaiting independent/parent tests; and your personal
bundle has been exported. Start the next component only after saving this one.

<a id="component-c055"></a>

### C055 · Choose the smallest completed applicable course bound

Reference package: `sdl.scheduling.project.interval-choice` @ `1.0.0`

Uses Dmax or first busy period for synchronous FTP, first busy period for synchronous EDF, and a scoped periodic bound for asynchronous work.

Reference profile: `collections`. Exact Data contracts used: `P`, `A`.


**Step 1 — Open a blank calculation and name it**

1. In the full Calculation editor, click **File → New definition**. Keep an
   export of the previous component before replacing its draft.
2. Click **Contract → Definition identity & description**. Enter these values:

| Field | Enter |
| --- | --- |
| Namespaced ID | `practice.sdl.scheduling.project.interval-choice` |
| Exact version | `1.0.0` |
| Display name | `My C055 · Choose the smallest completed applicable course bound` |
| Author | Your own name |
| License | `MIT` |
| Design level | Component |
| Description | Explain the purpose stated immediately above in your own words |

**Expected:** the editor title identifies your personal component. The reference
package identity above is only a lookup key, not the ID to publish over.

**Step 2 — Enable its types and add its ports**

1. Click **File** and scroll inside the command panel to **Structured data &
   contracts**. Expand it. Click **Enable structured data** if it is shown.
2. In **Installed data contract**, select and **Embed data contract** for: **P** = `sdl.scheduling.project @ 1.0.0`; **A** = `sdl.scheduling.project.preparation @ 1.0.0`.
3. Confirm those contract names appear below the picker.

Click **Structure → Typed interface**. For **each row** below, click the named
**Add input** or **Add output** button, set **Port name**, then select the exact
**Port type**. Use the alias table above to identify each exact record contract.

| Click | Set Port name | Select Port type |
| --- | --- | --- |
| **Public inputs → Add input** | `audit` | `A.CoreAudit` |
| **Public inputs → Add input** | `algorithm` | `string` |
| **Public inputs → Add input** | `busyEnd` | `integer` |
| **Public inputs → Add input** | `busyComplete` | `boolean` |
| **Public inputs → Add input** | `ftpAsyncEnd` | `integer` |
| **Public inputs → Add input** | `edfAsyncEnd` | `integer` |
| **Public outputs → Add output** | `start` | `integer` |
| **Public outputs → Add output** | `end` | `integer` |
| **Public outputs → Add output** | `complete` | `boolean` |
| **Public outputs → Add output** | `method` | `string` |

**Expected:** the interface lists **6 inputs** and **4 outputs** with the names
above. Fix missing/unresolved types before placing nodes.

**Step 3 — Place and configure every node**

1. Click **Behavior → Composition**. If needed, click **Show library** and
   **Show inspector**.
2. In **Execution limits**, select **Execution profile → Collection processing**.
3. Work down the next table in order. Search for the stated palette item and
   click its **Add** button. Select the newly placed node.
4. Set **Local node ID** to the first column exactly; click outside the field
   to apply it. Then follow that row's field/type/mode action and every input
   source instruction. X/Y coordinates are optional layout values.
5. For a Record field, bind its record input before choosing **Field to
   extract**. For Make record, choose **Constructed record type** before
   entering its field bindings.



| Set Local node ID | Click / configure | Set these input sources | Optional X, Y |
| --- | --- | --- | --- |
| `same` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → sameOffset** | **value source** → **Input · audit** | `0, 0` |
| `constrained` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → constrained** | **value source** → **Input · audit** | `340, 0` |
| `origin` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → firstOffset** | **value source** → **Input · audit** | `680, 0` |
| `maxD` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → maxDeadline** | **value source** → **Input · audit** | `1020, 0` |
| `edf` | Search **Equal** → **Add** | **left source** → **Input · algorithm**<br>**right source** → **Typed literal**; string `EDF` | `0, 200` |
| `ftp` | Search **Not** → **Add** | **value source** → **edf.result** | `340, 200` |
| `deadlineBound` | Search **And** → **Add** | **left source** → **ftp.result**<br>**right source** → **constrained.result** | `680, 200` |
| `smallerBusy` | Search **Less than** → **Add** | **left source** → **Input · busyEnd**<br>**right source** → **maxD.result** | `1020, 200` |
| `useBusy` | Search **And** → **Add** | **left source** → **Input · busyComplete**<br>**right source** → **smallerBusy.result** | `0, 400` |
| `constrainedEnd` | Search **Select** → **Add** | **condition source** → **useBusy.result**<br>**falseValue source** → **maxD.result**<br>**trueValue source** → **Input · busyEnd** | `340, 400` |
| `syncEnd` | Search **Select** → **Add** | **condition source** → **deadlineBound.result**<br>**falseValue source** → **Input · busyEnd**<br>**trueValue source** → **constrainedEnd.result** | `680, 400` |
| `absoluteSyncEnd` | Search **Add** → **Add** | **left source** → **origin.result**<br>**right source** → **syncEnd.result** | `1020, 400` |
| `asyncEnd` | Search **Select** → **Add** | **condition source** → **edf.result**<br>**falseValue source** → **Input · ftpAsyncEnd**<br>**trueValue source** → **Input · edfAsyncEnd** | `0, 600` |
| `end` | Search **Select** → **Add** | **condition source** → **same.result**<br>**falseValue source** → **asyncEnd.result**<br>**trueValue source** → **absoluteSyncEnd.result** | `340, 600` |
| `syncComplete` | Search **Or** → **Add** | **left source** → **deadlineBound.result**<br>**right source** → **Input · busyComplete** | `680, 600` |
| `complete` | Search **Select** → **Add** | **condition source** → **same.result**<br>**falseValue source** → **Typed literal**; Boolean **true**<br>**trueValue source** → **syncComplete.result** | `1020, 600` |
| `syncMethod` | Search **Select** → **Add** | **condition source** → **deadlineBound.result**<br>**falseValue source** → **Typed literal**; string `synchronous_busy_period`<br>**trueValue source** → **Typed literal**; string `ftp_synchronous_deadline` | `0, 800` |
| `usedBusy` | Search **And** → **Add** | **left source** → **deadlineBound.result**<br>**right source** → **useBusy.result** | `340, 800` |
| `smallerBusyMethod` | Search **Select** → **Add** | **condition source** → **usedBusy.result**<br>**falseValue source** → **syncMethod.result**<br>**trueValue source** → **Typed literal**; string `synchronous_busy_period` | `680, 800` |
| `asyncMethod` | Search **Select** → **Add** | **condition source** → **edf.result**<br>**falseValue source** → **Typed literal**; string `ftp_asynchronous_periodic`<br>**trueValue source** → **Typed literal**; string `edf_asynchronous_periodic` | `1020, 800` |
| `method` | Search **Select** → **Add** | **condition source** → **same.result**<br>**falseValue source** → **asyncMethod.result**<br>**trueValue source** → **smallerBusyMethod.result** | `0, 1000` |
| `start` | Search **Select** → **Add** | **condition source** → **same.result**<br>**falseValue source** → **Typed literal**; integer `0`<br>**trueValue source** → **origin.result** | `340, 1000` |

**Expected:** all **22 nodes** exist and every row's input controls have a
source. A red Unbound or Unresolved control still needs correction.

**Step 4 — Bind the public outputs and validate**

In the right inspector, scroll to **Public output bindings**. Set each named
output's source as follows:



| Public output control | Choose its source |
| --- | --- |
| **Output complete source** | **complete.result** |
| **Output end source** | **end.result** |
| **Output method source** | **method.result** |
| **Output start source** | **start.result** |

Click **Validate composition**. Expect a notice beginning **Valid typed
composition**, with no validation issue list. This checks the graph's structure
and exact types; it does not by itself prove the mathematical result.



**Step 5 — Record the test status honestly**

This reference helper has **no supplied standalone definition case**. Do not
copy an observed output into Expected and call it independent verification.
You may enter a paper-derived helper example from the learning guide. Otherwise
record **structure validated; behavior awaiting parent tests**, then assemble
and test its calling public root ([C057](#component-c057)).

A zero-case test report is **Unverified**. Publishing this helper for parent
assembly does not change that status.


**Step 6 — Publish, export and stop this component lesson**

1. Click **File → Install bundle**. Expect **Exact bundle installed**.
2. Click **File → Export bundle**. Keep the downloaded JSON; optionally rename
   a saved copy to `C055-interval-choice.bundle.json`.
3. Record `C055 → practice.sdl.scheduling.project.interval-choice @ 1.0.0` and the actual exported root
   digest in your learning log. Do not copy the reference digest.
4. When a later table says **Add My C055**, search for your published display
   name and add that component. Do not import its bundle over the parent draft.

**Stop:** the required nodes, ports and output bindings are present; validation
succeeds; the helper is marked awaiting independent/parent tests; and your personal
bundle has been exported. Start the next component only after saving this one.

<a id="component-c056"></a>

### C056 · Produce per-core proof and interval records

Reference package: `sdl.scheduling.project.core-result` @ `1.0.0`

A completed interval plan is distinct from an analytical certificate and from the later completed simulated proof.

Reference profile: `collections`. Exact Data contracts used: `P`, `A`.


**Step 1 — Open a blank calculation and name it**

1. In the full Calculation editor, click **File → New definition**. Keep an
   export of the previous component before replacing its draft.
2. Click **Contract → Definition identity & description**. Enter these values:

| Field | Enter |
| --- | --- |
| Namespaced ID | `practice.sdl.scheduling.project.core-result` |
| Exact version | `1.0.0` |
| Display name | `My C056 · Produce per-core proof and interval records` |
| Author | Your own name |
| License | `MIT` |
| Design level | Component |
| Description | Explain the purpose stated immediately above in your own words |

**Expected:** the editor title identifies your personal component. The reference
package identity above is only a lookup key, not the ID to publish over.

**Step 2 — Enable its types and add its ports**

1. Click **File** and scroll inside the command panel to **Structured data &
   contracts**. Expand it. Click **Enable structured data** if it is shown.
2. In **Installed data contract**, select and **Embed data contract** for: **P** = `sdl.scheduling.project @ 1.0.0`; **A** = `sdl.scheduling.project.preparation @ 1.0.0`.
3. Confirm those contract names appear below the picker.

Click **Structure → Typed interface**. For **each row** below, click the named
**Add input** or **Add output** button, set **Port name**, then select the exact
**Port type**. Use the alias table above to identify each exact record contract.

| Click | Set Port name | Select Port type |
| --- | --- | --- |
| **Public inputs → Add input** | `status` | `string` |
| **Public inputs → Add input** | `proofComplete` | `boolean` |
| **Public inputs → Add input** | `reason` | `string` |
| **Public inputs → Add input** | `ready` | `boolean` |
| **Public inputs → Add input** | `intervalComplete` | `boolean` |
| **Public inputs → Add input** | `start` | `integer` |
| **Public inputs → Add input** | `end` | `integer` |
| **Public inputs → Add input** | `origin` | `integer` |
| **Public inputs → Add input** | `method` | `string` |
| **Public inputs → Add input** | `coreId` | `integer` |
| **Public outputs → Add output** | `analysis` | `P.Analysis` |
| **Public outputs → Add output** | `interval` | `P.Interval` |
| **Public outputs → Add output** | `complete` | `boolean` |

**Expected:** the interface lists **10 inputs** and **3 outputs** with the names
above. Fix missing/unresolved types before placing nodes.

**Step 3 — Place and configure every node**

1. Click **Behavior → Composition**. If needed, click **Show library** and
   **Show inspector**.
2. In **Execution limits**, select **Execution profile → Collection processing**.
3. Work down the next table in order. Search for the stated palette item and
   click its **Add** button. Select the newly placed node.
4. Set **Local node ID** to the first column exactly; click outside the field
   to apply it. Then follow that row's field/type/mode action and every input
   source instruction. X/Y coordinates are optional layout values.
5. For a Record field, bind its record input before choosing **Field to
   extract**. For Make record, choose **Constructed record type** before
   entering its field bindings.



| Set Local node ID | Click / configure | Set these input sources | Optional X, Y |
| --- | --- | --- | --- |
| `unknown` | Search **Equal** → **Add** | **left source** → **Input · status**<br>**right source** → **Typed literal**; string `inconclusive` | `0, 0` |
| `unsupported` | Search **Equal** → **Add** | **left source** → **Input · status**<br>**right source** → **Typed literal**; string `unsupported` | `340, 0` |
| `supported` | Search **Not** → **Add** | **value source** → **unsupported.result** | `680, 0` |
| `validSupport` | Search **And** → **Add** | **left source** → **supported.result**<br>**right source** → **Input · ready** | `1020, 0` |
| `requires0` | Search **And** → **Add** | **left source** → **unknown.result**<br>**right source** → **Input · ready** | `0, 200` |
| `planComplete` | Search **Select** → **Add** | **condition source** → **unknown.result**<br>**falseValue source** → **Input · proofComplete**<br>**trueValue source** → **Input · intervalComplete** | `340, 200` |
| `complete` | Search **And** → **Add** | **left source** → **planComplete.result**<br>**right source** → **Input · ready** | `680, 200` |
| `method` | Search **Select** → **Add** | **condition source** → **unknown.result**<br>**falseValue source** → **Input · reason**<br>**trueValue source** → **Input · method** | `1020, 200` |
| `end` | Search **Select** → **Add** | **condition source** → **requires0.result**<br>**falseValue source** → **Typed literal**; integer `0`<br>**trueValue source** → **Input · end** | `0, 400` |
| `start` | Search **Select** → **Add** | **condition source** → **requires0.result**<br>**falseValue source** → **Typed literal**; integer `0`<br>**trueValue source** → **Input · start** | `340, 400` |
| `interval` | Search **Make record** → **Add**; **Constructed record type → P.Interval** first, then fill its fields | **complete source** → **complete.result**<br>**coreId source** → **Input · coreId**<br>**end source** → **end.result**<br>**method source** → **method.result**<br>**origin source** → **Input · origin**<br>**reason source** → **Input · reason**<br>**requiresSimulation source** → **requires0.result**<br>**start source** → **start.result**<br>**supported source** → **validSupport.result** | `680, 400` |
| `analysis` | Search **Make record** → **Add**; **Constructed record type → P.Analysis** first, then fill its fields | **complete source** → **Input · proofComplete**<br>**coreId source** → **Input · coreId**<br>**iterations source** → **Typed literal**; integer `0`<br>**reason source** → **Input · reason**<br>**responseTime source** → **Typed literal**; integer `0`<br>**status source** → **Input · status**<br>**taskOrder source** → **Typed literal**; integer `0` | `1020, 400` |

**Expected:** all **12 nodes** exist and every row's input controls have a
source. A red Unbound or Unresolved control still needs correction.

**Step 4 — Bind the public outputs and validate**

In the right inspector, scroll to **Public output bindings**. Set each named
output's source as follows:



| Public output control | Choose its source |
| --- | --- |
| **Output analysis source** | **analysis.result** |
| **Output complete source** | **complete.result** |
| **Output interval source** | **interval.result** |

Click **Validate composition**. Expect a notice beginning **Valid typed
composition**, with no validation issue list. This checks the graph's structure
and exact types; it does not by itself prove the mathematical result.



**Step 5 — Record the test status honestly**

This reference helper has **no supplied standalone definition case**. Do not
copy an observed output into Expected and call it independent verification.
You may enter a paper-derived helper example from the learning guide. Otherwise
record **structure validated; behavior awaiting parent tests**, then assemble
and test its calling public root ([C057](#component-c057)).

A zero-case test report is **Unverified**. Publishing this helper for parent
assembly does not change that status.


**Step 6 — Publish, export and stop this component lesson**

1. Click **File → Install bundle**. Expect **Exact bundle installed**.
2. Click **File → Export bundle**. Keep the downloaded JSON; optionally rename
   a saved copy to `C056-core-result.bundle.json`.
3. Record `C056 → practice.sdl.scheduling.project.core-result @ 1.0.0` and the actual exported root
   digest in your learning log. Do not copy the reference digest.
4. When a later table says **Add My C056**, search for your published display
   name and add that component. Do not import its bundle over the parent draft.

**Stop:** the required nodes, ports and output bindings are present; validation
succeeds; the helper is marked awaiting independent/parent tests; and your personal
bundle has been exported. Start the next component only after saving this one.

<a id="component-c057"></a>

### C057 · Analyse and plan one project core

Reference package: `sdl.scheduling.project.analyse-core` @ `1.0.0`

An independently executable pinned preparation stage. Exact proofs avoid simulation; otherwise a finite scoped course interval is supplied. True asynchronous arbitrary FTP is unsupported unless a universal direct proof applies.

Reference profile: `collections`. Exact Data contracts used: `P`, `A`.


**Step 1 — Open a blank calculation and name it**

1. In the full Calculation editor, click **File → New definition**. Keep an
   export of the previous component before replacing its draft.
2. Click **Contract → Definition identity & description**. Enter these values:

| Field | Enter |
| --- | --- |
| Namespaced ID | `practice.sdl.scheduling.project.analyse-core` |
| Exact version | `1.0.0` |
| Display name | `My C057 · Analyse and plan one project core` |
| Author | Your own name |
| License | `MIT` |
| Design level | Component |
| Description | Explain the purpose stated immediately above in your own words |

**Expected:** the editor title identifies your personal component. The reference
package identity above is only a lookup key, not the ID to publish over.

**Step 2 — Enable its types and add its ports**

1. Click **File** and scroll inside the command panel to **Structured data &
   contracts**. Expand it. Click **Enable structured data** if it is shown.
2. In **Installed data contract**, select and **Embed data contract** for: **P** = `sdl.scheduling.project @ 1.0.0`; **A** = `sdl.scheduling.project.preparation @ 1.0.0`.
3. Confirm those contract names appear below the picker.

Click **Structure → Typed interface**. For **each row** below, click the named
**Add input** or **Add output** button, set **Port name**, then select the exact
**Port type**. **P.Task** means the Task record from P, not a collection;
**collection&lt;P.Task&gt;** means its record collection.

| Click | Set Port name | Select Port type |
| --- | --- | --- |
| **Public inputs → Add input** | `tasks` | `collection<P.Task>` |
| **Public inputs → Add input** | `request` | `P.Request` |
| **Public inputs → Add input** | `core` | `P.Core` |
| **Public inputs → Add input** | `hyperperiod` | `integer` |
| **Public outputs → Add output** | `analysis` | `P.Analysis` |
| **Public outputs → Add output** | `interval` | `P.Interval` |
| **Public outputs → Add output** | `complete` | `boolean` |

**Expected:** the interface lists **4 inputs** and **3 outputs** with the names
above. Fix missing/unresolved types before placing nodes.

**Step 3 — Place and configure every node**

1. Click **Behavior → Composition**. If needed, click **Show library** and
   **Show inspector**.
2. In **Execution limits**, select **Execution profile → Collection processing**.
3. Work down the next table in order. Search for the stated palette item and
   click its **Add** button. Select the newly placed node.
4. Set **Local node ID** to the first column exactly; click outside the field
   to apply it. Then follow that row's field/type/mode action and every input
   source instruction. X/Y coordinates are optional layout values.
5. For a Record field, bind its record input before choosing **Field to
   extract**. For Make record, choose **Constructed record type** before
   entering its field bindings.



| Set Local node ID | Click / configure | Set these input sources | Optional X, Y |
| --- | --- | --- | --- |
| `facts` | Search **My C033** → **Add**; use [your C033](#component-c033); **Execution mode → Once** | **core source** → **Input · core**<br>**hyperperiod source** → **Input · hyperperiod**<br>**request source** → **Input · request**<br>**tasks source** → **Input · tasks** | `0, 0` |
| `algorithm` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → algorithm** | **value source** → **Input · request** | `340, 0` |
| `id` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → coreId** | **value source** → **Input · core** | `680, 0` |
| `safeH` | Search **Select** → **Add** | **condition source** → **facts.ready**<br>**falseValue source** → **Typed literal**; integer `1`<br>**trueValue source** → **Input · hyperperiod** | `1020, 0` |
| `proofs` | Search **My C047** → **Add**; use [your C047](#component-c047); **Execution mode → Once** | **algorithm source** → **algorithm.result**<br>**audit source** → **facts.audit**<br>**hyperperiod source** → **safeH.result**<br>**loadUnits source** → **facts.loadUnits**<br>**ready source** → **facts.ready**<br>**tasks source** → **facts.coreTasks** | `0, 200` |
| `localTasks` | Search **Select** → **Add** | **condition source** → **facts.ready**<br>**falseValue source** → **Typed literal**; exact **collection<P.Task>**; leave **0 records**<br>**trueValue source** → **facts.coreTasks** | `340, 200` |
| `localHyperperiod` | Search **My C010** → **Add**; use [your C010](#component-c010); **Execution mode → Fold collection**; **Maximum iterations → 16**; **Iteration evidence → Summary only** | **value source** → **Typed literal**; enter [L012](#literal-l012) using the literal-entry instructions above<br>**values source** → **localTasks.result** | `680, 200` |
| `localH` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → h** | **value source** → **localHyperperiod.result** | `1020, 200` |
| `localComplete` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → complete** | **value source** → **localHyperperiod.result** | `0, 400` |
| `candidates` | Search **My C054** → **Add**; use [your C054](#component-c054); **Execution mode → Once** | **algorithm source** → **algorithm.result**<br>**audit source** → **facts.audit**<br>**hyperperiod source** → **safeH.result**<br>**intervalHyperperiod source** → **localH.result**<br>**loadUnits source** → **facts.loadUnits**<br>**tasks source** → **facts.coreTasks** | `340, 400` |
| `choice` | Search **My C055** → **Add**; use [your C055](#component-c055); **Execution mode → Once** | **algorithm source** → **algorithm.result**<br>**audit source** → **facts.audit**<br>**busyComplete source** → **candidates.busyComplete**<br>**busyEnd source** → **candidates.busyEnd**<br>**edfAsyncEnd source** → **candidates.edfAsyncEnd**<br>**ftpAsyncEnd source** → **candidates.ftpAsyncEnd** | `680, 400` |
| `firstOffset` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → firstOffset** | **value source** → **facts.audit** | `1020, 400` |
| `sameOffset` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → sameOffset** | **value source** → **facts.audit** | `0, 600` |
| `origin` | Search **Select** → **Add** | **condition source** → **sameOffset.result**<br>**falseValue source** → **Typed literal**; integer `0`<br>**trueValue source** → **firstOffset.result** | `340, 600` |
| `intervalComplete0` | Search **And** → **Add** | **left source** → **choice.complete**<br>**right source** → **localComplete.result** | `680, 600` |
| `intervalComplete1` | Search **And** → **Add** | **left source** → **intervalComplete0.result**<br>**right source** → **localHyperperiod.completed** | `1020, 600` |
| `result` | Search **My C056** → **Add**; use [your C056](#component-c056); **Execution mode → Once** | **coreId source** → **id.result**<br>**end source** → **choice.end**<br>**intervalComplete source** → **intervalComplete1.result**<br>**method source** → **choice.method**<br>**origin source** → **origin.result**<br>**proofComplete source** → **proofs.complete**<br>**ready source** → **facts.ready**<br>**reason source** → **proofs.reason**<br>**start source** → **choice.start**<br>**status source** → **proofs.status** | `0, 800` |

**Expected:** all **17 nodes** exist and every row's input controls have a
source. A red Unbound or Unresolved control still needs correction.

**Step 4 — Bind the public outputs and validate**

In the right inspector, scroll to **Public output bindings**. Set each named
output's source as follows:



| Public output control | Choose its source |
| --- | --- |
| **Output analysis source** | **result.analysis** |
| **Output complete source** | **result.complete** |
| **Output interval source** | **result.interval** |

Click **Validate composition**. Expect a notice beginning **Valid typed
composition**, with no validation issue list. This checks the graph's structure
and exact types; it does not by itself prove the mathematical result.



**Step 5 — Enter and run its 3 independent definition cases**

1. Click **Execution → Evaluate & test**.
2. Click **Add test case** for the first numbered case below. Set **Test name**
   to that case's title.
3. For each Input row, fill **Test input PORT**. For each Expected row, fill
   **Expected PORT**. Enter every declared field and preserve the exact record
   type; use the linked literal's field list for structured values.
4. Repeat **Add test case** for the remaining cases. **Selected test** lets you
   return to a case; the interface has no Duplicate test case button.
5. Click **Run definition tests**. Expect all **3 cases** to pass. Stop and
   inspect a failed output before installing this version.

The following values were supplied independently in the reference; they are
not copied from an evaluation of the graph you have just built.

Native definition cases (complete public inputs and expected outputs):

**1. Synchronous exact response-time certificate**

| Direction | Port | Value |
| --- | --- | --- |
| Input | `core` | [L044](#literal-l044) |
| Input | `hyperperiod` | `12` |
| Input | `request` | [L003](#literal-l003) |
| Input | `tasks` | [L013](#literal-l013) |
| Expected | `analysis` | [L045](#literal-l045) |
| Expected | `complete` | `true` |
| Expected | `interval` | [L046](#literal-l046) |


**2. Asynchronous envelope failure requests a real interval**

| Direction | Port | Value |
| --- | --- | --- |
| Input | `core` | [L047](#literal-l047) |
| Input | `hyperperiod` | `306` |
| Input | `request` | [L003](#literal-l003) |
| Input | `tasks` | [L048](#literal-l048) |
| Expected | `analysis` | [L049](#literal-l049) |
| Expected | `complete` | `true` |
| Expected | `interval` | [L050](#literal-l050) |


**3. Another core's periods do not extend this core's interval**

| Direction | Port | Value |
| --- | --- | --- |
| Input | `core` | [L051](#literal-l051) |
| Input | `hyperperiod` | `20` |
| Input | `request` | [L052](#literal-l052) |
| Input | `tasks` | [L053](#literal-l053) |
| Expected | `analysis` | [L049](#literal-l049) |
| Expected | `complete` | `true` |
| Expected | `interval` | [L054](#literal-l054) |


**Step 6 — Publish, export and stop this component lesson**

1. Click **File → Install bundle**. Expect **Exact bundle installed**.
2. Click **File → Export bundle**. Keep the downloaded JSON; optionally rename
   a saved copy to `C057-analyse-core.bundle.json`.
3. Record `C057 → practice.sdl.scheduling.project.analyse-core @ 1.0.0` and the actual exported root
   digest in your learning log. Do not copy the reference digest.
4. When a later table says **Add My C057**, search for your published display
   name and add that component. Do not import its bundle over the parent draft.

**Stop:** the required nodes, ports and output bindings are present; validation
succeeds; all 3 supplied cases pass; and your personal
bundle has been exported. Start the next component only after saving this one.

<a id="component-c058"></a>

### C058 · Combine per-core analytical decisions

Reference package: `sdl.scheduling.project.analysis-summary-step` @ `1.0.0`

A single valid negative proof is decisive even when another core needs simulation.

Reference profile: `collections`. Exact Data contracts used: `P`, `A`.


**Step 1 — Open a blank calculation and name it**

1. In the full Calculation editor, click **File → New definition**. Keep an
   export of the previous component before replacing its draft.
2. Click **Contract → Definition identity & description**. Enter these values:

| Field | Enter |
| --- | --- |
| Namespaced ID | `practice.sdl.scheduling.project.analysis-summary-step` |
| Exact version | `1.0.0` |
| Display name | `My C058 · Combine per-core analytical decisions` |
| Author | Your own name |
| License | `MIT` |
| Design level | Component |
| Description | Explain the purpose stated immediately above in your own words |

**Expected:** the editor title identifies your personal component. The reference
package identity above is only a lookup key, not the ID to publish over.

**Step 2 — Enable its types and add its ports**

1. Click **File** and scroll inside the command panel to **Structured data &
   contracts**. Expand it. Click **Enable structured data** if it is shown.
2. In **Installed data contract**, select and **Embed data contract** for: **P** = `sdl.scheduling.project @ 1.0.0`; **A** = `sdl.scheduling.project.preparation @ 1.0.0`.
3. Confirm those contract names appear below the picker.

Click **Structure → Typed interface**. For **each row** below, click the named
**Add input** or **Add output** button, set **Port name**, then select the exact
**Port type**. Use the alias table above to identify each exact record contract.

| Click | Set Port name | Select Port type |
| --- | --- | --- |
| **Public inputs → Add input** | `value` | `A.PreparationSummary` |
| **Public inputs → Add input** | `item` | `P.Analysis` |
| **Public outputs → Add output** | `value` | `A.PreparationSummary` |

**Expected:** the interface lists **2 inputs** and **1 outputs** with the names
above. Fix missing/unresolved types before placing nodes.

**Step 3 — Place and configure every node**

1. Click **Behavior → Composition**. If needed, click **Show library** and
   **Show inspector**.
2. In **Execution limits**, select **Execution profile → Collection processing**.
3. Work down the next table in order. Search for the stated palette item and
   click its **Add** button. Select the newly placed node.
4. Set **Local node ID** to the first column exactly; click outside the field
   to apply it. Then follow that row's field/type/mode action and every input
   source instruction. X/Y coordinates are optional layout values.
5. For a Record field, bind its record input before choosing **Field to
   extract**. For Make record, choose **Constructed record type** before
   entering its field bindings.



| Set Local node ID | Click / configure | Set these input sources | Optional X, Y |
| --- | --- | --- | --- |
| `anyNegative` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → anyNegative** | **value source** → **Input · value** | `0, 0` |
| `anyUnsupported` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → anyUnsupported** | **value source** → **Input · value** | `340, 0` |
| `allProofs` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → allProofs** | **value source** → **Input · value** | `680, 0` |
| `allIntervals` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → allIntervals** | **value source** → **Input · value** | `1020, 0` |
| `requiresSimulation` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → requiresSimulation** | **value source** → **Input · value** | `0, 200` |
| `count` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → count** | **value source** → **Input · value** | `340, 200` |
| `valid` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → valid** | **value source** → **Input · value** | `680, 200` |
| `status` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → status** | **value source** → **Input · item** | `1020, 200` |
| `complete` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → complete** | **value source** → **Input · item** | `0, 400` |
| `negative` | Search **Equal** → **Add** | **left source** → **status.result**<br>**right source** → **Typed literal**; string `unschedulable` | `340, 400` |
| `provedNegative` | Search **And** → **Add** | **left source** → **negative.result**<br>**right source** → **complete.result** | `680, 400` |
| `unsupported` | Search **Equal** → **Add** | **left source** → **status.result**<br>**right source** → **Typed literal**; string `unsupported` | `1020, 400` |
| `provedUnsupported` | Search **And** → **Add** | **left source** → **unsupported.result**<br>**right source** → **complete.result** | `0, 600` |
| `positive` | Search **Equal** → **Add** | **left source** → **status.result**<br>**right source** → **Typed literal**; string `schedulable` | `340, 600` |
| `provedPositive` | Search **And** → **Add** | **left source** → **positive.result**<br>**right source** → **complete.result** | `680, 600` |
| `anyNegativeNext` | Search **Or** → **Add** | **left source** → **anyNegative.result**<br>**right source** → **provedNegative.result** | `1020, 600` |
| `anyUnsupportedNext` | Search **Or** → **Add** | **left source** → **anyUnsupported.result**<br>**right source** → **provedUnsupported.result** | `0, 800` |
| `allProofsNext` | Search **And** → **Add** | **left source** → **allProofs.result**<br>**right source** → **provedPositive.result** | `340, 800` |
| `countNext` | Search **Add** → **Add** | **left source** → **count.result**<br>**right source** → **Typed literal**; integer `1` | `680, 800` |
| `next` | Search **Make record** → **Add**; **Constructed record type → A.PreparationSummary** first, then fill its fields | **allIntervals source** → **allIntervals.result**<br>**allProofs source** → **allProofsNext.result**<br>**anyNegative source** → **anyNegativeNext.result**<br>**anyUnsupported source** → **anyUnsupportedNext.result**<br>**count source** → **countNext.result**<br>**requiresSimulation source** → **requiresSimulation.result**<br>**valid source** → **valid.result** | `1020, 800` |

**Expected:** all **20 nodes** exist and every row's input controls have a
source. A red Unbound or Unresolved control still needs correction.

**Step 4 — Bind the public outputs and validate**

In the right inspector, scroll to **Public output bindings**. Set each named
output's source as follows:



| Public output control | Choose its source |
| --- | --- |
| **Output value source** | **next.result** |

Click **Validate composition**. Expect a notice beginning **Valid typed
composition**, with no validation issue list. This checks the graph's structure
and exact types; it does not by itself prove the mathematical result.



**Step 5 — Record the test status honestly**

This reference helper has **no supplied standalone definition case**. Do not
copy an observed output into Expected and call it independent verification.
You may enter a paper-derived helper example from the learning guide. Otherwise
record **structure validated; behavior awaiting parent tests**, then assemble
and test its calling public root ([C064](#component-c064)).

A zero-case test report is **Unverified**. Publishing this helper for parent
assembly does not change that status.


**Step 6 — Publish, export and stop this component lesson**

1. Click **File → Install bundle**. Expect **Exact bundle installed**.
2. Click **File → Export bundle**. Keep the downloaded JSON; optionally rename
   a saved copy to `C058-analysis-summary-step.bundle.json`.
3. Record `C058 → practice.sdl.scheduling.project.analysis-summary-step @ 1.0.0` and the actual exported root
   digest in your learning log. Do not copy the reference digest.
4. When a later table says **Add My C058**, search for your published display
   name and add that component. Do not import its bundle over the parent draft.

**Stop:** the required nodes, ports and output bindings are present; validation
succeeds; the helper is marked awaiting independent/parent tests; and your personal
bundle has been exported. Start the next component only after saving this one.

<a id="component-c059"></a>

### C059 · Combine per-core interval plans

Reference package: `sdl.scheduling.project.interval-summary-step` @ `1.0.0`

Plans are complete only with explicit support and completed calculation. A hand-entered endpoint never replaces its pinned planner provenance.

Reference profile: `collections`. Exact Data contracts used: `P`, `A`.


**Step 1 — Open a blank calculation and name it**

1. In the full Calculation editor, click **File → New definition**. Keep an
   export of the previous component before replacing its draft.
2. Click **Contract → Definition identity & description**. Enter these values:

| Field | Enter |
| --- | --- |
| Namespaced ID | `practice.sdl.scheduling.project.interval-summary-step` |
| Exact version | `1.0.0` |
| Display name | `My C059 · Combine per-core interval plans` |
| Author | Your own name |
| License | `MIT` |
| Design level | Component |
| Description | Explain the purpose stated immediately above in your own words |

**Expected:** the editor title identifies your personal component. The reference
package identity above is only a lookup key, not the ID to publish over.

**Step 2 — Enable its types and add its ports**

1. Click **File** and scroll inside the command panel to **Structured data &
   contracts**. Expand it. Click **Enable structured data** if it is shown.
2. In **Installed data contract**, select and **Embed data contract** for: **P** = `sdl.scheduling.project @ 1.0.0`; **A** = `sdl.scheduling.project.preparation @ 1.0.0`.
3. Confirm those contract names appear below the picker.

Click **Structure → Typed interface**. For **each row** below, click the named
**Add input** or **Add output** button, set **Port name**, then select the exact
**Port type**. Use the alias table above to identify each exact record contract.

| Click | Set Port name | Select Port type |
| --- | --- | --- |
| **Public inputs → Add input** | `value` | `A.PreparationSummary` |
| **Public inputs → Add input** | `item` | `P.Interval` |
| **Public outputs → Add output** | `value` | `A.PreparationSummary` |

**Expected:** the interface lists **2 inputs** and **1 outputs** with the names
above. Fix missing/unresolved types before placing nodes.

**Step 3 — Place and configure every node**

1. Click **Behavior → Composition**. If needed, click **Show library** and
   **Show inspector**.
2. In **Execution limits**, select **Execution profile → Collection processing**.
3. Work down the next table in order. Search for the stated palette item and
   click its **Add** button. Select the newly placed node.
4. Set **Local node ID** to the first column exactly; click outside the field
   to apply it. Then follow that row's field/type/mode action and every input
   source instruction. X/Y coordinates are optional layout values.
5. For a Record field, bind its record input before choosing **Field to
   extract**. For Make record, choose **Constructed record type** before
   entering its field bindings.



| Set Local node ID | Click / configure | Set these input sources | Optional X, Y |
| --- | --- | --- | --- |
| `anyNegative` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → anyNegative** | **value source** → **Input · value** | `0, 0` |
| `anyUnsupported` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → anyUnsupported** | **value source** → **Input · value** | `340, 0` |
| `allProofs` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → allProofs** | **value source** → **Input · value** | `680, 0` |
| `allIntervals` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → allIntervals** | **value source** → **Input · value** | `1020, 0` |
| `requiresSimulation` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → requiresSimulation** | **value source** → **Input · value** | `0, 200` |
| `count` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → count** | **value source** → **Input · value** | `340, 200` |
| `valid` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → valid** | **value source** → **Input · value** | `680, 200` |
| `complete` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → complete** | **value source** → **Input · item** | `1020, 200` |
| `supported` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → supported** | **value source** → **Input · item** | `0, 400` |
| `requires` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → requiresSimulation** | **value source** → **Input · item** | `340, 400` |
| `plan` | Search **And** → **Add** | **left source** → **complete.result**<br>**right source** → **supported.result** | `680, 400` |
| `allIntervalsNext` | Search **And** → **Add** | **left source** → **allIntervals.result**<br>**right source** → **plan.result** | `1020, 400` |
| `requiresNext` | Search **Or** → **Add** | **left source** → **requiresSimulation.result**<br>**right source** → **requires.result** | `0, 600` |
| `next` | Search **Make record** → **Add**; **Constructed record type → A.PreparationSummary** first, then fill its fields | **allIntervals source** → **allIntervalsNext.result**<br>**allProofs source** → **allProofs.result**<br>**anyNegative source** → **anyNegative.result**<br>**anyUnsupported source** → **anyUnsupported.result**<br>**count source** → **count.result**<br>**requiresSimulation source** → **requiresNext.result**<br>**valid source** → **valid.result** | `340, 600` |

**Expected:** all **14 nodes** exist and every row's input controls have a
source. A red Unbound or Unresolved control still needs correction.

**Step 4 — Bind the public outputs and validate**

In the right inspector, scroll to **Public output bindings**. Set each named
output's source as follows:



| Public output control | Choose its source |
| --- | --- |
| **Output value source** | **next.result** |

Click **Validate composition**. Expect a notice beginning **Valid typed
composition**, with no validation issue list. This checks the graph's structure
and exact types; it does not by itself prove the mathematical result.



**Step 5 — Record the test status honestly**

This reference helper has **no supplied standalone definition case**. Do not
copy an observed output into Expected and call it independent verification.
You may enter a paper-derived helper example from the learning guide. Otherwise
record **structure validated; behavior awaiting parent tests**, then assemble
and test its calling public root ([C064](#component-c064)).

A zero-case test report is **Unverified**. Publishing this helper for parent
assembly does not change that status.


**Step 6 — Publish, export and stop this component lesson**

1. Click **File → Install bundle**. Expect **Exact bundle installed**.
2. Click **File → Export bundle**. Keep the downloaded JSON; optionally rename
   a saved copy to `C059-interval-summary-step.bundle.json`.
3. Record `C059 → practice.sdl.scheduling.project.interval-summary-step @ 1.0.0` and the actual exported root
   digest in your learning log. Do not copy the reference digest.
4. When a later table says **Add My C059**, search for your published display
   name and add that component. Do not import its bundle over the parent draft.

**Stop:** the required nodes, ports and output bindings are present; validation
succeeds; the helper is marked awaiting independent/parent tests; and your personal
bundle has been exported. Start the next component only after saving this one.

<a id="component-c060"></a>

### C060 · Count Analysis core keys

Reference package: `sdl.scheduling.project.count-core-Analysis` @ `1.0.0`

Checks exact physical-core key correspondence before aggregate claims.

Reference profile: `collections`. Exact Data contracts used: `P`, `A`.


**Step 1 — Open a blank calculation and name it**

1. In the full Calculation editor, click **File → New definition**. Keep an
   export of the previous component before replacing its draft.
2. Click **Contract → Definition identity & description**. Enter these values:

| Field | Enter |
| --- | --- |
| Namespaced ID | `practice.sdl.scheduling.project.count-core-Analysis` |
| Exact version | `1.0.0` |
| Display name | `My C060 · Count Analysis core keys` |
| Author | Your own name |
| License | `MIT` |
| Design level | Component |
| Description | Explain the purpose stated immediately above in your own words |

**Expected:** the editor title identifies your personal component. The reference
package identity above is only a lookup key, not the ID to publish over.

**Step 2 — Enable its types and add its ports**

1. Click **File** and scroll inside the command panel to **Structured data &
   contracts**. Expand it. Click **Enable structured data** if it is shown.
2. In **Installed data contract**, select and **Embed data contract** for: **P** = `sdl.scheduling.project @ 1.0.0`; **A** = `sdl.scheduling.project.preparation @ 1.0.0`.
3. Confirm those contract names appear below the picker.

Click **Structure → Typed interface**. For **each row** below, click the named
**Add input** or **Add output** button, set **Port name**, then select the exact
**Port type**. Use the alias table above to identify each exact record contract.

| Click | Set Port name | Select Port type |
| --- | --- | --- |
| **Public inputs → Add input** | `value` | `integer` |
| **Public inputs → Add input** | `item` | `P.Analysis` |
| **Public inputs → Add input** | `target` | `integer` |
| **Public outputs → Add output** | `value` | `integer` |

**Expected:** the interface lists **3 inputs** and **1 outputs** with the names
above. Fix missing/unresolved types before placing nodes.

**Step 3 — Place and configure every node**

1. Click **Behavior → Composition**. If needed, click **Show library** and
   **Show inspector**.
2. In **Execution limits**, select **Execution profile → Collection processing**.
3. Work down the next table in order. Search for the stated palette item and
   click its **Add** button. Select the newly placed node.
4. Set **Local node ID** to the first column exactly; click outside the field
   to apply it. Then follow that row's field/type/mode action and every input
   source instruction. X/Y coordinates are optional layout values.
5. For a Record field, bind its record input before choosing **Field to
   extract**. For Make record, choose **Constructed record type** before
   entering its field bindings.



| Set Local node ID | Click / configure | Set these input sources | Optional X, Y |
| --- | --- | --- | --- |
| `core` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → coreId** | **value source** → **Input · item** | `0, 0` |
| `same` | Search **Equal** → **Add** | **left source** → **core.result**<br>**right source** → **Input · target** | `340, 0` |
| `delta` | Search **Select** → **Add** | **condition source** → **same.result**<br>**falseValue source** → **Typed literal**; integer `0`<br>**trueValue source** → **Typed literal**; integer `1` | `680, 0` |
| `next` | Search **Add** → **Add** | **left source** → **Input · value**<br>**right source** → **delta.result** | `1020, 0` |

**Expected:** all **4 nodes** exist and every row's input controls have a
source. A red Unbound or Unresolved control still needs correction.

**Step 4 — Bind the public outputs and validate**

In the right inspector, scroll to **Public output bindings**. Set each named
output's source as follows:



| Public output control | Choose its source |
| --- | --- |
| **Output value source** | **next.result** |

Click **Validate composition**. Expect a notice beginning **Valid typed
composition**, with no validation issue list. This checks the graph's structure
and exact types; it does not by itself prove the mathematical result.



**Step 5 — Record the test status honestly**

This reference helper has **no supplied standalone definition case**. Do not
copy an observed output into Expected and call it independent verification.
You may enter a paper-derived helper example from the learning guide. Otherwise
record **structure validated; behavior awaiting parent tests**, then assemble
and test its calling public root ([C064](#component-c064)).

A zero-case test report is **Unverified**. Publishing this helper for parent
assembly does not change that status.


**Step 6 — Publish, export and stop this component lesson**

1. Click **File → Install bundle**. Expect **Exact bundle installed**.
2. Click **File → Export bundle**. Keep the downloaded JSON; optionally rename
   a saved copy to `C060-count-core-Analysis.bundle.json`.
3. Record `C060 → practice.sdl.scheduling.project.count-core-Analysis @ 1.0.0` and the actual exported root
   digest in your learning log. Do not copy the reference digest.
4. When a later table says **Add My C060**, search for your published display
   name and add that component. Do not import its bundle over the parent draft.

**Stop:** the required nodes, ports and output bindings are present; validation
succeeds; the helper is marked awaiting independent/parent tests; and your personal
bundle has been exported. Start the next component only after saving this one.

<a id="component-c061"></a>

### C061 · Count Interval core keys

Reference package: `sdl.scheduling.project.count-core-Interval` @ `1.0.0`

Checks exact physical-core key correspondence before aggregate claims.

Reference profile: `collections`. Exact Data contracts used: `P`, `A`.


**Step 1 — Open a blank calculation and name it**

1. In the full Calculation editor, click **File → New definition**. Keep an
   export of the previous component before replacing its draft.
2. Click **Contract → Definition identity & description**. Enter these values:

| Field | Enter |
| --- | --- |
| Namespaced ID | `practice.sdl.scheduling.project.count-core-Interval` |
| Exact version | `1.0.0` |
| Display name | `My C061 · Count Interval core keys` |
| Author | Your own name |
| License | `MIT` |
| Design level | Component |
| Description | Explain the purpose stated immediately above in your own words |

**Expected:** the editor title identifies your personal component. The reference
package identity above is only a lookup key, not the ID to publish over.

**Step 2 — Enable its types and add its ports**

1. Click **File** and scroll inside the command panel to **Structured data &
   contracts**. Expand it. Click **Enable structured data** if it is shown.
2. In **Installed data contract**, select and **Embed data contract** for: **P** = `sdl.scheduling.project @ 1.0.0`; **A** = `sdl.scheduling.project.preparation @ 1.0.0`.
3. Confirm those contract names appear below the picker.

Click **Structure → Typed interface**. For **each row** below, click the named
**Add input** or **Add output** button, set **Port name**, then select the exact
**Port type**. Use the alias table above to identify each exact record contract.

| Click | Set Port name | Select Port type |
| --- | --- | --- |
| **Public inputs → Add input** | `value` | `integer` |
| **Public inputs → Add input** | `item` | `P.Interval` |
| **Public inputs → Add input** | `target` | `integer` |
| **Public outputs → Add output** | `value` | `integer` |

**Expected:** the interface lists **3 inputs** and **1 outputs** with the names
above. Fix missing/unresolved types before placing nodes.

**Step 3 — Place and configure every node**

1. Click **Behavior → Composition**. If needed, click **Show library** and
   **Show inspector**.
2. In **Execution limits**, select **Execution profile → Collection processing**.
3. Work down the next table in order. Search for the stated palette item and
   click its **Add** button. Select the newly placed node.
4. Set **Local node ID** to the first column exactly; click outside the field
   to apply it. Then follow that row's field/type/mode action and every input
   source instruction. X/Y coordinates are optional layout values.
5. For a Record field, bind its record input before choosing **Field to
   extract**. For Make record, choose **Constructed record type** before
   entering its field bindings.



| Set Local node ID | Click / configure | Set these input sources | Optional X, Y |
| --- | --- | --- | --- |
| `core` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → coreId** | **value source** → **Input · item** | `0, 0` |
| `same` | Search **Equal** → **Add** | **left source** → **core.result**<br>**right source** → **Input · target** | `340, 0` |
| `delta` | Search **Select** → **Add** | **condition source** → **same.result**<br>**falseValue source** → **Typed literal**; integer `0`<br>**trueValue source** → **Typed literal**; integer `1` | `680, 0` |
| `next` | Search **Add** → **Add** | **left source** → **Input · value**<br>**right source** → **delta.result** | `1020, 0` |

**Expected:** all **4 nodes** exist and every row's input controls have a
source. A red Unbound or Unresolved control still needs correction.

**Step 4 — Bind the public outputs and validate**

In the right inspector, scroll to **Public output bindings**. Set each named
output's source as follows:



| Public output control | Choose its source |
| --- | --- |
| **Output value source** | **next.result** |

Click **Validate composition**. Expect a notice beginning **Valid typed
composition**, with no validation issue list. This checks the graph's structure
and exact types; it does not by itself prove the mathematical result.



**Step 5 — Record the test status honestly**

This reference helper has **no supplied standalone definition case**. Do not
copy an observed output into Expected and call it independent verification.
You may enter a paper-derived helper example from the learning guide. Otherwise
record **structure validated; behavior awaiting parent tests**, then assemble
and test its calling public root ([C064](#component-c064)).

A zero-case test report is **Unverified**. Publishing this helper for parent
assembly does not change that status.


**Step 6 — Publish, export and stop this component lesson**

1. Click **File → Install bundle**. Expect **Exact bundle installed**.
2. Click **File → Export bundle**. Keep the downloaded JSON; optionally rename
   a saved copy to `C061-count-core-Interval.bundle.json`.
3. Record `C061 → practice.sdl.scheduling.project.count-core-Interval @ 1.0.0` and the actual exported root
   digest in your learning log. Do not copy the reference digest.
4. When a later table says **Add My C061**, search for your published display
   name and add that component. Do not import its bundle over the parent draft.

**Stop:** the required nodes, ports and output bindings are present; validation
succeeds; the helper is marked awaiting independent/parent tests; and your personal
bundle has been exported. Start the next component only after saving this one.

<a id="component-c062"></a>

### C062 · Validate per-core summary correspondence

Reference package: `sdl.scheduling.project.summary-structure-step` @ `1.0.0`

Requires exactly one Analysis and Interval for each physical core ID 1..n; duplicate or mismatched keys cannot become an aggregate certificate.

Reference profile: `collections`. Exact Data contracts used: `P`, `A`.


**Step 1 — Open a blank calculation and name it**

1. In the full Calculation editor, click **File → New definition**. Keep an
   export of the previous component before replacing its draft.
2. Click **Contract → Definition identity & description**. Enter these values:

| Field | Enter |
| --- | --- |
| Namespaced ID | `practice.sdl.scheduling.project.summary-structure-step` |
| Exact version | `1.0.0` |
| Display name | `My C062 · Validate per-core summary correspondence` |
| Author | Your own name |
| License | `MIT` |
| Design level | Component |
| Description | Explain the purpose stated immediately above in your own words |

**Expected:** the editor title identifies your personal component. The reference
package identity above is only a lookup key, not the ID to publish over.

**Step 2 — Enable its types and add its ports**

1. Click **File** and scroll inside the command panel to **Structured data &
   contracts**. Expand it. Click **Enable structured data** if it is shown.
2. In **Installed data contract**, select and **Embed data contract** for: **P** = `sdl.scheduling.project @ 1.0.0`; **A** = `sdl.scheduling.project.preparation @ 1.0.0`.
3. Confirm those contract names appear below the picker.

Click **Structure → Typed interface**. For **each row** below, click the named
**Add input** or **Add output** button, set **Port name**, then select the exact
**Port type**. Use the alias table above to identify each exact record contract.

| Click | Set Port name | Select Port type |
| --- | --- | --- |
| **Public inputs → Add input** | `value` | `boolean` |
| **Public inputs → Add input** | `item` | `P.Analysis` |
| **Public inputs → Add input** | `analyses` | `collection<P.Analysis>` |
| **Public inputs → Add input** | `intervals` | `collection<P.Interval>` |
| **Public inputs → Add input** | `count` | `integer` |
| **Public outputs → Add output** | `value` | `boolean` |

**Expected:** the interface lists **5 inputs** and **1 outputs** with the names
above. Fix missing/unresolved types before placing nodes.

**Step 3 — Place and configure every node**

1. Click **Behavior → Composition**. If needed, click **Show library** and
   **Show inspector**.
2. In **Execution limits**, select **Execution profile → Collection processing**.
3. Work down the next table in order. Search for the stated palette item and
   click its **Add** button. Select the newly placed node.
4. Set **Local node ID** to the first column exactly; click outside the field
   to apply it. Then follow that row's field/type/mode action and every input
   source instruction. X/Y coordinates are optional layout values.
5. For a Record field, bind its record input before choosing **Field to
   extract**. For Make record, choose **Constructed record type** before
   entering its field bindings.



| Set Local node ID | Click / configure | Set these input sources | Optional X, Y |
| --- | --- | --- | --- |
| `core` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → coreId** | **value source** → **Input · item** | `0, 0` |
| `positive` | Search **Less than** → **Add** | **left source** → **Typed literal**; integer `0`<br>**right source** → **core.result** | `340, 0` |
| `bounded` | Search **Less or equal** → **Add** | **left source** → **core.result**<br>**right source** → **Input · count** | `680, 0` |
| `analyses` | Search **My C060** → **Add**; use [your C060](#component-c060); **Execution mode → Fold collection**; **Maximum iterations → 16**; **Iteration evidence → Summary only** | **target source** → **core.result**<br>**value source** → **Typed literal**; integer `0`<br>**values source** → **Input · analyses** | `1020, 0` |
| `intervals` | Search **My C061** → **Add**; use [your C061](#component-c061); **Execution mode → Fold collection**; **Maximum iterations → 16**; **Iteration evidence → Summary only** | **target source** → **core.result**<br>**value source** → **Typed literal**; integer `0`<br>**values source** → **Input · intervals** | `0, 200` |
| `uniqueAnalysis` | Search **Equal** → **Add** | **left source** → **analyses.result**<br>**right source** → **Typed literal**; integer `1` | `340, 200` |
| `uniqueInterval` | Search **Equal** → **Add** | **left source** → **intervals.result**<br>**right source** → **Typed literal**; integer `1` | `680, 200` |
| `valid0` | Search **And** → **Add** | **left source** → **Input · value**<br>**right source** → **positive.result** | `1020, 200` |
| `valid1` | Search **And** → **Add** | **left source** → **valid0.result**<br>**right source** → **bounded.result** | `0, 400` |
| `valid2` | Search **And** → **Add** | **left source** → **valid1.result**<br>**right source** → **uniqueAnalysis.result** | `340, 400` |
| `valid3` | Search **And** → **Add** | **left source** → **valid2.result**<br>**right source** → **uniqueInterval.result** | `680, 400` |
| `valid4` | Search **And** → **Add** | **left source** → **valid3.result**<br>**right source** → **analyses.completed** | `1020, 400` |
| `valid5` | Search **And** → **Add** | **left source** → **valid4.result**<br>**right source** → **intervals.completed** | `0, 600` |

**Expected:** all **13 nodes** exist and every row's input controls have a
source. A red Unbound or Unresolved control still needs correction.

**Step 4 — Bind the public outputs and validate**

In the right inspector, scroll to **Public output bindings**. Set each named
output's source as follows:



| Public output control | Choose its source |
| --- | --- |
| **Output value source** | **valid5.result** |

Click **Validate composition**. Expect a notice beginning **Valid typed
composition**, with no validation issue list. This checks the graph's structure
and exact types; it does not by itself prove the mathematical result.



**Step 5 — Record the test status honestly**

This reference helper has **no supplied standalone definition case**. Do not
copy an observed output into Expected and call it independent verification.
You may enter a paper-derived helper example from the learning guide. Otherwise
record **structure validated; behavior awaiting parent tests**, then assemble
and test its calling public root ([C064](#component-c064)).

A zero-case test report is **Unverified**. Publishing this helper for parent
assembly does not change that status.


**Step 6 — Publish, export and stop this component lesson**

1. Click **File → Install bundle**. Expect **Exact bundle installed**.
2. Click **File → Export bundle**. Keep the downloaded JSON; optionally rename
   a saved copy to `C062-summary-structure-step.bundle.json`.
3. Record `C062 → practice.sdl.scheduling.project.summary-structure-step @ 1.0.0` and the actual exported root
   digest in your learning log. Do not copy the reference digest.
4. When a later table says **Add My C062**, search for your published display
   name and add that component. Do not import its bundle over the parent draft.

**Stop:** the required nodes, ports and output bindings are present; validation
succeeds; the helper is marked awaiting independent/parent tests; and your personal
bundle has been exported. Start the next component only after saving this one.

<a id="component-c063"></a>

### C063 · Choose the project preparation route

Reference package: `sdl.scheduling.project.final-preparation-verdict` @ `1.0.0`

Negative analytical proof, unsupported interval, complete positive proof, required simulation and incomplete preparation have separate outcomes.

Reference profile: `collections`. Exact Data contracts used: `P`, `A`.


**Step 1 — Open a blank calculation and name it**

1. In the full Calculation editor, click **File → New definition**. Keep an
   export of the previous component before replacing its draft.
2. Click **Contract → Definition identity & description**. Enter these values:

| Field | Enter |
| --- | --- |
| Namespaced ID | `practice.sdl.scheduling.project.final-preparation-verdict` |
| Exact version | `1.0.0` |
| Display name | `My C063 · Choose the project preparation route` |
| Author | Your own name |
| License | `MIT` |
| Design level | Component |
| Description | Explain the purpose stated immediately above in your own words |

**Expected:** the editor title identifies your personal component. The reference
package identity above is only a lookup key, not the ID to publish over.

**Step 2 — Enable its types and add its ports**

1. Click **File** and scroll inside the command panel to **Structured data &
   contracts**. Expand it. Click **Enable structured data** if it is shown.
2. In **Installed data contract**, select and **Embed data contract** for: **P** = `sdl.scheduling.project @ 1.0.0`; **A** = `sdl.scheduling.project.preparation @ 1.0.0`.
3. Confirm those contract names appear below the picker.

Click **Structure → Typed interface**. For **each row** below, click the named
**Add input** or **Add output** button, set **Port name**, then select the exact
**Port type**. Use the alias table above to identify each exact record contract.

| Click | Set Port name | Select Port type |
| --- | --- | --- |
| **Public inputs → Add input** | `summary` | `A.PreparationSummary` |
| **Public inputs → Add input** | `valid` | `boolean` |
| **Public outputs → Add output** | `result` | `P.PreparationResult` |
| **Public outputs → Add output** | `simulationRequired` | `boolean` |
| **Public outputs → Add output** | `complete` | `boolean` |
| **Public outputs → Add output** | `proceed` | `boolean` |

**Expected:** the interface lists **2 inputs** and **4 outputs** with the names
above. Fix missing/unresolved types before placing nodes.

**Step 3 — Place and configure every node**

1. Click **Behavior → Composition**. If needed, click **Show library** and
   **Show inspector**.
2. In **Execution limits**, select **Execution profile → Collection processing**.
3. Work down the next table in order. Search for the stated palette item and
   click its **Add** button. Select the newly placed node.
4. Set **Local node ID** to the first column exactly; click outside the field
   to apply it. Then follow that row's field/type/mode action and every input
   source instruction. X/Y coordinates are optional layout values.
5. For a Record field, bind its record input before choosing **Field to
   extract**. For Make record, choose **Constructed record type** before
   entering its field bindings.



| Set Local node ID | Click / configure | Set these input sources | Optional X, Y |
| --- | --- | --- | --- |
| `negative` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → anyNegative** | **value source** → **Input · summary** | `0, 0` |
| `unsupported` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → anyUnsupported** | **value source** → **Input · summary** | `340, 0` |
| `positive` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → allProofs** | **value source** → **Input · summary** | `680, 0` |
| `plans` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → allIntervals** | **value source** → **Input · summary** | `1020, 0` |
| `requires` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → requiresSimulation** | **value source** → **Input · summary** | `0, 200` |
| `canSimulate0` | Search **And** → **Add** | **left source** → **Input · valid**<br>**right source** → **plans.result** | `340, 200` |
| `canSimulate1` | Search **And** → **Add** | **left source** → **canSimulate0.result**<br>**right source** → **requires.result** | `680, 200` |
| `plansStatus` | Search **Select** → **Add** | **condition source** → **canSimulate1.result**<br>**falseValue source** → **Typed literal**; string `inconclusive`<br>**trueValue source** → **Typed literal**; string `ready_to_simulate` | `1020, 200` |
| `positiveStatus` | Search **Select** → **Add** | **condition source** → **positive.result**<br>**falseValue source** → **plansStatus.result**<br>**trueValue source** → **Typed literal**; string `schedulable` | `0, 400` |
| `unsupportedStatus` | Search **Select** → **Add** | **condition source** → **unsupported.result**<br>**falseValue source** → **positiveStatus.result**<br>**trueValue source** → **Typed literal**; string `unsupported` | `340, 400` |
| `negativeStatus` | Search **Select** → **Add** | **condition source** → **negative.result**<br>**falseValue source** → **unsupportedStatus.result**<br>**trueValue source** → **Typed literal**; string `unschedulable_analytical` | `680, 400` |
| `status` | Search **Select** → **Add** | **condition source** → **Input · valid**<br>**falseValue source** → **Typed literal**; string `inconclusive`<br>**trueValue source** → **negativeStatus.result** | `1020, 400` |
| `positiveCode` | Search **Select** → **Add** | **condition source** → **positive.result**<br>**falseValue source** → **Typed literal**; integer `-1`<br>**trueValue source** → **Typed literal**; integer `0` | `0, 600` |
| `unsupportedCode` | Search **Select** → **Add** | **condition source** → **unsupported.result**<br>**falseValue source** → **positiveCode.result**<br>**trueValue source** → **Typed literal**; integer `2` | `340, 600` |
| `negativeCode` | Search **Select** → **Add** | **condition source** → **negative.result**<br>**falseValue source** → **unsupportedCode.result**<br>**trueValue source** → **Typed literal**; integer `3` | `680, 600` |
| `code` | Search **Select** → **Add** | **condition source** → **Input · valid**<br>**falseValue source** → **Typed literal**; integer `-1`<br>**trueValue source** → **negativeCode.result** | `1020, 600` |
| `decidedPositive` | Search **Or** → **Add** | **left source** → **positive.result**<br>**right source** → **unsupported.result** | `0, 800` |
| `decided` | Search **Or** → **Add** | **left source** → **decidedPositive.result**<br>**right source** → **negative.result** | `340, 800` |
| `complete` | Search **And** → **Add** | **left source** → **decided.result**<br>**right source** → **Input · valid** | `680, 800` |
| `notComplete` | Search **Not** → **Add** | **value source** → **complete.result** | `1020, 800` |
| `proceed0` | Search **And** → **Add** | **left source** → **canSimulate1.result**<br>**right source** → **notComplete.result** | `0, 1000` |
| `result` | Search **Make record** → **Add**; **Constructed record type → P.PreparationResult** first, then fill its fields | **complete source** → **complete.result**<br>**exitCode source** → **code.result**<br>**reason source** → **status.result**<br>**simulationRequired source** → **proceed0.result**<br>**status source** → **status.result** | `340, 1000` |

**Expected:** all **22 nodes** exist and every row's input controls have a
source. A red Unbound or Unresolved control still needs correction.

**Step 4 — Bind the public outputs and validate**

In the right inspector, scroll to **Public output bindings**. Set each named
output's source as follows:



| Public output control | Choose its source |
| --- | --- |
| **Output complete source** | **complete.result** |
| **Output proceed source** | **proceed0.result** |
| **Output result source** | **result.result** |
| **Output simulationRequired source** | **proceed0.result** |

Click **Validate composition**. Expect a notice beginning **Valid typed
composition**, with no validation issue list. This checks the graph's structure
and exact types; it does not by itself prove the mathematical result.



**Step 5 — Record the test status honestly**

This reference helper has **no supplied standalone definition case**. Do not
copy an observed output into Expected and call it independent verification.
You may enter a paper-derived helper example from the learning guide. Otherwise
record **structure validated; behavior awaiting parent tests**, then assemble
and test its calling public root ([C064](#component-c064)).

A zero-case test report is **Unverified**. Publishing this helper for parent
assembly does not change that status.


**Step 6 — Publish, export and stop this component lesson**

1. Click **File → Install bundle**. Expect **Exact bundle installed**.
2. Click **File → Export bundle**. Keep the downloaded JSON; optionally rename
   a saved copy to `C063-final-preparation-verdict.bundle.json`.
3. Record `C063 → practice.sdl.scheduling.project.final-preparation-verdict @ 1.0.0` and the actual exported root
   digest in your learning log. Do not copy the reference digest.
4. When a later table says **Add My C063**, search for your published display
   name and add that component. Do not import its bundle over the parent draft.

**Stop:** the required nodes, ports and output bindings are present; validation
succeeds; the helper is marked awaiting independent/parent tests; and your personal
bundle has been exported. Start the next component only after saving this one.

<a id="component-c064"></a>

### C064 · Finalize project preparation

Reference package: `sdl.scheduling.project.finalize` @ `1.0.0`

Reduces independently pinned per-core proofs and intervals; the coordinator supplies exactly one record of each type per assigned physical core.

Reference profile: `collections`. Exact Data contracts used: `P`, `A`.


**Step 1 — Open a blank calculation and name it**

1. In the full Calculation editor, click **File → New definition**. Keep an
   export of the previous component before replacing its draft.
2. Click **Contract → Definition identity & description**. Enter these values:

| Field | Enter |
| --- | --- |
| Namespaced ID | `practice.sdl.scheduling.project.finalize` |
| Exact version | `1.0.0` |
| Display name | `My C064 · Finalize project preparation` |
| Author | Your own name |
| License | `MIT` |
| Design level | Component |
| Description | Explain the purpose stated immediately above in your own words |

**Expected:** the editor title identifies your personal component. The reference
package identity above is only a lookup key, not the ID to publish over.

**Step 2 — Enable its types and add its ports**

1. Click **File** and scroll inside the command panel to **Structured data &
   contracts**. Expand it. Click **Enable structured data** if it is shown.
2. In **Installed data contract**, select and **Embed data contract** for: **P** = `sdl.scheduling.project @ 1.0.0`; **A** = `sdl.scheduling.project.preparation @ 1.0.0`.
3. Confirm those contract names appear below the picker.

Click **Structure → Typed interface**. For **each row** below, click the named
**Add input** or **Add output** button, set **Port name**, then select the exact
**Port type**. Use the alias table above to identify each exact record contract.

| Click | Set Port name | Select Port type |
| --- | --- | --- |
| **Public inputs → Add input** | `analyses` | `collection<P.Analysis>` |
| **Public inputs → Add input** | `intervals` | `collection<P.Interval>` |
| **Public outputs → Add output** | `result` | `P.PreparationResult` |
| **Public outputs → Add output** | `simulationRequired` | `boolean` |
| **Public outputs → Add output** | `complete` | `boolean` |
| **Public outputs → Add output** | `proceed` | `boolean` |

**Expected:** the interface lists **2 inputs** and **4 outputs** with the names
above. Fix missing/unresolved types before placing nodes.

**Step 3 — Place and configure every node**

1. Click **Behavior → Composition**. If needed, click **Show library** and
   **Show inspector**.
2. In **Execution limits**, select **Execution profile → Collection processing**.
3. Work down the next table in order. Search for the stated palette item and
   click its **Add** button. Select the newly placed node.
4. Set **Local node ID** to the first column exactly; click outside the field
   to apply it. Then follow that row's field/type/mode action and every input
   source instruction. X/Y coordinates are optional layout values.
5. For a Record field, bind its record input before choosing **Field to
   extract**. For Make record, choose **Constructed record type** before
   entering its field bindings.



| Set Local node ID | Click / configure | Set these input sources | Optional X, Y |
| --- | --- | --- | --- |
| `analyses` | Search **My C058** → **Add**; use [your C058](#component-c058); **Execution mode → Fold collection**; **Maximum iterations → 16**; **Iteration evidence → Summary only** | **value source** → **Typed literal**; enter [L055](#literal-l055) using the literal-entry instructions above<br>**values source** → **Input · analyses** | `0, 0` |
| `intervals` | Search **My C059** → **Add**; use [your C059](#component-c059); **Execution mode → Fold collection**; **Maximum iterations → 16**; **Iteration evidence → Summary only** | **value source** → **analyses.result**<br>**values source** → **Input · intervals** | `340, 0` |
| `analysisCount` | Search **Collection count** → **Add** | **values source** → **Input · analyses** | `680, 0` |
| `intervalCount` | Search **Collection count** → **Add** | **values source** → **Input · intervals** | `1020, 0` |
| `sameCount` | Search **Equal** → **Add** | **left source** → **analysisCount.result**<br>**right source** → **intervalCount.result** | `0, 200` |
| `nonempty` | Search **Less than** → **Add** | **left source** → **Typed literal**; integer `0`<br>**right source** → **analysisCount.result** | `340, 200` |
| `valid0` | Search **And** → **Add** | **left source** → **sameCount.result**<br>**right source** → **nonempty.result** | `680, 200` |
| `valid1` | Search **And** → **Add** | **left source** → **valid0.result**<br>**right source** → **analyses.completed** | `1020, 200` |
| `valid2` | Search **And** → **Add** | **left source** → **valid1.result**<br>**right source** → **intervals.completed** | `0, 400` |
| `structure` | Search **My C062** → **Add**; use [your C062](#component-c062); **Execution mode → Fold collection**; **Maximum iterations → 16**; **Iteration evidence → Summary only** | **analyses source** → **Input · analyses**<br>**count source** → **analysisCount.result**<br>**intervals source** → **Input · intervals**<br>**value source** → **Typed literal**; Boolean **true**<br>**values source** → **Input · analyses** | `340, 400` |
| `structurallyValid0` | Search **And** → **Add** | **left source** → **valid2.result**<br>**right source** → **structure.result** | `680, 400` |
| `structurallyValid1` | Search **And** → **Add** | **left source** → **structurallyValid0.result**<br>**right source** → **structure.completed** | `1020, 400` |
| `verdict` | Search **My C063** → **Add**; use [your C063](#component-c063); **Execution mode → Once** | **summary source** → **intervals.result**<br>**valid source** → **structurallyValid1.result** | `0, 600` |

**Expected:** all **13 nodes** exist and every row's input controls have a
source. A red Unbound or Unresolved control still needs correction.

**Step 4 — Bind the public outputs and validate**

In the right inspector, scroll to **Public output bindings**. Set each named
output's source as follows:



| Public output control | Choose its source |
| --- | --- |
| **Output complete source** | **verdict.complete** |
| **Output proceed source** | **verdict.proceed** |
| **Output result source** | **verdict.result** |
| **Output simulationRequired source** | **verdict.simulationRequired** |

Click **Validate composition**. Expect a notice beginning **Valid typed
composition**, with no validation issue list. This checks the graph's structure
and exact types; it does not by itself prove the mathematical result.



**Step 5 — Enter and run its 2 independent definition cases**

1. Click **Execution → Evaluate & test**.
2. Click **Add test case** for the first numbered case below. Set **Test name**
   to that case's title.
3. For each Input row, fill **Test input PORT**. For each Expected row, fill
   **Expected PORT**. Enter every declared field and preserve the exact record
   type; use the linked literal's field list for structured values.
4. Repeat **Add test case** for the remaining cases. **Selected test** lets you
   return to a case; the interface has no Duplicate test case button.
5. Click **Run definition tests**. Expect all **2 cases** to pass. Stop and
   inspect a failed output before installing this version.

The following values were supplied independently in the reference; they are
not copied from an evaluation of the graph you have just built.

Native definition cases (complete public inputs and expected outputs):

**1. Every core has a positive certificate**

| Direction | Port | Value |
| --- | --- | --- |
| Input | `analyses` | [L056](#literal-l056) |
| Input | `intervals` | [L057](#literal-l057) |
| Expected | `complete` | `true` |
| Expected | `proceed` | `false` |
| Expected | `result` | [L058](#literal-l058) |
| Expected | `simulationRequired` | `false` |


**2. A supported unfinished proof proceeds to simulation**

| Direction | Port | Value |
| --- | --- | --- |
| Input | `analyses` | [L059](#literal-l059) |
| Input | `intervals` | [L060](#literal-l060) |
| Expected | `complete` | `false` |
| Expected | `proceed` | `true` |
| Expected | `result` | [L061](#literal-l061) |
| Expected | `simulationRequired` | `true` |


**Step 6 — Publish, export and stop this component lesson**

1. Click **File → Install bundle**. Expect **Exact bundle installed**.
2. Click **File → Export bundle**. Keep the downloaded JSON; optionally rename
   a saved copy to `C064-finalize.bundle.json`.
3. Record `C064 → practice.sdl.scheduling.project.finalize @ 1.0.0` and the actual exported root
   digest in your learning log. Do not copy the reference digest.
4. When a later table says **Add My C064**, search for your published display
   name and add that component. Do not import its bundle over the parent draft.

**Stop:** the required nodes, ports and output bindings are present; validation
succeeds; all 2 supplied cases pass; and your personal
bundle has been exported. Start the next component only after saving this one.

<a id="component-c065"></a>

### C065 · range

Reference package: `sdl.scheduling.project.range` @ `1.0.0`

Inclusive scalar resource range.

Reference profile: `collections`. Exact Data contracts used: `P`.


**Step 1 — Open a blank calculation and name it**

1. In the full Calculation editor, click **File → New definition**. Keep an
   export of the previous component before replacing its draft.
2. Click **Contract → Definition identity & description**. Enter these values:

| Field | Enter |
| --- | --- |
| Namespaced ID | `practice.sdl.scheduling.project.range` |
| Exact version | `1.0.0` |
| Display name | `My C065 · range` |
| Author | Your own name |
| License | `MIT` |
| Design level | Component |
| Description | Explain the purpose stated immediately above in your own words |

**Expected:** the editor title identifies your personal component. The reference
package identity above is only a lookup key, not the ID to publish over.

**Step 2 — Enable its types and add its ports**

1. Click **File** and scroll inside the command panel to **Structured data &
   contracts**. Expand it. Click **Enable structured data** if it is shown.
2. In **Installed data contract**, select and **Embed data contract** for: **P** = `sdl.scheduling.project @ 1.0.0`.
3. Confirm those contract names appear below the picker.

Click **Structure → Typed interface**. For **each row** below, click the named
**Add input** or **Add output** button, set **Port name**, then select the exact
**Port type**. Use the alias table above to identify each exact record contract.

| Click | Set Port name | Select Port type |
| --- | --- | --- |
| **Public inputs → Add input** | `value` | `integer` |
| **Public inputs → Add input** | `lower` | `integer` |
| **Public inputs → Add input** | `upper` | `integer` |
| **Public outputs → Add output** | `valid` | `boolean` |

**Expected:** the interface lists **3 inputs** and **1 outputs** with the names
above. Fix missing/unresolved types before placing nodes.

**Step 3 — Place and configure every node**

1. Click **Behavior → Composition**. If needed, click **Show library** and
   **Show inspector**.
2. In **Execution limits**, select **Execution profile → Collection processing**.
3. Work down the next table in order. Search for the stated palette item and
   click its **Add** button. Select the newly placed node.
4. Set **Local node ID** to the first column exactly; click outside the field
   to apply it. Then follow that row's field/type/mode action and every input
   source instruction. X/Y coordinates are optional layout values.
5. For a Record field, bind its record input before choosing **Field to
   extract**. For Make record, choose **Constructed record type** before
   entering its field bindings.



| Set Local node ID | Click / configure | Set these input sources | Optional X, Y |
| --- | --- | --- | --- |
| `n1` | Search **Less or equal** → **Add** | **left source** → **Input · lower**<br>**right source** → **Input · value** | `0, 0` |
| `n2` | Search **Less or equal** → **Add** | **left source** → **Input · value**<br>**right source** → **Input · upper** | `340, 0` |
| `n3` | Search **And** → **Add** | **left source** → **n1.result**<br>**right source** → **n2.result** | `680, 0` |

**Expected:** all **3 nodes** exist and every row's input controls have a
source. A red Unbound or Unresolved control still needs correction.

**Step 4 — Bind the public outputs and validate**

In the right inspector, scroll to **Public output bindings**. Set each named
output's source as follows:



| Public output control | Choose its source |
| --- | --- |
| **Output valid source** | **n3.result** |

Click **Validate composition**. Expect a notice beginning **Valid typed
composition**, with no validation issue list. This checks the graph's structure
and exact types; it does not by itself prove the mathematical result.



**Step 5 — Record the test status honestly**

This reference helper has **no supplied standalone definition case**. Do not
copy an observed output into Expected and call it independent verification.
You may enter a paper-derived helper example from the learning guide. Otherwise
record **structure validated; behavior awaiting parent tests**, then assemble
and test its calling public root ([C085](#component-c085), [C101](#component-c101)).

A zero-case test report is **Unverified**. Publishing this helper for parent
assembly does not change that status.


**Step 6 — Publish, export and stop this component lesson**

1. Click **File → Install bundle**. Expect **Exact bundle installed**.
2. Click **File → Export bundle**. Keep the downloaded JSON; optionally rename
   a saved copy to `C065-range.bundle.json`.
3. Record `C065 → practice.sdl.scheduling.project.range @ 1.0.0` and the actual exported root
   digest in your learning log. Do not copy the reference digest.
4. When a later table says **Add My C065**, search for your published display
   name and add that component. Do not import its bundle over the parent draft.

**Stop:** the required nodes, ports and output bindings are present; validation
succeeds; the helper is marked awaiting independent/parent tests; and your personal
bundle has been exported. Start the next component only after saving this one.

<a id="component-c066"></a>

### C066 · valid-request

Reference package: `sdl.scheduling.project.valid-request` @ `1.0.0`

Validate the exact request and bounded core capacity.

Reference profile: `collections`. Exact Data contracts used: `P`.


**Step 1 — Open a blank calculation and name it**

1. In the full Calculation editor, click **File → New definition**. Keep an
   export of the previous component before replacing its draft.
2. Click **Contract → Definition identity & description**. Enter these values:

| Field | Enter |
| --- | --- |
| Namespaced ID | `practice.sdl.scheduling.project.valid-request` |
| Exact version | `1.0.0` |
| Display name | `My C066 · valid-request` |
| Author | Your own name |
| License | `MIT` |
| Design level | Component |
| Description | Explain the purpose stated immediately above in your own words |

**Expected:** the editor title identifies your personal component. The reference
package identity above is only a lookup key, not the ID to publish over.

**Step 2 — Enable its types and add its ports**

1. Click **File** and scroll inside the command panel to **Structured data &
   contracts**. Expand it. Click **Enable structured data** if it is shown.
2. In **Installed data contract**, select and **Embed data contract** for: **P** = `sdl.scheduling.project @ 1.0.0`.
3. Confirm those contract names appear below the picker.

Click **Structure → Typed interface**. For **each row** below, click the named
**Add input** or **Add output** button, set **Port name**, then select the exact
**Port type**. Use the alias table above to identify each exact record contract.

| Click | Set Port name | Select Port type |
| --- | --- | --- |
| **Public inputs → Add input** | `request` | `P.Request` |
| **Public outputs → Add output** | `valid` | `boolean` |

**Expected:** the interface lists **1 inputs** and **1 outputs** with the names
above. Fix missing/unresolved types before placing nodes.

**Step 3 — Place and configure every node**

1. Click **Behavior → Composition**. If needed, click **Show library** and
   **Show inspector**.
2. In **Execution limits**, select **Execution profile → Collection processing**.
3. Work down the next table in order. Search for the stated palette item and
   click its **Add** button. Select the newly placed node.
4. Set **Local node ID** to the first column exactly; click outside the field
   to apply it. Then follow that row's field/type/mode action and every input
   source instruction. X/Y coordinates are optional layout values.
5. For a Record field, bind its record input before choosing **Field to
   extract**. For Make record, choose **Constructed record type** before
   entering its field bindings.



| Set Local node ID | Click / configure | Set these input sources | Optional X, Y |
| --- | --- | --- | --- |
| `n1` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → algorithm** | **value source** → **Input · request** | `0, 0` |
| `n2` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → heuristic** | **value source** → **Input · request** | `340, 0` |
| `n3` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → sortOrder** | **value source** → **Input · request** | `680, 0` |
| `n4` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → coreCount** | **value source** → **Input · request** | `1020, 0` |
| `n5` | Search **Equal** → **Add** | **left source** → **n1.result**<br>**right source** → **Typed literal**; string `RM` | `0, 200` |
| `n6` | Search **Equal** → **Add** | **left source** → **n1.result**<br>**right source** → **Typed literal**; string `DM` | `340, 200` |
| `n7` | Search **Equal** → **Add** | **left source** → **n1.result**<br>**right source** → **Typed literal**; string `EDF` | `680, 200` |
| `n8` | Search **Or** → **Add** | **left source** → **n5.result**<br>**right source** → **n6.result** | `1020, 200` |
| `n9` | Search **Or** → **Add** | **left source** → **n8.result**<br>**right source** → **n7.result** | `0, 400` |
| `n10` | Search **Equal** → **Add** | **left source** → **n2.result**<br>**right source** → **Typed literal**; string `FF` | `340, 400` |
| `n11` | Search **Equal** → **Add** | **left source** → **n2.result**<br>**right source** → **Typed literal**; string `NF` | `680, 400` |
| `n12` | Search **Equal** → **Add** | **left source** → **n2.result**<br>**right source** → **Typed literal**; string `BF` | `1020, 400` |
| `n13` | Search **Equal** → **Add** | **left source** → **n2.result**<br>**right source** → **Typed literal**; string `WF` | `0, 600` |
| `n14` | Search **Or** → **Add** | **left source** → **n10.result**<br>**right source** → **n11.result** | `340, 600` |
| `n15` | Search **Or** → **Add** | **left source** → **n14.result**<br>**right source** → **n12.result** | `680, 600` |
| `n16` | Search **Or** → **Add** | **left source** → **n15.result**<br>**right source** → **n13.result** | `1020, 600` |
| `n17` | Search **Equal** → **Add** | **left source** → **n3.result**<br>**right source** → **Typed literal**; string `DU` | `0, 800` |
| `n18` | Search **Equal** → **Add** | **left source** → **n3.result**<br>**right source** → **Typed literal**; string `IU` | `340, 800` |
| `n19` | Search **Or** → **Add** | **left source** → **n17.result**<br>**right source** → **n18.result** | `680, 800` |
| `n20` | Search **My C065** → **Add**; use [your C065](#component-c065); **Execution mode → Once** | **lower source** → **Typed literal**; integer `1`<br>**upper source** → **Typed literal**; integer `9007199254740991`<br>**value source** → **n4.result** | `1020, 800` |
| `n21` | Search **And** → **Add** | **left source** → **n9.result**<br>**right source** → **n16.result** | `0, 1000` |
| `n22` | Search **And** → **Add** | **left source** → **n21.result**<br>**right source** → **n19.result** | `340, 1000` |
| `n23` | Search **And** → **Add** | **left source** → **n22.result**<br>**right source** → **n20.valid** | `680, 1000` |

**Expected:** all **23 nodes** exist and every row's input controls have a
source. A red Unbound or Unresolved control still needs correction.

**Step 4 — Bind the public outputs and validate**

In the right inspector, scroll to **Public output bindings**. Set each named
output's source as follows:



| Public output control | Choose its source |
| --- | --- |
| **Output valid source** | **n23.result** |

Click **Validate composition**. Expect a notice beginning **Valid typed
composition**, with no validation issue list. This checks the graph's structure
and exact types; it does not by itself prove the mathematical result.



**Step 5 — Record the test status honestly**

This reference helper has **no supplied standalone definition case**. Do not
copy an observed output into Expected and call it independent verification.
You may enter a paper-derived helper example from the learning guide. Otherwise
record **structure validated; behavior awaiting parent tests**, then assemble
and test its calling public root ([C085](#component-c085), [C101](#component-c101)).

A zero-case test report is **Unverified**. Publishing this helper for parent
assembly does not change that status.


**Step 6 — Publish, export and stop this component lesson**

1. Click **File → Install bundle**. Expect **Exact bundle installed**.
2. Click **File → Export bundle**. Keep the downloaded JSON; optionally rename
   a saved copy to `C066-valid-request.bundle.json`.
3. Record `C066 → practice.sdl.scheduling.project.valid-request @ 1.0.0` and the actual exported root
   digest in your learning log. Do not copy the reference digest.
4. When a later table says **Add My C066**, search for your published display
   name and add that component. Do not import its bundle over the parent draft.

**Stop:** the required nodes, ports and output bindings are present; validation
succeeds; the helper is marked awaiting independent/parent tests; and your personal
bundle has been exported. Start the next component only after saving this one.

<a id="component-c067"></a>

### C067 · valid-task

Reference package: `sdl.scheduling.project.valid-task` @ `1.0.0`

Assigned tasks allow offsets, zero work and arbitrary positive relative deadlines; capacities remain explicit.

Reference profile: `collections`. Exact Data contracts used: `P`.


**Step 1 — Open a blank calculation and name it**

1. In the full Calculation editor, click **File → New definition**. Keep an
   export of the previous component before replacing its draft.
2. Click **Contract → Definition identity & description**. Enter these values:

| Field | Enter |
| --- | --- |
| Namespaced ID | `practice.sdl.scheduling.project.valid-task` |
| Exact version | `1.0.0` |
| Display name | `My C067 · valid-task` |
| Author | Your own name |
| License | `MIT` |
| Design level | Component |
| Description | Explain the purpose stated immediately above in your own words |

**Expected:** the editor title identifies your personal component. The reference
package identity above is only a lookup key, not the ID to publish over.

**Step 2 — Enable its types and add its ports**

1. Click **File** and scroll inside the command panel to **Structured data &
   contracts**. Expand it. Click **Enable structured data** if it is shown.
2. In **Installed data contract**, select and **Embed data contract** for: **P** = `sdl.scheduling.project @ 1.0.0`.
3. Confirm those contract names appear below the picker.

Click **Structure → Typed interface**. For **each row** below, click the named
**Add input** or **Add output** button, set **Port name**, then select the exact
**Port type**. **P.Task** means the Task record from P, not a collection;
**collection&lt;P.Task&gt;** means its record collection.

| Click | Set Port name | Select Port type |
| --- | --- | --- |
| **Public inputs → Add input** | `task` | `P.Task` |
| **Public inputs → Add input** | `taskCount` | `integer` |
| **Public inputs → Add input** | `coreCount` | `integer` |
| **Public outputs → Add output** | `valid` | `boolean` |

**Expected:** the interface lists **3 inputs** and **1 outputs** with the names
above. Fix missing/unresolved types before placing nodes.

**Step 3 — Place and configure every node**

1. Click **Behavior → Composition**. If needed, click **Show library** and
   **Show inspector**.
2. In **Execution limits**, select **Execution profile → Collection processing**.
3. Work down the next table in order. Search for the stated palette item and
   click its **Add** button. Select the newly placed node.
4. Set **Local node ID** to the first column exactly; click outside the field
   to apply it. Then follow that row's field/type/mode action and every input
   source instruction. X/Y coordinates are optional layout values.
5. For a Record field, bind its record input before choosing **Field to
   extract**. For Make record, choose **Constructed record type** before
   entering its field bindings.



| Set Local node ID | Click / configure | Set these input sources | Optional X, Y |
| --- | --- | --- | --- |
| `n1` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → taskId** | **value source** → **Input · task** | `0, 0` |
| `n2` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → order** | **value source** → **Input · task** | `340, 0` |
| `n3` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → offset** | **value source** → **Input · task** | `680, 0` |
| `n4` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → wcet** | **value source** → **Input · task** | `1020, 0` |
| `n5` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → deadline** | **value source** → **Input · task** | `0, 200` |
| `n6` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → period** | **value source** → **Input · task** | `340, 200` |
| `n7` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → rank** | **value source** → **Input · task** | `680, 200` |
| `n8` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → coreId** | **value source** → **Input · task** | `1020, 200` |
| `n9` | Search **Equal** → **Add** | **left source** → **n1.result**<br>**right source** → **Typed literal**; string **empty text** | `0, 400` |
| `n10` | Search **Not** → **Add** | **value source** → **n9.result** | `340, 400` |
| `n11` | Search **My C065** → **Add**; use [your C065](#component-c065); **Execution mode → Once** | **lower source** → **Typed literal**; integer `1`<br>**upper source** → **Input · taskCount**<br>**value source** → **n2.result** | `680, 400` |
| `n12` | Search **My C065** → **Add**; use [your C065](#component-c065); **Execution mode → Once** | **lower source** → **Typed literal**; integer `0`<br>**upper source** → **Typed literal**; integer `1000000`<br>**value source** → **n3.result** | `1020, 400` |
| `n13` | Search **My C065** → **Add**; use [your C065](#component-c065); **Execution mode → Once** | **lower source** → **Typed literal**; integer `0`<br>**upper source** → **Typed literal**; integer `1000000`<br>**value source** → **n4.result** | `0, 600` |
| `n14` | Search **My C065** → **Add**; use [your C065](#component-c065); **Execution mode → Once** | **lower source** → **Typed literal**; integer `1`<br>**upper source** → **Typed literal**; integer `1000000`<br>**value source** → **n5.result** | `340, 600` |
| `n15` | Search **My C065** → **Add**; use [your C065](#component-c065); **Execution mode → Once** | **lower source** → **Typed literal**; integer `1`<br>**upper source** → **Typed literal**; integer `1000000`<br>**value source** → **n6.result** | `680, 600` |
| `n16` | Search **My C065** → **Add**; use [your C065](#component-c065); **Execution mode → Once** | **lower source** → **Typed literal**; integer `0`<br>**upper source** → **Input · taskCount**<br>**value source** → **n7.result** | `1020, 600` |
| `n17` | Search **My C065** → **Add**; use [your C065](#component-c065); **Execution mode → Once** | **lower source** → **Typed literal**; integer `1`<br>**upper source** → **Input · coreCount**<br>**value source** → **n8.result** | `0, 800` |
| `n18` | Search **And** → **Add** | **left source** → **n10.result**<br>**right source** → **n11.valid** | `340, 800` |
| `n19` | Search **And** → **Add** | **left source** → **n18.result**<br>**right source** → **n12.valid** | `680, 800` |
| `n20` | Search **And** → **Add** | **left source** → **n19.result**<br>**right source** → **n13.valid** | `1020, 800` |
| `n21` | Search **And** → **Add** | **left source** → **n20.result**<br>**right source** → **n14.valid** | `0, 1000` |
| `n22` | Search **And** → **Add** | **left source** → **n21.result**<br>**right source** → **n15.valid** | `340, 1000` |
| `n23` | Search **And** → **Add** | **left source** → **n22.result**<br>**right source** → **n16.valid** | `680, 1000` |
| `n24` | Search **And** → **Add** | **left source** → **n23.result**<br>**right source** → **n17.valid** | `1020, 1000` |

**Expected:** all **24 nodes** exist and every row's input controls have a
source. A red Unbound or Unresolved control still needs correction.

**Step 4 — Bind the public outputs and validate**

In the right inspector, scroll to **Public output bindings**. Set each named
output's source as follows:



| Public output control | Choose its source |
| --- | --- |
| **Output valid source** | **n24.result** |

Click **Validate composition**. Expect a notice beginning **Valid typed
composition**, with no validation issue list. This checks the graph's structure
and exact types; it does not by itself prove the mathematical result.



**Step 5 — Record the test status honestly**

This reference helper has **no supplied standalone definition case**. Do not
copy an observed output into Expected and call it independent verification.
You may enter a paper-derived helper example from the learning guide. Otherwise
record **structure validated; behavior awaiting parent tests**, then assemble
and test its calling public root ([C085](#component-c085), [C101](#component-c101)).

A zero-case test report is **Unverified**. Publishing this helper for parent
assembly does not change that status.


**Step 6 — Publish, export and stop this component lesson**

1. Click **File → Install bundle**. Expect **Exact bundle installed**.
2. Click **File → Export bundle**. Keep the downloaded JSON; optionally rename
   a saved copy to `C067-valid-task.bundle.json`.
3. Record `C067 → practice.sdl.scheduling.project.valid-task @ 1.0.0` and the actual exported root
   digest in your learning log. Do not copy the reference digest.
4. When a later table says **Add My C067**, search for your published display
   name and add that component. Do not import its bundle over the parent draft.

**Stop:** the required nodes, ports and output bindings are present; validation
succeeds; the helper is marked awaiting independent/parent tests; and your personal
bundle has been exported. Start the next component only after saving this one.

<a id="component-c068"></a>

### C068 · count-task-identity-step

Reference package: `sdl.scheduling.project.count-task-identity-step` @ `1.0.0`

Count tasks sharing either identity or immutable row order.

Reference profile: `collections`. Exact Data contracts used: `P`.


**Step 1 — Open a blank calculation and name it**

1. In the full Calculation editor, click **File → New definition**. Keep an
   export of the previous component before replacing its draft.
2. Click **Contract → Definition identity & description**. Enter these values:

| Field | Enter |
| --- | --- |
| Namespaced ID | `practice.sdl.scheduling.project.count-task-identity-step` |
| Exact version | `1.0.0` |
| Display name | `My C068 · count-task-identity-step` |
| Author | Your own name |
| License | `MIT` |
| Design level | Component |
| Description | Explain the purpose stated immediately above in your own words |

**Expected:** the editor title identifies your personal component. The reference
package identity above is only a lookup key, not the ID to publish over.

**Step 2 — Enable its types and add its ports**

1. Click **File** and scroll inside the command panel to **Structured data &
   contracts**. Expand it. Click **Enable structured data** if it is shown.
2. In **Installed data contract**, select and **Embed data contract** for: **P** = `sdl.scheduling.project @ 1.0.0`.
3. Confirm those contract names appear below the picker.

Click **Structure → Typed interface**. For **each row** below, click the named
**Add input** or **Add output** button, set **Port name**, then select the exact
**Port type**. **P.Task** means the Task record from P, not a collection;
**collection&lt;P.Task&gt;** means its record collection.

| Click | Set Port name | Select Port type |
| --- | --- | --- |
| **Public inputs → Add input** | `value` | `integer` |
| **Public inputs → Add input** | `item` | `P.Task` |
| **Public inputs → Add input** | `taskId` | `string` |
| **Public inputs → Add input** | `order` | `integer` |
| **Public outputs → Add output** | `value` | `integer` |

**Expected:** the interface lists **4 inputs** and **1 outputs** with the names
above. Fix missing/unresolved types before placing nodes.

**Step 3 — Place and configure every node**

1. Click **Behavior → Composition**. If needed, click **Show library** and
   **Show inspector**.
2. In **Execution limits**, select **Execution profile → Collection processing**.
3. Work down the next table in order. Search for the stated palette item and
   click its **Add** button. Select the newly placed node.
4. Set **Local node ID** to the first column exactly; click outside the field
   to apply it. Then follow that row's field/type/mode action and every input
   source instruction. X/Y coordinates are optional layout values.
5. For a Record field, bind its record input before choosing **Field to
   extract**. For Make record, choose **Constructed record type** before
   entering its field bindings.



| Set Local node ID | Click / configure | Set these input sources | Optional X, Y |
| --- | --- | --- | --- |
| `n1` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → taskId** | **value source** → **Input · item** | `0, 0` |
| `n2` | Search **Equal** → **Add** | **left source** → **n1.result**<br>**right source** → **Input · taskId** | `340, 0` |
| `n3` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → order** | **value source** → **Input · item** | `680, 0` |
| `n4` | Search **Equal** → **Add** | **left source** → **n3.result**<br>**right source** → **Input · order** | `1020, 0` |
| `n5` | Search **Or** → **Add** | **left source** → **n2.result**<br>**right source** → **n4.result** | `0, 200` |
| `n6` | Search **Select** → **Add** | **condition source** → **n5.result**<br>**falseValue source** → **Typed literal**; integer `0`<br>**trueValue source** → **Typed literal**; integer `1` | `340, 200` |
| `n7` | Search **Add** → **Add** | **left source** → **Input · value**<br>**right source** → **n6.result** | `680, 200` |

**Expected:** all **7 nodes** exist and every row's input controls have a
source. A red Unbound or Unresolved control still needs correction.

**Step 4 — Bind the public outputs and validate**

In the right inspector, scroll to **Public output bindings**. Set each named
output's source as follows:



| Public output control | Choose its source |
| --- | --- |
| **Output value source** | **n7.result** |

Click **Validate composition**. Expect a notice beginning **Valid typed
composition**, with no validation issue list. This checks the graph's structure
and exact types; it does not by itself prove the mathematical result.



**Step 5 — Record the test status honestly**

This reference helper has **no supplied standalone definition case**. Do not
copy an observed output into Expected and call it independent verification.
You may enter a paper-derived helper example from the learning guide. Otherwise
record **structure validated; behavior awaiting parent tests**, then assemble
and test its calling public root ([C085](#component-c085), [C101](#component-c101)).

A zero-case test report is **Unverified**. Publishing this helper for parent
assembly does not change that status.


**Step 6 — Publish, export and stop this component lesson**

1. Click **File → Install bundle**. Expect **Exact bundle installed**.
2. Click **File → Export bundle**. Keep the downloaded JSON; optionally rename
   a saved copy to `C068-count-task-identity-step.bundle.json`.
3. Record `C068 → practice.sdl.scheduling.project.count-task-identity-step @ 1.0.0` and the actual exported root
   digest in your learning log. Do not copy the reference digest.
4. When a later table says **Add My C068**, search for your published display
   name and add that component. Do not import its bundle over the parent draft.

**Stop:** the required nodes, ports and output bindings are present; validation
succeeds; the helper is marked awaiting independent/parent tests; and your personal
bundle has been exported. Start the next component only after saving this one.

<a id="component-c069"></a>

### C069 · valid-task-step

Reference package: `sdl.scheduling.project.valid-task-step` @ `1.0.0`

Preserve uniqueness and complete validation of all assigned tasks.

Reference profile: `collections`. Exact Data contracts used: `P`.


**Step 1 — Open a blank calculation and name it**

1. In the full Calculation editor, click **File → New definition**. Keep an
   export of the previous component before replacing its draft.
2. Click **Contract → Definition identity & description**. Enter these values:

| Field | Enter |
| --- | --- |
| Namespaced ID | `practice.sdl.scheduling.project.valid-task-step` |
| Exact version | `1.0.0` |
| Display name | `My C069 · valid-task-step` |
| Author | Your own name |
| License | `MIT` |
| Design level | Component |
| Description | Explain the purpose stated immediately above in your own words |

**Expected:** the editor title identifies your personal component. The reference
package identity above is only a lookup key, not the ID to publish over.

**Step 2 — Enable its types and add its ports**

1. Click **File** and scroll inside the command panel to **Structured data &
   contracts**. Expand it. Click **Enable structured data** if it is shown.
2. In **Installed data contract**, select and **Embed data contract** for: **P** = `sdl.scheduling.project @ 1.0.0`.
3. Confirm those contract names appear below the picker.

Click **Structure → Typed interface**. For **each row** below, click the named
**Add input** or **Add output** button, set **Port name**, then select the exact
**Port type**. **P.Task** means the Task record from P, not a collection;
**collection&lt;P.Task&gt;** means its record collection.

| Click | Set Port name | Select Port type |
| --- | --- | --- |
| **Public inputs → Add input** | `value` | `boolean` |
| **Public inputs → Add input** | `item` | `P.Task` |
| **Public inputs → Add input** | `tasks` | `collection<P.Task>` |
| **Public inputs → Add input** | `taskCount` | `integer` |
| **Public inputs → Add input** | `coreCount` | `integer` |
| **Public outputs → Add output** | `value` | `boolean` |

**Expected:** the interface lists **5 inputs** and **1 outputs** with the names
above. Fix missing/unresolved types before placing nodes.

**Step 3 — Place and configure every node**

1. Click **Behavior → Composition**. If needed, click **Show library** and
   **Show inspector**.
2. In **Execution limits**, select **Execution profile → Collection processing**.
3. Work down the next table in order. Search for the stated palette item and
   click its **Add** button. Select the newly placed node.
4. Set **Local node ID** to the first column exactly; click outside the field
   to apply it. Then follow that row's field/type/mode action and every input
   source instruction. X/Y coordinates are optional layout values.
5. For a Record field, bind its record input before choosing **Field to
   extract**. For Make record, choose **Constructed record type** before
   entering its field bindings.



| Set Local node ID | Click / configure | Set these input sources | Optional X, Y |
| --- | --- | --- | --- |
| `n1` | Search **My C067** → **Add**; use [your C067](#component-c067); **Execution mode → Once** | **coreCount source** → **Input · coreCount**<br>**task source** → **Input · item**<br>**taskCount source** → **Input · taskCount** | `0, 0` |
| `n2` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → taskId** | **value source** → **Input · item** | `340, 0` |
| `n3` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → order** | **value source** → **Input · item** | `680, 0` |
| `n4` | Search **My C068** → **Add**; use [your C068](#component-c068); **Execution mode → Fold collection**; **Maximum iterations → 16**; **Iteration evidence → Summary only** | **order source** → **n3.result**<br>**taskId source** → **n2.result**<br>**value source** → **Typed literal**; integer `0`<br>**values source** → **Input · tasks** | `1020, 0` |
| `n5` | Search **Equal** → **Add** | **left source** → **n4.result**<br>**right source** → **Typed literal**; integer `1` | `0, 200` |
| `n6` | Search **And** → **Add** | **left source** → **Input · value**<br>**right source** → **n1.valid** | `340, 200` |
| `n7` | Search **And** → **Add** | **left source** → **n6.result**<br>**right source** → **n4.completed** | `680, 200` |
| `n8` | Search **And** → **Add** | **left source** → **n7.result**<br>**right source** → **n5.result** | `1020, 200` |

**Expected:** all **8 nodes** exist and every row's input controls have a
source. A red Unbound or Unresolved control still needs correction.

**Step 4 — Bind the public outputs and validate**

In the right inspector, scroll to **Public output bindings**. Set each named
output's source as follows:



| Public output control | Choose its source |
| --- | --- |
| **Output value source** | **n8.result** |

Click **Validate composition**. Expect a notice beginning **Valid typed
composition**, with no validation issue list. This checks the graph's structure
and exact types; it does not by itself prove the mathematical result.



**Step 5 — Record the test status honestly**

This reference helper has **no supplied standalone definition case**. Do not
copy an observed output into Expected and call it independent verification.
You may enter a paper-derived helper example from the learning guide. Otherwise
record **structure validated; behavior awaiting parent tests**, then assemble
and test its calling public root ([C085](#component-c085), [C101](#component-c101)).

A zero-case test report is **Unverified**. Publishing this helper for parent
assembly does not change that status.


**Step 6 — Publish, export and stop this component lesson**

1. Click **File → Install bundle**. Expect **Exact bundle installed**.
2. Click **File → Export bundle**. Keep the downloaded JSON; optionally rename
   a saved copy to `C069-valid-task-step.bundle.json`.
3. Record `C069 → practice.sdl.scheduling.project.valid-task-step @ 1.0.0` and the actual exported root
   digest in your learning log. Do not copy the reference digest.
4. When a later table says **Add My C069**, search for your published display
   name and add that component. Do not import its bundle over the parent draft.

**Stop:** the required nodes, ports and output bindings are present; validation
succeeds; the helper is marked awaiting independent/parent tests; and your personal
bundle has been exported. Start the next component only after saving this one.

<a id="component-c070"></a>

### C070 · count-Core-step

Reference package: `sdl.scheduling.project.count-Core-step` @ `1.0.0`

Count an exact core identity.

Reference profile: `collections`. Exact Data contracts used: `P`.


**Step 1 — Open a blank calculation and name it**

1. In the full Calculation editor, click **File → New definition**. Keep an
   export of the previous component before replacing its draft.
2. Click **Contract → Definition identity & description**. Enter these values:

| Field | Enter |
| --- | --- |
| Namespaced ID | `practice.sdl.scheduling.project.count-Core-step` |
| Exact version | `1.0.0` |
| Display name | `My C070 · count-Core-step` |
| Author | Your own name |
| License | `MIT` |
| Design level | Component |
| Description | Explain the purpose stated immediately above in your own words |

**Expected:** the editor title identifies your personal component. The reference
package identity above is only a lookup key, not the ID to publish over.

**Step 2 — Enable its types and add its ports**

1. Click **File** and scroll inside the command panel to **Structured data &
   contracts**. Expand it. Click **Enable structured data** if it is shown.
2. In **Installed data contract**, select and **Embed data contract** for: **P** = `sdl.scheduling.project @ 1.0.0`.
3. Confirm those contract names appear below the picker.

Click **Structure → Typed interface**. For **each row** below, click the named
**Add input** or **Add output** button, set **Port name**, then select the exact
**Port type**. Use the alias table above to identify each exact record contract.

| Click | Set Port name | Select Port type |
| --- | --- | --- |
| **Public inputs → Add input** | `value` | `integer` |
| **Public inputs → Add input** | `item` | `P.Core` |
| **Public inputs → Add input** | `coreId` | `integer` |
| **Public outputs → Add output** | `value` | `integer` |

**Expected:** the interface lists **3 inputs** and **1 outputs** with the names
above. Fix missing/unresolved types before placing nodes.

**Step 3 — Place and configure every node**

1. Click **Behavior → Composition**. If needed, click **Show library** and
   **Show inspector**.
2. In **Execution limits**, select **Execution profile → Collection processing**.
3. Work down the next table in order. Search for the stated palette item and
   click its **Add** button. Select the newly placed node.
4. Set **Local node ID** to the first column exactly; click outside the field
   to apply it. Then follow that row's field/type/mode action and every input
   source instruction. X/Y coordinates are optional layout values.
5. For a Record field, bind its record input before choosing **Field to
   extract**. For Make record, choose **Constructed record type** before
   entering its field bindings.



| Set Local node ID | Click / configure | Set these input sources | Optional X, Y |
| --- | --- | --- | --- |
| `n1` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → coreId** | **value source** → **Input · item** | `0, 0` |
| `n2` | Search **Equal** → **Add** | **left source** → **n1.result**<br>**right source** → **Input · coreId** | `340, 0` |
| `n3` | Search **Select** → **Add** | **condition source** → **n2.result**<br>**falseValue source** → **Typed literal**; integer `0`<br>**trueValue source** → **Typed literal**; integer `1` | `680, 0` |
| `n4` | Search **Add** → **Add** | **left source** → **Input · value**<br>**right source** → **n3.result** | `1020, 0` |

**Expected:** all **4 nodes** exist and every row's input controls have a
source. A red Unbound or Unresolved control still needs correction.

**Step 4 — Bind the public outputs and validate**

In the right inspector, scroll to **Public output bindings**. Set each named
output's source as follows:



| Public output control | Choose its source |
| --- | --- |
| **Output value source** | **n4.result** |

Click **Validate composition**. Expect a notice beginning **Valid typed
composition**, with no validation issue list. This checks the graph's structure
and exact types; it does not by itself prove the mathematical result.



**Step 5 — Record the test status honestly**

This reference helper has **no supplied standalone definition case**. Do not
copy an observed output into Expected and call it independent verification.
You may enter a paper-derived helper example from the learning guide. Otherwise
record **structure validated; behavior awaiting parent tests**, then assemble
and test its calling public root ([C085](#component-c085), [C101](#component-c101)).

A zero-case test report is **Unverified**. Publishing this helper for parent
assembly does not change that status.


**Step 6 — Publish, export and stop this component lesson**

1. Click **File → Install bundle**. Expect **Exact bundle installed**.
2. Click **File → Export bundle**. Keep the downloaded JSON; optionally rename
   a saved copy to `C070-count-Core-step.bundle.json`.
3. Record `C070 → practice.sdl.scheduling.project.count-Core-step @ 1.0.0` and the actual exported root
   digest in your learning log. Do not copy the reference digest.
4. When a later table says **Add My C070**, search for your published display
   name and add that component. Do not import its bundle over the parent draft.

**Stop:** the required nodes, ports and output bindings are present; validation
succeeds; the helper is marked awaiting independent/parent tests; and your personal
bundle has been exported. Start the next component only after saving this one.

<a id="component-c071"></a>

### C071 · valid-core-step

Reference package: `sdl.scheduling.project.valid-core-step` @ `1.0.0`

Cores are a complete unique range with nonnegative exact loads.

Reference profile: `collections`. Exact Data contracts used: `P`.


**Step 1 — Open a blank calculation and name it**

1. In the full Calculation editor, click **File → New definition**. Keep an
   export of the previous component before replacing its draft.
2. Click **Contract → Definition identity & description**. Enter these values:

| Field | Enter |
| --- | --- |
| Namespaced ID | `practice.sdl.scheduling.project.valid-core-step` |
| Exact version | `1.0.0` |
| Display name | `My C071 · valid-core-step` |
| Author | Your own name |
| License | `MIT` |
| Design level | Component |
| Description | Explain the purpose stated immediately above in your own words |

**Expected:** the editor title identifies your personal component. The reference
package identity above is only a lookup key, not the ID to publish over.

**Step 2 — Enable its types and add its ports**

1. Click **File** and scroll inside the command panel to **Structured data &
   contracts**. Expand it. Click **Enable structured data** if it is shown.
2. In **Installed data contract**, select and **Embed data contract** for: **P** = `sdl.scheduling.project @ 1.0.0`.
3. Confirm those contract names appear below the picker.

Click **Structure → Typed interface**. For **each row** below, click the named
**Add input** or **Add output** button, set **Port name**, then select the exact
**Port type**. Use the alias table above to identify each exact record contract.

| Click | Set Port name | Select Port type |
| --- | --- | --- |
| **Public inputs → Add input** | `value` | `boolean` |
| **Public inputs → Add input** | `item` | `P.Core` |
| **Public inputs → Add input** | `cores` | `collection<P.Core>` |
| **Public inputs → Add input** | `coreCount` | `integer` |
| **Public outputs → Add output** | `value` | `boolean` |

**Expected:** the interface lists **4 inputs** and **1 outputs** with the names
above. Fix missing/unresolved types before placing nodes.

**Step 3 — Place and configure every node**

1. Click **Behavior → Composition**. If needed, click **Show library** and
   **Show inspector**.
2. In **Execution limits**, select **Execution profile → Collection processing**.
3. Work down the next table in order. Search for the stated palette item and
   click its **Add** button. Select the newly placed node.
4. Set **Local node ID** to the first column exactly; click outside the field
   to apply it. Then follow that row's field/type/mode action and every input
   source instruction. X/Y coordinates are optional layout values.
5. For a Record field, bind its record input before choosing **Field to
   extract**. For Make record, choose **Constructed record type** before
   entering its field bindings.



| Set Local node ID | Click / configure | Set these input sources | Optional X, Y |
| --- | --- | --- | --- |
| `n1` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → coreId** | **value source** → **Input · item** | `0, 0` |
| `n2` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → loadUnits** | **value source** → **Input · item** | `340, 0` |
| `n3` | Search **My C070** → **Add**; use [your C070](#component-c070); **Execution mode → Fold collection**; **Maximum iterations → 16**; **Iteration evidence → Summary only** | **coreId source** → **n1.result**<br>**value source** → **Typed literal**; integer `0`<br>**values source** → **Input · cores** | `680, 0` |
| `n4` | Search **My C065** → **Add**; use [your C065](#component-c065); **Execution mode → Once** | **lower source** → **Typed literal**; integer `1`<br>**upper source** → **Input · coreCount**<br>**value source** → **n1.result** | `1020, 0` |
| `n5` | Search **My C065** → **Add**; use [your C065](#component-c065); **Execution mode → Once** | **lower source** → **Typed literal**; integer `0`<br>**upper source** → **Typed literal**; integer `9007199254740991`<br>**value source** → **n2.result** | `0, 200` |
| `n6` | Search **Equal** → **Add** | **left source** → **n3.result**<br>**right source** → **Typed literal**; integer `1` | `340, 200` |
| `n7` | Search **And** → **Add** | **left source** → **Input · value**<br>**right source** → **n4.valid** | `680, 200` |
| `n8` | Search **And** → **Add** | **left source** → **n7.result**<br>**right source** → **n5.valid** | `1020, 200` |
| `n9` | Search **And** → **Add** | **left source** → **n8.result**<br>**right source** → **n3.completed** | `0, 400` |
| `n10` | Search **And** → **Add** | **left source** → **n9.result**<br>**right source** → **n6.result** | `340, 400` |

**Expected:** all **10 nodes** exist and every row's input controls have a
source. A red Unbound or Unresolved control still needs correction.

**Step 4 — Bind the public outputs and validate**

In the right inspector, scroll to **Public output bindings**. Set each named
output's source as follows:



| Public output control | Choose its source |
| --- | --- |
| **Output value source** | **n10.result** |

Click **Validate composition**. Expect a notice beginning **Valid typed
composition**, with no validation issue list. This checks the graph's structure
and exact types; it does not by itself prove the mathematical result.



**Step 5 — Record the test status honestly**

This reference helper has **no supplied standalone definition case**. Do not
copy an observed output into Expected and call it independent verification.
You may enter a paper-derived helper example from the learning guide. Otherwise
record **structure validated; behavior awaiting parent tests**, then assemble
and test its calling public root ([C085](#component-c085), [C101](#component-c101)).

A zero-case test report is **Unverified**. Publishing this helper for parent
assembly does not change that status.


**Step 6 — Publish, export and stop this component lesson**

1. Click **File → Install bundle**. Expect **Exact bundle installed**.
2. Click **File → Export bundle**. Keep the downloaded JSON; optionally rename
   a saved copy to `C071-valid-core-step.bundle.json`.
3. Record `C071 → practice.sdl.scheduling.project.valid-core-step @ 1.0.0` and the actual exported root
   digest in your learning log. Do not copy the reference digest.
4. When a later table says **Add My C071**, search for your published display
   name and add that component. Do not import its bundle over the parent draft.

**Stop:** the required nodes, ports and output bindings are present; validation
succeeds; the helper is marked awaiting independent/parent tests; and your personal
bundle has been exported. Start the next component only after saving this one.

<a id="component-c072"></a>

### C072 · valid-interval-method

Reference package: `sdl.scheduling.project.valid-interval-method` @ `1.0.0`

Explicit theorem names and diagnostic bounds cannot silently exchange roles.

Reference profile: `collections`. Exact Data contracts used: `P`.


**Step 1 — Open a blank calculation and name it**

1. In the full Calculation editor, click **File → New definition**. Keep an
   export of the previous component before replacing its draft.
2. Click **Contract → Definition identity & description**. Enter these values:

| Field | Enter |
| --- | --- |
| Namespaced ID | `practice.sdl.scheduling.project.valid-interval-method` |
| Exact version | `1.0.0` |
| Display name | `My C072 · valid-interval-method` |
| Author | Your own name |
| License | `MIT` |
| Design level | Component |
| Description | Explain the purpose stated immediately above in your own words |

**Expected:** the editor title identifies your personal component. The reference
package identity above is only a lookup key, not the ID to publish over.

**Step 2 — Enable its types and add its ports**

1. Click **File** and scroll inside the command panel to **Structured data &
   contracts**. Expand it. Click **Enable structured data** if it is shown.
2. In **Installed data contract**, select and **Embed data contract** for: **P** = `sdl.scheduling.project @ 1.0.0`.
3. Confirm those contract names appear below the picker.

Click **Structure → Typed interface**. For **each row** below, click the named
**Add input** or **Add output** button, set **Port name**, then select the exact
**Port type**. Use the alias table above to identify each exact record contract.

| Click | Set Port name | Select Port type |
| --- | --- | --- |
| **Public inputs → Add input** | `method` | `string` |
| **Public inputs → Add input** | `requiresSimulation` | `boolean` |
| **Public outputs → Add output** | `valid` | `boolean` |

**Expected:** the interface lists **2 inputs** and **1 outputs** with the names
above. Fix missing/unresolved types before placing nodes.

**Step 3 — Place and configure every node**

1. Click **Behavior → Composition**. If needed, click **Show library** and
   **Show inspector**.
2. In **Execution limits**, select **Execution profile → Collection processing**.
3. Work down the next table in order. Search for the stated palette item and
   click its **Add** button. Select the newly placed node.
4. Set **Local node ID** to the first column exactly; click outside the field
   to apply it. Then follow that row's field/type/mode action and every input
   source instruction. X/Y coordinates are optional layout values.
5. For a Record field, bind its record input before choosing **Field to
   extract**. For Make record, choose **Constructed record type** before
   entering its field bindings.



| Set Local node ID | Click / configure | Set these input sources | Optional X, Y |
| --- | --- | --- | --- |
| `n1` | Search **Equal** → **Add** | **left source** → **Input · method**<br>**right source** → **Typed literal**; string `ftp_synchronous_deadline` | `0, 0` |
| `n2` | Search **Equal** → **Add** | **left source** → **Input · method**<br>**right source** → **Typed literal**; string `synchronous_busy_period` | `340, 0` |
| `n3` | Search **Equal** → **Add** | **left source** → **Input · method**<br>**right source** → **Typed literal**; string `ftp_asynchronous_periodic` | `680, 0` |
| `n4` | Search **Equal** → **Add** | **left source** → **Input · method**<br>**right source** → **Typed literal**; string `edf_asynchronous_periodic` | `1020, 0` |
| `n5` | Search **Equal** → **Add** | **left source** → **Input · method**<br>**right source** → **Typed literal**; string `bounded_demonstration` | `0, 200` |
| `n6` | Search **Equal** → **Add** | **left source** → **Input · method**<br>**right source** → **Typed literal**; string `analytical_certificate` | `340, 200` |
| `n7` | Search **Equal** → **Add** | **left source** → **Input · method**<br>**right source** → **Typed literal**; string `analytical_empty` | `680, 200` |
| `n8` | Search **Equal** → **Add** | **left source** → **Input · method**<br>**right source** → **Typed literal**; string `analytical_zero_work` | `1020, 200` |
| `n9` | Search **Equal** → **Add** | **left source** → **Input · method**<br>**right source** → **Typed literal**; string `analytical_edf_utilization` | `0, 400` |
| `n10` | Search **Equal** → **Add** | **left source** → **Input · method**<br>**right source** → **Typed literal**; string `analytical_response_time` | `340, 400` |
| `n11` | Search **Equal** → **Add** | **left source** → **Input · method**<br>**right source** → **Typed literal**; string `response_time_synchronous` | `680, 400` |
| `n12` | Search **Equal** → **Add** | **left source** → **Input · method**<br>**right source** → **Typed literal**; string `response_time_envelope` | `1020, 400` |
| `n13` | Search **Equal** → **Add** | **left source** → **Input · method**<br>**right source** → **Typed literal**; string `edf_implicit_utilization` | `0, 600` |
| `n14` | Search **Equal** → **Add** | **left source** → **Input · method**<br>**right source** → **Typed literal**; string `zero_work` | `340, 600` |
| `n15` | Search **Equal** → **Add** | **left source** → **Input · method**<br>**right source** → **Typed literal**; string `tighter_deadline_dm_envelope_edf_optimality` | `680, 600` |
| `n16` | Search **Or** → **Add** | **left source** → **n1.result**<br>**right source** → **n2.result** | `1020, 600` |
| `n17` | Search **Or** → **Add** | **left source** → **n16.result**<br>**right source** → **n3.result** | `0, 800` |
| `n18` | Search **Or** → **Add** | **left source** → **n17.result**<br>**right source** → **n4.result** | `340, 800` |
| `n19` | Search **Or** → **Add** | **left source** → **n18.result**<br>**right source** → **n5.result** | `680, 800` |
| `n20` | Search **Or** → **Add** | **left source** → **n6.result**<br>**right source** → **n7.result** | `1020, 800` |
| `n21` | Search **Or** → **Add** | **left source** → **n20.result**<br>**right source** → **n8.result** | `0, 1000` |
| `n22` | Search **Or** → **Add** | **left source** → **n21.result**<br>**right source** → **n9.result** | `340, 1000` |
| `n23` | Search **Or** → **Add** | **left source** → **n22.result**<br>**right source** → **n10.result** | `680, 1000` |
| `n24` | Search **Or** → **Add** | **left source** → **n23.result**<br>**right source** → **n11.result** | `1020, 1000` |
| `n25` | Search **Or** → **Add** | **left source** → **n24.result**<br>**right source** → **n12.result** | `0, 1200` |
| `n26` | Search **Or** → **Add** | **left source** → **n25.result**<br>**right source** → **n13.result** | `340, 1200` |
| `n27` | Search **Or** → **Add** | **left source** → **n26.result**<br>**right source** → **n14.result** | `680, 1200` |
| `n28` | Search **Or** → **Add** | **left source** → **n27.result**<br>**right source** → **n15.result** | `1020, 1200` |
| `n29` | Search **Select** → **Add** | **condition source** → **Input · requiresSimulation**<br>**falseValue source** → **n28.result**<br>**trueValue source** → **n19.result** | `0, 1400` |

**Expected:** all **29 nodes** exist and every row's input controls have a
source. A red Unbound or Unresolved control still needs correction.

**Step 4 — Bind the public outputs and validate**

In the right inspector, scroll to **Public output bindings**. Set each named
output's source as follows:



| Public output control | Choose its source |
| --- | --- |
| **Output valid source** | **n29.result** |

Click **Validate composition**. Expect a notice beginning **Valid typed
composition**, with no validation issue list. This checks the graph's structure
and exact types; it does not by itself prove the mathematical result.



**Step 5 — Record the test status honestly**

This reference helper has **no supplied standalone definition case**. Do not
copy an observed output into Expected and call it independent verification.
You may enter a paper-derived helper example from the learning guide. Otherwise
record **structure validated; behavior awaiting parent tests**, then assemble
and test its calling public root ([C085](#component-c085), [C101](#component-c101)).

A zero-case test report is **Unverified**. Publishing this helper for parent
assembly does not change that status.


**Step 6 — Publish, export and stop this component lesson**

1. Click **File → Install bundle**. Expect **Exact bundle installed**.
2. Click **File → Export bundle**. Keep the downloaded JSON; optionally rename
   a saved copy to `C072-valid-interval-method.bundle.json`.
3. Record `C072 → practice.sdl.scheduling.project.valid-interval-method @ 1.0.0` and the actual exported root
   digest in your learning log. Do not copy the reference digest.
4. When a later table says **Add My C072**, search for your published display
   name and add that component. Do not import its bundle over the parent draft.

**Stop:** the required nodes, ports and output bindings are present; validation
succeeds; the helper is marked awaiting independent/parent tests; and your personal
bundle has been exported. Start the next component only after saving this one.

<a id="component-c073"></a>

### C073 · count-Interval-step

Reference package: `sdl.scheduling.project.count-Interval-step` @ `1.0.0`

Count an exact core identity.

Reference profile: `collections`. Exact Data contracts used: `P`.


**Step 1 — Open a blank calculation and name it**

1. In the full Calculation editor, click **File → New definition**. Keep an
   export of the previous component before replacing its draft.
2. Click **Contract → Definition identity & description**. Enter these values:

| Field | Enter |
| --- | --- |
| Namespaced ID | `practice.sdl.scheduling.project.count-Interval-step` |
| Exact version | `1.0.0` |
| Display name | `My C073 · count-Interval-step` |
| Author | Your own name |
| License | `MIT` |
| Design level | Component |
| Description | Explain the purpose stated immediately above in your own words |

**Expected:** the editor title identifies your personal component. The reference
package identity above is only a lookup key, not the ID to publish over.

**Step 2 — Enable its types and add its ports**

1. Click **File** and scroll inside the command panel to **Structured data &
   contracts**. Expand it. Click **Enable structured data** if it is shown.
2. In **Installed data contract**, select and **Embed data contract** for: **P** = `sdl.scheduling.project @ 1.0.0`.
3. Confirm those contract names appear below the picker.

Click **Structure → Typed interface**. For **each row** below, click the named
**Add input** or **Add output** button, set **Port name**, then select the exact
**Port type**. Use the alias table above to identify each exact record contract.

| Click | Set Port name | Select Port type |
| --- | --- | --- |
| **Public inputs → Add input** | `value` | `integer` |
| **Public inputs → Add input** | `item` | `P.Interval` |
| **Public inputs → Add input** | `coreId` | `integer` |
| **Public outputs → Add output** | `value` | `integer` |

**Expected:** the interface lists **3 inputs** and **1 outputs** with the names
above. Fix missing/unresolved types before placing nodes.

**Step 3 — Place and configure every node**

1. Click **Behavior → Composition**. If needed, click **Show library** and
   **Show inspector**.
2. In **Execution limits**, select **Execution profile → Collection processing**.
3. Work down the next table in order. Search for the stated palette item and
   click its **Add** button. Select the newly placed node.
4. Set **Local node ID** to the first column exactly; click outside the field
   to apply it. Then follow that row's field/type/mode action and every input
   source instruction. X/Y coordinates are optional layout values.
5. For a Record field, bind its record input before choosing **Field to
   extract**. For Make record, choose **Constructed record type** before
   entering its field bindings.



| Set Local node ID | Click / configure | Set these input sources | Optional X, Y |
| --- | --- | --- | --- |
| `n1` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → coreId** | **value source** → **Input · item** | `0, 0` |
| `n2` | Search **Equal** → **Add** | **left source** → **n1.result**<br>**right source** → **Input · coreId** | `340, 0` |
| `n3` | Search **Select** → **Add** | **condition source** → **n2.result**<br>**falseValue source** → **Typed literal**; integer `0`<br>**trueValue source** → **Typed literal**; integer `1` | `680, 0` |
| `n4` | Search **Add** → **Add** | **left source** → **Input · value**<br>**right source** → **n3.result** | `1020, 0` |

**Expected:** all **4 nodes** exist and every row's input controls have a
source. A red Unbound or Unresolved control still needs correction.

**Step 4 — Bind the public outputs and validate**

In the right inspector, scroll to **Public output bindings**. Set each named
output's source as follows:



| Public output control | Choose its source |
| --- | --- |
| **Output value source** | **n4.result** |

Click **Validate composition**. Expect a notice beginning **Valid typed
composition**, with no validation issue list. This checks the graph's structure
and exact types; it does not by itself prove the mathematical result.



**Step 5 — Record the test status honestly**

This reference helper has **no supplied standalone definition case**. Do not
copy an observed output into Expected and call it independent verification.
You may enter a paper-derived helper example from the learning guide. Otherwise
record **structure validated; behavior awaiting parent tests**, then assemble
and test its calling public root ([C085](#component-c085), [C101](#component-c101)).

A zero-case test report is **Unverified**. Publishing this helper for parent
assembly does not change that status.


**Step 6 — Publish, export and stop this component lesson**

1. Click **File → Install bundle**. Expect **Exact bundle installed**.
2. Click **File → Export bundle**. Keep the downloaded JSON; optionally rename
   a saved copy to `C073-count-Interval-step.bundle.json`.
3. Record `C073 → practice.sdl.scheduling.project.count-Interval-step @ 1.0.0` and the actual exported root
   digest in your learning log. Do not copy the reference digest.
4. When a later table says **Add My C073**, search for your published display
   name and add that component. Do not import its bundle over the parent draft.

**Stop:** the required nodes, ports and output bindings are present; validation
succeeds; the helper is marked awaiting independent/parent tests; and your personal
bundle has been exported. Start the next component only after saving this one.

<a id="component-c074"></a>

### C074 · valid-interval-step

Reference package: `sdl.scheduling.project.valid-interval-step` @ `1.0.0`

Every core has a complete supported interval or analytical certificate; incomplete preparation cannot execute.

Reference profile: `collections`. Exact Data contracts used: `P`.


**Step 1 — Open a blank calculation and name it**

1. In the full Calculation editor, click **File → New definition**. Keep an
   export of the previous component before replacing its draft.
2. Click **Contract → Definition identity & description**. Enter these values:

| Field | Enter |
| --- | --- |
| Namespaced ID | `practice.sdl.scheduling.project.valid-interval-step` |
| Exact version | `1.0.0` |
| Display name | `My C074 · valid-interval-step` |
| Author | Your own name |
| License | `MIT` |
| Design level | Component |
| Description | Explain the purpose stated immediately above in your own words |

**Expected:** the editor title identifies your personal component. The reference
package identity above is only a lookup key, not the ID to publish over.

**Step 2 — Enable its types and add its ports**

1. Click **File** and scroll inside the command panel to **Structured data &
   contracts**. Expand it. Click **Enable structured data** if it is shown.
2. In **Installed data contract**, select and **Embed data contract** for: **P** = `sdl.scheduling.project @ 1.0.0`.
3. Confirm those contract names appear below the picker.

Click **Structure → Typed interface**. For **each row** below, click the named
**Add input** or **Add output** button, set **Port name**, then select the exact
**Port type**. Use the alias table above to identify each exact record contract.

| Click | Set Port name | Select Port type |
| --- | --- | --- |
| **Public inputs → Add input** | `value` | `boolean` |
| **Public inputs → Add input** | `item` | `P.Interval` |
| **Public inputs → Add input** | `intervals` | `collection<P.Interval>` |
| **Public inputs → Add input** | `coreCount` | `integer` |
| **Public outputs → Add output** | `value` | `boolean` |

**Expected:** the interface lists **4 inputs** and **1 outputs** with the names
above. Fix missing/unresolved types before placing nodes.

**Step 3 — Place and configure every node**

1. Click **Behavior → Composition**. If needed, click **Show library** and
   **Show inspector**.
2. In **Execution limits**, select **Execution profile → Collection processing**.
3. Work down the next table in order. Search for the stated palette item and
   click its **Add** button. Select the newly placed node.
4. Set **Local node ID** to the first column exactly; click outside the field
   to apply it. Then follow that row's field/type/mode action and every input
   source instruction. X/Y coordinates are optional layout values.
5. For a Record field, bind its record input before choosing **Field to
   extract**. For Make record, choose **Constructed record type** before
   entering its field bindings.



| Set Local node ID | Click / configure | Set these input sources | Optional X, Y |
| --- | --- | --- | --- |
| `n1` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → coreId** | **value source** → **Input · item** | `0, 0` |
| `n2` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → start** | **value source** → **Input · item** | `340, 0` |
| `n3` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → end** | **value source** → **Input · item** | `680, 0` |
| `n4` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → origin** | **value source** → **Input · item** | `1020, 0` |
| `n5` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → method** | **value source** → **Input · item** | `0, 200` |
| `n6` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → requiresSimulation** | **value source** → **Input · item** | `340, 200` |
| `n7` | Search **My C072** → **Add**; use [your C072](#component-c072); **Execution mode → Once** | **method source** → **n5.result**<br>**requiresSimulation source** → **n6.result** | `680, 200` |
| `n8` | Search **My C073** → **Add**; use [your C073](#component-c073); **Execution mode → Fold collection**; **Maximum iterations → 16**; **Iteration evidence → Summary only** | **coreId source** → **n1.result**<br>**value source** → **Typed literal**; integer `0`<br>**values source** → **Input · intervals** | `1020, 200` |
| `n9` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → supported** | **value source** → **Input · item** | `0, 400` |
| `n10` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → complete** | **value source** → **Input · item** | `340, 400` |
| `n11` | Search **My C065** → **Add**; use [your C065](#component-c065); **Execution mode → Once** | **lower source** → **Typed literal**; integer `1`<br>**upper source** → **Input · coreCount**<br>**value source** → **n1.result** | `680, 400` |
| `n12` | Search **My C065** → **Add**; use [your C065](#component-c065); **Execution mode → Once** | **lower source** → **Typed literal**; integer `0`<br>**upper source** → **Typed literal**; integer `9007199253740991`<br>**value source** → **n2.result** | `1020, 400` |
| `n13` | Search **My C065** → **Add**; use [your C065](#component-c065); **Execution mode → Once** | **lower source** → **Typed literal**; integer `0`<br>**upper source** → **Typed literal**; integer `9007199253740991`<br>**value source** → **n3.result** | `0, 600` |
| `n14` | Search **My C065** → **Add**; use [your C065](#component-c065); **Execution mode → Once** | **lower source** → **Typed literal**; integer `0`<br>**upper source** → **Typed literal**; integer `1000000`<br>**value source** → **n4.result** | `340, 600` |
| `n15` | Search **Less or equal** → **Add** | **left source** → **n2.result**<br>**right source** → **n3.result** | `680, 600` |
| `n16` | Search **Equal** → **Add** | **left source** → **n8.result**<br>**right source** → **Typed literal**; integer `1` | `1020, 600` |
| `n17` | Search **And** → **Add** | **left source** → **Input · value**<br>**right source** → **n9.result** | `0, 800` |
| `n18` | Search **And** → **Add** | **left source** → **n17.result**<br>**right source** → **n10.result** | `340, 800` |
| `n19` | Search **And** → **Add** | **left source** → **n18.result**<br>**right source** → **n11.valid** | `680, 800` |
| `n20` | Search **And** → **Add** | **left source** → **n19.result**<br>**right source** → **n12.valid** | `1020, 800` |
| `n21` | Search **And** → **Add** | **left source** → **n20.result**<br>**right source** → **n13.valid** | `0, 1000` |
| `n22` | Search **And** → **Add** | **left source** → **n21.result**<br>**right source** → **n14.valid** | `340, 1000` |
| `n23` | Search **And** → **Add** | **left source** → **n22.result**<br>**right source** → **n15.result** | `680, 1000` |
| `n24` | Search **And** → **Add** | **left source** → **n23.result**<br>**right source** → **n7.valid** | `1020, 1000` |
| `n25` | Search **And** → **Add** | **left source** → **n24.result**<br>**right source** → **n8.completed** | `0, 1200` |
| `n26` | Search **And** → **Add** | **left source** → **n25.result**<br>**right source** → **n16.result** | `340, 1200` |

**Expected:** all **26 nodes** exist and every row's input controls have a
source. A red Unbound or Unresolved control still needs correction.

**Step 4 — Bind the public outputs and validate**

In the right inspector, scroll to **Public output bindings**. Set each named
output's source as follows:



| Public output control | Choose its source |
| --- | --- |
| **Output value source** | **n26.result** |

Click **Validate composition**. Expect a notice beginning **Valid typed
composition**, with no validation issue list. This checks the graph's structure
and exact types; it does not by itself prove the mathematical result.



**Step 5 — Record the test status honestly**

This reference helper has **no supplied standalone definition case**. Do not
copy an observed output into Expected and call it independent verification.
You may enter a paper-derived helper example from the learning guide. Otherwise
record **structure validated; behavior awaiting parent tests**, then assemble
and test its calling public root ([C085](#component-c085), [C101](#component-c101)).

A zero-case test report is **Unverified**. Publishing this helper for parent
assembly does not change that status.


**Step 6 — Publish, export and stop this component lesson**

1. Click **File → Install bundle**. Expect **Exact bundle installed**.
2. Click **File → Export bundle**. Keep the downloaded JSON; optionally rename
   a saved copy to `C074-valid-interval-step.bundle.json`.
3. Record `C074 → practice.sdl.scheduling.project.valid-interval-step @ 1.0.0` and the actual exported root
   digest in your learning log. Do not copy the reference digest.
4. When a later table says **Add My C074**, search for your published display
   name and add that component. Do not import its bundle over the parent draft.

**Stop:** the required nodes, ports and output bindings are present; validation
succeeds; the helper is marked awaiting independent/parent tests; and your personal
bundle has been exported. Start the next component only after saving this one.

<a id="component-c075"></a>

### C075 · valid-configuration

Reference package: `sdl.scheduling.project.valid-configuration` @ `1.0.0`

Bounded validation of task identities, request, exact core range and all preparation plans.

Reference profile: `collections`. Exact Data contracts used: `P`.


**Step 1 — Open a blank calculation and name it**

1. In the full Calculation editor, click **File → New definition**. Keep an
   export of the previous component before replacing its draft.
2. Click **Contract → Definition identity & description**. Enter these values:

| Field | Enter |
| --- | --- |
| Namespaced ID | `practice.sdl.scheduling.project.valid-configuration` |
| Exact version | `1.0.0` |
| Display name | `My C075 · valid-configuration` |
| Author | Your own name |
| License | `MIT` |
| Design level | Component |
| Description | Explain the purpose stated immediately above in your own words |

**Expected:** the editor title identifies your personal component. The reference
package identity above is only a lookup key, not the ID to publish over.

**Step 2 — Enable its types and add its ports**

1. Click **File** and scroll inside the command panel to **Structured data &
   contracts**. Expand it. Click **Enable structured data** if it is shown.
2. In **Installed data contract**, select and **Embed data contract** for: **P** = `sdl.scheduling.project @ 1.0.0`.
3. Confirm those contract names appear below the picker.

Click **Structure → Typed interface**. For **each row** below, click the named
**Add input** or **Add output** button, set **Port name**, then select the exact
**Port type**. **P.Task** means the Task record from P, not a collection;
**collection&lt;P.Task&gt;** means its record collection.

| Click | Set Port name | Select Port type |
| --- | --- | --- |
| **Public inputs → Add input** | `tasks` | `collection<P.Task>` |
| **Public inputs → Add input** | `cores` | `collection<P.Core>` |
| **Public inputs → Add input** | `intervals` | `collection<P.Interval>` |
| **Public inputs → Add input** | `request` | `P.Request` |
| **Public outputs → Add output** | `valid` | `boolean` |

**Expected:** the interface lists **4 inputs** and **1 outputs** with the names
above. Fix missing/unresolved types before placing nodes.

**Step 3 — Place and configure every node**

1. Click **Behavior → Composition**. If needed, click **Show library** and
   **Show inspector**.
2. In **Execution limits**, select **Execution profile → Collection processing**.
3. Work down the next table in order. Search for the stated palette item and
   click its **Add** button. Select the newly placed node.
4. Set **Local node ID** to the first column exactly; click outside the field
   to apply it. Then follow that row's field/type/mode action and every input
   source instruction. X/Y coordinates are optional layout values.
5. For a Record field, bind its record input before choosing **Field to
   extract**. For Make record, choose **Constructed record type** before
   entering its field bindings.



| Set Local node ID | Click / configure | Set these input sources | Optional X, Y |
| --- | --- | --- | --- |
| `n1` | Search **Collection count** → **Add** | **values source** → **Input · tasks** | `0, 0` |
| `n2` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → coreCount** | **value source** → **Input · request** | `340, 0` |
| `n3` | Search **Less than** → **Add** | **left source** → **n2.result**<br>**right source** → **n1.result** | `680, 0` |
| `n4` | Search **Select** → **Add** | **condition source** → **n3.result**<br>**falseValue source** → **n1.result**<br>**trueValue source** → **n2.result** | `1020, 0` |
| `n5` | Search **My C066** → **Add**; use [your C066](#component-c066); **Execution mode → Once** | **request source** → **Input · request** | `0, 200` |
| `n6` | Search **My C069** → **Add**; use [your C069](#component-c069); **Execution mode → Fold collection**; **Maximum iterations → 16**; **Iteration evidence → Summary only** | **coreCount source** → **n4.result**<br>**taskCount source** → **n1.result**<br>**tasks source** → **Input · tasks**<br>**value source** → **Typed literal**; Boolean **true**<br>**values source** → **Input · tasks** | `340, 200` |
| `n7` | Search **My C071** → **Add**; use [your C071](#component-c071); **Execution mode → Fold collection**; **Maximum iterations → 16**; **Iteration evidence → Summary only** | **coreCount source** → **n4.result**<br>**cores source** → **Input · cores**<br>**value source** → **Typed literal**; Boolean **true**<br>**values source** → **Input · cores** | `680, 200` |
| `n8` | Search **My C074** → **Add**; use [your C074](#component-c074); **Execution mode → Fold collection**; **Maximum iterations → 16**; **Iteration evidence → Summary only** | **coreCount source** → **n4.result**<br>**intervals source** → **Input · intervals**<br>**value source** → **Typed literal**; Boolean **true**<br>**values source** → **Input · intervals** | `1020, 200` |
| `n9` | Search **My C065** → **Add**; use [your C065](#component-c065); **Execution mode → Once** | **lower source** → **Typed literal**; integer `1`<br>**upper source** → **Typed literal**; integer `16`<br>**value source** → **n1.result** | `0, 400` |
| `n10` | Search **Collection count** → **Add** | **values source** → **Input · cores** | `340, 400` |
| `n11` | Search **Equal** → **Add** | **left source** → **n10.result**<br>**right source** → **n4.result** | `680, 400` |
| `n12` | Search **Collection count** → **Add** | **values source** → **Input · intervals** | `1020, 400` |
| `n13` | Search **Equal** → **Add** | **left source** → **n12.result**<br>**right source** → **n4.result** | `0, 600` |
| `n14` | Search **And** → **Add** | **left source** → **n5.valid**<br>**right source** → **n9.valid** | `340, 600` |
| `n15` | Search **And** → **Add** | **left source** → **n14.result**<br>**right source** → **n11.result** | `680, 600` |
| `n16` | Search **And** → **Add** | **left source** → **n15.result**<br>**right source** → **n13.result** | `1020, 600` |
| `n17` | Search **And** → **Add** | **left source** → **n16.result**<br>**right source** → **n6.completed** | `0, 800` |
| `n18` | Search **And** → **Add** | **left source** → **n17.result**<br>**right source** → **n6.result** | `340, 800` |
| `n19` | Search **And** → **Add** | **left source** → **n18.result**<br>**right source** → **n7.completed** | `680, 800` |
| `n20` | Search **And** → **Add** | **left source** → **n19.result**<br>**right source** → **n7.result** | `1020, 800` |
| `n21` | Search **And** → **Add** | **left source** → **n20.result**<br>**right source** → **n8.completed** | `0, 1000` |
| `n22` | Search **And** → **Add** | **left source** → **n21.result**<br>**right source** → **n8.result** | `340, 1000` |

**Expected:** all **22 nodes** exist and every row's input controls have a
source. A red Unbound or Unresolved control still needs correction.

**Step 4 — Bind the public outputs and validate**

In the right inspector, scroll to **Public output bindings**. Set each named
output's source as follows:



| Public output control | Choose its source |
| --- | --- |
| **Output valid source** | **n22.result** |

Click **Validate composition**. Expect a notice beginning **Valid typed
composition**, with no validation issue list. This checks the graph's structure
and exact types; it does not by itself prove the mathematical result.



**Step 5 — Record the test status honestly**

This reference helper has **no supplied standalone definition case**. Do not
copy an observed output into Expected and call it independent verification.
You may enter a paper-derived helper example from the learning guide. Otherwise
record **structure validated; behavior awaiting parent tests**, then assemble
and test its calling public root ([C085](#component-c085), [C101](#component-c101)).

A zero-case test report is **Unverified**. Publishing this helper for parent
assembly does not change that status.


**Step 6 — Publish, export and stop this component lesson**

1. Click **File → Install bundle**. Expect **Exact bundle installed**.
2. Click **File → Export bundle**. Keep the downloaded JSON; optionally rename
   a saved copy to `C075-valid-configuration.bundle.json`.
3. Record `C075 → practice.sdl.scheduling.project.valid-configuration @ 1.0.0` and the actual exported root
   digest in your learning log. Do not copy the reference digest.
4. When a later table says **Add My C075**, search for your published display
   name and add that component. Do not import its bundle over the parent draft.

**Stop:** the required nodes, ports and output bindings are present; validation
succeeds; the helper is marked awaiting independent/parent tests; and your personal
bundle has been exported. Start the next component only after saving this one.

<a id="component-c076"></a>

### C076 · core-active-step

Reference package: `sdl.scheduling.project.core-active-step` @ `1.0.0`

Find a core whose simulation interval has not ended.

Reference profile: `collections`. Exact Data contracts used: `P`.


**Step 1 — Open a blank calculation and name it**

1. In the full Calculation editor, click **File → New definition**. Keep an
   export of the previous component before replacing its draft.
2. Click **Contract → Definition identity & description**. Enter these values:

| Field | Enter |
| --- | --- |
| Namespaced ID | `practice.sdl.scheduling.project.core-active-step` |
| Exact version | `1.0.0` |
| Display name | `My C076 · core-active-step` |
| Author | Your own name |
| License | `MIT` |
| Design level | Component |
| Description | Explain the purpose stated immediately above in your own words |

**Expected:** the editor title identifies your personal component. The reference
package identity above is only a lookup key, not the ID to publish over.

**Step 2 — Enable its types and add its ports**

1. Click **File** and scroll inside the command panel to **Structured data &
   contracts**. Expand it. Click **Enable structured data** if it is shown.
2. In **Installed data contract**, select and **Embed data contract** for: **P** = `sdl.scheduling.project @ 1.0.0`.
3. Confirm those contract names appear below the picker.

Click **Structure → Typed interface**. For **each row** below, click the named
**Add input** or **Add output** button, set **Port name**, then select the exact
**Port type**. Use the alias table above to identify each exact record contract.

| Click | Set Port name | Select Port type |
| --- | --- | --- |
| **Public inputs → Add input** | `value` | `boolean` |
| **Public inputs → Add input** | `item` | `P.Interval` |
| **Public inputs → Add input** | `coreId` | `integer` |
| **Public inputs → Add input** | `now` | `integer` |
| **Public outputs → Add output** | `value` | `boolean` |

**Expected:** the interface lists **4 inputs** and **1 outputs** with the names
above. Fix missing/unresolved types before placing nodes.

**Step 3 — Place and configure every node**

1. Click **Behavior → Composition**. If needed, click **Show library** and
   **Show inspector**.
2. In **Execution limits**, select **Execution profile → Collection processing**.
3. Work down the next table in order. Search for the stated palette item and
   click its **Add** button. Select the newly placed node.
4. Set **Local node ID** to the first column exactly; click outside the field
   to apply it. Then follow that row's field/type/mode action and every input
   source instruction. X/Y coordinates are optional layout values.
5. For a Record field, bind its record input before choosing **Field to
   extract**. For Make record, choose **Constructed record type** before
   entering its field bindings.



| Set Local node ID | Click / configure | Set these input sources | Optional X, Y |
| --- | --- | --- | --- |
| `n1` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → coreId** | **value source** → **Input · item** | `0, 0` |
| `n2` | Search **Equal** → **Add** | **left source** → **n1.result**<br>**right source** → **Input · coreId** | `340, 0` |
| `n3` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → requiresSimulation** | **value source** → **Input · item** | `680, 0` |
| `n4` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → end** | **value source** → **Input · item** | `1020, 0` |
| `n5` | Search **Less than** → **Add** | **left source** → **Input · now**<br>**right source** → **n4.result** | `0, 200` |
| `n6` | Search **And** → **Add** | **left source** → **n2.result**<br>**right source** → **n3.result** | `340, 200` |
| `n7` | Search **And** → **Add** | **left source** → **n6.result**<br>**right source** → **n5.result** | `680, 200` |
| `n8` | Search **Or** → **Add** | **left source** → **Input · value**<br>**right source** → **n7.result** | `1020, 200` |

**Expected:** all **8 nodes** exist and every row's input controls have a
source. A red Unbound or Unresolved control still needs correction.

**Step 4 — Bind the public outputs and validate**

In the right inspector, scroll to **Public output bindings**. Set each named
output's source as follows:



| Public output control | Choose its source |
| --- | --- |
| **Output value source** | **n8.result** |

Click **Validate composition**. Expect a notice beginning **Valid typed
composition**, with no validation issue list. This checks the graph's structure
and exact types; it does not by itself prove the mathematical result.



**Step 5 — Record the test status honestly**

This reference helper has **no supplied standalone definition case**. Do not
copy an observed output into Expected and call it independent verification.
You may enter a paper-derived helper example from the learning guide. Otherwise
record **structure validated; behavior awaiting parent tests**, then assemble
and test its calling public root ([C085](#component-c085), [C101](#component-c101)).

A zero-case test report is **Unverified**. Publishing this helper for parent
assembly does not change that status.


**Step 6 — Publish, export and stop this component lesson**

1. Click **File → Install bundle**. Expect **Exact bundle installed**.
2. Click **File → Export bundle**. Keep the downloaded JSON; optionally rename
   a saved copy to `C076-core-active-step.bundle.json`.
3. Record `C076 → practice.sdl.scheduling.project.core-active-step @ 1.0.0` and the actual exported root
   digest in your learning log. Do not copy the reference digest.
4. When a later table says **Add My C076**, search for your published display
   name and add that component. Do not import its bundle over the parent draft.

**Stop:** the required nodes, ports and output bindings are present; validation
succeeds; the helper is marked awaiting independent/parent tests; and your personal
bundle has been exported. Start the next component only after saving this one.

<a id="component-c077"></a>

### C077 · core-active

Reference package: `sdl.scheduling.project.core-active` @ `1.0.0`

A core is active before its own endpoint; ended snapshots remain frozen.

Reference profile: `collections`. Exact Data contracts used: `P`.


**Step 1 — Open a blank calculation and name it**

1. In the full Calculation editor, click **File → New definition**. Keep an
   export of the previous component before replacing its draft.
2. Click **Contract → Definition identity & description**. Enter these values:

| Field | Enter |
| --- | --- |
| Namespaced ID | `practice.sdl.scheduling.project.core-active` |
| Exact version | `1.0.0` |
| Display name | `My C077 · core-active` |
| Author | Your own name |
| License | `MIT` |
| Design level | Component |
| Description | Explain the purpose stated immediately above in your own words |

**Expected:** the editor title identifies your personal component. The reference
package identity above is only a lookup key, not the ID to publish over.

**Step 2 — Enable its types and add its ports**

1. Click **File** and scroll inside the command panel to **Structured data &
   contracts**. Expand it. Click **Enable structured data** if it is shown.
2. In **Installed data contract**, select and **Embed data contract** for: **P** = `sdl.scheduling.project @ 1.0.0`.
3. Confirm those contract names appear below the picker.

Click **Structure → Typed interface**. For **each row** below, click the named
**Add input** or **Add output** button, set **Port name**, then select the exact
**Port type**. Use the alias table above to identify each exact record contract.

| Click | Set Port name | Select Port type |
| --- | --- | --- |
| **Public inputs → Add input** | `coreId` | `integer` |
| **Public inputs → Add input** | `intervals` | `collection<P.Interval>` |
| **Public inputs → Add input** | `now` | `integer` |
| **Public outputs → Add output** | `active` | `boolean` |

**Expected:** the interface lists **3 inputs** and **1 outputs** with the names
above. Fix missing/unresolved types before placing nodes.

**Step 3 — Place and configure every node**

1. Click **Behavior → Composition**. If needed, click **Show library** and
   **Show inspector**.
2. In **Execution limits**, select **Execution profile → Collection processing**.
3. Work down the next table in order. Search for the stated palette item and
   click its **Add** button. Select the newly placed node.
4. Set **Local node ID** to the first column exactly; click outside the field
   to apply it. Then follow that row's field/type/mode action and every input
   source instruction. X/Y coordinates are optional layout values.
5. For a Record field, bind its record input before choosing **Field to
   extract**. For Make record, choose **Constructed record type** before
   entering its field bindings.



| Set Local node ID | Click / configure | Set these input sources | Optional X, Y |
| --- | --- | --- | --- |
| `n1` | Search **My C076** → **Add**; use [your C076](#component-c076); **Execution mode → Fold collection**; **Maximum iterations → 16**; **Iteration evidence → Summary only** | **coreId source** → **Input · coreId**<br>**now source** → **Input · now**<br>**value source** → **Typed literal**; Boolean **false**<br>**values source** → **Input · intervals** | `0, 0` |
| `n2` | Search **And** → **Add** | **left source** → **n1.result**<br>**right source** → **n1.completed** | `340, 0` |

**Expected:** all **2 nodes** exist and every row's input controls have a
source. A red Unbound or Unresolved control still needs correction.

**Step 4 — Bind the public outputs and validate**

In the right inspector, scroll to **Public output bindings**. Set each named
output's source as follows:



| Public output control | Choose its source |
| --- | --- |
| **Output active source** | **n2.result** |

Click **Validate composition**. Expect a notice beginning **Valid typed
composition**, with no validation issue list. This checks the graph's structure
and exact types; it does not by itself prove the mathematical result.



**Step 5 — Record the test status honestly**

This reference helper has **no supplied standalone definition case**. Do not
copy an observed output into Expected and call it independent verification.
You may enter a paper-derived helper example from the learning guide. Otherwise
record **structure validated; behavior awaiting parent tests**, then assemble
and test its calling public root ([C085](#component-c085), [C101](#component-c101)).

A zero-case test report is **Unverified**. Publishing this helper for parent
assembly does not change that status.


**Step 6 — Publish, export and stop this component lesson**

1. Click **File → Install bundle**. Expect **Exact bundle installed**.
2. Click **File → Export bundle**. Keep the downloaded JSON; optionally rename
   a saved copy to `C077-core-active.bundle.json`.
3. Record `C077 → practice.sdl.scheduling.project.core-active @ 1.0.0` and the actual exported root
   digest in your learning log. Do not copy the reference digest.
4. When a later table says **Add My C077**, search for your published display
   name and add that component. Do not import its bundle over the parent draft.

**Stop:** the required nodes, ports and output bindings are present; validation
succeeds; the helper is marked awaiting independent/parent tests; and your personal
bundle has been exported. Start the next component only after saving this one.

<a id="component-c078"></a>

### C078 · create-job

Reference package: `sdl.scheduling.project.create-job` @ `1.0.0`

Create a separate exact Job; no previous job of the task is overwritten.

Reference profile: `collections`. Exact Data contracts used: `P`.


**Step 1 — Open a blank calculation and name it**

1. In the full Calculation editor, click **File → New definition**. Keep an
   export of the previous component before replacing its draft.
2. Click **Contract → Definition identity & description**. Enter these values:

| Field | Enter |
| --- | --- |
| Namespaced ID | `practice.sdl.scheduling.project.create-job` |
| Exact version | `1.0.0` |
| Display name | `My C078 · create-job` |
| Author | Your own name |
| License | `MIT` |
| Design level | Component |
| Description | Explain the purpose stated immediately above in your own words |

**Expected:** the editor title identifies your personal component. The reference
package identity above is only a lookup key, not the ID to publish over.

**Step 2 — Enable its types and add its ports**

1. Click **File** and scroll inside the command panel to **Structured data &
   contracts**. Expand it. Click **Enable structured data** if it is shown.
2. In **Installed data contract**, select and **Embed data contract** for: **P** = `sdl.scheduling.project @ 1.0.0`.
3. Confirm those contract names appear below the picker.

Click **Structure → Typed interface**. For **each row** below, click the named
**Add input** or **Add output** button, set **Port name**, then select the exact
**Port type**. **P.Task** means the Task record from P, not a collection;
**collection&lt;P.Task&gt;** means its record collection.

| Click | Set Port name | Select Port type |
| --- | --- | --- |
| **Public inputs → Add input** | `task` | `P.Task` |
| **Public inputs → Add input** | `releaseTime` | `integer` |
| **Public inputs → Add input** | `jobNumber` | `integer` |
| **Public outputs → Add output** | `job` | `P.Job` |

**Expected:** the interface lists **3 inputs** and **1 outputs** with the names
above. Fix missing/unresolved types before placing nodes.

**Step 3 — Place and configure every node**

1. Click **Behavior → Composition**. If needed, click **Show library** and
   **Show inspector**.
2. In **Execution limits**, select **Execution profile → Collection processing**.
3. Work down the next table in order. Search for the stated palette item and
   click its **Add** button. Select the newly placed node.
4. Set **Local node ID** to the first column exactly; click outside the field
   to apply it. Then follow that row's field/type/mode action and every input
   source instruction. X/Y coordinates are optional layout values.
5. For a Record field, bind its record input before choosing **Field to
   extract**. For Make record, choose **Constructed record type** before
   entering its field bindings.



| Set Local node ID | Click / configure | Set these input sources | Optional X, Y |
| --- | --- | --- | --- |
| `n1` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → taskId** | **value source** → **Input · task** | `0, 0` |
| `n2` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → order** | **value source** → **Input · task** | `340, 0` |
| `n3` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → wcet** | **value source** → **Input · task** | `680, 0` |
| `n4` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → deadline** | **value source** → **Input · task** | `1020, 0` |
| `n5` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → period** | **value source** → **Input · task** | `0, 200` |
| `n6` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → coreId** | **value source** → **Input · task** | `340, 200` |
| `n7` | Search **Add** → **Add** | **left source** → **Input · releaseTime**<br>**right source** → **n4.result** | `680, 200` |
| `n8` | Search **Make record** → **Add**; **Constructed record type → P.Job** first, then fill its fields | **absoluteDeadline source** → **n7.result**<br>**coreId source** → **n6.result**<br>**jobNumber source** → **Input · jobNumber**<br>**period source** → **n5.result**<br>**relativeDeadline source** → **n4.result**<br>**releaseTime source** → **Input · releaseTime**<br>**remainingTime source** → **n3.result**<br>**taskId source** → **n1.result**<br>**taskOrder source** → **n2.result** | `1020, 200` |

**Expected:** all **8 nodes** exist and every row's input controls have a
source. A red Unbound or Unresolved control still needs correction.

**Step 4 — Bind the public outputs and validate**

In the right inspector, scroll to **Public output bindings**. Set each named
output's source as follows:



| Public output control | Choose its source |
| --- | --- |
| **Output job source** | **n8.result** |

Click **Validate composition**. Expect a notice beginning **Valid typed
composition**, with no validation issue list. This checks the graph's structure
and exact types; it does not by itself prove the mathematical result.



**Step 5 — Record the test status honestly**

This reference helper has **no supplied standalone definition case**. Do not
copy an observed output into Expected and call it independent verification.
You may enter a paper-derived helper example from the learning guide. Otherwise
record **structure validated; behavior awaiting parent tests**, then assemble
and test its calling public root ([C085](#component-c085), [C101](#component-c101)).

A zero-case test report is **Unverified**. Publishing this helper for parent
assembly does not change that status.


**Step 6 — Publish, export and stop this component lesson**

1. Click **File → Install bundle**. Expect **Exact bundle installed**.
2. Click **File → Export bundle**. Keep the downloaded JSON; optionally rename
   a saved copy to `C078-create-job.bundle.json`.
3. Record `C078 → practice.sdl.scheduling.project.create-job @ 1.0.0` and the actual exported root
   digest in your learning log. Do not copy the reference digest.
4. When a later table says **Add My C078**, search for your published display
   name and add that component. Do not import its bundle over the parent draft.

**Stop:** the required nodes, ports and output bindings are present; validation
succeeds; the helper is marked awaiting independent/parent tests; and your personal
bundle has been exported. Start the next component only after saving this one.

<a id="component-c079"></a>

### C079 · append-job

Reference package: `sdl.scheduling.project.append-job` @ `1.0.0`

Append one independently identified Job.

Reference profile: `collections`. Exact Data contracts used: `P`.


**Step 1 — Open a blank calculation and name it**

1. In the full Calculation editor, click **File → New definition**. Keep an
   export of the previous component before replacing its draft.
2. Click **Contract → Definition identity & description**. Enter these values:

| Field | Enter |
| --- | --- |
| Namespaced ID | `practice.sdl.scheduling.project.append-job` |
| Exact version | `1.0.0` |
| Display name | `My C079 · append-job` |
| Author | Your own name |
| License | `MIT` |
| Design level | Component |
| Description | Explain the purpose stated immediately above in your own words |

**Expected:** the editor title identifies your personal component. The reference
package identity above is only a lookup key, not the ID to publish over.

**Step 2 — Enable its types and add its ports**

1. Click **File** and scroll inside the command panel to **Structured data &
   contracts**. Expand it. Click **Enable structured data** if it is shown.
2. In **Installed data contract**, select and **Embed data contract** for: **P** = `sdl.scheduling.project @ 1.0.0`.
3. Confirm those contract names appear below the picker.

Click **Structure → Typed interface**. For **each row** below, click the named
**Add input** or **Add output** button, set **Port name**, then select the exact
**Port type**. Use the alias table above to identify each exact record contract.

| Click | Set Port name | Select Port type |
| --- | --- | --- |
| **Public inputs → Add input** | `value` | `collection<P.Job>` |
| **Public inputs → Add input** | `item` | `P.Job` |
| **Public outputs → Add output** | `value` | `collection<P.Job>` |

**Expected:** the interface lists **2 inputs** and **1 outputs** with the names
above. Fix missing/unresolved types before placing nodes.

**Step 3 — Place and configure every node**

1. Click **Behavior → Composition**. If needed, click **Show library** and
   **Show inspector**.
2. In **Execution limits**, select **Execution profile → Collection processing**.
3. Work down the next table in order. Search for the stated palette item and
   click its **Add** button. Select the newly placed node.
4. Set **Local node ID** to the first column exactly; click outside the field
   to apply it. Then follow that row's field/type/mode action and every input
   source instruction. X/Y coordinates are optional layout values.
5. For a Record field, bind its record input before choosing **Field to
   extract**. For Make record, choose **Constructed record type** before
   entering its field bindings.



| Set Local node ID | Click / configure | Set these input sources | Optional X, Y |
| --- | --- | --- | --- |
| `n1` | Search **Append record** → **Add** | **value source** → **Input · item**<br>**values source** → **Input · value** | `0, 0` |

**Expected:** all **1 nodes** exist and every row's input controls have a
source. A red Unbound or Unresolved control still needs correction.

**Step 4 — Bind the public outputs and validate**

In the right inspector, scroll to **Public output bindings**. Set each named
output's source as follows:



| Public output control | Choose its source |
| --- | --- |
| **Output value source** | **n1.result** |

Click **Validate composition**. Expect a notice beginning **Valid typed
composition**, with no validation issue list. This checks the graph's structure
and exact types; it does not by itself prove the mathematical result.



**Step 5 — Record the test status honestly**

This reference helper has **no supplied standalone definition case**. Do not
copy an observed output into Expected and call it independent verification.
You may enter a paper-derived helper example from the learning guide. Otherwise
record **structure validated; behavior awaiting parent tests**, then assemble
and test its calling public root ([C085](#component-c085), [C101](#component-c101)).

A zero-case test report is **Unverified**. Publishing this helper for parent
assembly does not change that status.


**Step 6 — Publish, export and stop this component lesson**

1. Click **File → Install bundle**. Expect **Exact bundle installed**.
2. Click **File → Export bundle**. Keep the downloaded JSON; optionally rename
   a saved copy to `C079-append-job.bundle.json`.
3. Record `C079 → practice.sdl.scheduling.project.append-job @ 1.0.0` and the actual exported root
   digest in your learning log. Do not copy the reference digest.
4. When a later table says **Add My C079**, search for your published display
   name and add that component. Do not import its bundle over the parent draft.

**Stop:** the required nodes, ports and output bindings are present; validation
succeeds; the helper is marked awaiting independent/parent tests; and your personal
bundle has been exported. Start the next component only after saving this one.

<a id="component-c080"></a>

### C080 · append-if-job

Reference package: `sdl.scheduling.project.append-if-job` @ `1.0.0`

Conditional append performs no callback on the false branch, including at capacity.

Reference profile: `collections`. Exact Data contracts used: `P`.


**Step 1 — Open a blank calculation and name it**

1. In the full Calculation editor, click **File → New definition**. Keep an
   export of the previous component before replacing its draft.
2. Click **Contract → Definition identity & description**. Enter these values:

| Field | Enter |
| --- | --- |
| Namespaced ID | `practice.sdl.scheduling.project.append-if-job` |
| Exact version | `1.0.0` |
| Display name | `My C080 · append-if-job` |
| Author | Your own name |
| License | `MIT` |
| Design level | Component |
| Description | Explain the purpose stated immediately above in your own words |

**Expected:** the editor title identifies your personal component. The reference
package identity above is only a lookup key, not the ID to publish over.

**Step 2 — Enable its types and add its ports**

1. Click **File** and scroll inside the command panel to **Structured data &
   contracts**. Expand it. Click **Enable structured data** if it is shown.
2. In **Installed data contract**, select and **Embed data contract** for: **P** = `sdl.scheduling.project @ 1.0.0`.
3. Confirm those contract names appear below the picker.

Click **Structure → Typed interface**. For **each row** below, click the named
**Add input** or **Add output** button, set **Port name**, then select the exact
**Port type**. Use the alias table above to identify each exact record contract.

| Click | Set Port name | Select Port type |
| --- | --- | --- |
| **Public inputs → Add input** | `values` | `collection<P.Job>` |
| **Public inputs → Add input** | `item` | `P.Job` |
| **Public inputs → Add input** | `keep` | `boolean` |
| **Public outputs → Add output** | `values` | `collection<P.Job>` |

**Expected:** the interface lists **3 inputs** and **1 outputs** with the names
above. Fix missing/unresolved types before placing nodes.

**Step 3 — Place and configure every node**

1. Click **Behavior → Composition**. If needed, click **Show library** and
   **Show inspector**.
2. In **Execution limits**, select **Execution profile → Collection processing**.
3. Work down the next table in order. Search for the stated palette item and
   click its **Add** button. Select the newly placed node.
4. Set **Local node ID** to the first column exactly; click outside the field
   to apply it. Then follow that row's field/type/mode action and every input
   source instruction. X/Y coordinates are optional layout values.
5. For a Record field, bind its record input before choosing **Field to
   extract**. For Make record, choose **Constructed record type** before
   entering its field bindings.



| Set Local node ID | Click / configure | Set these input sources | Optional X, Y |
| --- | --- | --- | --- |
| `n1` | Search **Append record** → **Add** | **value source** → **Input · item**<br>**values source** → **Typed literal**; exact **collection<P.Job>**; leave **0 records** | `0, 0` |
| `n2` | Search **Select** → **Add** | **condition source** → **Input · keep**<br>**falseValue source** → **Typed literal**; exact **collection<P.Job>**; leave **0 records**<br>**trueValue source** → **n1.result** | `340, 0` |
| `n3` | Search **My C079** → **Add**; use [your C079](#component-c079); **Execution mode → Fold collection**; **Maximum iterations → 1**; **Iteration evidence → Summary only** | **value source** → **Input · values**<br>**values source** → **n2.result** | `680, 0` |

**Expected:** all **3 nodes** exist and every row's input controls have a
source. A red Unbound or Unresolved control still needs correction.

**Step 4 — Bind the public outputs and validate**

In the right inspector, scroll to **Public output bindings**. Set each named
output's source as follows:



| Public output control | Choose its source |
| --- | --- |
| **Output values source** | **n3.result** |

Click **Validate composition**. Expect a notice beginning **Valid typed
composition**, with no validation issue list. This checks the graph's structure
and exact types; it does not by itself prove the mathematical result.



**Step 5 — Record the test status honestly**

This reference helper has **no supplied standalone definition case**. Do not
copy an observed output into Expected and call it independent verification.
You may enter a paper-derived helper example from the learning guide. Otherwise
record **structure validated; behavior awaiting parent tests**, then assemble
and test its calling public root ([C085](#component-c085), [C101](#component-c101)).

A zero-case test report is **Unverified**. Publishing this helper for parent
assembly does not change that status.


**Step 6 — Publish, export and stop this component lesson**

1. Click **File → Install bundle**. Expect **Exact bundle installed**.
2. Click **File → Export bundle**. Keep the downloaded JSON; optionally rename
   a saved copy to `C080-append-if-job.bundle.json`.
3. Record `C080 → practice.sdl.scheduling.project.append-if-job @ 1.0.0` and the actual exported root
   digest in your learning log. Do not copy the reference digest.
4. When a later table says **Add My C080**, search for your published display
   name and add that component. Do not import its bundle over the parent draft.

**Stop:** the required nodes, ports and output bindings are present; validation
succeeds; the helper is marked awaiting independent/parent tests; and your personal
bundle has been exported. Start the next component only after saving this one.

<a id="component-c081"></a>

### C081 · release-jobs-step

Reference package: `sdl.scheduling.project.release-jobs-step` @ `1.0.0`

Visit each actual integer boundary once; append due positive-work jobs only on cores active before the boundary. Zero work completes immediately.

Reference profile: `collections`. Exact Data contracts used: `P`.


**Step 1 — Open a blank calculation and name it**

1. In the full Calculation editor, click **File → New definition**. Keep an
   export of the previous component before replacing its draft.
2. Click **Contract → Definition identity & description**. Enter these values:

| Field | Enter |
| --- | --- |
| Namespaced ID | `practice.sdl.scheduling.project.release-jobs-step` |
| Exact version | `1.0.0` |
| Display name | `My C081 · release-jobs-step` |
| Author | Your own name |
| License | `MIT` |
| Design level | Component |
| Description | Explain the purpose stated immediately above in your own words |

**Expected:** the editor title identifies your personal component. The reference
package identity above is only a lookup key, not the ID to publish over.

**Step 2 — Enable its types and add its ports**

1. Click **File** and scroll inside the command panel to **Structured data &
   contracts**. Expand it. Click **Enable structured data** if it is shown.
2. In **Installed data contract**, select and **Embed data contract** for: **P** = `sdl.scheduling.project @ 1.0.0`.
3. Confirm those contract names appear below the picker.

Click **Structure → Typed interface**. For **each row** below, click the named
**Add input** or **Add output** button, set **Port name**, then select the exact
**Port type**. **P.Task** means the Task record from P, not a collection;
**collection&lt;P.Task&gt;** means its record collection.

| Click | Set Port name | Select Port type |
| --- | --- | --- |
| **Public inputs → Add input** | `value` | `collection<P.Job>` |
| **Public inputs → Add input** | `item` | `P.Task` |
| **Public inputs → Add input** | `intervals` | `collection<P.Interval>` |
| **Public inputs → Add input** | `before` | `integer` |
| **Public inputs → Add input** | `now` | `integer` |
| **Public outputs → Add output** | `value` | `collection<P.Job>` |

**Expected:** the interface lists **5 inputs** and **1 outputs** with the names
above. Fix missing/unresolved types before placing nodes.

**Step 3 — Place and configure every node**

1. Click **Behavior → Composition**. If needed, click **Show library** and
   **Show inspector**.
2. In **Execution limits**, select **Execution profile → Collection processing**.
3. Work down the next table in order. Search for the stated palette item and
   click its **Add** button. Select the newly placed node.
4. Set **Local node ID** to the first column exactly; click outside the field
   to apply it. Then follow that row's field/type/mode action and every input
   source instruction. X/Y coordinates are optional layout values.
5. For a Record field, bind its record input before choosing **Field to
   extract**. For Make record, choose **Constructed record type** before
   entering its field bindings.



| Set Local node ID | Click / configure | Set these input sources | Optional X, Y |
| --- | --- | --- | --- |
| `n1` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → offset** | **value source** → **Input · item** | `0, 0` |
| `n2` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → period** | **value source** → **Input · item** | `340, 0` |
| `n3` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → wcet** | **value source** → **Input · item** | `680, 0` |
| `n4` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → coreId** | **value source** → **Input · item** | `1020, 0` |
| `n5` | Search **Subtract** → **Add** | **left source** → **Input · now**<br>**right source** → **n1.result** | `0, 200` |
| `n6` | Search **Integer divide** → **Add** | **left source** → **n5.result**<br>**right source** → **n2.result** | `340, 200` |
| `n7` | Search **Multiply** → **Add** | **left source** → **n6.result**<br>**right source** → **n2.result** | `680, 200` |
| `n8` | Search **Subtract** → **Add** | **left source** → **n5.result**<br>**right source** → **n7.result** | `1020, 200` |
| `n9` | Search **Less or equal** → **Add** | **left source** → **n1.result**<br>**right source** → **Input · now** | `0, 400` |
| `n10` | Search **Equal** → **Add** | **left source** → **n8.result**<br>**right source** → **Typed literal**; integer `0` | `340, 400` |
| `n11` | Search **And** → **Add** | **left source** → **n9.result**<br>**right source** → **n10.result** | `680, 400` |
| `n12` | Search **Add** → **Add** | **left source** → **n6.result**<br>**right source** → **Typed literal**; integer `1` | `1020, 400` |
| `n13` | Search **My C077** → **Add**; use [your C077](#component-c077); **Execution mode → Once** | **coreId source** → **n4.result**<br>**intervals source** → **Input · intervals**<br>**now source** → **Input · before** | `0, 600` |
| `n14` | Search **Less than** → **Add** | **left source** → **Typed literal**; integer `0`<br>**right source** → **n3.result** | `340, 600` |
| `n15` | Search **And** → **Add** | **left source** → **n11.result**<br>**right source** → **n13.active** | `680, 600` |
| `n16` | Search **And** → **Add** | **left source** → **n15.result**<br>**right source** → **n14.result** | `1020, 600` |
| `n17` | Search **My C078** → **Add**; use [your C078](#component-c078); **Execution mode → Once** | **jobNumber source** → **n12.result**<br>**releaseTime source** → **Input · now**<br>**task source** → **Input · item** | `0, 800` |
| `n18` | Search **My C080** → **Add**; use [your C080](#component-c080); **Execution mode → Once** | **item source** → **n17.job**<br>**keep source** → **n16.result**<br>**values source** → **Input · value** | `340, 800` |

**Expected:** all **18 nodes** exist and every row's input controls have a
source. A red Unbound or Unresolved control still needs correction.

**Step 4 — Bind the public outputs and validate**

In the right inspector, scroll to **Public output bindings**. Set each named
output's source as follows:



| Public output control | Choose its source |
| --- | --- |
| **Output value source** | **n18.values** |

Click **Validate composition**. Expect a notice beginning **Valid typed
composition**, with no validation issue list. This checks the graph's structure
and exact types; it does not by itself prove the mathematical result.



**Step 5 — Record the test status honestly**

This reference helper has **no supplied standalone definition case**. Do not
copy an observed output into Expected and call it independent verification.
You may enter a paper-derived helper example from the learning guide. Otherwise
record **structure validated; behavior awaiting parent tests**, then assemble
and test its calling public root ([C085](#component-c085), [C101](#component-c101)).

A zero-case test report is **Unverified**. Publishing this helper for parent
assembly does not change that status.


**Step 6 — Publish, export and stop this component lesson**

1. Click **File → Install bundle**. Expect **Exact bundle installed**.
2. Click **File → Export bundle**. Keep the downloaded JSON; optionally rename
   a saved copy to `C081-release-jobs-step.bundle.json`.
3. Record `C081 → practice.sdl.scheduling.project.release-jobs-step @ 1.0.0` and the actual exported root
   digest in your learning log. Do not copy the reference digest.
4. When a later table says **Add My C081**, search for your published display
   name and add that component. Do not import its bundle over the parent draft.

**Stop:** the required nodes, ports and output bindings are present; validation
succeeds; the helper is marked awaiting independent/parent tests; and your personal
bundle has been exported. Start the next component only after saving this one.

<a id="component-c082"></a>

### C082 · any-active-step

Reference package: `sdl.scheduling.project.any-active-step` @ `1.0.0`

Reduce the set of unfinished simulation intervals.

Reference profile: `collections`. Exact Data contracts used: `P`.


**Step 1 — Open a blank calculation and name it**

1. In the full Calculation editor, click **File → New definition**. Keep an
   export of the previous component before replacing its draft.
2. Click **Contract → Definition identity & description**. Enter these values:

| Field | Enter |
| --- | --- |
| Namespaced ID | `practice.sdl.scheduling.project.any-active-step` |
| Exact version | `1.0.0` |
| Display name | `My C082 · any-active-step` |
| Author | Your own name |
| License | `MIT` |
| Design level | Component |
| Description | Explain the purpose stated immediately above in your own words |

**Expected:** the editor title identifies your personal component. The reference
package identity above is only a lookup key, not the ID to publish over.

**Step 2 — Enable its types and add its ports**

1. Click **File** and scroll inside the command panel to **Structured data &
   contracts**. Expand it. Click **Enable structured data** if it is shown.
2. In **Installed data contract**, select and **Embed data contract** for: **P** = `sdl.scheduling.project @ 1.0.0`.
3. Confirm those contract names appear below the picker.

Click **Structure → Typed interface**. For **each row** below, click the named
**Add input** or **Add output** button, set **Port name**, then select the exact
**Port type**. Use the alias table above to identify each exact record contract.

| Click | Set Port name | Select Port type |
| --- | --- | --- |
| **Public inputs → Add input** | `value` | `boolean` |
| **Public inputs → Add input** | `item` | `P.Interval` |
| **Public inputs → Add input** | `now` | `integer` |
| **Public outputs → Add output** | `value` | `boolean` |

**Expected:** the interface lists **3 inputs** and **1 outputs** with the names
above. Fix missing/unresolved types before placing nodes.

**Step 3 — Place and configure every node**

1. Click **Behavior → Composition**. If needed, click **Show library** and
   **Show inspector**.
2. In **Execution limits**, select **Execution profile → Collection processing**.
3. Work down the next table in order. Search for the stated palette item and
   click its **Add** button. Select the newly placed node.
4. Set **Local node ID** to the first column exactly; click outside the field
   to apply it. Then follow that row's field/type/mode action and every input
   source instruction. X/Y coordinates are optional layout values.
5. For a Record field, bind its record input before choosing **Field to
   extract**. For Make record, choose **Constructed record type** before
   entering its field bindings.



| Set Local node ID | Click / configure | Set these input sources | Optional X, Y |
| --- | --- | --- | --- |
| `n1` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → requiresSimulation** | **value source** → **Input · item** | `0, 0` |
| `n2` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → end** | **value source** → **Input · item** | `340, 0` |
| `n3` | Search **Less than** → **Add** | **left source** → **Input · now**<br>**right source** → **n2.result** | `680, 0` |
| `n4` | Search **And** → **Add** | **left source** → **n1.result**<br>**right source** → **n3.result** | `1020, 0` |
| `n5` | Search **Or** → **Add** | **left source** → **Input · value**<br>**right source** → **n4.result** | `0, 200` |

**Expected:** all **5 nodes** exist and every row's input controls have a
source. A red Unbound or Unresolved control still needs correction.

**Step 4 — Bind the public outputs and validate**

In the right inspector, scroll to **Public output bindings**. Set each named
output's source as follows:



| Public output control | Choose its source |
| --- | --- |
| **Output value source** | **n5.result** |

Click **Validate composition**. Expect a notice beginning **Valid typed
composition**, with no validation issue list. This checks the graph's structure
and exact types; it does not by itself prove the mathematical result.



**Step 5 — Record the test status honestly**

This reference helper has **no supplied standalone definition case**. Do not
copy an observed output into Expected and call it independent verification.
You may enter a paper-derived helper example from the learning guide. Otherwise
record **structure validated; behavior awaiting parent tests**, then assemble
and test its calling public root ([C085](#component-c085), [C101](#component-c101)).

A zero-case test report is **Unverified**. Publishing this helper for parent
assembly does not change that status.


**Step 6 — Publish, export and stop this component lesson**

1. Click **File → Install bundle**. Expect **Exact bundle installed**.
2. Click **File → Export bundle**. Keep the downloaded JSON; optionally rename
   a saved copy to `C082-any-active-step.bundle.json`.
3. Record `C082 → practice.sdl.scheduling.project.any-active-step @ 1.0.0` and the actual exported root
   digest in your learning log. Do not copy the reference digest.
4. When a later table says **Add My C082**, search for your published display
   name and add that component. Do not import its bundle over the parent draft.

**Stop:** the required nodes, ports and output bindings are present; validation
succeeds; the helper is marked awaiting independent/parent tests; and your personal
bundle has been exported. Start the next component only after saving this one.

<a id="component-c083"></a>

### C083 · diagnostic-step

Reference package: `sdl.scheduling.project.diagnostic-step` @ `1.0.0`

Diagnostic bounds never become project-level feasibility proofs.

Reference profile: `collections`. Exact Data contracts used: `P`.


**Step 1 — Open a blank calculation and name it**

1. In the full Calculation editor, click **File → New definition**. Keep an
   export of the previous component before replacing its draft.
2. Click **Contract → Definition identity & description**. Enter these values:

| Field | Enter |
| --- | --- |
| Namespaced ID | `practice.sdl.scheduling.project.diagnostic-step` |
| Exact version | `1.0.0` |
| Display name | `My C083 · diagnostic-step` |
| Author | Your own name |
| License | `MIT` |
| Design level | Component |
| Description | Explain the purpose stated immediately above in your own words |

**Expected:** the editor title identifies your personal component. The reference
package identity above is only a lookup key, not the ID to publish over.

**Step 2 — Enable its types and add its ports**

1. Click **File** and scroll inside the command panel to **Structured data &
   contracts**. Expand it. Click **Enable structured data** if it is shown.
2. In **Installed data contract**, select and **Embed data contract** for: **P** = `sdl.scheduling.project @ 1.0.0`.
3. Confirm those contract names appear below the picker.

Click **Structure → Typed interface**. For **each row** below, click the named
**Add input** or **Add output** button, set **Port name**, then select the exact
**Port type**. Use the alias table above to identify each exact record contract.

| Click | Set Port name | Select Port type |
| --- | --- | --- |
| **Public inputs → Add input** | `value` | `boolean` |
| **Public inputs → Add input** | `item` | `P.Interval` |
| **Public outputs → Add output** | `value` | `boolean` |

**Expected:** the interface lists **2 inputs** and **1 outputs** with the names
above. Fix missing/unresolved types before placing nodes.

**Step 3 — Place and configure every node**

1. Click **Behavior → Composition**. If needed, click **Show library** and
   **Show inspector**.
2. In **Execution limits**, select **Execution profile → Collection processing**.
3. Work down the next table in order. Search for the stated palette item and
   click its **Add** button. Select the newly placed node.
4. Set **Local node ID** to the first column exactly; click outside the field
   to apply it. Then follow that row's field/type/mode action and every input
   source instruction. X/Y coordinates are optional layout values.
5. For a Record field, bind its record input before choosing **Field to
   extract**. For Make record, choose **Constructed record type** before
   entering its field bindings.



| Set Local node ID | Click / configure | Set these input sources | Optional X, Y |
| --- | --- | --- | --- |
| `n1` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → requiresSimulation** | **value source** → **Input · item** | `0, 0` |
| `n2` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → method** | **value source** → **Input · item** | `340, 0` |
| `n3` | Search **Equal** → **Add** | **left source** → **n2.result**<br>**right source** → **Typed literal**; string `bounded_demonstration` | `680, 0` |
| `n4` | Search **And** → **Add** | **left source** → **n1.result**<br>**right source** → **n3.result** | `1020, 0` |
| `n5` | Search **Or** → **Add** | **left source** → **Input · value**<br>**right source** → **n4.result** | `0, 200` |

**Expected:** all **5 nodes** exist and every row's input controls have a
source. A red Unbound or Unresolved control still needs correction.

**Step 4 — Bind the public outputs and validate**

In the right inspector, scroll to **Public output bindings**. Set each named
output's source as follows:



| Public output control | Choose its source |
| --- | --- |
| **Output value source** | **n5.result** |

Click **Validate composition**. Expect a notice beginning **Valid typed
composition**, with no validation issue list. This checks the graph's structure
and exact types; it does not by itself prove the mathematical result.



**Step 5 — Record the test status honestly**

This reference helper has **no supplied standalone definition case**. Do not
copy an observed output into Expected and call it independent verification.
You may enter a paper-derived helper example from the learning guide. Otherwise
record **structure validated; behavior awaiting parent tests**, then assemble
and test its calling public root ([C085](#component-c085), [C101](#component-c101)).

A zero-case test report is **Unverified**. Publishing this helper for parent
assembly does not change that status.


**Step 6 — Publish, export and stop this component lesson**

1. Click **File → Install bundle**. Expect **Exact bundle installed**.
2. Click **File → Export bundle**. Keep the downloaded JSON; optionally rename
   a saved copy to `C083-diagnostic-step.bundle.json`.
3. Record `C083 → practice.sdl.scheduling.project.diagnostic-step @ 1.0.0` and the actual exported root
   digest in your learning log. Do not copy the reference digest.
4. When a later table says **Add My C083**, search for your published display
   name and add that component. Do not import its bundle over the parent draft.

**Stop:** the required nodes, ports and output bindings are present; validation
succeeds; the helper is marked awaiting independent/parent tests; and your personal
bundle has been exported. Start the next component only after saving this one.

<a id="component-c084"></a>

### C084 · run-status

Reference package: `sdl.scheduling.project.run-status` @ `1.0.0`

Pure protocol status construction; an incomplete or denied command preserves the original owned status.

Reference profile: `collections`. Exact Data contracts used: `P`.


**Step 1 — Open a blank calculation and name it**

1. In the full Calculation editor, click **File → New definition**. Keep an
   export of the previous component before replacing its draft.
2. Click **Contract → Definition identity & description**. Enter these values:

| Field | Enter |
| --- | --- |
| Namespaced ID | `practice.sdl.scheduling.project.run-status` |
| Exact version | `1.0.0` |
| Display name | `My C084 · run-status` |
| Author | Your own name |
| License | `MIT` |
| Design level | Component |
| Description | Explain the purpose stated immediately above in your own words |

**Expected:** the editor title identifies your personal component. The reference
package identity above is only a lookup key, not the ID to publish over.

**Step 2 — Enable its types and add its ports**

1. Click **File** and scroll inside the command panel to **Structured data &
   contracts**. Expand it. Click **Enable structured data** if it is shown.
2. In **Installed data contract**, select and **Embed data contract** for: **P** = `sdl.scheduling.project @ 1.0.0`.
3. Confirm those contract names appear below the picker.

Click **Structure → Typed interface**. For **each row** below, click the named
**Add input** or **Add output** button, set **Port name**, then select the exact
**Port type**. Use the alias table above to identify each exact record contract.

| Click | Set Port name | Select Port type |
| --- | --- | --- |
| **Public inputs → Add input** | `status` | `P.RunStatus` |
| **Public inputs → Add input** | `accepted` | `boolean` |
| **Public inputs → Add input** | `initializing` | `boolean` |
| **Public inputs → Add input** | `nextNow` | `integer` |
| **Public inputs → Add input** | `missJob` | `P.Job` |
| **Public inputs → Add input** | `miss` | `boolean` |
| **Public inputs → Add input** | `active` | `boolean` |
| **Public inputs → Add input** | `diagnostic` | `boolean` |
| **Public outputs → Add output** | `status` | `P.RunStatus` |

**Expected:** the interface lists **8 inputs** and **1 outputs** with the names
above. Fix missing/unresolved types before placing nodes.

**Step 3 — Place and configure every node**

1. Click **Behavior → Composition**. If needed, click **Show library** and
   **Show inspector**.
2. In **Execution limits**, select **Execution profile → Collection processing**.
3. Work down the next table in order. Search for the stated palette item and
   click its **Add** button. Select the newly placed node.
4. Set **Local node ID** to the first column exactly; click outside the field
   to apply it. Then follow that row's field/type/mode action and every input
   source instruction. X/Y coordinates are optional layout values.
5. For a Record field, bind its record input before choosing **Field to
   extract**. For Make record, choose **Constructed record type** before
   entering its field bindings.



| Set Local node ID | Click / configure | Set these input sources | Optional X, Y |
| --- | --- | --- | --- |
| `n1` | Search **Not** → **Add** | **value source** → **Input · active** | `0, 0` |
| `n2` | Search **Or** → **Add** | **left source** → **Input · miss**<br>**right source** → **n1.result** | `340, 0` |
| `n3` | Search **Select** → **Add** | **condition source** → **Input · initializing**<br>**falseValue source** → **Typed literal**; string `simulated_complete`<br>**trueValue source** → **Typed literal**; string `analytical_complete` | `680, 0` |
| `n4` | Search **Select** → **Add** | **condition source** → **Input · diagnostic**<br>**falseValue source** → **n3.result**<br>**trueValue source** → **Typed literal**; string `witness_complete` | `1020, 0` |
| `n5` | Search **Select** → **Add** | **condition source** → **Input · initializing**<br>**falseValue source** → **Typed literal**; string `running`<br>**trueValue source** → **Typed literal**; string `initialized` | `0, 200` |
| `n6` | Search **Select** → **Add** | **condition source** → **n2.result**<br>**falseValue source** → **n5.result**<br>**trueValue source** → **n4.result** | `340, 200` |
| `n7` | Search **Select** → **Add** | **condition source** → **Input · miss**<br>**falseValue source** → **n6.result**<br>**trueValue source** → **Typed literal**; string `unschedulable_simulated` | `680, 200` |
| `n8` | Search **Select** → **Add** | **condition source** → **Input · diagnostic**<br>**falseValue source** → **Typed literal**; integer `0`<br>**trueValue source** → **Typed literal**; integer `-1` | `1020, 200` |
| `n9` | Search **Select** → **Add** | **condition source** → **n2.result**<br>**falseValue source** → **Typed literal**; integer `-1`<br>**trueValue source** → **n8.result** | `0, 400` |
| `n10` | Search **Select** → **Add** | **condition source** → **Input · miss**<br>**falseValue source** → **n9.result**<br>**trueValue source** → **Typed literal**; integer `4` | `340, 400` |
| `n11` | Search **Select** → **Add** | **condition source** → **Input · initializing**<br>**falseValue source** → **Typed literal**; string `all required feasibility intervals completed`<br>**trueValue source** → **Typed literal**; string `all assigned cores analytically proved` | `680, 400` |
| `n12` | Search **Select** → **Add** | **condition source** → **Input · diagnostic**<br>**falseValue source** → **n11.result**<br>**trueValue source** → **Typed literal**; string `bounded diagnostic run completed` | `1020, 400` |
| `n13` | Search **Select** → **Add** | **condition source** → **Input · initializing**<br>**falseValue source** → **Typed literal**; string `tick committed`<br>**trueValue source** → **Typed literal**; string `initialized with time-zero releases` | `0, 600` |
| `n14` | Search **Select** → **Add** | **condition source** → **n2.result**<br>**falseValue source** → **n13.result**<br>**trueValue source** → **n12.result** | `340, 600` |
| `n15` | Search **Select** → **Add** | **condition source** → **Input · miss**<br>**falseValue source** → **n14.result**<br>**trueValue source** → **Typed literal**; string `unfinished job at absolute deadline` | `680, 600` |
| `n16` | Search **Not** → **Add** | **value source** → **Input · initializing** | `1020, 600` |
| `n17` | Search **Select** → **Add** | **condition source** → **Input · miss**<br>**falseValue source** → **Typed literal**; integer `0`<br>**trueValue source** → **Input · nextNow** | `0, 800` |
| `n18` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → coreId** | **value source** → **Input · missJob** | `340, 800` |
| `n19` | Search **Select** → **Add** | **condition source** → **Input · miss**<br>**falseValue source** → **Typed literal**; integer `0`<br>**trueValue source** → **n18.result** | `680, 800` |
| `n20` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → taskId** | **value source** → **Input · missJob** | `1020, 800` |
| `n21` | Search **Select** → **Add** | **condition source** → **Input · miss**<br>**falseValue source** → **Typed literal**; string **empty text**<br>**trueValue source** → **n20.result** | `0, 1000` |
| `n22` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → jobNumber** | **value source** → **Input · missJob** | `340, 1000` |
| `n23` | Search **Select** → **Add** | **condition source** → **Input · miss**<br>**falseValue source** → **Typed literal**; integer `0`<br>**trueValue source** → **n22.result** | `680, 1000` |
| `n24` | Search **Make record** → **Add**; **Constructed record type → P.RunStatus** first, then fill its fields | **deadlineMiss source** → **Input · miss**<br>**exitCode source** → **n10.result**<br>**firstMissTime source** → **n17.result**<br>**initialized source** → **Typed literal**; Boolean **true**<br>**message source** → **n15.result**<br>**missCoreId source** → **n19.result**<br>**missJobNumber source** → **n23.result**<br>**missTaskId source** → **n21.result**<br>**simulationUsed source** → **n16.result**<br>**status source** → **n7.result**<br>**stopped source** → **n2.result** | `1020, 1000` |
| `n25` | Search **Select** → **Add** | **condition source** → **Input · accepted**<br>**falseValue source** → **Input · status**<br>**trueValue source** → **n24.result** | `0, 1200` |

**Expected:** all **25 nodes** exist and every row's input controls have a
source. A red Unbound or Unresolved control still needs correction.

**Step 4 — Bind the public outputs and validate**

In the right inspector, scroll to **Public output bindings**. Set each named
output's source as follows:



| Public output control | Choose its source |
| --- | --- |
| **Output status source** | **n25.result** |

Click **Validate composition**. Expect a notice beginning **Valid typed
composition**, with no validation issue list. This checks the graph's structure
and exact types; it does not by itself prove the mathematical result.



**Step 5 — Record the test status honestly**

This reference helper has **no supplied standalone definition case**. Do not
copy an observed output into Expected and call it independent verification.
You may enter a paper-derived helper example from the learning guide. Otherwise
record **structure validated; behavior awaiting parent tests**, then assemble
and test its calling public root ([C085](#component-c085), [C101](#component-c101)).

A zero-case test report is **Unverified**. Publishing this helper for parent
assembly does not change that status.


**Step 6 — Publish, export and stop this component lesson**

1. Click **File → Install bundle**. Expect **Exact bundle installed**.
2. Click **File → Export bundle**. Keep the downloaded JSON; optionally rename
   a saved copy to `C084-run-status.bundle.json`.
3. Record `C084 → practice.sdl.scheduling.project.run-status @ 1.0.0` and the actual exported root
   digest in your learning log. Do not copy the reference digest.
4. When a later table says **Add My C084**, search for your published display
   name and add that component. Do not import its bundle over the parent draft.

**Stop:** the required nodes, ports and output bindings are present; validation
succeeds; the helper is marked awaiting independent/parent tests; and your personal
bundle has been exported. Start the next component only after saving this one.

<a id="component-c085"></a>

### C085 · initialize

Reference package: `sdl.scheduling.project.initialize` @ `1.0.0`

Portable initialization: validate assigned tasks and proof plans, release positive-work time-zero jobs once, and preserve independent job identities.

Reference profile: `collections`. Exact Data contracts used: `P`.


**Step 1 — Open a blank calculation and name it**

1. In the full Calculation editor, click **File → New definition**. Keep an
   export of the previous component before replacing its draft.
2. Click **Contract → Definition identity & description**. Enter these values:

| Field | Enter |
| --- | --- |
| Namespaced ID | `practice.sdl.scheduling.project.initialize` |
| Exact version | `1.0.0` |
| Display name | `My C085 · initialize` |
| Author | Your own name |
| License | `MIT` |
| Design level | Component |
| Description | Explain the purpose stated immediately above in your own words |

**Expected:** the editor title identifies your personal component. The reference
package identity above is only a lookup key, not the ID to publish over.

**Step 2 — Enable its types and add its ports**

1. Click **File** and scroll inside the command panel to **Structured data &
   contracts**. Expand it. Click **Enable structured data** if it is shown.
2. In **Installed data contract**, select and **Embed data contract** for: **P** = `sdl.scheduling.project @ 1.0.0`.
3. Confirm those contract names appear below the picker.

Click **Structure → Typed interface**. For **each row** below, click the named
**Add input** or **Add output** button, set **Port name**, then select the exact
**Port type**. **P.Task** means the Task record from P, not a collection;
**collection&lt;P.Task&gt;** means its record collection.

| Click | Set Port name | Select Port type |
| --- | --- | --- |
| **Public inputs → Add input** | `tasks` | `collection<P.Task>` |
| **Public inputs → Add input** | `cores` | `collection<P.Core>` |
| **Public inputs → Add input** | `jobs` | `collection<P.Job>` |
| **Public inputs → Add input** | `intervals` | `collection<P.Interval>` |
| **Public inputs → Add input** | `request` | `P.Request` |
| **Public inputs → Add input** | `now` | `integer` |
| **Public inputs → Add input** | `status` | `P.RunStatus` |
| **Public outputs → Add output** | `newJobs` | `collection<P.Job>` |
| **Public outputs → Add output** | `nextNow` | `integer` |
| **Public outputs → Add output** | `newStatus` | `P.RunStatus` |
| **Public outputs → Add output** | `accepted` | `boolean` |
| **Public outputs → Add output** | `complete` | `boolean` |
| **Public outputs → Add output** | `reason` | `string` |
| **Public outputs → Add output** | `stopped` | `boolean` |

**Expected:** the interface lists **7 inputs** and **7 outputs** with the names
above. Fix missing/unresolved types before placing nodes.

**Step 3 — Place and configure every node**

1. Click **Behavior → Composition**. If needed, click **Show library** and
   **Show inspector**.
2. In **Execution limits**, select **Execution profile → Collection processing**.
3. Work down the next table in order. Search for the stated palette item and
   click its **Add** button. Select the newly placed node.
4. Set **Local node ID** to the first column exactly; click outside the field
   to apply it. Then follow that row's field/type/mode action and every input
   source instruction. X/Y coordinates are optional layout values.
5. For a Record field, bind its record input before choosing **Field to
   extract**. For Make record, choose **Constructed record type** before
   entering its field bindings.



| Set Local node ID | Click / configure | Set these input sources | Optional X, Y |
| --- | --- | --- | --- |
| `n1` | Search **My C075** → **Add**; use [your C075](#component-c075); **Execution mode → Once** | **cores source** → **Input · cores**<br>**intervals source** → **Input · intervals**<br>**request source** → **Input · request**<br>**tasks source** → **Input · tasks** | `0, 0` |
| `n2` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → initialized** | **value source** → **Input · status** | `340, 0` |
| `n3` | Search **Not** → **Add** | **value source** → **n2.result** | `680, 0` |
| `n4` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → stopped** | **value source** → **Input · status** | `1020, 0` |
| `n5` | Search **Not** → **Add** | **value source** → **n4.result** | `0, 200` |
| `n6` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → deadlineMiss** | **value source** → **Input · status** | `340, 200` |
| `n7` | Search **Not** → **Add** | **value source** → **n6.result** | `680, 200` |
| `n8` | Search **Equal** → **Add** | **left source** → **Input · now**<br>**right source** → **Typed literal**; integer `0` | `1020, 200` |
| `n9` | Search **Collection count** → **Add** | **values source** → **Input · jobs** | `0, 400` |
| `n10` | Search **Equal** → **Add** | **left source** → **n9.result**<br>**right source** → **Typed literal**; integer `0` | `340, 400` |
| `n11` | Search **And** → **Add** | **left source** → **n1.valid**<br>**right source** → **n3.result** | `680, 400` |
| `n12` | Search **And** → **Add** | **left source** → **n11.result**<br>**right source** → **n5.result** | `1020, 400` |
| `n13` | Search **And** → **Add** | **left source** → **n12.result**<br>**right source** → **n7.result** | `0, 600` |
| `n14` | Search **And** → **Add** | **left source** → **n13.result**<br>**right source** → **n8.result** | `340, 600` |
| `n15` | Search **And** → **Add** | **left source** → **n14.result**<br>**right source** → **n10.result** | `680, 600` |
| `n16` | Search **Select** → **Add** | **condition source** → **n15.result**<br>**falseValue source** → **Typed literal**; exact **collection<P.Task>**; leave **0 records**<br>**trueValue source** → **Input · tasks** | `1020, 600` |
| `n17` | Search **My C081** → **Add**; use [your C081](#component-c081); **Execution mode → Fold collection**; **Maximum iterations → 16**; **Iteration evidence → Summary only** | **before source** → **Typed literal**; integer `0`<br>**intervals source** → **Input · intervals**<br>**now source** → **Typed literal**; integer `0`<br>**value source** → **Typed literal**; exact **collection<P.Job>**; leave **0 records**<br>**values source** → **n16.result** | `0, 800` |
| `n18` | Search **My C082** → **Add**; use [your C082](#component-c082); **Execution mode → Fold collection**; **Maximum iterations → 16**; **Iteration evidence → Summary only** | **now source** → **Typed literal**; integer `0`<br>**value source** → **Typed literal**; Boolean **false**<br>**values source** → **Input · intervals** | `340, 800` |
| `n19` | Search **My C083** → **Add**; use [your C083](#component-c083); **Execution mode → Fold collection**; **Maximum iterations → 16**; **Iteration evidence → Summary only** | **value source** → **Typed literal**; Boolean **false**<br>**values source** → **Input · intervals** | `680, 800` |
| `n20` | Search **And** → **Add** | **left source** → **n1.valid**<br>**right source** → **n17.completed** | `1020, 800` |
| `n21` | Search **And** → **Add** | **left source** → **n20.result**<br>**right source** → **n18.completed** | `0, 1000` |
| `n22` | Search **And** → **Add** | **left source** → **n21.result**<br>**right source** → **n19.completed** | `340, 1000` |
| `n23` | Search **And** → **Add** | **left source** → **n15.result**<br>**right source** → **n22.result** | `680, 1000` |
| `n24` | Search **My C084** → **Add**; use [your C084](#component-c084); **Execution mode → Once** | **accepted source** → **n23.result**<br>**active source** → **n18.result**<br>**diagnostic source** → **n19.result**<br>**initializing source** → **Typed literal**; Boolean **true**<br>**miss source** → **Typed literal**; Boolean **false**<br>**missJob source** → **Typed literal**; enter [L062](#literal-l062) using the literal-entry instructions above<br>**nextNow source** → **Input · now**<br>**status source** → **Input · status** | `1020, 1000` |
| `n25` | Search **Select** → **Add** | **condition source** → **n23.result**<br>**falseValue source** → **Typed literal**; string `already_initialized_or_invalid_fresh_start`<br>**trueValue source** → **Typed literal**; string `accepted` | `0, 1200` |
| `n26` | Search **Select** → **Add** | **condition source** → **n22.result**<br>**falseValue source** → **Typed literal**; string `resource_limit_or_invalid_owned_configuration`<br>**trueValue source** → **n25.result** | `340, 1200` |
| `n27` | Search **Select** → **Add** | **condition source** → **n23.result**<br>**falseValue source** → **Input · jobs**<br>**trueValue source** → **n17.result** | `680, 1200` |
| `n28` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → stopped** | **value source** → **n24.status** | `1020, 1200` |

**Expected:** all **28 nodes** exist and every row's input controls have a
source. A red Unbound or Unresolved control still needs correction.

**Step 4 — Bind the public outputs and validate**

In the right inspector, scroll to **Public output bindings**. Set each named
output's source as follows:



| Public output control | Choose its source |
| --- | --- |
| **Output accepted source** | **n23.result** |
| **Output complete source** | **n22.result** |
| **Output newJobs source** | **n27.result** |
| **Output newStatus source** | **n24.status** |
| **Output nextNow source** | **Input · now** |
| **Output reason source** | **n26.result** |
| **Output stopped source** | **n28.result** |

Click **Validate composition**. Expect a notice beginning **Valid typed
composition**, with no validation issue list. This checks the graph's structure
and exact types; it does not by itself prove the mathematical result.



**Step 5 — Enter and run its 3 independent definition cases**

1. Click **Execution → Evaluate & test**.
2. Click **Add test case** for the first numbered case below. Set **Test name**
   to that case's title.
3. For each Input row, fill **Test input PORT**. For each Expected row, fill
   **Expected PORT**. Enter every declared field and preserve the exact record
   type; use the linked literal's field list for structured values.
4. Repeat **Add test case** for the remaining cases. **Selected test** lets you
   return to a case; the interface has no Duplicate test case button.
5. Click **Run definition tests**. Expect all **3 cases** to pass. Stop and
   inspect a failed output before installing this version.

The following values were supplied independently in the reference; they are
not copied from an evaluation of the graph you have just built.

Native definition cases (complete public inputs and expected outputs):

**1. Two independent time-zero jobs**

| Direction | Port | Value |
| --- | --- | --- |
| Input | `cores` | [L063](#literal-l063) |
| Input | `intervals` | [L064](#literal-l064) |
| Input | `jobs` | `collection<P.Job>[]` |
| Input | `now` | `0` |
| Input | `request` | [L003](#literal-l003) |
| Input | `status` | [L065](#literal-l065) |
| Input | `tasks` | [L066](#literal-l066) |
| Expected | `accepted` | `true` |
| Expected | `complete` | `true` |
| Expected | `newJobs` | [L067](#literal-l067) |
| Expected | `newStatus` | [L068](#literal-l068) |
| Expected | `nextNow` | `0` |
| Expected | `reason` | `"accepted"` |
| Expected | `stopped` | `false` |


**2. Zero work and future offset create no active job**

| Direction | Port | Value |
| --- | --- | --- |
| Input | `cores` | [L063](#literal-l063) |
| Input | `intervals` | [L064](#literal-l064) |
| Input | `jobs` | `collection<P.Job>[]` |
| Input | `now` | `0` |
| Input | `request` | [L069](#literal-l069) |
| Input | `status` | [L065](#literal-l065) |
| Input | `tasks` | [L070](#literal-l070) |
| Expected | `accepted` | `true` |
| Expected | `complete` | `true` |
| Expected | `newJobs` | `collection<P.Job>[]` |
| Expected | `newStatus` | [L068](#literal-l068) |
| Expected | `nextNow` | `0` |
| Expected | `reason` | `"accepted"` |
| Expected | `stopped` | `false` |


**3. Fresh reinitialization is denied without changing jobs**

| Direction | Port | Value |
| --- | --- | --- |
| Input | `cores` | [L063](#literal-l063) |
| Input | `intervals` | [L064](#literal-l064) |
| Input | `jobs` | [L067](#literal-l067) |
| Input | `now` | `0` |
| Input | `request` | [L003](#literal-l003) |
| Input | `status` | [L068](#literal-l068) |
| Input | `tasks` | [L066](#literal-l066) |
| Expected | `accepted` | `false` |
| Expected | `complete` | `true` |
| Expected | `newJobs` | [L067](#literal-l067) |
| Expected | `newStatus` | [L068](#literal-l068) |
| Expected | `nextNow` | `0` |
| Expected | `reason` | `"already_initialized_or_invalid_fresh_start"` |
| Expected | `stopped` | `false` |


**Step 6 — Publish, export and stop this component lesson**

1. Click **File → Install bundle**. Expect **Exact bundle installed**.
2. Click **File → Export bundle**. Keep the downloaded JSON; optionally rename
   a saved copy to `C085-initialize.bundle.json`.
3. Record `C085 → practice.sdl.scheduling.project.initialize @ 1.0.0` and the actual exported root
   digest in your learning log. Do not copy the reference digest.
4. When a later table says **Add My C085**, search for your published display
   name and add that component. Do not import its bundle over the parent draft.

**Stop:** the required nodes, ports and output bindings are present; validation
succeeds; all 3 supplied cases pass; and your personal
bundle has been exported. Start the next component only after saving this one.

<a id="component-c086"></a>

### C086 · find-task-step

Reference package: `sdl.scheduling.project.find-task-step` @ `1.0.0`

Look up immutable task parameters by exact taskId.

Reference profile: `collections`. Exact Data contracts used: `P`.


**Step 1 — Open a blank calculation and name it**

1. In the full Calculation editor, click **File → New definition**. Keep an
   export of the previous component before replacing its draft.
2. Click **Contract → Definition identity & description**. Enter these values:

| Field | Enter |
| --- | --- |
| Namespaced ID | `practice.sdl.scheduling.project.find-task-step` |
| Exact version | `1.0.0` |
| Display name | `My C086 · find-task-step` |
| Author | Your own name |
| License | `MIT` |
| Design level | Component |
| Description | Explain the purpose stated immediately above in your own words |

**Expected:** the editor title identifies your personal component. The reference
package identity above is only a lookup key, not the ID to publish over.

**Step 2 — Enable its types and add its ports**

1. Click **File** and scroll inside the command panel to **Structured data &
   contracts**. Expand it. Click **Enable structured data** if it is shown.
2. In **Installed data contract**, select and **Embed data contract** for: **P** = `sdl.scheduling.project @ 1.0.0`.
3. Confirm those contract names appear below the picker.

Click **Structure → Typed interface**. For **each row** below, click the named
**Add input** or **Add output** button, set **Port name**, then select the exact
**Port type**. **P.Task** means the Task record from P, not a collection;
**collection&lt;P.Task&gt;** means its record collection.

| Click | Set Port name | Select Port type |
| --- | --- | --- |
| **Public inputs → Add input** | `value` | `P.Task` |
| **Public inputs → Add input** | `item` | `P.Task` |
| **Public inputs → Add input** | `taskId` | `string` |
| **Public outputs → Add output** | `value` | `P.Task` |

**Expected:** the interface lists **3 inputs** and **1 outputs** with the names
above. Fix missing/unresolved types before placing nodes.

**Step 3 — Place and configure every node**

1. Click **Behavior → Composition**. If needed, click **Show library** and
   **Show inspector**.
2. In **Execution limits**, select **Execution profile → Collection processing**.
3. Work down the next table in order. Search for the stated palette item and
   click its **Add** button. Select the newly placed node.
4. Set **Local node ID** to the first column exactly; click outside the field
   to apply it. Then follow that row's field/type/mode action and every input
   source instruction. X/Y coordinates are optional layout values.
5. For a Record field, bind its record input before choosing **Field to
   extract**. For Make record, choose **Constructed record type** before
   entering its field bindings.



| Set Local node ID | Click / configure | Set these input sources | Optional X, Y |
| --- | --- | --- | --- |
| `n1` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → taskId** | **value source** → **Input · item** | `0, 0` |
| `n2` | Search **Equal** → **Add** | **left source** → **n1.result**<br>**right source** → **Input · taskId** | `340, 0` |
| `n3` | Search **Select** → **Add** | **condition source** → **n2.result**<br>**falseValue source** → **Input · value**<br>**trueValue source** → **Input · item** | `680, 0` |

**Expected:** all **3 nodes** exist and every row's input controls have a
source. A red Unbound or Unresolved control still needs correction.

**Step 4 — Bind the public outputs and validate**

In the right inspector, scroll to **Public output bindings**. Set each named
output's source as follows:



| Public output control | Choose its source |
| --- | --- |
| **Output value source** | **n3.result** |

Click **Validate composition**. Expect a notice beginning **Valid typed
composition**, with no validation issue list. This checks the graph's structure
and exact types; it does not by itself prove the mathematical result.



**Step 5 — Record the test status honestly**

This reference helper has **no supplied standalone definition case**. Do not
copy an observed output into Expected and call it independent verification.
You may enter a paper-derived helper example from the learning guide. Otherwise
record **structure validated; behavior awaiting parent tests**, then assemble
and test its calling public root ([C101](#component-c101)).

A zero-case test report is **Unverified**. Publishing this helper for parent
assembly does not change that status.


**Step 6 — Publish, export and stop this component lesson**

1. Click **File → Install bundle**. Expect **Exact bundle installed**.
2. Click **File → Export bundle**. Keep the downloaded JSON; optionally rename
   a saved copy to `C086-find-task-step.bundle.json`.
3. Record `C086 → practice.sdl.scheduling.project.find-task-step @ 1.0.0` and the actual exported root
   digest in your learning log. Do not copy the reference digest.
4. When a later table says **Add My C086**, search for your published display
   name and add that component. Do not import its bundle over the parent draft.

**Stop:** the required nodes, ports and output bindings are present; validation
succeeds; the helper is marked awaiting independent/parent tests; and your personal
bundle has been exported. Start the next component only after saving this one.

<a id="component-c087"></a>

### C087 · valid-job-identity

Reference package: `sdl.scheduling.project.valid-job-identity` @ `1.0.0`

An active Job matches its immutable Task and retains strictly positive bounded work.

Reference profile: `collections`. Exact Data contracts used: `P`.


**Step 1 — Open a blank calculation and name it**

1. In the full Calculation editor, click **File → New definition**. Keep an
   export of the previous component before replacing its draft.
2. Click **Contract → Definition identity & description**. Enter these values:

| Field | Enter |
| --- | --- |
| Namespaced ID | `practice.sdl.scheduling.project.valid-job-identity` |
| Exact version | `1.0.0` |
| Display name | `My C087 · valid-job-identity` |
| Author | Your own name |
| License | `MIT` |
| Design level | Component |
| Description | Explain the purpose stated immediately above in your own words |

**Expected:** the editor title identifies your personal component. The reference
package identity above is only a lookup key, not the ID to publish over.

**Step 2 — Enable its types and add its ports**

1. Click **File** and scroll inside the command panel to **Structured data &
   contracts**. Expand it. Click **Enable structured data** if it is shown.
2. In **Installed data contract**, select and **Embed data contract** for: **P** = `sdl.scheduling.project @ 1.0.0`.
3. Confirm those contract names appear below the picker.

Click **Structure → Typed interface**. For **each row** below, click the named
**Add input** or **Add output** button, set **Port name**, then select the exact
**Port type**. **P.Task** means the Task record from P, not a collection;
**collection&lt;P.Task&gt;** means its record collection.

| Click | Set Port name | Select Port type |
| --- | --- | --- |
| **Public inputs → Add input** | `job` | `P.Job` |
| **Public inputs → Add input** | `task` | `P.Task` |
| **Public outputs → Add output** | `valid` | `boolean` |

**Expected:** the interface lists **2 inputs** and **1 outputs** with the names
above. Fix missing/unresolved types before placing nodes.

**Step 3 — Place and configure every node**

1. Click **Behavior → Composition**. If needed, click **Show library** and
   **Show inspector**.
2. In **Execution limits**, select **Execution profile → Collection processing**.
3. Work down the next table in order. Search for the stated palette item and
   click its **Add** button. Select the newly placed node.
4. Set **Local node ID** to the first column exactly; click outside the field
   to apply it. Then follow that row's field/type/mode action and every input
   source instruction. X/Y coordinates are optional layout values.
5. For a Record field, bind its record input before choosing **Field to
   extract**. For Make record, choose **Constructed record type** before
   entering its field bindings.



| Set Local node ID | Click / configure | Set these input sources | Optional X, Y |
| --- | --- | --- | --- |
| `n1` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → taskId** | **value source** → **Input · job** | `0, 0` |
| `n2` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → taskId** | **value source** → **Input · task** | `340, 0` |
| `n3` | Search **Equal** → **Add** | **left source** → **n1.result**<br>**right source** → **n2.result** | `680, 0` |
| `n4` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → taskOrder** | **value source** → **Input · job** | `1020, 0` |
| `n5` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → order** | **value source** → **Input · task** | `0, 200` |
| `n6` | Search **Equal** → **Add** | **left source** → **n4.result**<br>**right source** → **n5.result** | `340, 200` |
| `n7` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → coreId** | **value source** → **Input · job** | `680, 200` |
| `n8` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → coreId** | **value source** → **Input · task** | `1020, 200` |
| `n9` | Search **Equal** → **Add** | **left source** → **n7.result**<br>**right source** → **n8.result** | `0, 400` |
| `n10` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → period** | **value source** → **Input · job** | `340, 400` |
| `n11` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → period** | **value source** → **Input · task** | `680, 400` |
| `n12` | Search **Equal** → **Add** | **left source** → **n10.result**<br>**right source** → **n11.result** | `1020, 400` |
| `n13` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → relativeDeadline** | **value source** → **Input · job** | `0, 600` |
| `n14` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → deadline** | **value source** → **Input · task** | `340, 600` |
| `n15` | Search **Equal** → **Add** | **left source** → **n13.result**<br>**right source** → **n14.result** | `680, 600` |
| `n16` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → remainingTime** | **value source** → **Input · job** | `1020, 600` |
| `n17` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → wcet** | **value source** → **Input · task** | `0, 800` |
| `n18` | Search **My C065** → **Add**; use [your C065](#component-c065); **Execution mode → Once** | **lower source** → **Typed literal**; integer `1`<br>**upper source** → **n17.result**<br>**value source** → **n16.result** | `340, 800` |
| `n19` | Search **And** → **Add** | **left source** → **n3.result**<br>**right source** → **n6.result** | `680, 800` |
| `n20` | Search **And** → **Add** | **left source** → **n19.result**<br>**right source** → **n9.result** | `1020, 800` |
| `n21` | Search **And** → **Add** | **left source** → **n20.result**<br>**right source** → **n12.result** | `0, 1000` |
| `n22` | Search **And** → **Add** | **left source** → **n21.result**<br>**right source** → **n15.result** | `340, 1000` |
| `n23` | Search **And** → **Add** | **left source** → **n22.result**<br>**right source** → **n18.valid** | `680, 1000` |

**Expected:** all **23 nodes** exist and every row's input controls have a
source. A red Unbound or Unresolved control still needs correction.

**Step 4 — Bind the public outputs and validate**

In the right inspector, scroll to **Public output bindings**. Set each named
output's source as follows:



| Public output control | Choose its source |
| --- | --- |
| **Output valid source** | **n23.result** |

Click **Validate composition**. Expect a notice beginning **Valid typed
composition**, with no validation issue list. This checks the graph's structure
and exact types; it does not by itself prove the mathematical result.



**Step 5 — Record the test status honestly**

This reference helper has **no supplied standalone definition case**. Do not
copy an observed output into Expected and call it independent verification.
You may enter a paper-derived helper example from the learning guide. Otherwise
record **structure validated; behavior awaiting parent tests**, then assemble
and test its calling public root ([C101](#component-c101)).

A zero-case test report is **Unverified**. Publishing this helper for parent
assembly does not change that status.


**Step 6 — Publish, export and stop this component lesson**

1. Click **File → Install bundle**. Expect **Exact bundle installed**.
2. Click **File → Export bundle**. Keep the downloaded JSON; optionally rename
   a saved copy to `C087-valid-job-identity.bundle.json`.
3. Record `C087 → practice.sdl.scheduling.project.valid-job-identity @ 1.0.0` and the actual exported root
   digest in your learning log. Do not copy the reference digest.
4. When a later table says **Add My C087**, search for your published display
   name and add that component. Do not import its bundle over the parent draft.

**Stop:** the required nodes, ports and output bindings are present; validation
succeeds; the helper is marked awaiting independent/parent tests; and your personal
bundle has been exported. Start the next component only after saving this one.

<a id="component-c088"></a>

### C088 · valid-job-time

Reference package: `sdl.scheduling.project.valid-job-time` @ `1.0.0`

Validate release congruence without multiplying an untrusted job number. Missing-task sentinels have a guarded divisor.

Reference profile: `collections`. Exact Data contracts used: `P`.


**Step 1 — Open a blank calculation and name it**

1. In the full Calculation editor, click **File → New definition**. Keep an
   export of the previous component before replacing its draft.
2. Click **Contract → Definition identity & description**. Enter these values:

| Field | Enter |
| --- | --- |
| Namespaced ID | `practice.sdl.scheduling.project.valid-job-time` |
| Exact version | `1.0.0` |
| Display name | `My C088 · valid-job-time` |
| Author | Your own name |
| License | `MIT` |
| Design level | Component |
| Description | Explain the purpose stated immediately above in your own words |

**Expected:** the editor title identifies your personal component. The reference
package identity above is only a lookup key, not the ID to publish over.

**Step 2 — Enable its types and add its ports**

1. Click **File** and scroll inside the command panel to **Structured data &
   contracts**. Expand it. Click **Enable structured data** if it is shown.
2. In **Installed data contract**, select and **Embed data contract** for: **P** = `sdl.scheduling.project @ 1.0.0`.
3. Confirm those contract names appear below the picker.

Click **Structure → Typed interface**. For **each row** below, click the named
**Add input** or **Add output** button, set **Port name**, then select the exact
**Port type**. **P.Task** means the Task record from P, not a collection;
**collection&lt;P.Task&gt;** means its record collection.

| Click | Set Port name | Select Port type |
| --- | --- | --- |
| **Public inputs → Add input** | `job` | `P.Job` |
| **Public inputs → Add input** | `task` | `P.Task` |
| **Public inputs → Add input** | `now` | `integer` |
| **Public outputs → Add output** | `valid` | `boolean` |

**Expected:** the interface lists **3 inputs** and **1 outputs** with the names
above. Fix missing/unresolved types before placing nodes.

**Step 3 — Place and configure every node**

1. Click **Behavior → Composition**. If needed, click **Show library** and
   **Show inspector**.
2. In **Execution limits**, select **Execution profile → Collection processing**.
3. Work down the next table in order. Search for the stated palette item and
   click its **Add** button. Select the newly placed node.
4. Set **Local node ID** to the first column exactly; click outside the field
   to apply it. Then follow that row's field/type/mode action and every input
   source instruction. X/Y coordinates are optional layout values.
5. For a Record field, bind its record input before choosing **Field to
   extract**. For Make record, choose **Constructed record type** before
   entering its field bindings.



| Set Local node ID | Click / configure | Set these input sources | Optional X, Y |
| --- | --- | --- | --- |
| `n1` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → releaseTime** | **value source** → **Input · job** | `0, 0` |
| `n2` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → jobNumber** | **value source** → **Input · job** | `340, 0` |
| `n3` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → absoluteDeadline** | **value source** → **Input · job** | `680, 0` |
| `n4` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → offset** | **value source** → **Input · task** | `1020, 0` |
| `n5` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → period** | **value source** → **Input · task** | `0, 200` |
| `n6` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → deadline** | **value source** → **Input · task** | `340, 200` |
| `n7` | Search **My C065** → **Add**; use [your C065](#component-c065); **Execution mode → Once** | **lower source** → **Typed literal**; integer `0`<br>**upper source** → **Typed literal**; integer `9007199253740991`<br>**value source** → **n1.result** | `680, 200` |
| `n8` | Search **Select** → **Add** | **condition source** → **n7.valid**<br>**falseValue source** → **Typed literal**; integer `0`<br>**trueValue source** → **n1.result** | `1020, 200` |
| `n9` | Search **Less than** → **Add** | **left source** → **Typed literal**; integer `0`<br>**right source** → **n5.result** | `0, 400` |
| `n10` | Search **Select** → **Add** | **condition source** → **n9.result**<br>**falseValue source** → **Typed literal**; integer `1`<br>**trueValue source** → **n5.result** | `340, 400` |
| `n11` | Search **Subtract** → **Add** | **left source** → **n8.result**<br>**right source** → **n4.result** | `680, 400` |
| `n12` | Search **Integer divide** → **Add** | **left source** → **n11.result**<br>**right source** → **n10.result** | `1020, 400` |
| `n13` | Search **Multiply** → **Add** | **left source** → **n12.result**<br>**right source** → **n10.result** | `0, 600` |
| `n14` | Search **Subtract** → **Add** | **left source** → **n11.result**<br>**right source** → **n13.result** | `340, 600` |
| `n15` | Search **Add** → **Add** | **left source** → **n12.result**<br>**right source** → **Typed literal**; integer `1` | `680, 600` |
| `n16` | Search **Add** → **Add** | **left source** → **n8.result**<br>**right source** → **n6.result** | `1020, 600` |
| `n17` | Search **Less or equal** → **Add** | **left source** → **n4.result**<br>**right source** → **n1.result** | `0, 800` |
| `n18` | Search **Less or equal** → **Add** | **left source** → **n1.result**<br>**right source** → **Input · now** | `340, 800` |
| `n19` | Search **Equal** → **Add** | **left source** → **n14.result**<br>**right source** → **Typed literal**; integer `0` | `680, 800` |
| `n20` | Search **Equal** → **Add** | **left source** → **n2.result**<br>**right source** → **n15.result** | `1020, 800` |
| `n21` | Search **Equal** → **Add** | **left source** → **n3.result**<br>**right source** → **n16.result** | `0, 1000` |
| `n22` | Search **And** → **Add** | **left source** → **n7.valid**<br>**right source** → **n17.result** | `340, 1000` |
| `n23` | Search **And** → **Add** | **left source** → **n22.result**<br>**right source** → **n18.result** | `680, 1000` |
| `n24` | Search **And** → **Add** | **left source** → **n23.result**<br>**right source** → **n19.result** | `1020, 1000` |
| `n25` | Search **And** → **Add** | **left source** → **n24.result**<br>**right source** → **n20.result** | `0, 1200` |
| `n26` | Search **And** → **Add** | **left source** → **n25.result**<br>**right source** → **n21.result** | `340, 1200` |

**Expected:** all **26 nodes** exist and every row's input controls have a
source. A red Unbound or Unresolved control still needs correction.

**Step 4 — Bind the public outputs and validate**

In the right inspector, scroll to **Public output bindings**. Set each named
output's source as follows:



| Public output control | Choose its source |
| --- | --- |
| **Output valid source** | **n26.result** |

Click **Validate composition**. Expect a notice beginning **Valid typed
composition**, with no validation issue list. This checks the graph's structure
and exact types; it does not by itself prove the mathematical result.



**Step 5 — Record the test status honestly**

This reference helper has **no supplied standalone definition case**. Do not
copy an observed output into Expected and call it independent verification.
You may enter a paper-derived helper example from the learning guide. Otherwise
record **structure validated; behavior awaiting parent tests**, then assemble
and test its calling public root ([C101](#component-c101)).

A zero-case test report is **Unverified**. Publishing this helper for parent
assembly does not change that status.


**Step 6 — Publish, export and stop this component lesson**

1. Click **File → Install bundle**. Expect **Exact bundle installed**.
2. Click **File → Export bundle**. Keep the downloaded JSON; optionally rename
   a saved copy to `C088-valid-job-time.bundle.json`.
3. Record `C088 → practice.sdl.scheduling.project.valid-job-time @ 1.0.0` and the actual exported root
   digest in your learning log. Do not copy the reference digest.
4. When a later table says **Add My C088**, search for your published display
   name and add that component. Do not import its bundle over the parent draft.

**Stop:** the required nodes, ports and output bindings are present; validation
succeeds; the helper is marked awaiting independent/parent tests; and your personal
bundle has been exported. Start the next component only after saving this one.

<a id="component-c089"></a>

### C089 · count-job-identity-step

Reference package: `sdl.scheduling.project.count-job-identity-step` @ `1.0.0`

A Job identity includes taskId and jobNumber, never just taskId.

Reference profile: `collections`. Exact Data contracts used: `P`.


**Step 1 — Open a blank calculation and name it**

1. In the full Calculation editor, click **File → New definition**. Keep an
   export of the previous component before replacing its draft.
2. Click **Contract → Definition identity & description**. Enter these values:

| Field | Enter |
| --- | --- |
| Namespaced ID | `practice.sdl.scheduling.project.count-job-identity-step` |
| Exact version | `1.0.0` |
| Display name | `My C089 · count-job-identity-step` |
| Author | Your own name |
| License | `MIT` |
| Design level | Component |
| Description | Explain the purpose stated immediately above in your own words |

**Expected:** the editor title identifies your personal component. The reference
package identity above is only a lookup key, not the ID to publish over.

**Step 2 — Enable its types and add its ports**

1. Click **File** and scroll inside the command panel to **Structured data &
   contracts**. Expand it. Click **Enable structured data** if it is shown.
2. In **Installed data contract**, select and **Embed data contract** for: **P** = `sdl.scheduling.project @ 1.0.0`.
3. Confirm those contract names appear below the picker.

Click **Structure → Typed interface**. For **each row** below, click the named
**Add input** or **Add output** button, set **Port name**, then select the exact
**Port type**. Use the alias table above to identify each exact record contract.

| Click | Set Port name | Select Port type |
| --- | --- | --- |
| **Public inputs → Add input** | `value` | `integer` |
| **Public inputs → Add input** | `item` | `P.Job` |
| **Public inputs → Add input** | `taskId` | `string` |
| **Public inputs → Add input** | `jobNumber` | `integer` |
| **Public outputs → Add output** | `value` | `integer` |

**Expected:** the interface lists **4 inputs** and **1 outputs** with the names
above. Fix missing/unresolved types before placing nodes.

**Step 3 — Place and configure every node**

1. Click **Behavior → Composition**. If needed, click **Show library** and
   **Show inspector**.
2. In **Execution limits**, select **Execution profile → Collection processing**.
3. Work down the next table in order. Search for the stated palette item and
   click its **Add** button. Select the newly placed node.
4. Set **Local node ID** to the first column exactly; click outside the field
   to apply it. Then follow that row's field/type/mode action and every input
   source instruction. X/Y coordinates are optional layout values.
5. For a Record field, bind its record input before choosing **Field to
   extract**. For Make record, choose **Constructed record type** before
   entering its field bindings.



| Set Local node ID | Click / configure | Set these input sources | Optional X, Y |
| --- | --- | --- | --- |
| `n1` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → taskId** | **value source** → **Input · item** | `0, 0` |
| `n2` | Search **Equal** → **Add** | **left source** → **n1.result**<br>**right source** → **Input · taskId** | `340, 0` |
| `n3` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → jobNumber** | **value source** → **Input · item** | `680, 0` |
| `n4` | Search **Equal** → **Add** | **left source** → **n3.result**<br>**right source** → **Input · jobNumber** | `1020, 0` |
| `n5` | Search **And** → **Add** | **left source** → **n2.result**<br>**right source** → **n4.result** | `0, 200` |
| `n6` | Search **Select** → **Add** | **condition source** → **n5.result**<br>**falseValue source** → **Typed literal**; integer `0`<br>**trueValue source** → **Typed literal**; integer `1` | `340, 200` |
| `n7` | Search **Add** → **Add** | **left source** → **Input · value**<br>**right source** → **n6.result** | `680, 200` |

**Expected:** all **7 nodes** exist and every row's input controls have a
source. A red Unbound or Unresolved control still needs correction.

**Step 4 — Bind the public outputs and validate**

In the right inspector, scroll to **Public output bindings**. Set each named
output's source as follows:



| Public output control | Choose its source |
| --- | --- |
| **Output value source** | **n7.result** |

Click **Validate composition**. Expect a notice beginning **Valid typed
composition**, with no validation issue list. This checks the graph's structure
and exact types; it does not by itself prove the mathematical result.



**Step 5 — Record the test status honestly**

This reference helper has **no supplied standalone definition case**. Do not
copy an observed output into Expected and call it independent verification.
You may enter a paper-derived helper example from the learning guide. Otherwise
record **structure validated; behavior awaiting parent tests**, then assemble
and test its calling public root ([C101](#component-c101)).

A zero-case test report is **Unverified**. Publishing this helper for parent
assembly does not change that status.


**Step 6 — Publish, export and stop this component lesson**

1. Click **File → Install bundle**. Expect **Exact bundle installed**.
2. Click **File → Export bundle**. Keep the downloaded JSON; optionally rename
   a saved copy to `C089-count-job-identity-step.bundle.json`.
3. Record `C089 → practice.sdl.scheduling.project.count-job-identity-step @ 1.0.0` and the actual exported root
   digest in your learning log. Do not copy the reference digest.
4. When a later table says **Add My C089**, search for your published display
   name and add that component. Do not import its bundle over the parent draft.

**Stop:** the required nodes, ports and output bindings are present; validation
succeeds; the helper is marked awaiting independent/parent tests; and your personal
bundle has been exported. Start the next component only after saving this one.

<a id="component-c090"></a>

### C090 · valid-job-step

Reference package: `sdl.scheduling.project.valid-job-step` @ `1.0.0`

Validate active Jobs and reject an overdue warm start on an active core. Frozen-core snapshots are excluded.

Reference profile: `collections`. Exact Data contracts used: `P`.


**Step 1 — Open a blank calculation and name it**

1. In the full Calculation editor, click **File → New definition**. Keep an
   export of the previous component before replacing its draft.
2. Click **Contract → Definition identity & description**. Enter these values:

| Field | Enter |
| --- | --- |
| Namespaced ID | `practice.sdl.scheduling.project.valid-job-step` |
| Exact version | `1.0.0` |
| Display name | `My C090 · valid-job-step` |
| Author | Your own name |
| License | `MIT` |
| Design level | Component |
| Description | Explain the purpose stated immediately above in your own words |

**Expected:** the editor title identifies your personal component. The reference
package identity above is only a lookup key, not the ID to publish over.

**Step 2 — Enable its types and add its ports**

1. Click **File** and scroll inside the command panel to **Structured data &
   contracts**. Expand it. Click **Enable structured data** if it is shown.
2. In **Installed data contract**, select and **Embed data contract** for: **P** = `sdl.scheduling.project @ 1.0.0`.
3. Confirm those contract names appear below the picker.

Click **Structure → Typed interface**. For **each row** below, click the named
**Add input** or **Add output** button, set **Port name**, then select the exact
**Port type**. **P.Task** means the Task record from P, not a collection;
**collection&lt;P.Task&gt;** means its record collection.

| Click | Set Port name | Select Port type |
| --- | --- | --- |
| **Public inputs → Add input** | `value` | `boolean` |
| **Public inputs → Add input** | `item` | `P.Job` |
| **Public inputs → Add input** | `tasks` | `collection<P.Task>` |
| **Public inputs → Add input** | `jobs` | `collection<P.Job>` |
| **Public inputs → Add input** | `intervals` | `collection<P.Interval>` |
| **Public inputs → Add input** | `now` | `integer` |
| **Public outputs → Add output** | `value` | `boolean` |

**Expected:** the interface lists **6 inputs** and **1 outputs** with the names
above. Fix missing/unresolved types before placing nodes.

**Step 3 — Place and configure every node**

1. Click **Behavior → Composition**. If needed, click **Show library** and
   **Show inspector**.
2. In **Execution limits**, select **Execution profile → Collection processing**.
3. Work down the next table in order. Search for the stated palette item and
   click its **Add** button. Select the newly placed node.
4. Set **Local node ID** to the first column exactly; click outside the field
   to apply it. Then follow that row's field/type/mode action and every input
   source instruction. X/Y coordinates are optional layout values.
5. For a Record field, bind its record input before choosing **Field to
   extract**. For Make record, choose **Constructed record type** before
   entering its field bindings.



| Set Local node ID | Click / configure | Set these input sources | Optional X, Y |
| --- | --- | --- | --- |
| `n1` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → taskId** | **value source** → **Input · item** | `0, 0` |
| `n2` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → jobNumber** | **value source** → **Input · item** | `340, 0` |
| `n3` | Search **My C086** → **Add**; use [your C086](#component-c086); **Execution mode → Fold collection**; **Maximum iterations → 16**; **Iteration evidence → Summary only** | **taskId source** → **n1.result**<br>**value source** → **Typed literal**; enter [L010](#literal-l010) using the literal-entry instructions above<br>**values source** → **Input · tasks** | `680, 0` |
| `n4` | Search **My C087** → **Add**; use [your C087](#component-c087); **Execution mode → Once** | **job source** → **Input · item**<br>**task source** → **n3.result** | `1020, 0` |
| `n5` | Search **My C088** → **Add**; use [your C088](#component-c088); **Execution mode → Once** | **job source** → **Input · item**<br>**now source** → **Input · now**<br>**task source** → **n3.result** | `0, 200` |
| `n6` | Search **My C089** → **Add**; use [your C089](#component-c089); **Execution mode → Fold collection**; **Maximum iterations → 64**; **Iteration evidence → Summary only** | **jobNumber source** → **n2.result**<br>**taskId source** → **n1.result**<br>**value source** → **Typed literal**; integer `0`<br>**values source** → **Input · jobs** | `340, 200` |
| `n7` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → coreId** | **value source** → **Input · item** | `680, 200` |
| `n8` | Search **My C077** → **Add**; use [your C077](#component-c077); **Execution mode → Once** | **coreId source** → **n7.result**<br>**intervals source** → **Input · intervals**<br>**now source** → **Input · now** | `1020, 200` |
| `n9` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → absoluteDeadline** | **value source** → **Input · item** | `0, 400` |
| `n10` | Search **Less or equal** → **Add** | **left source** → **n9.result**<br>**right source** → **Input · now** | `340, 400` |
| `n11` | Search **And** → **Add** | **left source** → **n8.active**<br>**right source** → **n10.result** | `680, 400` |
| `n12` | Search **Equal** → **Add** | **left source** → **n6.result**<br>**right source** → **Typed literal**; integer `1` | `1020, 400` |
| `n13` | Search **Not** → **Add** | **value source** → **n11.result** | `0, 600` |
| `n14` | Search **And** → **Add** | **left source** → **Input · value**<br>**right source** → **n3.completed** | `340, 600` |
| `n15` | Search **And** → **Add** | **left source** → **n14.result**<br>**right source** → **n4.valid** | `680, 600` |
| `n16` | Search **And** → **Add** | **left source** → **n15.result**<br>**right source** → **n5.valid** | `1020, 600` |
| `n17` | Search **And** → **Add** | **left source** → **n16.result**<br>**right source** → **n6.completed** | `0, 800` |
| `n18` | Search **And** → **Add** | **left source** → **n17.result**<br>**right source** → **n12.result** | `340, 800` |
| `n19` | Search **And** → **Add** | **left source** → **n18.result**<br>**right source** → **n13.result** | `680, 800` |

**Expected:** all **19 nodes** exist and every row's input controls have a
source. A red Unbound or Unresolved control still needs correction.

**Step 4 — Bind the public outputs and validate**

In the right inspector, scroll to **Public output bindings**. Set each named
output's source as follows:



| Public output control | Choose its source |
| --- | --- |
| **Output value source** | **n19.result** |

Click **Validate composition**. Expect a notice beginning **Valid typed
composition**, with no validation issue list. This checks the graph's structure
and exact types; it does not by itself prove the mathematical result.



**Step 5 — Record the test status honestly**

This reference helper has **no supplied standalone definition case**. Do not
copy an observed output into Expected and call it independent verification.
You may enter a paper-derived helper example from the learning guide. Otherwise
record **structure validated; behavior awaiting parent tests**, then assemble
and test its calling public root ([C101](#component-c101)).

A zero-case test report is **Unverified**. Publishing this helper for parent
assembly does not change that status.


**Step 6 — Publish, export and stop this component lesson**

1. Click **File → Install bundle**. Expect **Exact bundle installed**.
2. Click **File → Export bundle**. Keep the downloaded JSON; optionally rename
   a saved copy to `C090-valid-job-step.bundle.json`.
3. Record `C090 → practice.sdl.scheduling.project.valid-job-step @ 1.0.0` and the actual exported root
   digest in your learning log. Do not copy the reference digest.
4. When a later table says **Add My C090**, search for your published display
   name and add that component. Do not import its bundle over the parent draft.

**Stop:** the required nodes, ports and output bindings are present; validation
succeeds; the helper is marked awaiting independent/parent tests; and your personal
bundle has been exported. Start the next component only after saving this one.

<a id="component-c091"></a>

### C091 · valid-jobs

Reference package: `sdl.scheduling.project.valid-jobs` @ `1.0.0`

The complete unfinished-job collection must fit its declared capacity and preserve all identities.

Reference profile: `collections`. Exact Data contracts used: `P`.


**Step 1 — Open a blank calculation and name it**

1. In the full Calculation editor, click **File → New definition**. Keep an
   export of the previous component before replacing its draft.
2. Click **Contract → Definition identity & description**. Enter these values:

| Field | Enter |
| --- | --- |
| Namespaced ID | `practice.sdl.scheduling.project.valid-jobs` |
| Exact version | `1.0.0` |
| Display name | `My C091 · valid-jobs` |
| Author | Your own name |
| License | `MIT` |
| Design level | Component |
| Description | Explain the purpose stated immediately above in your own words |

**Expected:** the editor title identifies your personal component. The reference
package identity above is only a lookup key, not the ID to publish over.

**Step 2 — Enable its types and add its ports**

1. Click **File** and scroll inside the command panel to **Structured data &
   contracts**. Expand it. Click **Enable structured data** if it is shown.
2. In **Installed data contract**, select and **Embed data contract** for: **P** = `sdl.scheduling.project @ 1.0.0`.
3. Confirm those contract names appear below the picker.

Click **Structure → Typed interface**. For **each row** below, click the named
**Add input** or **Add output** button, set **Port name**, then select the exact
**Port type**. **P.Task** means the Task record from P, not a collection;
**collection&lt;P.Task&gt;** means its record collection.

| Click | Set Port name | Select Port type |
| --- | --- | --- |
| **Public inputs → Add input** | `jobs` | `collection<P.Job>` |
| **Public inputs → Add input** | `tasks` | `collection<P.Task>` |
| **Public inputs → Add input** | `intervals` | `collection<P.Interval>` |
| **Public inputs → Add input** | `now` | `integer` |
| **Public outputs → Add output** | `valid` | `boolean` |

**Expected:** the interface lists **4 inputs** and **1 outputs** with the names
above. Fix missing/unresolved types before placing nodes.

**Step 3 — Place and configure every node**

1. Click **Behavior → Composition**. If needed, click **Show library** and
   **Show inspector**.
2. In **Execution limits**, select **Execution profile → Collection processing**.
3. Work down the next table in order. Search for the stated palette item and
   click its **Add** button. Select the newly placed node.
4. Set **Local node ID** to the first column exactly; click outside the field
   to apply it. Then follow that row's field/type/mode action and every input
   source instruction. X/Y coordinates are optional layout values.
5. For a Record field, bind its record input before choosing **Field to
   extract**. For Make record, choose **Constructed record type** before
   entering its field bindings.



| Set Local node ID | Click / configure | Set these input sources | Optional X, Y |
| --- | --- | --- | --- |
| `n1` | Search **My C090** → **Add**; use [your C090](#component-c090); **Execution mode → Fold collection**; **Maximum iterations → 64**; **Iteration evidence → Summary only** | **intervals source** → **Input · intervals**<br>**jobs source** → **Input · jobs**<br>**now source** → **Input · now**<br>**tasks source** → **Input · tasks**<br>**value source** → **Typed literal**; Boolean **true**<br>**values source** → **Input · jobs** | `0, 0` |
| `n2` | Search **Collection count** → **Add** | **values source** → **Input · jobs** | `340, 0` |
| `n3` | Search **My C065** → **Add**; use [your C065](#component-c065); **Execution mode → Once** | **lower source** → **Typed literal**; integer `0`<br>**upper source** → **Typed literal**; integer `64`<br>**value source** → **n2.result** | `680, 0` |
| `n4` | Search **And** → **Add** | **left source** → **n3.valid**<br>**right source** → **n1.completed** | `1020, 0` |
| `n5` | Search **And** → **Add** | **left source** → **n4.result**<br>**right source** → **n1.result** | `0, 200` |

**Expected:** all **5 nodes** exist and every row's input controls have a
source. A red Unbound or Unresolved control still needs correction.

**Step 4 — Bind the public outputs and validate**

In the right inspector, scroll to **Public output bindings**. Set each named
output's source as follows:



| Public output control | Choose its source |
| --- | --- |
| **Output valid source** | **n5.result** |

Click **Validate composition**. Expect a notice beginning **Valid typed
composition**, with no validation issue list. This checks the graph's structure
and exact types; it does not by itself prove the mathematical result.



**Step 5 — Record the test status honestly**

This reference helper has **no supplied standalone definition case**. Do not
copy an observed output into Expected and call it independent verification.
You may enter a paper-derived helper example from the learning guide. Otherwise
record **structure validated; behavior awaiting parent tests**, then assemble
and test its calling public root ([C101](#component-c101)).

A zero-case test report is **Unverified**. Publishing this helper for parent
assembly does not change that status.


**Step 6 — Publish, export and stop this component lesson**

1. Click **File → Install bundle**. Expect **Exact bundle installed**.
2. Click **File → Export bundle**. Keep the downloaded JSON; optionally rename
   a saved copy to `C091-valid-jobs.bundle.json`.
3. Record `C091 → practice.sdl.scheduling.project.valid-jobs @ 1.0.0` and the actual exported root
   digest in your learning log. Do not copy the reference digest.
4. When a later table says **Add My C091**, search for your published display
   name and add that component. Do not import its bundle over the parent draft.

**Stop:** the required nodes, ports and output bindings are present; validation
succeeds; the helper is marked awaiting independent/parent tests; and your personal
bundle has been exported. Start the next component only after saving this one.

<a id="component-c092"></a>

### C092 · tick-admission

Reference package: `sdl.scheduling.project.tick-admission` @ `1.0.0`

Validate all owned state before entering the executable scheduling pipeline.

Reference profile: `collections`. Exact Data contracts used: `P`.


**Step 1 — Open a blank calculation and name it**

1. In the full Calculation editor, click **File → New definition**. Keep an
   export of the previous component before replacing its draft.
2. Click **Contract → Definition identity & description**. Enter these values:

| Field | Enter |
| --- | --- |
| Namespaced ID | `practice.sdl.scheduling.project.tick-admission` |
| Exact version | `1.0.0` |
| Display name | `My C092 · tick-admission` |
| Author | Your own name |
| License | `MIT` |
| Design level | Component |
| Description | Explain the purpose stated immediately above in your own words |

**Expected:** the editor title identifies your personal component. The reference
package identity above is only a lookup key, not the ID to publish over.

**Step 2 — Enable its types and add its ports**

1. Click **File** and scroll inside the command panel to **Structured data &
   contracts**. Expand it. Click **Enable structured data** if it is shown.
2. In **Installed data contract**, select and **Embed data contract** for: **P** = `sdl.scheduling.project @ 1.0.0`.
3. Confirm those contract names appear below the picker.

Click **Structure → Typed interface**. For **each row** below, click the named
**Add input** or **Add output** button, set **Port name**, then select the exact
**Port type**. **P.Task** means the Task record from P, not a collection;
**collection&lt;P.Task&gt;** means its record collection.

| Click | Set Port name | Select Port type |
| --- | --- | --- |
| **Public inputs → Add input** | `tasks` | `collection<P.Task>` |
| **Public inputs → Add input** | `cores` | `collection<P.Core>` |
| **Public inputs → Add input** | `jobs` | `collection<P.Job>` |
| **Public inputs → Add input** | `intervals` | `collection<P.Interval>` |
| **Public inputs → Add input** | `request` | `P.Request` |
| **Public inputs → Add input** | `now` | `integer` |
| **Public inputs → Add input** | `status` | `P.RunStatus` |
| **Public outputs → Add output** | `ready` | `boolean` |
| **Public outputs → Add output** | `complete` | `boolean` |
| **Public outputs → Add output** | `reason` | `string` |

**Expected:** the interface lists **7 inputs** and **3 outputs** with the names
above. Fix missing/unresolved types before placing nodes.

**Step 3 — Place and configure every node**

1. Click **Behavior → Composition**. If needed, click **Show library** and
   **Show inspector**.
2. In **Execution limits**, select **Execution profile → Collection processing**.
3. Work down the next table in order. Search for the stated palette item and
   click its **Add** button. Select the newly placed node.
4. Set **Local node ID** to the first column exactly; click outside the field
   to apply it. Then follow that row's field/type/mode action and every input
   source instruction. X/Y coordinates are optional layout values.
5. For a Record field, bind its record input before choosing **Field to
   extract**. For Make record, choose **Constructed record type** before
   entering its field bindings.



| Set Local node ID | Click / configure | Set these input sources | Optional X, Y |
| --- | --- | --- | --- |
| `n1` | Search **My C075** → **Add**; use [your C075](#component-c075); **Execution mode → Once** | **cores source** → **Input · cores**<br>**intervals source** → **Input · intervals**<br>**request source** → **Input · request**<br>**tasks source** → **Input · tasks** | `0, 0` |
| `n2` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → stopped** | **value source** → **Input · status** | `340, 0` |
| `n3` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → deadlineMiss** | **value source** → **Input · status** | `680, 0` |
| `n4` | Search **Or** → **Add** | **left source** → **n2.result**<br>**right source** → **n3.result** | `1020, 0` |
| `n5` | Search **Select** → **Add** | **condition source** → **n4.result**<br>**falseValue source** → **Input · intervals**<br>**trueValue source** → **Typed literal**; exact **collection<P.Interval>**; leave **0 records** | `0, 200` |
| `n6` | Search **Select** → **Add** | **condition source** → **n1.valid**<br>**falseValue source** → **Typed literal**; exact **collection<P.Job>**; leave **0 records**<br>**trueValue source** → **Input · jobs** | `340, 200` |
| `n7` | Search **My C091** → **Add**; use [your C091](#component-c091); **Execution mode → Once** | **intervals source** → **n5.result**<br>**jobs source** → **n6.result**<br>**now source** → **Input · now**<br>**tasks source** → **Input · tasks** | `680, 200` |
| `n8` | Search **My C065** → **Add**; use [your C065](#component-c065); **Execution mode → Once** | **lower source** → **Typed literal**; integer `0`<br>**upper source** → **Typed literal**; integer `9007199253740990`<br>**value source** → **Input · now** | `1020, 200` |
| `n9` | Search **And** → **Add** | **left source** → **n1.valid**<br>**right source** → **n7.valid** | `0, 400` |
| `n10` | Search **And** → **Add** | **left source** → **n9.result**<br>**right source** → **n8.valid** | `340, 400` |
| `n11` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → initialized** | **value source** → **Input · status** | `680, 400` |
| `n12` | Search **My C082** → **Add**; use [your C082](#component-c082); **Execution mode → Fold collection**; **Maximum iterations → 16**; **Iteration evidence → Summary only** | **now source** → **Input · now**<br>**value source** → **Typed literal**; Boolean **false**<br>**values source** → **Input · intervals** | `1020, 400` |
| `n13` | Search **Not** → **Add** | **value source** → **n2.result** | `0, 600` |
| `n14` | Search **Not** → **Add** | **value source** → **n3.result** | `340, 600` |
| `n15` | Search **And** → **Add** | **left source** → **n10.result**<br>**right source** → **n11.result** | `680, 600` |
| `n16` | Search **And** → **Add** | **left source** → **n15.result**<br>**right source** → **n13.result** | `1020, 600` |
| `n17` | Search **And** → **Add** | **left source** → **n16.result**<br>**right source** → **n14.result** | `0, 800` |
| `n18` | Search **And** → **Add** | **left source** → **n17.result**<br>**right source** → **n12.completed** | `340, 800` |
| `n19` | Search **And** → **Add** | **left source** → **n18.result**<br>**right source** → **n12.result** | `680, 800` |
| `n20` | Search **Select** → **Add** | **condition source** → **n11.result**<br>**falseValue source** → **Typed literal**; string `not_initialized`<br>**trueValue source** → **Typed literal**; string `stopped_or_no_active_core` | `1020, 800` |
| `n21` | Search **Select** → **Add** | **condition source** → **n19.result**<br>**falseValue source** → **n20.result**<br>**trueValue source** → **Typed literal**; string `accepted` | `0, 1000` |
| `n22` | Search **Select** → **Add** | **condition source** → **n10.result**<br>**falseValue source** → **Typed literal**; string `resource_limit_or_invalid_owned_state`<br>**trueValue source** → **n21.result** | `340, 1000` |

**Expected:** all **22 nodes** exist and every row's input controls have a
source. A red Unbound or Unresolved control still needs correction.

**Step 4 — Bind the public outputs and validate**

In the right inspector, scroll to **Public output bindings**. Set each named
output's source as follows:



| Public output control | Choose its source |
| --- | --- |
| **Output complete source** | **n10.result** |
| **Output ready source** | **n19.result** |
| **Output reason source** | **n22.result** |

Click **Validate composition**. Expect a notice beginning **Valid typed
composition**, with no validation issue list. This checks the graph's structure
and exact types; it does not by itself prove the mathematical result.



**Step 5 — Record the test status honestly**

This reference helper has **no supplied standalone definition case**. Do not
copy an observed output into Expected and call it independent verification.
You may enter a paper-derived helper example from the learning guide. Otherwise
record **structure validated; behavior awaiting parent tests**, then assemble
and test its calling public root ([C101](#component-c101)).

A zero-case test report is **Unverified**. Publishing this helper for parent
assembly does not change that status.


**Step 6 — Publish, export and stop this component lesson**

1. Click **File → Install bundle**. Expect **Exact bundle installed**.
2. Click **File → Export bundle**. Keep the downloaded JSON; optionally rename
   a saved copy to `C092-tick-admission.bundle.json`.
3. Record `C092 → practice.sdl.scheduling.project.tick-admission @ 1.0.0` and the actual exported root
   digest in your learning log. Do not copy the reference digest.
4. When a later table says **Add My C092**, search for your published display
   name and add that component. Do not import its bundle over the parent draft.

**Stop:** the required nodes, ports and output bindings are present; validation
succeeds; the helper is marked awaiting independent/parent tests; and your personal
bundle has been exported. Start the next component only after saving this one.

<a id="component-c093"></a>

### C093 · job-before

Reference package: `sdl.scheduling.project.job-before` @ `1.0.0`

Portable RM period, DM relative deadline or EDF absolute deadline ordering; stable task order then FIFO jobs.

Reference profile: `collections`. Exact Data contracts used: `P`.


**Step 1 — Open a blank calculation and name it**

1. In the full Calculation editor, click **File → New definition**. Keep an
   export of the previous component before replacing its draft.
2. Click **Contract → Definition identity & description**. Enter these values:

| Field | Enter |
| --- | --- |
| Namespaced ID | `practice.sdl.scheduling.project.job-before` |
| Exact version | `1.0.0` |
| Display name | `My C093 · job-before` |
| Author | Your own name |
| License | `MIT` |
| Design level | Component |
| Description | Explain the purpose stated immediately above in your own words |

**Expected:** the editor title identifies your personal component. The reference
package identity above is only a lookup key, not the ID to publish over.

**Step 2 — Enable its types and add its ports**

1. Click **File** and scroll inside the command panel to **Structured data &
   contracts**. Expand it. Click **Enable structured data** if it is shown.
2. In **Installed data contract**, select and **Embed data contract** for: **P** = `sdl.scheduling.project @ 1.0.0`.
3. Confirm those contract names appear below the picker.

Click **Structure → Typed interface**. For **each row** below, click the named
**Add input** or **Add output** button, set **Port name**, then select the exact
**Port type**. Use the alias table above to identify each exact record contract.

| Click | Set Port name | Select Port type |
| --- | --- | --- |
| **Public inputs → Add input** | `left` | `P.Job` |
| **Public inputs → Add input** | `right` | `P.Job` |
| **Public inputs → Add input** | `algorithm` | `string` |
| **Public outputs → Add output** | `leftWins` | `boolean` |

**Expected:** the interface lists **3 inputs** and **1 outputs** with the names
above. Fix missing/unresolved types before placing nodes.

**Step 3 — Place and configure every node**

1. Click **Behavior → Composition**. If needed, click **Show library** and
   **Show inspector**.
2. In **Execution limits**, select **Execution profile → Collection processing**.
3. Work down the next table in order. Search for the stated palette item and
   click its **Add** button. Select the newly placed node.
4. Set **Local node ID** to the first column exactly; click outside the field
   to apply it. Then follow that row's field/type/mode action and every input
   source instruction. X/Y coordinates are optional layout values.
5. For a Record field, bind its record input before choosing **Field to
   extract**. For Make record, choose **Constructed record type** before
   entering its field bindings.



| Set Local node ID | Click / configure | Set these input sources | Optional X, Y |
| --- | --- | --- | --- |
| `n1` | Search **Equal** → **Add** | **left source** → **Input · algorithm**<br>**right source** → **Typed literal**; string `RM` | `0, 0` |
| `n2` | Search **Equal** → **Add** | **left source** → **Input · algorithm**<br>**right source** → **Typed literal**; string `DM` | `340, 0` |
| `n3` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → period** | **value source** → **Input · left** | `680, 0` |
| `n4` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → relativeDeadline** | **value source** → **Input · left** | `1020, 0` |
| `n5` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → absoluteDeadline** | **value source** → **Input · left** | `0, 200` |
| `n6` | Search **Select** → **Add** | **condition source** → **n2.result**<br>**falseValue source** → **n5.result**<br>**trueValue source** → **n4.result** | `340, 200` |
| `n7` | Search **Select** → **Add** | **condition source** → **n1.result**<br>**falseValue source** → **n6.result**<br>**trueValue source** → **n3.result** | `680, 200` |
| `n8` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → period** | **value source** → **Input · right** | `1020, 200` |
| `n9` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → relativeDeadline** | **value source** → **Input · right** | `0, 400` |
| `n10` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → absoluteDeadline** | **value source** → **Input · right** | `340, 400` |
| `n11` | Search **Select** → **Add** | **condition source** → **n2.result**<br>**falseValue source** → **n10.result**<br>**trueValue source** → **n9.result** | `680, 400` |
| `n12` | Search **Select** → **Add** | **condition source** → **n1.result**<br>**falseValue source** → **n11.result**<br>**trueValue source** → **n8.result** | `1020, 400` |
| `n13` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → jobNumber** | **value source** → **Input · left** | `0, 600` |
| `n14` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → jobNumber** | **value source** → **Input · right** | `340, 600` |
| `n15` | Search **Less or equal** → **Add** | **left source** → **n13.result**<br>**right source** → **n14.result** | `680, 600` |
| `n16` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → taskOrder** | **value source** → **Input · left** | `1020, 600` |
| `n17` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → taskOrder** | **value source** → **Input · right** | `0, 800` |
| `n18` | Search **Equal** → **Add** | **left source** → **n16.result**<br>**right source** → **n17.result** | `340, 800` |
| `n19` | Search **Less than** → **Add** | **left source** → **n16.result**<br>**right source** → **n17.result** | `680, 800` |
| `n20` | Search **Select** → **Add** | **condition source** → **n18.result**<br>**falseValue source** → **n19.result**<br>**trueValue source** → **n15.result** | `1020, 800` |
| `n21` | Search **Equal** → **Add** | **left source** → **n7.result**<br>**right source** → **n12.result** | `0, 1000` |
| `n22` | Search **Less than** → **Add** | **left source** → **n7.result**<br>**right source** → **n12.result** | `340, 1000` |
| `n23` | Search **Select** → **Add** | **condition source** → **n21.result**<br>**falseValue source** → **n22.result**<br>**trueValue source** → **n20.result** | `680, 1000` |

**Expected:** all **23 nodes** exist and every row's input controls have a
source. A red Unbound or Unresolved control still needs correction.

**Step 4 — Bind the public outputs and validate**

In the right inspector, scroll to **Public output bindings**. Set each named
output's source as follows:



| Public output control | Choose its source |
| --- | --- |
| **Output leftWins source** | **n23.result** |

Click **Validate composition**. Expect a notice beginning **Valid typed
composition**, with no validation issue list. This checks the graph's structure
and exact types; it does not by itself prove the mathematical result.



**Step 5 — Record the test status honestly**

This reference helper has **no supplied standalone definition case**. Do not
copy an observed output into Expected and call it independent verification.
You may enter a paper-derived helper example from the learning guide. Otherwise
record **structure validated; behavior awaiting parent tests**, then assemble
and test its calling public root ([C101](#component-c101)).

A zero-case test report is **Unverified**. Publishing this helper for parent
assembly does not change that status.


**Step 6 — Publish, export and stop this component lesson**

1. Click **File → Install bundle**. Expect **Exact bundle installed**.
2. Click **File → Export bundle**. Keep the downloaded JSON; optionally rename
   a saved copy to `C093-job-before.bundle.json`.
3. Record `C093 → practice.sdl.scheduling.project.job-before @ 1.0.0` and the actual exported root
   digest in your learning log. Do not copy the reference digest.
4. When a later table says **Add My C093**, search for your published display
   name and add that component. Do not import its bundle over the parent draft.

**Stop:** the required nodes, ports and output bindings are present; validation
succeeds; the helper is marked awaiting independent/parent tests; and your personal
bundle has been exported. Start the next component only after saving this one.

<a id="component-c094"></a>

### C094 · choose-job-step

Reference package: `sdl.scheduling.project.choose-job-step` @ `1.0.0`

Select a ready Job for one assigned core, including older overlapping jobs.

Reference profile: `collections`. Exact Data contracts used: `P`.


**Step 1 — Open a blank calculation and name it**

1. In the full Calculation editor, click **File → New definition**. Keep an
   export of the previous component before replacing its draft.
2. Click **Contract → Definition identity & description**. Enter these values:

| Field | Enter |
| --- | --- |
| Namespaced ID | `practice.sdl.scheduling.project.choose-job-step` |
| Exact version | `1.0.0` |
| Display name | `My C094 · choose-job-step` |
| Author | Your own name |
| License | `MIT` |
| Design level | Component |
| Description | Explain the purpose stated immediately above in your own words |

**Expected:** the editor title identifies your personal component. The reference
package identity above is only a lookup key, not the ID to publish over.

**Step 2 — Enable its types and add its ports**

1. Click **File** and scroll inside the command panel to **Structured data &
   contracts**. Expand it. Click **Enable structured data** if it is shown.
2. In **Installed data contract**, select and **Embed data contract** for: **P** = `sdl.scheduling.project @ 1.0.0`.
3. Confirm those contract names appear below the picker.

Click **Structure → Typed interface**. For **each row** below, click the named
**Add input** or **Add output** button, set **Port name**, then select the exact
**Port type**. Use the alias table above to identify each exact record contract.

| Click | Set Port name | Select Port type |
| --- | --- | --- |
| **Public inputs → Add input** | `value` | `P.Job` |
| **Public inputs → Add input** | `item` | `P.Job` |
| **Public inputs → Add input** | `now` | `integer` |
| **Public inputs → Add input** | `coreId` | `integer` |
| **Public inputs → Add input** | `algorithm` | `string` |
| **Public outputs → Add output** | `value` | `P.Job` |

**Expected:** the interface lists **5 inputs** and **1 outputs** with the names
above. Fix missing/unresolved types before placing nodes.

**Step 3 — Place and configure every node**

1. Click **Behavior → Composition**. If needed, click **Show library** and
   **Show inspector**.
2. In **Execution limits**, select **Execution profile → Collection processing**.
3. Work down the next table in order. Search for the stated palette item and
   click its **Add** button. Select the newly placed node.
4. Set **Local node ID** to the first column exactly; click outside the field
   to apply it. Then follow that row's field/type/mode action and every input
   source instruction. X/Y coordinates are optional layout values.
5. For a Record field, bind its record input before choosing **Field to
   extract**. For Make record, choose **Constructed record type** before
   entering its field bindings.



| Set Local node ID | Click / configure | Set these input sources | Optional X, Y |
| --- | --- | --- | --- |
| `n1` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → remainingTime** | **value source** → **Input · item** | `0, 0` |
| `n2` | Search **Less than** → **Add** | **left source** → **Typed literal**; integer `0`<br>**right source** → **n1.result** | `340, 0` |
| `n3` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → releaseTime** | **value source** → **Input · item** | `680, 0` |
| `n4` | Search **Less or equal** → **Add** | **left source** → **n3.result**<br>**right source** → **Input · now** | `1020, 0` |
| `n5` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → coreId** | **value source** → **Input · item** | `0, 200` |
| `n6` | Search **Equal** → **Add** | **left source** → **n5.result**<br>**right source** → **Input · coreId** | `340, 200` |
| `n7` | Search **And** → **Add** | **left source** → **n2.result**<br>**right source** → **n4.result** | `680, 200` |
| `n8` | Search **And** → **Add** | **left source** → **n7.result**<br>**right source** → **n6.result** | `1020, 200` |
| `n9` | Search **My C093** → **Add**; use [your C093](#component-c093); **Execution mode → Once** | **algorithm source** → **Input · algorithm**<br>**left source** → **Input · item**<br>**right source** → **Input · value** | `0, 400` |
| `n10` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → taskOrder** | **value source** → **Input · value** | `340, 400` |
| `n11` | Search **Equal** → **Add** | **left source** → **n10.result**<br>**right source** → **Typed literal**; integer `0` | `680, 400` |
| `n12` | Search **Or** → **Add** | **left source** → **n11.result**<br>**right source** → **n9.leftWins** | `1020, 400` |
| `n13` | Search **And** → **Add** | **left source** → **n8.result**<br>**right source** → **n12.result** | `0, 600` |
| `n14` | Search **Select** → **Add** | **condition source** → **n13.result**<br>**falseValue source** → **Input · value**<br>**trueValue source** → **Input · item** | `340, 600` |

**Expected:** all **14 nodes** exist and every row's input controls have a
source. A red Unbound or Unresolved control still needs correction.

**Step 4 — Bind the public outputs and validate**

In the right inspector, scroll to **Public output bindings**. Set each named
output's source as follows:



| Public output control | Choose its source |
| --- | --- |
| **Output value source** | **n14.result** |

Click **Validate composition**. Expect a notice beginning **Valid typed
composition**, with no validation issue list. This checks the graph's structure
and exact types; it does not by itself prove the mathematical result.



**Step 5 — Record the test status honestly**

This reference helper has **no supplied standalone definition case**. Do not
copy an observed output into Expected and call it independent verification.
You may enter a paper-derived helper example from the learning guide. Otherwise
record **structure validated; behavior awaiting parent tests**, then assemble
and test its calling public root ([C101](#component-c101)).

A zero-case test report is **Unverified**. Publishing this helper for parent
assembly does not change that status.


**Step 6 — Publish, export and stop this component lesson**

1. Click **File → Install bundle**. Expect **Exact bundle installed**.
2. Click **File → Export bundle**. Keep the downloaded JSON; optionally rename
   a saved copy to `C094-choose-job-step.bundle.json`.
3. Record `C094 → practice.sdl.scheduling.project.choose-job-step @ 1.0.0` and the actual exported root
   digest in your learning log. Do not copy the reference digest.
4. When a later table says **Add My C094**, search for your published display
   name and add that component. Do not import its bundle over the parent draft.

**Stop:** the required nodes, ports and output bindings are present; validation
succeeds; the helper is marked awaiting independent/parent tests; and your personal
bundle has been exported. Start the next component only after saving this one.

<a id="component-c095"></a>

### C095 · execute-job-unit

Reference package: `sdl.scheduling.project.execute-job-unit` @ `1.0.0`

One visible per-core execution witness over [now,now+1); this leaf is retained in calculation evidence.

Reference profile: `collections`. Exact Data contracts used: `P`.


**Step 1 — Open a blank calculation and name it**

1. In the full Calculation editor, click **File → New definition**. Keep an
   export of the previous component before replacing its draft.
2. Click **Contract → Definition identity & description**. Enter these values:

| Field | Enter |
| --- | --- |
| Namespaced ID | `practice.sdl.scheduling.project.execute-job-unit` |
| Exact version | `1.0.0` |
| Display name | `My C095 · execute-job-unit` |
| Author | Your own name |
| License | `MIT` |
| Design level | Component |
| Description | Explain the purpose stated immediately above in your own words |

**Expected:** the editor title identifies your personal component. The reference
package identity above is only a lookup key, not the ID to publish over.

**Step 2 — Enable its types and add its ports**

1. Click **File** and scroll inside the command panel to **Structured data &
   contracts**. Expand it. Click **Enable structured data** if it is shown.
2. In **Installed data contract**, select and **Embed data contract** for: **P** = `sdl.scheduling.project @ 1.0.0`.
3. Confirm those contract names appear below the picker.

Click **Structure → Typed interface**. For **each row** below, click the named
**Add input** or **Add output** button, set **Port name**, then select the exact
**Port type**. Use the alias table above to identify each exact record contract.

| Click | Set Port name | Select Port type |
| --- | --- | --- |
| **Public inputs → Add input** | `item` | `P.Job` |
| **Public inputs → Add input** | `now` | `integer` |
| **Public inputs → Add input** | `coreId` | `integer` |
| **Public inputs → Add input** | `allowed` | `boolean` |
| **Public outputs → Add output** | `updated` | `P.Job` |
| **Public outputs → Add output** | `executed` | `boolean` |

**Expected:** the interface lists **4 inputs** and **2 outputs** with the names
above. Fix missing/unresolved types before placing nodes.

**Step 3 — Place and configure every node**

1. Click **Behavior → Composition**. If needed, click **Show library** and
   **Show inspector**.
2. In **Execution limits**, select **Execution profile → Collection processing**.
3. Work down the next table in order. Search for the stated palette item and
   click its **Add** button. Select the newly placed node.
4. Set **Local node ID** to the first column exactly; click outside the field
   to apply it. Then follow that row's field/type/mode action and every input
   source instruction. X/Y coordinates are optional layout values.
5. For a Record field, bind its record input before choosing **Field to
   extract**. For Make record, choose **Constructed record type** before
   entering its field bindings.



| Set Local node ID | Click / configure | Set these input sources | Optional X, Y |
| --- | --- | --- | --- |
| `n1` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → taskId** | **value source** → **Input · item** | `0, 0` |
| `n2` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → taskOrder** | **value source** → **Input · item** | `340, 0` |
| `n3` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → jobNumber** | **value source** → **Input · item** | `680, 0` |
| `n4` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → coreId** | **value source** → **Input · item** | `1020, 0` |
| `n5` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → releaseTime** | **value source** → **Input · item** | `0, 200` |
| `n6` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → absoluteDeadline** | **value source** → **Input · item** | `340, 200` |
| `n7` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → remainingTime** | **value source** → **Input · item** | `680, 200` |
| `n8` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → period** | **value source** → **Input · item** | `1020, 200` |
| `n9` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → relativeDeadline** | **value source** → **Input · item** | `0, 400` |
| `n10` | Search **Less than** → **Add** | **left source** → **Typed literal**; integer `0`<br>**right source** → **n2.result** | `340, 400` |
| `n11` | Search **Less than** → **Add** | **left source** → **Typed literal**; integer `0`<br>**right source** → **n7.result** | `680, 400` |
| `n12` | Search **Less or equal** → **Add** | **left source** → **n5.result**<br>**right source** → **Input · now** | `1020, 400` |
| `n13` | Search **Equal** → **Add** | **left source** → **n4.result**<br>**right source** → **Input · coreId** | `0, 600` |
| `n14` | Search **And** → **Add** | **left source** → **Input · allowed**<br>**right source** → **n10.result** | `340, 600` |
| `n15` | Search **And** → **Add** | **left source** → **n14.result**<br>**right source** → **n11.result** | `680, 600` |
| `n16` | Search **And** → **Add** | **left source** → **n15.result**<br>**right source** → **n12.result** | `1020, 600` |
| `n17` | Search **And** → **Add** | **left source** → **n16.result**<br>**right source** → **n13.result** | `0, 800` |
| `n18` | Search **Subtract** → **Add** | **left source** → **n7.result**<br>**right source** → **Typed literal**; integer `1` | `340, 800` |
| `n19` | Search **Select** → **Add** | **condition source** → **n17.result**<br>**falseValue source** → **n7.result**<br>**trueValue source** → **n18.result** | `680, 800` |
| `n20` | Search **Make record** → **Add**; **Constructed record type → P.Job** first, then fill its fields | **absoluteDeadline source** → **n6.result**<br>**coreId source** → **n4.result**<br>**jobNumber source** → **n3.result**<br>**period source** → **n8.result**<br>**relativeDeadline source** → **n9.result**<br>**releaseTime source** → **n5.result**<br>**remainingTime source** → **n19.result**<br>**taskId source** → **n1.result**<br>**taskOrder source** → **n2.result** | `1020, 800` |

**Expected:** all **20 nodes** exist and every row's input controls have a
source. A red Unbound or Unresolved control still needs correction.

**Step 4 — Bind the public outputs and validate**

In the right inspector, scroll to **Public output bindings**. Set each named
output's source as follows:



| Public output control | Choose its source |
| --- | --- |
| **Output executed source** | **n17.result** |
| **Output updated source** | **n20.result** |

Click **Validate composition**. Expect a notice beginning **Valid typed
composition**, with no validation issue list. This checks the graph's structure
and exact types; it does not by itself prove the mathematical result.



**Step 5 — Record the test status honestly**

This reference helper has **no supplied standalone definition case**. Do not
copy an observed output into Expected and call it independent verification.
You may enter a paper-derived helper example from the learning guide. Otherwise
record **structure validated; behavior awaiting parent tests**, then assemble
and test its calling public root ([C101](#component-c101)).

A zero-case test report is **Unverified**. Publishing this helper for parent
assembly does not change that status.


**Step 6 — Publish, export and stop this component lesson**

1. Click **File → Install bundle**. Expect **Exact bundle installed**.
2. Click **File → Export bundle**. Keep the downloaded JSON; optionally rename
   a saved copy to `C095-execute-job-unit.bundle.json`.
3. Record `C095 → practice.sdl.scheduling.project.execute-job-unit @ 1.0.0` and the actual exported root
   digest in your learning log. Do not copy the reference digest.
4. When a later table says **Add My C095**, search for your published display
   name and add that component. Do not import its bundle over the parent draft.

**Stop:** the required nodes, ports and output bindings are present; validation
succeeds; the helper is marked awaiting independent/parent tests; and your personal
bundle has been exported. Start the next component only after saving this one.

<a id="component-c096"></a>

### C096 · execute-core-step

Reference package: `sdl.scheduling.project.execute-core-step` @ `1.0.0`

Cores choose from one immutable pre-tick snapshot and execute simultaneously under one global clock.

Reference profile: `collections`. Exact Data contracts used: `P`.


**Step 1 — Open a blank calculation and name it**

1. In the full Calculation editor, click **File → New definition**. Keep an
   export of the previous component before replacing its draft.
2. Click **Contract → Definition identity & description**. Enter these values:

| Field | Enter |
| --- | --- |
| Namespaced ID | `practice.sdl.scheduling.project.execute-core-step` |
| Exact version | `1.0.0` |
| Display name | `My C096 · execute-core-step` |
| Author | Your own name |
| License | `MIT` |
| Design level | Component |
| Description | Explain the purpose stated immediately above in your own words |

**Expected:** the editor title identifies your personal component. The reference
package identity above is only a lookup key, not the ID to publish over.

**Step 2 — Enable its types and add its ports**

1. Click **File** and scroll inside the command panel to **Structured data &
   contracts**. Expand it. Click **Enable structured data** if it is shown.
2. In **Installed data contract**, select and **Embed data contract** for: **P** = `sdl.scheduling.project @ 1.0.0`.
3. Confirm those contract names appear below the picker.

Click **Structure → Typed interface**. For **each row** below, click the named
**Add input** or **Add output** button, set **Port name**, then select the exact
**Port type**. Use the alias table above to identify each exact record contract.

| Click | Set Port name | Select Port type |
| --- | --- | --- |
| **Public inputs → Add input** | `value` | `collection<P.Job>` |
| **Public inputs → Add input** | `item` | `P.Core` |
| **Public inputs → Add input** | `jobs` | `collection<P.Job>` |
| **Public inputs → Add input** | `intervals` | `collection<P.Interval>` |
| **Public inputs → Add input** | `now` | `integer` |
| **Public inputs → Add input** | `algorithm` | `string` |
| **Public outputs → Add output** | `value` | `collection<P.Job>` |

**Expected:** the interface lists **6 inputs** and **1 outputs** with the names
above. Fix missing/unresolved types before placing nodes.

**Step 3 — Place and configure every node**

1. Click **Behavior → Composition**. If needed, click **Show library** and
   **Show inspector**.
2. In **Execution limits**, select **Execution profile → Collection processing**.
3. Work down the next table in order. Search for the stated palette item and
   click its **Add** button. Select the newly placed node.
4. Set **Local node ID** to the first column exactly; click outside the field
   to apply it. Then follow that row's field/type/mode action and every input
   source instruction. X/Y coordinates are optional layout values.
5. For a Record field, bind its record input before choosing **Field to
   extract**. For Make record, choose **Constructed record type** before
   entering its field bindings.



| Set Local node ID | Click / configure | Set these input sources | Optional X, Y |
| --- | --- | --- | --- |
| `n1` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → coreId** | **value source** → **Input · item** | `0, 0` |
| `n2` | Search **My C077** → **Add**; use [your C077](#component-c077); **Execution mode → Once** | **coreId source** → **n1.result**<br>**intervals source** → **Input · intervals**<br>**now source** → **Input · now** | `340, 0` |
| `n3` | Search **My C094** → **Add**; use [your C094](#component-c094); **Execution mode → Fold collection**; **Maximum iterations → 64**; **Iteration evidence → Summary only** | **algorithm source** → **Input · algorithm**<br>**coreId source** → **n1.result**<br>**now source** → **Input · now**<br>**value source** → **Typed literal**; enter [L062](#literal-l062) using the literal-entry instructions above<br>**values source** → **Input · jobs** | `680, 0` |
| `n4` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → taskOrder** | **value source** → **n3.result** | `1020, 0` |
| `n5` | Search **Less than** → **Add** | **left source** → **Typed literal**; integer `0`<br>**right source** → **n4.result** | `0, 200` |
| `n6` | Search **And** → **Add** | **left source** → **n2.active**<br>**right source** → **n3.completed** | `340, 200` |
| `n7` | Search **And** → **Add** | **left source** → **n6.result**<br>**right source** → **n5.result** | `680, 200` |
| `n8` | Search **My C095** → **Add**; use [your C095](#component-c095); **Execution mode → Once** | **allowed source** → **n7.result**<br>**coreId source** → **n1.result**<br>**item source** → **n3.result**<br>**now source** → **Input · now** | `1020, 200` |
| `n9` | Search **My C080** → **Add**; use [your C080](#component-c080); **Execution mode → Once** | **item source** → **n8.updated**<br>**keep source** → **n8.executed**<br>**values source** → **Input · value** | `0, 400` |

**Expected:** all **9 nodes** exist and every row's input controls have a
source. A red Unbound or Unresolved control still needs correction.

**Step 4 — Bind the public outputs and validate**

In the right inspector, scroll to **Public output bindings**. Set each named
output's source as follows:



| Public output control | Choose its source |
| --- | --- |
| **Output value source** | **n9.values** |

Click **Validate composition**. Expect a notice beginning **Valid typed
composition**, with no validation issue list. This checks the graph's structure
and exact types; it does not by itself prove the mathematical result.



**Step 5 — Record the test status honestly**

This reference helper has **no supplied standalone definition case**. Do not
copy an observed output into Expected and call it independent verification.
You may enter a paper-derived helper example from the learning guide. Otherwise
record **structure validated; behavior awaiting parent tests**, then assemble
and test its calling public root ([C101](#component-c101)).

A zero-case test report is **Unverified**. Publishing this helper for parent
assembly does not change that status.


**Step 6 — Publish, export and stop this component lesson**

1. Click **File → Install bundle**. Expect **Exact bundle installed**.
2. Click **File → Export bundle**. Keep the downloaded JSON; optionally rename
   a saved copy to `C096-execute-core-step.bundle.json`.
3. Record `C096 → practice.sdl.scheduling.project.execute-core-step @ 1.0.0` and the actual exported root
   digest in your learning log. Do not copy the reference digest.
4. When a later table says **Add My C096**, search for your published display
   name and add that component. Do not import its bundle over the parent draft.

**Stop:** the required nodes, ports and output bindings are present; validation
succeeds; the helper is marked awaiting independent/parent tests; and your personal
bundle has been exported. Start the next component only after saving this one.

<a id="component-c097"></a>

### C097 · find-update-step

Reference package: `sdl.scheduling.project.find-update-step` @ `1.0.0`

Match a per-core execution update by full Job identity.

Reference profile: `collections`. Exact Data contracts used: `P`.


**Step 1 — Open a blank calculation and name it**

1. In the full Calculation editor, click **File → New definition**. Keep an
   export of the previous component before replacing its draft.
2. Click **Contract → Definition identity & description**. Enter these values:

| Field | Enter |
| --- | --- |
| Namespaced ID | `practice.sdl.scheduling.project.find-update-step` |
| Exact version | `1.0.0` |
| Display name | `My C097 · find-update-step` |
| Author | Your own name |
| License | `MIT` |
| Design level | Component |
| Description | Explain the purpose stated immediately above in your own words |

**Expected:** the editor title identifies your personal component. The reference
package identity above is only a lookup key, not the ID to publish over.

**Step 2 — Enable its types and add its ports**

1. Click **File** and scroll inside the command panel to **Structured data &
   contracts**. Expand it. Click **Enable structured data** if it is shown.
2. In **Installed data contract**, select and **Embed data contract** for: **P** = `sdl.scheduling.project @ 1.0.0`.
3. Confirm those contract names appear below the picker.

Click **Structure → Typed interface**. For **each row** below, click the named
**Add input** or **Add output** button, set **Port name**, then select the exact
**Port type**. Use the alias table above to identify each exact record contract.

| Click | Set Port name | Select Port type |
| --- | --- | --- |
| **Public inputs → Add input** | `value` | `P.Job` |
| **Public inputs → Add input** | `item` | `P.Job` |
| **Public inputs → Add input** | `taskId` | `string` |
| **Public inputs → Add input** | `jobNumber` | `integer` |
| **Public outputs → Add output** | `value` | `P.Job` |

**Expected:** the interface lists **4 inputs** and **1 outputs** with the names
above. Fix missing/unresolved types before placing nodes.

**Step 3 — Place and configure every node**

1. Click **Behavior → Composition**. If needed, click **Show library** and
   **Show inspector**.
2. In **Execution limits**, select **Execution profile → Collection processing**.
3. Work down the next table in order. Search for the stated palette item and
   click its **Add** button. Select the newly placed node.
4. Set **Local node ID** to the first column exactly; click outside the field
   to apply it. Then follow that row's field/type/mode action and every input
   source instruction. X/Y coordinates are optional layout values.
5. For a Record field, bind its record input before choosing **Field to
   extract**. For Make record, choose **Constructed record type** before
   entering its field bindings.



| Set Local node ID | Click / configure | Set these input sources | Optional X, Y |
| --- | --- | --- | --- |
| `n1` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → taskId** | **value source** → **Input · item** | `0, 0` |
| `n2` | Search **Equal** → **Add** | **left source** → **n1.result**<br>**right source** → **Input · taskId** | `340, 0` |
| `n3` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → jobNumber** | **value source** → **Input · item** | `680, 0` |
| `n4` | Search **Equal** → **Add** | **left source** → **n3.result**<br>**right source** → **Input · jobNumber** | `1020, 0` |
| `n5` | Search **And** → **Add** | **left source** → **n2.result**<br>**right source** → **n4.result** | `0, 200` |
| `n6` | Search **Select** → **Add** | **condition source** → **n5.result**<br>**falseValue source** → **Input · value**<br>**trueValue source** → **Input · item** | `340, 200` |

**Expected:** all **6 nodes** exist and every row's input controls have a
source. A red Unbound or Unresolved control still needs correction.

**Step 4 — Bind the public outputs and validate**

In the right inspector, scroll to **Public output bindings**. Set each named
output's source as follows:



| Public output control | Choose its source |
| --- | --- |
| **Output value source** | **n6.result** |

Click **Validate composition**. Expect a notice beginning **Valid typed
composition**, with no validation issue list. This checks the graph's structure
and exact types; it does not by itself prove the mathematical result.



**Step 5 — Record the test status honestly**

This reference helper has **no supplied standalone definition case**. Do not
copy an observed output into Expected and call it independent verification.
You may enter a paper-derived helper example from the learning guide. Otherwise
record **structure validated; behavior awaiting parent tests**, then assemble
and test its calling public root ([C101](#component-c101)).

A zero-case test report is **Unverified**. Publishing this helper for parent
assembly does not change that status.


**Step 6 — Publish, export and stop this component lesson**

1. Click **File → Install bundle**. Expect **Exact bundle installed**.
2. Click **File → Export bundle**. Keep the downloaded JSON; optionally rename
   a saved copy to `C097-find-update-step.bundle.json`.
3. Record `C097 → practice.sdl.scheduling.project.find-update-step @ 1.0.0` and the actual exported root
   digest in your learning log. Do not copy the reference digest.
4. When a later table says **Add My C097**, search for your published display
   name and add that component. Do not import its bundle over the parent draft.

**Stop:** the required nodes, ports and output bindings are present; validation
succeeds; the helper is marked awaiting independent/parent tests; and your personal
bundle has been exported. Start the next component only after saving this one.

<a id="component-c098"></a>

### C098 · apply-updates-step

Reference package: `sdl.scheduling.project.apply-updates-step` @ `1.0.0`

Apply exact updates and retire completed Jobs without dropping any unfinished job, including at a missed-deadline boundary.

Reference profile: `collections`. Exact Data contracts used: `P`.


**Step 1 — Open a blank calculation and name it**

1. In the full Calculation editor, click **File → New definition**. Keep an
   export of the previous component before replacing its draft.
2. Click **Contract → Definition identity & description**. Enter these values:

| Field | Enter |
| --- | --- |
| Namespaced ID | `practice.sdl.scheduling.project.apply-updates-step` |
| Exact version | `1.0.0` |
| Display name | `My C098 · apply-updates-step` |
| Author | Your own name |
| License | `MIT` |
| Design level | Component |
| Description | Explain the purpose stated immediately above in your own words |

**Expected:** the editor title identifies your personal component. The reference
package identity above is only a lookup key, not the ID to publish over.

**Step 2 — Enable its types and add its ports**

1. Click **File** and scroll inside the command panel to **Structured data &
   contracts**. Expand it. Click **Enable structured data** if it is shown.
2. In **Installed data contract**, select and **Embed data contract** for: **P** = `sdl.scheduling.project @ 1.0.0`.
3. Confirm those contract names appear below the picker.

Click **Structure → Typed interface**. For **each row** below, click the named
**Add input** or **Add output** button, set **Port name**, then select the exact
**Port type**. Use the alias table above to identify each exact record contract.

| Click | Set Port name | Select Port type |
| --- | --- | --- |
| **Public inputs → Add input** | `value` | `collection<P.Job>` |
| **Public inputs → Add input** | `item` | `P.Job` |
| **Public inputs → Add input** | `updates` | `collection<P.Job>` |
| **Public outputs → Add output** | `value` | `collection<P.Job>` |

**Expected:** the interface lists **3 inputs** and **1 outputs** with the names
above. Fix missing/unresolved types before placing nodes.

**Step 3 — Place and configure every node**

1. Click **Behavior → Composition**. If needed, click **Show library** and
   **Show inspector**.
2. In **Execution limits**, select **Execution profile → Collection processing**.
3. Work down the next table in order. Search for the stated palette item and
   click its **Add** button. Select the newly placed node.
4. Set **Local node ID** to the first column exactly; click outside the field
   to apply it. Then follow that row's field/type/mode action and every input
   source instruction. X/Y coordinates are optional layout values.
5. For a Record field, bind its record input before choosing **Field to
   extract**. For Make record, choose **Constructed record type** before
   entering its field bindings.



| Set Local node ID | Click / configure | Set these input sources | Optional X, Y |
| --- | --- | --- | --- |
| `n1` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → taskId** | **value source** → **Input · item** | `0, 0` |
| `n2` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → jobNumber** | **value source** → **Input · item** | `340, 0` |
| `n3` | Search **My C097** → **Add**; use [your C097](#component-c097); **Execution mode → Fold collection**; **Maximum iterations → 16**; **Iteration evidence → Summary only** | **jobNumber source** → **n2.result**<br>**taskId source** → **n1.result**<br>**value source** → **Typed literal**; enter [L062](#literal-l062) using the literal-entry instructions above<br>**values source** → **Input · updates** | `680, 0` |
| `n4` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → jobNumber** | **value source** → **n3.result** | `1020, 0` |
| `n5` | Search **Less than** → **Add** | **left source** → **Typed literal**; integer `0`<br>**right source** → **n4.result** | `0, 200` |
| `n6` | Search **Select** → **Add** | **condition source** → **n5.result**<br>**falseValue source** → **Input · item**<br>**trueValue source** → **n3.result** | `340, 200` |
| `n7` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → remainingTime** | **value source** → **n6.result** | `680, 200` |
| `n8` | Search **Less than** → **Add** | **left source** → **Typed literal**; integer `0`<br>**right source** → **n7.result** | `1020, 200` |
| `n9` | Search **My C080** → **Add**; use [your C080](#component-c080); **Execution mode → Once** | **item source** → **n6.result**<br>**keep source** → **n8.result**<br>**values source** → **Input · value** | `0, 400` |

**Expected:** all **9 nodes** exist and every row's input controls have a
source. A red Unbound or Unresolved control still needs correction.

**Step 4 — Bind the public outputs and validate**

In the right inspector, scroll to **Public output bindings**. Set each named
output's source as follows:



| Public output control | Choose its source |
| --- | --- |
| **Output value source** | **n9.values** |

Click **Validate composition**. Expect a notice beginning **Valid typed
composition**, with no validation issue list. This checks the graph's structure
and exact types; it does not by itself prove the mathematical result.



**Step 5 — Record the test status honestly**

This reference helper has **no supplied standalone definition case**. Do not
copy an observed output into Expected and call it independent verification.
You may enter a paper-derived helper example from the learning guide. Otherwise
record **structure validated; behavior awaiting parent tests**, then assemble
and test its calling public root ([C101](#component-c101)).

A zero-case test report is **Unverified**. Publishing this helper for parent
assembly does not change that status.


**Step 6 — Publish, export and stop this component lesson**

1. Click **File → Install bundle**. Expect **Exact bundle installed**.
2. Click **File → Export bundle**. Keep the downloaded JSON; optionally rename
   a saved copy to `C098-apply-updates-step.bundle.json`.
3. Record `C098 → practice.sdl.scheduling.project.apply-updates-step @ 1.0.0` and the actual exported root
   digest in your learning log. Do not copy the reference digest.
4. When a later table says **Add My C098**, search for your published display
   name and add that component. Do not import its bundle over the parent draft.

**Stop:** the required nodes, ports and output bindings are present; validation
succeeds; the helper is marked awaiting independent/parent tests; and your personal
bundle has been exported. Start the next component only after saving this one.

<a id="component-c099"></a>

### C099 · miss-before

Reference package: `sdl.scheduling.project.miss-before` @ `1.0.0`

Choose deterministic first-miss witness by deadline, core, row and job number.

Reference profile: `collections`. Exact Data contracts used: `P`.


**Step 1 — Open a blank calculation and name it**

1. In the full Calculation editor, click **File → New definition**. Keep an
   export of the previous component before replacing its draft.
2. Click **Contract → Definition identity & description**. Enter these values:

| Field | Enter |
| --- | --- |
| Namespaced ID | `practice.sdl.scheduling.project.miss-before` |
| Exact version | `1.0.0` |
| Display name | `My C099 · miss-before` |
| Author | Your own name |
| License | `MIT` |
| Design level | Component |
| Description | Explain the purpose stated immediately above in your own words |

**Expected:** the editor title identifies your personal component. The reference
package identity above is only a lookup key, not the ID to publish over.

**Step 2 — Enable its types and add its ports**

1. Click **File** and scroll inside the command panel to **Structured data &
   contracts**. Expand it. Click **Enable structured data** if it is shown.
2. In **Installed data contract**, select and **Embed data contract** for: **P** = `sdl.scheduling.project @ 1.0.0`.
3. Confirm those contract names appear below the picker.

Click **Structure → Typed interface**. For **each row** below, click the named
**Add input** or **Add output** button, set **Port name**, then select the exact
**Port type**. Use the alias table above to identify each exact record contract.

| Click | Set Port name | Select Port type |
| --- | --- | --- |
| **Public inputs → Add input** | `left` | `P.Job` |
| **Public inputs → Add input** | `right` | `P.Job` |
| **Public outputs → Add output** | `leftWins` | `boolean` |

**Expected:** the interface lists **2 inputs** and **1 outputs** with the names
above. Fix missing/unresolved types before placing nodes.

**Step 3 — Place and configure every node**

1. Click **Behavior → Composition**. If needed, click **Show library** and
   **Show inspector**.
2. In **Execution limits**, select **Execution profile → Collection processing**.
3. Work down the next table in order. Search for the stated palette item and
   click its **Add** button. Select the newly placed node.
4. Set **Local node ID** to the first column exactly; click outside the field
   to apply it. Then follow that row's field/type/mode action and every input
   source instruction. X/Y coordinates are optional layout values.
5. For a Record field, bind its record input before choosing **Field to
   extract**. For Make record, choose **Constructed record type** before
   entering its field bindings.



| Set Local node ID | Click / configure | Set these input sources | Optional X, Y |
| --- | --- | --- | --- |
| `n1` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → jobNumber** | **value source** → **Input · left** | `0, 0` |
| `n2` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → jobNumber** | **value source** → **Input · right** | `340, 0` |
| `n3` | Search **Less or equal** → **Add** | **left source** → **n1.result**<br>**right source** → **n2.result** | `680, 0` |
| `n4` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → taskOrder** | **value source** → **Input · left** | `1020, 0` |
| `n5` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → taskOrder** | **value source** → **Input · right** | `0, 200` |
| `n6` | Search **Equal** → **Add** | **left source** → **n4.result**<br>**right source** → **n5.result** | `340, 200` |
| `n7` | Search **Less than** → **Add** | **left source** → **n4.result**<br>**right source** → **n5.result** | `680, 200` |
| `n8` | Search **Select** → **Add** | **condition source** → **n6.result**<br>**falseValue source** → **n7.result**<br>**trueValue source** → **n3.result** | `1020, 200` |
| `n9` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → coreId** | **value source** → **Input · left** | `0, 400` |
| `n10` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → coreId** | **value source** → **Input · right** | `340, 400` |
| `n11` | Search **Equal** → **Add** | **left source** → **n9.result**<br>**right source** → **n10.result** | `680, 400` |
| `n12` | Search **Less than** → **Add** | **left source** → **n9.result**<br>**right source** → **n10.result** | `1020, 400` |
| `n13` | Search **Select** → **Add** | **condition source** → **n11.result**<br>**falseValue source** → **n12.result**<br>**trueValue source** → **n8.result** | `0, 600` |
| `n14` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → absoluteDeadline** | **value source** → **Input · left** | `340, 600` |
| `n15` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → absoluteDeadline** | **value source** → **Input · right** | `680, 600` |
| `n16` | Search **Equal** → **Add** | **left source** → **n14.result**<br>**right source** → **n15.result** | `1020, 600` |
| `n17` | Search **Less than** → **Add** | **left source** → **n14.result**<br>**right source** → **n15.result** | `0, 800` |
| `n18` | Search **Select** → **Add** | **condition source** → **n16.result**<br>**falseValue source** → **n17.result**<br>**trueValue source** → **n13.result** | `340, 800` |

**Expected:** all **18 nodes** exist and every row's input controls have a
source. A red Unbound or Unresolved control still needs correction.

**Step 4 — Bind the public outputs and validate**

In the right inspector, scroll to **Public output bindings**. Set each named
output's source as follows:



| Public output control | Choose its source |
| --- | --- |
| **Output leftWins source** | **n18.result** |

Click **Validate composition**. Expect a notice beginning **Valid typed
composition**, with no validation issue list. This checks the graph's structure
and exact types; it does not by itself prove the mathematical result.



**Step 5 — Record the test status honestly**

This reference helper has **no supplied standalone definition case**. Do not
copy an observed output into Expected and call it independent verification.
You may enter a paper-derived helper example from the learning guide. Otherwise
record **structure validated; behavior awaiting parent tests**, then assemble
and test its calling public root ([C101](#component-c101)).

A zero-case test report is **Unverified**. Publishing this helper for parent
assembly does not change that status.


**Step 6 — Publish, export and stop this component lesson**

1. Click **File → Install bundle**. Expect **Exact bundle installed**.
2. Click **File → Export bundle**. Keep the downloaded JSON; optionally rename
   a saved copy to `C099-miss-before.bundle.json`.
3. Record `C099 → practice.sdl.scheduling.project.miss-before @ 1.0.0` and the actual exported root
   digest in your learning log. Do not copy the reference digest.
4. When a later table says **Add My C099**, search for your published display
   name and add that component. Do not import its bundle over the parent draft.

**Stop:** the required nodes, ports and output bindings are present; validation
succeeds; the helper is marked awaiting independent/parent tests; and your personal
bundle has been exported. Start the next component only after saving this one.

<a id="component-c100"></a>

### C100 · find-miss-step

Reference package: `sdl.scheduling.project.find-miss-step` @ `1.0.0`

Only unfinished Jobs of cores active before this tick are checked, including their exact final endpoint.

Reference profile: `collections`. Exact Data contracts used: `P`.


**Step 1 — Open a blank calculation and name it**

1. In the full Calculation editor, click **File → New definition**. Keep an
   export of the previous component before replacing its draft.
2. Click **Contract → Definition identity & description**. Enter these values:

| Field | Enter |
| --- | --- |
| Namespaced ID | `practice.sdl.scheduling.project.find-miss-step` |
| Exact version | `1.0.0` |
| Display name | `My C100 · find-miss-step` |
| Author | Your own name |
| License | `MIT` |
| Design level | Component |
| Description | Explain the purpose stated immediately above in your own words |

**Expected:** the editor title identifies your personal component. The reference
package identity above is only a lookup key, not the ID to publish over.

**Step 2 — Enable its types and add its ports**

1. Click **File** and scroll inside the command panel to **Structured data &
   contracts**. Expand it. Click **Enable structured data** if it is shown.
2. In **Installed data contract**, select and **Embed data contract** for: **P** = `sdl.scheduling.project @ 1.0.0`.
3. Confirm those contract names appear below the picker.

Click **Structure → Typed interface**. For **each row** below, click the named
**Add input** or **Add output** button, set **Port name**, then select the exact
**Port type**. Use the alias table above to identify each exact record contract.

| Click | Set Port name | Select Port type |
| --- | --- | --- |
| **Public inputs → Add input** | `value` | `P.Job` |
| **Public inputs → Add input** | `item` | `P.Job` |
| **Public inputs → Add input** | `intervals` | `collection<P.Interval>` |
| **Public inputs → Add input** | `before` | `integer` |
| **Public inputs → Add input** | `now` | `integer` |
| **Public outputs → Add output** | `value` | `P.Job` |

**Expected:** the interface lists **5 inputs** and **1 outputs** with the names
above. Fix missing/unresolved types before placing nodes.

**Step 3 — Place and configure every node**

1. Click **Behavior → Composition**. If needed, click **Show library** and
   **Show inspector**.
2. In **Execution limits**, select **Execution profile → Collection processing**.
3. Work down the next table in order. Search for the stated palette item and
   click its **Add** button. Select the newly placed node.
4. Set **Local node ID** to the first column exactly; click outside the field
   to apply it. Then follow that row's field/type/mode action and every input
   source instruction. X/Y coordinates are optional layout values.
5. For a Record field, bind its record input before choosing **Field to
   extract**. For Make record, choose **Constructed record type** before
   entering its field bindings.



| Set Local node ID | Click / configure | Set these input sources | Optional X, Y |
| --- | --- | --- | --- |
| `n1` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → coreId** | **value source** → **Input · item** | `0, 0` |
| `n2` | Search **My C077** → **Add**; use [your C077](#component-c077); **Execution mode → Once** | **coreId source** → **n1.result**<br>**intervals source** → **Input · intervals**<br>**now source** → **Input · before** | `340, 0` |
| `n3` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → absoluteDeadline** | **value source** → **Input · item** | `680, 0` |
| `n4` | Search **Less or equal** → **Add** | **left source** → **n3.result**<br>**right source** → **Input · now** | `1020, 0` |
| `n5` | Search **And** → **Add** | **left source** → **n2.active**<br>**right source** → **n4.result** | `0, 200` |
| `n6` | Search **My C099** → **Add**; use [your C099](#component-c099); **Execution mode → Once** | **left source** → **Input · item**<br>**right source** → **Input · value** | `340, 200` |
| `n7` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → taskOrder** | **value source** → **Input · value** | `680, 200` |
| `n8` | Search **Equal** → **Add** | **left source** → **n7.result**<br>**right source** → **Typed literal**; integer `0` | `1020, 200` |
| `n9` | Search **Or** → **Add** | **left source** → **n8.result**<br>**right source** → **n6.leftWins** | `0, 400` |
| `n10` | Search **And** → **Add** | **left source** → **n5.result**<br>**right source** → **n9.result** | `340, 400` |
| `n11` | Search **Select** → **Add** | **condition source** → **n10.result**<br>**falseValue source** → **Input · value**<br>**trueValue source** → **Input · item** | `680, 400` |

**Expected:** all **11 nodes** exist and every row's input controls have a
source. A red Unbound or Unresolved control still needs correction.

**Step 4 — Bind the public outputs and validate**

In the right inspector, scroll to **Public output bindings**. Set each named
output's source as follows:



| Public output control | Choose its source |
| --- | --- |
| **Output value source** | **n11.result** |

Click **Validate composition**. Expect a notice beginning **Valid typed
composition**, with no validation issue list. This checks the graph's structure
and exact types; it does not by itself prove the mathematical result.



**Step 5 — Record the test status honestly**

This reference helper has **no supplied standalone definition case**. Do not
copy an observed output into Expected and call it independent verification.
You may enter a paper-derived helper example from the learning guide. Otherwise
record **structure validated; behavior awaiting parent tests**, then assemble
and test its calling public root ([C101](#component-c101)).

A zero-case test report is **Unverified**. Publishing this helper for parent
assembly does not change that status.


**Step 6 — Publish, export and stop this component lesson**

1. Click **File → Install bundle**. Expect **Exact bundle installed**.
2. Click **File → Export bundle**. Keep the downloaded JSON; optionally rename
   a saved copy to `C100-find-miss-step.bundle.json`.
3. Record `C100 → practice.sdl.scheduling.project.find-miss-step @ 1.0.0` and the actual exported root
   digest in your learning log. Do not copy the reference digest.
4. When a later table says **Add My C100**, search for your published display
   name and add that component. Do not import its bundle over the parent draft.

**Stop:** the required nodes, ports and output bindings are present; validation
succeeds; the helper is marked awaiting independent/parent tests; and your personal
bundle has been exported. Start the next component only after saving this one.

<a id="component-c101"></a>

### C101 · tick

Reference package: `sdl.scheduling.project.tick` @ `1.0.0`

Portable RM/DM/EDF partitioned scheduling: one global unit, one visible execution per active core, exact endpoint checks, retirement, due releases, first-miss latch and frozen finished-core snapshots.

Reference profile: `collections`. Exact Data contracts used: `P`.


**Step 1 — Open a blank calculation and name it**

1. In the full Calculation editor, click **File → New definition**. Keep an
   export of the previous component before replacing its draft.
2. Click **Contract → Definition identity & description**. Enter these values:

| Field | Enter |
| --- | --- |
| Namespaced ID | `practice.sdl.scheduling.project.tick` |
| Exact version | `1.0.0` |
| Display name | `My C101 · tick` |
| Author | Your own name |
| License | `MIT` |
| Design level | Component |
| Description | Explain the purpose stated immediately above in your own words |

**Expected:** the editor title identifies your personal component. The reference
package identity above is only a lookup key, not the ID to publish over.

**Step 2 — Enable its types and add its ports**

1. Click **File** and scroll inside the command panel to **Structured data &
   contracts**. Expand it. Click **Enable structured data** if it is shown.
2. In **Installed data contract**, select and **Embed data contract** for: **P** = `sdl.scheduling.project @ 1.0.0`.
3. Confirm those contract names appear below the picker.

Click **Structure → Typed interface**. For **each row** below, click the named
**Add input** or **Add output** button, set **Port name**, then select the exact
**Port type**. **P.Task** means the Task record from P, not a collection;
**collection&lt;P.Task&gt;** means its record collection.

| Click | Set Port name | Select Port type |
| --- | --- | --- |
| **Public inputs → Add input** | `tasks` | `collection<P.Task>` |
| **Public inputs → Add input** | `cores` | `collection<P.Core>` |
| **Public inputs → Add input** | `jobs` | `collection<P.Job>` |
| **Public inputs → Add input** | `intervals` | `collection<P.Interval>` |
| **Public inputs → Add input** | `request` | `P.Request` |
| **Public inputs → Add input** | `now` | `integer` |
| **Public inputs → Add input** | `status` | `P.RunStatus` |
| **Public outputs → Add output** | `newJobs` | `collection<P.Job>` |
| **Public outputs → Add output** | `nextNow` | `integer` |
| **Public outputs → Add output** | `newStatus` | `P.RunStatus` |
| **Public outputs → Add output** | `accepted` | `boolean` |
| **Public outputs → Add output** | `complete` | `boolean` |
| **Public outputs → Add output** | `reason` | `string` |
| **Public outputs → Add output** | `stopped` | `boolean` |

**Expected:** the interface lists **7 inputs** and **7 outputs** with the names
above. Fix missing/unresolved types before placing nodes.

**Step 3 — Place and configure every node**

1. Click **Behavior → Composition**. If needed, click **Show library** and
   **Show inspector**.
2. In **Execution limits**, select **Execution profile → Collection processing**.
3. Work down the next table in order. Search for the stated palette item and
   click its **Add** button. Select the newly placed node.
4. Set **Local node ID** to the first column exactly; click outside the field
   to apply it. Then follow that row's field/type/mode action and every input
   source instruction. X/Y coordinates are optional layout values.
5. For a Record field, bind its record input before choosing **Field to
   extract**. For Make record, choose **Constructed record type** before
   entering its field bindings.



| Set Local node ID | Click / configure | Set these input sources | Optional X, Y |
| --- | --- | --- | --- |
| `n1` | Search **My C092** → **Add**; use [your C092](#component-c092); **Execution mode → Once** | **cores source** → **Input · cores**<br>**intervals source** → **Input · intervals**<br>**jobs source** → **Input · jobs**<br>**now source** → **Input · now**<br>**request source** → **Input · request**<br>**status source** → **Input · status**<br>**tasks source** → **Input · tasks** | `0, 0` |
| `n2` | Search **Select** → **Add** | **condition source** → **n1.ready**<br>**falseValue source** → **Typed literal**; exact **collection<P.Job>**; leave **0 records**<br>**trueValue source** → **Input · jobs** | `340, 0` |
| `n3` | Search **Select** → **Add** | **condition source** → **n1.ready**<br>**falseValue source** → **Typed literal**; exact **collection<P.Core>**; leave **0 records**<br>**trueValue source** → **Input · cores** | `680, 0` |
| `n4` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → algorithm** | **value source** → **Input · request** | `1020, 0` |
| `n5` | Search **My C096** → **Add**; use [your C096](#component-c096); **Execution mode → Fold collection**; **Maximum iterations → 16**; **Iteration evidence → Inherit execution profile** | **algorithm source** → **n4.result**<br>**intervals source** → **Input · intervals**<br>**jobs source** → **n2.result**<br>**now source** → **Input · now**<br>**value source** → **Typed literal**; exact **collection<P.Job>**; leave **0 records**<br>**values source** → **n3.result** | `0, 200` |
| `n6` | Search **My C098** → **Add**; use [your C098](#component-c098); **Execution mode → Fold collection**; **Maximum iterations → 64**; **Iteration evidence → Summary only** | **updates source** → **n5.result**<br>**value source** → **Typed literal**; exact **collection<P.Job>**; leave **0 records**<br>**values source** → **n2.result** | `340, 200` |
| `n7` | Search **Select** → **Add** | **condition source** → **n1.ready**<br>**falseValue source** → **Typed literal**; integer `0`<br>**trueValue source** → **Typed literal**; integer `1` | `680, 200` |
| `n8` | Search **Add** → **Add** | **left source** → **Input · now**<br>**right source** → **n7.result** | `1020, 200` |
| `n9` | Search **My C100** → **Add**; use [your C100](#component-c100); **Execution mode → Fold collection**; **Maximum iterations → 64**; **Iteration evidence → Summary only** | **before source** → **Input · now**<br>**intervals source** → **Input · intervals**<br>**now source** → **n8.result**<br>**value source** → **Typed literal**; enter [L062](#literal-l062) using the literal-entry instructions above<br>**values source** → **n6.result** | `0, 400` |
| `n10` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → taskOrder** | **value source** → **n9.result** | `340, 400` |
| `n11` | Search **Less than** → **Add** | **left source** → **Typed literal**; integer `0`<br>**right source** → **n10.result** | `680, 400` |
| `n12` | Search **Not** → **Add** | **value source** → **n11.result** | `1020, 400` |
| `n13` | Search **And** → **Add** | **left source** → **n1.ready**<br>**right source** → **n12.result** | `0, 600` |
| `n14` | Search **Select** → **Add** | **condition source** → **n13.result**<br>**falseValue source** → **Typed literal**; exact **collection<P.Task>**; leave **0 records**<br>**trueValue source** → **Input · tasks** | `340, 600` |
| `n15` | Search **My C081** → **Add**; use [your C081](#component-c081); **Execution mode → Fold collection**; **Maximum iterations → 16**; **Iteration evidence → Summary only** | **before source** → **Input · now**<br>**intervals source** → **Input · intervals**<br>**now source** → **n8.result**<br>**value source** → **n6.result**<br>**values source** → **n14.result** | `680, 600` |
| `n16` | Search **Collection count** → **Add** | **values source** → **n15.result** | `1020, 600` |
| `n17` | Search **My C065** → **Add**; use [your C065](#component-c065); **Execution mode → Once** | **lower source** → **Typed literal**; integer `0`<br>**upper source** → **Typed literal**; integer `64`<br>**value source** → **n16.result** | `0, 800` |
| `n18` | Search **And** → **Add** | **left source** → **n1.complete**<br>**right source** → **n5.completed** | `340, 800` |
| `n19` | Search **And** → **Add** | **left source** → **n18.result**<br>**right source** → **n6.completed** | `680, 800` |
| `n20` | Search **And** → **Add** | **left source** → **n19.result**<br>**right source** → **n9.completed** | `1020, 800` |
| `n21` | Search **And** → **Add** | **left source** → **n20.result**<br>**right source** → **n15.completed** | `0, 1000` |
| `n22` | Search **And** → **Add** | **left source** → **n21.result**<br>**right source** → **n17.valid** | `340, 1000` |
| `n23` | Search **And** → **Add** | **left source** → **n1.ready**<br>**right source** → **n22.result** | `680, 1000` |
| `n24` | Search **My C082** → **Add**; use [your C082](#component-c082); **Execution mode → Fold collection**; **Maximum iterations → 16**; **Iteration evidence → Summary only** | **now source** → **n8.result**<br>**value source** → **Typed literal**; Boolean **false**<br>**values source** → **Input · intervals** | `1020, 1000` |
| `n25` | Search **My C083** → **Add**; use [your C083](#component-c083); **Execution mode → Fold collection**; **Maximum iterations → 16**; **Iteration evidence → Summary only** | **value source** → **Typed literal**; Boolean **false**<br>**values source** → **Input · intervals** | `0, 1200` |
| `n26` | Search **My C084** → **Add**; use [your C084](#component-c084); **Execution mode → Once** | **accepted source** → **n23.result**<br>**active source** → **n24.result**<br>**diagnostic source** → **n25.result**<br>**initializing source** → **Typed literal**; Boolean **false**<br>**miss source** → **n11.result**<br>**missJob source** → **n9.result**<br>**nextNow source** → **n8.result**<br>**status source** → **Input · status** | `340, 1200` |
| `n27` | Search **Select** → **Add** | **condition source** → **n23.result**<br>**falseValue source** → **Input · jobs**<br>**trueValue source** → **n15.result** | `680, 1200` |
| `n28` | Search **Select** → **Add** | **condition source** → **n23.result**<br>**falseValue source** → **Input · now**<br>**trueValue source** → **n8.result** | `1020, 1200` |
| `n29` | Search **Select** → **Add** | **condition source** → **n22.result**<br>**falseValue source** → **Typed literal**; string `resource_limit_or_invalid_owned_state`<br>**trueValue source** → **n1.reason** | `0, 1400` |
| `n30` | Search **Record field** → **Add**; bind **value** first, then **Field to extract → stopped** | **value source** → **n26.status** | `340, 1400` |

**Expected:** all **30 nodes** exist and every row's input controls have a
source. A red Unbound or Unresolved control still needs correction.

**Step 4 — Bind the public outputs and validate**

In the right inspector, scroll to **Public output bindings**. Set each named
output's source as follows:



| Public output control | Choose its source |
| --- | --- |
| **Output accepted source** | **n23.result** |
| **Output complete source** | **n22.result** |
| **Output newJobs source** | **n27.result** |
| **Output newStatus source** | **n26.status** |
| **Output nextNow source** | **n28.result** |
| **Output reason source** | **n29.result** |
| **Output stopped source** | **n30.result** |

Click **Validate composition**. Expect a notice beginning **Valid typed
composition**, with no validation issue list. This checks the graph's structure
and exact types; it does not by itself prove the mathematical result.



**Step 5 — Enter and run its 4 independent definition cases**

1. Click **Execution → Evaluate & test**.
2. Click **Add test case** for the first numbered case below. Set **Test name**
   to that case's title.
3. For each Input row, fill **Test input PORT**. For each Expected row, fill
   **Expected PORT**. Enter every declared field and preserve the exact record
   type; use the linked literal's field list for structured values.
4. Repeat **Add test case** for the remaining cases. **Selected test** lets you
   return to a case; the interface has no Duplicate test case button.
5. Click **Run definition tests**. Expect all **4 cases** to pass. Stop and
   inspect a failed output before installing this version.

The following values were supplied independently in the reference; they are
not copied from an evaluation of the graph you have just built.

Native definition cases (complete public inputs and expected outputs):

**1. Idle before an offset still advances one global unit**

| Direction | Port | Value |
| --- | --- | --- |
| Input | `cores` | [L063](#literal-l063) |
| Input | `intervals` | [L064](#literal-l064) |
| Input | `jobs` | `collection<P.Job>[]` |
| Input | `now` | `0` |
| Input | `request` | [L069](#literal-l069) |
| Input | `status` | [L068](#literal-l068) |
| Input | `tasks` | [L070](#literal-l070) |
| Expected | `accepted` | `true` |
| Expected | `complete` | `true` |
| Expected | `newJobs` | `collection<P.Job>[]` |
| Expected | `newStatus` | [L071](#literal-l071) |
| Expected | `nextNow` | `1` |
| Expected | `reason` | `"accepted"` |
| Expected | `stopped` | `false` |


**2. Completion exactly at the deadline succeeds and retires**

| Direction | Port | Value |
| --- | --- | --- |
| Input | `cores` | [L063](#literal-l063) |
| Input | `intervals` | [L064](#literal-l064) |
| Input | `jobs` | [L072](#literal-l072) |
| Input | `now` | `0` |
| Input | `request` | [L073](#literal-l073) |
| Input | `status` | [L068](#literal-l068) |
| Input | `tasks` | [L074](#literal-l074) |
| Expected | `accepted` | `true` |
| Expected | `complete` | `true` |
| Expected | `newJobs` | `collection<P.Job>[]` |
| Expected | `newStatus` | [L071](#literal-l071) |
| Expected | `nextNow` | `1` |
| Expected | `reason` | `"accepted"` |
| Expected | `stopped` | `false` |


**3. First deadline miss commits its unfinished witness**

| Direction | Port | Value |
| --- | --- | --- |
| Input | `cores` | [L063](#literal-l063) |
| Input | `intervals` | [L064](#literal-l064) |
| Input | `jobs` | [L075](#literal-l075) |
| Input | `now` | `0` |
| Input | `request` | [L003](#literal-l003) |
| Input | `status` | [L068](#literal-l068) |
| Input | `tasks` | [L076](#literal-l076) |
| Expected | `accepted` | `true` |
| Expected | `complete` | `true` |
| Expected | `newJobs` | [L072](#literal-l072) |
| Expected | `newStatus` | [L077](#literal-l077) |
| Expected | `nextNow` | `1` |
| Expected | `reason` | `"accepted"` |
| Expected | `stopped` | `true` |


**4. Stopped miss is denied while its evidence remains complete**

| Direction | Port | Value |
| --- | --- | --- |
| Input | `cores` | [L063](#literal-l063) |
| Input | `intervals` | [L064](#literal-l064) |
| Input | `jobs` | [L072](#literal-l072) |
| Input | `now` | `1` |
| Input | `request` | [L003](#literal-l003) |
| Input | `status` | [L077](#literal-l077) |
| Input | `tasks` | [L076](#literal-l076) |
| Expected | `accepted` | `false` |
| Expected | `complete` | `true` |
| Expected | `newJobs` | [L072](#literal-l072) |
| Expected | `newStatus` | [L077](#literal-l077) |
| Expected | `nextNow` | `1` |
| Expected | `reason` | `"stopped_or_no_active_core"` |
| Expected | `stopped` | `true` |


**Step 6 — Publish, export and stop this component lesson**

1. Click **File → Install bundle**. Expect **Exact bundle installed**.
2. Click **File → Export bundle**. Keep the downloaded JSON; optionally rename
   a saved copy to `C101-tick.bundle.json`.
3. Record `C101 → practice.sdl.scheduling.project.tick @ 1.0.0` and the actual exported root
   digest in your learning log. Do not copy the reference digest.
4. When a later table says **Add My C101**, search for your published display
   name and add that component. Do not import its bundle over the parent draft.

**Stop:** the required nodes, ports and output bindings are present; validation
succeeds; all 4 supplied cases pass; and your personal
bundle has been exported. Start the next component only after saving this one.

## State owner blueprint

Use [Phase K of the learning guide](SCHEDULING_PROJECT_BUILD_IT_YOURSELF.md#15-phase-k--create-your-own-state-owner) for the exact screen-by-screen State actions. In the tables below, C085 and C101 mean **your published personal initializer and tick**, not an unchanged reference handler. Use the same seven slot names and six command outputs when retaining the coordinator wiring.


`sdl.scheduling.project.execution` @ `1.0.0` · digest `c941d047df8b997de3c7e8fe610e7cd8ecf955c8bacf4fb3377338c1f820c39a`

Portable bounded RM/DM/EDF execution for offset-aware independent periodic tasks on partitioned identical cores. Multiple jobs per task coexist. One global clock, zero work, exact-deadline completion, per-core endpoints, first-miss commit and stopped denials are explicit. Task/core/job capacity and safe-integer limits are operational bounds, never mathematical infeasibility proofs.

Metadata: schema 1; name `Periodic scheduling project execution`; author `SDL Studio contributors`; license `MIT`; evaluation profile `collections`. All seven slots are durable. Effects: none.

| Slot | Type | Durability | Reference initial value |
| --- | --- | --- | --- |
| `tasks` | `collection<P.Task>` | durable | [L066](#literal-l066) |
| `cores` | `collection<P.Core>` | durable | [L014](#literal-l014) |
| `jobs` | `collection<P.Job>` | durable | `collection<P.Job>[]` |
| `intervals` | `collection<P.Interval>` | durable | [L064](#literal-l064) |
| `request` | `P.Request` | durable | [L003](#literal-l003) |
| `now` | `integer` | durable | `0` |
| `status` | `P.RunStatus` | durable | [L065](#literal-l065) |


The initial values above are a twelve-unit **bounded demonstration**, not an analytical certificate. The complete experiment supplies assigned tasks, exact loads and theorem-backed per-core intervals as initial overrides. Do not call its arbitrary end=12 a general feasibility proof.

### State command initialize

Decision: [C085](#component-c085). No caller inputs. Accepted output: `accepted`. A false accepted value denies writes; a first scheduling miss is an accepted, committed transition with a latched stopped status.

| Decision input | Bound source |
| --- | --- |
| `cores` | `state.cores` |
| `intervals` | `state.intervals` |
| `jobs` | `state.jobs` |
| `now` | `state.now` |
| `request` | `state.request` |
| `status` | `state.status` |
| `tasks` | `state.tasks` |


| Owned slot written | Decision output |
| --- | --- |
| `jobs` | `newJobs` |
| `now` | `nextNow` |
| `status` | `newStatus` |


| Command result | Type | Decision output |
| --- | --- | --- |
| `accepted` | `boolean` | `accepted` |
| `nextNow` | `integer` | `nextNow` |
| `runStatus` | `P.RunStatus` | `newStatus` |
| `stopped` | `boolean` | `stopped` |
| `complete` | `boolean` | `complete` |
| `reason` | `string` | `reason` |


Effects emitted: none. Preserve the platform receipt/revision protocol; do not rebuild restart or retry by editing `now` alone.

### State command tick

Decision: [C101](#component-c101). No caller inputs. Accepted output: `accepted`. A false accepted value denies writes; a first scheduling miss is an accepted, committed transition with a latched stopped status.

| Decision input | Bound source |
| --- | --- |
| `cores` | `state.cores` |
| `intervals` | `state.intervals` |
| `jobs` | `state.jobs` |
| `now` | `state.now` |
| `request` | `state.request` |
| `status` | `state.status` |
| `tasks` | `state.tasks` |


| Owned slot written | Decision output |
| --- | --- |
| `jobs` | `newJobs` |
| `now` | `nextNow` |
| `status` | `newStatus` |


| Command result | Type | Decision output |
| --- | --- | --- |
| `accepted` | `boolean` | `accepted` |
| `nextNow` | `integer` | `nextNow` |
| `runStatus` | `P.RunStatus` | `newStatus` |
| `stopped` | `boolean` | `stopped` |
| `complete` | `boolean` | `complete` |
| `reason` | `string` | `reason` |


Effects emitted: none. Preserve the platform receipt/revision protocol; do not rebuild restart or retry by editing `now` alone.

## Final executable experiment blueprint

`sdl.scheduling.project.experiment` @ `1.0.0` · exact plan `b4d2b5773a0a3b20c3aeb3421e6dfd78b3e9817d3dbef5bb781c148be552e68c`

This nine-stage plan is the executable coordinator. Its input dataset mapping and batch matrix are separate from component behavior. The [learning guide](SCHEDULING_PROJECT_BUILD_IT_YOURSELF.md) explains where the current UI requires importing/preparing plan JSON; this table documents every stage without hiding its bindings.

| Direction | Port | Type |
| --- | --- | --- |
| Input | `tasks` | `collection<P.Task>` |
| Input | `request` | `P.Request` |
| Output | `status` | `string` |
| Output | `exitCode` | `integer` |
| Output | `complete` | `boolean` |
| Output | `simulationUsed` | `boolean` |
| Output | `firstMissTime` | `integer` |
| Output | `missCoreId` | `integer` |
| Output | `missTaskId` | `string` |
| Output | `missJobNumber` | `integer` |
| Output | `reason` | `string` |
| Output | `assignedTasks` | `collection<P.Task>` |
| Output | `cores` | `collection<P.Core>` |
| Output | `analyses` | `collection<P.Analysis>` |
| Output | `intervals` | `collection<P.Interval>` |


| Variable | Type | Initial value |
| --- | --- | --- |
| `validationProceed` | `boolean` | `false` |
| `partitionProceed` | `boolean` | `false` |
| `preparationProceed` | `boolean` | `false` |
| `preparationComplete` | `boolean` | `false` |
| `simulationRequired` | `boolean` | `false` |
| `assignedTasks` | `collection<P.Task>` | `collection<P.Task>[]` |
| `cores` | `collection<P.Core>` | `collection<P.Core>[]` |
| `hyperperiod` | `integer` | `1` |
| `analyses` | `collection<P.Analysis>` | `collection<P.Analysis>[]` |
| `intervals` | `collection<P.Interval>` | `collection<P.Interval>[]` |
| `preparationResult` | `P.PreparationResult` | [L078](#literal-l078) |
| `runStatus` | `P.RunStatus` | [L065](#literal-l065) |
| `simulationStopped` | `boolean` | `false` |
| `simulationComplete` | `boolean` | `false` |
| `simulationNow` | `integer` | `0` |
| `commandAccepted` | `boolean` | `false` |
| `commandReason` | `string` | `""` |


Entry: `validate`.

### Stage validate · Validate task records and options

Kind: `call`; reference position `0, 0`.

Route: `var.validationProceed` true → `partition`; false → `endPreparation`.

Call [C008](#component-c008).

| Destination input | Source |
| --- | --- |
| `request` | `input.request` |
| `tasks` | `input.tasks` |


| Variable assigned | Model output |
| --- | --- |
| `preparationResult` | `result` |
| `validationProceed` | `proceed` |


### Stage partition · Rank and partition tasks

Kind: `call`; reference position `340, 0`.

Route: `var.partitionProceed` true → `analyseCores`; false → `endPreparation`.

Call [C026](#component-c026).

| Destination input | Source |
| --- | --- |
| `request` | `input.request` |
| `tasks` | `input.tasks` |


| Variable assigned | Model output |
| --- | --- |
| `assignedTasks` | `assignedTasks` |
| `cores` | `cores` |
| `hyperperiod` | `hyperperiod` |
| `partitionProceed` | `proceed` |
| `preparationResult` | `result` |


### Stage analyseCores · Analyse and plan each assigned core

Kind: `foreach`; reference position `680, 0`.

Next: `finalize`.

Traverse `var.cores` in order. Bind each item to model input `core`. Call [C057](#component-c057).

| Other model input | Source |
| --- | --- |
| `hyperperiod` | `var.hyperperiod` |
| `request` | `input.request` |
| `tasks` | `var.assignedTasks` |


| Collected variable | Model record output |
| --- | --- |
| `analyses` | `analysis` |
| `intervals` | `interval` |


### Stage finalize · Choose analytical result or simulation

Kind: `call`; reference position `1020, 0`.

Route: `var.preparationProceed` true → `owner`; false → `endPreparation`.

Call [C064](#component-c064).

| Destination input | Source |
| --- | --- |
| `analyses` | `var.analyses` |
| `intervals` | `var.intervals` |


| Variable assigned | Model output |
| --- | --- |
| `preparationComplete` | `complete` |
| `preparationProceed` | `proceed` |
| `preparationResult` | `result` |
| `simulationRequired` | `simulationRequired` |


### Stage owner · Create the prepared simulation owner

Kind: `owner`; reference position `1020, 220`.

Next: `initialize`.

Owner alias `simulation` uses the State machine above. Initial overrides:

| Owned slot | Source |
| --- | --- |
| `cores` | `var.cores` |
| `intervals` | `var.intervals` |
| `jobs` | `collection<P.Job>[]` |
| `now` | `0` |
| `request` | `input.request` |
| `status` | [L065](#literal-l065) |
| `tasks` | `var.assignedTasks` |


### Stage initialize · Initialize eligible job releases

Kind: `command`; reference position `680, 220`.

Next: `simulate`.

Owner `simulation`; command `initialize`; caller inputs: none; required complete-output guard `complete`.

| Variable assigned | Command result |
| --- | --- |
| `commandAccepted` | `accepted` |
| `commandReason` | `reason` |
| `runStatus` | `runStatus` |
| `simulationComplete` | `complete` |
| `simulationNow` | `nextNow` |
| `simulationStopped` | `stopped` |


### Stage simulate · Execute until first miss or all intervals complete

Kind: `repeat`; reference position `340, 220`.

Next: `endSimulation`.

Owner `simulation`; command `tick`; caller inputs: none; required complete-output guard `complete`.

Repeat until `var.simulationStopped` is true, maximum 3000000 commands. The per-case transition budget also counts non-repeat stages. Reaching either bound without a scheduling certificate is operationally incomplete.

| Variable assigned | Command result |
| --- | --- |
| `commandAccepted` | `accepted` |
| `commandReason` | `reason` |
| `runStatus` | `runStatus` |
| `simulationComplete` | `complete` |
| `simulationNow` | `nextNow` |
| `simulationStopped` | `stopped` |


### Stage endPreparation · Prepared analytical or unsupported result

Kind: `end`; reference position `1360, 0`.

| Project output | Source |
| --- | --- |
| `analyses` | `var.analyses` |
| `assignedTasks` | `var.assignedTasks` |
| `complete` | `var.preparationResult.complete` |
| `cores` | `var.cores` |
| `exitCode` | `var.preparationResult.exitCode` |
| `firstMissTime` | `0` |
| `intervals` | `var.intervals` |
| `missCoreId` | `0` |
| `missJobNumber` | `0` |
| `missTaskId` | `""` |
| `reason` | `var.preparationResult.reason` |
| `simulationUsed` | `false` |
| `status` | `var.preparationResult.status` |


### Stage endSimulation · Recorded simulation result

Kind: `end`; reference position `0, 220`.

| Project output | Source |
| --- | --- |
| `analyses` | `var.analyses` |
| `assignedTasks` | `var.assignedTasks` |
| `complete` | `var.simulationComplete` |
| `cores` | `var.cores` |
| `exitCode` | `var.runStatus.exitCode` |
| `firstMissTime` | `var.runStatus.firstMissTime` |
| `intervals` | `var.intervals` |
| `missCoreId` | `var.runStatus.missCoreId` |
| `missJobNumber` | `var.runStatus.missJobNumber` |
| `missTaskId` | `var.runStatus.missTaskId` |
| `reason` | `var.runStatus.message` |
| `simulationUsed` | `var.runStatus.simulationUsed` |
| `status` | `var.runStatus.status` |


### Timeline evidence mapping

| Setting | Value |
| --- | --- |
| owner | `simulation` |
| clockSlot | `now` |
| component | [C095](#component-c095) |
| activityOutput | `executed` |
| itemInput | `item` |
| identityFields | `taskId, jobNumber` |
| laneInput | `coreId` |
| startInput | `now` |
| duration | `1` |
| itemSlot | `jobs` |
| releaseField | `releaseTime` |
| deadlineField | `absoluteDeadline` |
| flagSlot | `status.deadlineMiss` |


An analytical-only decision has no execution spans. Activity colors group the first identity value; the complete job identity and source path remain available through the activity selection/tooltip. SVG export uses the recorded plan mapping, not an unrelated edited draft.

## Structured literals

For each block, use the [literal-entry steps above](#enter-a-linked-structured-literal-or-test-value). Every field value is specified; type those values in the graphical editor. The text format is not a general expression language.


These are exact record/collection values used above, not executable expressions. `P`, `A`, `T`, `R` retain the exact Data identities declared earlier. Fields inside each record are listed in schema order. Write every field when entering a literal or expected result; an empty string is different from an omitted field. An empty collection retains its stated exact record type.

<a id="literal-l001"></a>

### L001 · A.DuplicateCounts

```text
A.DuplicateCounts{ids: 0, orders: 0}
```

<a id="literal-l002"></a>

### L002 · A.Validation

```text
A.Validation{valid: true, bounded: true}
```

<a id="literal-l003"></a>

### L003 · P.Request

```text
P.Request{algorithm: "RM", coreCount: 1, heuristic: "FF", sortOrder: "DU"}
```

<a id="literal-l004"></a>

### L004 · collection<P.Task>

```text
collection<P.Task>[
  P.Task{taskId: "T1", order: 1, offset: 0, wcet: 1, deadline: 4, period: 4, rank: 0, coreId: 0},
  P.Task{taskId: "T2", order: 2, offset: 0, wcet: 3, deadline: 6, period: 6, rank: 0, coreId: 0}
]
```

<a id="literal-l005"></a>

### L005 · P.PreparationResult

```text
P.PreparationResult{status: "prepared", exitCode: -1, complete: false, simulationRequired: false, reason: "valid"}
```

<a id="literal-l006"></a>

### L006 · collection<P.Task>

```text
collection<P.Task>[
  P.Task{taskId: "T1", order: 1, offset: 0, wcet: 1, deadline: 4, period: 0, rank: 0, coreId: 0}
]
```

<a id="literal-l007"></a>

### L007 · P.PreparationResult

```text
P.PreparationResult{status: "invalid_input", exitCode: -1, complete: false, simulationRequired: false, reason: "invalid_input"}
```

<a id="literal-l008"></a>

### L008 · collection<P.Task>

```text
collection<P.Task>[
  P.Task{taskId: "T1", order: 1, offset: 0, wcet: 1, deadline: 4, period: 1000001, rank: 0, coreId: 0}
]
```

<a id="literal-l009"></a>

### L009 · P.PreparationResult

```text
P.PreparationResult{status: "inconclusive", exitCode: -1, complete: false, simulationRequired: false, reason: "preparation_capacity_exceeded"}
```

<a id="literal-l010"></a>

### L010 · P.Task

```text
P.Task{taskId: "", order: 0, offset: 0, wcet: 0, deadline: 0, period: 0, rank: 0, coreId: 0}
```

<a id="literal-l011"></a>

### L011 · A.CoreChoice

```text
A.CoreChoice{found: false, coreId: 0, loadUnits: 0}
```

<a id="literal-l012"></a>

### L012 · A.LcmState

```text
A.LcmState{h: 1, complete: true}
```

<a id="literal-l013"></a>

### L013 · collection<P.Task>

```text
collection<P.Task>[
  P.Task{taskId: "T1", order: 1, offset: 0, wcet: 1, deadline: 4, period: 4, rank: 2, coreId: 1},
  P.Task{taskId: "T2", order: 2, offset: 0, wcet: 3, deadline: 6, period: 6, rank: 1, coreId: 1}
]
```

<a id="literal-l014"></a>

### L014 · collection<P.Core>

```text
collection<P.Core>[
  P.Core{coreId: 1, loadUnits: 9}
]
```

<a id="literal-l015"></a>

### L015 · P.PreparationResult

```text
P.PreparationResult{status: "prepared", exitCode: -1, complete: false, simulationRequired: false, reason: "prepared"}
```

<a id="literal-l016"></a>

### L016 · P.Request

```text
P.Request{algorithm: "RM", coreCount: 2, heuristic: "FF", sortOrder: "DU"}
```

<a id="literal-l017"></a>

### L017 · collection<P.Task>

```text
collection<P.Task>[
  P.Task{taskId: "T1", order: 1, offset: 0, wcet: 3, deadline: 5, period: 5, rank: 0, coreId: 0},
  P.Task{taskId: "T2", order: 2, offset: 0, wcet: 3, deadline: 5, period: 5, rank: 0, coreId: 0},
  P.Task{taskId: "T3", order: 3, offset: 0, wcet: 3, deadline: 5, period: 5, rank: 0, coreId: 0}
]
```

<a id="literal-l018"></a>

### L018 · collection<P.Task>

```text
collection<P.Task>[
  P.Task{taskId: "T1", order: 1, offset: 0, wcet: 3, deadline: 5, period: 5, rank: 1, coreId: 1},
  P.Task{taskId: "T2", order: 2, offset: 0, wcet: 3, deadline: 5, period: 5, rank: 2, coreId: 2},
  P.Task{taskId: "T3", order: 3, offset: 0, wcet: 3, deadline: 5, period: 5, rank: 3, coreId: 0}
]
```

<a id="literal-l019"></a>

### L019 · collection<P.Core>

```text
collection<P.Core>[
  P.Core{coreId: 1, loadUnits: 3},
  P.Core{coreId: 2, loadUnits: 3}
]
```

<a id="literal-l020"></a>

### L020 · P.PreparationResult

```text
P.PreparationResult{status: "partition_failed", exitCode: 1, complete: true, simulationRequired: false, reason: "partition_failed"}
```

<a id="literal-l021"></a>

### L021 · A.CoreAudit

```text
A.CoreAudit{count: 0, implicit: true, constrained: true, sameOffset: true, firstOffset: 0, maxOffset: 0, maxDeadline: 0, totalWcet: 0, impossible: false}
```

<a id="literal-l022"></a>

### L022 · R.InterferenceSum

```text
R.InterferenceSum{sum: 0, index: 0}
```

<a id="literal-l023"></a>

### L023 · R.ResponseAggregate

```text
R.ResponseAggregate{anyMiss: false, allComplete: true}
```

<a id="literal-l024"></a>

### L024 · collection<T.PeriodicTask>

```text
collection<T.PeriodicTask>[
  T.PeriodicTask{taskId: "A", offset: 0, wcet: 1, deadline: 4, period: 4}
]
```

<a id="literal-l025"></a>

### L025 · collection<R.ResponseResult>

```text
collection<R.ResponseResult>[
  R.ResponseResult{taskId: "A", order: 0, wcet: 1, deadline: 4, period: 4, priority: 4, responseTime: 1, iterations: 1, status: "schedulable", analysisComplete: true}
]
```

<a id="literal-l026"></a>

### L026 · collection<T.PeriodicTask>

```text
collection<T.PeriodicTask>[
  T.PeriodicTask{taskId: "A", offset: 0, wcet: 1, deadline: 4, period: 4},
  T.PeriodicTask{taskId: "B", offset: 0, wcet: 3, deadline: 6, period: 6}
]
```

<a id="literal-l027"></a>

### L027 · collection<R.ResponseResult>

```text
collection<R.ResponseResult>[
  R.ResponseResult{taskId: "A", order: 0, wcet: 1, deadline: 4, period: 4, priority: 4, responseTime: 1, iterations: 1, status: "schedulable", analysisComplete: true},
  R.ResponseResult{taskId: "B", order: 1, wcet: 3, deadline: 6, period: 6, priority: 6, responseTime: 4, iterations: 2, status: "schedulable", analysisComplete: true}
]
```

<a id="literal-l028"></a>

### L028 · collection<T.PeriodicTask>

```text
collection<T.PeriodicTask>[
  T.PeriodicTask{taskId: "A", offset: 0, wcet: 2, deadline: 4, period: 4},
  T.PeriodicTask{taskId: "B", offset: 0, wcet: 3, deadline: 6, period: 6}
]
```

<a id="literal-l029"></a>

### L029 · collection<R.ResponseResult>

```text
collection<R.ResponseResult>[
  R.ResponseResult{taskId: "A", order: 0, wcet: 2, deadline: 4, period: 4, priority: 4, responseTime: 2, iterations: 1, status: "schedulable", analysisComplete: true},
  R.ResponseResult{taskId: "B", order: 1, wcet: 3, deadline: 6, period: 6, priority: 6, responseTime: 7, iterations: 2, status: "unschedulable", analysisComplete: true}
]
```

<a id="literal-l030"></a>

### L030 · collection<T.PeriodicTask>

```text
collection<T.PeriodicTask>[
  T.PeriodicTask{taskId: "A", offset: 0, wcet: 3, deadline: 6, period: 10},
  T.PeriodicTask{taskId: "B", offset: 0, wcet: 2, deadline: 4, period: 20}
]
```

<a id="literal-l031"></a>

### L031 · collection<R.ResponseResult>

```text
collection<R.ResponseResult>[
  R.ResponseResult{taskId: "A", order: 0, wcet: 3, deadline: 6, period: 10, priority: 10, responseTime: 3, iterations: 1, status: "schedulable", analysisComplete: true},
  R.ResponseResult{taskId: "B", order: 1, wcet: 2, deadline: 4, period: 20, priority: 20, responseTime: 5, iterations: 1, status: "unschedulable", analysisComplete: true}
]
```

<a id="literal-l032"></a>

### L032 · collection<R.ResponseResult>

```text
collection<R.ResponseResult>[
  R.ResponseResult{taskId: "A", order: 0, wcet: 3, deadline: 6, period: 10, priority: 6, responseTime: 5, iterations: 2, status: "schedulable", analysisComplete: true},
  R.ResponseResult{taskId: "B", order: 1, wcet: 2, deadline: 4, period: 20, priority: 4, responseTime: 2, iterations: 1, status: "schedulable", analysisComplete: true}
]
```

<a id="literal-l033"></a>

### L033 · collection<T.PeriodicTask>

```text
collection<T.PeriodicTask>[
  T.PeriodicTask{taskId: "A", offset: 0, wcet: 1, deadline: 4, period: 4},
  T.PeriodicTask{taskId: "B", offset: 0, wcet: 1, deadline: 6, period: 6},
  T.PeriodicTask{taskId: "C", offset: 0, wcet: 1, deadline: 12, period: 12}
]
```

<a id="literal-l034"></a>

### L034 · collection<R.ResponseResult>

```text
collection<R.ResponseResult>[
  R.ResponseResult{taskId: "A", order: 0, wcet: 1, deadline: 4, period: 4, priority: 4, responseTime: 1, iterations: 1, status: "schedulable", analysisComplete: true},
  R.ResponseResult{taskId: "B", order: 1, wcet: 1, deadline: 6, period: 6, priority: 6, responseTime: 2, iterations: 2, status: "schedulable", analysisComplete: true},
  R.ResponseResult{taskId: "C", order: 2, wcet: 1, deadline: 12, period: 12, priority: 12, responseTime: 3, iterations: 2, status: "schedulable", analysisComplete: true}
]
```

<a id="literal-l035"></a>

### L035 · collection<T.PeriodicTask>

```text
collection<T.PeriodicTask>[
  T.PeriodicTask{taskId: "H", offset: 0, wcet: 19, deadline: 20, period: 20},
  T.PeriodicTask{taskId: "L", offset: 0, wcet: 20, deadline: 1000, period: 1000}
]
```

<a id="literal-l036"></a>

### L036 · collection<R.ResponseResult>

```text
collection<R.ResponseResult>[
  R.ResponseResult{taskId: "H", order: 0, wcet: 19, deadline: 20, period: 20, priority: 20, responseTime: 19, iterations: 1, status: "schedulable", analysisComplete: true},
  R.ResponseResult{taskId: "L", order: 1, wcet: 20, deadline: 1000, period: 1000, priority: 1000, responseTime: 324, iterations: 16, status: "inconclusive", analysisComplete: false}
]
```

<a id="literal-l037"></a>

### L037 · collection<T.PeriodicTask>

```text
collection<T.PeriodicTask>[
  T.PeriodicTask{taskId: "A", offset: 0, wcet: 1, deadline: 32, period: 32},
  T.PeriodicTask{taskId: "B", offset: 0, wcet: 1, deadline: 32, period: 32},
  T.PeriodicTask{taskId: "C", offset: 0, wcet: 1, deadline: 32, period: 32},
  T.PeriodicTask{taskId: "D", offset: 0, wcet: 1, deadline: 32, period: 32},
  T.PeriodicTask{taskId: "E", offset: 0, wcet: 1, deadline: 32, period: 32},
  T.PeriodicTask{taskId: "F", offset: 0, wcet: 1, deadline: 32, period: 32},
  T.PeriodicTask{taskId: "G", offset: 0, wcet: 1, deadline: 32, period: 32},
  T.PeriodicTask{taskId: "H", offset: 0, wcet: 1, deadline: 32, period: 32}
]
```

<a id="literal-l038"></a>

### L038 · collection<R.ResponseResult>

```text
collection<R.ResponseResult>[
  R.ResponseResult{taskId: "A", order: 0, wcet: 1, deadline: 32, period: 32, priority: 32, responseTime: 1, iterations: 1, status: "schedulable", analysisComplete: true},
  R.ResponseResult{taskId: "B", order: 1, wcet: 1, deadline: 32, period: 32, priority: 32, responseTime: 2, iterations: 2, status: "schedulable", analysisComplete: true},
  R.ResponseResult{taskId: "C", order: 2, wcet: 1, deadline: 32, period: 32, priority: 32, responseTime: 3, iterations: 2, status: "schedulable", analysisComplete: true},
  R.ResponseResult{taskId: "D", order: 3, wcet: 1, deadline: 32, period: 32, priority: 32, responseTime: 4, iterations: 2, status: "schedulable", analysisComplete: true},
  R.ResponseResult{taskId: "E", order: 4, wcet: 1, deadline: 32, period: 32, priority: 32, responseTime: 5, iterations: 2, status: "schedulable", analysisComplete: true},
  R.ResponseResult{taskId: "F", order: 5, wcet: 1, deadline: 32, period: 32, priority: 32, responseTime: 6, iterations: 2, status: "schedulable", analysisComplete: true},
  R.ResponseResult{taskId: "G", order: 6, wcet: 1, deadline: 32, period: 32, priority: 32, responseTime: 7, iterations: 2, status: "schedulable", analysisComplete: true},
  R.ResponseResult{taskId: "H", order: 7, wcet: 1, deadline: 32, period: 32, priority: 32, responseTime: 8, iterations: 2, status: "schedulable", analysisComplete: true}
]
```

<a id="literal-l039"></a>

### L039 · collection<T.PeriodicTask>

```text
collection<T.PeriodicTask>[
  T.PeriodicTask{taskId: "A", offset: 0, wcet: 1, deadline: 32, period: 32},
  T.PeriodicTask{taskId: "B", offset: 0, wcet: 1, deadline: 32, period: 32},
  T.PeriodicTask{taskId: "C", offset: 0, wcet: 1, deadline: 32, period: 32},
  T.PeriodicTask{taskId: "D", offset: 0, wcet: 1, deadline: 32, period: 32},
  T.PeriodicTask{taskId: "E", offset: 0, wcet: 1, deadline: 32, period: 32},
  T.PeriodicTask{taskId: "F", offset: 0, wcet: 1, deadline: 32, period: 32},
  T.PeriodicTask{taskId: "G", offset: 0, wcet: 1, deadline: 32, period: 32},
  T.PeriodicTask{taskId: "H", offset: 0, wcet: 1, deadline: 32, period: 32},
  T.PeriodicTask{taskId: "I", offset: 0, wcet: 1, deadline: 32, period: 32},
  T.PeriodicTask{taskId: "J", offset: 0, wcet: 1, deadline: 32, period: 32},
  T.PeriodicTask{taskId: "K", offset: 0, wcet: 1, deadline: 32, period: 32},
  T.PeriodicTask{taskId: "L", offset: 0, wcet: 1, deadline: 32, period: 32},
  T.PeriodicTask{taskId: "M", offset: 0, wcet: 1, deadline: 32, period: 32},
  T.PeriodicTask{taskId: "N", offset: 0, wcet: 1, deadline: 32, period: 32},
  T.PeriodicTask{taskId: "O", offset: 0, wcet: 1, deadline: 32, period: 32},
  T.PeriodicTask{taskId: "P", offset: 0, wcet: 1, deadline: 32, period: 32}
]
```

<a id="literal-l040"></a>

### L040 · collection<R.ResponseResult>

```text
collection<R.ResponseResult>[
  R.ResponseResult{taskId: "A", order: 0, wcet: 1, deadline: 32, period: 32, priority: 32, responseTime: 1, iterations: 1, status: "schedulable", analysisComplete: true},
  R.ResponseResult{taskId: "B", order: 1, wcet: 1, deadline: 32, period: 32, priority: 32, responseTime: 2, iterations: 2, status: "schedulable", analysisComplete: true},
  R.ResponseResult{taskId: "C", order: 2, wcet: 1, deadline: 32, period: 32, priority: 32, responseTime: 3, iterations: 2, status: "schedulable", analysisComplete: true},
  R.ResponseResult{taskId: "D", order: 3, wcet: 1, deadline: 32, period: 32, priority: 32, responseTime: 4, iterations: 2, status: "schedulable", analysisComplete: true},
  R.ResponseResult{taskId: "E", order: 4, wcet: 1, deadline: 32, period: 32, priority: 32, responseTime: 5, iterations: 2, status: "schedulable", analysisComplete: true},
  R.ResponseResult{taskId: "F", order: 5, wcet: 1, deadline: 32, period: 32, priority: 32, responseTime: 6, iterations: 2, status: "schedulable", analysisComplete: true},
  R.ResponseResult{taskId: "G", order: 6, wcet: 1, deadline: 32, period: 32, priority: 32, responseTime: 7, iterations: 2, status: "schedulable", analysisComplete: true},
  R.ResponseResult{taskId: "H", order: 7, wcet: 1, deadline: 32, period: 32, priority: 32, responseTime: 8, iterations: 2, status: "schedulable", analysisComplete: true},
  R.ResponseResult{taskId: "I", order: 8, wcet: 1, deadline: 32, period: 32, priority: 32, responseTime: 9, iterations: 2, status: "schedulable", analysisComplete: true},
  R.ResponseResult{taskId: "J", order: 9, wcet: 1, deadline: 32, period: 32, priority: 32, responseTime: 10, iterations: 2, status: "schedulable", analysisComplete: true},
  R.ResponseResult{taskId: "K", order: 10, wcet: 1, deadline: 32, period: 32, priority: 32, responseTime: 11, iterations: 2, status: "schedulable", analysisComplete: true},
  R.ResponseResult{taskId: "L", order: 11, wcet: 1, deadline: 32, period: 32, priority: 32, responseTime: 12, iterations: 2, status: "schedulable", analysisComplete: true},
  R.ResponseResult{taskId: "M", order: 12, wcet: 1, deadline: 32, period: 32, priority: 32, responseTime: 13, iterations: 2, status: "schedulable", analysisComplete: true},
  R.ResponseResult{taskId: "N", order: 13, wcet: 1, deadline: 32, period: 32, priority: 32, responseTime: 14, iterations: 2, status: "schedulable", analysisComplete: true},
  R.ResponseResult{taskId: "O", order: 14, wcet: 1, deadline: 32, period: 32, priority: 32, responseTime: 15, iterations: 2, status: "schedulable", analysisComplete: true},
  R.ResponseResult{taskId: "P", order: 15, wcet: 1, deadline: 32, period: 32, priority: 32, responseTime: 16, iterations: 2, status: "schedulable", analysisComplete: true}
]
```

<a id="literal-l041"></a>

### L041 · collection<T.PeriodicTask>

```text
collection<T.PeriodicTask>[
  T.PeriodicTask{taskId: "A", offset: 0, wcet: 1, deadline: 4, period: 4},
  T.PeriodicTask{taskId: "A", offset: 0, wcet: 1, deadline: 4, period: 4}
]
```

<a id="literal-l042"></a>

### L042 · collection<T.PeriodicTask>

```text
collection<T.PeriodicTask>[
  T.PeriodicTask{taskId: "bad", offset: 0, wcet: 1, deadline: 1, period: 0}
]
```

<a id="literal-l043"></a>

### L043 · A.GcdPair

```text
A.GcdPair{a: 0, b: 0}
```

<a id="literal-l044"></a>

### L044 · P.Core

```text
P.Core{coreId: 1, loadUnits: 9}
```

<a id="literal-l045"></a>

### L045 · P.Analysis

```text
P.Analysis{coreId: 1, status: "schedulable", complete: true, taskOrder: 0, responseTime: 0, iterations: 0, reason: "response_time_synchronous"}
```

<a id="literal-l046"></a>

### L046 · P.Interval

```text
P.Interval{supported: true, complete: true, requiresSimulation: false, coreId: 1, start: 0, end: 0, origin: 0, method: "response_time_synchronous", reason: "response_time_synchronous"}
```

<a id="literal-l047"></a>

### L047 · P.Core

```text
P.Core{coreId: 1, loadUnits: 247}
```

<a id="literal-l048"></a>

### L048 · collection<P.Task>

```text
collection<P.Task>[
  P.Task{taskId: "T1", order: 1, offset: 10, wcet: 1, deadline: 19, period: 34, rank: 3, coreId: 1},
  P.Task{taskId: "T2", order: 2, offset: 16, wcet: 4, deadline: 5, period: 9, rank: 1, coreId: 1},
  P.Task{taskId: "T3", order: 3, offset: 3, wcet: 1, deadline: 3, period: 3, rank: 2, coreId: 1}
]
```

<a id="literal-l049"></a>

### L049 · P.Analysis

```text
P.Analysis{coreId: 1, status: "inconclusive", complete: false, taskOrder: 0, responseTime: 0, iterations: 0, reason: "simulation_required"}
```

<a id="literal-l050"></a>

### L050 · P.Interval

```text
P.Interval{supported: true, complete: true, requiresSimulation: true, coreId: 1, start: 0, end: 350, origin: 0, method: "ftp_asynchronous_periodic", reason: "simulation_required"}
```

<a id="literal-l051"></a>

### L051 · P.Core

```text
P.Core{coreId: 1, loadUnits: 20}
```

<a id="literal-l052"></a>

### L052 · P.Request

```text
P.Request{algorithm: "RM", coreCount: 2, heuristic: "WF", sortOrder: "DU"}
```

<a id="literal-l053"></a>

### L053 · collection<P.Task>

```text
collection<P.Task>[
  P.Task{taskId: "T1", order: 1, offset: 0, wcet: 2, deadline: 2, period: 4, rank: 1, coreId: 1},
  P.Task{taskId: "T2", order: 2, offset: 1, wcet: 2, deadline: 3, period: 4, rank: 2, coreId: 1},
  P.Task{taskId: "T3", order: 3, offset: 0, wcet: 1, deadline: 5, period: 5, rank: 3, coreId: 2}
]
```

<a id="literal-l054"></a>

### L054 · P.Interval

```text
P.Interval{supported: true, complete: true, requiresSimulation: true, coreId: 1, start: 0, end: 5, origin: 0, method: "ftp_asynchronous_periodic", reason: "simulation_required"}
```

<a id="literal-l055"></a>

### L055 · A.PreparationSummary

```text
A.PreparationSummary{anyNegative: false, anyUnsupported: false, allProofs: true, allIntervals: true, requiresSimulation: false, count: 0, valid: true}
```

<a id="literal-l056"></a>

### L056 · collection<P.Analysis>

```text
collection<P.Analysis>[
  P.Analysis{coreId: 1, status: "schedulable", complete: true, taskOrder: 0, responseTime: 0, iterations: 0, reason: "response_time_synchronous"}
]
```

<a id="literal-l057"></a>

### L057 · collection<P.Interval>

```text
collection<P.Interval>[
  P.Interval{supported: true, complete: true, requiresSimulation: false, coreId: 1, start: 0, end: 0, origin: 0, method: "response_time_synchronous", reason: "response_time_synchronous"}
]
```

<a id="literal-l058"></a>

### L058 · P.PreparationResult

```text
P.PreparationResult{status: "schedulable", exitCode: 0, complete: true, simulationRequired: false, reason: "schedulable"}
```

<a id="literal-l059"></a>

### L059 · collection<P.Analysis>

```text
collection<P.Analysis>[
  P.Analysis{coreId: 1, status: "inconclusive", complete: false, taskOrder: 0, responseTime: 0, iterations: 0, reason: "simulation_required"}
]
```

<a id="literal-l060"></a>

### L060 · collection<P.Interval>

```text
collection<P.Interval>[
  P.Interval{supported: true, complete: true, requiresSimulation: true, coreId: 1, start: 0, end: 350, origin: 0, method: "ftp_asynchronous_periodic", reason: "simulation_required"}
]
```

<a id="literal-l061"></a>

### L061 · P.PreparationResult

```text
P.PreparationResult{status: "ready_to_simulate", exitCode: -1, complete: false, simulationRequired: true, reason: "ready_to_simulate"}
```

<a id="literal-l062"></a>

### L062 · P.Job

```text
P.Job{taskId: "", taskOrder: 0, jobNumber: 0, coreId: 0, releaseTime: 0, absoluteDeadline: 0, remainingTime: 0, period: 0, relativeDeadline: 0}
```

<a id="literal-l063"></a>

### L063 · collection<P.Core>

```text
collection<P.Core>[
  P.Core{coreId: 1, loadUnits: 0}
]
```

<a id="literal-l064"></a>

### L064 · collection<P.Interval>

```text
collection<P.Interval>[
  P.Interval{supported: true, complete: true, requiresSimulation: true, coreId: 1, start: 0, end: 12, origin: 0, method: "bounded_demonstration", reason: "bounded_demonstration"}
]
```

<a id="literal-l065"></a>

### L065 · P.RunStatus

```text
P.RunStatus{initialized: false, stopped: false, deadlineMiss: false, status: "not_initialized", exitCode: -1, simulationUsed: false, firstMissTime: 0, missCoreId: 0, missTaskId: "", missJobNumber: 0, message: "initialize before ticking"}
```

<a id="literal-l066"></a>

### L066 · collection<P.Task>

```text
collection<P.Task>[
  P.Task{taskId: "T1", order: 1, offset: 0, wcet: 1, deadline: 4, period: 4, rank: 0, coreId: 1},
  P.Task{taskId: "T2", order: 2, offset: 0, wcet: 3, deadline: 6, period: 6, rank: 0, coreId: 1}
]
```

<a id="literal-l067"></a>

### L067 · collection<P.Job>

```text
collection<P.Job>[
  P.Job{taskId: "T1", taskOrder: 1, jobNumber: 1, coreId: 1, releaseTime: 0, absoluteDeadline: 4, remainingTime: 1, period: 4, relativeDeadline: 4},
  P.Job{taskId: "T2", taskOrder: 2, jobNumber: 1, coreId: 1, releaseTime: 0, absoluteDeadline: 6, remainingTime: 3, period: 6, relativeDeadline: 6}
]
```

<a id="literal-l068"></a>

### L068 · P.RunStatus

```text
P.RunStatus{initialized: true, stopped: false, deadlineMiss: false, status: "initialized", exitCode: -1, simulationUsed: false, firstMissTime: 0, missCoreId: 0, missTaskId: "", missJobNumber: 0, message: "initialized with time-zero releases"}
```

<a id="literal-l069"></a>

### L069 · P.Request

```text
P.Request{algorithm: "EDF", coreCount: 1, heuristic: "FF", sortOrder: "DU"}
```

<a id="literal-l070"></a>

### L070 · collection<P.Task>

```text
collection<P.Task>[
  P.Task{taskId: "zero", order: 1, offset: 0, wcet: 0, deadline: 1, period: 1, rank: 0, coreId: 1},
  P.Task{taskId: "T1", order: 2, offset: 2, wcet: 1, deadline: 4, period: 4, rank: 0, coreId: 1}
]
```

<a id="literal-l071"></a>

### L071 · P.RunStatus

```text
P.RunStatus{initialized: true, stopped: false, deadlineMiss: false, status: "running", exitCode: -1, simulationUsed: true, firstMissTime: 0, missCoreId: 0, missTaskId: "", missJobNumber: 0, message: "tick committed"}
```

<a id="literal-l072"></a>

### L072 · collection<P.Job>

```text
collection<P.Job>[
  P.Job{taskId: "T1", taskOrder: 1, jobNumber: 1, coreId: 1, releaseTime: 0, absoluteDeadline: 1, remainingTime: 1, period: 3, relativeDeadline: 1}
]
```

<a id="literal-l073"></a>

### L073 · P.Request

```text
P.Request{algorithm: "DM", coreCount: 1, heuristic: "FF", sortOrder: "DU"}
```

<a id="literal-l074"></a>

### L074 · collection<P.Task>

```text
collection<P.Task>[
  P.Task{taskId: "T1", order: 1, offset: 0, wcet: 1, deadline: 1, period: 3, rank: 0, coreId: 1}
]
```

<a id="literal-l075"></a>

### L075 · collection<P.Job>

```text
collection<P.Job>[
  P.Job{taskId: "T1", taskOrder: 1, jobNumber: 1, coreId: 1, releaseTime: 0, absoluteDeadline: 1, remainingTime: 2, period: 3, relativeDeadline: 1}
]
```

<a id="literal-l076"></a>

### L076 · collection<P.Task>

```text
collection<P.Task>[
  P.Task{taskId: "T1", order: 1, offset: 0, wcet: 2, deadline: 1, period: 3, rank: 0, coreId: 1}
]
```

<a id="literal-l077"></a>

### L077 · P.RunStatus

```text
P.RunStatus{initialized: true, stopped: true, deadlineMiss: true, status: "unschedulable_simulated", exitCode: 4, simulationUsed: true, firstMissTime: 1, missCoreId: 1, missTaskId: "T1", missJobNumber: 1, message: "unfinished job at absolute deadline"}
```

<a id="literal-l078"></a>

### L078 · P.PreparationResult

```text
P.PreparationResult{status: "not_prepared", exitCode: -1, complete: false, simulationRequired: false, reason: "run validation and preparation"}
```

## Source and audit trail

This appendix was extracted from the ordinary portable model definitions on 23 November 2026. It includes the per-core hyperperiod correction: exact global utilization units remain global while periodic feasibility endpoints use only the core’s assigned periods. No scheduler-specific opcode is required by these graphs.

- [Preparation construction](../internal/model/scheduling_project_preparation.go), [partitioning](../internal/model/scheduling_project_preparation_partition.go), [per-core analysis and intervals](../internal/model/scheduling_project_preparation_analysis.go), [finalization](../internal/model/scheduling_project_preparation_finalize.go).
- [Execution construction](../internal/model/scheduling_project_execution.go), [execution leaves](../internal/model/scheduling_project_execution_leaves.go), [admission](../internal/model/scheduling_project_validation.go), [protocol](../internal/model/scheduling_project_protocol.go), [State owner](../internal/model/scheduling_project_states.go).
- [Native preparation cases](../internal/model/scheduling_project_preparation_examples.go), [native execution cases](../internal/model/scheduling_project_definition_tests.go).
- [Executable experiment construction](../internal/experiment/scheduling_example.go).
- [Supplied files, independent references and full manual](SCHEDULING_PROJECT_ENGINEERING_WALKTHROUGH.md).

