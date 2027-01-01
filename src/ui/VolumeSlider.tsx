import { Volume2, VolumeX } from 'lucide-react'

type Props = {
  value: number
  onChange: (value: number) => void
}

export function VolumeSlider({ value, onChange }: Props) {
  const Icon = value === 0 ? VolumeX : Volume2

  return (
    <div className="flex flex-col items-center gap-1.5 border-l border-white/8 pl-3 ml-1">
      <Icon className="h-3.5 w-3.5 text-slate-500" strokeWidth={1.5} />
      <input
        className="volume-range"
        type="range"
        min="0"
        max="100"
        step="1"
        value={value}
        onChange={(e) => onChange(Number(e.target.value))}
        style={{
          background: `linear-gradient(to top, rgba(148,163,184,0.5) 0%, rgba(244,63,94,0.6) ${value}%, rgba(255,255,255,0.06) ${value}%)`,
        }}
      />
      <span className="w-6 text-center text-[10px] font-medium tabular-nums text-slate-600">
        {Math.round(value)}
      </span>
    </div>
  )
}
