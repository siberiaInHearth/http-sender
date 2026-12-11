<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { createBackend } from '../api'

interface VarRow {
  key: string
  value: string
}

const emit = defineEmits<{ (e: 'close'): void }>()

const backend = createBackend()
const rows = ref<VarRow[]>([])
const saving = ref(false)
const error = ref('')

onMounted(async () => {
  try {
    const vars = await backend.getVariables()
    const entries = Object.entries(vars)
    rows.value = entries.length ? entries.map(([key, value]) => ({ key, value })) : [{ key: '', value: '' }]
  } catch {
    rows.value = [{ key: '', value: '' }]
  }
})

function update(index: number, patch: Partial<VarRow>): void {
  rows.value = rows.value.map((r, i) => (i === index ? { ...r, ...patch } : r))
}

function remove(index: number): void {
  rows.value = rows.value.filter((_, i) => i !== index)
}

function add(): void {
  rows.value = [...rows.value, { key: '', value: '' }]
}

async function save(): Promise<void> {
  error.value = ''
  const vars: Record<string, string> = {}
  for (const r of rows.value) {
    const k = r.key.trim()
    if (k) vars[k] = r.value
  }
  saving.value = true
  try {
    await backend.setVariables(vars)
    emit('close')
  } catch (err) {
    error.value = err instanceof Error ? err.message : String(err)
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <div class="overlay" @click.self="emit('close')">
    <div class="modal">
      <div class="modal-header">
        <span>Variables</span>
        <button class="icon-btn" @click="emit('close')">✕</button>
      </div>
      <div class="modal-body">
        <p class="hint">Use <code>&#123;&#123;name&#125;&#125;</code> in a URL, parameter or header value.</p>
        <div class="vars-scroll">
          <table class="vars-table">
            <thead>
              <tr>
                <th class="col-key">Name</th>
                <th class="col-value">Value</th>
                <th class="col-actions"></th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="(row, i) in rows" :key="i">
                <td>
                  <input
                    class="input"
                    :value="row.key"
                    placeholder="domain"
                    spellcheck="false"
                    @input="update(i, { key: ($event.target as HTMLInputElement).value })"
                  />
                </td>
                <td>
                  <input
                    class="input"
                    :value="row.value"
                    placeholder="https://api.example.com"
                    spellcheck="false"
                    @input="update(i, { value: ($event.target as HTMLInputElement).value })"
                  />
                </td>
                <td>
                  <button class="icon-btn" title="Remove" @click="remove(i)">✕</button>
                </td>
              </tr>
              <tr v-if="rows.length === 0">
                <td colspan="3" class="empty">No variables</td>
              </tr>
            </tbody>
          </table>
          <button class="btn add-row" @click="add">+ Add Variable</button>
        </div>

        <p v-if="error" class="error">{{ error }}</p>

        <div class="actions">
          <button class="btn" @click="emit('close')">Cancel</button>
          <button class="btn btn-primary" :disabled="saving" @click="save">
            {{ saving ? 'Saving…' : 'Save' }}
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.overlay {
  position: fixed;
  inset: 0;
  background: rgba(0, 0, 0, 0.4);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 100;
}
.modal {
  width: 520px;
  max-width: calc(100vw - 40px);
  background: var(--bg-panel);
  border: 1px solid var(--border-strong);
  border-radius: 10px;
  box-shadow: 0 12px 40px rgba(0, 0, 0, 0.35);
}
.modal-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 12px 14px;
  border-bottom: 1px solid var(--border);
  font-weight: 600;
}
.modal-body {
  padding: 16px 14px;
}
.hint {
  margin: 0 0 12px;
  color: var(--text-muted);
  font-size: 12px;
}
.hint code {
  color: var(--accent);
  font-family: var(--mono);
}
.vars-scroll {
  max-height: 55vh;
  overflow-y: auto;
}
.vars-table {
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
  width: 34%;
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
.empty {
  color: var(--text-muted);
  text-align: center;
  padding: 12px;
}
.add-row {
  margin: 8px 0 0;
}
.error {
  color: var(--danger);
  margin: 12px 0 0;
}
.actions {
  display: flex;
  justify-content: flex-end;
  gap: 8px;
  margin-top: 16px;
}
</style>
