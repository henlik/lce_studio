import type {ComponentDefinitionDraft,ComponentFacet} from './componentDesignTypes';

export interface ComponentWorkspaceView {
 id:ComponentFacet;
 label:string;
 title:string;
 description:string;
 help?:string;
}

export const componentWorkspaceViews:readonly ComponentWorkspaceView[]=[
 {id:'flow',label:'Process flow',title:'Process flow',description:'Design the sequence of responsibilities, decisions, waits and handoffs.',help:'This is the process plan. Open an owned responsibility to define how it is implemented.'},
 {id:'interface',label:'Inputs & calculations',title:'Inputs, outputs and calculations',description:'Define the component’s input and output values and the calculations it performs.',help:'Connections in the calculation canvas carry values between operations.'},
 {id:'data',label:'Data',title:'Owned data',description:'Define records, relationships and example data owned by this component.'},
 {id:'state',label:'State',title:'Owned state and commands',description:'Define what the component remembers and how commands change it.'},
 {id:'messages',label:'Messages',title:'Messages and delivery',description:'Define messages, delivery routes and the commands that receive them.'},
 {id:'workflow',label:'Workflow implementation',title:'Executable workflow implementation',description:'Connect tasks to the decisions and state commands they use, then test responses and interruptions.',help:'Process flow and this executable implementation are currently edited separately.'},
 {id:'children',label:'Components & wiring',title:'Owned components and typed connections',description:'Declare the component’s owned parts and connect their typed input and output values.'},
 {id:'tests',label:'Tests & evaluation',title:'Independent tests and evaluation',description:'Supply independent expected results and inspect evaluation evidence for this component.',help:'State, messages and workflow facets also retain their own experiments.'},
];

function knownView(id:unknown):ComponentWorkspaceView|undefined {
 return componentWorkspaceViews.find(view=>view.id===id);
}

export function componentWorkspaceView(id:unknown):ComponentWorkspaceView {
 return knownView(id)||componentWorkspaceViews[0]!;
}

// Version 2 gives each canvas one explicit view. Earlier drafts used the same
// process canvas in multiple facets, so recover its most likely intended view
// without changing definitions, facet buffers or executable workflow drafts.
export function normalizeComponentWorkspaceView(
 facet:unknown,
 legacyFlowView:unknown,
 definition:ComponentDefinitionDraft|undefined,
 version:unknown,
):ComponentFacet {
 const selected=knownView(facet);
 if(!selected)return 'flow';
 if(version===2)return selected.id;
 if(selected.id==='children'&&legacyFlowView==='flow')return 'flow';
 if(selected.id==='interface'&&(definition?.flow||!definition?.aspects.some(aspect=>aspect.kind==='component')))return 'flow';
 return selected.id;
}
