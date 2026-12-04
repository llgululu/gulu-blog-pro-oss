import { onScopeDispose } from 'vue'
import { api as viewerApi } from 'v-viewer'
import 'viewerjs/dist/viewer.css'

interface PreviewImage {
  src: string
  alt?: string
}

/** Shared ViewerJS preview; callers own the image list and its order. */
export function useImagePreview() {
  let viewer: ReturnType<typeof viewerApi> | undefined

  function close() {
    viewer?.destroy()
    viewer = undefined
  }

  function open(images: Array<string | PreviewImage>, index = 0) {
    close()
    if (!images.length) return

    viewer = viewerApi({
      images,
      options: {
        initialViewIndex: Math.max(0, Math.min(index, images.length - 1)),
        hidden() {
          viewer = undefined
        },
      },
    })
  }

  onScopeDispose(close)

  return { open, close }
}
