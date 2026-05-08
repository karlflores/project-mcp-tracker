import { describe, it, expect, beforeAll, afterAll, afterEach } from 'vitest'
import { renderHook, waitFor, act } from '@testing-library/react'
import { http, HttpResponse, delay } from 'msw'
import { setupServer } from 'msw/node'
import { makeWrapper } from '../../tests/unit/wrapper'
import { useTasks } from './useTasks'
import type { Task } from '@/types/api'

const makeTask = (id: string, status: Task['status'] = 'not_started'): Task => ({
  id,
  feature_id: 'feat-1',
  user_story_id: null,
  name: `Task ${id}`,
  description: '',
  testing_criteria: '',
  status,
  order_index: 0,
  created_at: '',
  updated_at: '',
})

let tasks = [makeTask('t-1'), makeTask('t-2')]

const server = setupServer(
  http.get('http://localhost:8080/api/v1/features/feat-1/tasks', () =>
    HttpResponse.json({ data: tasks, error: null }),
  ),
  http.patch('http://localhost:8080/api/v1/tasks/t-1/status', () =>
    HttpResponse.json({ data: makeTask('t-1', 'completed'), error: null }),
  ),
)

beforeAll(() => server.listen())
afterEach(() => {
  tasks = [makeTask('t-1'), makeTask('t-2')]
  server.resetHandlers()
})
afterAll(() => server.close())

describe('useTasks', () => {
  it('fetches and returns tasks list', async () => {
    const { wrapper } = makeWrapper()
    const { result } = renderHook(() => useTasks('feat-1'), { wrapper })
    await waitFor(() => expect(result.current.isLoading).toBe(false))
    expect(result.current.tasks).toHaveLength(2)
  })

  it('optimistically updates status before server responds', async () => {
    // Hold the PATCH response so we can observe the intermediate optimistic state.
    server.use(
      http.patch('http://localhost:8080/api/v1/tasks/t-1/status', async () => {
        await delay('infinite')
        return HttpResponse.json({ data: makeTask('t-1', 'completed'), error: null })
      }),
    )

    const { wrapper } = makeWrapper()
    const { result } = renderHook(() => useTasks('feat-1'), { wrapper })
    await waitFor(() => expect(result.current.tasks).toHaveLength(2))

    act(() => {
      result.current.updateStatus.mutate({ id: 't-1', status: 'completed' })
    })

    await waitFor(() =>
      expect(result.current.tasks.find((t) => t.id === 't-1')?.status).toBe('completed'),
    )
  })

  it('reverts optimistic update on server error', async () => {
    server.use(
      http.patch('http://localhost:8080/api/v1/tasks/t-1/status', () =>
        HttpResponse.json({ data: null, error: { code: 'ERROR', message: 'fail' } }, { status: 500 }),
      ),
    )

    const { wrapper } = makeWrapper()
    const { result } = renderHook(() => useTasks('feat-1'), { wrapper })
    await waitFor(() => expect(result.current.tasks).toHaveLength(2))

    await act(async () => {
      await result.current.updateStatus.mutateAsync({ id: 't-1', status: 'in_progress' }).catch(() => {})
    })

    await waitFor(() =>
      expect(result.current.tasks.find((t) => t.id === 't-1')?.status).toBe('not_started'),
    )
  })
})
