'use client'

import { useEffect, useState } from 'react'
import { adminApi, AppSetting } from '@/lib/api/admin'

export default function SettingsForm() {
  const [settings, setSettings] = useState<AppSetting[]>([])
  const [saving, setSaving] = useState(false)

  useEffect(() => {
    adminApi.getSettings().then((r) => setSettings(r.settings || []))
  }, [])

  const update = (idx: number, value: string) => {
    setSettings((prev) => prev.map((s, i) => (i === idx ? { ...s, value } : s)))
  }

  const save = async () => {
    setSaving(true)
    try {
      await adminApi.updateSettings(settings)
      alert('Saved')
    } finally {
      setSaving(false)
    }
  }

  return (
    <div style={{ display: 'grid', gap: 10, maxWidth: 640 }}>
      {settings.map((s, idx) => (
        <label key={s.key} style={{ display: 'grid', gap: 4 }}>
          <span>
            <b>{s.key}</b> - {s.description}
          </span>
          <input value={s.value} onChange={(e) => update(idx, e.target.value)} />
        </label>
      ))}
      <button onClick={save} disabled={saving}>
        {saving ? 'Saving...' : 'Save'}
      </button>
    </div>
  )
}
