<script setup lang="ts">
interface Row {
  key: string
  value: string
  enabled: boolean
}

const props = defineProps<{
  modelValue: Row[]
  keyPlaceholder?: string
  valuePlaceholder?: string
  addLabel?: string
}>()

const emit = defineEmits<{
  (e: 'update:modelValue', value: Row[]): void
}>()

function update(index: number, patch: Partial<Row>): void {
  const next = props.modelValue.map((r, i) => (i === index ? { ...r, ...patch } : r))
  emit('update:modelValue', next)
}

function remove(index: number): void {
  emit(
    'update:modelValue',
    props.modelValue.filter((_, i) => i !== index),
  )
}

function add(): void {
  emit('update:modelValue', [...props.modelValue, { key: '', value: '', enabled: true }])
}
</script>

<template>
  <div class="kv-table">
    <table>
      <thead>
        <tr>
          <th class="col-key">Key</th>
          <th class="col-value">Value</th>
          <th class="col-enabled">Enabled</th>
          <th class="col-actions"></th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="(row, i) in modelValue" :key="i" :class="{ disabled: !row.enabled }">
          <td>
            <input
              class="input"
              :value="row.key"
              :placeholder="keyPlaceholder ?? 'Key'"
              spellcheck="false"
              @input="update(i, { key: ($event.target as HTMLInputElement).value })"
            />
          </td>
          <td>
            <input
              class="input"
              :value="row.value"
              :placeholder="valuePlaceholder ?? 'Value'"
              spellcheck="false"
              @input="update(i, { value: ($event.target as HTMLInputElement).value })"
            />
          </td>
          <td>
            <input
              type="checkbox"
              :checked="row.enabled"
              @change="update(i, { enabled: ($event.target as HTMLInputElement).checked })"
            />
          </td>
          <td>
            <button class="icon-btn" title="Remove" @click="remove(i)">✕</button>
          </td>
        </tr>
        <tr v-if="modelValue.length === 0">
          <td colspan="4" class="empty">No entries</td>
        </tr>
      </tbody>
    </table>
    <button class="btn add-row" @click="add">{{ addLabel ?? 'Add' }}</button>
  </div>
</template>

<style scoped>
.kv-table {
  display: flex;
  flex-direction: column;
}
table {
  width: 100%;
  border-collapse: collapse;
}
th {
  text-align: left;
  font-weight: 500;
  font-size: 11px;
  text-transform: uppercase;
  letter-spacing: 0.04em;
  color: var(--text-muted);
  padding: 6px 8px;
  border-bottom: 1px solid var(--border);
}
td {
  padding: 4px 8px;
  vertical-align: middle;
}
.col-key {
  width: 30%;
}
.col-value {
  width: auto;
}
.col-enabled {
  width: 70px;
  text-align: center;
}
.col-actions {
  width: 36px;
}
td .input {
  background: transparent;
  border-color: transparent;
}
td .input:focus {
  background: var(--bg-input);
  border-color: var(--accent);
}
tr.disabled td .input {
  color: var(--text-muted);
  text-decoration: line-through;
}
.empty {
  color: var(--text-muted);
  text-align: center;
  padding: 12px;
}
.add-row {
  align-self: flex-start;
  margin: 8px;
}
</style>
