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

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(path, {
    headers: { 'Content-Type': 'application/json' },
    ...init,
  })
  if (res.status === 204) {
    return undefined as T
  }
  let data: unknown = null
  try {
    data = await res.json()
  } catch {
    // non-JSON response body; ignore
  }
  if (!res.ok) {
    const message = (data as { error?: string } | null)?.error ?? `HTTP ${res.status}`
    throw new Error(message)
  }
  return data as T
}

export const webBackend: Backend = {
  send(config: RequestConfig): Promise<ResponseData> {
    return request<ResponseData>('/api/send', {
      method: 'POST',
      body: JSON.stringify(config),
    })
  },
  listRequests(): Promise<RequestRecord[]> {
    return request<RequestRecord[]>('/api/requests')
  },
  getRequest(id: number): Promise<RequestRecord> {
    return request<RequestRecord>(`/api/requests/${id}`)
  },
  createRequest(draft: RequestDraft): Promise<RequestRecord> {
    return request<RequestRecord>('/api/requests', {
      method: 'POST',
      body: JSON.stringify(draft),
    })
  },
  updateRequest(record: RequestRecord): Promise<void> {
    return request<void>(`/api/requests/${record.id}`, {
      method: 'PUT',
      body: JSON.stringify(record),
    })
  },
  deleteRequest(id: number): Promise<void> {
    return request<void>(`/api/requests/${id}`, { method: 'DELETE' })
  },
  getSettings(): Promise<Record<string, string>> {
    return request<Record<string, string>>('/api/settings')
  },
  setSettings(values: Record<string, string>): Promise<void> {
    return request<void>('/api/settings', {
      method: 'PUT',
      body: JSON.stringify(values),
    })
  },
  getVariables(): Promise<Record<string, string>> {
    return request<Record<string, string>>('/api/variables')
  },
  setVariables(values: Record<string, string>): Promise<void> {
    return request<void>('/api/variables', {
      method: 'PUT',
      body: JSON.stringify(values),
    })
  },
  setVariable(key: string, value: string): Promise<void> {
    return request<void>(`/api/variables/${encodeURIComponent(key)}`, {
      method: 'PUT',
      body: JSON.stringify({ value }),
    })
  },
  listFolders(): Promise<Folder[]> {
    return request<Folder[]>('/api/folders')
  },
  createFolder(name: string, parentId: number): Promise<Folder> {
    return request<Folder>('/api/folders', {
      method: 'POST',
      body: JSON.stringify({ name, parent_id: parentId }),
    })
  },
  updateFolder(id: number, name: string, preRequestScript: string, postResponseScript: string): Promise<void> {
    return request<void>(`/api/folders/${id}`, {
      method: 'PUT',
      body: JSON.stringify({
        name,
        pre_request_script: preRequestScript,
        post_response_script: postResponseScript,
      }),
    })
  },
  deleteFolder(id: number): Promise<void> {
    return request<void>(`/api/folders/${id}`, { method: 'DELETE' })
  },
  listHistory(): Promise<HistoryEntry[]> {
    return request<HistoryEntry[]>('/api/history')
  },
  exportData(): Promise<ExportData> {
    return request<ExportData>('/api/export')
  },
  importData(data: ExportData, replace: boolean): Promise<void> {
    return request<void>('/api/import', {
      method: 'POST',
      body: JSON.stringify({ ...data, replace }),
    })
  },
}
