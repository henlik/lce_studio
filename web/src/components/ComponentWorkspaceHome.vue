<script setup lang="ts">
import { computed, ref, useId } from 'vue';
import { ArrowRight, Box, FileJson, Lock, LockOpen, Search, Trash2, Workflow } from 'lucide-vue-next';
interface WorkEntry {
  id: string; name: string; description: string; version: string; isRoot: boolean;
  taskLabel: string; modelCount: number; responsibilityCount: number; pendingCount: number;
  locked: boolean; usageCount: number; deleteReason?: string; lockReason?: string;
}
const props = defineProps<{ entries: WorkEntry[]; currentId?: string; readOnly?: boolean }>();
const emit = defineEmits<{ open: [id: string]; resume: []; start: [mode: 'design' | 'implement']; openDocument: []; toggleLock: [id: string]; delete: [id: string] }>();
const query = ref('');
const id = 'component-home-' + useId().replace(/[^A-Za-z0-9_-]/g, '');
const current = computed(() => props.entries.find(entry => entry.id === props.currentId));
const matching = computed(() => {
  const term = query.value.trim().toLocaleLowerCase();
  return term ? props.entries.filter(entry => [entry.name, entry.description, entry.id].some(value => value.toLocaleLowerCase().includes(term))) : props.entries;
});
</script>

<template>
  <section class="component-workspace-home" aria-label="Component workspace home">
    <header class="home-heading">
      <div><p class="home-eyebrow">Components in this workspace</p><h2>Your work</h2><p class="home-intro">Open a component to continue its design, implementation or experiments.</p><p v-if="current" class="home-last-opened">Continue with <strong>{{current.name}}</strong></p></div>
      <button v-if="current" type="button" class="continue-action" data-readonly-action :title="'Continue ' + current.name" @click="emit('resume')">Continue working <ArrowRight :size="16" aria-hidden="true" /></button>
    </header>
    <div class="home-start-actions" aria-label="Start component work">
      <button type="button" class="start-action plan-action" aria-label="Plan responsibilities" :aria-describedby="id + '-plan'" :disabled="readOnly" :title="readOnly ? 'An engineer account is required to create components.' : undefined" @click="emit('start', 'design')">
        <Workflow :size="22" aria-hidden="true" /><span><strong>Plan responsibilities</strong><span :id="id + '-plan'">Start with a process and refine its owned parts.</span></span><ArrowRight class="action-arrow" :size="16" aria-hidden="true" />
      </button>
      <button type="button" class="start-action build-action" aria-label="Build reusable part" :aria-describedby="id + '-build'" :disabled="readOnly" :title="readOnly ? 'An engineer account is required to create components.' : undefined" @click="emit('start', 'implement')">
        <Box :size="22" aria-hidden="true" /><span><strong>Build reusable part</strong><span :id="id + '-build'">Begin with the calculations, state or data it needs.</span></span><ArrowRight class="action-arrow" :size="16" aria-hidden="true" />
      </button>
      <button type="button" class="start-action open-action" aria-label="Open workspace JSON" :aria-describedby="id + '-open'" :disabled="readOnly" :title="readOnly ? 'An engineer account is required to replace this workspace.' : undefined" @click="emit('openDocument')">
        <FileJson :size="22" aria-hidden="true" /><span><strong>Open workspace JSON</strong><span :id="id + '-open'">Open a complete component document from a file.</span></span><ArrowRight class="action-arrow" :size="16" aria-hidden="true" />
      </button>
    </div>
    <section v-if="entries.length" class="home-work-list" aria-label="Workspace components">
      <div class="work-list-heading">
        <div><h3>Components</h3><span aria-live="polite">{{ query.trim() ? matching.length + ' of ' : '' }}{{ entries.length }} {{ entries.length === 1 ? 'component' : 'components' }}</span></div>
        <label class="component-search"><Search :size="16" aria-hidden="true" /><input v-model="query" type="search" aria-label="Search components" placeholder="Search name, purpose or ID" maxlength="200" /></label>
      </div>
      <div v-if="matching.length" class="work-cards">
        <article v-for="(entry, index) in matching" :key="entry.id" class="work-card" :class="{ 'current-card': entry.id === currentId }" :aria-label="entry.name">
         <button type="button" class="work-card-open" data-readonly-action :aria-label="'Open ' + entry.name" :aria-describedby="id + '-entry-' + index" @click="emit('open', entry.id)">
          <span class="card-heading"><strong>{{ entry.name }}</strong><ArrowRight :size="16" aria-hidden="true" /></span>
          <span :id="id + '-entry-' + index" class="card-details">
            <span class="card-purpose">{{ entry.description.trim() || 'No purpose described yet.' }}</span>
            <span class="card-badges"><span v-if="entry.isRoot" class="root-badge">Main design</span><span v-if="entry.locked" class="locked-badge"><Lock :size="11" aria-hidden="true" /> Locked</span><span v-else-if="entry.lockReason" class="protected-badge" :title="entry.lockReason"><Lock :size="11" aria-hidden="true" /> Protected</span><span class="card-version">v{{ entry.version }}</span></span>
            <span v-if="entry.taskLabel" class="card-last-view">Last view: {{ entry.taskLabel }}</span>
            <span class="card-counts">{{ entry.modelCount }} {{ entry.modelCount === 1 ? 'model' : 'models' }}<span aria-hidden="true"> · </span>{{ entry.responsibilityCount }} {{ entry.responsibilityCount === 1 ? 'part' : 'parts' }}</span>
            <span v-if="entry.usageCount > 0" class="card-usage">{{ entry.usageCount }} {{ entry.usageCount === 1 ? 'reference' : 'references' }} in this workspace</span>
            <span v-if="entry.pendingCount" class="pending-source"><span aria-hidden="true">●</span> {{ entry.pendingCount }} pending source {{ entry.pendingCount === 1 ? 'buffer' : 'buffers' }}</span>
          </span>
         </button>
         <div class="card-actions">
          <button type="button" class="lock-action" :aria-label="(entry.locked ? 'Unlock ' : 'Lock ') + entry.name" :disabled="readOnly || (!entry.locked && !!entry.lockReason)" :title="!entry.locked && entry.lockReason ? entry.lockReason : readOnly ? 'An engineer account is required to change component locks.' : undefined" @click="emit('toggleLock', entry.id)"><component :is="entry.locked ? LockOpen : Lock" :size="13" aria-hidden="true" /> {{ entry.locked ? 'Unlock' : 'Lock' }}</button>
          <button type="button" class="delete-action" :aria-label="'Delete ' + entry.name" :aria-describedby="entry.deleteReason || entry.locked ? id + '-delete-' + index : undefined" :disabled="readOnly || entry.locked || !!entry.deleteReason" :title="readOnly ? 'An engineer account is required to delete components.' : entry.deleteReason || (entry.locked ? 'Unlock this component before deleting it.' : undefined)" @click="emit('delete', entry.id)"><Trash2 :size="13" aria-hidden="true" /> Delete</button>
         </div>
         <p v-if="entry.deleteReason || entry.locked" :id="id + '-delete-' + index" class="delete-reason">{{ entry.deleteReason || 'Unlock this component before deleting it.' }}</p>
        </article>
      </div>
      <div v-else class="empty-work-list" role="status"><Search :size="25" aria-hidden="true" /><h3>No matching components</h3><p>Try another name, purpose or component ID.</p><button type="button" data-readonly-action @click="query = ''">Clear search</button></div>
    </section>
    <div v-else class="empty-work-list initial-empty"><Box :size="30" aria-hidden="true" /><h3>No components yet</h3><p>{{ readOnly ? 'Components will appear here when this account has a saved workspace.' : 'Plan a responsibility, build a reusable part, or open a workspace to begin.' }}</p></div>
  </section>
</template>

<style scoped>
.component-workspace-home{min-width:0;color:#294e5c;padding:12px 0 8px}
.home-heading{display:flex;align-items:center;justify-content:space-between;gap:18px;flex-wrap:wrap;margin:4px 0 22px}
.home-eyebrow{font-size:11px;letter-spacing:.06em;color:#597d7b;margin:0 0 6px}
.home-heading h2{font-size:28px;line-height:1.2;margin:0 0 9px;color:#294e5c}
.home-intro{font-size:13px;line-height:1.65;color:#647e8b;margin:0;max-width:590px}
.home-last-opened{font-size:12px;line-height:1.6;color:#647e8b;margin:10px 0 0}
.component-workspace-home button{font:inherit;color:#285f50;cursor:pointer;box-sizing:border-box}
.component-workspace-home button:focus-visible,.component-search:focus-within{outline:2px solid #2d8b75;outline-offset:3px}
.component-workspace-home button:disabled{opacity:.5;cursor:not-allowed}
.continue-action{display:inline-flex;align-items:center;justify-content:center;gap:10px;border:1px solid #267d66;border-radius:7px;background:#267d66;color:#fff!important;font-size:12px!important;font-weight:600!important;padding:11px 14px;flex-shrink:0}
.continue-action:hover{background:#206d59}
.home-start-actions{display:grid;grid-template-columns:repeat(3,minmax(0,1fr));gap:12px;margin-bottom:28px}
.start-action{display:flex;align-items:flex-start;gap:12px;padding:18px!important;border:1px solid #c4dcd2;border-radius:10px;background:#f6fbf8;text-align:left;min-width:0;transition:border-color .12s,background .12s}
.start-action>svg{flex-shrink:0;color:#3e8b77;margin-top:2px}
.start-action>span{display:grid;gap:7px;min-width:0;flex:1}
.start-action strong{font-size:13px;line-height:1.4;color:#2b5f53}
.start-action span>span{font-size:12px;line-height:1.65;color:#69838b}
.start-action .action-arrow{width:15px;color:#7aa396}
.start-action:not(:disabled):hover{background:#edf7f1;border-color:#7db69e}
.build-action{background:#f4f9fc;border-color:#c9dce5}
.build-action>svg,.build-action strong{color:#3c6f88}
.build-action:not(:disabled):hover{background:#edf5fa;border-color:#8bb2c7}
.open-action{background:#fff;border-color:#d0dfe5}
.open-action>svg,.open-action strong{color:#587887}
.open-action:not(:disabled):hover{background:#f6fafc;border-color:#9cb9c7}
.work-list-heading{display:flex;align-items:center;justify-content:space-between;gap:12px;flex-wrap:wrap;margin-bottom:14px}
.work-list-heading>div{display:flex;align-items:baseline;gap:11px;flex-wrap:wrap}
.work-list-heading h3{font-size:16px;margin:0;color:#294e5c}
.work-list-heading>div>span{font-size:11px;color:#758a95}
.component-search{display:flex!important;align-items:center;gap:9px;border:1px solid #c5d8e0;border-radius:7px;background:#fff;padding:8px 11px;color:#78909b;width:min(320px,100%);box-sizing:border-box}
.component-search input{border:0!important;outline:none!important;padding:1px 0!important;background:transparent!important;width:100%;min-width:0;font:inherit;font-size:12px!important;color:#365969;box-sizing:border-box}
.component-search input::placeholder{color:#7b909b}
.work-cards{display:grid;grid-template-columns:repeat(auto-fill,minmax(min(280px,100%),1fr));gap:13px}
.work-card{display:flex;flex-direction:column;border:1px solid #c9dce3;border-radius:10px;background:#fff;min-width:0;overflow:hidden;transition:border-color .12s,box-shadow .12s}
.work-card:hover{border-color:#7fb8a5;box-shadow:0 3px 12px #2a65500d}
.current-card{border-color:#97beae}
.work-card-open{display:flex;flex-direction:column;gap:12px;flex:1;width:100%;min-width:0;border:0;border-radius:0;background:transparent;padding:17px!important;text-align:left}
.work-card-open:focus-visible{outline-offset:-3px!important}
.card-actions{display:flex;gap:8px;flex-wrap:wrap;padding:10px 17px;border-top:1px solid #e1ecef;background:#fafcfc}
.card-actions button{display:inline-flex;align-items:center;justify-content:center;gap:6px;border:1px solid #b9d2c8;border-radius:5px;background:#f1f8f4;padding:7px 10px;font-size:11px}
.card-actions button:focus-visible{outline-offset:1px}
.card-actions .delete-action{margin-left:auto;color:#a6473f;border-color:#e2c9c5;background:#fff8f6}
.card-actions button:not(:disabled):hover{border-color:#7faa98;background:#e7f4ec}
.card-actions .delete-action:not(:disabled):hover{color:#943b33;border-color:#cc9b94;background:#fff0eb}
.delete-reason{margin:0;padding:0 17px 11px;background:#fafcfc;color:#788993;font-size:11px;line-height:1.6;overflow-wrap:anywhere}
.card-heading{display:flex;justify-content:space-between;align-items:flex-start;gap:14px}
.card-heading>strong{font-size:15px;line-height:1.45;overflow-wrap:anywhere;color:#2b5362}
.card-heading>svg{flex-shrink:0;margin-top:3px;color:#6d9b8d}
.card-details{display:flex;flex-direction:column;gap:10px;flex:1;min-width:0}
.card-purpose{font-size:12px;line-height:1.65;color:#6a8290;overflow-wrap:anywhere;display:-webkit-box;-webkit-box-orient:vertical;-webkit-line-clamp:3;overflow:hidden;min-height:40px}
.card-badges{display:flex;align-items:center;flex-wrap:wrap;gap:8px;margin-top:auto}
.root-badge{display:inline-flex;padding:3px 7px;border-radius:4px;background:#e7f4ed;color:#37745f;font-size:10px;font-weight:600}
.locked-badge{display:inline-flex;align-items:center;gap:4px;padding:3px 7px;border-radius:4px;background:#f8f0da;color:#7e652a;font-size:10px;font-weight:600}
.protected-badge{display:inline-flex;align-items:center;gap:4px;padding:3px 7px;border-radius:4px;background:#eaf1f7;color:#506f87;font-size:10px;font-weight:600}
.card-version{font-size:10px;color:#7b909b;overflow-wrap:anywhere}
.card-last-view,.card-counts,.card-usage{font-size:11px;line-height:1.5;color:#6d8792}
.pending-source{font-size:11px;line-height:1.5;color:#92612e}
.pending-source>span{font-size:8px;color:#bc8d45}
.empty-work-list{border:1px dashed #c5d9e0;border-radius:10px;background:#f7fbfc;padding:38px 18px;text-align:center;color:#73909b}
.empty-work-list>svg{color:#8ba7ae}
.empty-work-list h3{font-size:16px;color:#456875;margin:11px 0 8px}
.empty-work-list p{font-size:12px;line-height:1.7;margin:0 auto;max-width:420px;color:#738995}
.empty-work-list button{margin-top:17px;border:1px solid #b7d1c5;border-radius:6px;background:#eef8f2;padding:8px 12px;font-size:12px}
.initial-empty{padding:45px 18px}
@media(max-width:1000px){.home-start-actions{grid-template-columns:repeat(2,minmax(0,1fr))}.open-action{grid-column:1/-1}}
@media(max-width:600px){.component-workspace-home{padding:7px 0}.home-heading{gap:14px;margin-bottom:17px}.home-heading h2{font-size:25px}.home-intro{font-size:12px}.home-start-actions{grid-template-columns:1fr;gap:9px;margin-bottom:23px}.open-action{grid-column:auto}.start-action{padding:14px!important}.home-heading .continue-action{width:100%}.work-list-heading{align-items:stretch}.component-search{width:100%}.work-list-heading>div{width:100%}.work-cards{grid-template-columns:1fr}.work-card-open{padding:15px!important}.card-actions{padding:10px 15px}.delete-reason{padding:0 15px 11px}.card-purpose{min-height:0}.empty-work-list{padding:29px 15px}}
@media(prefers-reduced-motion:reduce){.start-action,.work-card{transition:none}}
</style>
