const API_BASE = '/api';

export async function fetchPastes(page = 1, search = '') {
  const params = new URLSearchParams({ page });
  if (search) params.set('search', search);
  const res = await fetch(`${API_BASE}/pastes?${params}`);
  if (!res.ok) throw new Error('Failed to fetch pastes');
  return res.json();
}

export async function fetchPaste(id) {
  const res = await fetch(`${API_BASE}/pastes/${id}`);
  if (res.status === 404) return null;
  if (!res.ok) throw new Error('Failed to fetch paste');
  return res.json();
}

export async function deletePaste(id) {
  const res = await fetch(`${API_BASE}/pastes/${id}`, { method: 'DELETE' });
  if (!res.ok) throw new Error('Failed to delete paste');
  return res.json();
}

export async function createPaste({ title, body, expiresIn }) {
  const res = await fetch(`${API_BASE}/pastes`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ title, body, expires_in: expiresIn }),
  });
  if (!res.ok) throw new Error('Failed to create paste');
  return res.json();
}
