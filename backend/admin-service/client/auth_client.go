package client

import (
	"context"
	"time"

	authpb "github.com/voice-diary/backend/internal/gen/auth"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type AuthClient struct {
	conn   *grpc.ClientConn
	client authpb.AuthServiceClient
}

func NewAuthClient(addr string) (*AuthClient, error) {
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}
	return &AuthClient{
		conn:   conn,
		client: authpb.NewAuthServiceClient(conn),
	}, nil
}

func (c *AuthClient) Close() error { return c.conn.Close() }

func (c *AuthClient) CheckAdmin(ctx context.Context, userID string) (bool, error) {
	callCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	resp, err := c.client.CheckAdmin(callCtx, &authpb.CheckAdminRequest{UserId: userID})
	if err != nil {
		return false, err
	}
	return resp.IsAdmin, nil
}
