package config

import (
	"strconv"

	"github.com/joho/godotenv"
	"github.com/spf13/viper"
)

type Config struct {
	Port     string
	LogLevel string
	Database DatabaseConfig
	Redis    RedisConfig
	BSC      BSCConfig
	Trading  TradingConfig
	Security SecurityConfig
}

type DatabaseConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	DBName   string
}

type RedisConfig struct {
	Host     string
	Port     string
	Password string
}

type BSCConfig struct {
	RPCURL     string
	ChainID    int64
	PrivateKey string
}

type TradingConfig struct {
	MaxPositionSize   float64
	MinPositionSize   float64
	SlippageTolerance float64
	GasLimit          uint64
	GasPrice          int64
}

type SecurityConfig struct {
	JWTSecret     string
	EncryptionKey string
}

func Load() *Config {
	// Load .env file if it exists
	godotenv.Load()

	// Set default values
	viper.SetDefault("PORT", "8080")
	viper.SetDefault("LOG_LEVEL", "info")
	viper.SetDefault("DB_HOST", "localhost")
	viper.SetDefault("DB_PORT", "5432")
	viper.SetDefault("DB_USER", "postgres")
	viper.SetDefault("DB_PASSWORD", "password")
	viper.SetDefault("DB_NAME", "copy_trading")
	viper.SetDefault("REDIS_HOST", "localhost")
	viper.SetDefault("REDIS_PORT", "6379")
	viper.SetDefault("BSC_RPC_URL", "https://bsc-dataseed.binance.org")
	viper.SetDefault("BSC_CHAIN_ID", "56")
	viper.SetDefault("MAX_POSITION_SIZE", "1000")
	viper.SetDefault("MIN_POSITION_SIZE", "10")
	viper.SetDefault("SLIPPAGE_TOLERANCE", "0.5")
	viper.SetDefault("GAS_LIMIT", "300000")
	viper.SetDefault("GAS_PRICE", "5000000000")

	// Read from environment variables
	viper.AutomaticEnv()

	chainID, _ := strconv.ParseInt(viper.GetString("BSC_CHAIN_ID"), 10, 64)
	maxPositionSize, _ := strconv.ParseFloat(viper.GetString("MAX_POSITION_SIZE"), 64)
	minPositionSize, _ := strconv.ParseFloat(viper.GetString("MIN_POSITION_SIZE"), 64)
	slippageTolerance, _ := strconv.ParseFloat(viper.GetString("SLIPPAGE_TOLERANCE"), 64)
	gasLimit, _ := strconv.ParseUint(viper.GetString("GAS_LIMIT"), 10, 64)
	gasPrice, _ := strconv.ParseInt(viper.GetString("GAS_PRICE"), 10, 64)

	return &Config{
		Port:     viper.GetString("PORT"),
		LogLevel: viper.GetString("LOG_LEVEL"),
		Database: DatabaseConfig{
			Host:     viper.GetString("DB_HOST"),
			Port:     viper.GetString("DB_PORT"),
			User:     viper.GetString("DB_USER"),
			Password: viper.GetString("DB_PASSWORD"),
			DBName:   viper.GetString("DB_NAME"),
		},
		Redis: RedisConfig{
			Host:     viper.GetString("REDIS_HOST"),
			Port:     viper.GetString("REDIS_PORT"),
			Password: viper.GetString("REDIS_PASSWORD"),
		},
		BSC: BSCConfig{
			RPCURL:     viper.GetString("BSC_RPC_URL"),
			ChainID:    chainID,
			PrivateKey: viper.GetString("PRIVATE_KEY"),
		},
		Trading: TradingConfig{
			MaxPositionSize:   maxPositionSize,
			MinPositionSize:   minPositionSize,
			SlippageTolerance: slippageTolerance,
			GasLimit:          gasLimit,
			GasPrice:          gasPrice,
		},
		Security: SecurityConfig{
			JWTSecret:     viper.GetString("JWT_SECRET"),
			EncryptionKey: viper.GetString("ENCRYPTION_KEY"),
		},
	}
}
