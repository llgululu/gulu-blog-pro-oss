export interface ImageConfig {
  image_storage_type: string
  s3_endpoint: string
  s3_region: string
  s3_bucket: string
  s3_access_key: string
  s3_secret_key: string
  s3_use_path_style: string
  image_compress_enabled: string
  image_compress_quality: string
  image_compress_max_width: string
  image_compress_max_height: string
  image_compress_format: string
  image_watermark_enabled: string
  image_watermark_text: string
  image_watermark_position: string
  image_watermark_opacity: string
  image_watermark_font_size: string
}

export interface S3TestInput {
  s3_endpoint: string
  s3_region: string
  s3_bucket: string
  s3_access_key: string
  s3_secret_key: string
  s3_use_path_style: boolean
}
