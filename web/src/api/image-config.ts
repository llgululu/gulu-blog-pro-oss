import { http } from '@/utils/request'
import { trimTextFields } from '@/utils/form-text'
import type { ImageConfig, S3TestInput } from '@/types/image-config'

export function getImageConfig() {
  return http.get<ImageConfig>('/admin/image-config')
}

export function updateImageConfig(data: Partial<ImageConfig>) {
  return http.put<null>('/admin/image-config', trimTextFields(data, ['s3_endpoint', 's3_region', 's3_bucket']))
}

export function testS3Connection(data: S3TestInput) {
  return http.post<null>('/admin/image-config/test', trimTextFields(data, ['s3_endpoint', 's3_region', 's3_bucket']))
}
