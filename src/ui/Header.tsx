type Props = {
  connected: boolean
}

export function Header({ connected }: Props) {
  return (
    <header className="flex items-center justify-between px-1">
      <h1 className="text-base font-semibold tracking-tight text-white">
        raspcast
      </h1>
      <div className="flex items-center gap-2">
        <span
          className={`h-2 w-2 rounded-full transition-colors ${
            connected
              ? 'bg-emerald-400 shadow-[0_0_6px_rgba(52,211,153,0.5)]'
              : 'bg-amber-400 shadow-[0_0_6px_rgba(251,191,36,0.4)] animate-pulse'
          }`}
        />
        <span className="text-xs text-slate-500">
          {connected ? 'Connected' : 'Connecting…'}
        </span>
      </div>
    </header>
  )
}
