'use client'

import { useEffect, useState } from 'react'
import { adminApi, DashboardStats } from '@/lib/api/admin'
import DashboardCards from '@/components/admin/DashboardCards'
import RegistrationChart from '@/components/admin/RegistrationChart'
import EntriesChart from '@/components/admin/EntriesChart'
import EmotionPieChart from '@/components/admin/EmotionPieChart'
import KeywordsBarChart from '@/components/admin/KeywordsBarChart'

export default function AdminDashboardPage() {
  const [stats, setStats] = useState<DashboardStats | null>(null)

  useEffect(() => {
    adminApi.getDashboardStats().then((r) => setStats(r.stats))
  }, [])

  if (!stats) return <div>Loading dashboard...</div>

  return (
    <div style={{ display: 'grid', gap: 16 }}>
      <h1>Admin Dashboard</h1>
      <DashboardCards stats={stats} />
      <section>
        <h3>Registrations (30 days)</h3>
        <RegistrationChart data={stats.registrationsByDay || []} />
      </section>
      <section>
        <h3>Entries (30 days)</h3>
        <EntriesChart data={stats.entriesByDay || []} />
      </section>
      <section>
        <h3>Emotion distribution</h3>
        <EmotionPieChart data={stats.emotionDistribution || []} />
      </section>
      <section>
        <h3>Top keywords</h3>
        <KeywordsBarChart data={stats.topKeywords || []} />
      </section>
    </div>
  )
}
