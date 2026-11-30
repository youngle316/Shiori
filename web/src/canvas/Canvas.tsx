import {
  applyEdgeChanges, applyNodeChanges, Background, BackgroundVariant, ConnectionMode, MarkerType, MiniMap, Panel, ReactFlow,
  useReactFlow, useStore, type Edge as FlowEdge, type Node as FlowNode, type OnEdgesChange, type OnNodeDrag, type OnNodesChange, type Viewport,
} from '@xyflow/react'
import { FilePlus2, Maximize, Minus, Plus, SquareDashed } from 'lucide-react'
import { useCallback, useMemo, useRef, useState, type DragEvent, type MouseEvent } from 'react'
import { SNIPPET_DRAG } from '../panel/NotePanel'
import { Button } from '../components/ui/button'
import { Separator } from '../components/ui/separator'
import { tr } from '../lib/i18n'
import { useTheme } from '../lib/theme'
import type { BoardData } from '../mygo'
import { useUi } from '../store/ui'
import { CARD_H, CARD_W, SNIPPET_W, useWorkspace, workspace, type Snippet, type XY } from '../store/workspace'
import { LabeledEdge, type LabeledEdgeType } from './LabeledEdge'
import { NoteCard } from './NoteCard'
import { contains } from './preview'
import { SectionNode, type BoardNode } from './SectionNode'
import { SnippetCard } from './SnippetCard'

const nodeTypes = { note: NoteCard, section: SectionNode, snippet: SnippetCard }
const edgeTypes = { labeled: LabeledEdge }
const FIT = { padding: 0.15, maxZoom: 1 }
const viewports = new Map<string, Viewport>()

function toNodes(b: BoardData): BoardNode[] {
  return b.nodes.map((n) => ({
    id: n.id,
    type: n.type === 'group' ? 'section' : n.type === 'text' ? 'snippet' : 'note',
    position: { x: n.x, y: n.y },
    data: { node: n },
    width: n.width,
    height: n.height,
    zIndex: n.type === 'group' ? 0 : 2,
  }))
}

function toEdges(b: BoardData): LabeledEdgeType[] {
  return b.edges.map((e) => ({
    id: e.id, source: e.fromNode, target: e.toNode, type: 'labeled', data: { label: e.label ?? '' }, zIndex: 1,
    markerEnd: { type: MarkerType.ArrowClosed, width: 16, height: 16, color: 'var(--canvas-edge)' },
  }))
}

/** Keeps React Flow's selection and measurements when the store hands over new objects. */
function keep<T extends FlowNode | FlowEdge>(prev: T[], next: T[], select?: string | null): T[] {
  const selected = new Set(prev.filter((n) => n.selected).map((n) => n.id))
  if (select) selected.add(select)
  const before = new Map(prev.map((n) => [n.id, n]))
  return next.map((n) => {
    const b = before.get(n.id)
    return { ...n, ...(b && 'measured' in b ? { measured: b.measured } : {}), ...(selected.has(n.id) ? { selected: true } : {}) }
  })
}

const rectOf = (n: FlowNode) => ({ x: n.position.x, y: n.position.y, w: n.measured?.width ?? n.width ?? 0, h: n.measured?.height ?? n.height ?? 0 })

export function Canvas() {
  const board = useWorkspace((s) => s.board)!
  const theme = useTheme()
  const rf = useReactFlow()
  const zoom = useStore((s) => s.transform[2])

  const built = useMemo(() => ({ nodes: toNodes(board), edges: toEdges(board) }), [board])
  const [nodes, setNodes] = useState(built.nodes)
  const [edges, setEdges] = useState(built.edges)
  const [synced, setSynced] = useState(built)
  const [newEdge, setNewEdge] = useState<string | null>(null)
  if (synced !== built) {
    setSynced(built)
    if (synced.nodes !== built.nodes) setNodes((p) => keep(p, built.nodes))
    setEdges((p) => keep(p, built.edges, newEdge))
    setNewEdge(null)
  }

  const onNodesChange: OnNodesChange<BoardNode> = useCallback((c) => setNodes((ns) => applyNodeChanges(c, ns)), [])
  const onEdgesChange: OnEdgesChange<LabeledEdgeType> = useCallback((c) => setEdges((es) => applyEdgeChanges(c, es)), [])

  // Dragging a section carries the cards fully inside it.
  const carried = useRef<{ start: XY; nodes: { id: string; x: number; y: number }[] } | null>(null)
  const onNodeDragStart: OnNodeDrag<BoardNode> = (_, node, dragged) => {
    const ids = new Set(dragged.map((n) => n.id))
    const sections = dragged.filter((n) => n.type === 'section').map(rectOf)
    const inner = sections.length ? nodes.filter((n) => !ids.has(n.id) && sections.some((r) => contains(r, rectOf(n)))) : []
    carried.current = { start: { ...node.position }, nodes: inner.map((n) => ({ id: n.id, ...n.position })) }
  }
  const carriedAt = (node: BoardNode) => {
    const c = carried.current
    if (!c) return new Map<string, XY>()
    const dx = node.position.x - c.start.x
    const dy = node.position.y - c.start.y
    return new Map(c.nodes.map((n) => [n.id, { x: n.x + dx, y: n.y + dy }]))
  }
  const onNodeDrag: OnNodeDrag<BoardNode> = (_, node) => {
    if (!carried.current?.nodes.length) return
    const moved = carriedAt(node)
    setNodes((ns) => ns.map((n) => (moved.has(n.id) ? { ...n, position: moved.get(n.id)! } : n)))
  }
  const onNodeDragStop: OnNodeDrag<BoardNode> = (_, node, dragged) => {
    const moved = carriedAt(node)
    for (const n of dragged) moved.set(n.id, n.position)
    carried.current = null
    workspace.getState().patchNodes([...moved].map(([id, p]) => ({ id, patch: { x: p.x, y: p.y } })))
  }

  const onDragOver = (e: DragEvent) => {
    if (!e.dataTransfer.types.includes(SNIPPET_DRAG)) return
    e.preventDefault()
    e.dataTransfer.dropEffect = 'copy'
  }
  const onDrop = (e: DragEvent) => {
    const raw = e.dataTransfer.getData(SNIPPET_DRAG)
    if (!raw) return
    e.preventDefault()
    let snippet: Snippet
    try { snippet = JSON.parse(raw) } catch { return }
    if (typeof snippet?.text !== 'string' || typeof snippet?.source !== 'string') return
    const p = rf.screenToFlowPosition({ x: e.clientX, y: e.clientY })
    const id = workspace.getState().dropSnippet(snippet, { x: p.x - SNIPPET_W / 2, y: p.y - 24 })
    if (id) setNodes((ns) => ns.map((n) => ({ ...n, selected: n.id === id })))
  }

  const center = (): XY => {
    const el = document.querySelector('.react-flow')?.getBoundingClientRect()
    return rf.screenToFlowPosition({ x: (el?.left ?? 0) + (el?.width ?? 0) / 2, y: (el?.top ?? 0) + (el?.height ?? 0) / 2 })
  }
  const newNote = (at: XY) => useUi.getState().create({ x: at.x - CARD_W / 2, y: at.y - CARD_H / 2 })
  const onDoubleClick = (e: MouseEvent) => {
    if (!(e.target as HTMLElement).classList.contains('react-flow__pane')) return
    newNote(rf.screenToFlowPosition({ x: e.clientX, y: e.clientY }))
  }

  const saved = viewports.get(board.id)
  return (
    <div className="@container size-full" onDoubleClick={onDoubleClick}>
      <ReactFlow<BoardNode, LabeledEdgeType>
        colorMode={theme}
        nodes={nodes}
        edges={edges}
        nodeTypes={nodeTypes}
        edgeTypes={edgeTypes}
        onNodesChange={onNodesChange}
        onEdgesChange={onEdgesChange}
        onNodeDragStart={onNodeDragStart}
        onNodeDrag={onNodeDrag}
        onNodeDragStop={onNodeDragStop}
        onConnect={(c) => {
          if (c.source === c.target) return
          workspace.getState().connect(c.source, c.target)
          const last = workspace.getState().board?.edges.at(-1)
          if (last) setNewEdge(last.id)
        }}
        onDelete={({ nodes: gone, edges: cut }) => {
          if (cut.length) workspace.getState().removeEdges(cut.map((e) => e.id))
          if (gone.length) workspace.getState().removeNodes(gone.map((n) => n.id))
        }}
        onMoveEnd={(_, vp) => viewports.set(board.id, vp)}
        onDragOver={onDragOver}
        onDrop={onDrop}
        connectionMode={ConnectionMode.Loose}
        connectionRadius={28}
        defaultViewport={saved}
        fitView={!saved}
        fitViewOptions={FIT}
        minZoom={0.15}
        maxZoom={2}
        zoomOnDoubleClick={false}
        panOnScroll
        panOnDrag={[1, 2]}
        selectionOnDrag
        elevateNodesOnSelect={false}
        deleteKeyCode={['Backspace', 'Delete']}
        multiSelectionKeyCode={['Meta', 'Shift']}
        proOptions={{ hideAttribution: true }}
      >
        <Background variant={BackgroundVariant.Dots} gap={22} size={1.2} />
        <MiniMap position="bottom-right" pannable zoomable nodeColor={(n) => (n.type === 'section' ? 'var(--border)' : 'var(--ring)')} style={{ width: 150, height: 96 }} className="hidden !rounded-lg !border !border-border @min-[560px]:block" />
        <Panel position="top-left" className="!top-1/2 !my-0 -translate-y-1/2 rounded-xl border bg-popover/95 p-1 text-popover-foreground shadow-md backdrop-blur">
          <div role="toolbar" aria-orientation="vertical" className="flex flex-col items-center gap-0.5">
            <Button variant="ghost" size="icon-lg" title={tr('新建笔记（或双击空白处）', 'New note (or double-click the board)')} aria-label={tr('新建笔记', 'New note')} onClick={() => newNote(center())}>
              <FilePlus2 size={15} />
            </Button>
            <Button variant="ghost" size="icon-lg" title={tr('新建分区', 'New section')} aria-label={tr('新建分区', 'New section')} onClick={() => { const c = center(); workspace.getState().addSection({ x: c.x - 360, y: c.y - 240 }) }}>
              <SquareDashed size={15} />
            </Button>
            <Separator className="my-1" />
            <Button variant="ghost" size="icon-lg" title={tr('缩小', 'Zoom out')} aria-label={tr('缩小', 'Zoom out')} disabled={zoom <= 0.15} onClick={() => rf.zoomOut({ duration: 200 })}><Minus size={15} /></Button>
            <Button variant="ghost" size="icon-lg" title={tr('显示全部', 'Fit all')} aria-label={tr('显示全部', 'Fit all')} onClick={() => rf.fitView({ ...FIT, duration: 300 })}><Maximize size={15} /></Button>
            <Button variant="ghost" size="icon-lg" title={tr('放大', 'Zoom in')} aria-label={tr('放大', 'Zoom in')} disabled={zoom >= 2} onClick={() => rf.zoomIn({ duration: 200 })}><Plus size={15} /></Button>
          </div>
        </Panel>
      </ReactFlow>
    </div>
  )
}
