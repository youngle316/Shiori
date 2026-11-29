import { EditorState } from '@codemirror/state'
import { describe, expect, it, vi } from 'vitest'
import { createAutosave, managedRange, protectManaged } from './protect'

const doc = 'mine\n\n<!-- shiori:start 以下 -->\n> quote\n<!-- shiori:end -->\nafter'

describe('managedRange', () => {
  it('spans from the start marker to the end of the end marker', () => {
    const [from, to] = managedRange(doc)!
    expect(doc.slice(from, to)).toBe('<!-- shiori:start 以下 -->\n> quote\n<!-- shiori:end -->')
  })
  it('is null without a block', () => {
    expect(managedRange('plain')).toBeNull()
  })
})

describe('protectManaged', () => {
  const state = () => EditorState.create({ doc, extensions: protectManaged() })
  it('drops edits inside the block', () => {
    const s = state()
    const at = doc.indexOf('quote')
    expect(s.update({ changes: { from: at, to: at + 5, insert: 'other' } }).state.doc.toString()).toBe(doc)
  })
  it('drops a deletion that spans the block', () => {
    const s = state()
    expect(s.update({ changes: { from: 0, to: doc.length } }).state.doc.toString()).toContain('> quote')
  })
  it('drops a change reaching into the block whole, not just its part inside', () => {
    const s = state()
    const at = doc.indexOf('quote')
    expect(s.update({ changes: { from: at, to: doc.length, insert: 'x' } }).state.doc.toString()).toBe(doc)
  })
  it('lets typing right after the block through, when the note ends with it', () => {
    const ends = 'mine\n<!-- shiori:start x -->\n> q\n<!-- shiori:end -->'
    const s = EditorState.create({ doc: ends, extensions: protectManaged() })
    expect(s.update({ changes: { from: ends.length, insert: '\nmore' } }).state.doc.toString()).toBe(ends + '\nmore')
    expect(s.update({ changes: { from: 5, insert: 'x' } }).state.doc.toString()).toBe('mine\nx<!-- shiori:start x -->\n> q\n<!-- shiori:end -->')
  })
  it('keeps edits outside the block', () => {
    const s = state()
    const next = s.update({ changes: { from: 0, to: 4, insert: 'yours' } }).state.doc.toString()
    expect(next.startsWith('yours\n')).toBe(true)
    const end = s.update({ changes: { from: doc.length, insert: '!' } }).state.doc.toString()
    expect(end.endsWith('after!')).toBe(true)
  })
})

describe('createAutosave', () => {
  it('saves once a second after the last change, and at once on flush', async () => {
    vi.useFakeTimers()
    const save = vi.fn(async () => {})
    const a = createAutosave(save, 1000)
    a.change(); vi.advanceTimersByTime(600); a.change(); vi.advanceTimersByTime(600)
    expect(save).not.toHaveBeenCalled()
    vi.advanceTimersByTime(400)
    expect(save).toHaveBeenCalledTimes(1)
    a.change()
    await a.flush()
    expect(save).toHaveBeenCalledTimes(2)
    await a.flush()
    expect(save).toHaveBeenCalledTimes(2)
    vi.useRealTimers()
  })
})
