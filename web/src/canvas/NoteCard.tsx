import { NodeResizer, NodeToolbar, Position, type NodeProps } from '@xyflow/react'
import { AlertTriangle, CloudOff, ExternalLink, Layers, Pencil, X } from 'lucide-react'
import ReactMarkdown from 'react-markdown'
import remarkGfm from 'remark-gfm'
import { Button } from '../components/ui/button'
import { tr } from '../lib/i18n'
import { Whiteboard } from '../mygo'
import { useUi } from '../store/ui'
import { useWorkspace, workspace } from '../store/workspace'
import { Handles } from './Handles'
import { previewMarkdown, remarkHighlights } from './preview'
import type { BoardNode } from './SectionNode'

const plugins = [remarkGfm, remarkHighlights]

/** A note on the board: its title and its text, read from the Octarine file. */
export function NoteCard({ id, data, selected }: NodeProps<BoardNode>) {
  const path = data.node.file ?? ''
  const note = useWorkspace((s) => s.notes[path])
  const loaded = useWorkspace((s) => Object.keys(s.notes).length > 0)
  const boards = useWorkspace((s) => s.boards)
  const here = useWorkspace((s) => s.board?.id)
  const editing = useUi((s) => s.editing === path)
  const also = boards.filter((b) => b.id !== here && b.files.includes(path))
  const missing = loaded && !note
  const title = note?.title ?? path.split('/').pop()?.replace(/\.md$/i, '') ?? ''
  const edit = () => { if (note && !note.unavailable) useUi.getState().edit(path) }

  return (
    <>
      <NodeToolbar isVisible={selected} position={Position.Top} offset={8} className="flex items-center gap-0.5 rounded-lg border bg-popover p-1 text-popover-foreground shadow-md">
        <Button variant="ghost" size="icon-xs" disabled={!note || note.unavailable} title={tr('编辑', 'Edit')} aria-label={tr('编辑', 'Edit')} onClick={edit}><Pencil size={13} /></Button>
        <Button variant="ghost" size="icon-xs" disabled={!note || note.unavailable} title={tr('在 Octarine 中打开', 'Open in Octarine')} aria-label={tr('在 Octarine 中打开', 'Open in Octarine')} onClick={() => void Whiteboard.revealNote(path)}><ExternalLink size={13} /></Button>
        <Button variant="ghost" size="icon-xs" title={tr('从白板移除（笔记保留）', 'Remove from board (note stays)')} aria-label={tr('从白板移除（笔记保留）', 'Remove from board (note stays)')} onClick={() => workspace.getState().removeNodes([id])}><X size={13} /></Button>
      </NodeToolbar>
      <NodeResizer
        isVisible={selected}
        minWidth={200}
        minHeight={120}
        lineClassName="!border-transparent"
        handleClassName="!size-2.5 !rounded-sm !border-ring !bg-card"
        onResizeEnd={(_, p) => workspace.getState().patchNodes([{ id, patch: { x: p.x, y: p.y, width: p.width, height: p.height } }])}
      />
      <Handles />
      <div
        className={`flex size-full flex-col overflow-hidden rounded-xl border shadow-sm ${missing ? 'border-dashed bg-muted' : 'bg-card'} ${selected || editing ? 'ring-2 ring-ring/50' : ''}`}
        onDoubleClick={(e) => { e.stopPropagation(); edit() }}
      >
        <div className="flex shrink-0 items-start gap-2 border-b bg-muted/40 px-3 py-2">
          {note?.cover && <img src={note.cover} alt="" draggable={false} className="h-12 w-9 shrink-0 rounded-sm object-cover" />}
          <div className="min-w-0 flex-1">
            <div className="line-clamp-2 text-sm font-semibold leading-snug">{title}</div>
            <div className="truncate text-xs text-muted-foreground">{[note?.author, note?.folder].filter(Boolean).join(' · ')}</div>
          </div>
        </div>
        <div className="nowheel min-h-0 flex-1 overflow-y-auto px-3 py-2 text-[13px] leading-relaxed">
          {missing ? (
            <p className="flex items-center gap-1.5 text-muted-foreground"><AlertTriangle size={14} />{tr('笔记已不存在', 'This note no longer exists')}</p>
          ) : note?.unavailable ? (
            <p className="flex items-center gap-1.5 text-muted-foreground"><CloudOff size={14} />{tr('iCloud 还没下载这篇笔记', 'iCloud has not downloaded this note')}</p>
          ) : (
            <div className="prose-card">
              <ReactMarkdown remarkPlugins={plugins}>{previewMarkdown(note?.body ?? '')}</ReactMarkdown>
            </div>
          )}
        </div>
        {also.length > 0 && (
          <div className="flex shrink-0 items-center gap-1 border-t px-3 py-1 text-[11px] text-muted-foreground" title={also.map((b) => b.name).join('、')}>
            <Layers size={11} /><span className="truncate">{tr('也在：', 'Also on: ')}{also.map((b) => b.name).join('、')}</span>
          </div>
        )}
      </div>
    </>
  )
}
