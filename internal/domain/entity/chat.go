package entity

import (
	"time"

	"github.com/google/uuid"
)

// ChatUser represents a temporary chat user (not stored in DB)
type ChatUser struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"createdAt"`
}

// ChatRoom represents a chat room
type ChatRoom struct {
	BaseModel
	Name        string    `gorm:"type:varchar(200);not null" json:"name"`
	Description *string   `gorm:"type:text" json:"description,omitempty"`
	IsGroup     bool      `gorm:"default:false" json:"isGroup"`
	CreatedBy   uuid.UUID `gorm:"type:uuid;not null" json:"createdBy"`
	IsActive    bool      `gorm:"default:true;index" json:"isActive"`
}

// ChatMessage represents a chat message
type ChatMessage struct {
	BaseModel
	RoomID      uuid.UUID  `gorm:"type:uuid;not null;index" json:"roomId"`
	Room        ChatRoom   `gorm:"foreignKey:RoomID" json:"room,omitempty"`
	SenderID    uuid.UUID  `gorm:"type:uuid;not null;index" json:"senderId"`
	Message     string     `gorm:"type:text;not null" json:"message"`
	MessageType string     `gorm:"type:varchar(50);default:'text'" json:"messageType"` // text, image, file
	IsRead      bool       `gorm:"default:false" json:"isRead"`
	IsEdited    bool       `gorm:"default:false" json:"isEdited"`
	EditedAt    *time.Time `json:"editedAt,omitempty"`
}

// ChatRoomMember represents room membership
type ChatRoomMember struct {
	BaseModel
	RoomID   uuid.UUID  `gorm:"type:uuid;not null;index" json:"roomId"`
	Room     ChatRoom   `gorm:"foreignKey:RoomID" json:"room,omitempty"`
	UserID   uuid.UUID  `gorm:"type:uuid;not null;index" json:"userId"`
	JoinedAt time.Time  `gorm:"not null" json:"joinedAt"`
	LeftAt   *time.Time `json:"leftAt,omitempty"`
	IsActive bool       `gorm:"default:true" json:"isActive"`
}

// Methods
func (cr *ChatRoom) IsDirectMessage() bool {
	return !cr.IsGroup
}

func (cm *ChatMessage) MarkAsRead() {
	cm.IsRead = true
}

func (cm *ChatMessage) Edit(newMessage string) {
	cm.Message = newMessage
	cm.IsEdited = true
	now := time.Now()
	cm.EditedAt = &now
}
