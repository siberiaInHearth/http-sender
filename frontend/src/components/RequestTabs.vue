<script setup lang="ts">
import { nextTick, ref } from 'vue'
import type { Tab } from '../composables/useWorkspace'
import { useWorkspace } from '../composables/useWorkspace'

defineProps<{ activeView?: 'requests' | 'history' }>()

const emit = defineEmits<{
  (e: 'select-tab', id: string): void
  (e: 'open-history'): void
  (e: 'new-request'): void
}>()

const ws = useWorkspace()

const editingId = ref<string | null>(null)
const editName = ref('')
const editInput = ref<HTMLInputElement | null>(null)

function tabTitle(tab: Tab): string {
  return tab.name.trim() || 'Untitled'
}

function startRename(tab: Tab): void {
  editingId.value = tab.localId
  editName.value = tab.name
  nextTick(() => editInput.value?.focus())
}

function commitRename(tab: Tab): void {
  if (editingId.value !== tab.localId) return
  tab.name = editName.value
  void ws.persistTab(tab)
  editingId.value = null
}

function cancelRename(): void {
  editingId.value = null
}

function selectTab(localId: string): void {
  ws.setActiveTab(localId)
  emit('select-tab', localId)
}

function newRequest(): void {
  ws.addTab()
  emit('new-request')
}
</script>

<template>
  <div class="tabs-bar">
    <div class="tabs">
      <div
        v-for="tab in ws.state.tabs"
        :key="tab.localId"
        class="tab"
        :class="{ active: tab.localId === ws.state.activeTabId }"
        @click="selectTab(tab.localId)"
        @dblclick="startRename(tab)"
        @mousedown.middle.prevent="ws.closeTab(tab.localId)"
      >
        <input
          v-if="editingId === tab.localId"
          ref="editInput"
          v-model="editName"
          class="rename-input"
          @click.stop
          @blur="commitRename(tab)"
          @keydown.enter.prevent="commitRename(tab)"
          @keydown.esc.prevent="cancelRename"
        />
        <template v-else>
          <span class="tab-method">{{ tab.method }}</span>
          <span class="tab-title">{{ tabTitle(tab) }}</span>
          <button
            class="tab-close"
            title="Close tab"
            @click.stop="ws.closeTab(tab.localId)"
          >
            ×
          </button>
        </template>
      </div>
    </div>
    <button
      class="history-tab"
      :class="{ active: activeView === 'history' }"
      title="Request history"
      @click="emit('open-history')"
    >
      History
    </button>
    <button class="add-tab" title="New request" @click="newRequest">+</button>
  </div>
</template>

<style scoped>
.tabs-bar {
  display: flex;
  align-items: center;
  border-bottom: 1px solid var(--border);
  background: var(--bg-panel);
  padding-right: 6px;
  min-height: 36px;
}
.tabs {
  display: flex;
  overflow-x: auto;
  flex: 1;
}
.tab {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 7px 8px 7px 12px;
  border-right: 1px solid var(--border);
  cursor: pointer;
  color: var(--text-muted);
  white-space: nowrap;
  user-select: none;
  max-width: 220px;
}
.tab:hover {
  background: var(--bg-elevated);
}
.tab.active {
  background: var(--bg);
  color: var(--text);
  box-shadow: inset 0 2px 0 var(--accent);
}
.tab-method {
  font-family: var(--mono);
  font-size: 10px;
  color: var(--accent);
  font-weight: 600;
}
.tab-title {
  overflow: hidden;
  text-overflow: ellipsis;
}
.tab-close {
  border: none;
  background: transparent;
  color: var(--text-muted);
  font-size: 14px;
  line-height: 1;
  padding: 0 2px;
  border-radius: 4px;
}
.tab-close:hover {
  color: var(--text);
  background: var(--border);
}
.rename-input {
  background: var(--bg-input);
  color: var(--text);
  border: 1px solid var(--accent);
  border-radius: 4px;
  padding: 2px 6px;
  width: 140px;
  outline: none;
}
.history-tab {
  border: none;
  background: transparent;
  color: var(--text-muted);
  font-size: 12px;
  padding: 6px 10px;
  border-radius: 6px;
  white-space: nowrap;
}
.history-tab:hover {
  color: var(--text);
  background: var(--bg-elevated);
}
.history-tab.active {
  color: var(--accent);
  background: var(--accent-soft);
}
.add-tab {
  border: none;
  background: transparent;
  color: var(--text-muted);
  font-size: 18px;
  width: 28px;
  height: 28px;
  border-radius: 6px;
}
.add-tab:hover {
  background: var(--bg-elevated);
  color: var(--text);
}
</style>
