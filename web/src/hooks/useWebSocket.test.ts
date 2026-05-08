import { describe, it, expect, vi, beforeEach } from 'vitest'
import { renderHook, act } from '@testing-library/react'
import { makeWrapper } from '../../tests/unit/wrapper'
import { useWebSocket } from './useWebSocket'
import * as wsModule from '@/lib/ws'
import type { WsMessageCallback, WsStatusCallback } from '@/lib/ws'

function makeMockManager() {
  let messageCb: WsMessageCallback | null = null
  let statusCb: WsStatusCallback | null = null

  return {
    connect: vi.fn(),
    disconnect: vi.fn(),
    onMessage: vi.fn((cb: WsMessageCallback) => {
      messageCb = cb
      return () => { messageCb = null }
    }),
    onStatus: vi.fn((cb: WsStatusCallback) => {
      statusCb = cb
      return () => { statusCb = null }
    }),
    emit: (event: Parameters<WsMessageCallback>[0]) => messageCb?.(event),
    emitStatus: (status: Parameters<WsStatusCallback>[0]) => statusCb?.(status),
  }
}

describe('useWebSocket', () => {
  let mock: ReturnType<typeof makeMockManager>

  beforeEach(() => {
    mock = makeMockManager()
    vi.spyOn(wsModule, 'wsManager', 'get').mockReturnValue(mock as unknown as wsModule.WebSocketManager)
  })

  it('calls connect with projectId on mount', () => {
    const { wrapper } = makeWrapper()
    renderHook(() => useWebSocket('proj-1'), { wrapper })
    expect(mock.connect).toHaveBeenCalledWith('proj-1')
  })

  it('invalidates queries when a message is received', async () => {
    const { wrapper, client } = makeWrapper()
    const invalidate = vi.spyOn(client, 'invalidateQueries')

    renderHook(() => useWebSocket('proj-1'), { wrapper })

    act(() => {
      mock.emit({ event: 'tasks.update', id: 'task-1', project_id: 'proj-1' })
    })

    expect(invalidate).toHaveBeenCalledWith({ queryKey: ['tasks', 'proj-1'] })
  })

  it('invalidates features queries for feature events', async () => {
    const { wrapper, client } = makeWrapper()
    const invalidate = vi.spyOn(client, 'invalidateQueries')

    renderHook(() => useWebSocket('proj-2'), { wrapper })

    act(() => {
      mock.emit({ event: 'features.insert', id: 'feat-1', project_id: 'proj-2' })
    })

    expect(invalidate).toHaveBeenCalledWith({ queryKey: ['features', 'proj-2'] })
  })

  it('returns status from WS manager', () => {
    const { wrapper } = makeWrapper()
    const { result } = renderHook(() => useWebSocket('proj-1'), { wrapper })

    act(() => { mock.emitStatus('connected') })
    expect(result.current).toBe('connected')

    act(() => { mock.emitStatus('reconnecting') })
    expect(result.current).toBe('reconnecting')
  })

  it('does not connect when projectId is null', () => {
    const { wrapper } = makeWrapper()
    renderHook(() => useWebSocket(null), { wrapper })
    expect(mock.connect).not.toHaveBeenCalled()
  })
})
