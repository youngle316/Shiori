import { BookOpen, Check, FileText, LayoutDashboard, MoreHorizontal, Pencil, Plus, Search, Trash2, X } from 'lucide-react'
import { useMemo, useState, type DragEvent } from 'react'
import type { Note } from '../mygo'
import { tr } from '../lib/i18n'
import { filterNotes } from '../lib/library'
import { useWorkspace, workspace } from '../store/workspace'
import { ConfirmDialog } from './ConfirmDialog'
import { Button } from './ui/button'
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuTrigger } from './ui/dropdown-menu'
import { Input } from './ui/input'

/** The drag type of a note from the library. */
export const NOTE_DRAG = 'application/x-shiori-note'

export function Sidebar() {
  return (
    <aside className="flex h-full w-72 shrink-0 flex-col border-r border-sidebar-border bg-sidebar text-sidebar-foreground">
      <Boards />
      <Library />
    </aside>
  )
}

function Boards() {
  const boards = useWorkspace((s) => s.boards)
  const open = useWorkspace((s) => s.board?.id)
  const [renaming, setRenaming] = useState<string | null>(null)
  const [deleting, setDeleting] = useState<{ id: string; name: string } | null>(null)
  return (
    <section className="flex max-h-[40%] shrink-0 flex-col border-b border-sidebar-border">
      <header className="flex h-11 shrink-0 items-center gap-2 px-4">
        <LayoutDashboard className="size-4 text-muted-foreground" />
        <h2 className="text-sm font-semibold">{tr('白板', 'Boards')}</h2>
        <Button
          variant="ghost" size="icon-sm" className="ml-auto text-muted-foreground"
          title={tr('新建白板', 'New board')} aria-label={tr('新建白板', 'New board')}
          onClick={async () => {
            await workspace.getState().createBoard(tr('未命名白板', 'Untitled board'))
            setRenaming(workspace.getState().board?.id ?? null)
          }}
        >
          <Plus className="size-4" />
        </Button>
      </header>
      <ul className="min-h-0 overflow-y-auto px-2 pb-2">
        {boards.length === 0 && <li className="px-2 py-1 text-xs text-muted-foreground">{tr('还没有白板', 'No boards yet')}</li>}
        {boards.map((b) => (
          <li key={b.id} className="group flex items-center">
            {renaming === b.id ? (
              <RenameField name={b.name} onDone={(name) => {
                setRenaming(null)
                if (name !== null && name.trim() && name !== b.name) void workspace.getState().renameBoard(b.id, name)
              }} />
            ) : (
              <button
                className={`min-w-0 flex-1 truncate rounded-md px-2 py-1.5 text-left text-sm ${open === b.id ? 'bg-sidebar-accent font-medium' : 'hover:bg-sidebar-accent/60'}`}
                onClick={() => void workspace.getState().openBoard(b.id)}
                onDoubleClick={() => setRenaming(b.id)}
              >
                {b.name || tr('未命名白板', 'Untitled board')}
              </button>
            )}
            <DropdownMenu>
              <DropdownMenuTrigger render={<Button variant="ghost" size="icon-xs" className="opacity-0 group-hover:opacity-100 aria-expanded:opacity-100" aria-label={tr('更多', 'More')} />}>
                <MoreHorizontal className="size-3.5" />
              </DropdownMenuTrigger>
              <DropdownMenuContent align="end">
                <DropdownMenuItem onClick={() => setRenaming(b.id)}><Pencil />{tr('重命名', 'Rename')}</DropdownMenuItem>
                <DropdownMenuItem variant="destructive" onClick={() => setDeleting({ id: b.id, name: b.name })}><Trash2 />{tr('删除白板', 'Delete board')}</DropdownMenuItem>
              </DropdownMenuContent>
            </DropdownMenu>
          </li>
        ))}
      </ul>
      <ConfirmDialog
        open={deleting !== null}
        onOpenChange={(o) => !o && setDeleting(null)}
        title={tr(`删除白板「${deleting?.name ?? ''}」？`, `Delete the board “${deleting?.name ?? ''}”?`)}
        description={tr('只删除这块白板的摆放和连线，笔记本身不受影响。', 'Only the layout and connections go; the notes stay as they are.')}
        confirmLabel={tr('删除', 'Delete')}
        onConfirm={() => { if (deleting) void workspace.getState().deleteBoard(deleting.id); setDeleting(null) }}
      />
    </section>
  )
}

function RenameField({ name, onDone }: { name: string; onDone: (name: string | null) => void }) {
  const [value, setValue] = useState(name)
  return (
    <form className="flex min-w-0 flex-1 items-center gap-1 py-0.5" onSubmit={(e) => { e.preventDefault(); onDone(value) }}>
      <Input autoFocus value={value} onChange={(e) => setValue(e.target.value)} onKeyDown={(e) => e.key === 'Escape' && onDone(null)} onBlur={() => onDone(value)} className="h-7 text-sm" aria-label={tr('白板名称', 'Board name')} />
      <Button type="submit" variant="ghost" size="icon-xs" aria-label={tr('完成', 'Done')}><Check className="size-3.5" /></Button>
    </form>
  )
}

function Library() {
  const notes = useWorkspace((s) => s.notes)
  const folders = useWorkspace((s) => s.folders)
  const [query, setQuery] = useState('')
  const [folder, setFolder] = useState<string | null>(null)
  const list = useMemo(() => filterNotes(Object.values(notes), query, folder), [notes, query, folder])
  const top = useMemo(() => folders.filter((f) => !f.includes('/')), [folders])
  return (
    <section className="flex min-h-0 flex-1 flex-col">
      <header className="flex h-11 shrink-0 items-center gap-2 px-4">
        <BookOpen className="size-4 text-muted-foreground" />
        <h2 className="text-sm font-semibold">{tr('笔记', 'Notes')}</h2>
        <span className="ml-auto text-xs text-muted-foreground">{list.length}</span>
      </header>
      <div className="flex flex-col gap-2 px-3 pb-2">
        <div className="relative">
          <Search className="pointer-events-none absolute left-2 top-1/2 size-3.5 -translate-y-1/2 text-muted-foreground" />
          <Input value={query} onChange={(e) => setQuery(e.target.value)} placeholder={tr('搜索笔记', 'Search notes')} aria-label={tr('搜索笔记', 'Search notes')} className="h-8 pl-7 pr-7 text-sm" />
          {query && (
            <button className="absolute right-2 top-1/2 -translate-y-1/2 text-muted-foreground" aria-label={tr('清除', 'Clear')} onClick={() => setQuery('')}><X className="size-3.5" /></button>
          )}
        </div>
        <div className="flex flex-wrap gap-1">
          <FolderChip active={folder === null} onClick={() => setFolder(null)}>{tr('全部', 'All')}</FolderChip>
          {top.map((f) => <FolderChip key={f} active={folder === f} onClick={() => setFolder(folder === f ? null : f)}>{f}</FolderChip>)}
        </div>
      </div>
      <ul className="min-h-0 flex-1 overflow-y-auto px-2 pb-4">
        {list.map((n) => <LibraryItem key={n.path} note={n} />)}
      </ul>
    </section>
  )
}

function FolderChip({ active, onClick, children }: { active: boolean; onClick: () => void; children: string }) {
  return (
    <button onClick={onClick} className={`rounded-full border px-2 py-0.5 text-xs ${active ? 'border-foreground/20 bg-foreground text-background' : 'border-border text-muted-foreground hover:text-foreground'}`}>
      {children}
    </button>
  )
}

function LibraryItem({ note }: { note: Note }) {
  const onBoard = useWorkspace((s) => s.board?.nodes.some((n) => n.file === note.path) ?? false)
  const onDragStart = (e: DragEvent) => {
    e.dataTransfer.setData(NOTE_DRAG, note.path)
    e.dataTransfer.effectAllowed = 'copy'
  }
  return (
    <li
      draggable={!note.unavailable}
      onDragStart={onDragStart}
      title={note.unavailable ? tr('iCloud 还没下载这篇笔记', 'iCloud has not downloaded this note') : tr('拖到白板上', 'Drag onto the board')}
      className={`flex cursor-grab items-start gap-2 rounded-md px-2 py-1.5 hover:bg-sidebar-accent/60 ${note.unavailable ? 'cursor-default opacity-50' : ''}`}
    >
      {note.cover ? <img src={note.cover} alt="" className="mt-0.5 h-8 w-6 shrink-0 rounded-sm object-cover" draggable={false} /> : <FileText className="mt-0.5 size-4 shrink-0 text-muted-foreground" />}
      <div className="min-w-0 flex-1">
        <div className="truncate text-sm">{note.title}</div>
        <div className="truncate text-xs text-muted-foreground">{[note.folder, note.author].filter(Boolean).join(' · ')}</div>
      </div>
      {onBoard && <Check className="mt-1 size-3.5 shrink-0 text-muted-foreground" aria-label={tr('已在白板上', 'On this board')} />}
    </li>
  )
}
