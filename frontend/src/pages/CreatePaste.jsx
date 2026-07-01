import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { createPaste } from '../api'

const EXPIRE_OPTIONS = [
  { value: '1h', label: '1 Hour' },
  { value: '1d', label: '1 Day' },
  { value: '7d', label: '7 Days' },
  { value: '30d', label: '30 Days' },
  { value: 'never', label: 'Never' },
]

export default function CreatePaste() {
  const navigate = useNavigate()
  const [title, setTitle] = useState('')
  const [body, setBody] = useState('')
  const [expiresIn, setExpiresIn] = useState('never')
  const [submitting, setSubmitting] = useState(false)
  const [error, setError] = useState('')

  const handleSubmit = async (e) => {
    e.preventDefault()
    if (!body.trim()) {
      setError('Body text is required.')
      return
    }
    setSubmitting(true)
    setError('')
    try {
      const result = await createPaste({ title: title.trim(), body, expiresIn })
      navigate(`/pastes/${result.id}`)
    } catch {
      setError('Failed to create paste. Please try again.')
    }
    setSubmitting(false)
  }

  const inputBase = {
    fontFamily: 'inherit',
    width: '100%',
    padding: '8px 12px',
    border: '1px solid #ebebeb',
    borderRadius: 6,
    background: '#fafafa',
    color: '#171717',
    fontSize: 14,
    outline: 'none',
  }

  const onFocus = (e) => { e.target.style.background = '#fff'; e.target.style.borderColor = '#0070f3' }
  const onBlur = (e) => { e.target.style.background = '#fafafa'; e.target.style.borderColor = '#ebebeb' }

  return (
    <div className="max-w-3xl mx-auto">
      <h1 className="text-xl font-bold tracking-tight mb-6" style={{ letterSpacing: '-0.5px' }}>Create New Paste</h1>

      <form onSubmit={handleSubmit} className="space-y-5">
        {error && (
          <div className="text-sm px-4 py-3 rounded-lg" style={{ background: '#fff', color: '#ee0000', border: '1px solid #f7d4d6' }}>
            {error}
          </div>
        )}

        {/* Title */}
        <div>
          <label htmlFor="title" className="block text-sm font-semibold mb-1.5" style={{ color: '#171717' }}>
            Title <span style={{ fontWeight: 400, color: '#888' }}>(optional)</span>
          </label>
          <input
            id="title" type="text" placeholder="Give your paste a title..."
            value={title} onChange={(e) => setTitle(e.target.value)} maxLength={200}
            style={inputBase} onFocus={onFocus} onBlur={onBlur}
          />
        </div>

        {/* Body */}
        <div>
          <label htmlFor="body" className="block text-sm font-semibold mb-1.5" style={{ color: '#171717' }}>
            Body
          </label>
          <textarea
            id="body" placeholder="Paste your content here..."
            value={body} onChange={(e) => setBody(e.target.value)}
            rows={16} required
            style={{ ...inputBase, resize: 'vertical', minHeight: 200, padding: 12, lineHeight: 1.6, fontFamily: "'JetBrains Mono Variable', 'JetBrains Mono', ui-monospace, monospace" }}
            onFocus={onFocus} onBlur={onBlur}
          />
        </div>

        {/* Expiration */}
        <div>
          <label htmlFor="expires_in" className="block text-sm font-semibold mb-1.5" style={{ color: '#171717' }}>
            Expiration
          </label>
          <select
            id="expires_in" value={expiresIn} onChange={(e) => setExpiresIn(e.target.value)}
            style={{
              ...inputBase,
              width: 'auto', minWidth: 160, cursor: 'pointer',
              appearance: 'none',
              backgroundImage: 'url("data:image/svg+xml,%3Csvg xmlns=%27http://www.w3.org/2000/svg%27 width=%2710%27 height=%276%27 fill=%27none%27%3E%3Cpath d=%27M1 1l4 4 4-4%27 stroke=%27%23888%27 stroke-width=%271.5%27/%3E%3C/svg%3E")',
              backgroundRepeat: 'no-repeat',
              backgroundPosition: 'right 10px center',
              paddingRight: 32,
            }}
            onFocus={onFocus} onBlur={onBlur}
          >
            {EXPIRE_OPTIONS.map((o) => <option key={o.value} value={o.value}>{o.label}</option>)}
          </select>
        </div>

        {/* Submit */}
        <div style={{ borderTop: '1px solid #ebebeb', paddingTop: 16 }}>
          <button
            type="submit" disabled={submitting}
            className="w-full sm:w-auto text-sm font-semibold cursor-pointer"
            style={{
              fontFamily: 'inherit',
              background: submitting ? '#f5f5f5' : '#171717',
              color: submitting ? '#a1a1a1' : '#fff',
              borderRadius: 100,
              padding: '8px 24px',
              lineHeight: '20px',
              border: 'none',
            }}
          >
            {submitting ? 'Creating...' : 'Create Paste'}
          </button>
        </div>
      </form>
    </div>
  )
}
