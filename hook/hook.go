package hook

type Config struct {
	ErrorPolicy ErrorPolicy
}

type Options struct {
	Priority   int
	Concurrent bool
}

type HookResult struct {
	Payload    any
	PayloadSet bool
	Action     Action
}
