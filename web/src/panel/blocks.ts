import remarkGfm from 'remark-gfm'
import remarkParse from 'remark-parse'
import { unified } from 'unified'
import { previewMarkdown } from '../canvas/preview'

const parser = unified().use(remarkParse).use(remarkGfm, { singleTilde: false })

/**
 * A note's text cut into the pieces the panel lets you drag: its top-level
 * blocks (a heading, a paragraph, a whole list, a quote, a code block), each
 * as written in the file. A book note's thought (💭) stays with the
 * highlight above it, which it is about.
 */
export function splitBlocks(md: string): string[] {
  const text = previewMarkdown(md)
  const tree = parser.parse(text)
  // [start, end, kind] of each passage; a thought (💭) right below a highlight joins it.
  const spans: { start: number; end: number; quote: boolean }[] = []
  for (const node of tree.children) {
    if (node.type === 'thematicBreak' || node.type === 'definition') {
      const last = spans.at(-1)
      if (last) last.quote = false
      continue
    }
    const start = node.position?.start.offset
    const end = node.position?.end.offset
    if (start === undefined || end === undefined || !text.slice(start, end).trim()) continue
    const last = spans.at(-1)
    if (last?.quote && node.type === 'paragraph' && text.slice(start, end).trimStart().startsWith('💭')) {
      last.end = end
      last.quote = false // one thought per highlight
      continue
    }
    spans.push({ start, end, quote: node.type === 'blockquote' })
  }
  return spans.map((s) => text.slice(s.start, s.end).trim())
}

const squash = (s: string) => previewMarkdown(s).replace(/\s+/g, ' ').trim()

/** Whether a snippet's text still stands in its note: the snippet keeps its text, so it can only tell. */
export function stillInNote(snippet: string, body: string): boolean {
  const s = squash(snippet)
  return s !== '' && squash(body).includes(s)
}

/**
 * The names of the boards that hold each passage of the note at path, by
 * the passage's text: a passage counts once its words stand on a board as a
 * snippet taken from this note. The open board is read live, the others as
 * last listed.
 */
export function boardsByPassage(
  path: string,
  blocks: string[],
  boards: { id: string; name: string; snippets?: { source: string; text: string }[] | null }[],
  open: { id: string; nodes: { type: string; source?: string; text?: string }[] } | null,
): string[][] {
  const where = new Map<string, Set<string>>()
  for (const b of boards) {
    const snippets = open && b.id === open.id
      ? open.nodes.flatMap((n) => (n.type === 'text' && n.source ? [{ source: n.source, text: n.text ?? '' }] : []))
      : (b.snippets ?? [])
    for (const sn of snippets) {
      if (sn.source !== path) continue
      const key = squash(sn.text)
      if (!where.has(key)) where.set(key, new Set())
      where.get(key)?.add(b.name)
    }
  }
  return blocks.map((text) => [...(where.get(squash(text)) ?? [])])
}
