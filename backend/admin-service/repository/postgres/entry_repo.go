package postgres

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/voice-diary/backend/admin-service/domain"
	diarypb "github.com/voice-diary/backend/internal/gen/diary"
)

type EntryRepository struct {
	diary diarypb.DiaryServiceClient
}

func NewEntryRepository(diary diarypb.DiaryServiceClient) *EntryRepository {
	return &EntryRepository{diary: diary}
}

func (r *EntryRepository) List(ctx context.Context, page, limit int32, filters domain.EntryFilters) ([]domain.Entry, int32, error) {
	callCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	resp, err := r.diary.GetAllEntries(callCtx, &diarypb.GetAllEntriesRequest{
		Page:     page,
		PageSize: limit,
		Filters: &diarypb.EntryFilters{
			UserId:    filters.UserID,
			DateFrom:  filters.DateFrom,
			DateTo:    filters.DateTo,
			Emotion:   filters.Emotion,
			Sentiment: filters.Sentiment,
			Status:    strings.ToLower(filters.Status),
		},
	})
	if err != nil {
		return nil, 0, err
	}
	items := make([]domain.Entry, 0, len(resp.Entries))
	for _, e := range resp.Entries {
		items = append(items, mapPBEntry(e))
	}
	return items, resp.Total, nil
}

func (r *EntryRepository) Get(ctx context.Context, entryID string) (*domain.Entry, error) {
	callCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	resp, err := r.diary.GetAllEntries(callCtx, &diarypb.GetAllEntriesRequest{
		Filters:  &diarypb.EntryFilters{},
		Page:     1,
		PageSize: 1,
	})
	if err != nil {
		return nil, err
	}
	if resp.Total > 1 {
		resp, err = r.diary.GetAllEntries(callCtx, &diarypb.GetAllEntriesRequest{
			Filters:  &diarypb.EntryFilters{},
			Page:     1,
			PageSize: resp.Total,
		})
		if err != nil {
			return nil, err
		}
	}
	for _, e := range resp.Entries {
		if e.Id == entryID {
			mapped := mapPBEntry(e)
			return &mapped, nil
		}
	}
	return nil, errors.New("entry not found")
}

func mapPBEntry(e *diarypb.DiaryEntry) domain.Entry {
	segs := make([]domain.Segment, 0, len(e.Segments))
	for _, s := range e.Segments {
		segs = append(segs, domain.Segment{StartTimeMs: s.StartTimeMs, EndTimeMs: s.EndTimeMs, Text: s.Text})
	}
	status := "unknown"
	switch e.Status {
	case diarypb.ProcessingStatus_UPLOADED:
		status = "pending"
	case diarypb.ProcessingStatus_TRANSCRIBING, diarypb.ProcessingStatus_ANALYZING, diarypb.ProcessingStatus_TRANSCRIBED:
		status = "processing"
	case diarypb.ProcessingStatus_COMPLETED:
		status = "completed"
	case diarypb.ProcessingStatus_FAILED:
		status = "failed"
	}
	created := time.Now()
	if e.CreatedAt != nil {
		created = e.CreatedAt.AsTime()
	}
	return domain.Entry{
		ID:              e.Id,
		UserID:          e.UserId,
		Title:           e.Title,
		AudioFileID:     e.AudioFileId,
		DurationSeconds: e.DurationSeconds,
		Transcription:   e.Transcription,
		Segments:        segs,
		Sentiment:       e.Sentiment,
		Emotions:        e.Emotions,
		Keywords:        e.Keywords,
		Status:          status,
		CreatedAt:       created,
	}
}

func MapPBEntryForExternal(e *diarypb.DiaryEntry) domain.Entry {
	return mapPBEntry(e)
}
