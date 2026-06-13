package client

import (
	"context"
	"time"

	diarypb "github.com/voice-diary/backend/internal/gen/diary"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type DiaryClient struct {
	conn   *grpc.ClientConn
	client diarypb.DiaryServiceClient
}

func NewDiaryClient(addr string) (*DiaryClient, error) {
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}
	return &DiaryClient{
		conn:   conn,
		client: diarypb.NewDiaryServiceClient(conn),
	}, nil
}

func (c *DiaryClient) Close() error { return c.conn.Close() }

func (c *DiaryClient) Client() diarypb.DiaryServiceClient { return c.client }

func (c *DiaryClient) TimeoutContext(ctx context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(ctx, 10*time.Second)
}
