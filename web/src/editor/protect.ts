import { EditorState, RangeSetBuilder, type Extension } from '@codemirror/state'
import { Decoration, EditorView, ViewPlugin, type DecorationSet, type ViewUpdate } from '@codemirror/view'

const START = '<!-- shiori:start'
const END = '<!-- shiori:end -->'

/** Where the part Shiori syncs from WeRead is in doc, markers included; null when there is none. */
export function managedRange(doc: string): [number, number] | null {
  const from = doc.indexOf(START)
  if (from < 0) return null
  const end = doc.indexOf(END, from)
  return [from, end < 0 ? doc.length : end + END.length]
}

const line = Decoration.line({ class: 'cm-managed' })

function decorate(view: EditorView): DecorationSet {
  const b = new RangeSetBuilder<Decoration>()
  const r = managedRange(view.state.doc.toString())
  if (r) {
    for (let pos = r[0]; pos <= r[1];) {
      const l = view.state.doc.lineAt(pos)
      b.add(l.from, l.from, line)
      pos = l.to + 1
    }
  }
  return b.finish()
}

/** Keeps the part Shiori syncs as it is, and greys it: the next sync would replace any change. */
export function protectManaged(): Extension {
  return [
    // A change that reaches into the block is dropped whole: cut in two,
    // its part outside would go through alone, a deletion without its
    // text. Typing right before or after the block is fine.
    EditorState.changeFilter.of((tr) => {
      const r = managedRange(tr.startState.doc.toString())
      if (!r) return true
      let touches = false
      tr.changes.iterChangedRanges((from, to) => {
        if (from === to ? from > r[0] && from < r[1] : from < r[1] && to > r[0]) touches = true
      })
      return !touches
    }),
    ViewPlugin.fromClass(class {
      decorations: DecorationSet
      constructor(view: EditorView) { this.decorations = decorate(view) }
      update(u: ViewUpdate) { if (u.docChanged) this.decorations = decorate(u.view) }
    }, { decorations: (v) => v.decorations }),
  ]
}

/** Calls save a moment after the last change, or at once on flush; never twice for one change. */
export function createAutosave(save: () => Promise<void>, delay = 1000) {
  let timer: ReturnType<typeof setTimeout> | null = null
  let pending = false
  let running: Promise<void> | null = null
  const run = (): Promise<void> => {
    timer = null
    if (running) return running.then(() => run())
    if (!pending) return Promise.resolve()
    pending = false
    running = save().finally(() => { running = null })
    return running
  }
  return {
    change() {
      pending = true
      if (timer) clearTimeout(timer)
      timer = setTimeout(run, delay)
    },
    flush() {
      if (timer) clearTimeout(timer)
      return run()
    },
    get pending() { return pending },
    cancel() { if (timer) clearTimeout(timer); timer = null; pending = false },
  }
}
