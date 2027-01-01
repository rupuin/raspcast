import { Captions, Eye, EyeOff, X } from 'lucide-react'
import { type SyntheticEvent, useState } from 'react'

type Props = {
  open: boolean
  loaded: boolean
  visible: boolean
  onLoad: (url: string) => void
  onRemove: () => void
  onToggleVisible: () => void
  onClose: () => void
}

export function SubtitlePanel({
  open,
  loaded,
  visible,
  onLoad,
  onRemove,
  onToggleVisible,
  onClose,
}: Props) {
  const [url, setUrl] = useState('')

  const handleSubmit = (e: SyntheticEvent) => {
    e.preventDefault()
    const trimmed = url.trim()
    if (trimmed) {
      onLoad(trimmed)
      setUrl('')
    }
  }

  return (
    <div
      className={`grid transition-all duration-250 ease-out ${
        open ? 'grid-rows-[1fr] opacity-100' : 'grid-rows-[0fr] opacity-0'
      }`}
    >
      <div className="overflow-hidden">
        <div className="rounded-2xl border border-white/8 bg-white/[0.04] px-4 py-3 backdrop-blur-xl">
          {loaded ? (
            <div className="flex items-center gap-2">
              <span className="flex items-center gap-1.5 rounded-md bg-rose-500/10 px-2 py-1 text-[11px] font-semibold text-rose-400 tracking-wide">
                <Captions className="h-3 w-3" strokeWidth={2} />
                CC
              </span>
              <div className="flex-1" />
              <button
                type="button"
                onClick={onToggleVisible}
                className={`flex items-center gap-1 rounded-lg px-2 py-1 text-[11px] font-medium transition ${
                  visible
                    ? 'bg-white/8 text-slate-300'
                    : 'text-slate-500 hover:text-slate-400'
                }`}
              >
                {visible ? (
                  <>
                    <Eye className="h-3 w-3" strokeWidth={1.8} />
                    Visible
                  </>
                ) : (
                  <>
                    <EyeOff className="h-3 w-3" strokeWidth={1.8} />
                    Hidden
                  </>
                )}
              </button>
              <button
                type="button"
                onClick={onRemove}
                className="rounded-lg p-1 text-slate-500 transition hover:text-red-300 hover:bg-white/8"
              >
                <X className="h-3.5 w-3.5" strokeWidth={2} />
              </button>
            </div>
          ) : (
            <form onSubmit={handleSubmit} className="flex items-center gap-2">
              <input
                className="flex-1 min-w-0 rounded-lg border border-white/8 bg-white/5 px-3 py-1.5 text-xs text-white outline-none placeholder:text-slate-600 focus:border-rose-500/25 transition-colors"
                type="url"
                value={url}
                onChange={(e) => setUrl(e.target.value)}
                placeholder="Subtitle URL (.srt, .vtt)"
              />
              <button
                type="submit"
                disabled={!url.trim()}
                className="shrink-0 rounded-lg bg-white/8 px-3 py-1.5 text-[11px] font-medium text-slate-300 transition hover:bg-white/12 disabled:opacity-30 disabled:cursor-not-allowed"
              >
                Load
              </button>
              <button
                type="button"
                onClick={onClose}
                className="shrink-0 rounded-lg p-1 text-slate-500 transition hover:text-slate-300"
              >
                <X className="h-3.5 w-3.5" strokeWidth={2} />
              </button>
            </form>
          )}
        </div>
      </div>
    </div>
  )
}
