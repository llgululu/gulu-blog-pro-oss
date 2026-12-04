import { http } from '@/utils/request'
import type { UploadPolicy, UploadResult } from '@/types/upload'
import type { AxiosRequestConfig } from 'axios'
import { isVideoFile, mediaValidationError } from '@/utils/media'

export function getUploadPolicy(options: Pick<AxiosRequestConfig, 'signal'> = {}) {
  return http.get<UploadPolicy>('/admin/upload-policy', options)
}

export async function uploadMedia(file: File, options: Pick<AxiosRequestConfig, 'signal' | 'onUploadProgress'> = {}) {
  const initialError = mediaValidationError(file)
  if (initialError) throw new Error(initialError)
  // Fetch fresh policy for every upload, including image-only callers.
  const policy = await getUploadPolicy({ signal: options.signal })
  const error = mediaValidationError(file, policy)
  if (error) throw new Error(error)
  const form = new FormData()
  form.append('file', file)
  return http.post<UploadResult>('/admin/upload', form, {
    timeout: 120000,
    ...options,
    headers: { 'Content-Type': 'multipart/form-data' },
  })
}

// Kept for image-only callers such as article covers and site icons.
export function uploadImage(file: File) {
  if (isVideoFile(file)) return Promise.reject(new Error('请选择图片文件'))
  return uploadMedia(file)
}
