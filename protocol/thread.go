package protocol

import "time"

type ThreadStatus string

const (
	ThreadStatusIdle        ThreadStatus = "idle"
	ThreadStatusBusy        ThreadStatus = "busy"
	ThreadStatusInterrupted ThreadStatus = "interrupted"
	ThreadStatusError       ThreadStatus = "error"
)

type Thread struct {
	Id        string         `json:"id"`
	UserId    string         `json:"userId"`
	Metadata  map[string]any `json:"metadata"`
	Status    ThreadStatus   `json:"status"`
	Messages  []Message      `json:"Messages"`
	CreatedAt time.Time      `json:"createdAt"`
	UpdatedAt time.Time      `json:"updatedAt"`
}
