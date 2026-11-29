import { create } from 'zustand'

interface Ui {
  /** Whether the new-note dialog is open, and where its card goes. */
  creating: { x: number; y: number } | null
  create(at: { x: number; y: number } | null): void
}

export const useUi = create<Ui>((set) => ({
  creating: null,
  create: (creating) => set({ creating }),
}))
