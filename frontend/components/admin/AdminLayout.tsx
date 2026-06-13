'use client'

import Link from 'next/link'
import { useEffect, useState } from 'react'
import { adminApi } from '@/lib/api/admin'

const links = [
  { href: '/admin', label: 'Dashboard' },
  { href: '/admin/users', label: 'Users' },
  { href: '/admin/entries', label: 'Entries' },
  { href: '/admin/logs', label: 'Logs' },
  { href: '/admin/settings', label: 'Settings' },
]

export default function AdminLayoutView({ children }: { children: React.ReactNode }) {
  const [allowed, setAllowed] = useState<boolean | null>(null)
  const [open, setOpen] = useState(false)

  useEffect(() => {
    adminApi
      .getSettings()
      .then(() => setAllowed(true))
      .catch(() => setAllowed(false))
  }, [])

  if (allowed === null) return <div style={{ padding: 24 }}>Loading admin panel...</div>
  if (!allowed) return <div style={{ padding: 24 }}>Access denied</div>

  return (
    <div style={{ display: 'grid', gridTemplateColumns: open ? '220px 1fr' : '80px 1fr', minHeight: '100vh' }}>
      <aside style={{ borderRight: '1px solid #e5e7eb', padding: 12 }}>
        <button onClick={() => setOpen((s) => !s)} style={{ marginBottom: 16 }}>
          ☰
        </button>
        <nav style={{ display: 'flex', flexDirection: 'column', gap: 8 }}>
          {links.map((item) => (
            <Link key={item.href} href={item.href} style={{ textDecoration: 'none' }}>
              {open ? item.label : item.label[0]}
            </Link>
          ))}
        </nav>
      </aside>
      <main style={{ padding: 20 }}>{children}</main>
    </div>
  )
}
