export type PlayerCommand =
  | { type: 'play'; url: string }
  | { type: 'pause' }
  | { type: 'stop' }
  | { type: 'seek'; percent: number }
  | { type: 'skip'; seconds: number }
  | { type: 'volume'; value: number }

export type PlayerState = {
  status: 'loaded' | 'idle' | 'loading'
  media: {
    url: string
    title: string
    position: number
    duration: number
    paused: boolean
  }
  volume: number
  loadError: string
}

export const initialPlayer: PlayerState = {
  status: 'idle',
  media: { url: '', title: '', position: 0, duration: 0, paused: false },
  volume: 100,
  loadError: '',
}

export function getSocketUrl() {
  const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
  return `${protocol}//${window.location.host}/ws`
}

type Handlers = {
  onOpen: () => void
  onConnecting: () => void
  onState: (state: PlayerState) => void
}

export class PlayerWsClient {
  private readonly url: string
  private readonly handlers: Handlers
  private socket: WebSocket | null = null
  private retryTimer: number | undefined

  constructor(url: string, handlers: Handlers) {
    this.url = url
    this.handlers = handlers
  }

  connect() {
    document.addEventListener('visibilitychange', this.handleVisibility)
    window.addEventListener('online', this.open)
    this.open()
  }

  disconnect() {
    document.removeEventListener('visibilitychange', this.handleVisibility)
    window.removeEventListener('online', this.open)
    this.close()
  }

  send(cmd: PlayerCommand) {
    if (this.socket?.readyState === WebSocket.OPEN) {
      this.socket.send(JSON.stringify(cmd))
    }
  }

  private handleVisibility = () => {
    if (document.hidden) {
      this.close()
    } else this.open()
  }

  private open = () => {
    this.close()
    this.handlers.onConnecting()

    this.socket = new WebSocket(this.url)
  }

  private close() {
    clearTimeout(this.retryTimer)
    this.socket?.close()
    this.socket = null
  }
}
