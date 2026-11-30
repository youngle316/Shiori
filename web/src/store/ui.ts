import { create } from 'zustand'

interface Ui {
  /** Whether the new-note dialog is open, and where its card goes. */
  creating: { x: number; y: number } | null
  create(at: { x: number; y: number } | null): void
  /** The note shown in the panel on the right, by path. */
  reading: string | null
  read(path: string | null): void
}

export const useUi = create<Ui>((set) => ({
  creating: null,
  create: (creating) => set({ creating }),
  reading: null,
  read: (reading) => set({ reading }),
}))
