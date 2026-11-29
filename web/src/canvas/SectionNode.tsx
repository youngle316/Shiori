import { NodeResizer, NodeToolbar, Position, type Node as FlowNode, type NodeProps } from '@xyflow/react'
import { Trash2 } from 'lucide-react'
import { useState } from 'react'
import { Button } from '../components/ui/button'
import { Input } from '../components/ui/input'
import { Separator } from '../components/ui/separator'
import { ToggleGroup, ToggleGroupItem } from '../components/ui/toggle-group'
import { tr } from '../lib/i18n'
import type { Node } from '../mygo'
import { workspace } from '../store/workspace'
import { SECTION_COLORS } from './meta'

export type BoardNode = FlowNode<{ node: Node }>

/** A titled area for clustering. Cards fully inside it move with it (see Canvas). */
export function SectionNode({ id, data, selected }: NodeProps<BoardNode>) {
  const { node } = data
  const color = SECTION_COLORS[node.color ?? ''] ?? SECTION_COLORS['']
  const [editing, setEditing] = useState(!node.label)
  const patch = (p: Partial<Node>) => workspace.getState().patchNodes([{ id, patch: p }])
  return (
    <>
      <NodeToolbar isVisible={selected} position={Position.Top} offset={8} className="flex items-center gap-1 rounded-lg border bg-popover p-1 text-popover-foreground shadow-md">
        <ToggleGroup aria-label={tr('分区颜色', 'Section color')} size="sm" spacing={1} value={[node.color ?? '']} onValueChange={(values) => {
          if (values.length) patch({ color: values[0] || undefined })
        }}>
          {Object.entries(SECTION_COLORS).map(([c, v]) => (
            <ToggleGroupItem key={c || 'none'} value={c} title={v.label} aria-label={v.label} className="size-6 min-w-6 p-1">
              <span className={`size-3 rounded-full ${v.swatch}`} />
            </ToggleGroupItem>
          ))}
        </ToggleGroup>
        <Separator orientation="vertical" className="mx-0.5 my-1" />
        <Button variant="ghost" size="icon-xs" title={tr('删除分区（卡片保留）', 'Delete section (keep cards)')} aria-label={tr('删除分区（卡片保留）', 'Delete section (keep cards)')} onClick={() => workspace.getState().removeNodes([id])}>
          <Trash2 size={13} />
        </Button>
      </NodeToolbar>
      <NodeResizer
        isVisible={selected}
        minWidth={240}
        minHeight={160}
        lineClassName="!border-ring"
        handleClassName="!size-2.5 !rounded-sm !border-ring !bg-card"
        onResizeEnd={(_, p) => patch({ x: p.x, y: p.y, width: p.width, height: p.height })}
      />
      <div className={`size-full rounded-2xl border ${color.bg} ${color.border}`}>
        {editing ? (
          <Input
            autoFocus
            aria-label={tr('分区名称', 'Section name')}
            defaultValue={node.label ?? ''}
            placeholder={tr('分区名称', 'Section name')}
            className="nodrag nopan m-3 w-[calc(100%-1.5rem)] bg-background/80 font-semibold"
            onBlur={(e) => { patch({ label: e.target.value.trim() || tr('未命名分区', 'Untitled section') }); setEditing(false) }}
            onKeyDown={(e) => { if (e.key === 'Enter' || e.key === 'Escape') e.currentTarget.blur() }}
          />
        ) : (
          <div className={`inline-block px-4 pt-3.5 text-sm font-semibold ${color.title}`} onDoubleClick={(e) => { e.stopPropagation(); setEditing(true) }} title={tr('双击改名', 'Double-click to rename')}>
            {node.label}
          </div>
        )}
      </div>
    </>
  )
}
