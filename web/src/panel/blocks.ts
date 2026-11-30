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
