import { defaultKeymap, history, historyKeymap } from '@codemirror/commands'
import { markdown } from '@codemirror/lang-markdown'
import { HighlightStyle, syntaxHighlighting } from '@codemirror/language'
import { EditorView, keymap, placeholder } from '@codemirror/view'
import { EditorState, type Extension } from '@codemirror/state'
import { tags } from '@lezer/highlight'
import { Copy, ExternalLink, RefreshCw, X } from 'lucide-react'
import { isMyGo } from 'mygo-runtime'
import { useEffect, useRef, useState } from 'react'
import { toast } from 'sonner'
import { Button } from '../components/ui/button'
import { errorCode } from '../lib/errors'
import { tr } from '../lib/i18n'
import { events, Whiteboard } from '../mygo'
import { useUi } from '../store/ui'
import { workspace } from '../store/workspace'
import { managedRange, protectManaged } from './protect'
import { beforeClose, createSession, mayClose, type SaveState, type Session } from './session'

const styles = HighlightStyle.define([
  { tag: tags.heading1, fontSize: '1.35em', fontWeight: '600' },
  { tag: tags.heading2, fontSize: '1.2em', fontWeight: '600' },
  { tag: [tags.heading3, tags.heading4], fontWeight: '600' },
  { tag: tags.strong, fontWeight: '600' },
  { tag: tags.emphasis, fontStyle: 'italic' },
  { tag: tags.quote, color: 'var(--muted-foreground)' },
  { tag: [tags.processingInstruction, tags.meta], color: 'var(--muted-foreground)' },
  { tag: tags.link, textDecoration: 'underline' },
  { tag: tags.monospace, fontFamily: 'ui-monospace, monospace' },
])

const theme = EditorView.theme({
  '&': { height: '100%', fontSize: '14px' },
  '.cm-scroller': { fontFamily: 'var(--font-sans)', lineHeight: '1.65', padding: '12px 0' },
  '.cm-content': { padding: '0 20px', caretColor: 'var(--foreground)' },
  '&.cm-focused': { outline: 'none' },
  '.cm-managed': { backgroundColor: 'color-mix(in oklab, var(--muted) 70%, transparent)', color: 'var(--muted-foreground)' },
  '.cm-selectionBackground, &.cm-focused .cm-selectionBackground': { backgroundColor: 'color-mix(in oklab, var(--ring) 30%, transparent) !important' },
})

/** The panel that edits a note's Markdown as it is in the file, and saves it back. */
export function Editor({ path }: { path: string }) {
  const host = useRef<HTMLDivElement>(null)
  const view = useRef<EditorView | null>(null)
  const [title, setTitle] = useState(path.split('/').pop()?.replace(/\.md$/i, '') ?? '')
  const [state, setState] = useState<SaveState>('saved')
  const [managed, setManaged] = useState(false)

  const extensions = useRef<Extension[]>([])
  const session = useRef<Session | null>(null)
  if (!session.current) {
    session.current = createSession({
      read: () => Whiteboard.note(path),
      save: (content, version) => Whiteboard.saveNote(path, content, version),
      // A new state, not a change: the guard of the synced part lets it
      // through whole, and undo cannot go back to before it.
      show: (content) => {
        const v = view.current
        if (!v) return
        const at = Math.min(v.state.selection.main.head, content.length)
        v.setState(EditorState.create({ doc: content, selection: { anchor: at }, extensions: extensions.current }))
      },
      onState: setState,
      onNote: (n) => {
        workspace.getState().putNote(n)
        setTitle(n.title)
        setManaged(managedRange(n.content) !== null)
      },
      onError: (e, lost) => {
        if (lost !== null) {
          const name = path.split('/').pop()?.replace(/\.md$/i, '') ?? path
          // The editor is gone: hand the text back rather than lose it.
          toast.error(tr(`「${name}」的修改没有保存`, `Your edits to “${name}” were not saved`), {
            duration: Infinity,
            action: { label: tr('复制修改', 'Copy edits'), onClick: () => void navigator.clipboard.writeText(lost) },
          })
          return
        }
        const c = errorCode(e)
        if (c !== 'conflict') toast.error(c === 'managed' ? tr('Shiori 同步的部分不能修改', 'The part Shiori syncs cannot be edited') : (e as Error).message)
      },
    })
  }
  const s = session.current

  useEffect(() => {
    extensions.current = [
      history(),
      keymap.of([...defaultKeymap, ...historyKeymap]),
      markdown(),
      syntaxHighlighting(styles),
      EditorView.lineWrapping,
      placeholder(tr('开始写…', 'Start writing…')),
      protectManaged(),
      theme,
      EditorView.updateListener.of((u) => { if (u.docChanged) s.edited(u.state.doc.toString()) }),
    ]
    const v = new EditorView({ parent: host.current!, state: EditorState.create({ extensions: extensions.current }) })
    view.current = v
    s.load().then(() => v.focus(), (e) => {
      toast.error(errorCode(e) === 'unavailable' ? tr('iCloud 还没下载这篇笔记', 'iCloud has not downloaded this note') : (e as Error).message)
      useUi.getState().edit(null)
    })
    // The note changed on disk: take it in, unless there are edits to keep.
    const off = isMyGo() ? events.notesChanged.on((paths) => {
      if (paths.includes(path) || paths.includes('*')) s.load(true).catch(() => {})
    }) : () => {}
    const closing = async () => {
      const before = s.state
      await s.flush()
      return mayClose(before, s.state)
    }
    beforeClose.add(closing)
    return () => {
      off()
      beforeClose.delete(closing)
      view.current = null
      v.destroy()
      // Switching notes or closing the panel: what is left is still saved.
      void s.detach()
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [path])

  const close = async () => {
    const before = s.state
    await s.flush()
    // A conflict that came up just now waits on a choice; closing again drops the edits.
    if (!mayClose(before, s.state)) return
    useUi.getState().edit(null)
  }

  const copyMine = async () => {
    await navigator.clipboard.writeText(s.doc)
    toast.success(tr('已复制你的修改', 'Your edits are copied'))
  }

  const label: Record<SaveState, string> = {
    saved: tr('已保存', 'Saved'), unsaved: tr('未保存', 'Unsaved'), saving: tr('保存中…', 'Saving…'),
    conflict: tr('未保存', 'Not saved'), error: tr('保存失败', 'Not saved'),
  }

  return (
    <aside className="flex h-full w-[min(520px,45vw)] shrink-0 flex-col border-l bg-background" onKeyDown={(e) => { if (e.key === 'Escape') void close() }}>
      <header className="flex h-11 shrink-0 items-center gap-2 border-b px-3">
        <h2 className="min-w-0 flex-1 truncate text-sm font-semibold" title={path}>{title}</h2>
        <span className={`text-xs ${state === 'conflict' || state === 'error' ? 'text-destructive' : 'text-muted-foreground'}`}>{label[state]}</span>
        <Button variant="ghost" size="icon-sm" title={tr('在 Octarine 中打开', 'Open in Octarine')} aria-label={tr('在 Octarine 中打开', 'Open in Octarine')} onClick={() => void Whiteboard.revealNote(path)}><ExternalLink size={14} /></Button>
        <Button variant="ghost" size="icon-sm" title={tr('关闭（Esc）', 'Close (Esc)')} aria-label={tr('关闭', 'Close')} onClick={() => void close()}><X size={15} /></Button>
      </header>
      {state === 'conflict' && (
        <div role="alert" className="flex shrink-0 flex-col gap-2 border-b bg-destructive/10 px-4 py-3 text-sm">
          <p>{tr('这篇笔记在别处改过了（Octarine 或 Shiori 同步），你的修改没有保存，以免覆盖。', 'This note changed elsewhere (in Octarine or by a sync). Your edits were not saved, so nothing is overwritten.')}</p>
          <div className="flex gap-2">
            <Button size="sm" onClick={() => void s.discard().catch((e) => toast.error((e as Error).message))}><RefreshCw />{tr('载入最新内容', 'Load the latest')}</Button>
            <Button size="sm" variant="outline" onClick={() => void copyMine()}><Copy />{tr('复制我的修改', 'Copy my edits')}</Button>
          </div>
        </div>
      )}
      {managed && (
        <p className="shrink-0 border-b px-4 py-1.5 text-xs text-muted-foreground">{tr('灰色部分由 Shiori 从微信读书同步，不能在这里修改。', 'The grey part is synced from WeRead by Shiori and cannot be edited here.')}</p>
      )}
      <div ref={host} className="min-h-0 flex-1" />
    </aside>
  )
}
