import { http } from '@/utils/request'
import type { AuthUser, LoginCredentials } from '@/types/auth'

export function loginApi(credentials: LoginCredentials) {
  return http.post<AuthUser>('/auth/login', credentials)
}

export function logoutApi() {
  return http.post<null>('/auth/logout')
}

export function refreshApi() {
  return http.post<null>('/auth/refresh')
}

export function getCurrentUserApi() {
  return http.get<AuthUser>('/auth/me')
}

export function changeUsernameApi(username: string, currentPassword: string) {
  return http.put<AuthUser>('/auth/username', { username, current_password: currentPassword })
}
