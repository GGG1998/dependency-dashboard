import { useEffect, useState } from 'react'
import { api } from './lib/api'

function App() {
  const [health, setHealth] = useState<string>('checking...')

  useEffect(() => {
    api<{ status: string }>('/health')
      .then((d) => setHealth(d.status))
      .catch((e) => setHealth(`error: ${e.message}`))
  }, [])

  return (
    <main className="min-h-screen bg-slate-50 text-slate-900 flex items-center justify-center p-8">
      <div className="max-w-xl w-full bg-white rounded-2xl shadow p-8 space-y-4">
        <h1 className="text-3xl font-bold text-blue-600">Dependency Dashboard</h1>
        <p className="text-slate-600">
          React + TypeScript + Tailwind + Vite, talking to a Go + SQLite backend.
        </p>
        <div className="rounded-lg bg-slate-100 px-4 py-3 font-mono text-sm">
          GET /api/health → <span className="font-semibold">{health}</span>
        </div>
      </div>
    </main>
  )
}

export default App
