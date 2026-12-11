import { reactive } from 'vue'
import { createBackend } from '../api'
import type {
  Body,
  ExportData,
  Folder,
  FormField,
  Header,
  HistoryEntry,
  QueryParam,
  RequestDraft,
  RequestRecord,
  ResponseData,
} from '../api'

export interface Tab {
  localId: string
  name: string
  method: string
  baseUrl: string
  params: QueryParam[]
  headers: Header[]
  body: Body
  preRequestScript: string
  postResponseScript: string
  folderId: number
  savedId: number | null
  response: ResponseData | null
  loading: boolean
}

const backend = createBackend()

const OPEN_TABS_KEY = 'ui.open_tabs'

function newLocalId(): string {
  return Math.random().toString(36).slice(2) + Date.now().toString(36)
}

function emptyBody(): Body {
  return { type: 'none', raw: '', content_type: '', form: [] }
}

function emptyTab(folderId = 0): Tab {
  return {
    localId: newLocalId(),
    name: '',
    method: 'GET',
    baseUrl: '',
    params: [],
    headers: [],
    body: emptyBody(),
    preRequestScript: '',
    postResponseScript: '',
    folderId,
    savedId: null,
    response: null,
    loading: false,
  }
}

const state = reactive({
  tabs: [] as Tab[],
  activeTabId: '',
  savedRequests: [] as RequestRecord[],
  folders: [] as Folder[],
  history: [] as HistoryEntry[],
  variables: {} as Record<string, string>,
  ready: false,
  globalSearch: '',
  folderSearch: {} as Record<number, string>,
  folderSearchOpen: {} as Record<number, boolean>,
})

const varSaveTimers = new Map<string, number>()
let persistTimer: number | null = null

function activeTab(): Tab | undefined {
  return state.tabs.find((t) => t.localId === state.activeTabId)
}

async function init(): Promise<void> {
  let settings: Record<string, string> = {}
  try {
    settings = await backend.getSettings()
  } catch {
    // backend unavailable (e.g. web server not started yet); keep defaults
  }

  const restored = parseOpenTabs(settings[OPEN_TABS_KEY])
  state.tabs = restored.tabs
  state.activeTabId = restored.active

  await loadSavedRequests()
  await loadFolders()
  await loadVariables()
  state.ready = true
}

interface OpenTabsSnapshot {
  active: string
  tabs: Tab[]
}

function parseOpenTabs(raw: string | undefined): OpenTabsSnapshot {
  if (!raw) return { active: '', tabs: [] }
  try {
    const data = JSON.parse(raw)
    if (!data || !Array.isArray(data.tabs)) return { active: '', tabs: [] }
    const tabs: Tab[] = data.tabs.map((t: Partial<Tab>): Tab => ({
      localId: typeof t.localId === 'string' ? t.localId : newLocalId(),
      name: typeof t.name === 'string' ? t.name : '',
      method: typeof t.method === 'string' ? t.method : 'GET',
      baseUrl: typeof t.baseUrl === 'string' ? t.baseUrl : '',
      params: Array.isArray(t.params) ? (t.params as QueryParam[]) : [],
      headers: Array.isArray(t.headers) ? (t.headers as Header[]) : [],
      body: parseBody(t.body),
      preRequestScript: typeof t.preRequestScript === 'string' ? t.preRequestScript : '',
      postResponseScript: typeof t.postResponseScript === 'string' ? t.postResponseScript : '',
      folderId: typeof t.folderId === 'number' ? t.folderId : 0,
      savedId: typeof t.savedId === 'number' ? t.savedId : null,
      response: null,
      loading: false,
    }))
    const active =
      typeof data.active === 'string' && tabs.some((t) => t.localId === data.active)
        ? data.active
        : (tabs[0]?.localId ?? '')
    return { active, tabs }
  } catch {
    return { active: '', tabs: [] }
  }
}

function parseBody(b: unknown): Body {
  const out = emptyBody()
  if (!b || typeof b !== 'object') return out
  const o = b as Record<string, unknown>
  out.type = typeof o.type === 'string' ? o.type : 'none'
  out.raw = typeof o.raw === 'string' ? o.raw : ''
  out.content_type = typeof o.content_type === 'string' ? o.content_type : ''
  out.form = Array.isArray(o.form) ? (o.form as FormField[]) : []
  return out
}

function persistTabs(): void {
  const payload = JSON.stringify({
    active: state.activeTabId,
    tabs: state.tabs.map((t) => ({
      localId: t.localId,
      name: t.name,
      method: t.method,
      baseUrl: t.baseUrl,
      params: t.params,
      headers: t.headers,
      body: t.body,
      preRequestScript: t.preRequestScript,
      postResponseScript: t.postResponseScript,
      folderId: t.folderId,
      savedId: t.savedId,
    })),
  })
  backend.setSettings({ [OPEN_TABS_KEY]: payload }).catch(() => {})
}

function schedulePersistTabs(): void {
  if (persistTimer !== null) clearTimeout(persistTimer)
  persistTimer = window.setTimeout(persistTabs, 400)
}

async function loadSavedRequests(): Promise<void> {
  try {
    state.savedRequests = await backend.listRequests()
  } catch {
    state.savedRequests = []
  }
}

async function loadFolders(): Promise<void> {
  try {
    state.folders = await backend.listFolders()
  } catch {
    state.folders = []
  }
}

async function loadHistory(): Promise<void> {
  try {
    state.history = await backend.listHistory()
  } catch {
    state.history = []
  }
}

async function loadVariables(): Promise<void> {
  try {
    state.variables = await backend.getVariables()
  } catch {
    // keep whatever we already have
  }
}

// setVariable updates the local copy immediately and debounces the backend
// write so rapid typing does not spam the API. A variable is only created once
// it has a value; typing "{{name}}" alone must not persist an empty entry.
function setVariable(key: string, value: string): void {
  if (key === '') return
  if (value === '' && !(key in state.variables)) return
  state.variables[key] = value
  const existing = varSaveTimers.get(key)
  if (existing !== undefined) clearTimeout(existing)
  const timer = window.setTimeout(() => {
    varSaveTimers.delete(key)
    backend.setVariable(key, value).catch((err) => console.error('set variable failed', err))
  }, 300)
  varSaveTimers.set(key, timer)
}

function addTab(folderId = 0): void {
  const t = emptyTab(folderId)
  state.tabs.push(t)
  state.activeTabId = t.localId
  schedulePersistTabs()
}

function closeTab(localId: string): void {
  const idx = state.tabs.findIndex((t) => t.localId === localId)
  if (idx === -1) return

  state.tabs.splice(idx, 1)
  if (state.activeTabId === localId) {
    state.activeTabId = state.tabs[Math.min(idx, state.tabs.length - 1)]?.localId ?? ''
  }
  schedulePersistTabs()
}

function setActiveTab(localId: string): void {
  if (state.activeTabId === localId) return
  state.activeTabId = localId
  schedulePersistTabs()
}

function setGlobalSearch(query: string): void {
  state.globalSearch = query
}

function toggleFolderSearch(id: number): void {
  if (state.folderSearchOpen[id]) {
    state.folderSearchOpen[id] = false
    delete state.folderSearch[id]
  } else {
    state.folderSearchOpen[id] = true
    state.folderSearch[id] = ''
  }
}

function setFolderSearch(id: number, query: string): void {
  state.folderSearch[id] = query
}

async function saveActiveTab(): Promise<void> {
  const tab = activeTab()
  if (!tab) return
  await persistTab(tab)
}

async function persistTab(tab: Tab): Promise<void> {
  const draft: RequestDraft = {
    name: tab.name,
    method: tab.method,
    url: tab.baseUrl,
    params: tab.params,
    headers: tab.headers,
    body: tab.body,
    pre_request_script: tab.preRequestScript,
    post_response_script: tab.postResponseScript,
    folder_id: tab.folderId,
  }
  try {
    if (tab.savedId === null) {
      const rec = await backend.createRequest(draft)
      tab.savedId = rec.id
    } else {
      await backend.updateRequest({
        ...draft,
        id: tab.savedId,
        created_at: '',
        updated_at: '',
      })
    }
    await loadSavedRequests()
    schedulePersistTabs()
  } catch (err) {
    console.error('autosave failed', err)
  }
}

function openUrl(method: string, url: string): void {
  const t = emptyTab()
  t.method = method
  t.baseUrl = url
  state.tabs.push(t)
  state.activeTabId = t.localId
  schedulePersistTabs()
}

function openSavedRequest(record: RequestRecord): void {
  // Opening a saved request never duplicates a tab: if one already points at
  // this record, activate it; otherwise open a fresh tab.
  const existing = state.tabs.find((t) => t.savedId === record.id)
  if (existing) {
    state.activeTabId = existing.localId
    schedulePersistTabs()
    return
  }

  const t: Tab = {
    localId: newLocalId(),
    name: record.name,
    method: record.method,
    baseUrl: record.url,
    params: record.params ?? [],
    headers: record.headers ?? [],
    body: record.body ?? emptyBody(),
    preRequestScript: record.pre_request_script ?? '',
    postResponseScript: record.post_response_script ?? '',
    folderId: record.folder_id ?? 0,
    savedId: record.id,
    response: null,
    loading: false,
  }
  state.tabs.push(t)
  state.activeTabId = t.localId
  schedulePersistTabs()
}

async function deleteSavedRequest(id: number): Promise<void> {
  try {
    await backend.deleteRequest(id)
    await loadSavedRequests()
    for (const t of state.tabs) {
      if (t.savedId === id) t.savedId = null
    }
    schedulePersistTabs()
  } catch (err) {
    console.error('delete failed', err)
  }
}

async function renameRequest(id: number, name: string): Promise<void> {
  const rec = state.savedRequests.find((r) => r.id === id)
  if (!rec) return
  try {
    await backend.updateRequest({ ...rec, name })
    await loadSavedRequests()
  } catch (err) {
    console.error('rename failed', err)
  }
}

async function createFolder(name: string, parentId: number): Promise<Folder | null> {
  try {
    const folder = await backend.createFolder(name, parentId)
    await loadFolders()
    return folder
  } catch (err) {
    console.error('create folder failed', err)
    return null
  }
}

async function renameFolder(id: number, name: string): Promise<void> {
  const folder = state.folders.find((f) => f.id === id)
  if (!folder) return
  try {
    await backend.updateFolder(id, name, folder.pre_request_script ?? '', folder.post_response_script ?? '')
    await loadFolders()
  } catch (err) {
    console.error('rename folder failed', err)
  }
}

async function updateFolderScripts(id: number, preRequestScript: string, postResponseScript: string): Promise<void> {
  const folder = state.folders.find((f) => f.id === id)
  if (!folder) throw new Error('folder not found')
  await backend.updateFolder(id, folder.name, preRequestScript, postResponseScript)
  await loadFolders()
}

async function deleteFolder(id: number): Promise<void> {
  try {
    await backend.deleteFolder(id)
    await loadFolders()
    await loadSavedRequests()
    // Requests inside the folder were cascade-deleted; unlink any open tab
    // that pointed at one of them so it re-creates instead of updating a
    // missing row on the next auto-save.
    const live = new Set(state.savedRequests.map((r) => r.id))
    for (const t of state.tabs) {
      if (t.savedId !== null && !live.has(t.savedId)) t.savedId = null
    }
    schedulePersistTabs()
  } catch (err) {
    console.error('delete folder failed', err)
  }
}

async function exportData(): Promise<ExportData> {
  return backend.exportData()
}

async function importData(data: ExportData, replace: boolean): Promise<void> {
  await backend.importData(data, replace)
  await loadFolders()
  await loadSavedRequests()
  await loadVariables()
  if (replace) {
    // The imported config replaced everything; drop any open tabs that pointed
    // at removed requests so they re-create instead of updating missing rows.
    const live = new Set(state.savedRequests.map((r) => r.id))
    for (const t of state.tabs) {
      if (t.savedId !== null && !live.has(t.savedId)) t.savedId = null
    }
    schedulePersistTabs()
  }
}

async function send(tab: Tab): Promise<void> {
  tab.loading = true
  tab.response = null
  try {
    tab.response = await backend.send({
      method: tab.method,
      url: tab.baseUrl,
      params: tab.params,
      headers: tab.headers,
      body: tab.body,
      folder_id: tab.folderId,
      pre_request_script: tab.preRequestScript,
      post_response_script: tab.postResponseScript,
    })
  } catch (err) {
    tab.response = emptyErrorResponse(err)
  } finally {
    tab.loading = false
  }
  void loadHistory()
  // Re-auth may have refreshed tokens server-side; resync the local copy.
  void loadVariables()
}

function emptyErrorResponse(err: unknown): ResponseData {
  const message = err instanceof Error ? err.message : String(err)
  return {
    status: '',
    status_code: 0,
    proto: '',
    duration_ms: 0,
    size_bytes: 0,
    truncated: false,
    body: '',
    body_base64: false,
    headers: [],
    error: message,
  }
}

export function useWorkspace() {
  return {
    state,
    activeTab,
    init,
    addTab,
    closeTab,
    setActiveTab,
    setGlobalSearch,
    toggleFolderSearch,
    setFolderSearch,
    saveActiveTab,
    persistTab,
    openSavedRequest,
    openUrl,
    deleteSavedRequest,
    renameRequest,
    createFolder,
    renameFolder,
    updateFolderScripts,
    deleteFolder,
    loadFolders,
    loadHistory,
    loadSavedRequests,
    loadVariables,
    setVariable,
    exportData,
    importData,
    send,
    persistTabs,
  }
}
