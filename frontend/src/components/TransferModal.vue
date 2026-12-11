<script setup lang="ts">
import { onMounted, ref } from 'vue'
import type { ExportData } from '../api'
import { useWorkspace } from '../composables/useWorkspace'

const props = defineProps<{ mode: 'export' | 'import' }>()
const emit = defineEmits<{ (e: 'close'): void }>()

const ws = useWorkspace()

const text = ref('')
const busy = ref(false)
const error = ref('')
const copied = ref(false)
const replace = ref(false)
const fileInput = ref<HTMLInputElement | null>(null)

const PLACEHOLDER = '{ "version": 1, "folders": [], "variables": {} }'

onMounted(async () => {
  if (props.mode !== 'export') return
  busy.value = true
  try {
    const data = await ws.exportData()
    text.value = JSON.stringify(data, null, 2)
  } catch (err) {
    error.value = err instanceof Error ? err.message : String(err)
  } finally {
    busy.value = false
  }
})

async function copy(): Promise<void> {
  try {
    await navigator.clipboard.writeText(text.value)
    copied.value = true
    window.setTimeout(() => (copied.value = false), 1500)
  } catch {
    // clipboard unavailable; leave the text selected for manual copy
  }
}

async function doImport(): Promise<void> {
  error.value = ''
  let data: ExportData
  try {
    data = JSON.parse(text.value) as ExportData
  } catch {
    error.value = 'Invalid JSON.'
    return
  }
  if (!data || !Array.isArray(data.folders)) {
    error.value = 'Expected an export file with a "folders" array.'
    return
  }
  if (data.variables !== undefined && (typeof data.variables !== 'object' || data.variables === null || Array.isArray(data.variables))) {
    error.value = '"variables" must be an object mapping names to values.'
    return
  }
  busy.value = true
  try {
    await ws.importData(data, replace.value)
    emit('close')
  } catch (err) {
    error.value = err instanceof Error ? err.message : String(err)
  } finally {
    busy.value = false
  }
}

function pickFile(): void {
  fileInput.value?.click()
}

function onFileChange(e: Event): void {
  const input = e.target as HTMLInputElement
  const file = input.files?.[0]
  input.value = ''
  if (!file) return
  const reader = new FileReader()
  reader.onload = () => {
    text.value = String(reader.result ?? '')
    error.value = ''
  }
  reader.onerror = () => {
    error.value = 'Failed to read file.'
  }
  reader.readAsText(file)
}
</script>

<template>
  <div class="overlay" @click.self="emit('close')">
    <div class="modal">
      <div class="modal-header">
        <span>{{ mode === 'export' ? 'Export configuration' : 'Import configuration' }}</span>
        <button class="icon-btn" @click="emit('close')">✕</button>
      </div>
      <div class="modal-body">
        <p class="hint">
          {{
            mode === 'export'
              ? 'Copy this JSON and save it. Import it later to restore your collections, requests and variables.'
              : 'Paste an exported JSON configuration or load it from a file.'
          }}
        </p>

        <div v-if="mode === 'import'" class="import-controls">
          <button class="btn" title="Load a JSON config file" @click="pickFile">Load file…</button>
          <input
            ref="fileInput"
            type="file"
            accept=".json,application/json"
            class="file-input"
            @change="onFileChange"
          />
          <label class="replace-toggle" title="When off, imported data is added to the existing configuration">
            <input v-model="replace" type="checkbox" />
            <span>Replace entire config</span>
          </label>
        </div>

        <textarea
          v-model="text"
          class="json-area"
          data-no-var-popover
          :readonly="mode === 'export'"
          spellcheck="false"
          :placeholder="PLACEHOLDER"
        ></textarea>

        <p v-if="error" class="error">{{ error }}</p>

        <div class="actions">
          <button v-if="mode === 'export'" class="btn" :disabled="!text" @click="copy">
            {{ copied ? 'Copied' : 'Copy' }}
          </button>
          <button class="btn" @click="emit('close')">Close</button>
          <button
            v-if="mode === 'import'"
            class="btn btn-primary"
            :disabled="busy || !text.trim()"
            @click="doImport"
          >
            {{ busy ? 'Importing…' : 'Import' }}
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
  width: 620px;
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
.import-controls {
  display: flex;
  align-items: center;
  gap: 14px;
  margin-bottom: 12px;
}
.file-input {
  display: none;
}
.replace-toggle {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-size: 12px;
  color: var(--text);
  cursor: pointer;
  user-select: none;
}
.replace-toggle input {
  cursor: pointer;
}
.json-area {
  width: 100%;
  min-height: 320px;
  resize: vertical;
  background: var(--bg-input);
  color: var(--text);
  border: 1px solid var(--border);
  border-radius: 6px;
  padding: 10px;
  font-family: var(--mono);
  font-size: 12px;
  outline: none;
}
.json-area:focus {
  border-color: var(--accent);
}
.json-area[readonly] {
  color: var(--text);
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
