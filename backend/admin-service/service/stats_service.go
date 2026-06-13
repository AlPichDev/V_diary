package service

import (
	"context"
	"sort"
	"time"

	"github.com/voice-diary/backend/admin-service/domain"
	"github.com/voice-diary/backend/admin-service/pkg/rabbitmq"
	"github.com/voice-diary/backend/admin-service/repository/postgres"
)

type StatsService struct {
	statsRepo *postgres.StatsRepository
	usersRepo *postgres.UserRepository
	rmq       *rabbitmq.Client
}

func NewStatsService(statsRepo *postgres.StatsRepository, usersRepo *postgres.UserRepository, rmq *rabbitmq.Client) *StatsService {
	return &StatsService{statsRepo: statsRepo, usersRepo: usersRepo, rmq: rmq}
}

func (s *StatsService) BuildDashboard(ctx context.Context) (*domain.DashboardStats, error) {
	stats, entries, err := s.statsRepo.Collect(ctx)
	if err != nil {
		return nil, err
	}
	regByDay, err := s.usersRepo.RegistrationsByDay(ctx, 30)
	if err == nil {
		stats.RegistrationsByDay = regByDay
	}

	today := time.Now().Truncate(24 * time.Hour)
	weekAgo := time.Now().Add(-7 * 24 * time.Hour)

	entryByDayMap := map[string]int32{}
	emotions := map[string]int32{}
	keywords := map[string]int32{}
	perUser := map[string]int32{}
	var sentimentPos, sentimentNeg int32
	var totalDuration int64

	for _, e := range entries {
		day := e.CreatedAt.Format("2006-01-02")
		entryByDayMap[day]++
		for _, em := range e.Emotions {
			emotions[em]++
		}
		for _, kw := range e.Keywords {
			keywords[kw]++
		}
		perUser[e.UserID]++
		if e.Sentiment == "positive" {
			sentimentPos++
		}
		if e.Sentiment == "negative" {
			sentimentNeg++
		}
		totalDuration += int64(e.DurationSeconds)

		if e.CreatedAt.After(today) {
			stats.EntriesToday++
		}
		if e.CreatedAt.After(weekAgo) {
			stats.EntriesWeek++
		}
		switch e.Status {
		case "pending":
			stats.TranscriptionPending++
		case "processing":
			stats.TranscriptionProcessing++
		case "completed":
			stats.TranscriptionCompleted++
		case "failed":
			stats.TranscriptionFailed++
		}
	}
	if len(entries) > 0 {
		stats.AvgAudioDuration = float64(totalDuration) / float64(len(entries))
	}
	stats.SentimentPositive = sentimentPos
	stats.SentimentNegative = sentimentNeg

	stats.EntriesByDay = make([]domain.DayCount, 0, 30)
	for i := 29; i >= 0; i-- {
		d := time.Now().AddDate(0, 0, -i).Format("2006-01-02")
		stats.EntriesByDay = append(stats.EntriesByDay, domain.DayCount{Day: d, Count: entryByDayMap[d]})
	}

	emotionItems := make([]domain.NamedCount, 0, len(emotions))
	for k, v := range emotions {
		emotionItems = append(emotionItems, domain.NamedCount{Name: k, Count: v})
	}
	sort.Slice(emotionItems, func(i, j int) bool { return emotionItems[i].Count > emotionItems[j].Count })
	stats.EmotionDistribution = emotionItems

	keywordItems := make([]domain.NamedCount, 0, len(keywords))
	for k, v := range keywords {
		keywordItems = append(keywordItems, domain.NamedCount{Name: k, Count: v})
	}
	sort.Slice(keywordItems, func(i, j int) bool { return keywordItems[i].Count > keywordItems[j].Count })
	if len(keywordItems) > 10 {
		keywordItems = keywordItems[:10]
	}
	stats.TopKeywords = keywordItems

	topUsers := make([]domain.TopUser, 0, len(perUser))
	for uid, cnt := range perUser {
		topUsers = append(topUsers, domain.TopUser{UserID: uid, Username: uid, EntriesCount: cnt})
	}
	sort.Slice(topUsers, func(i, j int) bool { return topUsers[i].EntriesCount > topUsers[j].EntriesCount })
	if len(topUsers) > 5 {
		topUsers = topUsers[:5]
	}
	stats.TopUsersByEntries = topUsers

	if s.rmq != nil {
		if size, err := s.rmq.QueueSize("transcription_queue"); err == nil {
			stats.QueueSize = size
		}
	}
	return stats, nil
}
