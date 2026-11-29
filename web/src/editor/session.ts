import type { Note } from '../mygo'
import { errorCode } from '../lib/errors'
import { createAutosave } from './protect'

export type SaveState = 'saved' | 'unsaved' | 'saving' | 'conflict' | 'error'

export interface SessionOptions {
  read: () => Promise<Note>
  save: (content: string, version: string) => Promise<Note>
  /** Puts content in the editor in place of what it shows (a new state: no undo back to before). */
  show: (content: string) => void
  onState: (s: SaveState) => void
  onNote?: (n: Note) => void
  /** A save failed; lost is the text that was not saved when the editor is already gone. */
  onError: (e: unknown, lost: string | null) => void
  delay?: number
}

/**
 * The editing of one note, apart from the editor: what was read, what is
 * typed, and saving it. It keeps its own copy of the text, so edits are
 * still saved after the editor is gone.
 */
export function createSession(o: SessionOptions) {
  let note: Note | null = null
  let doc = ''
  let state: SaveState = 'saved'
  let detached = false
  const set = (s: SaveState) => { state = s; o.onState(s) }

  const autosave = createAutosave(async () => {
    const base = note
    if (!base || state === 'conflict') return
    const text = doc
    set('saving')
    try {
      const saved = await o.save(text, base.version)
      note = saved
      o.onNote?.(saved)
      // Typing went on while saving: save that too.
      if (doc !== saved.content) { set('unsaved'); autosave.change() } else set('saved')
    } catch (e) {
      set(errorCode(e) === 'conflict' ? 'conflict' : 'error')
      o.onError(e, detached ? doc : null)
    }
  }, o.delay)

  return {
    get state() { return state },
    get doc() { return doc },
    get note() { return note },

    /**
     * Reads the note and shows it. In the background (the file changed on
     * disk) it leaves edits alone, and the editor too when the file holds
     * what it shows, as after its own save.
     */
    async load(background = false) {
      if (!background) detached = false // shown again (React may mount twice)
      const n = await o.read()
      if (background && state !== 'saved') return n
      note = n
      o.onNote?.(n)
      if (doc !== n.content || !background) { doc = n.content; o.show(n.content) }
      set('saved')
      return n
    },

    /** The editor's text changed. */
    edited(text: string) {
      if (text === doc) return
      doc = text
      if (!note || text === note.content) return
      if (state !== 'conflict') set('unsaved')
      autosave.change()
    },

    flush: () => autosave.flush(),

    /** Drops unsaved edits: the conflict bar's "load the latest". */
    discard() { autosave.cancel(); state = 'saved'; return this.load() },

    /** The editor is gone; what is left to save is saved, and a failure reported with its text. */
    detach() { detached = true; return autosave.flush() },
  }
}

export type Session = ReturnType<typeof createSession>

/**
 * What each open editor does when the window closes: saves, and answers
 * whether the window may close. It may not while a conflict that just
 * came up is waiting on a choice.
 */
export const beforeClose = new Set<() => Promise<boolean>>()

/** Whether an editor in state before may go once flushed to state after. */
export const mayClose = (before: SaveState, after: SaveState) =>
  (after !== 'conflict' && after !== 'error') || before === after
