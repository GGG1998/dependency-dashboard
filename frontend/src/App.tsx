import { useState } from 'react'
import { DependenciesTable } from './components/DependenciesTable'
import { ScoreChart } from './components/ScoreChart'
import { ScoreFilter } from './components/ScoreFilter'
import { SearchBar } from './components/SearchBar'
import { useDependencies } from './hooks/useDependencies'

function App() {
  const [name, setName] = useState('')
  const [minScore, setMinScore] = useState<number | null>(null)
  const { data, loading, error, lookedUp } = useDependencies(name, minScore)
  const items = data?.items ?? []

  return (
    <main className="min-h-screen bg-slate-50 text-slate-900">
      <div className="mx-auto max-w-6xl space-y-6 p-6 md:p-10">
        <header className="space-y-2">
          <h1 className="text-3xl font-bold text-blue-600">Dependency Dashboard</h1>
          <p className="text-slate-600">
            Tracked dependencies and their OpenSSF Scorecard results.
          </p>
        </header>

        <div className="grid gap-4 md:grid-cols-[2fr_1fr]">
          <SearchBar onChange={setName} />
          <ScoreFilter onChange={setMinScore} />
        </div>

        {error && (
          <div className="rounded-lg border border-red-200 bg-red-50 px-4 py-3 text-sm text-red-800">
            Failed to load dependencies: {error}
          </div>
        )}

        <div className="grid gap-6 lg:grid-cols-3">
          <div className="lg:col-span-2">
            <DependenciesTable items={items} loading={loading} />
            {data && (
              <p className="mt-2 text-xs text-slate-500">
                Showing {items.length} of {data.total}
                {lookedUp && ' — fetched from deps.dev'}
              </p>
            )}
          </div>
          <div className="lg:col-span-1">
            <ScoreChart items={items} />
          </div>
        </div>
      </div>
    </main>
  )
}

export default App
