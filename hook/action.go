package hook

type Action string

const (
	ActionContinue Action = "continue"
	ActionStop     Action = "stop"
	ActionAbort    Action = "abort"
	//ActionSkip     Action = "skip"
	//ActionReject   Action = "reject"
)
