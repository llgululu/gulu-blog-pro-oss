export interface UploadResult {
  url: string
  original_name: string
  size: number
  format: string
  width: number
  height: number
}

/** Authenticated upload limits; sizes are expressed in bytes. */
export interface UploadPolicy {
  image_max_size: number
  video_max_size: number
  image_formats: string[]
}
