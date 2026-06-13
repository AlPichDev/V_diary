'use client'

import { useEffect, useState } from 'react'
import { adminApi } from '@/lib/api/admin'

type Tab = 'errors' | 'admin'

export default function LogsTable() {
  const [tab, setTab] = useState<Tab>('errors')
  const [errors, setErrors] = useState<{ service: string; message: string; createdAt: string }[]>([])
  const [adminLogs, setAdminLogs] = useState<{ id: number; adminUserId: string; action: string; targetType: string; targetId: string; createdAt: string }[]>(
    [],
  )

  useEffect(() => {
    adminApi.getErrorLogs().then((r) => setErrors(r.logs || []))
    adminApi.getAdminLogs().then((r) => setAdminLogs(r.logs || []))
  }, [])

  return (
    <div>
      <div style={{ display: 'flex', gap: 8, marginBottom: 12 }}>
        <button onClick={() => setTab('errors')}>Ошибки сервисов</button>
        <button onClick={() => setTab('admin')}>Действия админов</button>
      </div>
      {tab === 'errors' ? (
        <table style={{ width: '100%' }}>
          <thead>
            <tr>
              <th>Service</th>
              <th>Message</th>
              <th>Date</th>
            </tr>
          </thead>
          <tbody>
            {errors.map((l, i) => (
              <tr key={i}>
                <td>{l.service}</td>
                <td>{l.message}</td>
                <td>{l.createdAt}</td>
              </tr>
            ))}
          </tbody>
        </table>
      ) : (
        <table style={{ width: '100%' }}>
          <thead>
            <tr>
              <th>Admin</th>
              <th>Action</th>
              <th>Target</th>
              <th>Date</th>
            </tr>
          </thead>
          <tbody>
            {adminLogs.map((l) => (
              <tr key={l.id}>
                <td>{l.adminUserId}</td>
                <td>{l.action}</td>
                <td>
                  {l.targetType}:{l.targetId}
                </td>
                <td>{l.createdAt}</td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
    </div>
  )
}
