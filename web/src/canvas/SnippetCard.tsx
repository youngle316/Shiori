import { NodeResizer, NodeToolbar, Position, type NodeProps } from '@xyflow/react'
import { AlertTriangle, FileText, X } from 'lucide-react'
import { Button } from '../components/ui/button'
import { tr } from '../lib/i18n'
import { stillInNote } from '../panel/blocks'
import { useUi } from '../store/ui'
import { useWorkspace, workspace } from '../store/workspace'
import { Handles } from './Handles'
import { NoteMarkdown } from './NoteMarkdown'
import type { BoardNode } from './SectionNode'

/** A passage copied from a note: its text as it was dragged, and a way back to the note. */
export function SnippetCard({ id, data, selected }: NodeProps<BoardNode>) {
  const source = data.node.source ?? ''
  const note = useWorkspace((s) => (source ? s.notes[source] : undefined))
  const loaded = useWorkspace((s) => Object.keys(s.notes).length > 0)
  const from = note?.title ?? source.split('/').pop()?.replace(/\.md$/i, '')
  const text = data.node.text ?? ''
  // The snippet keeps its text as dragged; it only tells when the note no longer has it.
  const gone = loaded && !!source && !note
  const changed = !!note && !note.unavailable && !stillInNote(text, note.body)
  const show = () => { if (source && !gone) useUi.getState().read(source) }

  return (
    <>
      <NodeToolbar isVisible={selected} position={Position.Top} offset={8} className="flex items-center gap-0.5 rounded-lg border bg-popover p-1 text-popover-foreground shadow-md">
        <Button variant="ghost" size="icon-xs" title={tr('从白板移除', 'Remove from board')} aria-label={tr('从白板移除', 'Remove from board')} onClick={() => workspace.getState().removeNodes([id])}><X size={13} /></Button>
      </NodeToolbar>
      <NodeResizer
        isVisible={selected}
        minWidth={160}
        minHeight={60}
        lineClassName="!border-transparent"
        handleClassName="!size-2.5 !rounded-sm !border-ring !bg-card"
        onResizeEnd={(_, p) => workspace.getState().patchNodes([{ id, patch: { x: p.x, y: p.y, width: p.width, height: p.height } }])}
      />
      <Handles />
      <div
        className={`flex size-full flex-col overflow-hidden rounded-xl border border-l-4 border-l-amber-400/80 bg-card shadow-sm ${selected ? 'ring-2 ring-ring/50' : ''}`}
        onDoubleClick={(e) => { e.stopPropagation(); show() }}
      >
        <div className="nowheel prose-card min-h-0 flex-1 overflow-y-auto px-3 py-2 text-[13px] leading-relaxed">
          <NoteMarkdown text={text} />
        </div>
        {gone ? (
          <div className="flex shrink-0 items-center gap-1 border-t px-3 py-1 text-[11px] text-muted-foreground">
            <AlertTriangle size={11} className="shrink-0" /><span className="truncate">{tr('原笔记已不存在', 'The note is gone')}</span>
          </div>
        ) : from && (
          <button
            type="button"
            onClick={show}
            title={changed ? tr('原文已修改，这张卡片保留的是拖过来时的文字。点开看原笔记。', 'The note changed; this card keeps the text as it was. Open the note.') : tr('在右侧打开原笔记', 'Open the note on the right')}
            className={`nodrag flex shrink-0 items-center gap-1 border-t px-3 py-1 text-left text-[11px] hover:text-foreground ${changed ? 'text-amber-600 dark:text-amber-400' : 'text-muted-foreground'}`}
          >
            {changed ? <AlertTriangle size={11} className="shrink-0" /> : <FileText size={11} className="shrink-0" />}
            <span className="truncate">{changed ? tr('原文已修改 · ', 'Changed in ') : tr('来自 ', 'From ')}{from}</span>
          </button>
        )}
      </div>
    </>
  )
}
