'use client'

import { useEffect, useState } from 'react'
import { adminApi, AdminEntry } from '@/lib/api/admin'

export default function EntriesTable() {
  const [entries, setEntries] = useState<AdminEntry[]>([])
  const [filters, setFilters] = useState<Record<string, string>>({})
  const [selected, setSelected] = useState<AdminEntry | null>(null)

  const load = () => adminApi.listEntries({ page: 1, limit: 50, ...filters }).then((r) => setEntries(r.entries || []))

  useEffect(() => {
    load()
  }, [])

  return (
    <div>
      <div style={{ display: 'flex', flexWrap: 'wrap', gap: 8, marginBottom: 12 }}>
        <input placeholder="user_id" onChange={(e) => setFilters((f) => ({ ...f, user_id: e.target.value }))} />
        <input placeholder="emotion" onChange={(e) => setFilters((f) => ({ ...f, emotion: e.target.value }))} />
        <input placeholder="status" onChange={(e) => setFilters((f) => ({ ...f, status: e.target.value }))} />
        <button onClick={load}>Apply Filters</button>
      </div>
      <table style={{ width: '100%', borderCollapse: 'collapse' }}>
        <thead>
          <tr>
            <th>ID</th>
            <th>User</th>
            <th>Title</th>
            <th>Status</th>
            <th>Actions</th>
          </tr>
        </thead>
        <tbody>
          {entries.map((e) => (
            <tr key={e.id}>
              <td>{e.id.slice(0, 8)}</td>
              <td>{e.userId}</td>
              <td>{e.title}</td>
              <td>{e.status}</td>
              <td style={{ display: 'flex', gap: 6 }}>
                <button onClick={() => adminApi.reprocessEntry(e.id).then(load)}>Reprocess</button>
                <button onClick={() => window.confirm('Delete entry?') && adminApi.deleteEntry(e.id).then(load)}>Delete</button>
                <button onClick={() => setSelected(e)}>Details</button>
              </td>
            </tr>
          ))}
        </tbody>
      </table>

      {selected && (
        <div style={{ marginTop: 16, border: '1px solid #e5e7eb', borderRadius: 8, padding: 12 }}>
          <h3>Entry details</h3>
          <p>
            <b>Title:</b> {selected.title}
          </p>
          <p>
            <b>Transcription:</b> {selected.transcription || 'n/a'}
          </p>
          <p>
            <b>Emotions:</b> {(selected.emotions || []).join(', ')}
          </p>
          <button onClick={() => setSelected(null)}>Close</button>
        </div>
      )}
    </div>
  )
}
