import { Badge, type BadgeProps } from '@/components/ui/Badge'
import type { TaskStatus, FeatureStatus, EpicStatus, ProjectStatus, BacklogStatus } from '@/types/api'

type AnyStatus = TaskStatus | FeatureStatus | EpicStatus | ProjectStatus | BacklogStatus

type BadgeVariant = BadgeProps['variant']

const STATUS_MAP: Record<string, { label: string; variant: BadgeVariant }> = {
  not_started: { label: 'Not Started', variant: 'muted' },
  in_progress: { label: 'In Progress', variant: 'info' },
  completed:   { label: 'Completed',   variant: 'success' },
  failed:      { label: 'Failed',      variant: 'destructive' },
  planned:     { label: 'Planned',     variant: 'muted' },
  blocked:     { label: 'Blocked',     variant: 'destructive' },
  deferred:    { label: 'Deferred',    variant: 'warning' },
  active:      { label: 'Active',      variant: 'success' },
  on_hold:     { label: 'On Hold',     variant: 'warning' },
  archived:    { label: 'Archived',    variant: 'muted' },
  open:        { label: 'Open',        variant: 'info' },
  in_review:   { label: 'In Review',   variant: 'warning' },
  accepted:    { label: 'Accepted',    variant: 'success' },
  rejected:    { label: 'Rejected',    variant: 'destructive' },
  promoted:    { label: 'Promoted',    variant: 'success' },
}

interface Props {
  status: AnyStatus
  className?: string
}

export function StatusBadge({ status, className }: Props) {
  const config = STATUS_MAP[status] ?? { label: status, variant: 'outline' as BadgeVariant }
  return (
    <Badge variant={config.variant} className={className} data-status={status}>
      {config.label}
    </Badge>
  )
}
