import { useEffect, useState } from 'react'

type Props = {
  onChange: (minScore: number | null) => void
  delayMs?: number
}

export function ScoreFilter({ onChange, delayMs = 200 }: Props) {
  const [value, setValue] = useState<number | null>(null)

  useEffect(() => {
    const t = setTimeout(() => onChange(value), delayMs)
    return () => clearTimeout(t)
  }, [value, delayMs, onChange])

  const display = value == null ? 'Any' : `≥ ${value.toFixed(1)}`

  return (
    <div className="rounded-lg border border-slate-300 bg-white px-4 py-3 shadow-sm">
      <div className="flex items-center justify-between">
        <label htmlFor="min-score" className="text-sm font-medium text-slate-700">
          Min OpenSSF score
        </label>
        <div className="flex items-center gap-3">
          <span className="text-sm tabular-nums text-slate-600">{display}</span>
          {value != null && (
            <button
              type="button"
              onClick={() => setValue(null)}
              className="text-xs text-blue-600 hover:underline"
            >
              Clear
            </button>
          )}
        </div>
      </div>
      <input
        id="min-score"
        type="range"
        min={0}
        max={10}
        step={0.5}
        value={value ?? 0}
        onChange={(e) => setValue(Number(e.target.value))}
        className="mt-2 w-full accent-blue-600"
      />
      <div className="mt-1 flex justify-between text-[10px] text-slate-400">
        <span>0</span>
        <span>2</span>
        <span>4</span>
        <span>6</span>
        <span>8</span>
        <span>10</span>
      </div>
    </div>
  )
}
