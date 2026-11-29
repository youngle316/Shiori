import { BaseEdge, EdgeLabelRenderer, getBezierPath, useInternalNode, type Edge, type EdgeProps } from '@xyflow/react'
import { useState } from 'react'
import { Button } from '../components/ui/button'
import { Input } from '../components/ui/input'
import { ToggleGroup, ToggleGroupItem } from '../components/ui/toggle-group'
import { tr } from '../lib/i18n'
import { workspace } from '../store/workspace'
import { floatingEdgeParams } from './floating'
import { EDGE_LABELS, tone } from './meta'

export type LabeledEdgeType = Edge<{ label: string }>

export function LabeledEdge({ id, source, target, markerEnd, selected, data }: EdgeProps<LabeledEdgeType>) {
  const s = useInternalNode(source)
  const t = useInternalNode(target)
  const [editing, setEditing] = useState(false)
  if (!s || !t) return null
  const [path, labelX, labelY] = getBezierPath(floatingEdgeParams(s, t))
  const label = data?.label ?? ''
  const setLabel = (value: string) => workspace.getState().setEdgeLabel(id, value)
  const open = selected || editing
  return (
    <>
      <BaseEdge id={id} path={path} markerEnd={markerEnd} interactionWidth={24} />
      <EdgeLabelRenderer>
        <div
          className="nodrag nopan absolute flex flex-col items-center gap-1"
          style={{ transform: `translate(-50%, -50%) translate(${labelX}px, ${labelY}px)`, pointerEvents: 'all', zIndex: open ? 1000 : 3 }}
          onBlur={(e) => { if (!e.currentTarget.contains(e.relatedTarget)) setEditing(false) }}
        >
          {label && (
            <Button variant="outline" size="xs" onClick={() => setEditing(true)} className={`h-auto rounded-full px-2 py-0.5 text-[11px] leading-tight shadow-sm ${tone(label)}`}>
              {label}
            </Button>
          )}
          {open && (
            <div className="flex items-center gap-1 rounded-lg border bg-popover p-1 text-popover-foreground shadow-md">
              <ToggleGroup aria-label={tr('关系', 'Relationship')} size="sm" spacing={0} value={EDGE_LABELS.includes(label) ? [label] : []} onValueChange={(values) => setLabel(values[0] ?? '')}>
                {EDGE_LABELS.map((l) => <ToggleGroupItem key={l} value={l} className="h-6 px-1.5 text-[11px]">{l}</ToggleGroupItem>)}
              </ToggleGroup>
              <Input
                key={label}
                autoFocus={editing}
                defaultValue={EDGE_LABELS.includes(label) ? '' : label}
                placeholder={tr('自定义', 'Custom')}
                aria-label={tr('自定义关系', 'Custom relationship')}
                className="h-6 w-20 px-1.5 text-[11px] md:text-[11px]"
                onKeyDown={(e) => {
                  e.stopPropagation()
                  if (e.key === 'Enter') setLabel(e.currentTarget.value)
                  if (e.key === 'Escape') setEditing(false)
                }}
              />
            </div>
          )}
        </div>
      </EdgeLabelRenderer>
    </>
  )
}
