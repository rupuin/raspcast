import type { PlayerState } from '../api/player'

type Props = {
  media: PlayerState['media']
  loaded: boolean
}

export function TrackInfo({ media, loaded }: Props) {
  return (
    <>
      <div className="min-h-[2.5rem]">
        <h2 className="text-lg font-semibold tracking-tight text-white leading-snug line-clamp-2">
          {media.title || 'Nothing playing'}
        </h2>
        {media.url && (
          <p className="mt-1 text-xs text-slate-500 truncate">{media.url}</p>
        )}
      </div>

      {loaded && (
        <div className="mt-2.5 flex items-center gap-1.5">
          <span
            className={`h-1.5 w-1.5 rounded-full ${
              media.paused ? 'bg-rose-500' : 'bg-emerald-400 animate-pulse'
            }`}
          />
          <span className="text-[11px] font-medium text-slate-400 uppercase tracking-wider">
            {media.paused ? 'Paused' : 'Playing'}
          </span>
        </div>
      )}
    </>
  )
}
