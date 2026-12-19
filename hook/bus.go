package hook

import (
	"context"
	"errors"
	"fmt"
)

type Bus struct {
	config   Config
	registry *Registry
	executor *Executor
}

func NewBus(config Config) *Bus {
	if config.ErrorPolicy < ErrorStop || config.ErrorPolicy > ErrorAggregate {
		config.ErrorPolicy = ErrorStop
	}

	return &Bus{config: config, registry: NewRegistry(), executor: NewExecutor()}
}

func (b *Bus) Register(point Point, hook Hook, options Options) error {
	if b == nil {
		return ErrBusClosed
	}

	return b.registry.Register(point, hook, options)
}

func (b *Bus) Unregister(point Point, name string) error {
	if b == nil {
		return ErrBusClosed
	}

	return b.registry.UnRegister(point, name)
}

func (b *Bus) validate(ctx context.Context, inv Invocation) error {
	if b == nil {
		return ErrBusClosed
	}

	if ctx == nil {
		return ErrInvalidCtx
	}

	if inv.Point == "" {
		return ErrInvalidPoint
	}

	return ctx.Err()
}

func (b *Bus) Invoke(ctx context.Context, inv Invocation) (*Result, error) {
	if err := b.validate(ctx, inv); err != nil {
		return nil, err
	}

	entries := b.registry.Hooks(inv.Point)

	result := &Result{Payload: inv.Payload, Action: ActionContinue}

	var hookErrors []error

	for _, entry := range entries {
		if err := ctx.Err(); err != nil {
			result.Errors = hookErrors
			return result, err
		}

		inv.Payload = result.Payload
		next, err := b.executor.Execute(ctx, entry, inv)

		if err != nil {
			if ctxErr := ctx.Err(); ctxErr != nil {
				result.Errors = hookErrors
				return result, ctxErr
			}

			hookErr := fmt.Errorf("hook %q: %w", entry.hook.Name(), err)
			hookErrors = append(hookErrors, hookErr)

			if b.config.ErrorPolicy == ErrorStop {
				result.Errors = hookErrors
				return result, hookErr
			}

			continue
		}

		if next.PayloadSet {
			result.Payload = next.Payload
		}

		switch next.Action {
		case "", ActionContinue:
			continue
		case ActionStop:
			result.Action = ActionStop
			result.Errors = hookErrors

			if b.config.ErrorPolicy == ErrorAggregate {
				return result, errors.Join(hookErrors...)
			}

			return result, nil
		case ActionAbort:
			result.Action = ActionAbort

			abortErr := fmt.Errorf("%w: hook %q", ErrHookAborted, entry.hook.Name())

			hookErrors = append(hookErrors, abortErr)
			result.Errors = hookErrors

			if b.config.ErrorPolicy == ErrorAggregate {
				return result, errors.Join(hookErrors...)
			}

			return result, abortErr
		default:
			return result, fmt.Errorf("hook %q returned invalid action %q", entry.hook.Name(), next.Action)
		}
	}

	result.Errors = hookErrors

	if b.config.ErrorPolicy == ErrorAggregate {
		return result, errors.Join(hookErrors...)
	}

	return result, nil
}
