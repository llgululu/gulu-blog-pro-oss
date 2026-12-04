export interface LoginLog {
  id: string
  username: string
  ip: string
  location?: string
  user_agent: string
  success: boolean
  reason?: string
  created_at: string
}
