import { AlertTriangle, CloudOff, ExternalLink, X } from 'lucide-react'
import { useMemo, type DragEvent } from 'react'
import { toast } from 'sonner'
import { NoteMarkdown } from '../canvas/NoteMarkdown'
import { Button } from '../components/ui/button'
import { tr } from '../lib/i18n'
import { Whiteboard } from '../mygo'
import { useUi } from '../store/ui'
import { useWorkspace, type Snippet } from '../store/workspace'
import { boardsByPassage, splitBlocks } from './blocks'

/** The drag type of a passage from the note panel; its data is a JSON Snippet. */
export const SNIPPET_DRAG = 'application/x-shiori-snippet'

/** The note picked in the list, read-only, cut into passages that drag onto the board. */
export function NotePanel() {
  const path = useUi((s) => s.reading)
  const note = useWorkspace((s) => (path ? s.notes[path] : undefined))
  const loaded = useWorkspace((s) => Object.keys(s.notes).length > 0)
  const hasBoard = useWorkspace((s) => !!s.board)
  const blocks = useMemo(() => (note && !note.unavailable ? splitBlocks(note.body) : []), [note])
  const boards = useWorkspace((s) => s.boards)
  const board = useWorkspace((s) => s.board)
  const placed = useMemo(() => (path ? boardsByPassage(path, blocks, boards, board) : []), [path, blocks, boards, board])
  if (!path) return null

  const close = () => useUi.getState().read(null)
  const open = () => Whiteboard.revealNote(path).catch((e) => toast.error((e as Error).message))
  const title = note?.title ?? path.split('/').pop()?.replace(/\.md$/i, '') ?? ''
  const onDragStart = (e: DragEvent, text: string) => {
    const s: Snippet = { text, source: path, ...(note?.wereadId ? { wereadId: note.wereadId } : {}) }
    e.dataTransfer.setData(SNIPPET_DRAG, JSON.stringify(s))
    e.dataTransfer.setData('text/plain', text)
    e.dataTransfer.effectAllowed = 'copy'
  }

  return (
    <aside className="flex h-full w-[380px] shrink-0 flex-col border-l bg-background" aria-label={tr('笔记内容', 'Note')}>
      <header className="flex shrink-0 items-start gap-2 border-b px-4 py-3">
        {note?.cover && <img src={note.cover} alt="" draggable={false} className="h-12 w-9 shrink-0 rounded-sm object-cover" />}
        <div className="min-w-0 flex-1">
          <h2 className="line-clamp-2 text-sm font-semibold leading-snug">{title}</h2>
          <div className="truncate text-xs text-muted-foreground">{[note?.author, note?.folder].filter(Boolean).join(' · ')}</div>
        </div>
        <Button variant="ghost" size="icon-sm" disabled={!note || note.unavailable} title={tr('在 Octarine 中打开', 'Open in Octarine')} aria-label={tr('在 Octarine 中打开', 'Open in Octarine')} onClick={open}><ExternalLink size={14} /></Button>
        <Button variant="ghost" size="icon-sm" title={tr('关闭', 'Close')} aria-label={tr('关闭', 'Close')} onClick={close}><X size={14} /></Button>
      </header>
      {loaded && !note ? (
        <p className="flex items-center gap-1.5 p-4 text-sm text-muted-foreground"><AlertTriangle size={14} />{tr('笔记已不存在', 'This note no longer exists')}</p>
      ) : note?.unavailable ? (
        <p className="flex items-center gap-1.5 p-4 text-sm text-muted-foreground"><CloudOff size={14} />{tr('iCloud 还没下载这篇笔记', 'iCloud has not downloaded this note')}</p>
      ) : (
        <div className="min-h-0 flex-1 overflow-y-auto px-2 py-3">
          {blocks.length === 0 && note && <p className="px-2 text-sm text-muted-foreground">{tr('这篇笔记是空的', 'This note is empty')}</p>}
          {blocks.map((text, i) => {
            const on = placed[i] ?? []
            return (
              <div
                // biome-ignore lint/suspicious/noArrayIndexKey: passages have no ids; the list is rebuilt per note
                key={i}
                data-testid="passage"
                data-placed={on.length > 0 ? 'true' : undefined}
                draggable={hasBoard}
                onDragStart={(e) => onDragStart(e, text)}
                title={on.length > 0 ? tr(`已在白板：${on.join('、')}`, `On ${on.length > 1 ? 'boards' : 'board'}: ${on.join(', ')}`) : undefined}
                className={`relative rounded-md border-l-2 py-1 pr-2 pl-2.5 ${
                  on.length > 0 ? 'border-amber-400 bg-amber-50 dark:bg-amber-400/10' : 'border-transparent'
                } ${hasBoard ? 'cursor-grab active:cursor-grabbing hover:bg-muted/60' : ''} ${on.length > 0 && hasBoard ? 'hover:bg-amber-100 dark:hover:bg-amber-400/20' : ''}`}
              >
                <div className="prose-card min-w-0 text-[13px] leading-relaxed">
                  <NoteMarkdown text={text} />
                </div>
              </div>
            )
          })}
        </div>
      )}
    </aside>
  )
}
