'use client'

import { useEffect, useState, useRef } from 'react'
import styles from './AudioRecorder.module.scss'
import { getQuota, type Quota } from '@/lib/api/billing'
import { QuotaExceededError, uploadEntry } from '@/lib/api/entries'

interface AudioRecorderProps {
  onComplete: () => void
  onCancel: () => void
}

export default function AudioRecorder({ onComplete, onCancel }: AudioRecorderProps) {
  const [isRecording, setIsRecording] = useState(false)
  const [recordingTime, setRecordingTime] = useState(0)
  const [isUploading, setIsUploading] = useState(false)
  const [quota, setQuota] = useState<Quota | null>(null)
  const [limitMessage, setLimitMessage] = useState<string | null>(null)
  const mediaRecorderRef = useRef<MediaRecorder | null>(null)
  const chunksRef = useRef<Blob[]>([])
  const timerRef = useRef<NodeJS.Timeout | null>(null)
  const isAutoStoppingRef = useRef(false)

  const loadQuota = async () => {
    const q = await getQuota()
    setQuota(q)
    return q
  }

  const startRecording = async () => {
    try {
      const currentQuota = await loadQuota()
      if (currentQuota.remaining_entries <= 0) {
        setLimitMessage('Вы исчерпали лимит записей на сегодня. Активируйте пробный период на 7 дней.')
        return
      }

      const stream = await navigator.mediaDevices.getUserMedia({ audio: true })
      const mediaRecorder = new MediaRecorder(stream)

      mediaRecorderRef.current = mediaRecorder
      chunksRef.current = []
      setRecordingTime(0)
      setLimitMessage(null)
      isAutoStoppingRef.current = false

      mediaRecorder.ondataavailable = (e) => {
        if (e.data.size > 0) {
          chunksRef.current.push(e.data)
        }
      }

      mediaRecorder.start()
      setIsRecording(true)

      // Start timer
      timerRef.current = setInterval(() => {
        setRecordingTime((prev) => {
          const next = prev + 1
          const maxDuration = currentQuota.max_duration_per_entry_seconds || 180
          if (next >= maxDuration && !isAutoStoppingRef.current) {
            isAutoStoppingRef.current = true
            setLimitMessage('Достигнут лимит длительности записи для вашего тарифа.')
            stopRecording()
          }
          return next
        })
      }, 1000)
    } catch (error) {
      console.error('Failed to start recording:', error)
      alert('Не удалось получить доступ к микрофону')
    }
  }

  const stopRecording = () => {
    if (mediaRecorderRef.current && isRecording) {
      mediaRecorderRef.current.stop()
      mediaRecorderRef.current.stream.getTracks().forEach((track) => track.stop())
      setIsRecording(false)

      if (timerRef.current) {
        clearInterval(timerRef.current)
      }

      mediaRecorderRef.current.onstop = () => {
        uploadRecording()
      }
    }
  }

  const uploadRecording = async () => {
    setIsUploading(true)

    try {
      const audioBlob = new Blob(chunksRef.current, { type: 'audio/webm' })
      const formData = new FormData()
      formData.append('audio', audioBlob, 'recording.webm')
      formData.append('title', `Запись от ${new Date().toLocaleString('ru-RU')}`)
      formData.append('duration_seconds', recordingTime.toString())

      await uploadEntry(formData)
      onComplete()
    } catch (error) {
      console.error('Upload failed:', error)
      if (error instanceof QuotaExceededError) {
        setQuota(error.quota || null)
        setLimitMessage(error.message)
      } else {
        alert('Ошибка при загрузке записи')
      }
    } finally {
      setIsUploading(false)
    }
  }

  useEffect(() => {
    loadQuota().catch((error) => {
      console.error('Failed to load quota on mount:', error)
    })
  }, [])

  const formatTime = (seconds: number) => {
    const mins = Math.floor(seconds / 60)
    const secs = seconds % 60
    return `${mins.toString().padStart(2, '0')}:${secs.toString().padStart(2, '0')}`
  }

  return (
    <div className={styles.container}>
      <div className={styles.recorder}>
        <h2 className={styles.title}>
          {isRecording ? 'Идет запись...' : isUploading ? 'Загрузка...' : 'Готовы к записи'}
        </h2>

        <div className={styles.visualizer}>
          {isRecording && (
            <div className={styles.pulse}></div>
          )}
          <span className={styles.icon}>🎙️</span>
        </div>

        <div className={styles.time}>{formatTime(recordingTime)}</div>

        <div className={styles.controls}>
          {!isRecording && !isUploading && (
            <>
              <button onClick={startRecording} className={styles.recordButton}>
                Начать запись
              </button>
              <button onClick={onCancel} className={styles.cancelButton}>
                Отмена
              </button>
            </>
          )}

          {isRecording && (
            <button onClick={stopRecording} className={styles.stopButton}>
              Остановить запись
            </button>
          )}

          {isUploading && (
            <div className={styles.uploading}>
              <div className={styles.spinner}></div>
              <span>Загрузка записи...</span>
            </div>
          )}
        </div>

        {limitMessage && (
          <div className={styles.limitModal}>
            <p>{limitMessage}</p>
            {quota && quota.tier !== 'premium' && !quota.is_trial_active ? (
              <a href="/pricing" className={styles.pricingLink}>
                Активировать пробный период
              </a>
            ) : null}
            <button className={styles.modalClose} onClick={() => setLimitMessage(null)}>
              Закрыть
            </button>
          </div>
        )}
      </div>
    </div>
  )
}
