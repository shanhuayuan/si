package hook

import (
	"sort"
	"sync"
	"sync/atomic"
)

type hookState struct {
	slot chan struct{}
}

type registeredHook struct {
	hook    Hook
	options Options
	seq     int64
	state   *hookState
}

type Registry struct {
	mu    sync.RWMutex
	hooks map[Point][]*registeredHook
	seq   atomic.Int64
}

func NewRegistry() *Registry {
	return &Registry{hooks: make(map[Point][]*registeredHook)}
}

func (r *Registry) Register(point Point, hook Hook, options Options) error {
	if r == nil || point == "" || hook == nil || hook.Name() == "" {
		return ErrInvalidHook
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	entries := r.hooks[point]
	for _, entry := range entries {
		if entry.hook.Name() == hook.Name() {
			return ErrHookExists
		}
	}

	entry := &registeredHook{
		hook:    hook,
		options: options,
		seq:     r.seq.Add(1),
	}

	if !options.Concurrent {
		entry.state = &hookState{slot: make(chan struct{}, 1)}
	}

	entries = append(entries, entry)

	lambda := func(i, j int) bool {
		if entries[i].options.Priority != entries[j].options.Priority {
			return entries[i].options.Priority > entries[j].options.Priority
		}

		return entries[i].seq < entries[j].seq
	}

	sort.SliceStable(entries, lambda)

	r.hooks[point] = entries
	return nil
}

func (r *Registry) UnRegister(hookPoint Point, name string) error {
	if r == nil || hookPoint == "" || name == "" {
		return ErrInvalidHook
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	entries := r.hooks[hookPoint]
	for i, entry := range entries {
		if entry.hook.Name() == name {
			updated := append(entries[:i], entries[i+1:]...)

			if len(updated) == 0 {
				delete(r.hooks, hookPoint)
			} else {
				r.hooks[hookPoint] = updated
			}

			return nil
		}
	}

	return ErrHookNotFound
}

func (r *Registry) Hooks(point Point) []*registeredHook {
	if r == nil {
		return nil
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	return append([]*registeredHook(nil), r.hooks[point]...)
}
