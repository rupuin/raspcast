import { AlertCircle } from 'lucide-react'

type Props = {
  message: string
}

export function ErrorMessage({ message }: Props) {
  return (
    <div className="flex items-start gap-2.5 rounded-2xl border border-red-400/15 bg-red-500/8 px-4 py-3">
      <AlertCircle
        className="mt-0.5 h-4 w-4 shrink-0 text-red-300"
        strokeWidth={1.6}
      />
      <p className="text-sm text-red-200/90">{message}</p>
    </div>
  )
}
