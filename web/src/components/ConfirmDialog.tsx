import { useRef, useState, type ReactElement } from 'react'
import { tr } from '../lib/i18n'
import { AlertDialog, AlertDialogAction, AlertDialogCancel, AlertDialogContent, AlertDialogDescription, AlertDialogFooter, AlertDialogHeader, AlertDialogTitle, AlertDialogTrigger } from './ui/alert-dialog'

export function ConfirmDialog({ children, open: controlledOpen, onOpenChange, title, description, onConfirm, fallbackFocus, confirmLabel = 'Delete' }: {
  // Omit the trigger and control `open` when the opener unmounts first, such as a menu item.
  children?: ReactElement
  open?: boolean
  onOpenChange?: (open: boolean) => void
  title: string
  description: string
  onConfirm: () => void
  fallbackFocus?: () => HTMLElement | null
  confirmLabel?: string
}) {
  const [uncontrolledOpen, setUncontrolledOpen] = useState(false)
  const open = controlledOpen ?? uncontrolledOpen
  const setOpen = onOpenChange ?? setUncontrolledOpen
  const trigger = useRef<HTMLButtonElement>(null)
  const cancel = useRef<HTMLButtonElement>(null)
  return (
    <AlertDialog open={open} onOpenChange={setOpen}>
      {children && <AlertDialogTrigger ref={trigger} render={children} onClick={(e) => e.stopPropagation()} />}
      <AlertDialogContent
        className="max-h-[calc(100dvh-2rem)] w-[calc(100%-2rem)] overflow-y-auto"
        initialFocus={cancel}
        finalFocus={() => trigger.current?.isConnected ? trigger.current : fallbackFocus?.() ?? false}
        // Portal events must not select the underlying row or reach canvas shortcuts.
        onClick={(e) => e.stopPropagation()}
        onKeyDown={(e) => e.stopPropagation()}
      >
        <AlertDialogHeader>
          <AlertDialogTitle>{title}</AlertDialogTitle>
          <AlertDialogDescription className="break-words">
            {description}
          </AlertDialogDescription>
        </AlertDialogHeader>
        <AlertDialogFooter>
          <AlertDialogCancel ref={cancel}>{tr('取消', 'Cancel')}</AlertDialogCancel>
          <AlertDialogAction variant="destructive" onClick={() => {
            setOpen(false)
            onConfirm()
          }}>{confirmLabel}</AlertDialogAction>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  )
}
