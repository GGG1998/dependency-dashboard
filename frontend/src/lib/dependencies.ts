import { api } from './api'
import type { Dependency, DependencyList } from '../types/dependency'

export type ListParams = {
  name?: string
  minOpenssfScore?: number
  limit?: number
  offset?: number
  sort?: string
}

export function listDependencies(params: ListParams = {}): Promise<DependencyList> {
  const qs = new URLSearchParams()
  if (params.name) qs.set('name', params.name)
  if (params.minOpenssfScore != null) qs.set('min_openssf_score', String(params.minOpenssfScore))
  if (params.limit != null) qs.set('limit', String(params.limit))
  if (params.offset != null) qs.set('offset', String(params.offset))
  if (params.sort) qs.set('sort', params.sort)
  const suffix = qs.toString() ? `?${qs.toString()}` : ''
  return api<DependencyList>(`/v1/dependencies${suffix}`)
}

export type LookupParams = { type?: string; name: string; version?: string }

export function lookupDependency(params: LookupParams): Promise<Dependency> {
  const qs = new URLSearchParams()
  if (params.type) qs.set('type', params.type)
  qs.set('name', params.name)
  if (params.version) qs.set('version', params.version)
  return api<Dependency>(`/v1/dependencies/lookup?${qs.toString()}`)
}

export type ParsedQuery = { type?: string; name: string; version?: string }

/**
 * Parses a search input of the form `[type/]name[@version]`. A leading `@`
 * (scoped npm package) is preserved as part of the name. Returns null when the
 * input is blank.
 */
export function parseLookupQuery(raw: string): ParsedQuery | null {
  const trimmed = raw.trim()
  if (!trimmed) return null

  let rest = trimmed
  let type: string | undefined
  // Only treat the first `/` as a type separator when it is NOT part of a
  // scoped npm package (e.g. `@babel/core`).
  if (!trimmed.startsWith('@')) {
    const slash = trimmed.indexOf('/')
    if (slash > 0) {
      const maybeType = trimmed.slice(0, slash)
      if (/^[A-Za-z][A-Za-z0-9_-]{0,31}$/.test(maybeType)) {
        type = maybeType
        rest = trimmed.slice(slash + 1)
      }
    }
  }

  // Split name@version on the LAST `@` that is not at position 0.
  let name = rest
  let version: string | undefined
  const at = rest.lastIndexOf('@')
  if (at > 0) {
    name = rest.slice(0, at)
    const v = rest.slice(at + 1)
    if (v) version = v
  }

  if (!name) return null
  return { type, name, version }
}
