import { Position, type InternalNode } from '@xyflow/react'

// Floating edges: an edge attaches where the line between two node centers
// crosses each node's border, so edges need no handle ids and follow cards around.

function size(node: InternalNode) {
  // Before its first measure a node has no size yet: never divide by 0.
  return { w: node.measured.width || node.width || 1, h: node.measured.height || node.height || 1 }
}

function intersection(node: InternalNode, other: InternalNode) {
  const { w, h } = size(node)
  const p = node.internals.positionAbsolute
  const q = other.internals.positionAbsolute
  const o = size(other)
  const hw = w / 2
  const hh = h / 2
  const cx = p.x + hw
  const cy = p.y + hh
  const ox = q.x + o.w / 2
  const oy = q.y + o.h / 2

  const xx = (ox - cx) / (2 * hw) - (oy - cy) / (2 * hh)
  const yy = (ox - cx) / (2 * hw) + (oy - cy) / (2 * hh)
  const a = 1 / (Math.abs(xx) + Math.abs(yy) || 1)
  return { x: hw * (a * xx + a * yy) + cx, y: hh * (-a * xx + a * yy) + cy }
}

function side(node: InternalNode, point: { x: number; y: number }): Position {
  const { x, y } = node.internals.positionAbsolute
  const { w, h } = size(node)
  if (point.x <= Math.round(x) + 1) return Position.Left
  if (point.x >= Math.round(x + w) - 1) return Position.Right
  if (point.y <= Math.round(y) + 1) return Position.Top
  if (point.y >= Math.round(y + h) - 1) return Position.Bottom
  return Position.Top
}

export function floatingEdgeParams(source: InternalNode, target: InternalNode) {
  const s = intersection(source, target)
  const t = intersection(target, source)
  return {
    sourceX: s.x,
    sourceY: s.y,
    targetX: t.x,
    targetY: t.y,
    sourcePosition: side(source, s),
    targetPosition: side(target, t),
  }
}
