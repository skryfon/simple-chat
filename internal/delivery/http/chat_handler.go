package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/skryfon/collex/internal/types"
	"github.com/skryfon/collex/internal/usecase"
)

type ChatHandler struct {
	chatUseCase usecase.ChatUseCase
}

func NewChatHandlerClean(chatUseCase usecase.ChatUseCase) *ChatHandler {
	return &ChatHandler{
		chatUseCase: chatUseCase,
	}
}

// JoinChat handles user joining chat
func (h *ChatHandler) JoinChat(c *gin.Context) {
	var req types.JoinChatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	response, err := h.chatUseCase.JoinChat(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, response)
}

// CreateRoom handles creating a chat room
func (h *ChatHandler) CreateRoom(c *gin.Context) {
	var body struct {
		types.CreateRoomRequest
		CreatorID string `json:"creatorId" binding:"required"`
	}

	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	creatorID, err := uuid.Parse(body.CreatorID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid creator ID"})
		return
	}

	response, err := h.chatUseCase.CreateRoom(c.Request.Context(), creatorID, &body.CreateRoomRequest)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, response)
}

// SendMessage handles sending a message
func (h *ChatHandler) SendMessage(c *gin.Context) {
	var req types.SendMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Validate senderId is provided
	if req.SenderID == uuid.Nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "senderId is required"})
		return
	}

	response, err := h.chatUseCase.SendMessage(c.Request.Context(), req.SenderID, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, response)
}

// GetMessages handles fetching messages from a room
func (h *ChatHandler) GetMessages(c *gin.Context) {
	var req types.GetMessagesRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get userId from query parameter for public chat
	userIDStr := c.Query("userId")
	var userID uuid.UUID
	if userIDStr != "" {
		var err error
		userID, err = uuid.Parse(userIDStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user ID"})
			return
		}
	}

	messages, err := h.chatUseCase.GetMessages(c.Request.Context(), userID, &req)
	if err != nil {
		// Add logging here to see the actual error
		println("GetMessages error:", err.Error()) // or use proper logger
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"messages": messages,
		"total":    len(messages),
	})
}

// GetUserRooms handles fetching all rooms
func (h *ChatHandler) GetUserRooms(c *gin.Context) {
	// Return all rooms for public chat
	response, err := h.chatUseCase.GetUserRooms(c.Request.Context(), uuid.Nil)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, response)
}

// EditMessage handles editing a message
func (h *ChatHandler) EditMessage(c *gin.Context) {
	messageIDStr := c.Param("id")
	messageID, err := uuid.Parse(messageIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid message ID"})
		return
	}

	var req struct {
		Message  string `json:"message" binding:"required"`
		SenderID string `json:"senderId" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	senderID, err := uuid.Parse(req.SenderID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid sender ID"})
		return
	}

	if err := h.chatUseCase.EditMessage(c.Request.Context(), senderID, messageID, req.Message); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "message updated successfully"})
}

// DeleteMessage handles deleting a message
func (h *ChatHandler) DeleteMessage(c *gin.Context) {
	messageIDStr := c.Param("id")
	messageID, err := uuid.Parse(messageIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid message ID"})
		return
	}

	// Get senderId from query param or body
	senderIDStr := c.Query("senderId")
	if senderIDStr == "" {
		var req struct {
			SenderID string `json:"senderId"`
		}
		if err := c.ShouldBindJSON(&req); err == nil {
			senderIDStr = req.SenderID
		}
	}

	if senderIDStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "senderId is required"})
		return
	}

	senderID, err := uuid.Parse(senderIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid sender ID"})
		return
	}

	if err := h.chatUseCase.DeleteMessage(c.Request.Context(), senderID, messageID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "message deleted successfully"})
}
