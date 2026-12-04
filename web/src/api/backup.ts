import instance from '@/utils/request'

export interface BackupStatus {
  storage_type: string
  upload_dir: string
  collections: string[]
}

export interface RestoreResult {
  collections_restored: number
  documents_restored: number
  files_restored: number
  errors: string[]
}

export function getBackupStatus() {
  return instance.get('/admin/backup/status').then(res => res.data as BackupStatus)
}

export async function createBackup(options: {
  include_uploads: boolean
  include_analytics: boolean
}) {
  const res = await instance.post('/admin/backup/create', options, {
    responseType: 'blob',
    timeout: 300000,
  })
  return res as unknown as Blob
}

export async function restoreBackup(file: File, mode: 'merge' | 'replace'): Promise<RestoreResult> {
  const form = new FormData()
  form.append('file', file)
  const res = await instance.post(`/admin/backup/restore?mode=${mode}`, form, {
    headers: { 'Content-Type': 'multipart/form-data' },
    timeout: 600000,
  })
  return res as unknown as RestoreResult
}
