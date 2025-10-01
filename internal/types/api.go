package types

import (
	"time"

	"github.com/google/uuid"
)

// JoinChatRequest represents request to join chat
type JoinChatRequest struct {
	Name  string `json:"name" binding:"required"`
	Email string `json:"email" binding:"required,email"`
}

// JoinChatResponse represents response after joining
type JoinChatResponse struct {
	UserID    uuid.UUID `json:"userId"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Token     string    `json:"token"`
	CreatedAt time.Time `json:"createdAt"`
}

// CreateRoomRequest represents request to create a chat room
type CreateRoomRequest struct {
	Name        string   `json:"name" binding:"required"`
	Description *string  `json:"description"`
	IsGroup     bool     `json:"isGroup"`
	MemberIDs   []string `json:"memberIds"` // UUIDs of users to add
}

// CreateRoomResponse represents room creation response
type CreateRoomResponse struct {
	RoomID      uuid.UUID `json:"roomId"`
	Name        string    `json:"name"`
	Description *string   `json:"description"`
	IsGroup     bool      `json:"isGroup"`
	CreatedAt   time.Time `json:"createdAt"`
}

// SendMessageRequest represents request to send a message
type SendMessageRequest struct {
	SenderID    uuid.UUID `json:"senderId"`
	RoomID      string    `json:"roomId" binding:"required"`
	Message     string    `json:"message" binding:"required"`
	MessageType string    `json:"messageType"` // text, image, file
}

// SendMessageResponse represents message send response
type SendMessageResponse struct {
	MessageID   uuid.UUID `json:"messageId"`
	RoomID      uuid.UUID `json:"roomId"`
	SenderID    uuid.UUID `json:"senderId"`
	Message     string    `json:"message"`
	MessageType string    `json:"messageType"`
	CreatedAt   time.Time `json:"createdAt"`
}

// GetMessagesRequest represents request to get messages
type GetMessagesRequest struct {
	RoomID string `form:"roomId" binding:"required"`
	Limit  int    `form:"limit"`
	Offset int    `form:"offset"`
}

// MessageResponse represents a message in response
type MessageResponse struct {
	ID          uuid.UUID  `json:"id"`
	RoomID      uuid.UUID  `json:"roomId"`
	SenderID    uuid.UUID  `json:"senderId"`
	Message     string     `json:"message"`
	MessageType string     `json:"messageType"`
	IsRead      bool       `json:"isRead"`
	IsEdited    bool       `json:"isEdited"`
	CreatedAt   time.Time  `json:"createdAt"`
	EditedAt    *time.Time `json:"editedAt,omitempty"`
}

// GetRoomsResponse represents list of rooms
type GetRoomsResponse struct {
	Rooms []RoomResponse `json:"rooms"`
	Total int64          `json:"total"`
}

// RoomResponse represents a room in response
type RoomResponse struct {
	ID          uuid.UUID        `json:"id"`
	Name        string           `json:"name"`
	Description *string          `json:"description,omitempty"`
	IsGroup     bool             `json:"isGroup"`
	IsActive    bool             `json:"isActive"`
	CreatedAt   time.Time        `json:"createdAt"`
	LastMessage *MessageResponse `json:"lastMessage,omitempty"`
}
