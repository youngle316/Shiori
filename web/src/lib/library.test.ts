import { describe, expect, it } from 'vitest'
import type { Note } from '../mygo'
import { filterNotes } from './library'

const n = (path: string, body = '', author = ''): Note => ({
  path, title: path.split('/').pop()!.replace(/\.md$/, ''), folder: path.includes('/') ? path.slice(0, path.lastIndexOf('/')) : '',
  body, content: '', version: '', author,
})
const notes = [n('Book/Deep Work.md', '专注', '卡尔·纽波特'), n('Daily/2026-11-05.md', 'deep thoughts'), n('Projects/Plan.md'), n('Book/Sub/Other.md')]

describe('filterNotes', () => {
  it('matches title, author and body, ignoring case', () => {
    expect(filterNotes(notes, 'DEEP', null).map((x) => x.path)).toEqual(['Book/Deep Work.md', 'Daily/2026-11-05.md'])
    expect(filterNotes(notes, '纽波特', null).map((x) => x.path)).toEqual(['Book/Deep Work.md'])
  })
  it('keeps a folder and its subfolders', () => {
    expect(filterNotes(notes, '', 'Book').map((x) => x.path)).toEqual(['Book/Deep Work.md', 'Book/Sub/Other.md'])
  })
  it('puts title matches before body matches', () => {
    const r = filterNotes([n('a.md', 'plan here'), n('Plan B.md')], 'plan', null)
    expect(r.map((x) => x.path)).toEqual(['Plan B.md', 'a.md'])
  })
})
