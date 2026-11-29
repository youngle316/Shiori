import { useEffect, useState } from 'react'
import { toast } from 'sonner'
import { Button } from '../components/ui/button'
import { Dialog, DialogContent, DialogFooter, DialogHeader, DialogTitle } from '../components/ui/dialog'
import { Input } from '../components/ui/input'
import { Label } from '../components/ui/label'
import { tr } from '../lib/i18n'
import { Whiteboard } from '../mygo'
import { useUi } from '../store/ui'
import { useWorkspace, workspace } from '../store/workspace'

const TOP = '\u0000top'

/** Asks for a title and a folder, makes the note in Octarine, and puts it on the board. */
export function NewNoteDialog() {
  const at = useUi((s) => s.creating)
  const folders = useWorkspace((s) => s.folders)
  const [title, setTitle] = useState('')
  const [folder, setFolder] = useState(TOP)
  const [busy, setBusy] = useState(false)

  useEffect(() => {
    if (!at) return
    setTitle('')
    void Whiteboard.lastFolder().then((f) => setFolder(f && folders.includes(f) ? f : TOP), () => {})
  }, [at, folders])

  const submit = async () => {
    if (!at || !title.trim()) return
    setBusy(true)
    try {
      const note = await Whiteboard.createNote(title, folder === TOP ? '' : folder)
      workspace.getState().putNote(note)
      workspace.getState().dropNote({ path: note.path }, at)
      useUi.getState().create(null)
      Whiteboard.revealNote(note.path).catch((e) => toast.error((e as Error).message))
    } catch (e) {
      toast.error((e as Error).message)
    } finally {
      setBusy(false)
    }
  }

  return (
    <Dialog open={at !== null} onOpenChange={(o) => !o && useUi.getState().create(null)}>
      <DialogContent className="sm:max-w-md" onKeyDown={(e) => e.stopPropagation()}>
        <DialogHeader><DialogTitle>{tr('新建笔记', 'New note')}</DialogTitle></DialogHeader>
        <form id="new-note" className="flex flex-col gap-3" onSubmit={(e) => { e.preventDefault(); void submit() }}>
          <div className="flex flex-col gap-1.5">
            <Label htmlFor="note-title">{tr('标题', 'Title')}</Label>
            <Input id="note-title" autoFocus value={title} onChange={(e) => setTitle(e.target.value)} placeholder={tr('笔记标题', 'Note title')} />
          </div>
          <div className="flex flex-col gap-1.5">
            <Label htmlFor="note-folder">{tr('文件夹', 'Folder')}</Label>
            <select id="note-folder" value={folder} onChange={(e) => setFolder(e.target.value)} className="h-9 rounded-md border bg-background px-2 text-sm">
              <option value={TOP}>{tr('（笔记文件夹根目录）', '(top of the notes folder)')}</option>
              {folders.map((f) => <option key={f} value={f}>{f}</option>)}
            </select>
          </div>
        </form>
        <DialogFooter>
          <Button variant="outline" onClick={() => useUi.getState().create(null)}>{tr('取消', 'Cancel')}</Button>
          <Button type="submit" form="new-note" disabled={busy || !title.trim()}>{tr('创建', 'Create')}</Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
