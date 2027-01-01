import { Link2, Play } from 'lucide-react'
import {
  type ClipboardEvent,
  type SyntheticEvent,
  useRef,
  useState,
} from 'react'
import type { PlayerState } from '../api/player'

type Props = {
  status: PlayerState['status']
  mediaUrl: string
  onPlay: (url: string) => void
}

export function UrlBar({ status, mediaUrl, onPlay }: Props) {
  const [url, setUrl] = useState('')
  const [editing, setEditing] = useState(false)
  const inputRef = useRef<HTMLInputElement>(null)

  const expanded = status === 'idle' || editing
  const loading = status === 'loading'

  const play = (url: string) => {
    onPlay(url)
    inputRef.current?.blur()
  }

  const handleSubmit = (e: SyntheticEvent) => {
    e.preventDefault()
    const trimmed = url.trim()
    if (trimmed) play(trimmed)
  }

  const handlePaste = (e: ClipboardEvent<HTMLInputElement>) => {
    e.preventDefault()
    const pasted = e.clipboardData.getData('text').trim()
    if (pasted) {
      setUrl(pasted)
      play(pasted)
    }
  }

  return (
    <form
      onSubmit={handleSubmit}
      onFocus={() => setEditing(true)}
      onBlur={() => setEditing(false)}
      className={`flex items-center border bg-white/5 backdrop-blur-sm transition-all duration-300 ease-out ${
        expanded
          ? 'gap-3 rounded-2xl px-4 py-3 border-white/8 focus-within:border-rose-500/25'
          : `gap-2 rounded-full px-3 py-2 cursor-pointer hover:bg-white/8 ${
              loading
                ? 'border-rose-500/30 glow-loading'
                : 'border-white/8 hover:border-white/12'
            }`
      }`}
    >
      <Link2
        className={`shrink-0 transition-all duration-300 ${
          expanded ? 'h-4 w-4 text-slate-500' : 'h-3 w-3 text-slate-600'
        }`}
        strokeWidth={1.6}
      />

      <div className="relative flex-1 min-w-0">
        <input
          ref={inputRef}
          className={`w-full bg-transparent text-sm text-white outline-none placeholder:text-slate-600 transition-opacity duration-200 ${
            expanded ? 'opacity-100' : 'opacity-0'
          }`}
          type="url"
          value={url}
          onChange={(e) => setUrl(e.target.value)}
          onFocus={(e) => e.currentTarget.select()}
          onPaste={handlePaste}
          placeholder="Paste media URL..."
        />
        <span
          className={`pointer-events-none absolute inset-0 flex items-center text-xs truncate select-none transition-opacity duration-200 ${
            expanded
              ? 'opacity-0'
              : loading
                ? 'opacity-100 text-rose-400/70'
                : 'opacity-100 text-slate-500'
          }`}
        >
          {loading ? 'Loading media...' : mediaUrl || 'No media loaded'}
        </span>
      </div>

      <button
        type="submit"
        tabIndex={expanded ? 0 : -1}
        onMouseDown={(e) => e.preventDefault()}
        disabled={!url.trim()}
        className={`shrink-0 rounded-xl bg-rose-500/15 text-rose-400 transition-all duration-200 ease-out hover:bg-rose-500/25 disabled:opacity-20 disabled:cursor-not-allowed overflow-hidden ${
          expanded ? 'max-w-[2.5rem] p-2 opacity-100' : 'max-w-0 p-0 opacity-0'
        }`}
      >
        <Play
          className="h-3.5 w-3.5 shrink-0"
          strokeWidth={2.5}
          fill="currentColor"
        />
      </button>
    </form>
  )
}
