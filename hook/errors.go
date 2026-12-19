package hook

import "errors"

var (
	ErrInvalidHook  = errors.New("invalid hook")
	ErrHookExists   = errors.New("hook already exists")
	ErrHookNotFound = errors.New("hook not found")
	ErrInvalidPoint = errors.New("invalid point")
	ErrBusClosed    = errors.New("hook engine closed")
	ErrHookAborted  = errors.New("hook execution aborted")
	ErrInvalidCtx   = errors.New("invalid ctx")
)
