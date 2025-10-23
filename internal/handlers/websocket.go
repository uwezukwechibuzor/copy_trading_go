package handlers

import (
	"encoding/json"
	"fmt"

	"copy-trading-bot/internal/websocket"
	"copy-trading-bot/pkg/logger"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

type WebSocketHandler struct {
	hub    *websocket.Hub
	logger *logger.Logger
}

type WebSocketMessage struct {
	Type   string      `json:"type"`
	Data   interface{} `json:"data"`
	UserID uint        `json:"user_id,omitempty"`
}

func NewWebSocketHandler(hub *websocket.Hub, logger *logger.Logger) *WebSocketHandler {
	return &WebSocketHandler{
		hub:    hub,
		logger: logger,
	}
}

func (wsh *WebSocketHandler) HandleWebSocket(c *gin.Context) {
	// Upgrade HTTP connection to WebSocket
	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		wsh.logger.Error("Failed to upgrade connection to WebSocket", err)
		return
	}

	// Get user ID from query parameter or JWT token
	userIDStr := c.Query("user_id")
	if userIDStr == "" {
		// Try to get from JWT token in the future
		conn.Close()
		return
	}

	// Convert user ID to uint
	var userID uint
	if _, err := fmt.Sscanf(userIDStr, "%d", &userID); err != nil {
		conn.Close()
		return
	}

	// Register client
	client := wsh.hub.RegisterClient(conn, userID)

	wsh.logger.Info("WebSocket client connected", map[string]interface{}{
		"user_id":      userID,
		"client_count": len(wsh.hub.clients),
	})

	// Send welcome message
	welcomeMsg := WebSocketMessage{
		Type: "welcome",
		Data: map[string]interface{}{
			"message": "Connected to copy trading bot",
			"user_id": userID,
		},
	}

	if data, err := json.Marshal(welcomeMsg); err == nil {
		client.send <- data
	}
}

func (wsh *WebSocketHandler) BroadcastPositionUpdate(userID uint, position interface{}) {
	msg := WebSocketMessage{
		Type:   "position_update",
		Data:   position,
		UserID: userID,
	}

	if data, err := json.Marshal(msg); err == nil {
		wsh.hub.BroadcastToUser(userID, data)
	}
}

func (wsh *WebSocketHandler) BroadcastTradeUpdate(userID uint, trade interface{}) {
	msg := WebSocketMessage{
		Type:   "trade_update",
		Data:   trade,
		UserID: userID,
	}

	if data, err := json.Marshal(msg); err == nil {
		wsh.hub.BroadcastToUser(userID, data)
	}
}

func (wsh *WebSocketHandler) BroadcastTradingStatusUpdate(userID uint, status interface{}) {
	msg := WebSocketMessage{
		Type:   "trading_status_update",
		Data:   status,
		UserID: userID,
	}

	if data, err := json.Marshal(msg); err == nil {
		wsh.hub.BroadcastToUser(userID, data)
	}
}

func (wsh *WebSocketHandler) BroadcastError(userID uint, errorMsg string) {
	msg := WebSocketMessage{
		Type: "error",
		Data: map[string]interface{}{
			"message": errorMsg,
		},
		UserID: userID,
	}

	if data, err := json.Marshal(msg); err == nil {
		wsh.hub.BroadcastToUser(userID, data)
	}
}
