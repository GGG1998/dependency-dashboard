import { Bar, BarChart, CartesianGrid, ResponsiveContainer, Tooltip, XAxis, YAxis } from 'recharts'
import type { Dependency } from '../types/dependency'

type Props = { items: Dependency[] }

const BUCKETS: { label: string; min: number; max: number }[] = [
  { label: '0–2', min: 0, max: 2 },
  { label: '2–4', min: 2, max: 4 },
  { label: '4–6', min: 4, max: 6 },
  { label: '6–8', min: 6, max: 8 },
  { label: '8–10', min: 8, max: 10.0001 },
]

export function ScoreChart({ items }: Props) {
  const scored = items.filter((d): d is Dependency & { openssf_score: number } => d.openssf_score != null)
  const unscored = items.length - scored.length
  const data = BUCKETS.map((b) => ({
    bucket: b.label,
    count: scored.filter((d) => d.openssf_score >= b.min && d.openssf_score < b.max).length,
  }))

  return (
    <div className="rounded-xl border border-slate-200 bg-white p-4 shadow-sm">
      <div className="mb-3 flex items-baseline justify-between">
        <h2 className="text-sm font-semibold text-slate-800">Score distribution</h2>
        <span className="text-xs text-slate-500">{scored.length} scored</span>
      </div>
      <div className="h-64 w-full">
        <ResponsiveContainer width="100%" height="100%">
          <BarChart data={data} margin={{ top: 8, right: 8, left: -16, bottom: 0 }}>
            <CartesianGrid strokeDasharray="3 3" stroke="#e2e8f0" vertical={false} />
            <XAxis dataKey="bucket" tick={{ fontSize: 12, fill: '#475569' }} />
            <YAxis allowDecimals={false} tick={{ fontSize: 12, fill: '#475569' }} />
            <Tooltip cursor={{ fill: '#f1f5f9' }} contentStyle={{ borderRadius: 8, borderColor: '#e2e8f0' }} />
            <Bar dataKey="count" fill="#2563eb" radius={[4, 4, 0, 0]} />
          </BarChart>
        </ResponsiveContainer>
      </div>
      {unscored > 0 && (
        <p className="mt-2 text-xs text-slate-500">{unscored} unscored (excluded from the chart)</p>
      )}
    </div>
  )
}
