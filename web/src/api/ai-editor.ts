import { DefaultChatTransport } from 'ai'
import { refreshSession, notifyAuthLost } from '@/utils/auth-session'
import type { ArticleAIMessage } from '@/types/ai-editor'
export function createArticleAITransport(options: { endpoint: string; onAuthLost: () => void }) {
  return new DefaultChatTransport<ArticleAIMessage>({
    api: options.endpoint,
    credentials: 'include',
    prepareSendMessagesRequest: ({ body }) => ({ body: body ?? {} }),
    async fetch(input, init) {
      let response = await fetch(input, init)
      // HTTP 401 is pre-stream. Once streaming, the SDK never retries mutations.
      if (response.status === 401 && !init?.signal?.aborted) {
        await response.body?.cancel()
        await refreshSession(); init?.signal?.throwIfAborted()
        response = await fetch(input, init)
        if (response.status === 401) { notifyAuthLost(); options.onAuthLost() }
      }
      if (!response.ok) {
        const body = await response.json().catch(() => null)
        throw new Error(body?.message || `AI 请求失败 (${response.status})`)
      }
      return response
    },
  })
}
