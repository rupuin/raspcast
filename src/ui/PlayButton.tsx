import { Pause, Play } from 'lucide-react'

type Props = {
  playing: boolean
  disabled: boolean
  onClick: () => void
}

export function PlayButton({ playing, disabled, onClick }: Props) {
  return (
    <button
      type="button"
      onClick={onClick}
      disabled={disabled}
      className="mx-1 flex h-14 w-14 items-center justify-center rounded-full bg-rose-500 text-white shadow-lg shadow-rose-600/25 transition hover:bg-rose-400 hover:shadow-rose-600/35 active:scale-95 disabled:opacity-25 disabled:shadow-none disabled:cursor-not-allowed"
    >
      {playing ? (
        <Pause className="h-6 w-6" strokeWidth={2.5} fill="currentColor" />
      ) : (
        <Play
          className="h-6 w-6 translate-x-0.5"
          strokeWidth={2.5}
          fill="currentColor"
        />
      )}
    </button>
  )
}
