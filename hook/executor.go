package hook

import (
	"context"
	"fmt"
)

type Executor struct{}

func NewExecutor() *Executor {
	return &Executor{}
}

func (e *Executor) acquire(ctx context.Context, entry *registeredHook) error {
	if entry.state == nil {
		return nil
	}

	select {
	case entry.state.slot <- struct{}{}:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (e *Executor) release(entry *registeredHook) {
	<-entry.state.slot
}

func (e *Executor) Execute(ctx context.Context, entry *registeredHook, inv Invocation) (result *HookResult, err error) {
	if entry == nil || entry.hook == nil {
		return nil, ErrInvalidHook
	}

	if ctx == nil {
		return nil, ErrInvalidCtx
	}

	if err := e.acquire(ctx, entry); err != nil {
		return nil, err
	}

	if entry.state != nil {
		defer e.release(entry)
	}

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	defer func() {
		if recovered := recover(); recovered != nil {
			result = nil
			err = fmt.Errorf("hook %s panic: %v", entry.hook.Name(), recovered)
		}
	}()

	return entry.hook.Handle(ctx, inv)
}
