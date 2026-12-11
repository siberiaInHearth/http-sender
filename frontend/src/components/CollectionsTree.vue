<script setup lang="ts">
import { computed, nextTick, ref } from 'vue'
import type { Folder, RequestRecord } from '../api'
import { useWorkspace } from '../composables/useWorkspace'
import FolderScriptsModal from './FolderScriptsModal.vue'

defineOptions({ name: 'CollectionsTree' })

const props = withDefaults(defineProps<{ folderId?: number; searchQuery?: string }>(), {
  folderId: 0,
  searchQuery: '',
})
const emit = defineEmits<{
  (e: 'open-request'): void
  (e: 'new-request'): void
}>()

const ws = useWorkspace()

const expanded = ref<number[]>([])
const renaming = ref<{ kind: 'folder' | 'request'; id: number } | null>(null)
const renameText = ref('')
const renameInput = ref<HTMLInputElement | null>(null)
const editingScripts = ref<Folder | null>(null)

// effectiveQuery is the filter applied to this node's immediate children: the
// global search at the root, or a per-collection search that overrides the
// inherited query for its own subtree.
const effectiveQuery = computed<string>(() => {
  if (props.folderId === 0) return ws.state.globalSearch
  if (ws.state.folderSearchOpen[props.folderId]) return ws.state.folderSearch[props.folderId] ?? ''
  return props.searchQuery
})
const hasQuery = computed(() => effectiveQuery.value.trim() !== '')

const globalSearchModel = computed({
  get: () => ws.state.globalSearch,
  set: (v: string) => ws.setGlobalSearch(v),
})

function needle(q: string): string {
  return q.trim().toLowerCase()
}

function requestMatches(r: RequestRecord, q: string): boolean {
  const n = needle(q)
  if (!n) return true
  return [r.name, r.url, r.method].some((s) => (s || '').toLowerCase().includes(n))
}

function folderNameMatches(f: Folder, q: string): boolean {
  const n = needle(q)
  if (!n) return true
  return (f.name || '').toLowerCase().includes(n)
}

function folderSubtreeMatches(f: Folder, q: string): boolean {
  if (folderNameMatches(f, q)) return true
  for (const c of ws.state.folders) {
    if (c.parent_id === f.id && folderSubtreeMatches(c, q)) return true
  }
  for (const r of ws.state.savedRequests) {
    if ((r.folder_id ?? 0) === f.id && requestMatches(r, q)) return true
  }
  return false
}

const childFolders = computed<Folder[]>(() => {
  const all = ws.state.folders.filter((f) => f.parent_id === props.folderId)
  if (!hasQuery.value) return all
  return all.filter((f) => folderSubtreeMatches(f, effectiveQuery.value))
})
const requests = computed<RequestRecord[]>(() => {
  const all = ws.state.savedRequests.filter((r) => (r.folder_id ?? 0) === props.folderId)
  if (!hasQuery.value) return all
  return all.filter((r) => requestMatches(r, effectiveQuery.value))
})

function childSearchQuery(f: Folder): string {
  return ws.state.folderSearchOpen[f.id]
    ? (ws.state.folderSearch[f.id] ?? '')
    : effectiveQuery.value
}

function onFolderSearch(f: Folder, e: Event): void {
  ws.setFolderSearch(f.id, (e.target as HTMLInputElement).value)
}

function isExpanded(id: number): boolean {
  return expanded.value.includes(id)
}

function toggle(f: Folder): void {
  expanded.value = isExpanded(f.id)
    ? expanded.value.filter((x) => x !== f.id)
    : [...expanded.value, f.id]
}

function startRename(kind: 'folder' | 'request', id: number, name: string): void {
  renaming.value = { kind, id }
  renameText.value = name
  nextTick(() => renameInput.value?.focus())
}

async function commitRename(): Promise<void> {
  if (!renaming.value) return
  const { kind, id } = renaming.value
  const name = renameText.value.trim()
  renaming.value = null
  if (!name) return
  if (kind === 'folder') await ws.renameFolder(id, name)
  else await ws.renameRequest(id, name)
}

function cancelRename(): void {
  renaming.value = null
}

async function addSubFolder(parentId: number): Promise<void> {
  if (parentId !== props.folderId) expanded.value = [...expanded.value, parentId]
  const folder = await ws.createFolder('New folder', parentId)
  if (folder) {
    if (parentId === props.folderId) expanded.value = [...expanded.value, parentId]
    startRename('folder', folder.id, folder.name)
  }
}

function addRequest(folderId: number): void {
  ws.addTab(folderId)
  emit('new-request')
}

function openRequest(r: RequestRecord): void {
  ws.openSavedRequest(r)
  emit('open-request')
}

function removeFolder(f: Folder): void {
  void ws.deleteFolder(f.id)
}

function removeRequest(r: RequestRecord): void {
  void ws.deleteSavedRequest(r.id)
}
</script>

<template>
  <div class="collections">
    <div v-if="folderId === 0" class="tree-header">
      <span>Collections</span>
      <button class="icon-btn" title="New collection" @click="addSubFolder(0)">＋</button>
    </div>

    <div v-if="folderId === 0" class="search-box">
      <input
        v-model="globalSearchModel"
        class="search-input"
        type="text"
        placeholder="Search all collections…"
        spellcheck="false"
      />
    </div>

    <div class="nodes">
      <div v-for="f in childFolders" :key="f.id" class="folder">
        <div class="node-row">
          <button class="toggle" @click="toggle(f)">
            {{ isExpanded(f.id) ? '▾' : '▸' }}
          </button>
          <input
            v-if="renaming?.kind === 'folder' && renaming.id === f.id"
            ref="renameInput"
            v-model="renameText"
            class="rename-input"
            @click.stop
            @blur="commitRename"
            @keydown.enter.prevent="commitRename"
            @keydown.esc.prevent="cancelRename"
          />
          <input
            v-else-if="ws.state.folderSearchOpen[f.id]"
            class="rename-input"
            :value="ws.state.folderSearch[f.id] ?? ''"
            placeholder="Search in collection…"
            spellcheck="false"
            @click.stop
            @input="onFolderSearch(f, $event)"
            @keydown.esc.prevent="ws.toggleFolderSearch(f.id)"
          />
          <span v-else class="name folder-name" @click="toggle(f)">{{ f.name || 'Untitled' }}</span>
          <div class="actions">
            <button
              class="mini icon"
              :title="ws.state.folderSearchOpen[f.id] ? 'Close search' : 'Search in collection'"
              @click.stop="ws.toggleFolderSearch(f.id)"
            >
              <svg
                viewBox="0 0 16 16"
                width="11"
                height="11"
                fill="none"
                stroke="currentColor"
                stroke-width="1.6"
                stroke-linecap="round"
              >
                <circle cx="7" cy="7" r="4.5" />
                <line x1="10.8" y1="10.8" x2="14" y2="14" />
              </svg>
            </button>
            <button class="mini" title="New sub-folder" @click.stop="addSubFolder(f.id)">＋F</button>
            <button class="mini" title="New request" @click.stop="addRequest(f.id)">＋R</button>
            <button class="mini" title="Scripts" @click.stop="editingScripts = f">⚙</button>
            <button class="mini" title="Rename" @click.stop="startRename('folder', f.id, f.name)">✎</button>
            <button class="mini danger" title="Delete" @click.stop="removeFolder(f)">✕</button>
          </div>
        </div>

        <div v-if="isExpanded(f.id) || hasQuery" class="children">
          <CollectionsTree
            :folder-id="f.id"
            :search-query="childSearchQuery(f)"
            @open-request="emit('open-request')"
            @new-request="emit('new-request')"
          />
        </div>
      </div>

      <div v-for="r in requests" :key="r.id" class="request">
        <div class="node-row">
          <span class="toggle spacer"></span>
          <input
            v-if="renaming?.kind === 'request' && renaming.id === r.id"
            ref="renameInput"
            v-model="renameText"
            class="rename-input"
            @click.stop
            @blur="commitRename"
            @keydown.enter.prevent="commitRename"
            @keydown.esc.prevent="cancelRename"
          />
          <template v-else>
            <span class="req-method" @dblclick="openRequest(r)">{{ r.method }}</span>
            <span class="name" :title="r.url" @dblclick="openRequest(r)">{{ r.name || 'Untitled' }}</span>
          </template>
          <div class="actions">
            <button class="mini" title="Rename" @click.stop="startRename('request', r.id, r.name)">✎</button>
            <button class="mini danger" title="Delete" @click.stop="removeRequest(r)">✕</button>
          </div>
        </div>
      </div>

      <div v-if="childFolders.length === 0 && requests.length === 0" class="empty">
        {{ hasQuery ? 'No matches.' : folderId === 0 ? 'No collections yet.' : 'Empty folder.' }}
      </div>
    </div>

    <FolderScriptsModal v-if="editingScripts" :folder="editingScripts" @close="editingScripts = null" />
  </div>
</template>

<style scoped>
.collections {
  display: flex;
  flex-direction: column;
  height: 100%;
}
.tree-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 6px 8px 6px 12px;
  font-size: 11px;
  font-weight: 600;
  text-transform: uppercase;
  letter-spacing: 0.04em;
  color: var(--text-muted);
  border-bottom: 1px solid var(--border);
}
.search-box {
  padding: 6px 8px;
  border-bottom: 1px solid var(--border);
}
.search-input {
  width: 100%;
  padding: 5px 8px;
  border: 1px solid var(--border);
  border-radius: 6px;
  background: var(--bg-input);
  color: var(--text);
  font-size: 12px;
  outline: none;
}
.search-input:focus {
  border-color: var(--accent);
}
.search-input::placeholder {
  color: var(--text-muted);
}
.nodes {
  flex: 1;
  overflow-y: auto;
  padding: 4px;
}
.children {
  padding-left: 14px;
}
.node-row {
  display: flex;
  align-items: center;
  gap: 2px;
  padding: 3px 4px;
  border-radius: 6px;
  min-width: 0;
}
.node-row:hover {
  background: var(--bg-elevated);
}
.toggle {
  border: none;
  background: transparent;
  color: var(--text-muted);
  width: 16px;
  height: 20px;
  padding: 0;
  flex-shrink: 0;
}
.toggle.spacer {
  visibility: hidden;
}
.name {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  color: var(--text);
  cursor: pointer;
  padding: 2px 0;
}
.folder-name {
  font-weight: 500;
}
.req-method {
  font-family: var(--mono);
  font-size: 10px;
  font-weight: 600;
  color: var(--accent);
  flex-shrink: 0;
  width: 34px;
}
.actions {
  display: none;
  align-items: center;
  gap: 1px;
  flex-shrink: 0;
}
.node-row:hover .actions {
  display: inline-flex;
}
.mini {
  border: none;
  background: transparent;
  color: var(--text-muted);
  font-size: 11px;
  padding: 1px 3px;
  border-radius: 4px;
  line-height: 1.3;
}
.mini:hover {
  color: var(--text);
  background: var(--border);
}
.mini.danger:hover {
  color: var(--danger);
}
.mini.icon {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  padding: 2px 4px;
}
.mini.icon svg {
  display: block;
}
.rename-input {
  flex: 1;
  min-width: 0;
  background: var(--bg-input);
  color: var(--text);
  border: 1px solid var(--accent);
  border-radius: 4px;
  padding: 2px 6px;
  outline: none;
}
.empty {
  color: var(--text-muted);
  padding: 10px 8px;
  font-size: 12px;
}
</style>
