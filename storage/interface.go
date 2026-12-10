package agent_storage

import (
	"context"
	"protocol"
)

type Store interface {
	CreateThread(ctx context.Context, thread *protocol.Thread) error
	GetThread(ctx context.Context, id string) (*protocol.Thread, error)
	DeleteThread(ctx context.Context, id string) error
	SetThreadStatus(ctx context.Context, id string, status protocol.ThreadStatus) error
	SearchThreads(ctx context.Context, userId string, limit, offset int) ([]*protocol.Thread, error)
	AppendMessage(ctx context.Context, threadId string, msg *protocol.Message) error

	SaveCheckpoint(ctx context.Context, cp *protocol.Checkpoint) error
	GetLatestCheckpoint(ctx context.Context, threadId string) (*protocol.Checkpoint, error)
	ListCheckpoints(ctx context.Context, threadId string, limit int, before string) ([]*protocol.Checkpoint, error)

	CreateRun(ctx context.Context, run *protocol.Run) error
	GetRun(ctx context.Context, id string) (*protocol.Run, error)
	UpdateRun(ctx context.Context, run *protocol.Run) error
	ListRunsByThreadId(ctx context.Context, threadId string, limit, offset int) ([]*protocol.Run, error)
}
