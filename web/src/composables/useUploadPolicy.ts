import { onScopeDispose, ref, shallowRef, watch, type Ref } from 'vue'
import { getUploadPolicy } from '@/api/upload'
import type { UploadPolicy } from '@/types/upload'

/** Refresh rules whenever an upload surface opens; discard late results. */
export function useUploadPolicy(active: Readonly<Ref<boolean>>) {
  const policy = shallowRef<UploadPolicy | null>(null)
  const error = ref('')
  let version = 0
  watch(active, async open => {
    const current = ++version
    policy.value = null
    error.value = ''
    if (!open) return
    try {
      const value = await getUploadPolicy()
      if (current === version) policy.value = value
    } catch (cause) {
      if (current === version) error.value = (cause as Error).message || '读取上传限制失败'
    }
  }, { immediate: true })
  onScopeDispose(() => { version++ })
  return { policy, error }
}
