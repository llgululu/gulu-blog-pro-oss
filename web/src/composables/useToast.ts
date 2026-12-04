import { reactive } from 'vue'

export type ToastType = 'success' | 'error' | 'warning' | 'info'

export interface ToastItem {
  id: number
  type: ToastType
  message: string
}

// module-level singleton queue shared across all callers
const toasts = reactive<ToastItem[]>([])
let seq = 0

function push(type: ToastType, message: string, duration = 3000) {
  const id = ++seq
  toasts.push({ id, type, message })
  window.setTimeout(() => remove(id), duration)
}

function remove(id: number) {
  const i = toasts.findIndex((t) => t.id === id)
  if (i !== -1) toasts.splice(i, 1)
}

export function useToast() {
  return {
    toasts,
    remove,
    show: (message: string, type: ToastType = 'info', duration?: number) =>
      push(type, message, duration),
    success: (message: string, duration?: number) => push('success', message, duration),
    error: (message: string, duration?: number) => push('error', message, duration),
    warning: (message: string, duration?: number) => push('warning', message, duration),
    info: (message: string, duration?: number) => push('info', message, duration),
  }
}
