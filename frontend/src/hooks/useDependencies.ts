import { useEffect, useState } from 'react'
import { listDependencies, lookupDependency, parseLookupQuery } from '../lib/dependencies'
import type { DependencyList } from '../types/dependency'

type Filters = { name: string; minScore: number | null }

type State =
  | { status: 'loading'; filters: Filters; data: DependencyList | null; error: null; lookedUp: boolean }
  | { status: 'ready'; filters: Filters; data: DependencyList; error: null; lookedUp: boolean }
  | { status: 'error'; filters: Filters; data: null; error: string; lookedUp: boolean }

const sameFilters = (a: Filters, b: Filters) => a.name === b.name && a.minScore === b.minScore

export function useDependencies(name: string, minScore: number | null) {
  const filters: Filters = { name, minScore }
  const [state, setState] = useState<State>({
    status: 'loading',
    filters,
    data: null,
    error: null,
    lookedUp: false,
  })

  useEffect(() => {
    let cancelled = false
    const trimmed = name.trim()
    listDependencies({
      name: trimmed || undefined,
      minOpenssfScore: minScore ?? undefined,
      limit: 200,
      sort: '-last_updated_at',
    })
      .then(async (d) => {
        if (cancelled) return
        // Fall back to deps.dev lookup only when the user actually typed a
        // query, the list is empty, and no score filter is active (which
        // would hide a lookup result anyway).
        const parsed = parseLookupQuery(trimmed)
        if (d.total === 0 && parsed && minScore === null) {
          try {
            const dep = await lookupDependency(parsed)
            if (cancelled) return
            setState({
              status: 'ready',
              filters,
              data: { items: [dep], total: 1, limit: d.limit, offset: 0 },
              error: null,
              lookedUp: true,
            })
            return
          } catch {
            // Fall through: show the empty list rather than surfacing the
            // lookup error — the user's query may just not be a real package.
          }
        }
        if (!cancelled) {
          setState({ status: 'ready', filters, data: d, error: null, lookedUp: false })
        }
      })
      .catch((e: unknown) => {
        if (!cancelled) {
          setState({
            status: 'error',
            filters,
            data: null,
            error: e instanceof Error ? e.message : String(e),
            lookedUp: false,
          })
        }
      })
    return () => {
      cancelled = true
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [name, minScore])

  const loading = !sameFilters(state.filters, filters) || state.status === 'loading'
  return {
    data: state.data,
    loading,
    error: state.status === 'error' ? state.error : null,
    lookedUp: state.lookedUp,
  }
}
