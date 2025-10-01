package usecase

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/skryfon/collex/internal/domain/entity"
	"github.com/skryfon/collex/internal/domain/repository"
	"github.com/skryfon/collex/internal/types"
)

var (
	ErrRoomNotFound       = errors.New("chat room not found")
	ErrNotRoomMember      = errors.New("user is not a member of this room")
	ErrMessageNotFound    = errors.New("message not found")
	ErrInvalidMessageType = errors.New("invalid message type")
)

type ChatUseCase interface {
	JoinChat(ctx context.Context, req *types.JoinChatRequest) (*types.JoinChatResponse, error)
	CreateRoom(ctx context.Context, userID uuid.UUID, req *types.CreateRoomRequest) (*types.CreateRoomResponse, error)
	SendMessage(ctx context.Context, userID uuid.UUID, req *types.SendMessageRequest) (*types.SendMessageResponse, error)
	GetMessages(ctx context.Context, userID uuid.UUID, req *types.GetMessagesRequest) ([]*types.MessageResponse, error)
	GetUserRooms(ctx context.Context, userID uuid.UUID) (*types.GetRoomsResponse, error)
	EditMessage(ctx context.Context, userID, messageID uuid.UUID, newMessage string) error
	DeleteMessage(ctx context.Context, userID, messageID uuid.UUID) error
}

type chatUseCaseImpl struct {
	chatRepo repository.ChatRepository
}

func NewChatUseCase(chatRepo repository.ChatRepository) ChatUseCase {
	return &chatUseCaseImpl{
		chatRepo: chatRepo,
	}
}

func (uc *chatUseCaseImpl) JoinChat(ctx context.Context, req *types.JoinChatRequest) (*types.JoinChatResponse, error) {
	userID := uuid.New()
	now := time.Now()
	token := uuid.New().String()

	return &types.JoinChatResponse{
		UserID:    userID,
		Name:      req.Name,
		Email:     req.Email,
		Token:     token,
		CreatedAt: now,
	}, nil
}

func (uc *chatUseCaseImpl) CreateRoom(ctx context.Context, userID uuid.UUID, req *types.CreateRoomRequest) (*types.CreateRoomResponse, error) {
	room := &entity.ChatRoom{
		Name:        req.Name,
		Description: req.Description,
		IsGroup:     req.IsGroup,
		CreatedBy:   userID,
		IsActive:    true,
	}

	if err := uc.chatRepo.CreateRoom(ctx, room); err != nil {
		return nil, err
	}

	// Add creator as member
	member := &entity.ChatRoomMember{
		RoomID:   room.ID,
		UserID:   userID,
		JoinedAt: time.Now(),
		IsActive: true,
	}
	if err := uc.chatRepo.AddRoomMember(ctx, member); err != nil {
		return nil, err
	}

	// Add other members if provided
	for _, memberIDStr := range req.MemberIDs {
		memberID, err := uuid.Parse(memberIDStr)
		if err != nil {
			continue
		}
		member := &entity.ChatRoomMember{
			RoomID:   room.ID,
			UserID:   memberID,
			JoinedAt: time.Now(),
			IsActive: true,
		}
		uc.chatRepo.AddRoomMember(ctx, member)
	}

	return &types.CreateRoomResponse{
		RoomID:      room.ID,
		Name:        room.Name,
		Description: room.Description,
		IsGroup:     room.IsGroup,
		CreatedAt:   room.CreatedAt,
	}, nil
}

func (uc *chatUseCaseImpl) SendMessage(ctx context.Context, userID uuid.UUID, req *types.SendMessageRequest) (*types.SendMessageResponse, error) {
	roomID, err := uuid.Parse(req.RoomID)
	if err != nil {
		return nil, errors.New("invalid room ID")
	}

	// Check if room exists
	room, err := uc.chatRepo.GetRoomByID(ctx, roomID)
	if err != nil {
		return nil, err
	}
	if room == nil {
		return nil, ErrRoomNotFound
	}

	// Skip membership check for public chat (when userID is Nil, check is already done in repo)

	messageType := req.MessageType
	if messageType == "" {
		messageType = "text"
	}

	message := &entity.ChatMessage{
		RoomID:      roomID,
		SenderID:    userID,
		Message:     req.Message,
		MessageType: messageType,
		IsRead:      false,
		IsEdited:    false,
	}

	if err := uc.chatRepo.CreateMessage(ctx, message); err != nil {
		return nil, err
	}

	return &types.SendMessageResponse{
		MessageID:   message.ID,
		RoomID:      message.RoomID,
		SenderID:    message.SenderID,
		Message:     message.Message,
		MessageType: message.MessageType,
		CreatedAt:   message.CreatedAt,
	}, nil
}

func (uc *chatUseCaseImpl) GetMessages(ctx context.Context, userID uuid.UUID, req *types.GetMessagesRequest) ([]*types.MessageResponse, error) {
	roomID, err := uuid.Parse(req.RoomID)
	if err != nil {
		return nil, errors.New("invalid room ID")
	}

	// Skip membership check for public chat

	limit := req.Limit
	if limit == 0 {
		limit = 50
	}

	messages, err := uc.chatRepo.GetRoomMessages(ctx, roomID, limit, req.Offset)
	if err != nil {
		return nil, err
	}

	response := make([]*types.MessageResponse, len(messages))
	for i, msg := range messages {
		response[i] = &types.MessageResponse{
			ID:          msg.ID,
			RoomID:      msg.RoomID,
			SenderID:    msg.SenderID,
			Message:     msg.Message,
			MessageType: msg.MessageType,
			IsRead:      msg.IsRead,
			IsEdited:    msg.IsEdited,
			CreatedAt:   msg.CreatedAt,
			EditedAt:    msg.EditedAt,
		}
	}

	return response, nil
}

func (uc *chatUseCaseImpl) GetUserRooms(ctx context.Context, userID uuid.UUID) (*types.GetRoomsResponse, error) {
	rooms, err := uc.chatRepo.GetUserRooms(ctx, userID)
	if err != nil {
		return nil, err
	}

	roomResponses := make([]types.RoomResponse, len(rooms))
	for i, room := range rooms {
		roomResponse := types.RoomResponse{
			ID:          room.ID,
			Name:        room.Name,
			Description: room.Description,
			IsGroup:     room.IsGroup,
			IsActive:    room.IsActive,
			CreatedAt:   room.CreatedAt,
		}

		lastMsg, err := uc.chatRepo.GetLastMessage(ctx, room.ID)
		if err == nil && lastMsg != nil {
			roomResponse.LastMessage = &types.MessageResponse{
				ID:          lastMsg.ID,
				RoomID:      lastMsg.RoomID,
				SenderID:    lastMsg.SenderID,
				Message:     lastMsg.Message,
				MessageType: lastMsg.MessageType,
				IsRead:      lastMsg.IsRead,
				IsEdited:    lastMsg.IsEdited,
				CreatedAt:   lastMsg.CreatedAt,
			}
		}

		roomResponses[i] = roomResponse
	}

	return &types.GetRoomsResponse{
		Rooms: roomResponses,
		Total: int64(len(roomResponses)),
	}, nil
}

func (uc *chatUseCaseImpl) EditMessage(ctx context.Context, userID, messageID uuid.UUID, newMessage string) error {
	message, err := uc.chatRepo.GetMessageByID(ctx, messageID)
	if err != nil {
		return err
	}
	if message == nil {
		return ErrMessageNotFound
	}

	// Check if user is the sender (for public chat, client provides userID)
	if message.SenderID != userID {
		return errors.New("only sender can edit message")
	}

	message.Edit(newMessage)
	return uc.chatRepo.UpdateMessage(ctx, message)
}

func (uc *chatUseCaseImpl) DeleteMessage(ctx context.Context, userID, messageID uuid.UUID) error {
	message, err := uc.chatRepo.GetMessageByID(ctx, messageID)
	if err != nil {
		return err
	}
	if message == nil {
		return ErrMessageNotFound
	}

	// Check if user is the sender
	if message.SenderID != userID {
		return errors.New("only sender can delete message")
	}

	return uc.chatRepo.DeleteMessage(ctx, messageID)
}
