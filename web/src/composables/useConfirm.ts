import { reactive } from 'vue'

export interface ConfirmOptions {
  title?: string
  message: string
  confirmText?: string
  cancelText?: string
  danger?: boolean
}

interface ConfirmState extends Required<ConfirmOptions> {
  visible: boolean
  _resolve: ((ok: boolean) => void) | null
}

const state = reactive<ConfirmState>({
  visible: false,
  title: '确认操作',
  message: '',
  confirmText: '确认',
  cancelText: '取消',
  danger: false,
  _resolve: null,
})

/** Open the global confirm dialog; resolves true on confirm, false on cancel. */
function confirm(options: ConfirmOptions): Promise<boolean> {
  state.title = options.title ?? '确认操作'
  state.message = options.message
  state.confirmText = options.confirmText ?? '确认'
  state.cancelText = options.cancelText ?? '取消'
  state.danger = options.danger ?? false
  state.visible = true
  return new Promise<boolean>((resolve) => {
    state._resolve = resolve
  })
}

function settle(ok: boolean) {
  state.visible = false
  state._resolve?.(ok)
  state._resolve = null
}

export function useConfirm() {
  return {
    state,
    confirm,
    accept: () => settle(true),
    reject: () => settle(false),
  }
}
