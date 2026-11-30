import remarkGfm from 'remark-gfm'
import remarkParse from 'remark-parse'
import { unified } from 'unified'
import { previewMarkdown } from '../canvas/preview'

const parser = unified().use(remarkParse).use(remarkGfm, { singleTilde: false })

/**
 * A note's text cut into the pieces the panel lets you drag: its top-level
 * blocks (a heading, a paragraph, a whole list, a quote, a code block), each
 * as written in the file.
 */
export function splitBlocks(md: string): string[] {
  const text = previewMarkdown(md)
  const tree = parser.parse(text)
  return tree.children.flatMap((node) => {
    if (node.type === 'thematicBreak' || node.type === 'definition') return []
    const start = node.position?.start.offset
    const end = node.position?.end.offset
    if (start === undefined || end === undefined) return []
    const block = text.slice(start, end).trim()
    return block ? [block] : []
  })
}

const squash = (s: string) => previewMarkdown(s).replace(/\s+/g, ' ').trim()

/** Whether a snippet's text still stands in its note: the snippet keeps its text, so it can only tell. */
export function stillInNote(snippet: string, body: string): boolean {
  const s = squash(snippet)
  return s !== '' && squash(body).includes(s)
}
