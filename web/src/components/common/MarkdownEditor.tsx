import { useState } from 'react'
import { Textarea } from '@/components/ui/Textarea'
import { MarkdownViewer } from './MarkdownViewer'
import { cn } from '@/lib/cn'

interface Props {
  value: string
  onChange: (value: string) => void
  placeholder?: string
  className?: string
}

export function MarkdownEditor({ value, onChange, placeholder, className }: Props) {
  const [preview, setPreview] = useState(false)

  return (
    <div className={cn('flex flex-col gap-1', className)}>
      <div className="flex gap-2 text-xs">
        <button
          type="button"
          onClick={() => setPreview(false)}
          className={cn(
            'px-2 py-0.5 rounded',
            !preview ? 'bg-muted font-medium' : 'text-muted-foreground hover:text-foreground',
          )}
        >
          Write
        </button>
        <button
          type="button"
          onClick={() => setPreview(true)}
          className={cn(
            'px-2 py-0.5 rounded',
            preview ? 'bg-muted font-medium' : 'text-muted-foreground hover:text-foreground',
          )}
        >
          Preview
        </button>
      </div>
      {preview ? (
        <div className="min-h-[80px] rounded-md border border-input bg-background px-3 py-2">
          <MarkdownViewer content={value} />
        </div>
      ) : (
        <Textarea
          value={value}
          onChange={(e) => onChange(e.target.value)}
          placeholder={placeholder}
        />
      )}
    </div>
  )
}
