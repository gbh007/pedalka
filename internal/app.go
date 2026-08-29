package internal

import (
	"log/slog"
	"sync/atomic"
	"time"

	"github.com/docker/docker/client"
)

type App struct {
	c           *client.Client
	logger      slog.Logger
	minLifeTime time.Duration

	data *atomic.Pointer[map[string]Container]

	addr string
}

func New(logger slog.Logger, addr string) (*App, error) {
	c, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		return nil, err
	}

	return &App{
		c:           c,
		logger:      logger,
		minLifeTime: time.Minute,
		data:        &atomic.Pointer[map[string]Container]{},
		addr:        addr,
	}, nil
}
