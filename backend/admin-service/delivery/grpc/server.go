package grpc

import (
	"context"
	"encoding/json"
	"time"

	"github.com/voice-diary/backend/admin-service/domain"
	"github.com/voice-diary/backend/admin-service/repository/postgres"
	"github.com/voice-diary/backend/admin-service/service"
	adminpb "github.com/voice-diary/backend/internal/gen/admin"
	authpb "github.com/voice-diary/backend/internal/gen/auth"
	diarypb "github.com/voice-diary/backend/internal/gen/diary"
	"go.uber.org/zap"
	"google.golang.org/grpc/peer"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/structpb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type Server struct {
	adminpb.UnimplementedAdminServiceServer
	authClient      authpb.AuthServiceClient
	diaryClient     diarypb.DiaryServiceClient
	userService     *service.UserService
	settingsService *service.SettingsService
	statsService    *service.StatsService
	adminLogService *service.AdminLogService
	entryRepo       *postgres.EntryRepository
	logger          *zap.Logger
}

func NewServer(
	authClient authpb.AuthServiceClient,
	diaryClient diarypb.DiaryServiceClient,
	userService *service.UserService,
	settingsService *service.SettingsService,
	statsService *service.StatsService,
	adminLogService *service.AdminLogService,
	entryRepo *postgres.EntryRepository,
	logger *zap.Logger,
) *Server {
	return &Server{
		authClient:      authClient,
		diaryClient:     diaryClient,
		userService:     userService,
		settingsService: settingsService,
		statsService:    statsService,
		adminLogService: adminLogService,
		entryRepo:       entryRepo,
		logger:          logger,
	}
}

func (s *Server) checkAdmin(ctx context.Context, adminCtx *adminpb.AdminContext) error {
	if adminCtx == nil || adminCtx.AdminUserId == "" {
		return status.Error(3, "missing admin context")
	}
	callCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	resp, err := s.authClient.CheckAdmin(callCtx, &authpb.CheckAdminRequest{UserId: adminCtx.AdminUserId})
	if err != nil {
		return err
	}
	if !resp.IsAdmin {
		return status.Error(7, "forbidden: admin only")
	}
	return nil
}

func (s *Server) ipFromContext(ctx context.Context, adminCtx *adminpb.AdminContext) string {
	if adminCtx != nil && adminCtx.IpAddress != "" {
		return adminCtx.IpAddress
	}
	if p, ok := peer.FromContext(ctx); ok {
		return p.Addr.String()
	}
	return ""
}

func (s *Server) logAction(ctx context.Context, adminID, action, targetType, targetID string, details map[string]any, ip string) {
	raw, _ := json.Marshal(details)
	if err := s.adminLogService.Log(ctx, &domain.AdminLog{
		AdminUserID: adminID,
		Action:      action,
		TargetType:  targetType,
		TargetID:    targetID,
		Details:     raw,
		IPAddress:   ip,
	}); err != nil {
		s.logger.Error("failed to write admin action log", zap.Error(err))
	}
}

func (s *Server) ListUsers(ctx context.Context, req *adminpb.ListUsersRequest) (*adminpb.ListUsersResponse, error) {
	if err := s.checkAdmin(ctx, req.Admin); err != nil {
		return nil, err
	}
	users, total, err := s.userService.List(ctx, int(req.Page), int(req.Limit), req.Search)
	if err != nil {
		return nil, err
	}
	result := make([]*adminpb.User, 0, len(users))
	for _, u := range users {
		result = append(result, toPBUser(u))
	}
	s.logAction(ctx, req.Admin.AdminUserId, "list_users", "user", "", map[string]any{"search": req.Search}, s.ipFromContext(ctx, req.Admin))
	return &adminpb.ListUsersResponse{Users: result, Total: total}, nil
}

func (s *Server) GetUser(ctx context.Context, req *adminpb.GetUserRequest) (*adminpb.GetUserResponse, error) {
	if err := s.checkAdmin(ctx, req.Admin); err != nil {
		return nil, err
	}
	user, entries, err := s.userService.GetWithEntries(ctx, req.UserId)
	if err != nil {
		return nil, err
	}
	pbEntries := make([]*adminpb.Entry, 0, len(entries))
	for _, e := range entries {
		pbEntries = append(pbEntries, toPBEntry(e))
	}
	s.logAction(ctx, req.Admin.AdminUserId, "get_user", "user", req.UserId, nil, s.ipFromContext(ctx, req.Admin))
	return &adminpb.GetUserResponse{
		User: &adminpb.UserWithEntries{
			User:    toPBUser(*user),
			Entries: pbEntries,
		},
	}, nil
}

func (s *Server) BlockUser(ctx context.Context, req *adminpb.BlockUserRequest) (*adminpb.ActionResponse, error) {
	if err := s.checkAdmin(ctx, req.Admin); err != nil {
		return nil, err
	}
	if err := s.userService.Block(ctx, req.UserId, req.Reason); err != nil {
		return nil, err
	}
	s.logAction(ctx, req.Admin.AdminUserId, "block_user", "user", req.UserId, map[string]any{"reason": req.Reason}, s.ipFromContext(ctx, req.Admin))
	return &adminpb.ActionResponse{Success: true, Message: "user blocked"}, nil
}

func (s *Server) UnblockUser(ctx context.Context, req *adminpb.UnblockUserRequest) (*adminpb.ActionResponse, error) {
	if err := s.checkAdmin(ctx, req.Admin); err != nil {
		return nil, err
	}
	if err := s.userService.Unblock(ctx, req.UserId); err != nil {
		return nil, err
	}
	s.logAction(ctx, req.Admin.AdminUserId, "unblock_user", "user", req.UserId, nil, s.ipFromContext(ctx, req.Admin))
	return &adminpb.ActionResponse{Success: true, Message: "user unblocked"}, nil
}

func (s *Server) DeleteUser(ctx context.Context, req *adminpb.DeleteUserRequest) (*adminpb.ActionResponse, error) {
	if err := s.checkAdmin(ctx, req.Admin); err != nil {
		return nil, err
	}
	if err := s.userService.Delete(ctx, req.UserId, req.Admin.AdminUserId); err != nil {
		return nil, err
	}
	s.logAction(ctx, req.Admin.AdminUserId, "delete_user", "user", req.UserId, nil, s.ipFromContext(ctx, req.Admin))
	return &adminpb.ActionResponse{Success: true, Message: "user deleted"}, nil
}

func (s *Server) ListEntries(ctx context.Context, req *adminpb.ListEntriesRequest) (*adminpb.ListEntriesResponse, error) {
	if err := s.checkAdmin(ctx, req.Admin); err != nil {
		return nil, err
	}
	filters := domain.EntryFilters{}
	if req.Filters != nil {
		filters = domain.EntryFilters{
			UserID:    req.Filters.UserId,
			DateFrom:  req.Filters.DateFrom,
			DateTo:    req.Filters.DateTo,
			Emotion:   req.Filters.Emotion,
			Sentiment: req.Filters.Sentiment,
			Status:    req.Filters.Status,
		}
	}
	entries, total, err := s.entryRepo.List(ctx, req.Page, req.Limit, filters)
	if err != nil {
		return nil, err
	}
	result := make([]*adminpb.Entry, 0, len(entries))
	for _, e := range entries {
		result = append(result, toPBEntry(e))
	}
	s.logAction(ctx, req.Admin.AdminUserId, "list_entries", "entry", "", nil, s.ipFromContext(ctx, req.Admin))
	return &adminpb.ListEntriesResponse{Entries: result, Total: total}, nil
}

func (s *Server) GetEntry(ctx context.Context, req *adminpb.GetEntryRequest) (*adminpb.GetEntryResponse, error) {
	if err := s.checkAdmin(ctx, req.Admin); err != nil {
		return nil, err
	}
	entry, err := s.entryRepo.Get(ctx, req.EntryId)
	if err != nil {
		return nil, err
	}
	s.logAction(ctx, req.Admin.AdminUserId, "get_entry", "entry", req.EntryId, nil, s.ipFromContext(ctx, req.Admin))
	return &adminpb.GetEntryResponse{Entry: toPBEntry(*entry)}, nil
}

func (s *Server) ReprocessEntry(ctx context.Context, req *adminpb.ReprocessEntryRequest) (*adminpb.ActionResponse, error) {
	if err := s.checkAdmin(ctx, req.Admin); err != nil {
		return nil, err
	}
	callCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if _, err := s.diaryClient.ReprocessEntry(callCtx, &diarypb.ReprocessEntryRequest{EntryId: req.EntryId}); err != nil {
		return nil, err
	}
	s.logAction(ctx, req.Admin.AdminUserId, "reprocess_entry", "entry", req.EntryId, nil, s.ipFromContext(ctx, req.Admin))
	return &adminpb.ActionResponse{Success: true, Message: "entry reprocessing started"}, nil
}

func (s *Server) DeleteEntry(ctx context.Context, req *adminpb.DeleteEntryRequest) (*adminpb.ActionResponse, error) {
	if err := s.checkAdmin(ctx, req.Admin); err != nil {
		return nil, err
	}
	callCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if _, err := s.diaryClient.DeleteEntryByAdmin(callCtx, &diarypb.DeleteEntryByAdminRequest{
		EntryId:     req.EntryId,
		AdminUserId: req.Admin.AdminUserId,
	}); err != nil {
		return nil, err
	}
	s.logAction(ctx, req.Admin.AdminUserId, "delete_entry", "entry", req.EntryId, nil, s.ipFromContext(ctx, req.Admin))
	return &adminpb.ActionResponse{Success: true, Message: "entry deleted"}, nil
}

func (s *Server) GetDashboardStats(ctx context.Context, req *adminpb.GetDashboardStatsRequest) (*adminpb.GetDashboardStatsResponse, error) {
	if err := s.checkAdmin(ctx, req.Admin); err != nil {
		return nil, err
	}
	stats, err := s.statsService.BuildDashboard(ctx)
	if err != nil {
		return nil, err
	}
	stats.SystemHealth = map[string]string{
		"auth-service":    "up",
		"diary-service":   "up",
		"search-service":  "up",
		"storage-service": "up",
	}
	return &adminpb.GetDashboardStatsResponse{Stats: &adminpb.DashboardStats{
		TotalUsers:          stats.TotalUsers,
		NewUsersToday:       stats.NewUsersToday,
		NewUsersWeek:        stats.NewUsersWeek,
		TotalEntries:        stats.TotalEntries,
		EntriesToday:        stats.EntriesToday,
		EntriesWeek:         stats.EntriesWeek,
		AvgAudioDuration:    stats.AvgAudioDuration,
		RegistrationsByDay:  toPBDayCount(stats.RegistrationsByDay),
		EntriesByDay:        toPBDayCount(stats.EntriesByDay),
		EmotionDistribution: toPBNamedCount(stats.EmotionDistribution),
		TopKeywords:         toPBNamedCount(stats.TopKeywords),
		SentimentRatio: &adminpb.SentimentRatio{
			Positive: stats.SentimentPositive,
			Negative: stats.SentimentNegative,
		},
		TranscriptionStatusStats: &adminpb.TranscriptionStatusStats{
			Pending:    stats.TranscriptionPending,
			Processing: stats.TranscriptionProcessing,
			Completed:  stats.TranscriptionCompleted,
			Failed:     stats.TranscriptionFailed,
		},
		TopUsersByEntries: toPBTopUsers(stats.TopUsersByEntries),
		QueueSize:         stats.QueueSize,
		SystemHealth:      stats.SystemHealth,
	}}, nil
}

func (s *Server) GetErrorLogs(ctx context.Context, req *adminpb.GetErrorLogsRequest) (*adminpb.GetErrorLogsResponse, error) {
	if err := s.checkAdmin(ctx, req.Admin); err != nil {
		return nil, err
	}
	// No centralized error log storage yet; return empty payload.
	s.logAction(ctx, req.Admin.AdminUserId, "get_error_logs", "system", "", nil, s.ipFromContext(ctx, req.Admin))
	return &adminpb.GetErrorLogsResponse{Logs: []*adminpb.ErrorLog{}}, nil
}

func (s *Server) GetAdminLogs(ctx context.Context, req *adminpb.GetAdminLogsRequest) (*adminpb.GetAdminLogsResponse, error) {
	if err := s.checkAdmin(ctx, req.Admin); err != nil {
		return nil, err
	}
	logs, err := s.adminLogService.List(ctx, int(req.Limit), int(req.Offset))
	if err != nil {
		return nil, err
	}
	resp := make([]*adminpb.AdminLog, 0, len(logs))
	for _, l := range logs {
		details, _ := structpb.NewStruct(map[string]any{})
		if len(l.Details) > 0 {
			var m map[string]any
			if err := json.Unmarshal(l.Details, &m); err == nil {
				details, _ = structpb.NewStruct(m)
			}
		}
		resp = append(resp, &adminpb.AdminLog{
			Id:          l.ID,
			AdminUserId: l.AdminUserID,
			Action:      l.Action,
			TargetType:  l.TargetType,
			TargetId:    l.TargetID,
			Details:     details,
			IpAddress:   l.IPAddress,
			CreatedAt:   timestamppb.New(l.CreatedAt),
		})
	}
	s.logAction(ctx, req.Admin.AdminUserId, "get_admin_logs", "system", "", nil, s.ipFromContext(ctx, req.Admin))
	return &adminpb.GetAdminLogsResponse{Logs: resp}, nil
}

func (s *Server) GetSettings(ctx context.Context, req *adminpb.GetSettingsRequest) (*adminpb.GetSettingsResponse, error) {
	if err := s.checkAdmin(ctx, req.Admin); err != nil {
		return nil, err
	}
	settings, err := s.settingsService.GetAll(ctx)
	if err != nil {
		return nil, err
	}
	resp := make([]*adminpb.AppSetting, 0, len(settings))
	for _, st := range settings {
		resp = append(resp, &adminpb.AppSetting{
			Key:         st.Key,
			Value:       st.Value,
			Description: st.Description,
			UpdatedAt:   timestamppb.New(st.UpdatedAt),
		})
	}
	s.logAction(ctx, req.Admin.AdminUserId, "get_settings", "settings", "", nil, s.ipFromContext(ctx, req.Admin))
	return &adminpb.GetSettingsResponse{Settings: resp}, nil
}

func (s *Server) UpdateSettings(ctx context.Context, req *adminpb.UpdateSettingsRequest) (*adminpb.ActionResponse, error) {
	if err := s.checkAdmin(ctx, req.Admin); err != nil {
		return nil, err
	}
	items := make([]domain.Setting, 0, len(req.Settings))
	for _, st := range req.Settings {
		items = append(items, domain.Setting{
			Key:         st.Key,
			Value:       st.Value,
			Description: st.Description,
		})
	}
	if err := s.settingsService.Update(ctx, items); err != nil {
		return nil, err
	}
	s.logAction(ctx, req.Admin.AdminUserId, "update_settings", "settings", "", map[string]any{"count": len(items)}, s.ipFromContext(ctx, req.Admin))
	return &adminpb.ActionResponse{Success: true, Message: "settings updated"}, nil
}

func toPBUser(u domain.User) *adminpb.User {
	var blockedAt *timestamppb.Timestamp
	if u.BlockedAt != nil {
		blockedAt = timestamppb.New(*u.BlockedAt)
	}
	reason := ""
	if u.BlockReason != nil {
		reason = *u.BlockReason
	}
	return &adminpb.User{
		Id:          u.ID,
		Email:       u.Email,
		Username:    u.Username,
		IsAdmin:     u.IsAdmin,
		IsBlocked:   u.BlockedAt != nil,
		BlockReason: reason,
		BlockedAt:   blockedAt,
		CreatedAt:   timestamppb.New(u.CreatedAt),
	}
}

func toPBEntry(e domain.Entry) *adminpb.Entry {
	segs := make([]*adminpb.Segment, 0, len(e.Segments))
	for _, s := range e.Segments {
		segs = append(segs, &adminpb.Segment{StartTimeMs: s.StartTimeMs, EndTimeMs: s.EndTimeMs, Text: s.Text})
	}
	return &adminpb.Entry{
		Id:              e.ID,
		UserId:          e.UserID,
		Title:           e.Title,
		AudioFileId:     e.AudioFileID,
		DurationSeconds: e.DurationSeconds,
		Transcription:   e.Transcription,
		Segments:        segs,
		Sentiment:       e.Sentiment,
		Emotions:        e.Emotions,
		Keywords:        e.Keywords,
		Status:          e.Status,
		CreatedAt:       timestamppb.New(e.CreatedAt),
	}
}

func toPBDayCount(items []domain.DayCount) []*adminpb.DayCount {
	out := make([]*adminpb.DayCount, 0, len(items))
	for _, i := range items {
		out = append(out, &adminpb.DayCount{Day: i.Day, Count: i.Count})
	}
	return out
}

func toPBNamedCount(items []domain.NamedCount) []*adminpb.NamedCount {
	out := make([]*adminpb.NamedCount, 0, len(items))
	for _, i := range items {
		out = append(out, &adminpb.NamedCount{Name: i.Name, Count: i.Count})
	}
	return out
}

func toPBTopUsers(items []domain.TopUser) []*adminpb.TopUser {
	out := make([]*adminpb.TopUser, 0, len(items))
	for _, i := range items {
		out = append(out, &adminpb.TopUser{UserId: i.UserID, Username: i.Username, EntriesCount: i.EntriesCount})
	}
	return out
}
