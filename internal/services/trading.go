package services

import (
	"context"
	"fmt"
	"time"

	"copy-trading-bot/internal/config"
	"copy-trading-bot/internal/models"
	"copy-trading-bot/pkg/logger"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type TradingService struct {
	blockchain *BlockchainService
	db         *gorm.DB
	redis      *redis.Client
	config     config.TradingConfig
	logger     *logger.Logger
}

func NewTradingService(blockchain *BlockchainService, db *gorm.DB, redis *redis.Client, cfg config.TradingConfig, logger *logger.Logger) *TradingService {
	return &TradingService{
		blockchain: blockchain,
		db:         db,
		redis:      redis,
		config:     cfg,
		logger:     logger,
	}
}

func (ts *TradingService) StartTrading(userID uint) error {
	// Check if user already has an active trading session
	var session models.TradingSession
	err := ts.db.Where("user_id = ? AND is_active = ?", userID, true).First(&session).Error
	if err == nil {
		return fmt.Errorf("trading session already active")
	}

	// Create new trading session
	now := time.Now()
	session = models.TradingSession{
		UserID:    userID,
		IsActive:  true,
		StartedAt: &now,
	}

	if err := ts.db.Create(&session).Error; err != nil {
		return err
	}

	// Store session in Redis for quick access
	ts.redis.Set(context.Background(), fmt.Sprintf("trading_session:%d", userID), "active", 0)

	ts.logger.Info(fmt.Sprintf("Trading started for user %d", userID))
	return nil
}

func (ts *TradingService) StopTrading(userID uint) error {
	// Find active trading session
	var session models.TradingSession
	err := ts.db.Where("user_id = ? AND is_active = ?", userID, true).First(&session).Error
	if err != nil {
		return fmt.Errorf("no active trading session found")
	}

	// Update session
	now := time.Now()
	session.IsActive = false
	session.StoppedAt = &now

	if err := ts.db.Save(&session).Error; err != nil {
		return err
	}

	// Remove from Redis
	ts.redis.Del(context.Background(), fmt.Sprintf("trading_session:%d", userID))

	ts.logger.Info(fmt.Sprintf("Trading stopped for user %d", userID))
	return nil
}

func (ts *TradingService) IsTradingActive(userID uint) (bool, error) {
	// Check Redis first
	val, err := ts.redis.Get(context.Background(), fmt.Sprintf("trading_session:%d", userID)).Result()
	if err == nil && val == "active" {
		return true, nil
	}

	// Fallback to database
	var session models.TradingSession
	err = ts.db.Where("user_id = ? AND is_active = ?", userID, true).First(&session).Error
	if err != nil {
		return false, nil
	}

	return true, nil
}

func (ts *TradingService) CreatePosition(userID uint, tokenAddress, tokenSymbol string, amount float64) (*models.Position, error) {
	// Validate amount
	if amount < ts.config.MinPositionSize || amount > ts.config.MaxPositionSize {
		return nil, fmt.Errorf("amount must be between %.2f and %.2f", ts.config.MinPositionSize, ts.config.MaxPositionSize)
	}

	// Get current token price (simplified - in production, use price oracle)
	currentPrice, err := ts.getTokenPrice(tokenAddress)
	if err != nil {
		return nil, err
	}

	// Create position
	position := models.Position{
		UserID:       userID,
		TokenAddress: tokenAddress,
		TokenSymbol:  tokenSymbol,
		Amount:       amount,
		EntryPrice:   currentPrice,
		CurrentPrice: currentPrice,
		Status:       "open",
	}

	if err := ts.db.Create(&position).Error; err != nil {
		return nil, err
	}

	ts.logger.Info(fmt.Sprintf("Position created for user %d: %s %.2f", userID, tokenSymbol, amount))
	return &position, nil
}

func (ts *TradingService) ClosePosition(positionID uint, userID uint) error {
	var position models.Position
	err := ts.db.Where("id = ? AND user_id = ? AND status = ?", positionID, userID, "open").First(&position).Error
	if err != nil {
		return fmt.Errorf("position not found or already closed")
	}

	// Update position status
	position.Status = "closed"
	if err := ts.db.Save(&position).Error; err != nil {
		return err
	}

	ts.logger.Info(fmt.Sprintf("Position %d closed for user %d", positionID, userID))
	return nil
}

func (ts *TradingService) GetUserPositions(userID uint) ([]models.Position, error) {
	var positions []models.Position
	err := ts.db.Where("user_id = ?", userID).Find(&positions).Error
	return positions, err
}

func (ts *TradingService) UpdatePositionPrices() error {
	var positions []models.Position
	err := ts.db.Where("status = ?", "open").Find(&positions).Error
	if err != nil {
		return err
	}

	for _, position := range positions {
		currentPrice, err := ts.getTokenPrice(position.TokenAddress)
		if err != nil {
			ts.logger.Error(fmt.Sprintf("Failed to get price for token %s: %v", position.TokenAddress, err))
			continue
		}

		// Calculate PnL
		pnl := (currentPrice - position.EntryPrice) * position.Amount

		// Update position
		position.CurrentPrice = currentPrice
		position.PnL = pnl
		ts.db.Save(&position)
	}

	return nil
}

func (ts *TradingService) ProcessPendingTrades() {
	// This method would be called by the cron job
	// In a real implementation, this would:
	// 1. Check for new trades from the source being copied
	// 2. Execute corresponding trades for all active users
	// 3. Update positions and orders

	ts.logger.Debug("Processing pending trades...")

	// Update position prices
	if err := ts.UpdatePositionPrices(); err != nil {
		ts.logger.Error("Failed to update position prices", err)
	}
}

func (ts *TradingService) getTokenPrice(tokenAddress string) (float64, error) {
	// This is a simplified price fetching mechanism
	// In production, you would integrate with price oracles like Chainlink
	// or DEX aggregators like 1inch

	// For now, return a mock price
	// In reality, you would call a price API or on-chain price feed
	return 100.0, nil
}

func (ts *TradingService) ExecuteTrade(userID uint, tokenAddress, tokenSymbol string, tradeType string, amount float64) (*models.Order, error) {
	// Validate trade parameters
	if amount < ts.config.MinPositionSize || amount > ts.config.MaxPositionSize {
		return nil, fmt.Errorf("amount must be between %.2f and %.2f", ts.config.MinPositionSize, ts.config.MaxPositionSize)
	}

	// Get current price
	currentPrice, err := ts.getTokenPrice(tokenAddress)
	if err != nil {
		return nil, err
	}

	// Create order
	order := models.Order{
		UserID:       userID,
		TokenAddress: tokenAddress,
		Type:         tradeType,
		Amount:       amount,
		Price:        currentPrice,
		Status:       "pending",
	}

	if err := ts.db.Create(&order).Error; err != nil {
		return nil, err
	}

	// Execute the trade on blockchain
	txHash, err := ts.executeBlockchainTrade(tokenAddress, amount, tradeType)
	if err != nil {
		order.Status = "failed"
		ts.db.Save(&order)
		return nil, err
	}

	// Update order with transaction hash
	order.TxHash = txHash
	order.Status = "completed"
	ts.db.Save(&order)

	ts.logger.Info(fmt.Sprintf("Trade executed for user %d: %s %s %.2f", userID, tradeType, tokenSymbol, amount))
	return &order, nil
}

func (ts *TradingService) executeBlockchainTrade(tokenAddress string, amount float64, tradeType string) (string, error) {
	// This is a simplified implementation
	// In production, you would:
	// 1. Calculate the exact amount to trade
	// 2. Get current gas price
	// 3. Execute the trade through a DEX contract
	// 4. Handle slippage and MEV protection

	// For now, return a mock transaction hash
	return "0x" + fmt.Sprintf("%x", time.Now().Unix()), nil
}
