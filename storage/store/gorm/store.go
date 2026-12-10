package store

import (
	"context"
	"fmt"

	"protocol"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type GormStore struct {
	db *gorm.DB
}

func NewGormStore(db *gorm.DB) *GormStore {
	return &GormStore{db: db}
}

func (s *GormStore) DB() *gorm.DB {
	return s.db
}

func (s *GormStore) CreateThread(ctx context.Context, thread *protocol.Thread) error {
	bzThread := Thread{
		Id:     thread.Id,
		UserId: thread.UserId,
		Status: string(thread.Status),
		//Messages:  make([]Message, 0, len(thread.Messages)),
		Metadata:  thread.Metadata,
		CreatedAt: thread.CreatedAt,
		UpdatedAt: thread.UpdatedAt,
	}
	//
	//for _, msg := range thread.Messages {
	//
	//	msgId := uuid.NewString()
	//
	//	m := Message{
	//		Id:               msgId,
	//		ThreadId:         thread.Id,
	//		Role:             string(msg.Role),
	//		Content:          msg.Content,
	//		ReasoningContent: msg.ReasoningContent,
	//		ToolCallId:       msg.ToolCallId,
	//		ToolName:         msg.ToolName,
	//		Name:             msg.Name,
	//		Extra:            msg.Extra,
	//		CreatedAt:        msg.CreatedAt,
	//	}
	//
	//	for _, call := range msg.ToolCalls {
	//		t := ToolCall{
	//			Id:        uuid.NewString(),
	//			MessageId: msgId,
	//			Idx:     call.Idx,
	//			Type:      call.Type,
	//			Function: FunctionCall{
	//				Name:      call.Function.Name,
	//				Arguments: call.Function.Arguments,
	//			},
	//		}
	//		m.ToolCalls = append(m.ToolCalls, t)
	//	}
	//
	//	for idx, part := range msg.ContentParts {
	//		c := ContentPart{
	//			MessageId:  msgId,
	//			Position:   idx,
	//			Type:       string(part.Type),
	//			Name:       part.Name,
	//			Text:       part.Text,
	//			Base64Data: part.Base64Data,
	//			FileId:     part.FileId,
	//			MimeType:   part.MimeType,
	//			Detail:     part.Detail,
	//			Extra:      part.Extra,
	//		}
	//		m.ContentParts = append(m.ContentParts, c)
	//	}
	//
	//	bzThread.Messages = append(bzThread.Messages, m)
	//}

	return s.db.WithContext(ctx).Create(&bzThread).Error
}

func (s *GormStore) GetThread(ctx context.Context, id string) (*protocol.Thread, error) {
	bzThread := Thread{Id: id}

	err := s.db.WithContext(ctx).
		Preload("Messages", func(db *gorm.DB) *gorm.DB { return db.Order("created_at ASC") }).
		Preload("Messages.ToolCalls").
		Preload("Messages.ContentParts", func(db *gorm.DB) *gorm.DB { return db.Order("idx ASC") }).
		First(&bzThread).Error

	if err != nil {
		return nil, err
	}

	return bzThread.toProtocolThread(), nil
}

func (s *GormStore) DeleteThread(ctx context.Context, id string) error {
	return s.db.WithContext(ctx).Delete(&Thread{Id: id}).Error
}

func (s *GormStore) SetThreadStatus(ctx context.Context, id string, status protocol.ThreadStatus) error {
	result := s.db.WithContext(ctx).Where(&Thread{Id: id}).Update("status", string(status))

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		var count int64
		err := s.db.WithContext(ctx).Where(&Thread{Id: id}).Count(&count).Error

		if err != nil {
			return err
		}

		if count == 0 {
			return gorm.ErrRecordNotFound
		}
	}

	return nil
}

func (s *GormStore) SearchThreads(ctx context.Context, userId string, limit, offset int) ([]*protocol.Thread, error) {
	if userId == "" {
		return nil, fmt.Errorf("userId is empty")
	}

	var bzThreads []*Thread

	err := s.db.WithContext(ctx).
		Model(&Thread{}).
		Where("user_id = ?", userId).
		Order("created_at ASC").
		Limit(limit).
		Offset(offset).
		Find(&bzThreads).Error

	if err != nil {
		return nil, err
	}

	threads := make([]*protocol.Thread, 0, len(bzThreads))
	for _, bzThread := range bzThreads {
		threads = append(threads, bzThread.toProtocolThread())
	}

	return threads, nil
}

func (s *GormStore) AppendMessage(ctx context.Context, threadId string, msg *protocol.Message) error {
	var count int64
	bzThread := Thread{Id: threadId}

	err := s.db.WithContext(ctx).Transaction(
		func(tx *gorm.DB) error {
			if err := tx.Model(&Thread{}).Where(bzThread).Count(&count).Error; err != nil {
				return err
			}

			if count == 0 {
				return gorm.ErrRecordNotFound
			}

			bzMessageId := uuid.NewString()
			if msg.Id != "" {
				bzMessageId = msg.Id
			}

			m := Message{
				Id:               bzMessageId,
				ThreadId:         threadId,
				Role:             string(msg.Role),
				Content:          msg.Content,
				ReasoningContent: msg.ReasoningContent,
				ToolCallId:       msg.ToolCallId,
				ToolName:         msg.ToolName,
				Name:             msg.Name,
				Extra:            msg.Extra,
				CreatedAt:        msg.CreatedAt,
				ToolCalls:        make([]ToolCall, 0, len(msg.ToolCalls)),
				ContentParts:     make([]ContentPart, 0, len(msg.ContentParts)),
			}

			for _, toolCall := range msg.ToolCalls {
				t := ToolCall{
					Id:        uuid.NewString(),
					Idx:       toolCall.Idx,
					MessageId: bzMessageId,
					Type:      toolCall.Type,
					Function:  FunctionCall(toolCall.Function),
				}

				m.ToolCalls = append(m.ToolCalls, t)
			}

			for idx, contentPart := range msg.ContentParts {
				c := ContentPart{
					Id:         uuid.NewString(),
					MessageId:  bzMessageId,
					Idx:        idx,
					Type:       string(contentPart.Type),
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

			return tx.Create(&m).Error
		},
	)

	return err
}

func (s *GormStore) SaveCheckpoint(ctx context.Context, cp *protocol.Checkpoint) error {
	//TODO implement me
	panic("implement me")
}

func (s *GormStore) GetLatestCheckpoint(ctx context.Context, threadId string) (*protocol.Checkpoint, error) {
	//TODO implement me
	panic("implement me")
}

func (s *GormStore) ListCheckpoints(ctx context.Context, threadId string, limit int, before string) ([]*protocol.Checkpoint, error) {
	//TODO implement me
	panic("implement me")
}

func (s *GormStore) CreateRun(ctx context.Context, run *protocol.Run) error {
	bzRun := Run{
		Id:        run.Id,
		ThreadId:  run.ThreadId,
		AgentId:   run.AgentId,
		Status:    string(run.Status),
		Input:     run.Input,
		Output:    run.Output,
		Metadata:  run.Metadata,
		CreatedAt: run.CreatedAt,
		UpdatedAt: run.UpdatedAt,
	}

	return s.db.WithContext(ctx).Create(&bzRun).Error
}

func (s *GormStore) GetRun(ctx context.Context, id string) (*protocol.Run, error) {
	bzRun := Run{Id: id}

	if err := s.db.WithContext(ctx).Where(bzRun).Take(&bzRun).Error; err != nil {
		return nil, err
	}

	run := &protocol.Run{
		Id:        id,
		ThreadId:  bzRun.ThreadId,
		AgentId:   bzRun.AgentId,
		Status:    protocol.RunStatus(bzRun.Status),
		Input:     bzRun.Input,
		Output:    bzRun.Output,
		Metadata:  bzRun.Metadata,
		CreatedAt: bzRun.CreatedAt,
		UpdatedAt: bzRun.UpdatedAt,
	}

	return run, nil
}

func (s *GormStore) UpdateRun(ctx context.Context, run *protocol.Run) error {
	bzRun := Run{
		Status:   string(run.Status),
		Output:   run.Output,
		Metadata: run.Metadata,
	}

	result := s.db.WithContext(ctx).Where(Run{Id: run.Id}).Updates(&bzRun)

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}

func (s *GormStore) ListRunsByThreadId(ctx context.Context, threadId string, limit, offset int) ([]*protocol.Run, error) {
	var bzRuns []*Run

	if limit <= 0 {
		limit = 20
	}
	limit = min(20, limit)
	offset = max(0, offset)

	query := s.db.WithContext(ctx).
		Where(Run{ThreadId: threadId}).
		Order("created_at DESC").
		Offset(offset).
		Limit(limit)

	if err := query.Find(&bzRuns).Error; err != nil {
		return nil, err
	}

	runs := make([]*protocol.Run, 0, len(bzRuns))

	for _, bzRun := range bzRuns {
		run := &protocol.Run{
			Id:        bzRun.Id,
			ThreadId:  bzRun.ThreadId,
			AgentId:   bzRun.AgentId,
			Status:    protocol.RunStatus(bzRun.Status),
			Input:     bzRun.Input,
			Output:    bzRun.Output,
			Metadata:  bzRun.Metadata,
			CreatedAt: bzRun.CreatedAt,
			UpdatedAt: bzRun.UpdatedAt,
		}
		runs = append(runs, run)
	}

	return runs, nil
}
