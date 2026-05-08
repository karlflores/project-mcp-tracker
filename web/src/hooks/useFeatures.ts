import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { apiClient } from '@/lib/api'
import type { Feature, FeatureStatus } from '@/types/api'

export function useFeatures(projectId: string | undefined) {
  const queryClient = useQueryClient()
  const listKey = ['features', projectId] as const

  const query = useQuery({
    queryKey: listKey,
    queryFn: () => apiClient.get<Feature[]>(`/projects/${projectId}/features`),
    enabled: !!projectId,
  })

  const createFeature = useMutation({
    mutationFn: (input: Record<string, unknown>) =>
      apiClient.post<Feature>(`/projects/${projectId}/features`, input),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: listKey }),
  })

  const updateFeature = useMutation({
    mutationFn: ({ id, input }: { id: string; input: Record<string, unknown> }) =>
      apiClient.put<Feature>(`/features/${id}`, input),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: listKey }),
  })

  const deleteFeature = useMutation({
    mutationFn: (id: string) => apiClient.delete<void>(`/features/${id}`),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: listKey }),
  })

  const updateStatus = useMutation({
    mutationFn: ({ id, status }: { id: string; status: FeatureStatus }) =>
      apiClient.patch<Feature>(`/features/${id}/status`, { status }),

    // Optimistic update
    onMutate: async ({ id, status }) => {
      await queryClient.cancelQueries({ queryKey: listKey })
      const previous = queryClient.getQueryData<Feature[]>(listKey)
      queryClient.setQueryData<Feature[]>(listKey, (old) =>
        old?.map((f) => (f.id === id ? { ...f, status } : f)) ?? [],
      )
      return { previous }
    },
    onError: (_err, _vars, ctx) => {
      if (ctx?.previous) queryClient.setQueryData(listKey, ctx.previous)
    },
    onSettled: () => queryClient.invalidateQueries({ queryKey: listKey }),
  })

  return {
    features: query.data ?? [],
    isLoading: query.isLoading,
    isError: query.isError,
    createFeature,
    updateFeature,
    deleteFeature,
    updateStatus,
  }
}

export function useFeature(featureId: string | undefined) {
  return useQuery({
    queryKey: ['features', 'detail', featureId],
    queryFn: () => apiClient.get<Feature>(`/features/${featureId}`),
    enabled: !!featureId,
  })
}
