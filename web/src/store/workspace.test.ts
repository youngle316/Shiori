import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { BoardData, Summary } from '../mygo'
import { createWorkspace, snippetHeight, type Api } from './workspace'

function fakeApi() {
  const boards: Record<string, BoardData> = {}
  let n = 0
  const api: Api = {
    notes: vi.fn(async () => []),
    folders: vi.fn(async () => []),
    boards: vi.fn(async (): Promise<Summary[]> =>
      Object.values(boards).map((b) => ({ id: b.id, name: b.name, files: b.nodes.flatMap((x) => (x.file ? [x.file] : [])), snippets: [] }))),
    board: vi.fn(async (id: string) => structuredClone(boards[id])),
    createBoard: vi.fn(async (name: string) => (boards[`b${++n}`] = { id: `b${n}`, name, nodes: [], edges: [] })),
    renameBoard: vi.fn(async (id: string, name: string) => { boards[id].name = name }),
    deleteBoard: vi.fn(async (id: string) => { delete boards[id] }),
    saveBoard: vi.fn(async (b: BoardData) => { boards[b.id] = structuredClone(b) }),
  }
  return { api, boards }
}

describe('workspace', () => {
  let f: ReturnType<typeof fakeApi>
  beforeEach(() => { f = fakeApi() })

  it('creates a board and opens it', async () => {
    const ws = createWorkspace(f.api, 0)
    await ws.getState().createBoard('读书')
    expect(ws.getState().board?.name).toBe('读书')
    expect(ws.getState().boards.map((b) => b.name)).toEqual(['读书'])
  })

  it('drops a note once per board and saves it', async () => {
    const ws = createWorkspace(f.api, 0)
    await ws.getState().createBoard('x')
    ws.getState().dropNote({ path: 'Book/a.md', wereadId: '7' }, { x: 10, y: 20 })
    ws.getState().dropNote({ path: 'Book/a.md' }, { x: 99, y: 99 })
    const nodes = ws.getState().board!.nodes
    expect(nodes).toHaveLength(1)
    expect(nodes[0]).toMatchObject({ type: 'file', file: 'Book/a.md', wereadId: '7', x: 10, y: 20 })
    await ws.getState().flush()
    expect(f.boards.b1.nodes).toHaveLength(1)
  })

  it('drops each snippet as its own text card, remembering its note', async () => {
    const ws = createWorkspace(f.api, 0)
    await ws.getState().createBoard('x')
    const a = ws.getState().dropSnippet({ text: '> quote', source: 'Book/a.md', wereadId: '7' }, { x: 10, y: 20 })
    const b = ws.getState().dropSnippet({ text: '> quote', source: 'Book/a.md' }, { x: 30, y: 40 })
    expect(a).not.toBe(b)
    const nodes = ws.getState().board!.nodes
    expect(nodes).toHaveLength(2)
    expect(nodes[0]).toMatchObject({ type: 'text', text: '> quote', source: 'Book/a.md', wereadId: '7', x: 10, y: 20 })
    expect(nodes[0].file).toBeUndefined()
    await ws.getState().flush()
    expect(f.boards.b1.nodes).toHaveLength(2)
  })

  it('removes a card with its edges, keeping the note', async () => {
    const ws = createWorkspace(f.api, 0)
    await ws.getState().createBoard('x')
    ws.getState().dropNote({ path: 'a.md' }, { x: 0, y: 0 })
    ws.getState().dropNote({ path: 'b.md' }, { x: 0, y: 0 })
    const [a, b] = ws.getState().board!.nodes
    ws.getState().connect(a.id, b.id)
    ws.getState().removeNodes([a.id])
    expect(ws.getState().board!.nodes.map((x) => x.file)).toEqual(['b.md'])
    expect(ws.getState().board!.edges).toEqual([])
  })

  it('tells which boards hold a note', async () => {
    const ws = createWorkspace(f.api, 0)
    await ws.getState().createBoard('one')
    ws.getState().dropNote({ path: 'a.md' }, { x: 0, y: 0 })
    await ws.getState().flush()
    await ws.getState().createBoard('two')
    expect(ws.getState().boardsOf('a.md').map((b) => b.name)).toEqual(['one'])
  })

  it('deletes a board and opens another', async () => {
    const ws = createWorkspace(f.api, 0)
    await ws.getState().createBoard('one')
    await ws.getState().createBoard('two')
    await ws.getState().deleteBoard('b2')
    expect(ws.getState().boards.map((b) => b.id)).toEqual(['b1'])
    expect(ws.getState().board?.id).toBe('b1')
  })
})

describe('workspace edits', () => {
  it('moves and resizes nodes, rounding to whole pixels', async () => {
    const { api } = fakeApi()
    const ws = createWorkspace(api, 0)
    await ws.getState().createBoard('x')
    const id = ws.getState().dropNote({ path: 'a.md' }, { x: 0, y: 0 })
    ws.getState().patchNodes([{ id, patch: { x: 10.6, y: -3.2, width: 401.4 } }])
    expect(ws.getState().board!.nodes[0]).toMatchObject({ x: 11, y: -3, width: 401 })
  })

  it('labels and removes edges', async () => {
    const { api } = fakeApi()
    const ws = createWorkspace(api, 0)
    await ws.getState().createBoard('x')
    const a = ws.getState().dropNote({ path: 'a.md' }, { x: 0, y: 0 })
    const b = ws.getState().dropNote({ path: 'b.md' }, { x: 0, y: 0 })
    ws.getState().connect(a, b)
    const e = ws.getState().board!.edges[0].id
    ws.getState().setEdgeLabel(e, '  支持 ')
    expect(ws.getState().board!.edges[0].label).toBe('支持')
    ws.getState().removeEdges([e])
    expect(ws.getState().board!.edges).toEqual([])
  })
})

describe('snippetHeight', () => {
  it('grows with the text and stays within bounds', () => {
    expect(snippetHeight('short')).toBe(80)
    expect(snippetHeight('中'.repeat(60))).toBeGreaterThan(snippetHeight('a'.repeat(60)))
    expect(snippetHeight('line\n'.repeat(100))).toBe(360)
  })
})
