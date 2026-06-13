'use client'

import { DashboardStats } from '@/lib/api/admin'

export default function DashboardCards({ stats }: { stats: DashboardStats }) {
  const cards = [
    ['Total Users', stats.totalUsers],
    ['New Today', stats.newUsersToday],
    ['New This Week', stats.newUsersWeek],
    ['Total Entries', stats.totalEntries],
    ['Entries Today', stats.entriesToday],
    ['Entries This Week', stats.entriesWeek],
    ['Avg Duration (s)', Math.round(stats.avgAudioDuration)],
    ['Queue Size', stats.queueSize],
  ]

  return (
    <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit,minmax(160px,1fr))', gap: 12 }}>
      {cards.map(([label, value]) => (
        <div key={String(label)} style={{ border: '1px solid #e5e7eb', borderRadius: 10, padding: 12 }}>
          <div style={{ fontSize: 12, color: '#6b7280' }}>{label}</div>
          <div style={{ fontSize: 22, fontWeight: 700 }}>{value}</div>
        </div>
      ))}
    </div>
  )
}
