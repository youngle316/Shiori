import { ReactFlowProvider } from '@xyflow/react'
import { FolderOpen } from 'lucide-react'
import { useEffect } from 'react'
import { isMyGo } from 'mygo-runtime'
import { events, Whiteboard } from './mygo'
import { Sidebar } from './components/Sidebar'
import { Toaster } from './components/ui/sonner'
import { toast } from 'sonner'
import { tr } from './lib/i18n'
import { errorCode } from './lib/errors'
import { useWorkspace, workspace } from './store/workspace'
import { Canvas } from './canvas/Canvas'
import { NewNoteDialog } from './editor/NewNoteDialog'
import { NotePanel } from './panel/NotePanel'

export function App() {
  const board = useWorkspace((s) => s.board)
  const error = useWorkspace((s) => s.error)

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
    // The window is closing: save the board first (a card just moved).
    const offClose = events.windowClosing.on(() => void workspace.getState().flush().catch(() => {}).then(() => Whiteboard.closeWindow()))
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
              {tr('在左边新建一块白板，再从笔记里拖段落进来。', 'Create a board on the left, then drag passages from a note onto it.')}
            </div>
          )}
        </main>
        <NotePanel />
      </div>
      <NewNoteDialog />
      <Toaster position="bottom-center" />
    </ReactFlowProvider>
  )
}
