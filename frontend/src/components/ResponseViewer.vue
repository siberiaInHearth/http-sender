<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import type { ResponseData } from '../api'
import { formatBytes, formatDuration } from '../lib/url'
import JsonTree from './JsonTree.vue'

const props = defineProps<{
  response: ResponseData | null
  loading: boolean
}>()

const activeView = ref<'pretty' | 'raw' | 'headers'>('pretty')

watch(
  () => props.response,
  () => {
    activeView.value = 'pretty'
  },
)

const parsedJson = computed<{ ok: boolean; value: unknown }>(() => {
  const body = props.response?.body ?? ''
  if (!body || props.response?.body_base64) return { ok: false, value: null }
  try {
    return { ok: true, value: JSON.parse(body) }
  } catch {
    return { ok: false, value: null }
  }
})

const isJson = computed(() => parsedJson.value.ok)

// Laravel's dd()/dump() returns Symfony VarDumper HTML, which carries the
// distinctive "sf-dump" marker (its <pre> class and inline <style>). Detect it
// so the Pretty view can render it as styled HTML instead of escaped text.
const isSymfonyDump = computed(() => {
  if (props.response?.body_base64) return false
  const body = props.response?.body ?? ''
  return body.includes('sf-dump')
})

function statusClass(): string {
  const code = props.response?.status_code ?? 0
  if (code >= 200 && code < 300) return 'status-ok'
  if (code >= 300 && code < 400) return 'status-redirect'
  if (code >= 400 && code < 500) return 'status-client-error'
  if (code >= 500) return 'status-server-error'
  return 'status-neutral'
}
</script>

<template>
  <div class="response">
    <template v-if="loading">
      <div class="placeholder">Sending…</div>
    </template>
    <template v-else-if="response === null">
      <div class="placeholder">Send a request to see the response.</div>
    </template>
    <template v-else-if="response.error">
      <div class="error-box">
        <div class="error-title">Request failed</div>
        <pre class="error-message">{{ response.error }}</pre>
      </div>
    </template>
    <template v-else>
      <div v-if="response.script_error" class="script-error-banner">
        <span class="script-error-title">Script error</span>
        <pre class="script-error-message">{{ response.script_error }}</pre>
      </div>
      <div class="status-bar">
        <span class="status-code" :class="statusClass()">
          {{ response.status_code }} {{ response.status.replace(/^\d+\s*/, '') }}
        </span>
        <span class="meta">{{ formatDuration(response.duration_ms) }}</span>
        <span class="meta">{{ formatBytes(response.size_bytes) }}</span>
        <span v-if="response.truncated" class="meta truncated">truncated</span>
        <span class="meta">{{ response.proto }}</span>
      </div>

      <div class="view-tabs">
        <button
          v-for="view in (['pretty', 'raw', 'headers'] as const)"
          :key="view"
          class="view-tab"
          :class="{ active: activeView === view }"
          @click="activeView = view"
        >
          {{ view[0].toUpperCase() + view.slice(1) }}
        </button>
      </div>

      <div class="view-body">
        <template v-if="activeView === 'headers'">
          <table class="headers-table">
            <tbody>
              <tr v-for="(h, i) in response.headers" :key="i">
                <td class="h-key">{{ h.key }}</td>
                <td class="h-value">{{ h.value }}</td>
              </tr>
              <tr v-if="response.headers.length === 0">
                <td colspan="2" class="empty">No headers</td>
              </tr>
            </tbody>
          </table>
        </template>

        <template v-else-if="response.body_base64">
          <div class="placeholder">
            Binary content ({{ formatBytes(response.size_bytes) }}) cannot be displayed as text.
          </div>
        </template>

        <template v-else-if="activeView === 'raw'">
          <pre class="raw-body">{{ response.body || '(empty body)' }}</pre>
        </template>

        <template v-else>
          <template v-if="isSymfonyDump">
            <iframe
              class="html-frame"
              :srcdoc="response.body"
              sandbox="allow-scripts"
              title="HTML preview"
            ></iframe>
          </template>
          <template v-else-if="isJson">
            <JsonTree :data="parsedJson.value" />
          </template>
          <template v-else>
            <pre class="raw-body">{{ response.body || '(empty body)' }}</pre>
          </template>
        </template>
      </div>
    </template>
  </div>
</template>

<style scoped>
.response {
  display: flex;
  flex-direction: column;
  height: 100%;
}
.placeholder {
  color: var(--text-muted);
  padding: 16px;
}
.status-bar {
  display: flex;
  align-items: center;
  gap: 14px;
  padding: 8px 12px;
  border-bottom: 1px solid var(--border);
  font-family: var(--mono);
  font-size: 12.5px;
}
.status-code {
  font-weight: 600;
}
.status-ok {
  color: var(--success);
}
.status-redirect {
  color: var(--accent);
}
.status-client-error {
  color: var(--warning);
}
.status-server-error {
  color: var(--danger);
}
.status-neutral {
  color: var(--text);
}
.meta {
  color: var(--text-muted);
}
.truncated {
  color: var(--warning);
}
.view-tabs {
  display: flex;
  gap: 2px;
  padding: 6px 8px 0;
}
.view-tab {
  border: none;
  background: transparent;
  color: var(--text-muted);
  padding: 4px 10px;
  border-radius: 6px 6px 0 0;
  border-bottom: 2px solid transparent;
}
.view-tab:hover {
  color: var(--text);
}
.view-tab.active {
  color: var(--text);
  border-bottom-color: var(--accent);
}
.view-body {
  flex: 1;
  overflow: auto;
  padding: 8px 12px;
}
.raw-body {
  margin: 0;
  font-family: var(--mono);
  font-size: 12.5px;
  white-space: pre-wrap;
  word-break: break-word;
}
.html-frame {
  display: block;
  width: 100%;
  height: 100%;
  min-height: 400px;
  border: 1px solid var(--border);
  border-radius: 6px;
  background: #fff;
}
.headers-table {
  width: 100%;
  border-collapse: collapse;
  font-family: var(--mono);
  font-size: 12.5px;
}
.headers-table td {
  padding: 4px 8px;
  border-bottom: 1px solid var(--border);
  vertical-align: top;
}
.h-key {
  color: var(--json-key);
  width: 30%;
  white-space: nowrap;
}
.h-value {
  word-break: break-all;
}
.empty {
  color: var(--text-muted);
}
.script-error-banner {
  display: flex;
  align-items: baseline;
  gap: 10px;
  padding: 8px 12px;
  border-bottom: 1px solid var(--border);
  background: var(--warning-soft, rgba(230, 180, 80, 0.12));
}
.script-error-title {
  color: var(--warning, #e6b450);
  font-weight: 600;
  font-size: 12px;
  flex-shrink: 0;
}
.script-error-message {
  margin: 0;
  font-family: var(--mono);
  font-size: 12px;
  color: var(--warning, #e6b450);
  white-space: pre-wrap;
  word-break: break-word;
}
.error-box {
  padding: 16px;
}
.error-title {
  color: var(--danger);
  font-weight: 600;
  margin-bottom: 8px;
}
.error-message {
  margin: 0;
  font-family: var(--mono);
  font-size: 12.5px;
  color: var(--danger);
  white-space: pre-wrap;
  word-break: break-word;
}
</style>
