package protocol

import "time"

type Checkpoint struct {
	Id                 string    `json:"id"`
	ThreadId           string    `json:"threadId"`
	ParentCheckPointId string    `json:"parentCheckPointId"`
	Messages           []Message `json:"messages"`
	CreatedAt          time.Time `json:"createdAt"`
}
