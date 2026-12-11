<script setup lang="ts">
import type { RequestRecord } from '../api'
import { useWorkspace } from '../composables/useWorkspace'

const ws = useWorkspace()

function title(r: RequestRecord): string {
  return r.name.trim() || 'Untitled'
}
</script>

<template>
  <div class="saved">
    <div class="saved-header">Saved requests</div>
    <div class="list">
      <div v-for="r in ws.state.savedRequests" :key="r.id" class="item">
        <div class="item-main" :title="`${r.method} ${r.url}`" @click="ws.openSavedRequest(r)">
          <span class="method">{{ r.method }}</span>
          <span class="name">{{ title(r) }}</span>
        </div>
        <button class="del" title="Delete" @click.stop="ws.deleteSavedRequest(r.id)">✕</button>
      </div>
      <div v-if="ws.state.savedRequests.length === 0" class="empty">
        No saved requests yet.
      </div>
    </div>
  </div>
</template>

<style scoped>
.saved {
  display: flex;
  flex-direction: column;
  height: 100%;
}
.saved-header {
  padding: 10px 12px;
  font-size: 11px;
  font-weight: 600;
  text-transform: uppercase;
  letter-spacing: 0.04em;
  color: var(--text-muted);
  border-bottom: 1px solid var(--border);
}
.list {
  flex: 1;
  overflow-y: auto;
  padding: 6px;
}
.item {
  display: flex;
  align-items: center;
  border-radius: 6px;
  margin-bottom: 2px;
}
.item:hover {
  background: var(--bg-elevated);
}
.item-main {
  flex: 1;
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 6px 8px;
  cursor: pointer;
  min-width: 0;
}
.method {
  font-family: var(--mono);
  font-size: 10px;
  font-weight: 600;
  color: var(--accent);
  flex-shrink: 0;
}
.name {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  color: var(--text);
}
.del {
  border: none;
  background: transparent;
  color: var(--text-muted);
  padding: 4px 6px;
  border-radius: 4px;
  opacity: 0;
}
.item:hover .del {
  opacity: 1;
}
.del:hover {
  color: var(--danger);
  background: var(--bg-elevated);
}
.empty {
  color: var(--text-muted);
  padding: 12px 8px;
}
</style>
