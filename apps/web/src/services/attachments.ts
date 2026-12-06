import { attachmentSchema } from './schemas'
import { request, requestVoid } from './http'

export const ACCEPTED_FILES =
  '.pdf,.docx,.txt,.md,.markdown,.csv,.tsv,.json,.jsonl,.yaml,.yml,.xml,.html,.htm,.log,.ini,.toml,.sql,.py,.js,.mjs,.ts,.tsx,.jsx,.go,.rs,.java,.c,.h,.cpp,.hpp,.cs,.css,.sh,.ps1,.bat,.rb,.php,.kt,.swift,.r,.tex,.rst,.sgy,.segy'

export const MAX_FILE_BYTES = 90 * 1024 * 1024
export const MAX_SEISMIC_BYTES = 1024 * 1024 * 1024

export const maxBytesFor = (name: string) => (/\.se?gy$/i.test(name) ? MAX_SEISMIC_BYTES : MAX_FILE_BYTES)

export function uploadAttachment(file: File) {
  const body = new FormData()
  body.append('file', file, file.name)
  return request('/attachments', attachmentSchema, { method: 'POST', body })
}

export const getAttachment = (id: number) => request(`/attachments/${id}`, attachmentSchema)

export const deleteAttachment = (id: number) => requestVoid(`/attachments/${id}`, { method: 'DELETE' })
