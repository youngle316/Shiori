import { history, undo } from '@codemirror/commands'
import { EditorState } from '@codemirror/state'
import { describe, expect, it } from 'vitest'
import type { Note } from '../mygo'
import { protectManaged } from './protect'
import { createSession, type SaveState } from './session'

const book = 'mine\n\n<!-- shiori:start 以下 -->\n> quote\n<!-- shiori:end -->\n'
const note = (content: string, version = content): Note => ({ path: 'b.md', title: 'b', folder: '', body: content, content, version })

/** A session over a fake file, with an editor state the way Editor.tsx makes one. */
function setup(content = book) {
  let file = note(content)
  const saves: string[] = []
  let editor = EditorState.create({ doc: '' })
  const states: SaveState[] = []
  const errors: Array<string | null> = []
  const s = createSession({
    read: async () => file,
    save: async (text, version) => {
      if (version !== file.version) throw new Error('conflict: changed')
      saves.push(text)
      file = note(text)
      return file
    },
    show: (c) => { editor = EditorState.create({ doc: c, extensions: [history(), protectManaged()] }) },
    onState: (st) => states.push(st),
    onError: (_, lost) => errors.push(lost),
    delay: 0,
  })
  const type = (text: string) => {
    editor = editor.update({ changes: { from: 0, insert: text } }).state
    s.edited(editor.doc.toString())
  }
  return {
    s, saves, states, errors, type,
    get editor() { return editor },
    set file(c: string) { file = note(c) },
  }
}

describe('createSession', () => {
  it('shows a book note once, with a single synced block, after its own save comes back', async () => {
    const t = setup()
    await t.s.load()
    t.type('more ')
    await t.s.flush()
    expect(t.saves).toEqual(['more ' + book])
    const shown = t.editor
    await t.s.load(true) // the watcher reports the save it just made
    expect(t.editor).toBe(shown) // not replaced
    expect(t.editor.doc.toString().split('shiori:start').length - 1).toBe(1)
    await t.s.flush()
    expect(t.saves).toHaveLength(1) // and no save loop
  })

  it('replaces the text when the file changed elsewhere, block included, without a second block', async () => {
    const t = setup()
    await t.s.load()
    t.file = book.replace('> quote', '> new highlight')
    await t.s.load(true)
    expect(t.editor.doc.toString()).toBe(book.replace('> quote', '> new highlight'))
  })

  it('cannot undo a loaded note to nothing', async () => {
    const t = setup('plain note')
    await t.s.load()
    let st = t.editor
    undo({ state: st, dispatch: (tr) => { st = tr.state } })
    expect(st.doc.toString()).toBe('plain note')
  })

  it('keeps edits when the file changes while typing', async () => {
    const t = setup('a')
    await t.s.load()
    t.type('mine ')
    t.file = 'theirs'
    await t.s.load(true)
    expect(t.s.doc).toBe('mine a')
    await t.s.flush()
    expect(t.s.state).toBe('conflict')
    expect(t.saves).toEqual([])
  })

  it('saves what was typed after the editor is gone, and hands back text it could not save', async () => {
    const t = setup('a')
    await t.s.load()
    t.type('x')
    await t.s.detach()
    expect(t.saves).toEqual(['xa'])

    const u = setup('a')
    await u.s.load()
    u.type('y')
    u.file = 'theirs'
    await u.s.detach()
    expect(u.errors).toEqual(['ya'])
  })

  it('saves the last edits typed while a save is on its way', async () => {
    const t = setup('a')
    await t.s.load()
    t.type('1')
    const first = t.s.flush()
    t.type('2')
    await first
    await t.s.detach()
    expect(t.saves.at(-1)).toBe('21a')
  })
})

