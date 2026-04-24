import { useEffect, useState } from 'react'
import { listDependencies } from '../lib/dependencies'
import type { DependencyList } from '../types/dependency'

type Filters = { name: string; minScore: number | null }

type State =
  | { status: 'loading'; filters: Filters; data: DependencyList | null; error: null }
  | { status: 'ready'; filters: Filters; data: DependencyList; error: null }
  | { status: 'error'; filters: Filters; data: null; error: string }

const sameFilters = (a: Filters, b: Filters) => a.name === b.name && a.minScore === b.minScore

export function useDependencies(name: string, minScore: number | null) {
  const filters: Filters = { name, minScore }
  const [state, setState] = useState<State>({ status: 'loading', filters, data: null, error: null })

  useEffect(() => {
    let cancelled = false
    listDependencies({
      name: name.trim() || undefined,
      minOpenssfScore: minScore ?? undefined,
      limit: 200,
      sort: '-last_updated_at',
    })
      .then((d) => {
        if (!cancelled) setState({ status: 'ready', filters, data: d, error: null })
      })
      .catch((e: unknown) => {
        if (!cancelled) {
          setState({
            status: 'error',
            filters,
            data: null,
            error: e instanceof Error ? e.message : String(e),
          })
        }
      })
    return () => {
      cancelled = true
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [name, minScore])

  const loading = !sameFilters(state.filters, filters) || state.status === 'loading'
  return { data: state.data, loading, error: state.status === 'error' ? state.error : null }
}
