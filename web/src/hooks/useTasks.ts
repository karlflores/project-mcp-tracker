import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { apiClient } from '@/lib/api'
import type { Task, TaskStatus } from '@/types/api'

export function useTasks(featureId: string | undefined) {
  const queryClient = useQueryClient()
  const listKey = ['tasks', featureId] as const

  const query = useQuery({
    queryKey: listKey,
    queryFn: () => apiClient.get<Task[]>(`/features/${featureId}/tasks`),
    enabled: !!featureId,
  })

  const createTask = useMutation({
    mutationFn: (input: Record<string, unknown>) =>
      apiClient.post<Task>(`/features/${featureId}/tasks`, input),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: listKey }),
  })

  const updateTask = useMutation({
    mutationFn: ({ id, input }: { id: string; input: Record<string, unknown> }) =>
      apiClient.put<Task>(`/tasks/${id}`, input),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: listKey }),
  })

  const deleteTask = useMutation({
    mutationFn: (id: string) => apiClient.delete<void>(`/tasks/${id}`),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: listKey }),
  })

  const updateStatus = useMutation({
    mutationFn: ({ id, status }: { id: string; status: TaskStatus }) =>
      apiClient.patch<Task>(`/tasks/${id}/status`, { status }),

    // Optimistic update
    onMutate: async ({ id, status }) => {
      await queryClient.cancelQueries({ queryKey: listKey })
      const previous = queryClient.getQueryData<Task[]>(listKey)
      queryClient.setQueryData<Task[]>(listKey, (old) =>
        old?.map((t) => (t.id === id ? { ...t, status } : t)) ?? [],
      )
      return { previous }
    },
    onError: (_err, _vars, ctx) => {
      if (ctx?.previous) queryClient.setQueryData(listKey, ctx.previous)
    },
    onSettled: () => queryClient.invalidateQueries({ queryKey: listKey }),
  })

  const reorder = useMutation({
    mutationFn: (orderedIds: string[]) =>
      apiClient.put<void>(`/features/${featureId}/tasks/order`, { ids: orderedIds }),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: listKey }),
  })

  return {
    tasks: query.data ?? [],
    isLoading: query.isLoading,
    isError: query.isError,
    createTask,
    updateTask,
    deleteTask,
    updateStatus,
    reorder,
  }
}
