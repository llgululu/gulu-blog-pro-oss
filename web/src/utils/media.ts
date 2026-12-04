import type { UploadPolicy } from '../types/upload'

/** Supported media and defaults; actual limits come from the server policy. */
export const IMAGE_MAX_SIZE_MB = 5
export const VIDEO_MAX_SIZE_MB = 100
export const IMAGE_FORMATS = ['jpg', 'jpeg', 'png', 'gif', 'webp']
export const VIDEO_FORMATS = ['mp4', 'webm']
export const VIDEO_ACCEPT = '.mp4,.webm,video/mp4,video/webm'
export const MEDIA_ACCEPT = '.jpg,.jpeg,.png,.gif,.webp,.mp4,.webm'
export function isVideoFormat(format: string): boolean { return VIDEO_FORMATS.includes(format.toLowerCase().replace(/^\./, '')) }
export function isVideoFile(file: File): boolean { return isVideoFormat(file.name.split('.').pop() || '') }
export function mediaValidationError(file: File, policy?: UploadPolicy): string {
  const ext = file.name.split('.').pop()?.toLowerCase() || ''
  if (![...IMAGE_FORMATS, ...VIDEO_FORMATS].includes(ext)) return '请选择 JPG、PNG、GIF、WebP 图片或 MP4、WebM 视频'
  if (!file.size) return '文件不能为空'
  if (!policy) return '' // Synchronous pick/drop checks must not impose stale defaults.
  if (!isVideoFormat(ext) && !policy.image_formats.includes(ext)) return '该图片格式未在上传设置中启用'
  const limit = isVideoFormat(ext) ? policy.video_max_size : policy.image_max_size
  return file.size > limit ? `${isVideoFormat(ext) ? '视频' : '图片'}大小不能超过 ${uploadLimitMB(limit)}MB` : ''
}
export function isSafeVideoURL(source: string): boolean {
  if (!source || /[\s\\\u0000-\u001f\u007f]/.test(source)) return false
  if (source.startsWith('/') && !source.startsWith('//')) return true
  if (!/^https?:\/\//i.test(source)) return false
  try { const url = new URL(source); return !!url.hostname && !url.username && !url.password } catch { return false }
}
export function videoMarkdown(source: string): string {
  if (!isSafeVideoURL(source)) throw new Error('请输入有效的 HTTP、HTTPS 视频直链或本站文件路径')
  return '\n```video\n' + source + '\n```\n'
}
export function absoluteMediaURL(source: string): string { return new URL(source, window.location.origin).href }

export function uploadLimitMB(bytes: number): string { return String(Math.round(bytes / 1048576 * 100) / 100) }
export function validUploadSizeMB(value: number): boolean {
  return Number.isInteger(value) && value > 0 && Number.isSafeInteger(value * 1048576)
}
