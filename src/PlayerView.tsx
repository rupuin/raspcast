import { Captions, FastForward, Rewind, Square } from 'lucide-react'
import { useEffect, useRef, useState } from 'react'
import {
  getSocketUrl,
  initialPlayer,
  type PlayerCommand,
  type PlayerState,
} from './api/player'
import { HistoryList } from './HistoryList'
import { ErrorMessage } from './ui/ErrorMessage'
import { Header } from './ui/Header'
import { IconButton } from './ui/IconButton'
import { PlayButton } from './ui/PlayButton'
import { SeekBar } from './ui/SeekBar'
import { SubtitlePanel } from './ui/SubtitlePanel'
import { TrackInfo } from './ui/TrackInfo'
import { UrlBar } from './ui/UrlBar'
import { VolumeSlider } from './ui/VolumeSlider'

export function PlayerView() {
  const [player, setPlayer] = useState<PlayerState>(initialPlayer)
  const [socketConnected, setSocketConnected] = useState(false)
  const [subtitlesOpen, setSubtitlesOpen] = useState(false)
  const [subtitlesLoaded, setSubtitlesLoaded] = useState(false)
  const [subtitlesVisible, setSubtitlesVisible] = useState(true)
  const socketRef = useRef<WebSocket | null>(null)

  const { media } = player
  const loaded = player.status === 'loaded'

  useEffect(() => {
    const socket = new WebSocket(getSocketUrl())
    socketRef.current = socket
    socket.addEventListener('open', () => {
      setSocketConnected(true)
    })

    socket.addEventListener('message', (event) => {
      setPlayer(JSON.parse(event.data))
    })

    socket.addEventListener('close', () => {
      setSocketConnected(false)
    })

    return () => socket.close()
  }, [])

  const sendToSocket = (cmd: PlayerCommand) => {
    if (socketRef.current?.readyState !== WebSocket.OPEN) return
    socketRef.current?.send(JSON.stringify(cmd))
  }

  const playUrl = (url: string) => sendToSocket({ type: 'play', url })
  const togglePause = () => sendToSocket({ type: 'pause' })
  const stop = () => sendToSocket({ type: 'stop' })
  const skip = (seconds: number) => sendToSocket({ type: 'skip', seconds })
  const seek = (percent: number) => sendToSocket({ type: 'seek', percent })
  const setVolume = (value: number) => sendToSocket({ type: 'volume', value })

  const loadSubtitles = () => {
    // TODO: send subtitle load command via websocket
    setSubtitlesLoaded(true)
  }

  const removeSubtitles = () => {
    // TODO: send subtitle remove command
    setSubtitlesLoaded(false)
    setSubtitlesOpen(false)
    setSubtitlesVisible(true)
  }

  const subtitlesTone = subtitlesLoaded
    ? 'highlighted'
    : subtitlesOpen
      ? 'pressed'
      : 'normal'

  return (
    <main className="min-h-dvh flex items-start justify-center px-4 py-8">
      <div className="w-full max-w-md flex flex-col gap-3">
        <Header connected={socketConnected} />
        <UrlBar status={player.status} mediaUrl={media.url} onPlay={playUrl} />

        <section className="rounded-3xl border border-white/8 bg-white/[0.04] px-5 pt-5 pb-4 backdrop-blur-xl shadow-2xl shadow-black/20">
          <TrackInfo media={media} loaded={loaded} />
          <SeekBar
            position={media.position}
            duration={media.duration}
            disabled={!loaded}
            onSeek={seek}
          />
          <div className="mt-4 flex items-center">
            <div className="flex flex-1 items-center justify-center gap-1.5">
              <IconButton
                icon={Captions}
                tone={subtitlesTone}
                disabled={!loaded}
                onClick={() => setSubtitlesOpen((open) => !open)}
              />
              <IconButton
                icon={Rewind}
                disabled={!loaded}
                onClick={() => skip(-5)}
              />
              <PlayButton
                playing={loaded && !media.paused}
                disabled={!loaded}
                onClick={togglePause}
              />
              <IconButton
                icon={FastForward}
                disabled={!loaded}
                onClick={() => skip(5)}
              />
              <IconButton
                icon={Square}
                tone="danger"
                disabled={!loaded}
                onClick={stop}
              />
            </div>
            <VolumeSlider value={player.volume} onChange={setVolume} />
          </div>
        </section>

        <SubtitlePanel
          open={subtitlesOpen}
          loaded={subtitlesLoaded}
          visible={subtitlesVisible}
          onLoad={loadSubtitles}
          onRemove={removeSubtitles}
          onToggleVisible={() => setSubtitlesVisible((visible) => !visible)}
          onClose={() => setSubtitlesOpen(false)}
        />
        {player.loadError && <ErrorMessage message={player.loadError} />}
        <HistoryList onPlay={playUrl} />
      </div>
    </main>
  )
}
