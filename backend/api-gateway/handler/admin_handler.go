package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/gorilla/mux"
	adminpb "github.com/voice-diary/backend/internal/gen/admin"
	"github.com/voice-diary/backend/internal/pkg/middleware"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

type AdminHandler struct {
	client adminpb.AdminServiceClient
}

func NewAdminHandler(conn *grpc.ClientConn) *AdminHandler {
	return &AdminHandler{client: adminpb.NewAdminServiceClient(conn)}
}

func adminContext(r *http.Request) *adminpb.AdminContext {
	userID, _ := middleware.GetUserIDFromContext(r.Context())
	return &adminpb.AdminContext{
		AdminUserId: userID,
		IpAddress:   r.Header.Get("X-Forwarded-For"),
	}
}

func writeProto(w http.ResponseWriter, v proto.Message) {
	w.Header().Set("Content-Type", "application/json")
	data, _ := protojson.Marshal(v)
	_, _ = w.Write(data)
}

func parsePageLimit(r *http.Request) (int32, int32) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 200 {
		limit = 20
	}
	return int32(page), int32(limit)
}

func (h *AdminHandler) ListUsers(w http.ResponseWriter, r *http.Request) {
	page, limit := parsePageLimit(r)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	resp, err := h.client.ListUsers(ctx, &adminpb.ListUsersRequest{
		Admin:  adminContext(r),
		Page:   page,
		Limit:  limit,
		Search: r.URL.Query().Get("search"),
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusForbidden)
		return
	}
	writeProto(w, resp)
}

func (h *AdminHandler) GetUser(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	resp, err := h.client.GetUser(ctx, &adminpb.GetUserRequest{
		Admin:  adminContext(r),
		UserId: mux.Vars(r)["id"],
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	writeProto(w, resp)
}

func (h *AdminHandler) BlockUser(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		Reason string `json:"reason"`
	}
	_ = json.NewDecoder(r.Body).Decode(&payload)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	resp, err := h.client.BlockUser(ctx, &adminpb.BlockUserRequest{
		Admin:  adminContext(r),
		UserId: mux.Vars(r)["id"],
		Reason: payload.Reason,
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeProto(w, resp)
}

func (h *AdminHandler) UnblockUser(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	resp, err := h.client.UnblockUser(ctx, &adminpb.UnblockUserRequest{
		Admin:  adminContext(r),
		UserId: mux.Vars(r)["id"],
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeProto(w, resp)
}

func (h *AdminHandler) DeleteUser(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	resp, err := h.client.DeleteUser(ctx, &adminpb.DeleteUserRequest{
		Admin:  adminContext(r),
		UserId: mux.Vars(r)["id"],
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeProto(w, resp)
}

func (h *AdminHandler) ListEntries(w http.ResponseWriter, r *http.Request) {
	page, limit := parsePageLimit(r)
	dateFrom, _ := strconv.ParseInt(r.URL.Query().Get("date_from"), 10, 64)
	dateTo, _ := strconv.ParseInt(r.URL.Query().Get("date_to"), 10, 64)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	resp, err := h.client.ListEntries(ctx, &adminpb.ListEntriesRequest{
		Admin: adminContext(r),
		Page:  page,
		Limit: limit,
		Filters: &adminpb.EntryFilters{
			UserId:    r.URL.Query().Get("user_id"),
			DateFrom:  dateFrom,
			DateTo:    dateTo,
			Emotion:   r.URL.Query().Get("emotion"),
			Sentiment: r.URL.Query().Get("sentiment"),
			Status:    r.URL.Query().Get("status"),
		},
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeProto(w, resp)
}

func (h *AdminHandler) GetEntry(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	resp, err := h.client.GetEntry(ctx, &adminpb.GetEntryRequest{
		Admin:   adminContext(r),
		EntryId: mux.Vars(r)["id"],
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	writeProto(w, resp)
}

func (h *AdminHandler) ReprocessEntry(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	resp, err := h.client.ReprocessEntry(ctx, &adminpb.ReprocessEntryRequest{
		Admin:   adminContext(r),
		EntryId: mux.Vars(r)["id"],
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeProto(w, resp)
}

func (h *AdminHandler) DeleteEntry(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	resp, err := h.client.DeleteEntry(ctx, &adminpb.DeleteEntryRequest{
		Admin:   adminContext(r),
		EntryId: mux.Vars(r)["id"],
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeProto(w, resp)
}

func (h *AdminHandler) GetDashboardStats(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	resp, err := h.client.GetDashboardStats(ctx, &adminpb.GetDashboardStatsRequest{Admin: adminContext(r)})
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeProto(w, resp)
}

func (h *AdminHandler) GetErrorLogs(w http.ResponseWriter, r *http.Request) {
	limit, offset := 50, 0
	if v, err := strconv.Atoi(r.URL.Query().Get("limit")); err == nil {
		limit = v
	}
	if v, err := strconv.Atoi(r.URL.Query().Get("offset")); err == nil {
		offset = v
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	resp, err := h.client.GetErrorLogs(ctx, &adminpb.GetErrorLogsRequest{
		Admin:  adminContext(r),
		Limit:  int32(limit),
		Offset: int32(offset),
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeProto(w, resp)
}

func (h *AdminHandler) GetAdminLogs(w http.ResponseWriter, r *http.Request) {
	limit, offset := 50, 0
	if v, err := strconv.Atoi(r.URL.Query().Get("limit")); err == nil {
		limit = v
	}
	if v, err := strconv.Atoi(r.URL.Query().Get("offset")); err == nil {
		offset = v
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	resp, err := h.client.GetAdminLogs(ctx, &adminpb.GetAdminLogsRequest{
		Admin:  adminContext(r),
		Limit:  int32(limit),
		Offset: int32(offset),
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeProto(w, resp)
}

func (h *AdminHandler) GetSettings(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	resp, err := h.client.GetSettings(ctx, &adminpb.GetSettingsRequest{Admin: adminContext(r)})
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeProto(w, resp)
}

func (h *AdminHandler) UpdateSettings(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		Settings []*adminpb.AppSetting `json:"settings"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	resp, err := h.client.UpdateSettings(ctx, &adminpb.UpdateSettingsRequest{
		Admin:    adminContext(r),
		Settings: payload.Settings,
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeProto(w, resp)
}
