import { describe, it, expect, beforeAll, afterAll, afterEach } from 'vitest'
import { renderHook, waitFor, act } from '@testing-library/react'
import { http, HttpResponse, delay } from 'msw'
import { setupServer } from 'msw/node'
import { makeWrapper } from '../../tests/unit/wrapper'
import { useFeatures } from './useFeatures'
import type { Feature } from '@/types/api'

const makeFeature = (id: string, status: Feature['status'] = 'planned'): Feature => ({
  id,
  project_id: 'proj-1',
  epic_id: null,
  name: `Feature ${id}`,
  description: '',
  type: 'feature',
  status,
  branch_name: null,
  base_branch: null,
  commit_hash: null,
  success_criteria: '',
  testing_criteria: '',
  notes: '',
  order_index: 0,
  created_at: '',
  updated_at: '',
})

let features = [makeFeature('f-1'), makeFeature('f-2')]

const server = setupServer(
  http.get('http://localhost:8080/api/v1/projects/proj-1/features', () =>
    HttpResponse.json({ data: features, error: null }),
  ),
  http.patch('http://localhost:8080/api/v1/features/f-1/status', () =>
    HttpResponse.json({ data: makeFeature('f-1', 'in_progress'), error: null }),
  ),
)

beforeAll(() => server.listen())
afterEach(() => {
  features = [makeFeature('f-1'), makeFeature('f-2')]
  server.resetHandlers()
})
afterAll(() => server.close())

describe('useFeatures', () => {
  it('fetches and returns features list', async () => {
    const { wrapper } = makeWrapper()
    const { result } = renderHook(() => useFeatures('proj-1'), { wrapper })
    await waitFor(() => expect(result.current.isLoading).toBe(false))
    expect(result.current.features).toHaveLength(2)
  })

  it('optimistically updates status before server responds', async () => {
    // Hold the PATCH response so we can observe the intermediate optimistic state.
    server.use(
      http.patch('http://localhost:8080/api/v1/features/f-1/status', async () => {
        await delay('infinite')
        return HttpResponse.json({ data: makeFeature('f-1', 'in_progress'), error: null })
      }),
    )

    const { wrapper } = makeWrapper()
    const { result } = renderHook(() => useFeatures('proj-1'), { wrapper })
    await waitFor(() => expect(result.current.features).toHaveLength(2))

    act(() => {
      result.current.updateStatus.mutate({ id: 'f-1', status: 'in_progress' })
    })

    // Optimistic update fires (via onMutate) before the pending server response resolves.
    await waitFor(() =>
      expect(result.current.features.find((f) => f.id === 'f-1')?.status).toBe('in_progress'),
    )
  })

  it('reverts optimistic update on server error', async () => {
    server.use(
      http.patch('http://localhost:8080/api/v1/features/f-1/status', () =>
        HttpResponse.json({ data: null, error: { code: 'ERROR', message: 'fail' } }, { status: 500 }),
      ),
    )

    const { wrapper } = makeWrapper()
    const { result } = renderHook(() => useFeatures('proj-1'), { wrapper })
    await waitFor(() => expect(result.current.features).toHaveLength(2))

    await act(async () => {
      await result.current.updateStatus.mutateAsync({ id: 'f-1', status: 'completed' }).catch(() => {})
    })

    await waitFor(() =>
      expect(result.current.features.find((f) => f.id === 'f-1')?.status).toBe('planned'),
    )
  })
})
