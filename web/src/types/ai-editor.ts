import type { UIMessage } from 'ai'
export interface ArticleDocument { title: string; summary: string; content: string }
export type ArticleField = keyof ArticleDocument
export interface ArticleEdit { id: string; field: ArticleField; action: 'replace' | 'insert_before' | 'insert_after' | 'append' | 'replace_field'; oldText: string; instruction: string }
export interface EditProposal { summary: string; edits: ArticleEdit[] }
export interface ApprovalView { requestID: string; approvalID: string; toolCallID: string; documentHash: string; proposal: EditProposal }
export interface EditorEditEvent { requestID: string; toolCallID: string; editID: string; field: ArticleField; stage: 'start' | 'delta' | 'end' | 'pause' | 'error'; text?: string; code?: string; edit?: ArticleEdit; documentHash?: string }
export interface ContinuationView { requestID: string; id: string; toolCallID: string; edits: { edit: ArticleEdit; from: number; to: number }[]; expectedFields: Partial<ArticleDocument> }
export type ArticleAIMessage = UIMessage<unknown, { 'ai-complete': { requestID: string }; 'ai-continuation': ContinuationView; 'ai-edit': EditorEditEvent; 'ai-proposal': ApprovalView; 'ai-status': { requestID: string; text: string; field?: ArticleField } }>
export type EditorPhase = 'idle' | 'thinking' | 'preparing' | 'generating' | 'completed' | 'paused' | 'stopped' | 'failed'
export interface EditorChatRequest { documentKind?: 'article' | 'about'; action: 'message' | 'approve' | 'reject' | 'continue'; sessionID: string; articleKey: string; requestID: string; modelID: string; document: ArticleDocument; instruction: string; approvalID: string; continuationID?: string; selection: { from: number; to: number; text: string } | null }
export function resolveEdit(text: string, edit: ArticleEdit): { from: number; to: number } {
  if (edit.action === 'append') return { from: text.length, to: text.length }
  if (edit.action === 'replace_field') return { from: 0, to: text.length }
  const from = text.indexOf(edit.oldText)
  if (!edit.oldText || from < 0 || text.indexOf(edit.oldText, from + 1) !== -1) throw new Error('目标原文不存在或不唯一，请重新协商')
  const to = from + edit.oldText.length
  return edit.action === 'insert_before' ? { from, to: from } : edit.action === 'insert_after' ? { from: to, to } : { from, to }
}
