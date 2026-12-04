import { reactive } from 'vue'

const state = reactive({ open: false, src: '', alt: '' })

export function useLightbox() {
  return {
    state,
    open(src: string, alt = '') {
      state.src = src
      state.alt = alt
      state.open = true
    },
    close() {
      state.open = false
    },
  }
}
