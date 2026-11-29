import type { Note } from '../mygo'

/** Notes matching query (title, author, then body) inside folder and its subfolders. */
export function filterNotes(notes: Note[], query: string, folder: string | null): Note[] {
  const q = query.trim().toLowerCase()
  const inFolder = (n: Note) => folder === null || n.folder === folder || n.folder.startsWith(folder + '/')
  const scored: [Note, number][] = []
  for (const n of notes) {
    if (!inFolder(n)) continue
    if (!q) { scored.push([n, 0]); continue }
    if (n.title.toLowerCase().includes(q)) scored.push([n, 0])
    else if ((n.author ?? '').toLowerCase().includes(q)) scored.push([n, 1])
    else if (n.body.toLowerCase().includes(q)) scored.push([n, 2])
  }
  return scored.sort((a, b) => a[1] - b[1]).map(([n]) => n)
}
