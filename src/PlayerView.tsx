import { Captions, FastForward, Rewind, Square } from 'lucide-react'
import { useEffect, useState } from 'react'
import {
  initialPlayerState,
  PlayerClient,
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
  const [player, setPlayer] = useState<PlayerState>(initialPlayerState)
  const [clientConnected, setClientConnected] = useState(false)
  const [subtitlesOpen, setSubtitlesOpen] = useState(false)
  const [subtitlesLoaded, setSubtitlesLoaded] = useState(false)
  const [subtitlesVisible, setSubtitlesVisible] = useState(true)
  const [client] = useState(
    () =>
      new PlayerClient({
        onConnected: () => setClientConnected(true),
        onDisconnected: () => setClientConnected(false),
        onState: (state) => setPlayer(state),
      }),
  )

  const loaded = player.status === 'loaded'

  useEffect(() => {
    client.connect()
    return () => client.disconnect()
  }, [client])

  const playUrl = (url: string) => client.send({ type: 'play', url })
  const togglePause = () => client.send({ type: 'pause' })
  const stop = () => client.send({ type: 'stop' })
  const skip = (seconds: number) => client.send({ type: 'skip', seconds })
  const seek = (percent: number) => client.send({ type: 'seek', percent })
  const setVolume = (value: number) => client.send({ type: 'volume', value })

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
        <Header connected={clientConnected} />
        <UrlBar
          status={player.status}
          mediaUrl={player.media.url}
          onPlay={playUrl}
        />

        <section className="rounded-3xl border border-white/8 bg-white/[0.04] px-5 pt-5 pb-4 backdrop-blur-xl shadow-2xl shadow-black/20">
          <TrackInfo media={player.media} loaded={loaded} />
          <SeekBar
            position={player.media.position}
            duration={player.media.duration}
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
                playing={loaded && !player.media.paused}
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
