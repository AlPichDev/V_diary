'use client'

import { useEffect, useState } from 'react'
import { adminApi, AdminUser } from '@/lib/api/admin'

export default function UsersTable() {
  const [users, setUsers] = useState<AdminUser[]>([])
  const [search, setSearch] = useState('')
  const [page, setPage] = useState(1)
  const [total, setTotal] = useState(0)

  const load = () =>
    adminApi.listUsers(page, 20, search).then((r) => {
      setUsers(r.users || [])
      setTotal(r.total || 0)
    })

  useEffect(() => {
    load()
  }, [page])

  return (
    <div>
      <div style={{ display: 'flex', gap: 8, marginBottom: 12 }}>
        <input value={search} onChange={(e) => setSearch(e.target.value)} placeholder="Search users..." />
        <button
          onClick={() => {
            setPage(1)
            load()
          }}
        >
          Search
        </button>
      </div>
      <table style={{ width: '100%', borderCollapse: 'collapse' }}>
        <thead>
          <tr>
            <th>Email</th>
            <th>Username</th>
            <th>Admin</th>
            <th>Status</th>
            <th>Actions</th>
          </tr>
        </thead>
        <tbody>
          {users.map((u) => (
            <tr key={u.id}>
              <td>{u.email}</td>
              <td>{u.username}</td>
              <td>{u.isAdmin ? 'Yes' : 'No'}</td>
              <td>{u.isBlocked ? `Blocked (${u.blockReason || 'no reason'})` : 'Active'}</td>
              <td style={{ display: 'flex', gap: 6 }}>
                {u.isBlocked ? (
                  <button onClick={() => adminApi.unblockUser(u.id).then(load)}>Unblock</button>
                ) : (
                  <button
                    onClick={() => {
                      const reason = window.prompt('Block reason', 'Policy violation') || 'Blocked by admin'
                      adminApi.blockUser(u.id, reason).then(load)
                    }}
                  >
                    Block
                  </button>
                )}
                <button onClick={() => window.confirm('Delete user?') && adminApi.deleteUser(u.id).then(load)}>Delete</button>
              </td>
            </tr>
          ))}
        </tbody>
      </table>
      <div style={{ marginTop: 12, display: 'flex', justifyContent: 'space-between' }}>
        <button disabled={page <= 1} onClick={() => setPage((p) => p - 1)}>
          Prev
        </button>
        <span>
          Page {page} / {Math.max(1, Math.ceil(total / 20))}
        </span>
        <button disabled={page >= Math.ceil(total / 20)} onClick={() => setPage((p) => p + 1)}>
          Next
        </button>
      </div>
    </div>
  )
}
