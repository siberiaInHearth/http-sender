<script setup lang="ts">
import type { Body, FormField } from '../api'
import KeyValueTable from './KeyValueTable.vue'

const props = defineProps<{ modelValue: Body }>()
const emit = defineEmits<{ (e: 'update:modelValue', value: Body): void }>()

const TYPES = [
  { value: 'none', label: 'None' },
  { value: 'urlencoded', label: 'x-www-form-urlencoded' },
  { value: 'form', label: 'form-data' },
  { value: 'raw', label: 'Raw' },
]

const RAW_TYPES = [
  { value: 'application/json', label: 'JSON' },
  { value: 'text/plain', label: 'Text' },
  { value: 'application/xml', label: 'XML' },
  { value: 'text/html', label: 'HTML' },
  { value: 'application/javascript', label: 'JavaScript' },
]

function patch(p: Partial<Body>): void {
  emit('update:modelValue', { ...props.modelValue, ...p })
}
</script>

<template>
  <div class="body-editor">
    <div class="body-types">
      <button
        v-for="t in TYPES"
        :key="t.value"
        class="body-type"
        :class="{ active: modelValue.type === t.value }"
        @click="patch({ type: t.value })"
      >
        {{ t.label }}
      </button>
    </div>

    <template v-if="modelValue.type === 'form' || modelValue.type === 'urlencoded'">
      <KeyValueTable
        :model-value="modelValue.form as FormField[]"
        key-placeholder="Key"
        value-placeholder="Value"
        add-label="+ Add Field"
        @update:model-value="patch({ form: $event })"
      />
    </template>

    <template v-else-if="modelValue.type === 'raw'">
      <div class="raw-meta">
        <select
          class="select raw-type"
          :value="modelValue.content_type || 'application/json'"
          @change="patch({ content_type: ($event.target as HTMLSelectElement).value })"
        >
          <option v-for="rt in RAW_TYPES" :key="rt.value" :value="rt.value">{{ rt.label }}</option>
        </select>
      </div>
      <textarea
        class="raw-textarea"
        :value="modelValue.raw"
        placeholder="Request body"
        spellcheck="false"
        @input="patch({ raw: ($event.target as HTMLTextAreaElement).value })"
      ></textarea>
    </template>

    <div v-else class="body-none">
      This request has no body.
    </div>
  </div>
</template>

<style scoped>
.body-editor {
  display: flex;
  flex-direction: column;
  gap: 10px;
  padding-top: 4px;
}
.body-types {
  display: flex;
  gap: 4px;
  flex-wrap: wrap;
}
.body-type {
  border: 1px solid var(--border);
  background: transparent;
  color: var(--text-muted);
  padding: 4px 12px;
  border-radius: 6px;
}
.body-type:hover {
  color: var(--text);
}
.body-type.active {
  color: var(--text);
  border-color: var(--accent);
  background: var(--accent-soft);
}
.raw-meta {
  display: flex;
}
.raw-type {
  width: 220px;
}
.raw-textarea {
  min-height: 180px;
  resize: vertical;
  background: var(--bg-input);
  color: var(--text);
  border: 1px solid var(--border);
  border-radius: 6px;
  padding: 8px;
  font-family: var(--mono);
  font-size: 12px;
  outline: none;
}
.raw-textarea:focus {
  border-color: var(--accent);
}
.body-none {
  color: var(--text-muted);
  padding: 12px 0;
}
</style>
