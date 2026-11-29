import { describe, expect, it } from 'vitest'
import { contains, previewMarkdown, splitHighlights } from './preview'

describe('previewMarkdown', () => {
  it('never lets HTML of the note through as markup', () => {
    expect(previewMarkdown('<img src=x onerror=alert(1)>')).toBe('<img src=x onerror=alert(1)>')
  })
  it('drops the markers Shiori keeps in book notes', () => {
    expect(previewMarkdown('x\n<!-- shiori:start 以下 -->\n> q\n<!-- shiori:end -->\n')).toBe('x\n\n> q\n\n')
  })
})

describe('contains', () => {
  it('is true only for a rect fully inside', () => {
    const s = { x: 0, y: 0, w: 100, h: 100 }
    expect(contains(s, { x: 10, y: 10, w: 50, h: 50 })).toBe(true)
    expect(contains(s, { x: 60, y: 10, w: 50, h: 50 })).toBe(false)
  })
})

describe('splitHighlights', () => {
  it('splits Octarine highlights out of text', () => {
    expect(splitHighlights('a ~🟠important~ b ~🟠x~')).toEqual([
      { text: 'a ', mark: false }, { text: 'important', mark: true }, { text: ' b ', mark: false }, { text: 'x', mark: true },
    ])
  })
  it('leaves text without highlights whole', () => {
    expect(splitHighlights('plain ~ text')).toEqual([{ text: 'plain ~ text', mark: false }])
  })
})
