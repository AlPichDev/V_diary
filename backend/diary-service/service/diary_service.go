package service

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/voice-diary/backend/diary-service/domain"
	authpb "github.com/voice-diary/backend/internal/gen/auth"
	"github.com/voice-diary/backend/internal/pkg/logger"
	"github.com/voice-diary/backend/internal/pkg/rabbitmq"
	"github.com/voice-diary/backend/internal/pkg/usage"
	"go.uber.org/zap"
)

// DiaryService handles diary entry business logic
type DiaryService struct {
	entryRepo domain.EntryRepository
	mq        *rabbitmq.Client
	auth      authpb.AuthServiceClient
	redis     *redis.Client
}

// NewDiaryService creates a new diary service
func NewDiaryService(entryRepo domain.EntryRepository, mq *rabbitmq.Client, redisClient *redis.Client, authClient ...authpb.AuthServiceClient) *DiaryService {
	var auth authpb.AuthServiceClient
	if len(authClient) > 0 {
		auth = authClient[0]
	}
	return &DiaryService{
		entryRepo: entryRepo,
		mq:        mq,
		auth:      auth,
		redis:     redisClient,
	}
}

// CreateEntry creates a new diary entry
func (s *DiaryService) CreateEntry(userID, title, audioFileID string, durationSeconds int32) (*domain.DiaryEntry, error) {
	if s.auth != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		blockedResp, err := s.auth.CheckBlocked(ctx, &authpb.CheckBlockedRequest{UserId: userID})
		if err != nil {
			return nil, fmt.Errorf("failed to verify blocked user status: %w", err)
		}
		if blockedResp.IsBlocked {
			if blockedResp.Reason != "" {
				return nil, fmt.Errorf("account blocked: %s", blockedResp.Reason)
			}
			return nil, fmt.Errorf("account blocked")
		}
	}

	entry := &domain.DiaryEntry{
		UserID:          userID,
		Title:           title,
		AudioFileID:     audioFileID,
		DurationSeconds: durationSeconds,
		Status:          domain.StatusUploaded,
	}

	if err := s.entryRepo.Create(entry); err != nil {
		return nil, fmt.Errorf("failed to create entry: %w", err)
	}

	// Send to transcription queue
	if err := s.sendToTranscriptionQueue(entry); err != nil {
		logger.Error("Failed to send to transcription queue", zap.Error(err))
		// Don't fail the request, just log the error
	}
	_ = s.publishNotification(userID, 7, "Запись создана", "Запись добавлена в очередь обработки", map[string]string{
		"entry_id": entry.ID,
		"status":   "uploaded",
	})
	if s.redis != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		if err := usage.IncrementDailyUsage(ctx, s.redis, userID, time.Now(), int64(durationSeconds)); err != nil {
			logger.Warn("Failed to increment usage counters in Redis",
				zap.String("user_id", userID),
				zap.Error(err),
			)
		}
	}

	logger.Info("Created diary entry", zap.String("entry_id", entry.ID), zap.String("user_id", userID))

	return entry, nil
}

// GetEntry retrieves a diary entry by ID
func (s *DiaryService) GetEntry(id, userID string) (*domain.DiaryEntry, error) {
	entry, err := s.entryRepo.GetByID(id, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get entry: %w", err)
	}

	return entry, nil
}

// ListEntries retrieves a list of diary entries
func (s *DiaryService) ListEntries(userID string, page, pageSize int, sortBy, sortOrder string) ([]*domain.DiaryEntry, int, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	entries, total, err := s.entryRepo.List(userID, page, pageSize, sortBy, sortOrder)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list entries: %w", err)
	}

	return entries, total, nil
}

// UpdateEntry updates a diary entry
func (s *DiaryService) UpdateEntry(id, userID, title string, tags []string) (*domain.DiaryEntry, error) {
	// Get existing entry
	entry, err := s.entryRepo.GetByID(id, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get entry: %w", err)
	}

	// Update fields
	entry.Title = title
	entry.Tags = tags

	if err := s.entryRepo.Update(entry); err != nil {
		return nil, fmt.Errorf("failed to update entry: %w", err)
	}

	logger.Info("Updated diary entry", zap.String("entry_id", id), zap.String("user_id", userID))

	return entry, nil
}

// DeleteEntry deletes a diary entry
func (s *DiaryService) DeleteEntry(id, userID string) error {
	if err := s.entryRepo.Delete(id, userID); err != nil {
		return fmt.Errorf("failed to delete entry: %w", err)
	}
	_ = s.publishNotification(userID, 9, "Запись удалена", "Запись была удалена", map[string]string{
		"entry_id": id,
	})

	logger.Info("Deleted diary entry", zap.String("entry_id", id), zap.String("user_id", userID))

	return nil
}

func (s *DiaryService) GetEntriesByUser(userID string, filters domain.EntryFilters, page, pageSize int) ([]*domain.DiaryEntry, int, error) {
	filters.UserID = userID
	return s.entryRepo.ListByFilters(filters, page, pageSize)
}

func (s *DiaryService) GetAllEntries(filters domain.EntryFilters, page, pageSize int) ([]*domain.DiaryEntry, int, error) {
	return s.entryRepo.ListByFilters(filters, page, pageSize)
}

func (s *DiaryService) DeleteEntryByAdmin(entryID, adminUserID string) error {
	entry, err := s.entryRepo.GetByIDAny(entryID)
	if err != nil {
		return err
	}
	if err := s.entryRepo.DeleteByAdmin(entryID); err != nil {
		return err
	}
	logger.Info("Entry deleted by admin",
		zap.String("entry_id", entryID),
		zap.String("entry_user_id", entry.UserID),
		zap.String("admin_user_id", adminUserID),
	)
	_ = s.publishNotification(entry.UserID, 9, "Запись удалена", "Запись удалена администратором", map[string]string{
		"entry_id": entryID,
	})
	return nil
}

func (s *DiaryService) ReprocessEntry(entryID string) error {
	entry, err := s.entryRepo.GetByIDAny(entryID)
	if err != nil {
		return err
	}
	// Reset processing artifacts to run the same pipeline as for a new voice entry.
	entry.Transcription = ""
	entry.Segments = nil
	entry.Language = ""
	entry.Sentiment = ""
	entry.Emotions = nil
	entry.Keywords = nil
	entry.Summary = ""
	entry.Status = domain.StatusUploaded
	if err := s.entryRepo.Update(entry); err != nil {
		return err
	}
	if err := s.sendToTranscriptionQueue(entry); err != nil {
		return err
	}
	_ = s.publishNotification(entry.UserID, 1, "Транскрипция запущена", "Перезапущена обработка записи", map[string]string{
		"entry_id": entryID,
		"status":   "processing",
	})
	logger.Info("Entry sent for reprocessing", zap.String("entry_id", entryID))
	return nil
}

// RecoverFailedEntries finds failed entries and requeues them for transcription.
func (s *DiaryService) RecoverFailedEntries(batchSize int) error {
	if batchSize <= 0 {
		batchSize = 100
	}

	page := 1
	recovered := 0
	for {
		entries, total, err := s.entryRepo.ListByFilters(domain.EntryFilters{Status: "failed"}, page, batchSize)
		if err != nil {
			return fmt.Errorf("failed to list failed entries: %w", err)
		}
		if len(entries) == 0 {
			break
		}

		for _, entry := range entries {
			entry.Status = domain.StatusUploaded
			if err := s.entryRepo.Update(entry); err != nil {
				logger.Error("Failed to reset failed entry status", zap.Error(err), zap.String("entry_id", entry.ID))
				continue
			}
			if err := s.sendToTranscriptionQueue(entry); err != nil {
				logger.Error("Failed to requeue failed entry", zap.Error(err), zap.String("entry_id", entry.ID))
				continue
			}
			recovered++
		}

		if page*batchSize >= total {
			break
		}
		page++
	}

	if recovered > 0 {
		logger.Info("Recovered failed entries",
			zap.Int("count", recovered),
		)
	}

	return nil
}

// UpdateTranscription updates the transcription of an entry (called by transcription-service)
func (s *DiaryService) UpdateTranscription(entryID, transcription, language string, segments []domain.TranscriptionSegment) error {
	if err := s.entryRepo.UpdateTranscription(entryID, transcription, segments, language); err != nil {
		return fmt.Errorf("failed to update transcription: %w", err)
	}

	logger.Info("Updated transcription", zap.String("entry_id", entryID))

	// Send to NLP analysis queue
	if err := s.sendToNLPQueue(entryID, transcription); err != nil {
		logger.Error("Failed to send to NLP queue", zap.Error(err))
	}

	return nil
}

// UpdateAnalysis updates the analysis of an entry (called by nlp-service)
func (s *DiaryService) UpdateAnalysis(entryID, sentiment, summary string, emotions, keywords []string) error {
	if err := s.entryRepo.UpdateAnalysis(entryID, sentiment, summary, emotions, keywords); err != nil {
		return fmt.Errorf("failed to update analysis: %w", err)
	}

	logger.Info("Updated analysis", zap.String("entry_id", entryID))

	return nil
}

// sendToTranscriptionQueue sends entry to transcription queue
func (s *DiaryService) sendToTranscriptionQueue(entry *domain.DiaryEntry) error {
	message := map[string]interface{}{
		"entry_id":      entry.ID,
		"user_id":       entry.UserID,
		"audio_file_id": entry.AudioFileID,
	}

	messageJSON, err := json.Marshal(message)
	if err != nil {
		return fmt.Errorf("failed to marshal message: %w", err)
	}

	// Declare queue if not exists
	if err := s.mq.DeclareQueue("transcription_queue"); err != nil {
		return fmt.Errorf("failed to declare queue: %w", err)
	}

	ctx := context.Background()
	if err := s.mq.Publish(ctx, "transcription_queue", messageJSON); err != nil {
		return fmt.Errorf("failed to publish message: %w", err)
	}

	// Reflect queueing state in DB so UI doesn't remain "uploaded/pending".
	entry.Status = domain.StatusTranscribing
	if err := s.entryRepo.Update(entry); err != nil {
		logger.Error("Failed to set entry status to transcribing after enqueue",
			zap.String("entry_id", entry.ID),
			zap.Error(err),
		)
	}

	logger.Info("Sent to transcription queue", zap.String("entry_id", entry.ID))
	_ = s.publishNotification(entry.UserID, 1, "Транскрипция запущена", "Запись отправлена на транскрипцию", map[string]string{
		"entry_id": entry.ID,
		"status":   "transcribing",
	})

	return nil
}

// sendToNLPQueue sends entry to NLP analysis queue
func (s *DiaryService) sendToNLPQueue(entryID, transcription string) error {
	message := map[string]interface{}{
		"entry_id":      entryID,
		"transcription": transcription,
	}

	messageJSON, err := json.Marshal(message)
	if err != nil {
		return fmt.Errorf("failed to marshal message: %w", err)
	}

	// Declare queue if not exists
	if err := s.mq.DeclareQueue("nlp_queue"); err != nil {
		return fmt.Errorf("failed to declare queue: %w", err)
	}

	ctx := context.Background()
	if err := s.mq.Publish(ctx, "nlp_queue", messageJSON); err != nil {
		return fmt.Errorf("failed to publish message: %w", err)
	}

	logger.Info("Sent to NLP queue", zap.String("entry_id", entryID))

	return nil
}

// StartNLPConsumer starts consuming NLP analysis results
func (s *DiaryService) StartNLPConsumer() error {
	queueName := "nlp_completed"

	if err := s.mq.DeclareQueue(queueName); err != nil {
		return fmt.Errorf("failed to declare queue: %w", err)
	}

	logger.Info("Starting NLP consumer", zap.String("queue", queueName))

	return s.mq.Consume(queueName, func(body []byte) error {
		var message struct {
			EntryID   string   `json:"entry_id"`
			Sentiment string   `json:"sentiment"`
			Emotions  []string `json:"emotions"`
			Keywords  []string `json:"keywords"`
			Summary   string   `json:"summary"`
		}

		if err := json.Unmarshal(body, &message); err != nil {
			logger.Error("Failed to unmarshal NLP message", zap.Error(err))
			return err
		}

		logger.Info("Received NLP result",
			zap.String("entry_id", message.EntryID),
			zap.String("sentiment", message.Sentiment),
			zap.Strings("emotions", message.Emotions))

		if err := s.entryRepo.UpdateAnalysis(message.EntryID, message.Sentiment, message.Summary, message.Emotions, message.Keywords); err != nil {
			logger.Error("Failed to update entry with analysis", zap.Error(err))
			return err
		}

		logger.Info("Updated entry with NLP analysis", zap.String("entry_id", message.EntryID))
		if entry, err := s.entryRepo.GetByIDAny(message.EntryID); err == nil {
			_ = s.publishNotification(entry.UserID, 5, "Анализ завершен", "Эмоции и тональность обновлены", map[string]string{
				"entry_id": message.EntryID,
				"status":   "completed",
			})
		}

		return nil
	})
}

// StartTranscriptionConsumer starts consuming transcription results
func (s *DiaryService) StartTranscriptionConsumer() error {
	queueName := "transcription_completed"

	// Declare queue if not exists
	if err := s.mq.DeclareQueue(queueName); err != nil {
		return fmt.Errorf("failed to declare queue: %w", err)
	}

	logger.Info("Starting transcription consumer", zap.String("queue", queueName))

	// Consume messages
	return s.mq.Consume(queueName, func(body []byte) error {
		var message struct {
			EntryID       string `json:"entry_id"`
			UserID        string `json:"user_id"`
			Transcription string `json:"transcription"`
			Language      string `json:"language"`
		}

		if err := json.Unmarshal(body, &message); err != nil {
			logger.Error("Failed to unmarshal transcription message", zap.Error(err))
			return err
		}

		logger.Info("Received transcription result",
			zap.String("entry_id", message.EntryID),
			zap.Int("transcription_length", len(message.Transcription)))

		// Update entry with transcription
		entry, err := s.entryRepo.GetByID(message.EntryID, message.UserID)
		if err != nil {
			logger.Error("Failed to get entry for transcription update", zap.Error(err))
			return err
		}

		entry.Transcription = message.Transcription
		entry.Language = message.Language
		entry.Status = domain.StatusTranscribed

		if err := s.entryRepo.Update(entry); err != nil {
			logger.Error("Failed to update entry with transcription", zap.Error(err))
			return err
		}

		logger.Info("Updated entry with transcription", zap.String("entry_id", message.EntryID))
		_ = s.publishNotification(message.UserID, 2, "Транскрипция готова", "Текст записи обновлен", map[string]string{
			"entry_id": message.EntryID,
			"status":   "transcribed",
		})

		// Send to NLP queue for analysis
		if err := s.sendToNLPQueue(message.EntryID, message.Transcription); err != nil {
			logger.Error("Failed to send to NLP queue", zap.Error(err))
			// Don't fail the message, just log
		}
		_ = s.publishNotification(message.UserID, 4, "Запущен анализ", "Начат NLP-анализ эмоций", map[string]string{
			"entry_id": message.EntryID,
			"status":   "analyzing",
		})

		return nil
	})
}

func (s *DiaryService) publishNotification(userID string, notificationType int, title, message string, data map[string]string) error {
	if userID == "" || s.mq == nil {
		return nil
	}
	if err := s.mq.DeclareQueue("notification_queue"); err != nil {
		return err
	}
	payload := map[string]interface{}{
		"id":         fmt.Sprintf("%d", time.Now().UnixNano()),
		"user_id":    userID,
		"type":       notificationType,
		"title":      title,
		"message":    message,
		"data":       data,
		"created_at": time.Now(),
		"read":       false,
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return s.mq.Publish(ctx, "notification_queue", payload)
}
