import { describe, it, expect, beforeAll, afterAll, afterEach } from 'vitest'
import { http, HttpResponse } from 'msw'
import { setupServer } from 'msw/node'
import { apiClient, ApiRequestError } from './api'

const server = setupServer(
  http.get('http://localhost:8080/api/v1/projects', () =>
    HttpResponse.json({ data: [{ id: '1', name: 'Test' }], error: null }),
  ),
  http.post('http://localhost:8080/api/v1/projects', () =>
    HttpResponse.json({ data: { id: '2', name: 'New' }, error: null }, { status: 201 }),
  ),
  http.get('http://localhost:8080/api/v1/projects/missing', () =>
    HttpResponse.json(
      { data: null, error: { code: 'NOT_FOUND', message: 'project not found' } },
      { status: 404 },
    ),
  ),
  http.delete('http://localhost:8080/api/v1/projects/1', () =>
    new HttpResponse(null, { status: 204 }),
  ),
)

beforeAll(() => server.listen())
afterEach(() => server.resetHandlers())
afterAll(() => server.close())

describe('apiClient', () => {
  it('get: returns data from envelope', async () => {
    const result = await apiClient.get<{ id: string; name: string }[]>('/projects')
    expect(result).toEqual([{ id: '1', name: 'Test' }])
  })

  it('post: returns created data', async () => {
    const result = await apiClient.post<{ id: string; name: string }>('/projects', { name: 'New' })
    expect(result.name).toBe('New')
  })

  it('throws ApiRequestError on error response', async () => {
    await expect(apiClient.get('/projects/missing')).rejects.toThrow(ApiRequestError)
    try {
      await apiClient.get('/projects/missing')
    } catch (e) {
      const err = e as ApiRequestError
      expect(err.code).toBe('NOT_FOUND')
      expect(err.status).toBe(404)
    }
  })

  it('delete: returns undefined on 204', async () => {
    const result = await apiClient.delete('/projects/1')
    expect(result).toBeUndefined()
  })
})
