package protocol

import "time"

type ContentPartType string

const (
	ContentPartText     ContentPartType = "text"
	ContentPartImageURL ContentPartType = "imageUrl"
	ContentPartAudioURL ContentPartType = "audioUrl"
	ContentPartVideoURL ContentPartType = "videoUrl"
	ContentPartFileURL  ContentPartType = "fileUrl"
)

type ContentPart struct {
	Id         string          `json:"id"`
	Idx        int             `json:"idx"`
	Type       ContentPartType `json:"type"`
	Name       string          `json:"name"`
	Text       string          `json:"text"`
	Url        string          `json:"url"`
	Base64Data string          `json:"base64Data"`
	FileId     string          `json:"fileId"`
	MimeType   string          `json:"mimeType"`
	Detail     string          `json:"detail"`
	Extra      map[string]any  `json:"extra"`
}

type Message struct {
	Id               string         `json:"id"`
	Role             Role           `json:"role"`
	Content          string         `json:"content"`
	ReasoningContent string         `json:"reasonContent"`
	ToolCalls        []ToolCall     `json:"toolCalls"`
	ToolCallId       string         `json:"toolCallId"`
	ToolName         string         `json:"toolName"`
	ContentParts     []ContentPart  `json:"contentParts"`
	Name             string         `json:"name"`
	Extra            map[string]any `json:"extra"`
	CreatedAt        time.Time      `json:"createdAt"`
}
