import { inject, onBeforeUnmount, watch, type InjectionKey, type Ref } from 'vue';
import { useWorkspaceDraft, type WorkspaceDraft } from './useWorkspaceDraft';
export interface EmbeddedAspectDraft { seed:Record<string,any>; parent:WorkspaceDraft; update:(snapshot:Record<string,any>)=>void }
export const embeddedAspectDraft:InjectionKey<EmbeddedAspectDraft>=Symbol('component-owned-aspect');
export function useAspectDraft(key:string,fields:Record<string,Ref<any>>):WorkspaceDraft {
  const host=inject(embeddedAspectDraft,null);
  if(!host)return useWorkspaceDraft(key,fields);
  let restoring=true,disposed=false;
  const capture=()=>JSON.parse(JSON.stringify(Object.fromEntries(Object.entries(fields).map(([name,field])=>[name,field.value]))));
  const ready=Promise.resolve().then(()=>{if(disposed)return;for(const [name,field]of Object.entries(fields))if(Object.hasOwn(host.seed,name))field.value=JSON.parse(JSON.stringify(host.seed[name]));restoring=false;host.update(capture());});
  watch(Object.values(fields),()=>{if(!restoring&&!disposed)host.update(capture());},{deep:true,flush:'sync'});
  onBeforeUnmount(()=>{if(!restoring)host.update(capture());disposed=true;});
  // The enclosing component document is the sole IndexedDB writer and recovery
  // checkpoint. Embedded facets never touch the standalone workspace drafts.
  return {...host.parent,ready,flush:async()=>{await ready;if(!disposed)host.update(capture());await host.parent.flush();},unsaved:host.parent.unsaved};
}
