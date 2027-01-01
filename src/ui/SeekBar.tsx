import { formatTime } from './formatTime'

type Props = {
  position: number
  duration: number
  disabled: boolean
  onSeek: (percent: number) => void
}

export function SeekBar({ position, duration, disabled, onSeek }: Props) {
  const percent = duration > 0 ? Math.min((position / duration) * 100, 100) : 0

  return (
    <div className="mt-4">
      <input
        className="seek-range"
        type="range"
        min="0"
        max="100"
        step="1"
        value={percent}
        onChange={(e) => onSeek(Number(e.target.value))}
        disabled={disabled}
        style={{
          background: `linear-gradient(to right, rgba(244,63,94,0.7) ${percent}%, rgba(255,255,255,0.08) ${percent}%)`,
        }}
      />
      <div className="mt-1 flex justify-between">
        <span className="text-[11px] tabular-nums text-slate-500">
          {formatTime(position)}
        </span>
        <span className="text-[11px] tabular-nums text-slate-500">
          {formatTime(duration)}
        </span>
      </div>
    </div>
  )
}
