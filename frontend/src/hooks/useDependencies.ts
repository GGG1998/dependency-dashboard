import { useEffect, useState } from 'react'
import { listDependencies } from '../lib/dependencies'
import type { DependencyList } from '../types/dependency'

type State =
  | { status: 'loading'; name: string; data: DependencyList | null; error: null }
  | { status: 'ready'; name: string; data: DependencyList; error: null }
  | { status: 'error'; name: string; data: null; error: string }

export function useDependencies(name: string) {
  const [state, setState] = useState<State>({ status: 'loading', name, data: null, error: null })

  useEffect(() => {
    let cancelled = false
    listDependencies({ name: name.trim() || undefined, limit: 200, sort: '-last_updated_at' })
      .then((d) => {
        if (!cancelled) setState({ status: 'ready', name, data: d, error: null })
      })
      .catch((e: unknown) => {
        if (!cancelled) {
          setState({ status: 'error', name, data: null, error: e instanceof Error ? e.message : String(e) })
        }
      })
    return () => {
      cancelled = true
    }
  }, [name])

  const loading = state.name !== name || state.status === 'loading'
  return { data: state.data, loading, error: state.status === 'error' ? state.error : null }
}
