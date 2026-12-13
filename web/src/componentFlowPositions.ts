import type {ComponentDefinitionDraft,ComponentDesignDocument,ComponentDesignFlow,ComponentFlowPositions} from './componentDesignTypes';

export function validFlowPositions(flow:ComponentDesignFlow|undefined,value:unknown):ComponentFlowPositions {
 if(!flow||!value||typeof value!=='object'||Array.isArray(value))return {};
 const entries=value as Record<string,unknown>;
 return Object.fromEntries(flow.nodes.slice(0,64).flatMap(node=>{
  const position=entries[node.id];if(!position||typeof position!=='object'||Array.isArray(position))return [];
  const {x,y}=position as {x:unknown;y:unknown};
  return typeof x==='number'&&typeof y==='number'&&Number.isFinite(x)&&Number.isFinite(y)&&Math.abs(x)<=100000&&Math.abs(y)<=100000?[[node.id,{x,y}]]:[];
 }));
}

export function readFlowPositions(definition:ComponentDefinitionDraft):ComponentFlowPositions {
 return validFlowPositions(definition.flow,definition.editor?.flowPositions);
}

// Strip only designated editor metadata, matching the backend's design hash.
// Fields named editor/stamp inside business records and expectations remain.
export function componentDesignSemantics(document:ComponentDesignDocument):ComponentDesignDocument {
 const {editor:_,...root}=document;
 return {...root,definitions:document.definitions.map(definition=>{
  const {editor:__,...value}=definition;
  return {...value,children:definition.children.map(child=>{const {editor:___,...body}=child;return body;}),aspects:definition.aspects.map(aspect=>{
   const {editor:____,...body}=aspect.body;
   if(aspect.kind==='component')delete body.stamp;
   return {...aspect,body};
  })};
 })};
}

function ordered(value:unknown):unknown {
 if(Array.isArray(value))return value.map(ordered);
 if(value&&typeof value==='object')return Object.fromEntries(Object.entries(value).sort(([a],[b])=>a<b?-1:a>b?1:0).map(([key,item])=>[key,ordered(item)]));
 return value;
}

export function componentDesignStamp(document:ComponentDesignDocument):string {
 return JSON.stringify(ordered(componentDesignSemantics(document)));
}

export function savedComponentDesignStamp(value:string):string {
 try{const document=JSON.parse(value);if(document?.schemaVersion===1&&Array.isArray(document.definitions))return componentDesignStamp(document);}catch{}
 return value;
}
