<script setup lang="ts">
import { onMounted, ref } from 'vue'
import type { HistoryEntry } from '../api'
import { useWorkspace } from '../composables/useWorkspace'
import { formatDuration } from '../lib/url'

const emit = defineEmits<{ (e: 'open-request'): void }>()

const ws = useWorkspace()
const loading = ref(false)

async function refresh(): Promise<void> {
  loading.value = true
  try {
    await ws.loadHistory()
  } finally {
    loading.value = false
  }
}

onMounted(refresh)

function statusClass(e: HistoryEntry): string {
  if (e.status_code === 0) return 'none'
  if (e.status_code < 300) return 'ok'
  if (e.status_code < 400) return 'redir'
  if (e.status_code < 500) return 'err'
  return 'server'
}

function time(iso: string): string {
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return ''
  return d.toLocaleString()
}

function open(e: HistoryEntry): void {
  ws.openUrl(e.method, e.url)
  emit('open-request')
}
</script>

<template>
  <div class="history">
    <div class="history-header">
      <span>Request history</span>
      <button class="btn" :disabled="loading" @click="refresh">Refresh</button>
    </div>
    <div class="table-wrap">
      <table class="table">
        <thead>
          <tr>
            <th class="col-method">Method</th>
            <th class="col-url">URL</th>
            <th class="col-status">Status</th>
            <th class="col-duration">Time</th>
            <th class="col-created">When</th>
          </tr>
        </thead>
        <tbody>
          <tr
            v-for="e in ws.state.history"
            :key="e.id"
            class="row"
            :title="`Open ${e.method} ${e.url}`"
            @click="open(e)"
          >
            <td class="col-method"><span class="method">{{ e.method }}</span></td>
            <td class="col-url mono">{{ e.url }}</td>
            <td class="col-status">
              <span class="status" :class="statusClass(e)">{{ e.status_code || e.status || '—' }}</span>
            </td>
            <td class="col-duration mono">{{ formatDuration(e.duration_ms) }}</td>
            <td class="col-created">{{ time(e.created_at) }}</td>
          </tr>
          <tr v-if="ws.state.history.length === 0">
            <td colspan="5" class="empty">No requests recorded yet.</td>
          </tr>
        </tbody>
      </table>
    </div>
  </div>
</template>

<style scoped>
.history {
  display: flex;
  flex-direction: column;
  height: 100%;
}
.history-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 12px 14px;
  border-bottom: 1px solid var(--border);
  font-weight: 600;
}
.table-wrap {
  flex: 1;
  overflow: auto;
}
.table {
  width: 100%;
  border-collapse: collapse;
}
th {
  position: sticky;
  top: 0;
  background: var(--bg-panel);
  text-align: left;
  font-weight: 500;
  font-size: 11px;
  text-transform: uppercase;
  letter-spacing: 0.04em;
  color: var(--text-muted);
  padding: 8px 12px;
  border-bottom: 1px solid var(--border);
}
td {
  padding: 7px 12px;
  border-bottom: 1px solid var(--border);
  white-space: nowrap;
}
.row {
  cursor: pointer;
}
.row:hover {
  background: var(--bg-elevated);
}
.col-method {
  width: 90px;
}
.col-url {
  max-width: 0;
  width: 100%;
  overflow: hidden;
  text-overflow: ellipsis;
}
.col-status {
  width: 90px;
}
.col-duration {
  width: 110px;
}
.col-created {
  width: 180px;
  color: var(--text-muted);
}
.method {
  font-family: var(--mono);
  font-size: 11px;
  font-weight: 600;
  color: var(--accent);
}
.status {
  font-family: var(--mono);
}
.status.ok {
  color: var(--success);
}
.status.redir {
  color: var(--warning);
}
.status.err,
.status.server {
  color: var(--danger);
}
.status.none {
  color: var(--text-muted);
}
.empty {
  color: var(--text-muted);
  text-align: center;
  padding: 24px;
}
</style>
