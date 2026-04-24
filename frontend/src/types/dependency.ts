export type Dependency = {
  type: string
  name: string
  version: string | null
  openssf_score: number | null
  last_updated_at: string
}

export type DependencyList = {
  items: Dependency[]
  total: number
  limit: number
  offset: number
}
