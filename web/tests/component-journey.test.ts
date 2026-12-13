import test from 'node:test';
import assert from 'node:assert/strict';
import {readFileSync} from 'node:fs';
import {blankAspect,parseComponentDocument,type ComponentDefinitionDraft,type ComponentDesignDocument,type ComponentDesignPreparation,type ComponentFacet} from '../src/componentDesignTypes.ts';
import {normalizeComponentWorkspaceView} from '../src/componentWorkspaceViews.ts';
import {availableComponentExperiments,componentCapabilities,componentJourney,componentJourneyStages,componentResponsibilityStatus,componentTasks,defaultImplementationFacet,groupComponentIssues,nextComponentAction,taskForFacet} from '../src/componentJourney.ts';

const fixture=()=>parseComponentDocument(readFileSync(new URL('../../internal/componentdesign/testdata/reused-hierarchy.json',import.meta.url),'utf8'));
const reception=()=>parseComponentDocument(readFileSync(new URL('../../examples/component-designs/hospital-reception.json',import.meta.url),'utf8'));
const leaf=(document:ComponentDesignDocument)=>document.definitions.find(definition=>definition.id==='test.leaf')!;
const planned=(definition:ComponentDefinitionDraft)=>{definition.flow={entry:'start',nodes:[{id:'start',kind:'start',label:'Start'},{id:'work',kind:'component',label:'Work',childId:definition.children[0]?.id},{id:'end',kind:'end',label:'Accepted'}],edges:[{id:'begin',source:'start',target:'work'},{id:'done',source:'work',target:'end'}]};};
function preparation(document:ComponentDesignDocument,ready=true,issues:ComponentDesignPreparation['check']['issues']=[]):ComponentDesignPreparation {
 return {check:{draftValid:true,readyToPublish:ready,readyToRun:ready,valid:true,ready,issues,instances:[{path:[document.root],definitionId:document.root,placeholder:false}],documentHash:'actual-check-result'}};
}

test('task navigation maps existing views safely and preserves legacy migration intent',()=>{
 assert.deepEqual(componentTasks.map(task=>task.id),['design','implement','verify']);
 const expected:Record<ComponentFacet,string>={flow:'design',children:'design',interface:'implement',data:'implement',state:'implement',messages:'implement',workflow:'implement',tests:'verify'};
 for(const [facet,task] of Object.entries(expected))assert.equal(taskForFacet(facet),task);
 for(const invalid of [undefined,null,42,{},[],['interface'],'compose','missing',Symbol('view')])assert.equal(taskForFacet(invalid),'design');
 const document=fixture(),parent=document.definitions[0]!,pure=leaf(document);
 assert.equal(taskForFacet(normalizeComponentWorkspaceView('children','flow',parent,undefined)),'design');
 assert.equal(taskForFacet(normalizeComponentWorkspaceView('interface','flow',pure,undefined)),'implement');
 assert.equal(taskForFacet(normalizeComponentWorkspaceView('workflow','flow',parent,undefined)),'implement','a retained executable workflow draft stays an implementation task');
 assert.equal(taskForFacet(normalizeComponentWorkspaceView('tests','flow',parent,2)),'verify');
});

test('implementation preference follows authored facet kinds without requiring every facet or a process plan',()=>{
 const owner=leaf(fixture());
 assert.equal(defaultImplementationFacet(undefined),'interface');
 const cases:[('component'|'data'|'state'|'messages'|'workflow')[],ComponentFacet][]=[
  [[], 'interface'],[['data'],'data'],[['messages','data'],'messages'],[['workflow','messages','data'],'workflow'],[['state','workflow','messages','data'],'state'],[['component','state','workflow'],'interface'],
 ];
 for(const [kinds,expected]of cases){const definition=structuredClone(owner);definition.aspects=kinds.map(kind=>blankAspect(definition,kind));assert.equal(defaultImplementationFacet(definition),expected);}
 assert.deepEqual(componentJourneyStages.map(stage=>stage.id),['define','design','implement','connect','verify']);
 assert.ok(componentJourneyStages.every(stage=>stage.description.length>20));
 assert.match(componentJourneyStages.find(stage=>stage.id==='implement')!.description,/only where.*needs/);
});

test('linking an empty or scaffolded definition does not claim authored, implemented or tested behavior',()=>{
 const document=fixture(),child=document.definitions[1]!.children[0]!,definition=leaf(document);
 delete child.definitionId;
 assert.equal(componentResponsibilityStatus(document,child).status,'placeholder');
 child.definitionId=definition.id;definition.aspects=[];definition.tests=[];
 let status=componentResponsibilityStatus(document,child);
 assert.equal(status.status,'declared');assert.equal(status.label,'Declared definition');assert.doesNotMatch(status.label,/implemented|tested|ready/i);
 definition.aspects=[blankAspect(definition,'component')];
 assert.equal(componentResponsibilityStatus(document,child).status,'declared','an untouched empty facet is still a declaration');
 definition.aspects[0]!.body.package.behavior.bindings.result={literal:{type:'integer',integer:1}};
 status=componentResponsibilityStatus(document,child);assert.equal(status.status,'authored');assert.equal(status.label,'Authored draft');assert.doesNotMatch(status.label,/checked|tested|ready/i);
 assert.equal(componentResponsibilityStatus(document,{...child,definitionId:'not.present'}).status,'placeholder');
});

test('capabilities separate unsupported process execution from incomplete or ready pure hierarchy checks',()=>{
 const document=fixture(),unchecked=componentCapabilities(document,document.root);
 assert.equal(unchecked.execution,'unchecked');assert.equal(unchecked.canRunHierarchy,false);
 assert.equal(componentCapabilities(document,document.root,preparation(document)).execution,'ready');
 const blocked=preparation(document,false,[{path:'definitions[0].ports[0].binding',phase:'publish',message:'Supply a binding'}]);
 assert.equal(componentCapabilities(document,document.root,blocked).execution,'incomplete');
 planned(document.definitions[0]!);
 const process=componentCapabilities(document,document.root,blocked);
 assert.equal(process.execution,'unsupported');assert.equal(process.hasProcessPlan,true);assert.equal(process.canRunHierarchy,false);assert.match(process.unsupportedReasons.join(' '),/walkthrough/);
 assert.equal(componentCapabilities(document,document.root,preparation(document)).execution,'unsupported','link completeness or an obsolete ready flag cannot turn a process plan into executable hierarchy evidence');
 document.definitions[0]!.children[0]!.definitionId='unknown';
 assert.equal(componentCapabilities(document,document.root).unresolvedCount,1);
 delete document.definitions[0]!.flow;
 assert.equal(componentCapabilities(document,document.root).execution,'incomplete');
 assert.equal(componentCapabilities(document,document.root,preparation(document)).execution,'incomplete','a visible unresolved responsibility cannot become ready from a stale ready check');
});

test('capabilities ignore unrelated library plans and preparation records for another selected root',()=>{
 const document=fixture();planned(document.definitions[0]!);
 const otherRoot=preparation(document),selected={...document,root:'test.leaf'};
 assert.equal(componentCapabilities(selected,selected.root,otherRoot).execution,'unchecked');
 assert.equal(componentCapabilities(selected,selected.root,preparation(selected)).execution,'ready');
 assert.equal(componentCapabilities(selected,selected.root,preparation(selected)).hasProcessPlan,false);
 assert.deepEqual(componentJourney(selected,selected.root,otherRoot).issueGroups,[]);
});

test('independent experiment links deduplicate reused definitions and route to owned engine scenarios',()=>{
 const document=fixture(),experiments=availableComponentExperiments(document,document.root);
 assert.equal(experiments.length,1,'two reusable parent occurrences share one authored calculation testbench');
 assert.equal(experiments[0]!.definitionId,'test.leaf');assert.equal(experiments[0]!.facet,'interface');assert.equal(experiments[0]!.tab,'evaluate');assert.deepEqual(experiments[0]!.path,[document.root,'first','leafInstance']);
 const hospital=reception(),links=availableComponentExperiments(hospital,hospital.root);
 assert.ok(links.some(link=>link.definitionId==='health.reception.entry-routing'&&link.kind==='calculation'&&link.facet==='interface'));
 assert.ok(links.some(link=>link.definitionId==='health.reception.observation-history'&&link.kind==='state'&&link.tab==='scenario'));
 assert.ok(links.some(link=>link.definitionId===hospital.root&&link.kind==='data'&&link.tab==='fixture'));
 assert.ok(!links.some(link=>link.definitionId==='health.reception.routine-intake'),'an unimplemented plan must not be presented as a runnable experiment');
 assert.ok(links.every(link=>!('passed'in link)&&!('tested'in link)&&!('ready'in link)),'experiment availability carries no invented success evidence');
});

test('backend issues group by readable definition context and retain precise node, child, field and facet routes',()=>{
 const document=fixture(),root=document.definitions[0]!;planned(root);
 const issues:ComponentDesignPreparation['check']['issues']=[
  {path:'definitions[0].flow.nodes[1].label',phase:'publish',message:'Label the step'},
  {path:'definitions[0].flow.edges[1].label',phase:'publish',message:'Label the outcome'},
  {path:'definitions[0].children[0].definitionId',phase:'publish',message:'Resolve the child'},
  {path:'definitions[0].ports[0].binding',phase:'publish',message:'Bind the public value'},
  {path:'definitions[2].aspects[0].body.package.behavior.nodes[0]',phase:'publish',message:'Complete the operation'},
  {path:'definitions[2].tests[0].expected',phase:'publish',message:'Supply independent expectations'},
  {path:'definitions[99].flow.nodes[99]',phase:'draft',message:'Unknown context'},
 ];
 const before=structuredClone({document,issues}),groups=groupComponentIssues(document,issues);
 assert.deepEqual(groups.map(group=>group.label),[root.name,leaf(document).name,'Component document']);
 const [node,edge,child,port]=groups[0]!.issues;
 assert.match(node!.label,/Process step: Work/);assert.equal(node!.fieldLabel,'label');assert.equal(node!.target.nodeId,'work');assert.equal(node!.target.facet,'flow');
 assert.equal(edge!.target.edgeId,'done');assert.equal(child!.target.childId,'first');assert.equal(child!.target.facet,'children');assert.equal(port!.target.facet,'interface');
 assert.equal(groups[1]!.issues[0]!.target.facet,'interface');assert.equal(groups[1]!.issues[0]!.target.slot,'rule');assert.equal(groups[1]!.issues[1]!.target.facet,'tests');assert.equal(groups[2]!.issues[0]!.target.definitionId,undefined);
 assert.deepEqual({document,issues},before);
});

test('two owned state slots have distinct experiment labels and routing identities without changing single-slot labels',()=>{
 const document=reception(),definition=document.definitions.find(item=>item.id==='health.reception.observation-history')!,original=definition.aspects.find(aspect=>aspect.kind==='state')!;
 const before=availableComponentExperiments(document,definition.id).find(experiment=>experiment.kind==='state')!;
 assert.equal(before.label,'Observation history · State experiment');
 const second=structuredClone(original);second.slot='secondHistory';second.body.machine.machine.id='health.reception.second-history-owner';second.body.machine.machine.name='Second observation history';second.body.machine.digest='';definition.aspects.push(second);
 const source=structuredClone(document),experiments=availableComponentExperiments(document,definition.id).filter(experiment=>experiment.kind==='state');
 assert.equal(experiments.length,2);assert.deepEqual(experiments.map(experiment=>experiment.slot),[original.slot,'secondHistory']);assert.deepEqual(experiments.map(experiment=>experiment.label),['Observation history / '+original.slot+' · State experiment','Observation history / secondHistory · State experiment']);assert.equal(new Set(experiments.map(experiment=>experiment.id)).size,2);assert.ok(experiments.every(experiment=>experiment.definitionId===definition.id&&experiment.facet==='state'&&experiment.tab==='scenario'));assert.deepEqual(document,source);
 assert.equal(nextComponentAction(document,definition.id).target?.slot,original.slot,'a suggested experiment must identify the same exact slot named by its label');
});

test('suggested actions resolve top-down obligations and preserve direct bottom-up implementation',()=>{
 const hospital=reception(),next=nextComponentAction(hospital,hospital.root);
 assert.equal(next.id,'resolve');assert.equal(next.target?.definitionId,'health.reception.routine-intake');assert.equal(next.target?.childId,'Ticketing');assert.equal(next.target?.facet,'flow');assert.ok(next.target?.nodeId);
 const document=fixture(),definition=leaf(document);definition.aspects=[];definition.tests=[];
 const direct=nextComponentAction(document,definition.id);
 assert.equal(direct.id,'implement');assert.equal(direct.target?.facet,'interface');assert.match(direct.description,/do not need every facet/);
 const nested=nextComponentAction(document,document.root);
 assert.equal(nested.id,'implement');assert.equal(nested.target?.definitionId,definition.id);assert.deepEqual(nested.target?.path,[document.root,'first','leafInstance']);
 const pure=fixture(),ready=nextComponentAction(pure,pure.root,preparation(pure));
 assert.equal(ready.id,'tests');assert.equal(ready.target?.facet,'tests');
 const invalid=preparation(pure,false,[{path:'definitions[0].flow',phase:'draft',message:'Repair the malformed graph'}]);
 assert.equal(nextComponentAction(pure,pure.root,invalid).id,'review');
 assert.equal(nextComponentAction(pure,'unknown').id,'define');
});

test('unsupported state owners point to their state scenario and process plans to their actual owner',()=>{
 const document=reception(),owner='health.reception.observation-history';
 const action=nextComponentAction(document,owner);
 assert.equal(action.id,'experiment');assert.equal(action.target?.facet,'state');assert.equal(action.target?.definitionId,owner);
 const pure=fixture();planned(pure.definitions[1]!);
 const flowAction=nextComponentAction(pure,pure.root);
 assert.equal(flowAction.id,'walkthrough');assert.equal(flowAction.target?.definitionId,'test.middle');assert.deepEqual(flowAction.target?.path,[pure.root,'first']);
});

test('guidance is independent of layout and never rewrites drafts, pending buffers or supplied check results',()=>{
 const document=reception(),checked=preparation(document,false),before=structuredClone({document,checked});
 const baseline=componentJourney(document,document.root,checked);
 document.editor={selection:'another view',workspaces:{pending:{advancedJSON:'unapplied',advancedBaseline:'original'}}};
 for(const definition of document.definitions){definition.editor={flowPositions:{start:{x:100,y:200}}};for(const child of definition.children)child.editor={position:{x:300,y:400}};}
 const withLayout=structuredClone({document,checked}),changed=componentJourney(document,document.root,checked);
 assert.deepEqual(changed.capabilities,baseline.capabilities);assert.deepEqual(changed.nextAction,baseline.nextAction);assert.deepEqual(changed.experiments,baseline.experiments);assert.deepEqual(changed.issueGroups,baseline.issueGroups);assert.deepEqual({document,checked},withLayout);
 assert.equal(before.document.definitions[0]!.id,document.definitions[0]!.id);
});

test('cyclic or heavily reused draft libraries remain bounded without claiming validation success',()=>{
 const document=fixture();document.definitions[1]!.children[0]!.definitionId=document.root;
 const before=structuredClone(document),journey=componentJourney(document,document.root);
 assert.ok(journey.experiments.length<=document.definitions.length*32);assert.equal(journey.capabilities.canRunHierarchy,false);assert.deepEqual(document,before);
});
