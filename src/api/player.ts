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

export const initialPlayerState: PlayerState = {
  status: 'idle',
  media: { url: '', title: '', position: 0, duration: 0, paused: false },
  volume: 100,
  loadError: '',
}

function getSocketUrl() {
  const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
  return `${protocol}//${window.location.host}/ws`
}

type Handlers = {
  onConnected: () => void
  onDisconnected: () => void
  onState: (state: PlayerState) => void
}

export class PlayerClient {
  private readonly handlers: Handlers
  private socket: WebSocket | null = null
  private retryTimer: number | undefined

  constructor(handlers: Handlers) {
    this.handlers = handlers
  }

  connect() {
    document.addEventListener('visibilitychange', this.handleVisibility)
    this.openSocket()
  }

  disconnect() {
    document.removeEventListener('visibilitychange', this.handleVisibility)
    this.closeSocket()
  }

  send(cmd: PlayerCommand) {
    if (this.socket?.readyState === WebSocket.OPEN) {
      this.socket.send(JSON.stringify(cmd))
    }
  }

  private handleVisibility = () => {
    if (document.hidden) {
      this.closeSocket()
    } else this.openSocket()
  }

  private openSocket() {
    this.closeSocket()

    const socket = new WebSocket(getSocketUrl())
    this.socket = socket

    this.socket.addEventListener('open', () => {
      this.handlers.onConnected()
    })

    this.socket.addEventListener('message', (event) => {
      this.handlers.onState(JSON.parse(event.data))
    })

    this.socket.addEventListener('close', () => {
      if (socket !== this.socket) return
      this.handlers.onDisconnected()
      this.retryTimer = setTimeout(() => this.openSocket(), 1000)
    })
  }

  private closeSocket() {
    clearTimeout(this.retryTimer)
    this.socket?.close()
    this.socket = null
    this.handlers.onDisconnected()
  }
}
