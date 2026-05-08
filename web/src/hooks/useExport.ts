import { useMutation } from '@tanstack/react-query'
import { apiClient } from '@/lib/api'

export function useExport(projectId: string | undefined, projectName?: string) {
  return useMutation({
    mutationFn: async () => {
      const markdown = await apiClient.get<string>(`/projects/${projectId}/export`)
      const blob = new Blob([markdown], { type: 'text/markdown' })
      const url = URL.createObjectURL(blob)
      const a = document.createElement('a')
      a.href = url
      a.download = `${(projectName ?? 'project').replace(/\s+/g, '-').toLowerCase()}.md`
      document.body.appendChild(a)
      a.click()
      document.body.removeChild(a)
      URL.revokeObjectURL(url)
    },
  })
}
