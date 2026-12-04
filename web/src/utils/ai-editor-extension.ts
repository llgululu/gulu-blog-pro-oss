import { StateEffect, StateField } from '@codemirror/state'
import { Decoration, EditorView, WidgetType, type DecorationSet } from '@codemirror/view'
export interface AIEditorDecoration { from: number; to: number; label: string }
export const setAIEditing = StateEffect.define<AIEditorDecoration | null>({ map: (value, changes) => value && ({ ...value, from: changes.mapPos(value.from), to: changes.mapPos(value.to) }) })
class AICaret extends WidgetType {
  constructor(readonly label: string) { super() }
  eq(other: AICaret) { return this.label === other.label }
  toDOM() { const el = document.createElement('span'); el.className = 'cm-ai-caret'; el.textContent = this.label; el.setAttribute('aria-hidden', 'true'); return el }
}
export const aiEditingField = StateField.define<DecorationSet>({
  create: () => Decoration.none,
  update(value, tr) {
    value = value.map(tr.changes)
    for (const effect of tr.effects) if (effect.is(setAIEditing)) {
      const state = effect.value
      if (!state) return Decoration.none
      const ranges = [Decoration.widget({ widget: new AICaret(state.label), side: 1 }).range(state.to)]
      if (state.to > state.from) ranges.push(Decoration.mark({ class: 'cm-ai-range' }).range(state.from, state.to))
      value = Decoration.set(ranges, true)
    }
    return value
  },
  provide: field => EditorView.decorations.from(field),
})
