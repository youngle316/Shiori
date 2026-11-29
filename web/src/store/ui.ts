import { create } from 'zustand'

interface Ui {
  /** The note open in the editor panel. */
  editing: string | null
  edit(path: string | null): void
  /** Whether the new-note dialog is open, and where its card goes. */
  creating: { x: number; y: number } | null
  create(at: { x: number; y: number } | null): void
}

export const useUi = create<Ui>((set) => ({
  editing: null,
  edit: (editing) => set({ editing }),
  creating: null,
  create: (creating) => set({ creating }),
}))
