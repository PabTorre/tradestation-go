package tradestation

import (
	"errors"
	"fmt"
	"os"

	"github.com/sirupsen/logrus"
)

// Config holds TradeStation broker configuration
type Config struct {
	// TradeStation API credentials
	TradeStationAPIKey    string
	TradeStationSecret    string
	TradeStationAccountID string
	
	// Trading environment
	TradingEnvironment string // "SIM" or "LIVE"
}

// NewConfigFromEnv creates a new Config instance from environment variables
func NewConfigFromEnv() (*Config, error) {
	cfg := &Config{}

	// TradeStation API credentials
	cfg.TradeStationAPIKey = os.Getenv("TRADESTATION_API_KEY")
	if cfg.TradeStationAPIKey == "" {
		return nil, errors.New("TRADESTATION_API_KEY environment variable is required")
	}

	cfg.TradeStationSecret = os.Getenv("TRADESTATION_SECRET")
	if cfg.TradeStationSecret == "" {
		return nil, errors.New("TRADESTATION_SECRET environment variable is required")
	}

	cfg.TradeStationAccountID = os.Getenv("TRADESTATION_ACCOUNT_ID")
	if cfg.TradeStationAccountID == "" {
		return nil, errors.New("TRADESTATION_ACCOUNT_ID environment variable is required")
	}

	// Trading environment
	cfg.TradingEnvironment = os.Getenv("TRADING_ENVIRONMENT")
	if cfg.TradingEnvironment == "" {
		cfg.TradingEnvironment = "SIM"
	}

	// Validate trading environment
	if cfg.TradingEnvironment != "SIM" && cfg.TradingEnvironment != "LIVE" {
		return nil, fmt.Errorf("TRADING_ENVIRONMENT must be either 'SIM' or 'LIVE', got: %s", cfg.TradingEnvironment)
	}

	if cfg.TradingEnvironment == "LIVE" {
		logrus.Warn("⚠️  LIVE TRADING MODE ENABLED - REAL MONEY AT RISK!")
	}

	return cfg, nil
}

// IsSimulation returns true if running in simulation mode
func (c *Config) IsSimulation() bool {
	return c.TradingEnvironment == "SIM"
}

