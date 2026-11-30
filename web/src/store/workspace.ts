import { useStore } from 'zustand'
import { createStore, type StoreApi } from 'zustand/vanilla'
import { Whiteboard, type BoardData, type Edge, type Node, type Note, type Summary } from '../mygo'

/** What the workspace needs from Go; tests pass a fake. */
type Fn<K extends keyof typeof Whiteboard> = (...args: Parameters<(typeof Whiteboard)[K]>) => ReturnType<(typeof Whiteboard)[K]>
export type Api = { [K in 'notes' | 'folders' | 'boards' | 'board' | 'createBoard' | 'renameBoard' | 'deleteBoard' | 'saveBoard']: Fn<K> }

export const CARD_W = 320
export const CARD_H = 240

export interface XY { x: number; y: number }

/** A passage dragged from the note panel: its Markdown and the note it came from. */
export interface Snippet { text: string; source: string; wereadId?: string }

export const SNIPPET_W = 300

/** A snippet card tall enough for its text, roughly: wide characters take two places. */
export function snippetHeight(text: string): number {
  const perLine = 34 // narrow characters across the card's text width
  const lines = text.split('\n').reduce((sum, line) => {
    const width = [...line].reduce((w, ch) => w + (ch.charCodeAt(0) > 0x2e7f ? 2 : 1), 0)
    return sum + Math.max(1, Math.ceil(width / perLine))
  }, 0)
  return Math.min(360, Math.max(80, 48 + lines * 21))
}

export interface Workspace {
  notes: Record<string, Note>
  folders: string[]
  boards: Summary[]
  board: BoardData | null
  error: string | null
  loadNotes(): Promise<void>
  loadBoards(): Promise<void>
  openBoard(id: string): Promise<void>
  createBoard(name: string): Promise<void>
  renameBoard(id: string, name: string): Promise<void>
  deleteBoard(id: string): Promise<void>
  /** Changes the open board and saves it a moment later. */
  update(fn: (b: BoardData) => BoardData): void
  dropNote(note: Pick<Note, 'path' | 'wereadId'>, at: XY): string
  /** Puts a passage of a note on the board as its own card; the same passage may go on twice. */
  dropSnippet(snippet: Snippet, at: XY): string
  addSection(at: XY): void
  connect(from: string, to: string, fromSide?: string, toSide?: string): void
  removeNodes(ids: string[]): void
  patchNodes(changes: { id: string; patch: Partial<Node> }[]): void
  setEdgeLabel(id: string, label: string): void
  removeEdges(ids: string[]): void
  boardsOf(path: string): Summary[]
  /** Shows a note as it now is on disk, after the editor saved it. */
  putNote(note: Note): void
  /** Saves the open board now, if it has unsaved changes. */
  flush(): Promise<void>
}

const uid = () => crypto.randomUUID().slice(0, 8)

export function createWorkspace(api: Api, delay = 600): StoreApi<Workspace> {
  let timer: ReturnType<typeof setTimeout> | null = null
  let dirty: BoardData | null = null
  let saving: Promise<void> = Promise.resolve()

  const fail = (e: unknown) => store.setState({ error: e instanceof Error ? e.message : String(e) })

  const save = () => {
    timer = null
    const b = dirty
    dirty = null
    if (!b) return saving
    saving = saving.then(() => api.saveBoard(b)).then(
      () => {
        // Keep the list's notes in step, for "also on".
        const files = b.nodes.flatMap((n) => (n.type === 'file' && n.file ? [n.file] : []))
        const snippets = b.nodes.flatMap((n) => (n.type === 'text' && n.source ? [{ source: n.source, text: n.text ?? '' }] : []))
        store.setState((s) => ({ boards: s.boards.map((x) => (x.id === b.id ? { ...x, files, snippets } : x)) }))
      },
      fail,
    )
    return saving
  }

  const store = createStore<Workspace>((set, get) => ({
    notes: {},
    folders: [],
    boards: [],
    board: null,
    error: null,

    async loadNotes() {
      try {
        const [notes, folders] = await Promise.all([api.notes(), api.folders()])
        set({ notes: Object.fromEntries((notes ?? []).map((n) => [n.path, n])), folders: folders ?? [], error: null })
      } catch (e) { fail(e) }
    },

    async loadBoards() {
      try { set({ boards: (await api.boards()) ?? [] }) } catch (e) { fail(e) }
    },

    async openBoard(id) {
      await get().flush()
      try { set({ board: await api.board(id) }) } catch (e) { fail(e) }
    },

    async createBoard(name) {
      await get().flush()
      try {
        const b = await api.createBoard(name)
        set({ board: b })
        await get().loadBoards()
      } catch (e) { fail(e) }
    },

    async renameBoard(id, name) {
      try {
        await get().flush()
        await api.renameBoard(id, name)
        set((s) => ({ board: s.board?.id === id ? { ...s.board, name } : s.board }))
        await get().loadBoards()
      } catch (e) { fail(e) }
    },

    async deleteBoard(id) {
      try {
        if (get().board?.id === id) { dirty = null; set({ board: null }) }
        await api.deleteBoard(id)
        await get().loadBoards()
        const next = get().boards[0]
        if (!get().board && next) await get().openBoard(next.id)
      } catch (e) { fail(e) }
    },

    update(fn) {
      const b = get().board
      if (!b) return
      const next = fn(b)
      set({ board: next })
      dirty = next
      if (timer) clearTimeout(timer)
      if (delay > 0) timer = setTimeout(save, delay)
    },

    dropNote(note, at) {
      const b = get().board
      const have = b?.nodes.find((n) => n.type === 'file' && n.file === note.path)
      if (!b || have) return have?.id ?? ''
      const node: Node = { id: uid(), type: 'file', file: note.path, x: at.x, y: at.y, width: CARD_W, height: CARD_H }
      if (note.wereadId) node.wereadId = note.wereadId
      get().update((b) => ({ ...b, nodes: [...b.nodes, node] }))
      return node.id
    },

    dropSnippet(snippet, at) {
      if (!get().board || !snippet.text.trim()) return ''
      const node: Node = { id: uid(), type: 'text', text: snippet.text, source: snippet.source, x: at.x, y: at.y, width: SNIPPET_W, height: snippetHeight(snippet.text) }
      if (snippet.wereadId) node.wereadId = snippet.wereadId
      get().update((b) => ({ ...b, nodes: [...b.nodes, node] }))
      return node.id
    },

    addSection(at) {
      const node: Node = { id: uid(), type: 'group', label: '', x: at.x, y: at.y, width: 720, height: 480 }
      // Sections go first, so cards draw above them.
      get().update((b) => ({ ...b, nodes: [node, ...b.nodes] }))
    },

    connect(from, to, fromSide, toSide) {
      if (from === to) return
      const e: Edge = { id: uid(), fromNode: from, toNode: to }
      if (fromSide) e.fromSide = fromSide
      if (toSide) e.toSide = toSide
      get().update((b) => ({ ...b, edges: [...b.edges, e] }))
    },

    removeNodes(ids) {
      const gone = new Set(ids)
      get().update((b) => ({
        ...b,
        nodes: b.nodes.filter((n) => !gone.has(n.id)),
        edges: b.edges.filter((e) => !gone.has(e.fromNode) && !gone.has(e.toNode)),
      }))
    },

    patchNodes(changes) {
      const by = new Map(changes.map((c) => [c.id, c.patch]))
      const round = (p: Partial<Node>) => Object.fromEntries(
        Object.entries(p).map(([k, v]) => [k, typeof v === 'number' ? Math.round(v) : v]))
      get().update((b) => ({ ...b, nodes: b.nodes.map((n) => (by.has(n.id) ? { ...n, ...round(by.get(n.id)!) } : n)) }))
    },

    setEdgeLabel(id, label) {
      get().update((b) => ({ ...b, edges: b.edges.map((e) => (e.id === id ? { ...e, label: label.trim() } : e)) }))
    },

    removeEdges(ids) {
      const gone = new Set(ids)
      get().update((b) => ({ ...b, edges: b.edges.filter((e) => !gone.has(e.id)) }))
    },

    putNote(note) {
      set((s) => ({ notes: { ...s.notes, [note.path]: { ...note, content: '' } } }))
    },

    boardsOf(path) {
      return get().boards.filter((b) => b.files.includes(path))
    },

    async flush() {
      if (timer) clearTimeout(timer)
      await save()
    },
  }))
  return store
}

export const workspace = createWorkspace(Whiteboard)
export const useWorkspace = <T,>(pick: (s: Workspace) => T) => useStore(workspace, pick)
