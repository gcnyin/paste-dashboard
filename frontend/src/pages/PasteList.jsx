import { useState, useEffect, useCallback } from 'react'
import { Link, useSearchParams } from 'react-router-dom'
import { fetchPastes } from '../api'

function expireLabel(expiresAt) {
  if (!expiresAt) return ''
  const delta = new Date(expiresAt) - new Date()
  if (delta <= 0) return 'Expired'
  const hours = Math.floor(delta / 3600000)
  if (hours >= 24) return `${Math.floor(hours / 24)}d`
  if (hours >= 1) return `${hours}h`
  const minutes = Math.floor(delta / 60000)
  if (minutes >= 1) return `${minutes}m`
  return '<1m'
}

function truncate(text, max = 120) {
  if (!text) return ''
  return text.length > max ? text.slice(0, max) + '\u2026' : text
}

function fmtDate(dateStr) {
  const d = new Date(dateStr)
  const now = Date.now()
  if (now - d.getTime() < 86400000) {
    return d.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })
  }
  return d.toLocaleDateString([], {
    month: 'short', day: 'numeric',
    year: d.getFullYear() !== new Date().getFullYear() ? 'numeric' : undefined,
  })
}

function SkeletonCard() {
  return (
    <div className="rounded-lg p-5" style={{ border: '1px solid #ebebeb', background: '#fff' }}>
      <div className="skeleton-shimmer h-4 w-3/5 rounded mb-2" />
      <div className="skeleton-shimmer h-3.5 w-full rounded mb-1" />
      <div className="skeleton-shimmer h-3.5 w-4/5 rounded mb-3" />
      <div className="flex justify-between pt-3" style={{ borderTop: '1px solid #f0f0f0' }}>
        <div className="skeleton-shimmer h-3 w-24 rounded" />
        <div className="skeleton-shimmer h-3 w-12 rounded" />
      </div>
    </div>
  )
}

export default function PasteList() {
  const [searchParams, setSearchParams] = useSearchParams()
  const page = parseInt(searchParams.get('page') || '1', 10)
  const search = searchParams.get('search') || ''

  const [data, setData] = useState(null)
  const [inputSearch, setInputSearch] = useState(search)
  const [loading, setLoading] = useState(true)

  const load = useCallback(async () => {
    setLoading(true)
    try {
      const result = await fetchPastes(page, search)
      setData(result)
    } catch { setData(null) }
    setLoading(false)
  }, [page, search])

  useEffect(() => { load() }, [load])

  const doSearch = (e) => { e.preventDefault(); setSearchParams({ search: inputSearch, page: '1' }) }
  const goPage = (p) => {
    const params = {}
    if (search) params.search = search
    params.page = String(p)
    setSearchParams(params)
  }

  return (
    <div>
      {/* Header */}
      <div className="flex items-center justify-between gap-3 mb-6">
        <h1 className="text-xl font-bold tracking-tight" style={{ letterSpacing: '-0.5px' }}>Pastes</h1>
        <Link
          to="/new"
          className="no-underline inline-flex items-center gap-1.5 px-4 text-sm font-semibold"
          style={{
            background: '#171717', color: '#fff',
            borderRadius: 100, lineHeight: '32px', letterSpacing: '-0.14px',
          }}
        >
          + New
        </Link>
      </div>

      {/* Search */}
      <form onSubmit={doSearch} className="flex flex-col sm:flex-row gap-2 mb-8">
        <div className="relative flex-1">
          <input
            type="text"
            placeholder="Search pastes..."
            value={inputSearch}
            onChange={(e) => setInputSearch(e.target.value)}
            className="w-full text-sm"
            style={{
              fontFamily: 'inherit',
              padding: '8px 12px',
              border: '1px solid #ebebeb',
              borderRadius: 6,
              background: '#fafafa',
              color: '#171717',
              outline: 'none',
            }}
            onFocus={(e) => { e.target.style.background = '#fff'; e.target.style.borderColor = '#171717' }}
            onBlur={(e) => { e.target.style.background = '#fafafa'; e.target.style.borderColor = '#ebebeb' }}
          />
        </div>
        <button
          type="submit"
          className="w-full sm:w-auto text-sm font-semibold cursor-pointer"
          style={{
            fontFamily: 'inherit',
            background: '#171717', color: '#fff',
            borderRadius: 6, padding: '8px 20px',
            border: 'none', lineHeight: '20px',
          }}
        >
          Search
        </button>
      </form>

      {/* Loading */}
      {loading && <div className="space-y-3">{Array.from({ length: 4 }).map((_, i) => <SkeletonCard key={i} />)}</div>}

      {/* Empty */}
      {!loading && data && data.pastes.length === 0 && (
        <div className="flex flex-col items-center justify-center py-16 text-sm" style={{ color: '#888' }}>
          {search ? (
            <>
              <p className="mb-1">No pastes match your search.</p>
              <button
                onClick={() => { setInputSearch(''); setSearchParams({ page: '1' }) }}
                className="text-xs underline cursor-pointer"
                style={{ color: '#0070f3', fontFamily: 'inherit', background: 'none', border: 'none', padding: 0 }}
              >
                Clear search
              </button>
            </>
          ) : (
            <>
              <p className="mb-3">No pastes yet.</p>
              <Link to="/new" className="no-underline text-sm font-medium" style={{ color: '#0070f3' }}>
                Create your first paste
              </Link>
            </>
          )}
        </div>
      )}

      {/* List */}
      {!loading && data && data.pastes.length > 0 && (
        <>
          <div className="space-y-3">
            {data.pastes.map((paste) => {
              const et = expireLabel(paste.expires_at)
              return (
                <Link
                  key={paste.id}
                  to={`/pastes/${paste.id}`}
                  className="block no-underline rounded-lg p-5 transition-shadow"
                  style={{
                    background: '#fff',
                    border: '1px solid #ebebeb',
                    color: 'inherit',
                  }}
                >
                  <div className="flex flex-col gap-0.5">
                    <div className="flex items-start justify-between gap-3">
                      <h3 className="text-sm font-semibold leading-snug" style={{ color: '#171717', letterSpacing: '-0.14px' }}>
                        {paste.title || <span style={{ color: '#888', fontWeight: 400 }}>Untitled</span>}
                      </h3>
                      {et && (
                        <span className="shrink-0 text-xs" style={{ color: '#888', whiteSpace: 'nowrap' }}>
                          {et}
                        </span>
                      )}
                    </div>
                    <p className="text-sm leading-snug line-clamp-2" style={{ color: '#4d4d4d' }}>
                      {truncate(paste.body)}
                    </p>
                    <span className="text-xs mt-1" style={{ color: '#a1a1a1' }}>
                      {fmtDate(paste.created_at)}
                    </span>
                  </div>
                </Link>
              )
            })}
          </div>

          {/* Pagination */}
          {data.total_pages > 1 && (
            <div className="flex items-center justify-center gap-3 mt-8 pb-4">
              <button
                disabled={page <= 1}
                onClick={() => goPage(page - 1)}
                className="text-sm font-medium cursor-pointer"
                style={{
                  fontFamily: 'inherit',
                  background: page <= 1 ? '#f5f5f5' : '#fff',
                  color: page <= 1 ? '#a1a1a1' : '#171717',
                  border: `1px solid ${page <= 1 ? '#ebebeb' : '#ebebeb'}`,
                  borderRadius: 6, padding: '6px 14px',
                  lineHeight: '20px',
                }}
              >
                ← Prev
              </button>
              <span className="text-sm" style={{ color: '#888' }}>{data.page}/{data.total_pages}</span>
              <button
                disabled={page >= data.total_pages}
                onClick={() => goPage(page + 1)}
                className="text-sm font-medium cursor-pointer"
                style={{
                  fontFamily: 'inherit',
                  background: page >= data.total_pages ? '#f5f5f5' : '#fff',
                  color: page >= data.total_pages ? '#a1a1a1' : '#171717',
                  border: `1px solid ${page >= data.total_pages ? '#ebebeb' : '#ebebeb'}`,
                  borderRadius: 6, padding: '6px 14px',
                  lineHeight: '20px',
                }}
              >
                Next →
              </button>
            </div>
          )}
        </>
      )}
    </div>
  )
}
