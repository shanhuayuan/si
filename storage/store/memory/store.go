package store

import (
	"context"
	"fmt"
	"sync"
	"time"

	"protocol"
)

type MemoryStore struct {
	threads     map[string]*protocol.Thread
	checkpoints map[string]*protocol.Checkpoint
	runs        map[string]*protocol.Run
	mu          sync.RWMutex
}

func (m *MemoryStore) AppendMessage(ctx context.Context, threadId string, msg *protocol.Message) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	t, ok := m.threads[threadId]
	if !ok {
		return fmt.Errorf("thread %s not found", threadId)
	}

	t.Messages = append(t.Messages, *msg)
	t.UpdatedAt = time.Now()
	return nil
}

func (m *MemoryStore) CreateRun(ctx context.Context, run *protocol.Run) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	clone := *run
	m.runs[run.Id] = &clone
	return nil
}

func (m *MemoryStore) CreateThread(ctx context.Context, thread *protocol.Thread) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, existed := m.threads[thread.Id]; existed {
		return fmt.Errorf("thread %s already exists", thread.Id)
	}

	clone := *thread
	m.threads[clone.Id] = &clone
	return nil
}

func (m *MemoryStore) DeleteThread(ctx context.Context, id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	delete(m.threads, id)
	return nil
}

func (m *MemoryStore) GetLatestCheckpoint(ctx context.Context, threadId string) (*protocol.Checkpoint, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var latest *protocol.Checkpoint

	for _, cp := range m.checkpoints {
		if cp.ThreadId == threadId {
			if latest == nil || cp.CreatedAt.After(latest.CreatedAt) {
				latest = cp
			}
		}
	}

	if latest == nil {
		return nil, nil
	}

	clone := *latest
	return &clone, nil
}

func (m *MemoryStore) GetRun(ctx context.Context, id string) (*protocol.Run, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	run, ok := m.runs[id]
	if !ok {
		return nil, fmt.Errorf("run %s not found", id)
	}

	clone := *run

	return &clone, nil
}

func (m *MemoryStore) GetThread(ctx context.Context, id string) (*protocol.Thread, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	t, ok := m.threads[id]
	if !ok {
		return nil, fmt.Errorf("thread %s not found", id)
	}

	clone := *t
	clone.Messages = make([]protocol.Message, len(t.Messages))
	copy(clone.Messages, t.Messages)

	return &clone, nil
}

func (m *MemoryStore) ListCheckpoints(ctx context.Context, threadId string, limit int, before string) ([]*protocol.Checkpoint, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var cps []*protocol.Checkpoint

	for _, cp := range m.checkpoints {
		if threadId == cp.ThreadId {
			clone := *cp
			cps = append(cps, &clone)
		}
	}

	if limit > 0 && len(cps) > limit {
		cps = cps[len(cps)-limit:]
	}

	return cps, nil
}

func (m *MemoryStore) ListRunsByThreadId(ctx context.Context, threadId string, limit int, offset int) ([]*protocol.Run, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var result []*protocol.Run
	for _, r := range m.runs {
		if r.ThreadId == threadId {
			clone := *r
			result = append(result, &clone)
		}
	}

	if offset > 0 && offset < len(result) {
		result = result[offset:]
	} else if offset >= len(result) {
		result = nil
	}

	if limit > 0 && len(result) > limit {
		result = result[:limit]
	}

	return result, nil
}

func (m *MemoryStore) SaveCheckpoint(ctx context.Context, cp *protocol.Checkpoint) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	clone := *cp
	m.checkpoints[cp.Id] = &clone
	return nil
}

func (m *MemoryStore) SearchThreads(ctx context.Context, userId string, limit int, offset int) ([]*protocol.Thread, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if userId == "" {
		return nil, fmt.Errorf("userId is empty")
	}

	var result []*protocol.Thread

	for _, t := range m.threads {
		if t.UserId != userId {
			continue
		}

		clone := *t
		clone.Messages = nil
		result = append(result, &clone)
	}

	if offset > 0 && offset < len(result) {
		result = result[offset:]
	} else if offset >= len(result) {
		result = nil
	}
	if limit > 0 && len(result) > limit {
		result = result[:limit]
	}
	return result, nil
}

func (m *MemoryStore) SetThreadStatus(ctx context.Context, id string, status protocol.ThreadStatus) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	t, ok := m.threads[id]

	if !ok {
		return fmt.Errorf("thread %s not found", id)
	}

	t.Status = status
	t.UpdatedAt = time.Now()
	return nil
}

func (m *MemoryStore) UpdateRun(ctx context.Context, run *protocol.Run) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	clone := *run
	m.runs[run.Id] = &clone
	return nil
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		threads:     make(map[string]*protocol.Thread),
		checkpoints: make(map[string]*protocol.Checkpoint),
		runs:        make(map[string]*protocol.Run),
	}
}
