import type { Backend } from './backend'
import type {
  ExportData,
  Folder,
  HistoryEntry,
  RequestConfig,
  RequestDraft,
  RequestRecord,
  ResponseData,
} from './types'

// Wails injects bound Go methods on window.go.<package>.<struct>. The Go
// struct is `App` in package `main`. We access them directly instead of using
// generated bindings, so the frontend builds identically for web and desktop.
interface WailsApp {
  Send(config: RequestConfig): Promise<ResponseData>
  ListRequests(): Promise<RequestRecord[]>
  GetRequest(id: number): Promise<RequestRecord>
  CreateRequest(draft: RequestDraft): Promise<RequestRecord>
  UpdateRequest(record: RequestRecord): Promise<void>
  DeleteRequest(id: number): Promise<void>
  GetSettings(): Promise<Record<string, string>>
  SetSettings(values: Record<string, string>): Promise<void>
  GetVariables(): Promise<Record<string, string>>
  SetVariables(values: Record<string, string>): Promise<void>
  SetVariable(key: string, value: string): Promise<void>
  ListFolders(): Promise<Folder[]>
  CreateFolder(name: string, parentId: number): Promise<Folder>
  UpdateFolder(folder: Folder): Promise<void>
  DeleteFolder(id: number): Promise<void>
  ListHistory(): Promise<HistoryEntry[]>
  Export(): Promise<ExportData>
  Import(data: ExportData, replace: boolean): Promise<void>
}

declare global {
  interface Window {
    go?: { main?: { App?: WailsApp } }
  }
}

function app(): WailsApp {
  const a = window.go?.main?.App
  if (!a) {
    throw new Error('Wails bindings are not available')
  }
  return a
}

export const wailsBackend: Backend = {
  send(config: RequestConfig): Promise<ResponseData> {
    return app().Send(config)
  },
  listRequests(): Promise<RequestRecord[]> {
    return app().ListRequests()
  },
  getRequest(id: number): Promise<RequestRecord> {
    return app().GetRequest(id)
  },
  createRequest(draft: RequestDraft): Promise<RequestRecord> {
    return app().CreateRequest(draft)
  },
  updateRequest(record: RequestRecord): Promise<void> {
    return app().UpdateRequest(record)
  },
  deleteRequest(id: number): Promise<void> {
    return app().DeleteRequest(id)
  },
  getSettings(): Promise<Record<string, string>> {
    return app().GetSettings()
  },
  setSettings(values: Record<string, string>): Promise<void> {
    return app().SetSettings(values)
  },
  getVariables(): Promise<Record<string, string>> {
    return app().GetVariables()
  },
  setVariables(values: Record<string, string>): Promise<void> {
    return app().SetVariables(values)
  },
  setVariable(key: string, value: string): Promise<void> {
    return app().SetVariable(key, value)
  },
  listFolders(): Promise<Folder[]> {
    return app().ListFolders()
  },
  createFolder(name: string, parentId: number): Promise<Folder> {
    return app().CreateFolder(name, parentId)
  },
  updateFolder(id: number, name: string, preRequestScript: string, postResponseScript: string): Promise<void> {
    return app().UpdateFolder({
      id,
      name,
      pre_request_script: preRequestScript,
      post_response_script: postResponseScript,
      parent_id: 0,
      created_at: '',
      updated_at: '',
    })
  },
  deleteFolder(id: number): Promise<void> {
    return app().DeleteFolder(id)
  },
  listHistory(): Promise<HistoryEntry[]> {
    return app().ListHistory()
  },
  exportData(): Promise<ExportData> {
    return app().Export()
  },
  importData(data: ExportData, replace: boolean): Promise<void> {
    return app().Import(data, replace)
  },
}
