import { useQuery } from '@tanstack/react-query'
import { useMemo } from 'react'
import type { Node, Edge } from '@xyflow/react'
import { apiClient } from '@/lib/api'
import { computeLayout } from '@/lib/graphLayout'
import type { GraphResponse, GraphOrderResponse, IndependentSet, GraphNode } from '@/types/api'

export interface GraphNodeData extends Record<string, unknown> {
  graphNode: GraphNode
}

export function useGraph(projectId: string | undefined) {
  const graphQuery = useQuery({
    queryKey: ['graph', projectId],
    queryFn: () => apiClient.get<GraphResponse>(`/projects/${projectId}/graph`),
    enabled: !!projectId,
  })

  const orderQuery = useQuery({
    queryKey: ['graph', projectId, 'order'],
    queryFn: () => apiClient.get<GraphOrderResponse>(`/projects/${projectId}/graph/order`),
    enabled: !!projectId,
  })

  const setsQuery = useQuery({
    queryKey: ['graph', projectId, 'sets'],
    queryFn: () => apiClient.get<IndependentSet[]>(`/projects/${projectId}/graph/independent-sets`),
    enabled: !!projectId,
  })

  const { nodes, edges } = useMemo(() => {
    const raw = graphQuery.data
    if (!raw) return { nodes: [] as Node<GraphNodeData>[], edges: [] as Edge[] }

    const rawNodes: Node<GraphNodeData>[] = raw.nodes.map((n) => ({
      id: n.id,
      type: 'graphNode',
      position: { x: 0, y: 0 },
      data: { graphNode: n },
    }))

    const rawEdges: Edge[] = raw.edges.map((e) => ({
      id: `${e.from_feature_id}-${e.to_feature_id}`,
      source: e.from_feature_id,
      target: e.to_feature_id,
      type: 'graphEdge',
      data: { kind: e.kind },
    }))

    return {
      nodes: computeLayout(rawNodes, rawEdges),
      edges: rawEdges,
    }
  }, [graphQuery.data])

  return {
    nodes,
    edges,
    order: orderQuery.data,
    independentSets: setsQuery.data ?? [],
    isLoading: graphQuery.isLoading,
    isError: graphQuery.isError,
  }
}
