import { refreshSession, notifyAuthLost } from './auth-session'
export { setAuthLostHandler } from './auth-session'
import axios, {
  AxiosError,
  type AxiosInstance,
  type AxiosRequestConfig,
  type InternalAxiosRequestConfig,
} from 'axios'
import type { ApiResponse } from '@/types/api'

/**
 * Business error thrown when the envelope `code !== 0`.
 * Carries the original business code so callers can branch on it.
 */
export class ApiError extends Error {
  code: number
  constructor(code: number, message: string) {
    super(message)
    this.name = 'ApiError'
    this.code = code
  }
}

// Auth-related business codes (see docs/API接口文档.md §1.4)
const AUTH_ERROR_CODES = new Set([40100, 40102, 40103, 40104])

const instance: AxiosInstance = axios.create({
  baseURL: '/api',
  timeout: 15000,
  withCredentials: true, // send/receive HttpOnly auth cookies
})

interface RetriableConfig extends InternalAxiosRequestConfig {
  _retried?: boolean
}

instance.interceptors.response.use(
  (response) => {
    const body = response.data as ApiResponse
    // multipart/blob or non-enveloped responses pass through untouched
    if (body && typeof body === 'object' && 'code' in body) {
      if (body.code === 0) {
        return body.data
      }
      return Promise.reject(new ApiError(body.code, body.message || '请求失败'))
    }
    return response.data
  },
  async (error: AxiosError<ApiResponse>) => {
    const config = error.config as RetriableConfig | undefined
    const status = error.response?.status
    const bizCode = error.response?.data?.code

    const isAuthIssue =
      status === 401 || (bizCode !== undefined && AUTH_ERROR_CODES.has(bizCode))
    const isRefreshCall = config?.url?.includes('/auth/refresh')
    // 登录接口的 401 是“凭据错误”而非“会话失效”，不属于认证恢复流程
    const isLoginCall = config?.url?.includes('/auth/login')

    // try one transparent refresh + retry on auth failure
    if (isAuthIssue && !isLoginCall && config && !config._retried && !isRefreshCall) {
      config._retried = true
      try {
        await refreshSession()
        return instance(config)
      } catch {
        notifyAuthLost()
        return Promise.reject(new ApiError(40100, '登录已失效，请重新登录'))
      }
    }

    if (isAuthIssue && isRefreshCall) {
      notifyAuthLost()
    }

    const message =
      error.response?.data?.message || error.message || '网络异常，请稍后重试'
    return Promise.reject(new ApiError(bizCode ?? -1, message))
  },
)

/**
 * Thin typed wrappers. The response interceptor already unwraps `data`,
 * so these resolve directly to the payload type `T`.
 */
export const http = {
  get<T>(url: string, config?: AxiosRequestConfig): Promise<T> {
    return instance.get(url, config) as unknown as Promise<T>
  },
  post<T>(url: string, data?: unknown, config?: AxiosRequestConfig): Promise<T> {
    return instance.post(url, data, config) as unknown as Promise<T>
  },
  put<T>(url: string, data?: unknown, config?: AxiosRequestConfig): Promise<T> {
    return instance.put(url, data, config) as unknown as Promise<T>
  },
  delete<T>(url: string, config?: AxiosRequestConfig): Promise<T> {
    return instance.delete(url, config) as unknown as Promise<T>
  },
}

export default instance
