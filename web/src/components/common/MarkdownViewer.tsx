import ReactMarkdown from 'react-markdown'
import { cn } from '@/lib/cn'

interface Props {
  content: string
  className?: string
}

export function MarkdownViewer({ content, className }: Props) {
  return (
    <div className={cn('prose prose-sm dark:prose-invert max-w-none text-sm', className)}>
      <ReactMarkdown>{content}</ReactMarkdown>
    </div>
  )
}
