<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { createBackend } from './api'
import RequestTabs from './components/RequestTabs.vue'
import RequestBuilder from './components/RequestBuilder.vue'
import ResponseViewer from './components/ResponseViewer.vue'
import CollectionsTree from './components/CollectionsTree.vue'
import HistoryView from './components/HistoryView.vue'
import SettingsModal from './components/SettingsModal.vue'
import VariablesModal from './components/VariablesModal.vue'
import TransferModal from './components/TransferModal.vue'
import VariablePopover from './components/VariablePopover.vue'
import { useWorkspace } from './composables/useWorkspace'

const ws = useWorkspace()
const backend = createBackend()

const theme = ref<'dark' | 'light'>('dark')
const showSidebar = ref(true)
const showSettings = ref(false)
const showVariables = ref(false)
const showExport = ref(false)
const showImport = ref(false)
const view = ref<'requests' | 'history'>('requests')

const sidebarWidth = ref(220)
const builderHeight = ref<number | null>(null)
const workspaceEl = ref<HTMLElement | null>(null)
const builderEl = ref<HTMLElement | null>(null)
const saving = ref(false)

const activeTab = computed(() => ws.activeTab())

async function save(): Promise<void> {
  if (saving.value) return
  saving.value = true
  try {
    await ws.saveActiveTab()
  } finally {
    saving.value = false
  }
}

function onKeydown(e: KeyboardEvent): void {
  if ((e.ctrlKey || e.metaKey) && (e.key === 's' || e.key === 'S')) {
    e.preventDefault()
    void save()
  }
}

function dragSidebar(e: PointerEvent): void {
  const startX = e.clientX
  const startW = sidebarWidth.value
  const move = (ev: PointerEvent): void => {
    sidebarWidth.value = Math.min(480, Math.max(160, startW + (ev.clientX - startX)))
  }
  const up = (): void => {
    window.removeEventListener('pointermove', move)
    window.removeEventListener('pointerup', up)
  }
  window.addEventListener('pointermove', move)
  window.addEventListener('pointerup', up)
}

function dragBuilder(e: PointerEvent): void {
  const containerH = workspaceEl.value?.clientHeight ?? 400
  const startH = builderEl.value?.offsetHeight ?? Math.round(containerH * 0.45)
  const startY = e.clientY
  const move = (ev: PointerEvent): void => {
    const max = containerH - 120
    builderHeight.value = Math.min(max, Math.max(120, startH + (ev.clientY - startY)))
  }
  const up = (): void => {
    window.removeEventListener('pointermove', move)
    window.removeEventListener('pointerup', up)
  }
  window.addEventListener('pointermove', move)
  window.addEventListener('pointerup', up)
}

const builderPaneStyle = computed(() =>
  builderHeight.value !== null
    ? { flex: `0 0 ${builderHeight.value}px` }
    : { flex: '1 1 45%' },
)
const responsePaneStyle = computed(() =>
  builderHeight.value !== null ? { flex: '1 1 auto' } : { flex: '1 1 55%' },
)

function applyTheme(): void {
  document.documentElement.setAttribute('data-theme', theme.value)
}

function changeTheme(t: 'dark' | 'light'): void {
  theme.value = t
  applyTheme()
  backend.setSettings({ theme: t }).catch(() => {})
}

function openRequest(): void {
  view.value = 'requests'
}

onMounted(async () => {
  try {
    const settings = await backend.getSettings()
    if (settings.theme === 'light' || settings.theme === 'dark') {
      theme.value = settings.theme
    }
  } catch {
    // ignore; use default theme
  }
  applyTheme()
  await ws.init()
  window.addEventListener('keydown', onKeydown)
})
</script>

<template>
  <div class="app">
    <header class="header">
      <div class="header-left">
        <button
          class="btn sidebar-toggle"
          :class="{ active: showSidebar }"
          title="Toggle collections"
          @click="showSidebar = !showSidebar"
        >
          Saved
        </button>
        <span class="title">HTTP Sender</span>
      </div>
      <div class="header-right">
        <button class="btn" :disabled="saving" title="Save request (Ctrl+S)" @click="save">
          {{ saving ? 'Saving…' : 'Save' }}
        </button>
        <button class="btn" title="Export configuration" @click="showExport = true">Export</button>
        <button class="btn" title="Import configuration" @click="showImport = true">Import</button>
        <button class="btn" title="Variables" @click="showVariables = true">Variables</button>
        <button class="btn" title="Settings" @click="showSettings = true">Settings</button>
      </div>
    </header>

    <div class="body">
      <aside
        v-if="showSidebar"
        class="sidebar"
        :style="{ width: sidebarWidth + 'px' }"
      >
        <CollectionsTree @open-request="openRequest" @new-request="openRequest" />
      </aside>
      <div
        v-if="showSidebar"
        class="resize-handle col"
        title="Drag to resize"
        @pointerdown="dragSidebar"
      ></div>

      <main class="main">
        <RequestTabs
          :active-view="view"
          @select-tab="openRequest"
          @open-history="view = 'history'"
          @new-request="openRequest"
        />
        <div ref="workspaceEl" class="workspace">
          <HistoryView v-if="view === 'history'" @open-request="openRequest" />
          <template v-else>
            <section ref="builderEl" class="pane builder-pane" :style="builderPaneStyle">
              <RequestBuilder v-if="activeTab" :tab="activeTab" />
              <div v-else class="no-tabs">
                No request open. Open one from collections or press «+».
              </div>
            </section>
            <div
              class="resize-handle row"
              title="Drag to resize"
              @pointerdown="dragBuilder"
            ></div>
            <section class="pane response-pane" :style="responsePaneStyle">
              <ResponseViewer
                :response="activeTab?.response ?? null"
                :loading="activeTab?.loading ?? false"
              />
            </section>
          </template>
        </div>
      </main>
    </div>

    <SettingsModal
      v-if="showSettings"
      :theme="theme"
      @close="showSettings = false"
      @change-theme="changeTheme"
    />
    <VariablesModal v-if="showVariables" @close="showVariables = false" />
    <TransferModal v-if="showExport" mode="export" @close="showExport = false" />
    <TransferModal v-if="showImport" mode="import" @close="showImport = false" />
    <VariablePopover />
  </div>
</template>

<style scoped>
.app {
  display: flex;
  flex-direction: column;
  height: 100%;
}
.header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 8px 12px;
  background: var(--bg-panel);
  border-bottom: 1px solid var(--border);
}
.header-left {
  display: flex;
  align-items: center;
  gap: 12px;
}
.header-right {
  display: flex;
  align-items: center;
  gap: 8px;
}
.title {
  font-weight: 600;
  font-size: 14px;
}
.sidebar-toggle.active {
  border-color: var(--accent);
  color: var(--accent);
}
.body {
  flex: 1;
  display: flex;
  min-height: 0;
}
.sidebar {
  width: 220px;
  flex-shrink: 0;
  border-right: 1px solid var(--border);
  background: var(--bg-panel);
  min-height: 0;
}
.resize-handle {
  flex-shrink: 0;
  background: transparent;
  touch-action: none;
  user-select: none;
}
.resize-handle:hover {
  background: var(--accent-soft);
}
.resize-handle.col {
  width: 5px;
  cursor: col-resize;
}
.resize-handle.row {
  height: 5px;
  cursor: row-resize;
}
.main {
  flex: 1;
  display: flex;
  flex-direction: column;
  min-width: 0;
}
.workspace {
  flex: 1;
  display: flex;
  flex-direction: column;
  min-height: 0;
}
.pane {
  min-height: 0;
}
.builder-pane {
  flex: 1 1 45%;
  border-bottom: 1px solid var(--border);
  overflow: auto;
}
.no-tabs {
  display: flex;
  align-items: center;
  justify-content: center;
  height: 100%;
  color: var(--text-muted);
  padding: 24px;
  text-align: center;
}
.response-pane {
  flex: 1 1 55%;
  overflow: hidden;
}
</style>
