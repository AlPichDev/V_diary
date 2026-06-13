package grpc

import (
	"context"

	"github.com/voice-diary/backend/auth-service/service"
	authpb "github.com/voice-diary/backend/internal/gen/auth"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type authHandler struct {
	authpb.UnimplementedAuthServiceServer
	authService *service.AuthService
}

// NewAuthHandler creates a new auth handler
func NewAuthHandler(authService *service.AuthService) authpb.AuthServiceServer {
	return &authHandler{
		authService: authService,
	}
}

func (h *authHandler) Register(ctx context.Context, req *authpb.RegisterRequest) (*authpb.RegisterResponse, error) {
	user, accessToken, refreshToken, err := h.authService.Register(req.Email, req.Password, req.Username)
	if err != nil {
		return nil, err
	}

	return &authpb.RegisterResponse{
		UserId:       user.ID,
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    86400, // 24 hours in seconds
	}, nil
}

func (h *authHandler) Login(ctx context.Context, req *authpb.LoginRequest) (*authpb.LoginResponse, error) {
	user, accessToken, refreshToken, err := h.authService.Login(req.Email, req.Password)
	if err != nil {
		return nil, err
	}

	return &authpb.LoginResponse{
		UserId:       user.ID,
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    86400, // 24 hours in seconds
		User: &authpb.User{
			Id:        user.ID,
			Email:     user.Email,
			Username:  user.Username,
			Tier:      user.Tier,
			TrialUsed: user.TrialUsed,
			IsAdmin:   user.IsAdmin,
			IsBlocked: user.BlockedAt != nil,
			BlockReason: func() string {
				if user.BlockReason == nil {
					return ""
				}
				return *user.BlockReason
			}(),
			BlockedAt: func() *timestamppb.Timestamp {
				if user.BlockedAt == nil {
					return nil
				}
				return timestamppb.New(*user.BlockedAt)
			}(),
			TrialActivatedAt: func() *timestamppb.Timestamp {
				if user.TrialActivatedAt == nil {
					return nil
				}
				return timestamppb.New(*user.TrialActivatedAt)
			}(),
			TrialEndsAt: func() *timestamppb.Timestamp {
				if user.TrialEndsAt == nil {
					return nil
				}
				return timestamppb.New(*user.TrialEndsAt)
			}(),
			CreatedAt: timestamppb.New(user.CreatedAt),
			UpdatedAt: timestamppb.New(user.UpdatedAt),
		},
	}, nil
}

func (h *authHandler) Logout(ctx context.Context, req *authpb.LogoutRequest) (*authpb.LogoutResponse, error) {
	err := h.authService.Logout(req.AccessToken)
	if err != nil {
		return &authpb.LogoutResponse{Success: false}, err
	}

	return &authpb.LogoutResponse{Success: true}, nil
}

func (h *authHandler) RefreshToken(ctx context.Context, req *authpb.RefreshTokenRequest) (*authpb.RefreshTokenResponse, error) {
	accessToken, refreshToken, err := h.authService.RefreshToken(req.RefreshToken)
	if err != nil {
		return nil, err
	}

	return &authpb.RefreshTokenResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    86400, // 24 hours in seconds
	}, nil
}

func (h *authHandler) ValidateToken(ctx context.Context, req *authpb.ValidateTokenRequest) (*authpb.ValidateTokenResponse, error) {
	userID, email, err := h.authService.ValidateToken(req.AccessToken)
	if err != nil {
		return &authpb.ValidateTokenResponse{Valid: false}, nil
	}

	return &authpb.ValidateTokenResponse{
		Valid:  true,
		UserId: userID,
		Email:  email,
	}, nil
}

func (h *authHandler) ChangePassword(ctx context.Context, req *authpb.ChangePasswordRequest) (*authpb.ChangePasswordResponse, error) {
	err := h.authService.ChangePassword(req.UserId, req.OldPassword, req.NewPassword)
	if err != nil {
		return &authpb.ChangePasswordResponse{Success: false}, err
	}

	return &authpb.ChangePasswordResponse{Success: true}, nil
}

func (h *authHandler) CheckAdmin(ctx context.Context, req *authpb.CheckAdminRequest) (*authpb.CheckAdminResponse, error) {
	isAdmin, err := h.authService.CheckAdmin(req.UserId)
	if err != nil {
		return nil, err
	}
	return &authpb.CheckAdminResponse{IsAdmin: isAdmin}, nil
}

func (h *authHandler) CheckBlocked(ctx context.Context, req *authpb.CheckBlockedRequest) (*authpb.CheckBlockedResponse, error) {
	isBlocked, reason, err := h.authService.CheckBlocked(req.UserId)
	if err != nil {
		return nil, err
	}
	if reason == "" && isBlocked {
		reason = "blocked by administrator"
	}
	return &authpb.CheckBlockedResponse{IsBlocked: isBlocked, Reason: reason}, nil
}

func (h *authHandler) GetUser(ctx context.Context, req *authpb.GetUserRequest) (*authpb.GetUserResponse, error) {
	user, err := h.authService.GetUser(req.UserId)
	if err != nil {
		return nil, err
	}
	return &authpb.GetUserResponse{
		User: &authpb.User{
			Id:        user.ID,
			Email:     user.Email,
			Username:  user.Username,
			Tier:      user.Tier,
			TrialUsed: user.TrialUsed,
			IsAdmin:   user.IsAdmin,
			IsBlocked: user.BlockedAt != nil,
			BlockReason: func() string {
				if user.BlockReason == nil {
					return ""
				}
				return *user.BlockReason
			}(),
			BlockedAt: func() *timestamppb.Timestamp {
				if user.BlockedAt == nil {
					return nil
				}
				return timestamppb.New(*user.BlockedAt)
			}(),
			TrialActivatedAt: func() *timestamppb.Timestamp {
				if user.TrialActivatedAt == nil {
					return nil
				}
				return timestamppb.New(*user.TrialActivatedAt)
			}(),
			TrialEndsAt: func() *timestamppb.Timestamp {
				if user.TrialEndsAt == nil {
					return nil
				}
				return timestamppb.New(*user.TrialEndsAt)
			}(),
			CreatedAt: timestamppb.New(user.CreatedAt),
			UpdatedAt: timestamppb.New(user.UpdatedAt),
		},
		EffectiveTier: user.GetEffectiveTier(),
		IsTrialActive: user.IsPremiumTrialActive(),
	}, nil
}

func (h *authHandler) ActivateTrial(ctx context.Context, req *authpb.ActivateTrialRequest) (*authpb.ActivateTrialResponse, error) {
	user, err := h.authService.ActivateTrial(req.UserId)
	if err != nil {
		return nil, err
	}
	return &authpb.ActivateTrialResponse{
		Success: true,
		User: &authpb.User{
			Id:        user.ID,
			Email:     user.Email,
			Username:  user.Username,
			Tier:      user.Tier,
			TrialUsed: user.TrialUsed,
			IsAdmin:   user.IsAdmin,
			IsBlocked: user.BlockedAt != nil,
			BlockReason: func() string {
				if user.BlockReason == nil {
					return ""
				}
				return *user.BlockReason
			}(),
			BlockedAt: func() *timestamppb.Timestamp {
				if user.BlockedAt == nil {
					return nil
				}
				return timestamppb.New(*user.BlockedAt)
			}(),
			TrialActivatedAt: func() *timestamppb.Timestamp {
				if user.TrialActivatedAt == nil {
					return nil
				}
				return timestamppb.New(*user.TrialActivatedAt)
			}(),
			TrialEndsAt: func() *timestamppb.Timestamp {
				if user.TrialEndsAt == nil {
					return nil
				}
				return timestamppb.New(*user.TrialEndsAt)
			}(),
			CreatedAt: timestamppb.New(user.CreatedAt),
			UpdatedAt: timestamppb.New(user.UpdatedAt),
		},
		EffectiveTier: user.GetEffectiveTier(),
		IsTrialActive: user.IsPremiumTrialActive(),
	}, nil
}
