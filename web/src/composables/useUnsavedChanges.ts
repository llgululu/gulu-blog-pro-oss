import { onBeforeUnmount, type Ref } from 'vue'
import { onBeforeRouteLeave, onBeforeRouteUpdate } from 'vue-router'
import { useConfirm } from './useConfirm'

export function useUnsavedChanges(dirty: Readonly<Ref<boolean>>, pending?: Readonly<Ref<boolean>>) {
  const { confirm } = useConfirm()
  const allowLeave = async () => {
    if (pending?.value) return false
    return !dirty.value || await confirm({ title: '离开编辑页面', message: '还有未保存的修改，离开后这些修改将不会提交。', confirmText: '离开', cancelText: '继续编辑' })
  }
  onBeforeRouteLeave(allowLeave)
  onBeforeRouteUpdate((to, from) => to.path === from.path || allowLeave())
  function unload(event: BeforeUnloadEvent) { if (dirty.value) { event.preventDefault(); event.returnValue = '' } }
  window.addEventListener('beforeunload', unload)
  onBeforeUnmount(() => window.removeEventListener('beforeunload', unload))
}
