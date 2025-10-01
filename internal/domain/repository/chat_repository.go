package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/skryfon/collex/internal/domain/entity"
)

// ChatRepository defines chat-related database operations
type ChatRepository interface {
	// Room operations
	CreateRoom(ctx context.Context, room *entity.ChatRoom) error
	GetRoomByID(ctx context.Context, id uuid.UUID) (*entity.ChatRoom, error)
	GetUserRooms(ctx context.Context, userID uuid.UUID) ([]*entity.ChatRoom, error)
	UpdateRoom(ctx context.Context, room *entity.ChatRoom) error

	// Message operations
	CreateMessage(ctx context.Context, message *entity.ChatMessage) error
	GetMessageByID(ctx context.Context, id uuid.UUID) (*entity.ChatMessage, error)
	GetRoomMessages(ctx context.Context, roomID uuid.UUID, limit, offset int) ([]*entity.ChatMessage, error)
	UpdateMessage(ctx context.Context, message *entity.ChatMessage) error
	DeleteMessage(ctx context.Context, id uuid.UUID) error

	// Room member operations
	AddRoomMember(ctx context.Context, member *entity.ChatRoomMember) error
	RemoveRoomMember(ctx context.Context, roomID, userID uuid.UUID) error
	GetRoomMembers(ctx context.Context, roomID uuid.UUID) ([]*entity.ChatRoomMember, error)
	IsRoomMember(ctx context.Context, roomID, userID uuid.UUID) (bool, error)
	GetLastMessage(ctx context.Context, roomID uuid.UUID) (*entity.ChatMessage, error)
}
