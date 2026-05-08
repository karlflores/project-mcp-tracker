import { Badge } from '@/components/ui/Badge'
import type { FeatureType } from '@/types/api'

interface Props {
  type: FeatureType
  className?: string
}

export function TypeBadge({ type, className }: Props) {
  return (
    <Badge variant="outline" className={className} data-type={type}>
      [{type === 'feature' ? 'FEATURE' : 'PHASE'}]
    </Badge>
  )
}
