package models

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	ID        uint           `json:"id" gorm:"primaryKey"`
	Email     string         `json:"email" gorm:"uniqueIndex;not null"`
	Username  string         `json:"username" gorm:"uniqueIndex;not null"`
	Password  string         `json:"-" gorm:"not null"`
	Wallet    string         `json:"wallet" gorm:"uniqueIndex"`
	IsActive  bool           `json:"is_active" gorm:"default:true"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`

	// Trading related fields
	TradingEnabled bool    `json:"trading_enabled" gorm:"default:false"`
	MaxPosition    float64 `json:"max_position" gorm:"default:1000"`
	MinPosition    float64 `json:"min_position" gorm:"default:10"`
	Slippage       float64 `json:"slippage" gorm:"default:0.5"`

	// Relationships
	Positions []Position `json:"positions,omitempty" gorm:"foreignKey:UserID"`
	Orders    []Order    `json:"orders,omitempty" gorm:"foreignKey:UserID"`
}

type Position struct {
	ID           uint           `json:"id" gorm:"primaryKey"`
	UserID       uint           `json:"user_id" gorm:"not null"`
	TokenAddress string         `json:"token_address" gorm:"not null"`
	TokenSymbol  string         `json:"token_symbol" gorm:"not null"`
	Amount       float64        `json:"amount" gorm:"not null"`
	EntryPrice   float64        `json:"entry_price" gorm:"not null"`
	CurrentPrice float64        `json:"current_price"`
	PnL          float64        `json:"pnl"`
	Status       string         `json:"status" gorm:"default:'open'"` // open, closed
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `json:"-" gorm:"index"`

	// Relationships
	User   User    `json:"user,omitempty" gorm:"foreignKey:UserID"`
	Orders []Order `json:"orders,omitempty" gorm:"foreignKey:PositionID"`
}

type Order struct {
	ID           uint           `json:"id" gorm:"primaryKey"`
	UserID       uint           `json:"user_id" gorm:"not null"`
	PositionID   *uint          `json:"position_id"`
	TxHash       string         `json:"tx_hash" gorm:"uniqueIndex"`
	Type         string         `json:"type" gorm:"not null"` // buy, sell
	TokenAddress string         `json:"token_address" gorm:"not null"`
	Amount       float64        `json:"amount" gorm:"not null"`
	Price        float64        `json:"price" gorm:"not null"`
	Status       string         `json:"status" gorm:"default:'pending'"` // pending, completed, failed
	GasUsed      uint64         `json:"gas_used"`
	GasPrice     int64          `json:"gas_price"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `json:"-" gorm:"index"`

	// Relationships
	User     User      `json:"user,omitempty" gorm:"foreignKey:UserID"`
	Position *Position `json:"position,omitempty" gorm:"foreignKey:PositionID"`
}

type TradingSession struct {
	ID        uint           `json:"id" gorm:"primaryKey"`
	UserID    uint           `json:"user_id" gorm:"not null"`
	IsActive  bool           `json:"is_active" gorm:"default:false"`
	StartedAt *time.Time     `json:"started_at"`
	StoppedAt *time.Time     `json:"stopped_at"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`

	// Relationships
	User User `json:"user,omitempty" gorm:"foreignKey:UserID"`
}
