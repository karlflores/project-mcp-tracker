import { describe, it, expect } from 'vitest'
import type { Node, Edge } from '@xyflow/react'
import { computeLayout } from './graphLayout'

describe('computeLayout', () => {
  it('assigns positions to all nodes', () => {
    const nodes: Node[] = [
      { id: 'a', data: {}, position: { x: 0, y: 0 } },
      { id: 'b', data: {}, position: { x: 0, y: 0 } },
      { id: 'c', data: {}, position: { x: 0, y: 0 } },
    ]
    const edges: Edge[] = [
      { id: 'ab', source: 'a', target: 'b' },
      { id: 'bc', source: 'b', target: 'c' },
    ]

    const result = computeLayout(nodes, edges)
    expect(result).toHaveLength(3)
    result.forEach((n) => {
      expect(typeof n.position.x).toBe('number')
      expect(typeof n.position.y).toBe('number')
    })
  })

  it('positions upstream nodes before downstream (LR layout)', () => {
    const nodes: Node[] = [
      { id: 'a', data: {}, position: { x: 0, y: 0 } },
      { id: 'b', data: {}, position: { x: 0, y: 0 } },
    ]
    const edges: Edge[] = [{ id: 'ab', source: 'a', target: 'b' }]

    const result = computeLayout(nodes, edges)
    const a = result.find((n) => n.id === 'a')!
    const b = result.find((n) => n.id === 'b')!
    expect(a.position.x).toBeLessThan(b.position.x)
  })

  it('handles empty graph without throwing', () => {
    expect(() => computeLayout([], [])).not.toThrow()
  })

  it('returns original data on each node', () => {
    const nodes: Node<{ label: string }>[] = [
      { id: 'x', data: { label: 'hello' }, position: { x: 0, y: 0 } },
    ]
    const result = computeLayout(nodes, [])
    expect(result[0].data.label).toBe('hello')
  })
})
