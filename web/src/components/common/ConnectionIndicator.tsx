import { cn } from '@/lib/cn'
import type { WsStatus } from '@/lib/ws'

interface Props {
  status: WsStatus
  className?: string
}

const CONFIG: Record<WsStatus, { label: string; dot: string }> = {
  connected:    { label: 'Live',         dot: 'bg-green-500' },
  reconnecting: { label: 'Reconnecting', dot: 'bg-amber-400 animate-pulse' },
  disconnected: { label: 'Offline',      dot: 'bg-red-500' },
}

export function ConnectionIndicator({ status, className }: Props) {
  const { label, dot } = CONFIG[status]
  return (
    <span className={cn('inline-flex items-center gap-1.5 text-xs text-muted-foreground', className)}>
      <span className={cn('h-2 w-2 rounded-full', dot)} />
      {label}
    </span>
  )
}
