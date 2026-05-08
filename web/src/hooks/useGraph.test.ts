import { describe, it, expect, beforeAll, afterAll, afterEach } from 'vitest'
import { renderHook, waitFor } from '@testing-library/react'
import { http, HttpResponse } from 'msw'
import { setupServer } from 'msw/node'
import { makeWrapper } from '../../tests/unit/wrapper'
import { useGraph } from './useGraph'
import type { GraphResponse, GraphOrderResponse, IndependentSet, Feature } from '@/types/api'

const makeFeature = (id: string): Feature => ({
  id, project_id: 'proj-1', epic_id: null, name: `F${id}`, description: '',
  type: 'feature', status: 'planned', branch_name: null, base_branch: null,
  commit_hash: null, success_criteria: '', testing_criteria: '', notes: '',
  order_index: 0, created_at: '', updated_at: '',
})

const graphResponse: GraphResponse = {
  nodes: [
    { id: 'f-1', feature: makeFeature('f-1'), in_degree: 0, out_degree: 1, coupling_score: 0.2 },
    { id: 'f-2', feature: makeFeature('f-2'), in_degree: 1, out_degree: 0, coupling_score: 0.1 },
  ],
  edges: [{ from_feature_id: 'f-1', to_feature_id: 'f-2', kind: 'blocks' }],
}

const orderResponse: GraphOrderResponse = { order: ['f-1', 'f-2'], has_cycle: false }
const setsResponse: IndependentSet[] = [{ ids: ['f-1', 'f-2'] }]

const server = setupServer(
  http.get('http://localhost:8080/api/v1/projects/proj-1/graph', () =>
    HttpResponse.json({ data: graphResponse, error: null }),
  ),
  http.get('http://localhost:8080/api/v1/projects/proj-1/graph/order', () =>
    HttpResponse.json({ data: orderResponse, error: null }),
  ),
  http.get('http://localhost:8080/api/v1/projects/proj-1/graph/independent-sets', () =>
    HttpResponse.json({ data: setsResponse, error: null }),
  ),
)

beforeAll(() => server.listen())
afterEach(() => server.resetHandlers())
afterAll(() => server.close())

describe('useGraph', () => {
  it('returns nodes with computed positions', async () => {
    const { wrapper } = makeWrapper()
    const { result } = renderHook(() => useGraph('proj-1'), { wrapper })

    await waitFor(() => expect(result.current.isLoading).toBe(false))

    expect(result.current.nodes).toHaveLength(2)
    result.current.nodes.forEach((n) => {
      expect(typeof n.position.x).toBe('number')
      expect(typeof n.position.y).toBe('number')
    })
  })

  it('upstream node has smaller x than downstream (LR layout)', async () => {
    const { wrapper } = makeWrapper()
    const { result } = renderHook(() => useGraph('proj-1'), { wrapper })
    await waitFor(() => expect(result.current.nodes).toHaveLength(2))

    const n1 = result.current.nodes.find((n) => n.id === 'f-1')!
    const n2 = result.current.nodes.find((n) => n.id === 'f-2')!
    expect(n1.position.x).toBeLessThan(n2.position.x)
  })

  it('returns edges with correct source/target', async () => {
    const { wrapper } = makeWrapper()
    const { result } = renderHook(() => useGraph('proj-1'), { wrapper })
    await waitFor(() => expect(result.current.edges).toHaveLength(1))

    expect(result.current.edges[0].source).toBe('f-1')
    expect(result.current.edges[0].target).toBe('f-2')
  })

  it('returns order and independent sets', async () => {
    const { wrapper } = makeWrapper()
    const { result } = renderHook(() => useGraph('proj-1'), { wrapper })
    await waitFor(() => expect(result.current.order).toBeDefined())

    expect(result.current.order?.has_cycle).toBe(false)
    expect(result.current.independentSets).toHaveLength(1)
  })

  it('does not fetch when projectId is undefined', () => {
    const { wrapper } = makeWrapper()
    const { result } = renderHook(() => useGraph(undefined), { wrapper })
    expect(result.current.isLoading).toBe(false)
    expect(result.current.nodes).toHaveLength(0)
  })
})
