'use client'

import { useEffect, useState } from 'react'
import Link from 'next/link'
import styles from './pricing.module.scss'
import { activateTrial, getQuota, type Quota } from '@/lib/api/billing'

export default function PricingPage() {
  const [quota, setQuota] = useState<Quota | null>(null)
  const [loading, setLoading] = useState(false)
  const [message, setMessage] = useState('')

  const loadQuota = async () => {
    try {
      const q = await getQuota()
      setQuota(q)
    } catch (error) {
      console.error('Failed to load quota:', error)
    }
  }

  useEffect(() => {
    loadQuota()
  }, [])

  const canActivateTrial = Boolean(quota && !quota.trial_used && quota.tier !== 'premium')
  const tierLabel =
    quota?.tier === 'unlimited' ? 'Безлимит' : quota?.tier === 'premium' ? 'Премиум' : 'Базовый'
  const usedMinutes = quota ? Math.floor(quota.used_duration_today_seconds / 60) : 0
  const totalMinutes = quota ? Math.floor(quota.max_duration_per_day_seconds / 60) : 0

  const handleActivateTrial = async () => {
    setLoading(true)
    setMessage('')
    try {
      await activateTrial()
      setMessage('Пробный премиум активирован на 7 дней')
      await loadQuota()
    } catch (error) {
      setMessage(error instanceof Error ? error.message : 'Не удалось активировать пробный период')
    } finally {
      setLoading(false)
    }
  }

  return (
    <main className={styles.page}>
      <div className={styles.hero}>
        <p className={styles.kicker}>Тарифы Voice Diary</p>
        <h1 className={styles.title}>Выберите план под ваш ритм записей</h1>
        <p className={styles.subtitle}>
          Все планы включают транскрибацию, анализ эмоций и поиск по заметкам.
        </p>
        <Link href="/" className={styles.backLink}>
          Вернуться к записям
        </Link>
      </div>

      {quota && (
        <section className={styles.currentPlan}>
          <div>
            <p className={styles.currentLabel}>Ваш текущий план</p>
            <h2 className={styles.currentTier}>{tierLabel}</h2>
          </div>
          <div className={styles.currentStats}>
            <div className={styles.statChip}>
              <span>Записи сегодня</span>
              <strong>
                {quota.used_entries_today} / {quota.max_entries_per_day}
              </strong>
            </div>
            <div className={styles.statChip}>
              <span>Минуты сегодня</span>
              <strong>
                {usedMinutes} / {totalMinutes}
              </strong>
            </div>
            <div className={styles.statChip}>
              <span>Осталось записей</span>
              <strong>{quota.remaining_entries}</strong>
            </div>
          </div>
        </section>
      )}

      <div className={styles.cards}>
        <section className={`${styles.card} ${styles.basic}`}>
          <p className={styles.badge}>Бесплатно</p>
          <h2>Базовый</h2>
          <p className={styles.price}>0 ₽ / мес</p>
          <ul className={styles.features}>
            <li>3 записи в день</li>
            <li>До 3 минут на запись</li>
            <li>До 9 минут в день суммарно</li>
          </ul>
        </section>

        <section className={`${styles.card} ${styles.premium}`}>
          <p className={`${styles.badge} ${styles.badgePremium}`}>Рекомендуем</p>
          <h2>Премиум (пробный)</h2>
          <p className={styles.price}>7 дней бесплатно</p>
          <ul className={styles.features}>
            <li>10 записей в день</li>
            <li>До 10 минут на запись</li>
            <li>До 100 минут в день суммарно</li>
          </ul>
          {canActivateTrial ? (
            <button onClick={handleActivateTrial} disabled={loading} className={styles.button}>
              {loading ? 'Активация...' : 'Активировать 7 дней'}
            </button>
          ) : (
            <p className={styles.note}>
              {quota?.is_trial_active
                ? `Пробный период активен, осталось ${quota.trial_days_left} дн.`
                : 'Пробный период уже использован'}
            </p>
          )}
        </section>

        <section className={`${styles.card} ${styles.unlimited}`}>
          <p className={styles.badge}>Скоро</p>
          <h2>Безлимит</h2>
          <p className={styles.price}>Скоро</p>
          <ul className={styles.features}>
            <li>Без ограничений</li>
            <li>Приоритетная обработка</li>
            <li>Расширенная аналитика</li>
          </ul>
        </section>
      </div>
      {message ? <p className={styles.message}>{message}</p> : null}
    </main>
  )
}
