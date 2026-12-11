<script setup lang="ts">
import { computed, nextTick, ref } from 'vue'
import type { Folder, RequestRecord } from '../api'
import { useWorkspace } from '../composables/useWorkspace'
import FolderScriptsModal from './FolderScriptsModal.vue'

defineOptions({ name: 'CollectionsTree' })

const props = withDefaults(defineProps<{ folderId?: number }>(), { folderId: 0 })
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

const childFolders = computed<Folder[]>(() =>
  ws.state.folders.filter((f) => f.parent_id === props.folderId),
)
const requests = computed<RequestRecord[]>(() =>
  ws.state.savedRequests.filter((r) => (r.folder_id ?? 0) === props.folderId),
)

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
          <span v-else class="name folder-name" @click="toggle(f)">{{ f.name || 'Untitled' }}</span>
          <div class="actions">
            <button class="mini" title="New sub-folder" @click.stop="addSubFolder(f.id)">＋F</button>
            <button class="mini" title="New request" @click.stop="addRequest(f.id)">＋R</button>
            <button class="mini" title="Scripts" @click.stop="editingScripts = f">⚙</button>
            <button class="mini" title="Rename" @click.stop="startRename('folder', f.id, f.name)">✎</button>
            <button class="mini danger" title="Delete" @click.stop="removeFolder(f)">✕</button>
          </div>
        </div>

        <div v-if="isExpanded(f.id)" class="children">
          <CollectionsTree
            :folder-id="f.id"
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
            <span class="req-method">{{ r.method }}</span>
            <span class="name" :title="r.url" @click="openRequest(r)">{{ r.name || 'Untitled' }}</span>
          </template>
          <div class="actions">
            <button class="mini" title="Rename" @click.stop="startRename('request', r.id, r.name)">✎</button>
            <button class="mini danger" title="Delete" @click.stop="removeRequest(r)">✕</button>
          </div>
        </div>
      </div>

      <div v-if="childFolders.length === 0 && requests.length === 0" class="empty">
        {{ folderId === 0 ? 'No collections yet.' : 'Empty folder.' }}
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
