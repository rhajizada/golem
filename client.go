package golem

import (
	"errors"

	"github.com/gorcon/rcon"
)

// Executor executes a raw RCON command.
type Executor interface {
	Execute(command string) (string, error)
}

// Client implements MinecraftClient on top of an RCON executor.
type Client struct {
	executor Executor
}

// NewClient returns a Client backed by a gorcon RCON connection.
func NewClient(conn *rcon.Conn) *Client {
	return &Client{executor: conn}
}

// NewClientWithExecutor returns a Client backed by a custom executor.
func NewClientWithExecutor(executor Executor) (*Client, error) {
	if executor == nil {
		return nil, errors.New("executor is nil")
	}

	return &Client{executor: executor}, nil
}
