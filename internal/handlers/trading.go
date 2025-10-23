package handlers

import (
	"net/http"
	"strconv"

	"copy-trading-bot/internal/services"
	"copy-trading-bot/pkg/logger"

	"github.com/gin-gonic/gin"
)

type TradingHandler struct {
	tradingService  *services.TradingService
	positionService *services.PositionService
	logger          *logger.Logger
}

type StartTradingRequest struct {
	// Add any specific parameters for starting trading
}

type CreatePositionRequest struct {
	TokenAddress string  `json:"token_address" binding:"required"`
	TokenSymbol  string  `json:"token_symbol" binding:"required"`
	Amount       float64 `json:"amount" binding:"required,gt=0"`
}

type ExecuteTradeRequest struct {
	TokenAddress string  `json:"token_address" binding:"required"`
	TokenSymbol  string  `json:"token_symbol" binding:"required"`
	Type         string  `json:"type" binding:"required,oneof=buy sell"`
	Amount       float64 `json:"amount" binding:"required,gt=0"`
}

func NewTradingHandler(tradingService *services.TradingService, positionService *services.PositionService, logger *logger.Logger) *TradingHandler {
	return &TradingHandler{
		tradingService:  tradingService,
		positionService: positionService,
		logger:          logger,
	}
}

func (th *TradingHandler) StartTrading(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	var req StartTradingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := th.tradingService.StartTrading(userID.(uint)); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Trading started successfully"})
}

func (th *TradingHandler) StopTrading(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	if err := th.tradingService.StopTrading(userID.(uint)); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Trading stopped successfully"})
}

func (th *TradingHandler) GetTradingStatus(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	isActive, err := th.tradingService.IsTradingActive(userID.(uint))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get trading status"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"trading_active": isActive,
	})
}

func (th *TradingHandler) CreatePosition(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	var req CreatePositionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	position, err := th.tradingService.CreatePosition(userID.(uint), req.TokenAddress, req.TokenSymbol, req.Amount)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message":  "Position created successfully",
		"position": position,
	})
}

func (th *TradingHandler) GetPositions(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	positions, err := th.positionService.GetUserPositions(userID.(uint))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get positions"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"positions": positions,
	})
}

func (th *TradingHandler) ClosePosition(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	positionIDStr := c.Param("id")
	positionID, err := strconv.ParseUint(positionIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid position ID"})
		return
	}

	if err := th.positionService.ClosePosition(uint(positionID), userID.(uint)); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Position closed successfully"})
}

func (th *TradingHandler) ExecuteTrade(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	var req ExecuteTradeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	order, err := th.tradingService.ExecuteTrade(userID.(uint), req.TokenAddress, req.TokenSymbol, req.Type, req.Amount)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Trade executed successfully",
		"order":   order,
	})
}

func (th *TradingHandler) GetPositionStats(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	stats, err := th.positionService.GetPositionStats(userID.(uint))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get position stats"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"stats": stats,
	})
}
