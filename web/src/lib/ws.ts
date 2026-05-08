const BASE_URL = import.meta.env.VITE_API_URL ?? 'http://localhost:8080'
const WS_BASE = BASE_URL.replace(/^http/, 'ws')

const MAX_RETRIES = 5
const INITIAL_DELAY_MS = 500

export type WsStatus = 'connected' | 'reconnecting' | 'disconnected'

export interface WsEvent {
  event: string
  id: string
  project_id: string
}

export type WsMessageCallback = (event: WsEvent) => void
export type WsStatusCallback = (status: WsStatus) => void

export class WebSocketManager {
  private ws: WebSocket | null = null
  private projectId: string | null = null
  private retries = 0
  private retryTimer: ReturnType<typeof setTimeout> | null = null
  private messageCallbacks: Set<WsMessageCallback> = new Set()
  private statusCallbacks: Set<WsStatusCallback> = new Set()
  private stopped = false

  connect(projectId: string): void {
    this.stopped = false
    if (this.projectId === projectId && this.ws?.readyState === WebSocket.OPEN) return
    this.projectId = projectId
    this.retries = 0
    this._open()
  }

  disconnect(): void {
    this.stopped = true
    if (this.retryTimer) clearTimeout(this.retryTimer)
    this.ws?.close()
    this.ws = null
    this._emitStatus('disconnected')
  }

  onMessage(cb: WsMessageCallback): () => void {
    this.messageCallbacks.add(cb)
    return () => this.messageCallbacks.delete(cb)
  }

  onStatus(cb: WsStatusCallback): () => void {
    this.statusCallbacks.add(cb)
    return () => this.statusCallbacks.delete(cb)
  }

  private _open(): void {
    if (this.stopped || !this.projectId) return
    this.ws?.close()
    const url = `${WS_BASE}/api/v1/ws?project_id=${this.projectId}`
    this.ws = new WebSocket(url)

    this.ws.onopen = () => {
      this.retries = 0
      this._emitStatus('connected')
    }

    this.ws.onmessage = (e) => {
      try {
        const event: WsEvent = JSON.parse(e.data as string)
        this.messageCallbacks.forEach((cb) => cb(event))
      } catch {
        // ignore malformed messages
      }
    }

    this.ws.onclose = () => {
      if (this.stopped) return
      this._scheduleReconnect()
    }

    this.ws.onerror = () => {
      this.ws?.close()
    }
  }

  private _scheduleReconnect(): void {
    if (this.retries >= MAX_RETRIES) {
      this._emitStatus('disconnected')
      return
    }
    this._emitStatus('reconnecting')
    const delay = INITIAL_DELAY_MS * 2 ** this.retries
    this.retries++
    this.retryTimer = setTimeout(() => this._open(), delay)
  }

  private _emitStatus(status: WsStatus): void {
    this.statusCallbacks.forEach((cb) => cb(status))
  }
}

export const wsManager = new WebSocketManager()
