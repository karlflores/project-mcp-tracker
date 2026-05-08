import { describe, it, expect, beforeAll, afterAll, afterEach } from 'vitest'
import { renderHook, waitFor } from '@testing-library/react'
import { http, HttpResponse } from 'msw'
import { setupServer } from 'msw/node'
import { makeWrapper } from '../../tests/unit/wrapper'
import { useProject, useProjects } from './useProject'
import type { Project } from '@/types/api'

const project: Project = {
  id: 'proj-1',
  name: 'Test Project',
  description: '',
  status: 'active',
  working_branch: null,
  dod: '',
  dor: '',
  created_at: '',
  updated_at: '',
}

const server = setupServer(
  http.get('http://localhost:8080/api/v1/projects/proj-1', () =>
    HttpResponse.json({ data: project, error: null }),
  ),
  http.get('http://localhost:8080/api/v1/projects', () =>
    HttpResponse.json({ data: [project], error: null }),
  ),
  http.put('http://localhost:8080/api/v1/projects/proj-1', () =>
    HttpResponse.json({ data: { ...project, name: 'Updated' }, error: null }),
  ),
  http.get('http://localhost:8080/api/v1/projects/missing', () =>
    HttpResponse.json({ data: null, error: { code: 'NOT_FOUND', message: 'not found' } }, { status: 404 }),
  ),
)

beforeAll(() => server.listen())
afterEach(() => server.resetHandlers())
afterAll(() => server.close())

describe('useProject', () => {
  it('returns isLoading then project data', async () => {
    const { wrapper } = makeWrapper()
    const { result } = renderHook(() => useProject('proj-1'), { wrapper })

    expect(result.current.isLoading).toBe(true)
    await waitFor(() => expect(result.current.isLoading).toBe(false))
    expect(result.current.project?.name).toBe('Test Project')
  })

  it('does not fetch when projectId is undefined', () => {
    const { wrapper } = makeWrapper()
    const { result } = renderHook(() => useProject(undefined), { wrapper })
    expect(result.current.isLoading).toBe(false)
    expect(result.current.project).toBeUndefined()
  })
})

describe('useProjects', () => {
  it('returns list of projects', async () => {
    const { wrapper } = makeWrapper()
    const { result } = renderHook(() => useProjects(), { wrapper })
    await waitFor(() => expect(result.current.isLoading).toBe(false))
    expect(result.current.data).toHaveLength(1)
    expect(result.current.data?.[0].name).toBe('Test Project')
  })
})
