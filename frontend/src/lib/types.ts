export type ToolOption = { value: string; label: string }

export type ToolField = {
  key: string
  label: string
  type: string
  scope?: string
  default?: unknown
  min?: number
  max?: number
  step?: number
  help?: string
  options?: ToolOption[]
}

export type ToolMeta = {
  id: string
  name: string
  description: string
  panel: string
  schema: ToolField[]
}

export type ProbeEntry = {
  issues?: string[]
  title: string
  level: number
  kind: string
  paragraphs: number
  runes?: number
  snippet: string
}

export type TocEdit = {
  index: number
  title?: string
  merge?: boolean
  level?: number
  delta?: number
}

export type ProbeResult = {
  native: boolean
  sourceKey: string
  changes: number
  title: string
  author: string
  encoding: string
  confidence: number
  bom: boolean
  fallback: boolean
  warning?: string
  chapterCount: number
  volumeCount: number
  runeCount: number
  entries: ProbeEntry[]
  publisher?: string
  language?: string
  published?: string
  identifier?: string
  intro?: string
  tags?: string
  coverBase64?: string
  coverName?: string
  format?: string
}

export type ConvertResult = {
  path?: string
  extraPaths?: string[]
  filename: string
  format?: string
  bytes: number
  dataBase64?: string
  chapterCount: number
}
