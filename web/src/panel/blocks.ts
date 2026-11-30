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
