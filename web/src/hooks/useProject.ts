import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { apiClient } from '@/lib/api'
import type { Project, ProjectStatus } from '@/types/api'

export interface UpdateProjectInput {
  name?: string
  description?: string
  dod?: string
  dor?: string
}

export function useProject(projectId: string | undefined) {
  const queryClient = useQueryClient()
  const key = ['projects', projectId] as const

  const query = useQuery({
    queryKey: key,
    queryFn: () => apiClient.get<Project>(`/projects/${projectId}`),
    enabled: !!projectId,
  })

  const updateProject = useMutation({
    mutationFn: (input: UpdateProjectInput) =>
      apiClient.put<Project>(`/projects/${projectId}`, input),
    onSuccess: (updated) => {
      queryClient.setQueryData(key, updated)
    },
  })

  const updateStatus = useMutation({
    mutationFn: (status: ProjectStatus) =>
      apiClient.patch<Project>(`/projects/${projectId}/status`, { status }),
    onSuccess: (updated) => {
      queryClient.setQueryData(key, updated)
      queryClient.invalidateQueries({ queryKey: ['projects'] })
    },
  })

  const updateWorkingBranch = useMutation({
    mutationFn: (branch: string | null) =>
      apiClient.patch<Project>(`/projects/${projectId}/working-branch`, { branch }),
    onSuccess: (updated) => {
      queryClient.setQueryData(key, updated)
    },
  })

  return {
    project: query.data,
    isLoading: query.isLoading,
    isError: query.isError,
    error: query.error,
    updateProject,
    updateStatus,
    updateWorkingBranch,
  }
}

export function useProjects() {
  return useQuery({
    queryKey: ['projects'],
    queryFn: () => apiClient.get<Project[]>('/projects'),
  })
}
