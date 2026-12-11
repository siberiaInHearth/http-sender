import type {
  ExportData,
  Folder,
  HistoryEntry,
  RequestConfig,
  RequestDraft,
  RequestRecord,
  ResponseData,
} from './types'

// Backend is the single contract the UI talks to. It is implemented once for
// the Wails bindings (desktop) and once for the HTTP API (web), so the same
// Vue components work in both modes without knowing which one is active.
export interface Backend {
  send(config: RequestConfig): Promise<ResponseData>
  listRequests(): Promise<RequestRecord[]>
  getRequest(id: number): Promise<RequestRecord>
  createRequest(draft: RequestDraft): Promise<RequestRecord>
  updateRequest(record: RequestRecord): Promise<void>
  deleteRequest(id: number): Promise<void>
  getSettings(): Promise<Record<string, string>>
  setSettings(values: Record<string, string>): Promise<void>
  getVariables(): Promise<Record<string, string>>
  setVariables(values: Record<string, string>): Promise<void>
  setVariable(key: string, value: string): Promise<void>
  listFolders(): Promise<Folder[]>
  createFolder(name: string, parentId: number): Promise<Folder>
  updateFolder(id: number, name: string, preRequestScript: string, postResponseScript: string): Promise<void>
  deleteFolder(id: number): Promise<void>
  listHistory(): Promise<HistoryEntry[]>
  exportData(): Promise<ExportData>
  importData(data: ExportData, replace: boolean): Promise<void>
}
