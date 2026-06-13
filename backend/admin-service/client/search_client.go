package client

import (
	searchpb "github.com/voice-diary/backend/internal/gen/search"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type SearchClient struct {
	conn   *grpc.ClientConn
	client searchpb.SearchServiceClient
}

func NewSearchClient(addr string) (*SearchClient, error) {
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}
	return &SearchClient{
		conn:   conn,
		client: searchpb.NewSearchServiceClient(conn),
	}, nil
}

func (c *SearchClient) Close() error { return c.conn.Close() }

func (c *SearchClient) Client() searchpb.SearchServiceClient { return c.client }
