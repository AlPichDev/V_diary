package client

import (
	storagepb "github.com/voice-diary/backend/internal/gen/storage"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type StorageClient struct {
	conn   *grpc.ClientConn
	client storagepb.StorageServiceClient
}

func NewStorageClient(addr string) (*StorageClient, error) {
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}
	return &StorageClient{
		conn:   conn,
		client: storagepb.NewStorageServiceClient(conn),
	}, nil
}

func (c *StorageClient) Close() error { return c.conn.Close() }

func (c *StorageClient) Client() storagepb.StorageServiceClient { return c.client }
