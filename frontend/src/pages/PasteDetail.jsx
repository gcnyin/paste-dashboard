import { useState, useEffect } from 'react'
import { useParams, useNavigate, Link } from 'react-router-dom'
import { fetchPaste, deletePaste } from '../api'

export default function PasteDetail() {
  const { id } = useParams()
  const navigate = useNavigate()
  const [paste, setPaste] = useState(null)
  const [notFound, setNotFound] = useState(false)
  const [copied, setCopied] = useState(false)
  const [deleting, setDeleting] = useState(false)

  useEffect(() => {
    fetchPaste(id).then((data) => {
      if (data) setPaste(data)
      else setNotFound(true)
    })
  }, [id])

  const handleDelete = async () => {
    if (!window.confirm('Delete this paste? This cannot be undone.')) return
    setDeleting(true)
    try {
      await deletePaste(id)
      navigate('/', { replace: true })
    } catch {
      setDeleting(false)
    }
  }

  const handleCopy = async () => {
    if (!paste) return
    try {
      await navigator.clipboard.writeText(paste.body)
      setCopied(true)
      setTimeout(() => setCopied(false), 2000)
    } catch {
      const el = document.querySelector('.paste-body')
      if (el) {
        const range = document.createRange()
        range.selectNodeContents(el)
        const sel = window.getSelection()
        sel.removeAllRanges()
        sel.addRange(range)
      }
    }
  }

  // 404
  if (notFound) {
    return (
      <div className="flex flex-col items-center justify-center py-20 px-4 text-center">
        <div className="rounded-lg p-6 max-w-sm w-full" style={{ border: '1px solid #ebebeb' }}>
          <h1 className="text-3xl font-bold mb-3" style={{ color: '#ee0000' }}>404</h1>
          <p className="text-sm mb-1" style={{ color: '#4d4d4d' }}>This paste does not exist or has expired.</p>
          <p className="text-xs mb-6" style={{ color: '#888' }}>The link may be invalid or the paste has been removed.</p>
          <Link
            to="/"
            className="no-underline inline-flex items-center gap-1.5 px-4 text-sm font-semibold"
            style={{ background: '#171717', color: '#fff', borderRadius: 100, lineHeight: '32px' }}
          >
            ← Back to list
          </Link>
        </div>
      </div>
    )
  }

  // Loading
  if (!paste) {
    return (
      <div className="space-y-4">
        <div className="skeleton-shimmer h-3.5 w-20 rounded" />
        <div className="rounded-lg p-5" style={{ border: '1px solid #ebebeb' }}>
          <div className="flex justify-between items-start mb-5">
            <div className="space-y-2 flex-1">
              <div className="skeleton-shimmer h-5 w-3/5 rounded" />
              <div className="skeleton-shimmer h-3 w-2/5 rounded" />
            </div>
            <div className="skeleton-shimmer h-8 w-20 rounded shrink-0" />
          </div>
          <div className="skeleton-shimmer h-48 w-full rounded" />
        </div>
      </div>
    )
  }

  // Content
  return (
    <div>
      <Link
        to="/"
        className="no-underline inline-flex items-center gap-1 mb-5 text-sm font-medium"
        style={{ color: '#888' }}
      >
        ← Back to list
      </Link>

      <div className="rounded-lg overflow-hidden" style={{ border: '1px solid #ebebeb' }}>
        {/* Header */}
        <div className="flex flex-col sm:flex-row items-start justify-between gap-3 p-5 pb-4"
          style={{ borderBottom: '1px solid #ebebeb' }}
        >
          <div className="min-w-0 w-full sm:w-auto">
            <h1 className="text-base font-bold leading-snug break-words" style={{ color: '#171717', letterSpacing: '-0.14px' }}>
              {paste.title || <span style={{ color: '#888', fontWeight: 400 }}>Untitled</span>}
            </h1>
            <div className="flex flex-wrap items-center gap-x-3 gap-y-0.5 mt-1 text-xs" style={{ color: '#888' }}>
              <span style={{ color: '#4d4d4d' }}>#{paste.id}</span>
              <span>{new Date(paste.created_at).toLocaleString()}</span>
              {paste.expires_at && <span>expires {new Date(paste.expires_at).toLocaleString()}</span>}
            </div>
          </div>

          <div className="flex items-center gap-2 w-full sm:w-auto">
            <button
              onClick={handleDelete}
              disabled={deleting}
              className="shrink-0 text-sm font-medium cursor-pointer w-1/2 sm:w-auto"
              style={{
                fontFamily: 'inherit',
                background: 'transparent',
                color: deleting ? '#a1a1a1' : '#888',
                borderRadius: 100,
                padding: '6px 16px',
                lineHeight: '20px',
                border: '1px solid #ebebeb',
              }}
            >
              {deleting ? 'Deleting...' : 'Delete'}
            </button>
            <button
              onClick={handleCopy}
              className="shrink-0 text-sm font-semibold cursor-pointer w-1/2 sm:w-auto"
              style={{
                fontFamily: 'inherit',
                background: copied ? '#0070f3' : '#171717',
                color: '#fff',
                borderRadius: 100,
                padding: '6px 16px',
                lineHeight: '20px',
                border: 'none',
              }}
            >
              {copied ? 'Copied' : 'Copy'}
            </button>
          </div>
        </div>

        {/* Body */}
        <div
          className="paste-body p-5 text-sm leading-relaxed whitespace-pre-wrap break-words overflow-x-auto"
          style={{
            fontFamily: "'JetBrains Mono Variable', 'JetBrains Mono', ui-monospace, monospace",
            color: '#171717',
            background: '#fafafa',
            maxHeight: '70vh',
            overflowY: 'auto',
          }}
        >
          {paste.body}
        </div>
      </div>
    </div>
  )
}
