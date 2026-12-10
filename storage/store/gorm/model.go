package store

import (
	"time"

	"protocol"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ContentPart struct {
	Id         string `gorm:"primaryKey"`
	MessageId  string
	Idx        int
	Type       string
	Name       string
	Text       string
	Url        string
	Base64Data string
	FileId     string
	MimeType   string
	Detail     string
	Extra      map[string]any `gorm:"serializer:json;type:json"`
}

type FunctionCall struct {
	Name      string
	Arguments string
}

type ToolCall struct {
	Id        string `gorm:"primaryKey"`
	MessageId string
	Idx       int
	Type      string
	Function  FunctionCall   `gorm:"embedded;embeddedPrefix:func_"`
	Extra     map[string]any `gorm:"serializer:json;type:json"`
}

type Message struct {
	Id               string `gorm:"primaryKey"`
	ThreadId         string `gorm:"index;not null"`
	Role             string
	Content          string
	ReasoningContent string

	ToolCallId string
	ToolName   string

	Name      string
	Extra     map[string]any `gorm:"serializer:json;type:json"`
	CreatedAt time.Time

	ToolCalls    []ToolCall    `gorm:"foreignKey:MessageId;references:Id;constraint:OnDelete:CASCADE"`
	ContentParts []ContentPart `gorm:"foreignKey:MessageId;references:Id;constraint:OnDelete:CASCADE"`
}

func (m *Message) BeforeCreate(_ *gorm.DB) error {
	if m.Id == "" {
		m.Id = uuid.NewString()
	}

	//if t.CreatedAt.IsZero() {
	//	t.CreatedAt = time.Now()
	//}

	return nil
}

type Thread struct {
	Id        string         `gorm:"primaryKey"`
	UserId    string         `gorm:"index;not null"`
	Metadata  map[string]any `gorm:"serializer:json;type:json"`
	Status    string
	CreatedAt time.Time
	UpdatedAt time.Time

	Messages []Message `gorm:"foreignKey:ThreadId;references:Id;constraint:OnDelete:CASCADE"`
}

func (t *Thread) BeforeCreate(_ *gorm.DB) error {
	if t.Id == "" {
		t.Id = uuid.NewString()
	}

	return nil
}

func (t *Thread) toProtocolThread() *protocol.Thread {
	thread := &protocol.Thread{
		Id:        t.Id,
		UserId:    t.UserId,
		Metadata:  t.Metadata,
		Status:    protocol.ThreadStatus(t.Status),
		Messages:  make([]protocol.Message, 0, len(t.Messages)),
		CreatedAt: t.CreatedAt,
		UpdatedAt: t.UpdatedAt,
	}

	for _, msg := range t.Messages {
		m := protocol.Message{
			Role:             protocol.Role(msg.Role),
			Content:          msg.Content,
			ReasoningContent: msg.ReasoningContent,
			ToolCalls:        make([]protocol.ToolCall, 0, len(msg.ToolCalls)),
			ToolCallId:       msg.ToolCallId,
			ToolName:         msg.ToolName,
			ContentParts:     make([]protocol.ContentPart, 0, len(msg.ContentParts)),
			Name:             msg.Name,
			Extra:            msg.Extra,
			CreatedAt:        msg.CreatedAt,
		}

		for _, toolCall := range msg.ToolCalls {
			t := protocol.ToolCall{
				Id:       toolCall.Id,
				Idx:      toolCall.Idx,
				Type:     toolCall.Type,
				Function: protocol.FunctionCall(toolCall.Function),
				Extra:    toolCall.Extra,
			}

			m.ToolCalls = append(m.ToolCalls, t)
		}

		for _, contentPart := range msg.ContentParts {
			c := protocol.ContentPart{
				Type:       protocol.ContentPartType(contentPart.Type),
				Name:       contentPart.Name,
				Text:       contentPart.Text,
				Url:        contentPart.Url,
				Base64Data: contentPart.Base64Data,
				FileId:     contentPart.FileId,
				MimeType:   contentPart.MimeType,
				Detail:     contentPart.Detail,
				Extra:      contentPart.Extra,
			}
			m.ContentParts = append(m.ContentParts, c)
		}

		thread.Messages = append(thread.Messages, m)
	}

	return thread
}

type Run struct {
	Id        string `gorm:"primaryKey"`
	ThreadId  string
	AgentId   string
	Status    string
	Input     map[string]any `gorm:"serializer:json;type:json"`
	Output    map[string]any `gorm:"serializer:json;type:json"`
	Metadata  map[string]any ` gorm:"serializer:json;type:json"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

func (r *Run) BeforeCreate(_ *gorm.DB) error {
	if r.Id == "" {
		r.Id = uuid.NewString()
	}

	return nil
}
