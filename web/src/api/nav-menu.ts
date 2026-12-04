 import { http } from '@/utils/request'
import { trimTextFields } from '@/utils/form-text'
import type { NavMenuTreeItem, NavMenuInput, ReorderItem } from '@/types/nav-menu'

export function getNavMenus() {
  return http.get<NavMenuTreeItem[] | null>('/nav-menus').then((d) => d ?? [])
}

export function getAdminNavMenus() {
  return http.get<NavMenuTreeItem[] | null>('/admin/nav-menus').then((d) => d ?? [])
}

export function createNavMenu(data: NavMenuInput) {
  return http.post<{ id: string }>('/admin/nav-menus', trimTextFields(data, ['label', 'url', 'icon']))
}

export function updateNavMenu(id: string, data: NavMenuInput) {
  return http.put<null>(`/admin/nav-menus/${id}`, trimTextFields(data, ['label', 'url', 'icon']))
}

export function deleteNavMenu(id: string) {
  return http.delete<null>(`/admin/nav-menus/${id}`)
}

export function reorderNavMenus(items: ReorderItem[]) {
  return http.put<null>('/admin/nav-menus/reorder', { items })
}
