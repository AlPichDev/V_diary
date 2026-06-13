package service

import (
	"context"

	"github.com/voice-diary/backend/admin-service/domain"
	"github.com/voice-diary/backend/admin-service/repository/postgres"
)

type AdminLogService struct {
	repo *postgres.AdminLogRepository
}

func NewAdminLogService(repo *postgres.AdminLogRepository) *AdminLogService {
	return &AdminLogService{repo: repo}
}

func (s *AdminLogService) Log(ctx context.Context, log *domain.AdminLog) error {
	return s.repo.Create(ctx, log)
}

func (s *AdminLogService) List(ctx context.Context, limit, offset int) ([]domain.AdminLog, error) {
	if limit <= 0 {
		limit = 50
	}
	return s.repo.List(ctx, limit, offset)
}
