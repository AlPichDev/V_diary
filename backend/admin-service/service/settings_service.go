package service

import (
	"context"

	"github.com/voice-diary/backend/admin-service/domain"
	"github.com/voice-diary/backend/admin-service/repository/postgres"
)

type SettingsService struct {
	repo *postgres.SettingsRepository
}

func NewSettingsService(repo *postgres.SettingsRepository) *SettingsService {
	return &SettingsService{repo: repo}
}

func (s *SettingsService) GetAll(ctx context.Context) ([]domain.Setting, error) {
	return s.repo.GetAll(ctx)
}

func (s *SettingsService) Update(ctx context.Context, settings []domain.Setting) error {
	return s.repo.UpsertMany(ctx, settings)
}
