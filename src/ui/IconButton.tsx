import type { LucideIcon } from 'lucide-react'

const toneClasses = {
  normal: 'text-slate-400 hover:text-white hover:bg-white/8',
  danger: 'text-slate-500 hover:text-red-300 hover:bg-white/8',
  pressed: 'text-slate-300 bg-white/8',
  highlighted: 'text-rose-400 hover:bg-rose-500/10',
}

type Props = {
  icon: LucideIcon
  tone?: keyof typeof toneClasses
  disabled: boolean
  onClick: () => void
}

export function IconButton({
  icon: Icon,
  tone = 'normal',
  disabled,
  onClick,
}: Props) {
  return (
    <button
      type="button"
      onClick={onClick}
      disabled={disabled}
      className={`rounded-xl p-2.5 transition disabled:opacity-20 disabled:cursor-not-allowed ${toneClasses[tone]}`}
    >
      <Icon className="h-5 w-5" strokeWidth={1.5} />
    </button>
  )
}
