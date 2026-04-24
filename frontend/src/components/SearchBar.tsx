import { useEffect, useState } from 'react'

type Props = {
  onChange: (name: string) => void
  delayMs?: number
}

export function SearchBar({ onChange, delayMs = 250 }: Props) {
  const [value, setValue] = useState('')

  useEffect(() => {
    const t = setTimeout(() => onChange(value), delayMs)
    return () => clearTimeout(t)
  }, [value, delayMs, onChange])

  return (
    <label className="block">
      <span className="sr-only">Search by name</span>
      <input
        type="search"
        value={value}
        onChange={(e) => setValue(e.target.value)}
        placeholder="Search dependencies by name…"
        className="w-full rounded-lg border border-slate-300 bg-white px-4 py-2.5 text-sm shadow-sm focus:border-blue-500 focus:outline-none focus:ring-2 focus:ring-blue-200"
      />
    </label>
  )
}
