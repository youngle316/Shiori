/** A note's Markdown as a card shows it: without the markers Shiori keeps in book notes. */
export function previewMarkdown(md: string): string {
  return md.replace(/<!-- shiori:(start|end)[^>]*-->/g, '')
}

/** text split around Octarine's highlights, written ~🟠text~. */
export function splitHighlights(text: string): { text: string; mark: boolean }[] {
  const out: { text: string; mark: boolean }[] = []
  const re = /~🟠([^~\n]+)~/g
  let last = 0
  for (let m = re.exec(text); m; m = re.exec(text)) {
    if (m.index > last) out.push({ text: text.slice(last, m.index), mark: false })
    out.push({ text: m[1], mark: true })
    last = re.lastIndex
  }
  if (last < text.length || out.length === 0) out.push({ text: text.slice(last), mark: false })
  return out
}

interface MdNode { type: string; value?: string; children?: MdNode[]; data?: { hName?: string } }

/** A remark plugin drawing Octarine's highlights as <mark>, without raw HTML. */
export function remarkHighlights() {
  const walk = (node: MdNode) => {
    if (!node.children) return
    node.children = node.children.flatMap((child): MdNode[] => {
      if (child.type !== 'text' || !child.value?.includes('~🟠')) { walk(child); return [child] }
      return splitHighlights(child.value).map((p) =>
        p.mark ? { type: 'highlight', data: { hName: 'mark' }, children: [{ type: 'text', value: p.text }] } : { type: 'text', value: p.text })
    })
  }
  return (tree: MdNode) => walk(tree)
}

export interface Rect { x: number; y: number; w: number; h: number }

export const contains = (outer: Rect, inner: Rect) =>
  inner.x >= outer.x && inner.y >= outer.y && inner.x + inner.w <= outer.x + outer.w && inner.y + inner.h <= outer.y + outer.h
