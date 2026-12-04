import { ref, watch } from 'vue'

const STORAGE_KEY = 'sidebar-collapsed'

const collapsed = ref(localStorage.getItem(STORAGE_KEY) === 'true')

watch(collapsed, (val) => {
  localStorage.setItem(STORAGE_KEY, String(val))
})

export function useSidebar() {
  function toggle() {
    collapsed.value = !collapsed.value
  }

  return { collapsed, toggle }
}
