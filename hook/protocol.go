package hook

import "context"

type Point string

type Hook interface {
	Name() string
	Handle(ctx context.Context, inv Invocation) (*HookResult, error)
}
