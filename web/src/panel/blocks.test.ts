import { describe, expect, it } from 'vitest'
import { boardsByPassage, splitBlocks, stillInNote } from './blocks'

describe('splitBlocks', () => {
  it('splits a note into its top-level blocks, as written', () => {
    const md = '# Title\n\nFirst paragraph\nstill first.\n\n- a\n- b\n\n> quote\n\n```js\nconst x = 1\n\nconst y = 2\n```\n'
    expect(splitBlocks(md)).toEqual(['# Title', 'First paragraph\nstill first.', '- a\n- b', '> quote', '```js\nconst x = 1\n\nconst y = 2\n```'])
  })

  it('drops the markers Shiori keeps in book notes and empty input', () => {
    expect(splitBlocks('<!-- shiori:start id=1 -->\n\n> ~🟠highlight~\n\n<!-- shiori:end -->')).toEqual(['> ~🟠highlight~'])
    expect(splitBlocks('   \n\n')).toEqual([])
  })

  it('keeps a thought with the highlight above it, as one passage', () => {
    const md = '> derailing\n\n💭 derail\n\n> furious\n\n💭 a\n💭 b\n\nplain\n\n💭 loose thought'
    expect(splitBlocks(md)).toEqual(['> derailing\n\n💭 derail', '> furious\n\n💭 a\n💭 b', 'plain', '💭 loose thought'])
  })

  it('joins only the first thought, and none across a break', () => {
    expect(splitBlocks('> a\n\n💭 one\n\n💭 two')).toEqual(['> a\n\n💭 one', '💭 two'])
    expect(splitBlocks('> a\n\n---\n\n💭 t')).toEqual(['> a', '💭 t'])
  })

  it('drops thematic breaks, which carry nothing to drag', () => {
    expect(splitBlocks('a\n\n---\n\nb')).toEqual(['a', 'b'])
  })
})

describe('stillInNote', () => {
  it('finds a snippet in its note, ignoring how lines and spaces were rewrapped', () => {
    const body = '# T\n\n<!-- shiori:start -->\n\n> with genuine\n> concern\n\n<!-- shiori:end -->'
    expect(stillInNote('> with genuine\n> concern', body)).toBe(true)
    expect(stillInNote('> with  genuine\n>   concern', body)).toBe(true)
    expect(stillInNote('> a\n\n💭 b', '> a\n\n💭 b\n\n> c')).toBe(true)
    expect(stillInNote('> a\n\n💭 b', '> a\n\n💭 changed')).toBe(false)
  })

  it('tells when the passage was changed or removed', () => {
    expect(stillInNote('> with genuine concern', '> with real concern')).toBe(false)
    expect(stillInNote('anything', '')).toBe(false)
  })
})

describe('boardsByPassage', () => {
  const blocks = ['> derailing\n\n💭 derail', 'plain']
  it('names the boards holding each passage, from this note only, ignoring rewrapping', () => {
    const boards = [
      { id: 'a', name: 'A', snippets: [{ source: 'n.md', text: '>  derailing\n\n💭 derail' }] },
      { id: 'b', name: 'B', snippets: [{ source: 'other.md', text: 'plain' }] },
    ]
    expect(boardsByPassage('n.md', blocks, boards, null)).toEqual([['A'], []])
  })
  it('reads the open board live rather than its listed snippets', () => {
    const boards = [{ id: 'a', name: 'A', snippets: [] }]
    const open = { id: 'a', nodes: [{ type: 'text', source: 'n.md', text: 'plain' }, { type: 'file', text: '' }] }
    expect(boardsByPassage('n.md', blocks, boards, open)).toEqual([[], ['A']])
  })
})
