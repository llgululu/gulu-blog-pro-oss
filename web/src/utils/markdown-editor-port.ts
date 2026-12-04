import type { AIEditorDecoration } from './ai-editor-extension'
export interface MarkdownEditorPort {
  getText(): string
  getSelection(): { from: number; to: number }
  replaceRange(from: number, to: number, text: string, origin?: 'user' | 'ai'): void
  setText(text: string, origin?: 'user' | 'ai'): void
  setSelection(from: number, to: number): void
  focus(): void
  undo(): void
  redo(): void
  canUndo(): boolean
  canRedo(): boolean
  setAIState(state: AIEditorDecoration | null): void
  beginAI(): void
  endAI(): void
}
