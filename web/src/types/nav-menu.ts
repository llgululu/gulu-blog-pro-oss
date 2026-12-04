export type NavMenuType = 'internal' | 'external' | 'anchor'

export interface NavMenuItem {
  id: string
  label: string
  type: NavMenuType
  url: string
  target: string
  parent_id: string | null
  sort_order: number
  icon: string
  created_at: string
  updated_at: string
}

export interface NavMenuTreeItem {
  id: string
  label: string
  type: NavMenuType
  url: string
  target: string
  icon: string
  sort_order: number
  children: NavMenuTreeItem[]
}

export interface NavMenuInput {
  label: string
  type: NavMenuType
  url: string
  target?: string
  parent_id?: string
  sort_order?: number
  icon?: string
}

export interface ReorderItem {
  id: string
  parent_id?: string
  sort_order: number
}
