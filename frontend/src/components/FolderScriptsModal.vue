<script setup lang="ts">
import { ref } from 'vue'
import type { Folder } from '../api'
import { useWorkspace } from '../composables/useWorkspace'

const props = defineProps<{ folder: Folder }>()
const emit = defineEmits<{ (e: 'close'): void }>()

const ws = useWorkspace()
const pre = ref(props.folder.pre_request_script ?? '')
const post = ref(props.folder.post_response_script ?? '')
const saving = ref(false)
const error = ref('')

async function save(): Promise<void> {
  saving.value = true
  error.value = ''
  try {
    await ws.updateFolderScripts(props.folder.id, pre.value, post.value)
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
        <span>Scripts — {{ folder.name || 'Untitled' }}</span>
        <button class="icon-btn" @click="emit('close')">✕</button>
      </div>
      <div class="modal-body">
        <p class="hint">
          These scripts run for every request in this collection and its sub-folders.
          Pre-request runs before the request's own pre-request script; post-response
          runs after the request's own post-response script.
        </p>
        <div class="field">
          <label>Pre-request script</label>
          <textarea
            v-model="pre"
            class="script-textarea"
            spellcheck="false"
            placeholder="vars.ts = Date.now(); request.headers['X-Sign'] = vars.ts;"
          ></textarea>
        </div>
        <div class="field">
          <label>Post-response script</label>
          <textarea
            v-model="post"
            class="script-textarea"
            spellcheck="false"
            placeholder="if (response.status_code === 401) { var r = send({ method: 'POST', url: vars.base + '/refresh' }); vars.token = JSON.parse(r.body).access_token; retry(); }"
          ></textarea>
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
  width: 640px;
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
.field {
  display: flex;
  flex-direction: column;
  gap: 6px;
  margin-bottom: 14px;
}
.field label {
  font-size: 12px;
  font-weight: 600;
}
.script-textarea {
  min-height: 120px;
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
.script-textarea:focus {
  border-color: var(--accent);
}
.error {
  color: var(--danger);
  margin: 0 0 12px;
}
.actions {
  display: flex;
  justify-content: flex-end;
  gap: 8px;
}
</style>
