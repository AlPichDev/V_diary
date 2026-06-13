package service

import (
	"context"
	"time"

	"github.com/voice-diary/backend/admin-service/domain"
	"github.com/voice-diary/backend/admin-service/repository/postgres"
	diarypb "github.com/voice-diary/backend/internal/gen/diary"
	searchpb "github.com/voice-diary/backend/internal/gen/search"
	storagepb "github.com/voice-diary/backend/internal/gen/storage"
)

type UserService struct {
	users   *postgres.UserRepository
	diary   diarypb.DiaryServiceClient
	storage storagepb.StorageServiceClient
	search  searchpb.SearchServiceClient
}

func NewUserService(users *postgres.UserRepository, diary diarypb.DiaryServiceClient, storage storagepb.StorageServiceClient, search searchpb.SearchServiceClient) *UserService {
	return &UserService{users: users, diary: diary, storage: storage, search: search}
}

func (s *UserService) List(ctx context.Context, page, limit int, search string) ([]domain.User, int32, error) {
	return s.users.List(ctx, page, limit, search)
}

func (s *UserService) GetWithEntries(ctx context.Context, userID string) (*domain.User, []domain.Entry, error) {
	user, err := s.users.GetByID(ctx, userID)
	if err != nil {
		return nil, nil, err
	}
	callCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	resp, err := s.diary.GetEntriesByUser(callCtx, &diarypb.GetEntriesByUserRequest{
		UserId:   userID,
		Page:     1,
		PageSize: 100,
		Filters:  &diarypb.EntryFilters{},
	})
	if err != nil {
		return nil, nil, err
	}
	entries := make([]domain.Entry, 0, len(resp.Entries))
	for _, e := range resp.Entries {
		entries = append(entries, postgres.MapPBEntryForExternal(e))
	}
	return user, entries, nil
}

func (s *UserService) Block(ctx context.Context, userID, reason string) error {
	return s.users.Block(ctx, userID, reason)
}

func (s *UserService) Unblock(ctx context.Context, userID string) error {
	return s.users.Unblock(ctx, userID)
}

func (s *UserService) Delete(ctx context.Context, userID, adminUserID string) error {
	callCtx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	resp, err := s.diary.GetEntriesByUser(callCtx, &diarypb.GetEntriesByUserRequest{
		UserId:   userID,
		Page:     1,
		PageSize: 10000,
		Filters:  &diarypb.EntryFilters{UserId: userID},
	})
	if err == nil {
		for _, e := range resp.Entries {
			_, _ = s.search.DeleteEntry(callCtx, &searchpb.DeleteEntryRequest{EntryId: e.Id, UserId: userID})
			if e.AudioFileId != "" {
				_, _ = s.storage.DeleteFile(callCtx, &storagepb.DeleteFileRequest{FileId: e.AudioFileId, UserId: userID})
			}
			_, _ = s.diary.DeleteEntryByAdmin(callCtx, &diarypb.DeleteEntryByAdminRequest{
				EntryId:     e.Id,
				AdminUserId: adminUserID,
			})
		}
	}
	return s.users.Delete(ctx, userID)
}
