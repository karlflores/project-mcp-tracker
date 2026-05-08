import { useEffect, useState } from 'react'
import { useQueryClient } from '@tanstack/react-query'
import { wsManager, type WsStatus } from '@/lib/ws'

// Table names from pg_notify map to TanStack Query key prefixes.
const TABLE_TO_KEY: Record<string, string> = {
  projects:      'projects',
  epics:         'epics',
  features:      'features',
  tasks:         'tasks',
  backlog_items: 'backlog',
}

export function useWebSocket(projectId: string | null): WsStatus {
  const queryClient = useQueryClient()
  const [status, setStatus] = useState<WsStatus>('disconnected')

  useEffect(() => {
    if (!projectId) return

    wsManager.connect(projectId)

    const offMessage = wsManager.onMessage((event) => {
      const key = TABLE_TO_KEY[event.event.split('.')[0]]
      if (key) {
        queryClient.invalidateQueries({ queryKey: [key, event.project_id] })
      }
    })

    const offStatus = wsManager.onStatus(setStatus)

    return () => {
      offMessage()
      offStatus()
      wsManager.disconnect()
    }
  }, [projectId, queryClient])

  return status
}
