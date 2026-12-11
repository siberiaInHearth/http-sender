export interface QueryParam {
  key: string
  value: string
  enabled: boolean
}

export interface Header {
  key: string
  value: string
  enabled: boolean
}

export interface FormField {
  key: string
  value: string
  enabled: boolean
}

export interface Body {
  type: string
  raw: string
  content_type: string
  form: FormField[]
}

export interface RequestConfig {
  method: string
  url: string
  params: QueryParam[]
  headers: Header[]
  body: Body
  folder_id?: number
  pre_request_script?: string
  post_response_script?: string
}

export interface RequestRecord {
  id: number
  name: string
  method: string
  url: string
  params: QueryParam[]
  headers: Header[]
  body: Body
  pre_request_script: string
  post_response_script: string
  folder_id: number
  created_at: string
  updated_at: string
}

export interface RequestDraft {
  name: string
  method: string
  url: string
  params: QueryParam[]
  headers: Header[]
  body: Body
  pre_request_script: string
  post_response_script: string
  folder_id: number
}

export interface HeaderKV {
  key: string
  value: string
}

export interface ResponseData {
  status: string
  status_code: number
  proto: string
  duration_ms: number
  size_bytes: number
  truncated: boolean
  body: string
  body_base64: boolean
  headers: HeaderKV[]
  error?: string
  script_error?: string
}

export interface Folder {
  id: number
  name: string
  parent_id: number
  pre_request_script: string
  post_response_script: string
  created_at: string
  updated_at: string
}

export interface HistoryEntry {
  id: number
  method: string
  url: string
  status: string
  status_code: number
  duration_ms: number
  created_at: string
}

export interface ExportRequest {
  name: string
  method: string
  url: string
  params: QueryParam[]
  headers: Header[]
  body: Body
  pre_request_script?: string
  post_response_script?: string
}

export interface ExportFolder {
  name: string
  folders?: ExportFolder[]
  requests?: ExportRequest[]
}

export interface ExportData {
  version: number
  folders: ExportFolder[]
  variables?: Record<string, string>
}
