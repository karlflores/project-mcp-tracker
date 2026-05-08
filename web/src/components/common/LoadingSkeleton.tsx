import { Skeleton } from '@/components/ui/Skeleton'

interface Props {
  rows?: number
  className?: string
}

export function LoadingSkeleton({ rows = 3, className }: Props) {
  return (
    <div className="flex flex-col gap-2" aria-label="loading">
      {Array.from({ length: rows }).map((_, i) => (
        <Skeleton key={i} className={className ?? 'h-8 w-full'} />
      ))}
    </div>
  )
}
