package services

import (
	"errors"
	"fmt"

	"copy-trading-bot/internal/models"
	"copy-trading-bot/pkg/logger"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type UserService struct {
	db     *gorm.DB
	logger *logger.Logger
}

func NewUserService(db *gorm.DB, logger *logger.Logger) *UserService {
	return &UserService{
		db:     db,
		logger: logger,
	}
}

func (us *UserService) CreateUser(email, username, password string) (*models.User, error) {
	// Check if user already exists
	var existingUser models.User
	if err := us.db.Where("email = ? OR username = ?", email, username).First(&existingUser).Error; err == nil {
		return nil, errors.New("user already exists")
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	// Create user
	user := models.User{
		Email:          email,
		Username:       username,
		Password:       string(hashedPassword),
		IsActive:       true,
		TradingEnabled: false,
		MaxPosition:    1000,
		MinPosition:    10,
		Slippage:       0.5,
	}

	if err := us.db.Create(&user).Error; err != nil {
		return nil, err
	}

	us.logger.Info(fmt.Sprintf("User created: %s", email))
	return &user, nil
}

func (us *UserService) GetUserByEmail(email string) (*models.User, error) {
	var user models.User
	err := us.db.Where("email = ?", email).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (us *UserService) GetUserByID(id uint) (*models.User, error) {
	var user models.User
	err := us.db.Where("id = ?", id).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (us *UserService) ValidatePassword(user *models.User, password string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))
	return err == nil
}

func (us *UserService) UpdateUser(userID uint, updates map[string]interface{}) error {
	return us.db.Model(&models.User{}).Where("id = ?", userID).Updates(updates).Error
}

func (us *UserService) ConnectWallet(userID uint, walletAddress string) error {
	// Validate wallet address format (basic validation)
	if len(walletAddress) != 42 || walletAddress[:2] != "0x" {
		return errors.New("invalid wallet address format")
	}

	// Check if wallet is already connected to another user
	var existingUser models.User
	if err := us.db.Where("wallet = ? AND id != ?", walletAddress, userID).First(&existingUser).Error; err == nil {
		return errors.New("wallet already connected to another user")
	}

	// Update user's wallet
	return us.db.Model(&models.User{}).Where("id = ?", userID).Update("wallet", walletAddress).Error
}

func (us *UserService) UpdateTradingSettings(userID uint, maxPosition, minPosition, slippage float64) error {
	// Validate settings
	if maxPosition <= 0 || minPosition <= 0 || slippage < 0 || slippage > 100 {
		return errors.New("invalid trading settings")
	}

	if minPosition >= maxPosition {
		return errors.New("minimum position must be less than maximum position")
	}

	updates := map[string]interface{}{
		"max_position": maxPosition,
		"min_position": minPosition,
		"slippage":     slippage,
	}

	return us.db.Model(&models.User{}).Where("id = ?", userID).Updates(updates).Error
}

func (us *UserService) EnableTrading(userID uint) error {
	return us.db.Model(&models.User{}).Where("id = ?", userID).Update("trading_enabled", true).Error
}

func (us *UserService) DisableTrading(userID uint) error {
	return us.db.Model(&models.User{}).Where("id = ?", userID).Update("trading_enabled", false).Error
}
