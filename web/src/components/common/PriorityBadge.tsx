import { Badge } from '@/components/ui/Badge'
import type { BacklogPriority, GapPriority } from '@/types/api'

type Priority = BacklogPriority | GapPriority

const PRIORITY_MAP = {
  low:      { label: 'Low',      variant: 'muted' },
  medium:   { label: 'Medium',   variant: 'info' },
  high:     { label: 'High',     variant: 'warning' },
  critical: { label: 'Critical', variant: 'destructive' },
} as const

interface Props {
  priority: Priority
  className?: string
}

export function PriorityBadge({ priority, className }: Props) {
  const config = PRIORITY_MAP[priority] ?? { label: priority, variant: 'outline' as const }
  return (
    <Badge variant={config.variant} className={className} data-priority={priority}>
      {config.label}
    </Badge>
  )
}
