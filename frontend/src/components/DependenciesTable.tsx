import type { Dependency } from '../types/dependency'

type Props = {
  items: Dependency[]
  loading: boolean
}

function scoreBadgeClass(score: number): string {
  if (score < 4) return 'bg-red-100 text-red-800'
  if (score < 7) return 'bg-amber-100 text-amber-800'
  return 'bg-emerald-100 text-emerald-800'
}

function ScoreCell({ score }: { score: number | null }) {
  if (score == null) return <span className="text-slate-400">—</span>
  return (
    <span
      className={`inline-block rounded-full px-2.5 py-0.5 text-xs font-semibold tabular-nums ${scoreBadgeClass(score)}`}
    >
      {score.toFixed(2)}
    </span>
  )
}

export function DependenciesTable({ items, loading }: Props) {
  return (
    <div className="overflow-hidden rounded-xl border border-slate-200 bg-white shadow-sm">
      <table className="min-w-full divide-y divide-slate-200">
        <thead className="bg-slate-50">
          <tr>
            <th className="px-4 py-3 text-left text-xs font-semibold uppercase tracking-wide text-slate-600">Name</th>
            <th className="px-4 py-3 text-left text-xs font-semibold uppercase tracking-wide text-slate-600">Version</th>
            <th className="px-4 py-3 text-left text-xs font-semibold uppercase tracking-wide text-slate-600">OpenSSF score</th>
            <th className="px-4 py-3 text-left text-xs font-semibold uppercase tracking-wide text-slate-600">Last updated</th>
          </tr>
        </thead>
        <tbody className="divide-y divide-slate-100">
          {loading && items.length === 0 ? (
            Array.from({ length: 5 }).map((_, i) => (
              <tr key={i}>
                <td className="px-4 py-3" colSpan={4}>
                  <div className="h-4 w-full animate-pulse rounded bg-slate-100" />
                </td>
              </tr>
            ))
          ) : items.length === 0 ? (
            <tr>
              <td className="px-4 py-8 text-center text-sm text-slate-500" colSpan={4}>
                No dependencies to show.
              </td>
            </tr>
          ) : (
            items.map((d) => (
              <tr key={`${d.name}@${d.version ?? ''}`} className="hover:bg-slate-50">
                <td className="px-4 py-2.5 text-sm font-medium text-slate-900">{d.name}</td>
                <td className="px-4 py-2.5 text-sm text-slate-700">{d.version ?? <span className="text-slate-400">—</span>}</td>
                <td className="px-4 py-2.5 text-sm"><ScoreCell score={d.openssf_score} /></td>
                <td className="px-4 py-2.5 text-sm text-slate-600">
                  {new Date(d.last_updated_at).toLocaleString()}
                </td>
              </tr>
            ))
          )}
        </tbody>
      </table>
    </div>
  )
}
