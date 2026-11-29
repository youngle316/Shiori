import { Handle, Position } from '@xyflow/react'

/** One handle per side. The canvas uses loose connections, so any handle can start or end an edge. */
export function Handles() {
  return (
    <>
      {[Position.Top, Position.Right, Position.Bottom, Position.Left].map((p) => (
        <Handle key={p} id={p} type="source" position={p} className="shiori-handle" />
      ))}
    </>
  )
}
