'use client'

import { useEffect, useState } from 'react'
import styles from './Header.module.scss'
import { getQuota, type Quota } from '@/lib/api/billing'

const EMOTION_FILTERS = [
  { label: '😊 Радость', value: 'радость' },
  { label: '😢 Грусть', value: 'грусть' },
  { label: '😌 Спокойствие', value: 'спокойствие' },
  { label: '😰 Тревога', value: 'тревога' },
  { label: '😠 Гнев', value: 'гнев' },
  { label: '😲 Удивление', value: 'удивление' },
  { label: '✨ Вдохновение', value: 'вдохновение' },
  { label: '😴 Усталость', value: 'усталость' },
  { label: '🙏 Благодарность', value: 'благодарность' },
  { label: '💭 Ностальгия', value: 'ностальгия' },
]

const SENTIMENT_FILTERS = [
  { label: '😊 Позитивное', value: 'positive' },
  { label: '😐 Нейтральное', value: 'neutral' },
  { label: '😔 Негативное', value: 'negative' },
]

interface HeaderProps {
  onSearchChange: (query: string) => void
  onEmotionToggle: (emotion: string) => void
  onSentimentToggle: (sentiment: string) => void
  activeEmotions: string[]
  activeSentiment: string | null
}

export default function Header({
  onSearchChange,
  onEmotionToggle,
  onSentimentToggle,
  activeEmotions,
  activeSentiment,
}: HeaderProps) {
  const [searchQuery, setSearchQuery] = useState('')
  const [filtersOpen, setFiltersOpen] = useState(false)
  const [quota, setQuota] = useState<Quota | null>(null)
  const [quotaOpen, setQuotaOpen] = useState(false)

  const handleSearchChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    const value = e.target.value
    setSearchQuery(value)
    onSearchChange(value)
  }

  const handleLogout = () => {
    localStorage.removeItem('accessToken')
    localStorage.removeItem('refreshToken')
    window.location.reload()
  }

  const hasActiveFilters = activeEmotions.length > 0 || activeSentiment !== null

  useEffect(() => {
    let mounted = true
    const loadQuota = async () => {
      try {
        const q = await getQuota()
        if (mounted) {
          setQuota(q)
        }
      } catch (error) {
        console.error('Failed to load quota:', error)
      }
    }
    loadQuota()
    const timer = window.setInterval(loadQuota, 30000)
    return () => {
      mounted = false
      window.clearInterval(timer)
    }
  }, [])

  const quotaIcon = quota?.tier === 'unlimited' ? '💎' : quota?.tier === 'premium' ? '⭐' : '🎙️'
  const tierLabel =
    quota?.tier === 'unlimited' ? 'Безлимит' : quota?.tier === 'premium' ? 'Премиум' : 'Базовый'
  const entriesPercent = quota
    ? Math.min(100, Math.round((quota.used_entries_today / Math.max(1, quota.max_entries_per_day)) * 100))
    : 0
  const durationPercent = quota
    ? Math.min(
        100,
        Math.round(
          (quota.used_duration_today_seconds / Math.max(1, quota.max_duration_per_day_seconds)) * 100
        )
      )
    : 0

  return (
    <header className={styles.header}>
      <div className={styles.container}>
        <div className={styles.logo}>
          <span className={styles.icon}>🎙️</span>
          <span className={styles.title}>Voice Diary</span>
        </div>

        <div className={styles.search}>
          <input
            type="text"
            placeholder="Поиск по тексту записей..."
            value={searchQuery}
            onChange={handleSearchChange}
            className={styles.searchInput}
          />
          <button
            className={`${styles.filterToggle} ${hasActiveFilters ? styles.filterActive : ''}`}
            onClick={() => setFiltersOpen(!filtersOpen)}
          >
            🎛️ {hasActiveFilters && <span className={styles.filterDot} />}
          </button>
        </div>

        <div className={styles.rightControls}>
          <button className={styles.quotaBadge} onClick={() => setQuotaOpen(true)}>
            <span>{quotaIcon}</span>
            <span>
              {quota ? `Осталось ${quota.remaining_entries} записей сегодня` : 'Загрузка тарифа...'}
            </span>
          </button>
          <button onClick={handleLogout} className={styles.logoutButton}>
            Выйти
          </button>
        </div>
      </div>

      {filtersOpen && (
        <div className={styles.filtersPanel}>
          <div className={styles.filtersInner}>
            <div className={styles.filterGroup}>
              <span className={styles.filterLabel}>Настроение</span>
              <div className={styles.filterChips}>
                {SENTIMENT_FILTERS.map((s) => (
                  <button
                    key={s.value}
                    className={`${styles.chip} ${activeSentiment === s.value ? styles.chipActive : ''}`}
                    onClick={() => onSentimentToggle(s.value)}
                  >
                    {s.label}
                  </button>
                ))}
              </div>
            </div>

            <div className={styles.filterGroup}>
              <span className={styles.filterLabel}>Эмоции</span>
              <div className={styles.filterChips}>
                {EMOTION_FILTERS.map((e) => (
                  <button
                    key={e.value}
                    className={`${styles.chip} ${activeEmotions.includes(e.value) ? styles.chipActive : ''}`}
                    onClick={() => onEmotionToggle(e.value)}
                  >
                    {e.label}
                  </button>
                ))}
              </div>
            </div>
          </div>
        </div>
      )}

      {quotaOpen && quota && (
        <div className={styles.modalBackdrop} onClick={() => setQuotaOpen(false)}>
          <div className={styles.modal} onClick={(e) => e.stopPropagation()}>
            <div className={styles.modalHead}>
              <div className={styles.modalTier}>
                <span className={styles.modalTierIcon}>{quotaIcon}</span>
                <div>
                  <p className={styles.modalTierLabel}>Текущий тариф</p>
                  <h3>{tierLabel}</h3>
                </div>
              </div>
              <div className={styles.modalRemain}>Осталось: {quota.remaining_entries}</div>
            </div>

            <div className={styles.metric}>
              <div className={styles.metricRow}>
                <span>Записи сегодня</span>
                <strong>
                  {quota.used_entries_today} / {quota.max_entries_per_day}
                </strong>
              </div>
              <div className={styles.progress}>
                <span style={{ width: `${entriesPercent}%` }} />
              </div>
            </div>

            <div className={styles.metric}>
              <div className={styles.metricRow}>
                <span>Длительность сегодня</span>
                <strong>
                  {Math.floor(quota.used_duration_today_seconds / 60)} /{' '}
                  {Math.floor(quota.max_duration_per_day_seconds / 60)} мин
                </strong>
              </div>
              <div className={styles.progress}>
                <span style={{ width: `${durationPercent}%` }} />
              </div>
            </div>

            {quota.is_trial_active ? (
              <p className={styles.trialBadge}>Пробный премиум активен: {quota.trial_days_left} дн.</p>
            ) : null}
            {!quota.is_trial_active && quota.tier !== 'premium' ? (
              <a href="/pricing" className={styles.pricingLink}>
                Перейти к тарифам и активировать пробный период
              </a>
            ) : null}
            <button className={styles.closeBtn} onClick={() => setQuotaOpen(false)}>
              Закрыть
            </button>
          </div>
        </div>
      )}
    </header>
  )
}
