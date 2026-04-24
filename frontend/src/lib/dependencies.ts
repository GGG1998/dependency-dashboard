import { api } from './api'
import type { DependencyList } from '../types/dependency'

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
