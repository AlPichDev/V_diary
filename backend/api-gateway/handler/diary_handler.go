package handler

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gorilla/mux"
	"github.com/redis/go-redis/v9"
	authpb "github.com/voice-diary/backend/internal/gen/auth"
	diarypb "github.com/voice-diary/backend/internal/gen/diary"
	storagepb "github.com/voice-diary/backend/internal/gen/storage"
	"github.com/voice-diary/backend/internal/pkg/logger"
	"github.com/voice-diary/backend/internal/pkg/middleware"
	"github.com/voice-diary/backend/internal/pkg/usage"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

type DiaryHandler struct {
	diaryClient   diarypb.DiaryServiceClient
	storageClient storagepb.StorageServiceClient
	authClient    authpb.AuthServiceClient
	redisClient   *redis.Client
}

func NewDiaryHandler(diaryConn *grpc.ClientConn, storageConn *grpc.ClientConn, authConn *grpc.ClientConn, redisClient *redis.Client) *DiaryHandler {
	return &DiaryHandler{
		diaryClient:   diarypb.NewDiaryServiceClient(diaryConn),
		storageClient: storagepb.NewStorageServiceClient(storageConn),
		authClient:    authpb.NewAuthServiceClient(authConn),
		redisClient:   redisClient,
	}
}

type CreateEntryRequest struct {
	Title           string `json:"title"`
	AudioFileID     string `json:"audio_file_id"`
	DurationSeconds int32  `json:"duration_seconds"`
}

func (h *DiaryHandler) CreateEntry(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	var req CreateEntryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	resp, err := h.diaryClient.CreateEntry(ctx, &diarypb.CreateEntryRequest{
		UserId:          userID,
		Title:           req.Title,
		AudioFileId:     req.AudioFileID,
		DurationSeconds: req.DurationSeconds,
	})

	if err != nil {
		logger.Error("Create entry failed", zap.Error(err))
		http.Error(w, "Failed to create entry", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	writeProtoJSON(w, resp.Entry)
}

func (h *DiaryHandler) GetEntry(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	vars := mux.Vars(r)
	entryID := vars["id"]

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	resp, err := h.diaryClient.GetEntry(ctx, &diarypb.GetEntryRequest{
		EntryId: entryID,
		UserId:  userID,
	})

	if err != nil {
		logger.Error("Get entry failed", zap.Error(err))
		http.Error(w, "Entry not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	writeProtoJSON(w, resp.Entry)
}

func (h *DiaryHandler) ListEntries(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Parse query parameters
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if page < 1 {
		page = 1
	}

	pageSize, _ := strconv.Atoi(r.URL.Query().Get("page_size"))
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	sortBy := r.URL.Query().Get("sort_by")
	if sortBy == "" {
		sortBy = "created_at"
	}

	sortOrder := r.URL.Query().Get("sort_order")
	if sortOrder == "" {
		sortOrder = "desc"
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Auto-recover stale/failed entries while user stays on entries page.
	h.reprocessUserStaleEntries(ctx, userID)

	resp, err := h.diaryClient.ListEntries(ctx, &diarypb.ListEntriesRequest{
		UserId:    userID,
		Page:      int32(page),
		PageSize:  int32(pageSize),
		SortBy:    sortBy,
		SortOrder: sortOrder,
	})

	if err != nil {
		logger.Error("List entries failed", zap.Error(err))
		http.Error(w, "Failed to list entries", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	writeProtoJSON(w, resp)
}

func (h *DiaryHandler) reprocessUserStaleEntries(ctx context.Context, userID string) {
	const pageSize int32 = 100
	const staleAfter = 90 * time.Second

	var page int32 = 1
	for {
		resp, err := h.diaryClient.ListEntries(ctx, &diarypb.ListEntriesRequest{
			UserId:    userID,
			Page:      page,
			PageSize:  pageSize,
			SortBy:    "updated_at",
			SortOrder: "desc",
		})
		if err != nil {
			logger.Error("Failed to list entries for stale reprocess", zap.Error(err))
			return
		}
		if len(resp.Entries) == 0 {
			return
		}

		for _, entry := range resp.Entries {
			if !shouldReprocessEntry(entry, staleAfter) {
				continue
			}
			_, err := h.diaryClient.ReprocessEntry(ctx, &diarypb.ReprocessEntryRequest{
				EntryId: entry.Id,
			})
			if err != nil {
				logger.Error("Failed to reprocess stale entry on list",
					zap.String("entry_id", entry.Id),
					zap.Error(err),
				)
			}
		}

		if int(page*pageSize) >= int(resp.Total) {
			return
		}
		page++
	}
}

func (h *DiaryHandler) UpdateEntry(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	vars := mux.Vars(r)
	entryID := vars["id"]

	var req struct {
		Title string   `json:"title"`
		Tags  []string `json:"tags"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	resp, err := h.diaryClient.UpdateEntry(ctx, &diarypb.UpdateEntryRequest{
		EntryId: entryID,
		UserId:  userID,
		Title:   req.Title,
		Tags:    req.Tags,
	})

	if err != nil {
		logger.Error("Update entry failed", zap.Error(err))
		http.Error(w, "Failed to update entry", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	writeProtoJSON(w, resp.Entry)
}

func (h *DiaryHandler) DeleteEntry(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	vars := mux.Vars(r)
	entryID := vars["id"]

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	_, err := h.diaryClient.DeleteEntry(ctx, &diarypb.DeleteEntryRequest{
		EntryId: entryID,
		UserId:  userID,
	})

	if err != nil {
		logger.Error("Delete entry failed", zap.Error(err))
		http.Error(w, "Failed to delete entry", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]bool{"success": true})
}

// ReprocessFailedEntries requeues all failed entries for current user.
func (h *DiaryHandler) ReprocessFailedEntries(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	page := int32(1)
	pageSize := int32(100)
	reprocessed := 0
	reprocessedIDs := make([]string, 0)
	staleAfter := 90 * time.Second

	for {
		resp, err := h.diaryClient.ListEntries(ctx, &diarypb.ListEntriesRequest{
			UserId:    userID,
			Page:      page,
			PageSize:  pageSize,
			SortBy:    "updated_at",
			SortOrder: "desc",
		})
		if err != nil {
			logger.Error("List entries failed during failed reprocess", zap.Error(err))
			http.Error(w, "Failed to list entries", http.StatusInternalServerError)
			return
		}

		if len(resp.Entries) == 0 {
			break
		}

		for _, entry := range resp.Entries {
			if !shouldReprocessEntry(entry, staleAfter) {
				continue
			}
			reprocessResp, err := h.diaryClient.ReprocessEntry(ctx, &diarypb.ReprocessEntryRequest{
				EntryId: entry.Id,
			})
			if err != nil || !reprocessResp.Success {
				logger.Error("Failed to reprocess failed entry",
					zap.String("entry_id", entry.Id),
					zap.Error(err),
				)
				continue
			}
			reprocessed++
			reprocessedIDs = append(reprocessedIDs, entry.Id)
		}

		if int(page*pageSize) >= int(resp.Total) {
			break
		}
		page++
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success":         true,
		"reprocessed":     reprocessed,
		"reprocessed_ids": reprocessedIDs,
	})
}

func shouldReprocessEntry(entry *diarypb.DiaryEntry, staleAfter time.Duration) bool {
	if entry == nil {
		return false
	}

	if entry.Status == diarypb.ProcessingStatus_FAILED {
		return true
	}

	// Auto-reprocess only truly stale states that mean processing has not started.
	if entry.Status != diarypb.ProcessingStatus_UPLOADED {
		return false
	}

	if entry.UpdatedAt == nil {
		return true
	}

	return time.Since(entry.UpdatedAt.AsTime()) > staleAfter
}

func (h *DiaryHandler) GetQuota(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	quota, err := h.getUserQuota(ctx, userID)
	if err != nil {
		logger.Error("Failed to get user quota", zap.String("user_id", userID), zap.Error(err))
		http.Error(w, "Failed to load quota", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(quota)
}

func (h *DiaryHandler) ActivateTrial(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	_, err := h.authClient.ActivateTrial(ctx, &authpb.ActivateTrialRequest{UserId: userID})
	if err != nil {
		logger.Warn("Failed to activate trial",
			zap.String("user_id", userID),
			zap.Error(err),
		)
		http.Error(w, "Trial already used or active", http.StatusConflict)
		return
	}

	logger.Info("Premium trial activated", zap.String("user_id", userID))
	quota, quotaErr := h.getUserQuota(ctx, userID)
	if quotaErr != nil {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"success": true,
		})
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"success": true,
		"quota":   quota,
	})
}

func (h *DiaryHandler) getUserQuota(ctx context.Context, userID string) (usage.Quota, error) {
	userResp, err := h.authClient.GetUser(ctx, &authpb.GetUserRequest{UserId: userID})
	if err != nil {
		return usage.Quota{}, err
	}
	if userResp.GetUser() == nil {
		return usage.Quota{}, errors.New("user not found")
	}

	effectiveTier := userResp.GetEffectiveTier()
	if userResp.GetUser().GetIsAdmin() {
		effectiveTier = "unlimited"
	}
	if effectiveTier == "" {
		effectiveTier = userResp.GetUser().GetTier()
		if effectiveTier == "" {
			effectiveTier = "basic"
		}
	}

	var trialEndsAt *time.Time
	if ts := userResp.GetUser().GetTrialEndsAt(); ts != nil {
		t := ts.AsTime()
		trialEndsAt = &t
	}

	usedEntries, usedDuration, usageErr := usage.ReadDailyUsage(ctx, h.redisClient, userID, time.Now())
	if usageErr != nil {
		logger.Warn("Redis quota read failed, fallback to diary-service",
			zap.String("user_id", userID),
			zap.Error(usageErr),
		)
		usedEntries, usedDuration, usageErr = h.readDailyUsageFromDiary(ctx, userID)
		if usageErr != nil {
			return usage.Quota{}, usageErr
		}
	}

	return usage.BuildQuota(
		effectiveTier,
		userResp.GetUser().GetTrialUsed(),
		usedEntries,
		usedDuration,
		userResp.GetIsTrialActive(),
		trialEndsAt,
		time.Now(),
	), nil
}

func (h *DiaryHandler) readDailyUsageFromDiary(ctx context.Context, userID string) (int64, int64, error) {
	var page int32 = 1
	const pageSize int32 = 100
	todayKey := usage.DateKeyUTC(time.Now())
	var usedEntries int64
	var usedDuration int64

	for {
		resp, err := h.diaryClient.ListEntries(ctx, &diarypb.ListEntriesRequest{
			UserId:    userID,
			Page:      page,
			PageSize:  pageSize,
			SortBy:    "created_at",
			SortOrder: "desc",
		})
		if err != nil {
			return 0, 0, err
		}
		if len(resp.Entries) == 0 {
			break
		}

		for _, entry := range resp.Entries {
			if entry.GetCreatedAt() == nil {
				continue
			}
			entryKey := usage.DateKeyUTC(entry.GetCreatedAt().AsTime())
			if entryKey != todayKey {
				continue
			}
			usedEntries++
			usedDuration += int64(entry.GetDurationSeconds())
		}
		if int(page*pageSize) >= int(resp.GetTotal()) {
			break
		}
		page++
	}
	return usedEntries, usedDuration, nil
}

// UploadEntry handles audio file upload and creates a diary entry
func (h *DiaryHandler) UploadEntry(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Parse multipart form (max 50MB)
	if err := r.ParseMultipartForm(50 << 20); err != nil {
		logger.Error("Failed to parse multipart form", zap.Error(err))
		http.Error(w, "Invalid form data", http.StatusBadRequest)
		return
	}

	// Get file from form
	file, header, err := r.FormFile("audio")
	if err != nil {
		logger.Error("Failed to get file from form", zap.Error(err))
		http.Error(w, "No audio file provided", http.StatusBadRequest)
		return
	}
	defer file.Close()

	// Get title and duration
	title := r.FormValue("title")
	if title == "" {
		title = fmt.Sprintf("Recording %s", time.Now().Format("2006-01-02 15:04:05"))
	}

	durationStr := r.FormValue("duration_seconds")
	duration, _ := strconv.Atoi(durationStr)
	if duration <= 0 {
		duration = 0
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	quota, err := h.getUserQuota(ctx, userID)
	if err != nil {
		logger.Error("Failed to check quota before upload", zap.String("user_id", userID), zap.Error(err))
		http.Error(w, "Failed to validate quota", http.StatusInternalServerError)
		return
	}
	if quota.UsedEntriesToday >= quota.MaxEntriesPerDay {
		writeQuotaExceeded(w, "limit_exceeded", "Вы исчерпали лимит записей на сегодня", quota)
		return
	}
	if duration > 0 && int64(duration) > quota.MaxDurationPerEntrySec {
		writeQuotaExceeded(w, "recording_too_long", "Запись слишком длинная для текущего тарифа", quota)
		return
	}
	if duration > 0 && quota.UsedDurationTodaySeconds+int64(duration) > quota.MaxDurationPerDaySeconds {
		writeQuotaExceeded(w, "limit_exceeded", "Превышен дневной лимит длительности записей", quota)
		return
	}

	// Read file content
	fileData, err := io.ReadAll(file)
	if err != nil {
		logger.Error("Failed to read file", zap.Error(err))
		http.Error(w, "Failed to read audio file", http.StatusInternalServerError)
		return
	}

	// Determine content type
	contentType := header.Header.Get("Content-Type")
	if contentType == "" {
		// Default to audio/webm for recorded audio
		contentType = "audio/webm"
	} else if strings.Contains(contentType, ";") {
		// Remove codec information (e.g., "audio/webm;codecs=opus" -> "audio/webm")
		contentType = strings.Split(contentType, ";")[0]
	}

	uploadResp, err := h.storageClient.UploadFile(ctx, &storagepb.UploadFileRequest{
		UserId:      userID,
		Filename:    header.Filename,
		ContentType: contentType,
		Content:     fileData,
	})

	if err != nil {
		logger.Error("Failed to upload file to storage", zap.Error(err))
		http.Error(w, "Failed to upload audio file", http.StatusInternalServerError)
		return
	}

	// Create diary entry
	createResp, err := h.diaryClient.CreateEntry(ctx, &diarypb.CreateEntryRequest{
		UserId:          userID,
		Title:           title,
		AudioFileId:     uploadResp.FileId,
		DurationSeconds: int32(duration),
	})

	if err != nil {
		logger.Error("Failed to create diary entry", zap.Error(err))
		http.Error(w, "Failed to create diary entry", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	writeProtoJSON(w, createResp.Entry)
}

func writeQuotaExceeded(w http.ResponseWriter, code, message string, quota usage.Quota) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusTooManyRequests)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"error":   code,
		"message": message,
		"quota":   quota,
	})
}

// Helper function to write protobuf messages as JSON
func writeProtoJSON(w http.ResponseWriter, msg proto.Message) {
	marshaler := protojson.MarshalOptions{
		EmitUnpopulated: true,
		UseProtoNames:   false,
	}

	data, err := marshaler.Marshal(msg)
	if err != nil {
		logger.Error("Failed to marshal proto to JSON", zap.Error(err))
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	w.Write(data)
}
