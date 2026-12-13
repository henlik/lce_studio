<script setup lang="ts">
import ComponentPortEditor from './ComponentPortEditor.vue';
import type {ComponentDefinitionDraft,EndpointOption} from '../componentDesignTypes';
import type {DataTypeRef} from '../dataTypes';
defineProps<{definition:ComponentDefinitionDraft;options:EndpointOption[];records:{label:string;ref:DataTypeRef}[];usage:number;root:boolean;readOnly?:boolean;calculationSlot?:string}>();
const emit=defineEmits<{useCalculationInterface:[];refreshRecords:[];defineData:[];setRoot:[];extractCalculation:[];selectCalculationSlot:[slot:string]}>();
</script>
<template>
 <section class="component-contract-inspector" aria-label="Component properties">
  <fieldset :disabled="readOnly">
   <label>Component name<input v-model="definition.name" aria-label="Component name" maxlength="200"/></label>
   <label>Purpose &amp; expected outcome<textarea v-model="definition.description" aria-label="Component description" rows="3"/></label>
   <p class="contract-help">Describe the responsibility before choosing its implementation. Incomplete boundaries can remain drafts.</p>
   <details open class="public-boundary"><summary>Public inputs &amp; outcomes · {{definition.ports.length}} ports</summary>
    <label v-if="definition.aspects.filter(aspect=>aspect.kind==='component').length>1">Calculation interface source<select :value="calculationSlot||definition.aspects.find(aspect=>aspect.kind==='component')?.slot" aria-label="Calculation interface source" @change="emit('selectCalculationSlot',($event.target as HTMLSelectElement).value)"><option v-for="aspect in definition.aspects.filter(item=>item.kind==='component')" :key="aspect.slot" :value="aspect.slot">{{aspect.slot}}</option></select></label>
    <div class="contract-actions"><button type="button" :disabled="!definition.aspects.some(aspect=>aspect.kind==='component')" @click="emit('useCalculationInterface')">Use calculation interface</button><button type="button" v-if="definition.aspects.some(aspect=>aspect.kind==='data')" @click="emit('refreshRecords')">Refresh owned data records</button><button type="button" v-else @click="emit('defineData')">Define owned data</button></div>
    <ComponentPortEditor :ports="definition.ports" :options="options" :records="records" bindings label="Public"/>
   </details>
   <details><summary>Identity, reuse &amp; advanced actions</summary>
    <p class="contract-help">Definition <code>{{definition.id}}</code> · {{usage}} owned reference(s). Changes to a shared definition affect all its occurrences.</p>
    <label>Version<input v-model="definition.version" aria-label="Component version"/></label>
    <div class="contract-actions"><button type="button" :disabled="root" @click="emit('setRoot')">Set as root</button><button type="button" :disabled="!definition.aspects.some(aspect=>aspect.kind==='component')" @click="emit('extractCalculation')">Extract calculation as reusable part</button></div>
   </details>
  </fieldset>
 </section>
</template>
<style scoped>
.component-contract-inspector{min-width:0;color:#294b5b;font-size:12px}.component-contract-inspector>fieldset{min-width:0;border:0;margin:0;padding:0}.component-contract-inspector label{display:grid;gap:5px;margin:10px 0}.component-contract-inspector input,.component-contract-inspector textarea{box-sizing:border-box;width:100%;min-width:0;padding:8px;border:1px solid #b8ced7;border-radius:5px;background:#fff;color:#294b5b;font:inherit}.component-contract-inspector textarea{resize:vertical}.contract-help{font-size:11px;line-height:1.6;color:#607e8a;overflow-wrap:anywhere}.contract-actions{display:flex;gap:7px;flex-wrap:wrap;margin:10px 0}.contract-actions button{padding:7px 9px;border:1px solid #b2cec1;border-radius:5px;color:#285f50;background:#f0f8f4;font:inherit;font-size:11px;cursor:pointer}.contract-actions button:disabled{opacity:.5;cursor:default}details{margin:12px 0;padding-top:10px;border-top:1px solid #d6e4e8}summary{cursor:pointer;font-weight:600}.public-boundary>summary{margin-bottom:8px}
</style>
