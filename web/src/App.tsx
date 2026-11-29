import { ReactFlowProvider } from '@xyflow/react'
import { FolderOpen } from 'lucide-react'
import { useEffect } from 'react'
import { isMyGo } from 'mygo-runtime'
import { events, Whiteboard } from './mygo'
import { beforeClose } from './editor/session'
import { Sidebar } from './components/Sidebar'
import { Toaster } from './components/ui/sonner'
import { toast } from 'sonner'
import { tr } from './lib/i18n'
import { errorCode } from './lib/errors'
import { useWorkspace, workspace } from './store/workspace'
import { Canvas } from './canvas/Canvas'
import { Editor } from './editor/Editor'
import { NewNoteDialog } from './editor/NewNoteDialog'
import { useUi } from './store/ui'

export function App() {
  const board = useWorkspace((s) => s.board)
  const error = useWorkspace((s) => s.error)
  const editing = useUi((s) => s.editing)

  useEffect(() => {
    const ws = workspace.getState()
    void ws.loadNotes()
    void ws.loadBoards().then(() => {
      const first = workspace.getState().boards[0]
      if (first && !workspace.getState().board) void workspace.getState().openBoard(first.id)
    })
    if (!isMyGo()) return
    // Octarine (or a sync) changed notes: read the list again; cards follow it.
    const off = events.notesChanged.on(() => void workspace.getState().loadNotes())
    const save = () => void workspace.getState().flush()
    window.addEventListener('beforeunload', save)
    // The window is closing: save the board and the open note first. A
    // conflict that just came up keeps it open, to be seen.
    const offClose = events.windowClosing.on(() => void (async () => {
      const [, ...editors] = await Promise.all([
        workspace.getState().flush().catch(() => {}),
        ...[...beforeClose].map((f) => f().catch(() => true)),
      ])
      await (editors.every(Boolean) ? Whiteboard.closeWindow() : Whiteboard.keepWindow())
    })())
    return () => { off(); offClose(); window.removeEventListener('beforeunload', save) }
  }, [])

  useEffect(() => {
    if (error && errorCode(error) !== 'nofolder') toast.error(error)
  }, [error])

  if (error && errorCode(error) === 'nofolder') {
    return (
      <div className="flex h-full flex-col items-center justify-center gap-2 text-center text-sm text-muted-foreground">
        <FolderOpen className="size-8" />
        <p>{tr('先在 Shiori 的设置里选择 Octarine 笔记文件夹。', 'Choose the Octarine notes folder in Shiori’s settings first.')}</p>
      </div>
    )
  }

  return (
    <ReactFlowProvider>
      <div className="flex h-full">
        <Sidebar />
        <main className="relative min-w-0 flex-1">
          {board ? <Canvas key={board.id} /> : (
            <div className="flex h-full items-center justify-center text-sm text-muted-foreground">
              {tr('在左边新建一块白板，再把笔记拖进来。', 'Create a board on the left, then drag notes onto it.')}
            </div>
          )}
        </main>
        {editing && <Editor key={editing} path={editing} />}
      </div>
      <NewNoteDialog />
      <Toaster position="bottom-center" />
    </ReactFlowProvider>
  )
}
