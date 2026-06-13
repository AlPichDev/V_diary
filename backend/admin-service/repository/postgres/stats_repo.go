package postgres

import (
	"context"
	"time"

	"github.com/voice-diary/backend/admin-service/domain"
	diarypb "github.com/voice-diary/backend/internal/gen/diary"
)

type StatsRepository struct {
	userRepo *UserRepository
	diary    diarypb.DiaryServiceClient
}

func NewStatsRepository(userRepo *UserRepository, diary diarypb.DiaryServiceClient) *StatsRepository {
	return &StatsRepository{userRepo: userRepo, diary: diary}
}

func (r *StatsRepository) Collect(ctx context.Context) (*domain.DashboardStats, []domain.Entry, error) {
	totalUsers, newUsersToday, newUsersWeek, err := r.userRepo.CountStats(ctx)
	if err != nil {
		return nil, nil, err
	}

	callCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	resp, err := r.diary.GetAllEntries(callCtx, &diarypb.GetAllEntriesRequest{
		Page:     1,
		PageSize: 10000,
		Filters:  &diarypb.EntryFilters{},
	})
	if err != nil {
		return nil, nil, err
	}

	entries := make([]domain.Entry, 0, len(resp.Entries))
	for _, e := range resp.Entries {
		entries = append(entries, mapPBEntry(e))
	}

	stats := &domain.DashboardStats{
		TotalUsers:    totalUsers,
		NewUsersToday: newUsersToday,
		NewUsersWeek:  newUsersWeek,
		TotalEntries:  int32(len(entries)),
	}
	return stats, entries, nil
}
