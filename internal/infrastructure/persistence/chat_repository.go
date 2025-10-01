package persistence

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/skryfon/collex/internal/domain/entity"
	"github.com/skryfon/collex/internal/domain/repository"
	"gorm.io/gorm"
)

type ChatRepository struct {
	db *gorm.DB
}

func NewChatRepository(db *gorm.DB) repository.ChatRepository {
	return &ChatRepository{db: db}
}

// Room operations
func (r *ChatRepository) CreateRoom(ctx context.Context, room *entity.ChatRoom) error {
	return r.db.WithContext(ctx).Create(room).Error
}

func (r *ChatRepository) GetRoomByID(ctx context.Context, id uuid.UUID) (*entity.ChatRoom, error) {
	var room entity.ChatRoom
	if err := r.db.WithContext(ctx).First(&room, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &room, nil
}

func (r *ChatRepository) GetUserRooms(ctx context.Context, userID uuid.UUID) ([]*entity.ChatRoom, error) {
	var rooms []*entity.ChatRoom

	// If no user ID provided, return all rooms (for public/open chat)
	if userID == uuid.Nil {
		err := r.db.WithContext(ctx).
			Where("is_active = ?", true).
			Find(&rooms).Error
		return rooms, err
	}

	// Otherwise, return rooms where user is a member
	err := r.db.WithContext(ctx).
		Joins("JOIN chat_room_members ON chat_rooms.id = chat_room_members.room_id").
		Where("chat_room_members.user_id = ? AND chat_room_members.is_active = ?", userID, true).
		Find(&rooms).Error
	return rooms, err
}
func (r *ChatRepository) UpdateRoom(ctx context.Context, room *entity.ChatRoom) error {
	return r.db.WithContext(ctx).Save(room).Error
}

// Message operations
func (r *ChatRepository) CreateMessage(ctx context.Context, message *entity.ChatMessage) error {
	return r.db.WithContext(ctx).Create(message).Error
}

func (r *ChatRepository) GetMessageByID(ctx context.Context, id uuid.UUID) (*entity.ChatMessage, error) {
	var message entity.ChatMessage
	if err := r.db.WithContext(ctx).First(&message, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &message, nil
}

func (r *ChatRepository) GetRoomMessages(ctx context.Context, roomID uuid.UUID, limit, offset int) ([]*entity.ChatMessage, error) {
	var messages []*entity.ChatMessage
	query := r.db.WithContext(ctx).
		Where("room_id = ?", roomID).
		Order("created_at DESC")

	if limit > 0 {
		query = query.Limit(limit)
	}
	if offset > 0 {
		query = query.Offset(offset)
	}

	err := query.Find(&messages).Error
	return messages, err
}

func (r *ChatRepository) UpdateMessage(ctx context.Context, message *entity.ChatMessage) error {
	return r.db.WithContext(ctx).Save(message).Error
}

func (r *ChatRepository) DeleteMessage(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&entity.ChatMessage{}, "id = ?", id).Error
}

// Room member operations
func (r *ChatRepository) AddRoomMember(ctx context.Context, member *entity.ChatRoomMember) error {
	return r.db.WithContext(ctx).Create(member).Error
}

func (r *ChatRepository) RemoveRoomMember(ctx context.Context, roomID, userID uuid.UUID) error {
	return r.db.WithContext(ctx).
		Model(&entity.ChatRoomMember{}).
		Where("room_id = ? AND user_id = ?", roomID, userID).
		Updates(map[string]interface{}{
			"is_active": false,
		}).Error
}

func (r *ChatRepository) GetRoomMembers(ctx context.Context, roomID uuid.UUID) ([]*entity.ChatRoomMember, error) {
	var members []*entity.ChatRoomMember
	err := r.db.WithContext(ctx).
		Where("room_id = ? AND is_active = ?", roomID, true).
		Find(&members).Error
	return members, err
}

func (r *ChatRepository) IsRoomMember(ctx context.Context, roomID, userID uuid.UUID) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&entity.ChatRoomMember{}).
		Where("room_id = ? AND user_id = ? AND is_active = ?", roomID, userID, true).
		Count(&count).Error
	return count > 0, err
}

func (r *ChatRepository) GetLastMessage(ctx context.Context, roomID uuid.UUID) (*entity.ChatMessage, error) {
	var message entity.ChatMessage
	err := r.db.WithContext(ctx).
		Where("room_id = ?", roomID).
		Order("created_at DESC").
		First(&message).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &message, err
}
