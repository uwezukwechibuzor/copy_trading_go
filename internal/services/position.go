package services

import (
	"context"
	"fmt"

	"copy-trading-bot/internal/models"
	"copy-trading-bot/pkg/logger"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type PositionService struct {
	db     *gorm.DB
	redis  *redis.Client
	logger *logger.Logger
}

func NewPositionService(db *gorm.DB, redis *redis.Client, logger *logger.Logger) *PositionService {
	return &PositionService{
		db:     db,
		redis:  redis,
		logger: logger,
	}
}

func (ps *PositionService) GetUserPositions(userID uint) ([]models.Position, error) {
	var positions []models.Position
	err := ps.db.Where("user_id = ?", userID).Preload("Orders").Find(&positions).Error
	return positions, err
}

func (ps *PositionService) GetPositionByID(positionID uint, userID uint) (*models.Position, error) {
	var position models.Position
	err := ps.db.Where("id = ? AND user_id = ?", positionID, userID).Preload("Orders").First(&position).Error
	if err != nil {
		return nil, err
	}
	return &position, nil
}

func (ps *PositionService) UpdatePositions() error {
	// Get all open positions
	var positions []models.Position
	err := ps.db.Where("status = ?", "open").Find(&positions).Error
	if err != nil {
		return err
	}

	// Update each position's current price and PnL
	for _, position := range positions {
		// In a real implementation, you would fetch current price from a price oracle
		// For now, we'll simulate price updates
		currentPrice := position.CurrentPrice * (1 + (float64(position.ID%10)-5)/100) // Mock price change

		// Calculate PnL
		pnl := (currentPrice - position.EntryPrice) * position.Amount

		// Update position
		position.CurrentPrice = currentPrice
		position.PnL = pnl

		if err := ps.db.Save(&position).Error; err != nil {
			ps.logger.Error(fmt.Sprintf("Failed to update position %d: %v", position.ID, err))
			continue
		}

		// Cache updated position in Redis
		ps.cachePosition(&position)
	}

	ps.logger.Debug(fmt.Sprintf("Updated %d positions", len(positions)))
	return nil
}

func (ps *PositionService) GetPositionStats(userID uint) (map[string]interface{}, error) {
	var stats struct {
		TotalPositions    int64   `json:"total_positions"`
		OpenPositions     int64   `json:"open_positions"`
		ClosedPositions   int64   `json:"closed_positions"`
		TotalPnL          float64 `json:"total_pnl"`
		TotalVolume       float64 `json:"total_volume"`
		AverageEntryPrice float64 `json:"average_entry_price"`
	}

	// Get total positions
	ps.db.Model(&models.Position{}).Where("user_id = ?", userID).Count(&stats.TotalPositions)

	// Get open positions
	ps.db.Model(&models.Position{}).Where("user_id = ? AND status = ?", userID, "open").Count(&stats.OpenPositions)

	// Get closed positions
	ps.db.Model(&models.Position{}).Where("user_id = ? AND status = ?", userID, "closed").Count(&stats.ClosedPositions)

	// Get total PnL
	ps.db.Model(&models.Position{}).Where("user_id = ?", userID).Select("COALESCE(SUM(pnl), 0)").Scan(&stats.TotalPnL)

	// Get total volume
	ps.db.Model(&models.Position{}).Where("user_id = ?", userID).Select("COALESCE(SUM(amount * entry_price), 0)").Scan(&stats.TotalVolume)

	// Get average entry price
	ps.db.Model(&models.Position{}).Where("user_id = ?", userID).Select("COALESCE(AVG(entry_price), 0)").Scan(&stats.AverageEntryPrice)

	return map[string]interface{}{
		"total_positions":     stats.TotalPositions,
		"open_positions":      stats.OpenPositions,
		"closed_positions":    stats.ClosedPositions,
		"total_pnl":           stats.TotalPnL,
		"total_volume":        stats.TotalVolume,
		"average_entry_price": stats.AverageEntryPrice,
	}, nil
}

func (ps *PositionService) ClosePosition(positionID uint, userID uint) error {
	var position models.Position
	err := ps.db.Where("id = ? AND user_id = ? AND status = ?", positionID, userID, "open").First(&position).Error
	if err != nil {
		return fmt.Errorf("position not found or already closed")
	}

	// Update position status
	position.Status = "closed"
	if err := ps.db.Save(&position).Error; err != nil {
		return err
	}

	// Remove from cache
	ps.redis.Del(context.Background(), fmt.Sprintf("position:%d", positionID))

	ps.logger.Info(fmt.Sprintf("Position %d closed for user %d", positionID, userID))
	return nil
}

func (ps *PositionService) GetPositionsByToken(userID uint, tokenAddress string) ([]models.Position, error) {
	var positions []models.Position
	err := ps.db.Where("user_id = ? AND token_address = ?", userID, tokenAddress).Find(&positions).Error
	return positions, err
}

func (ps *PositionService) GetRecentPositions(userID uint, limit int) ([]models.Position, error) {
	var positions []models.Position
	err := ps.db.Where("user_id = ?", userID).
		Order("created_at DESC").
		Limit(limit).
		Find(&positions).Error
	return positions, err
}

func (ps *PositionService) cachePosition(position *models.Position) {
	// Cache position data in Redis for quick access
	key := fmt.Sprintf("position:%d", position.ID)
	// In a real implementation, you would serialize the position data
	ps.redis.Set(context.Background(), key, "cached", 0)
}

func (ps *PositionService) GetCachedPosition(positionID uint) (*models.Position, error) {
	// Check if position is cached in Redis
	key := fmt.Sprintf("position:%d", positionID)
	_, err := ps.redis.Get(context.Background(), key).Result()
	if err != nil {
		// Not cached, fetch from database
		return ps.GetPositionByID(positionID, 0) // 0 means any user
	}

	// Position is cached, but we still need to fetch from DB for full data
	return ps.GetPositionByID(positionID, 0)
}
