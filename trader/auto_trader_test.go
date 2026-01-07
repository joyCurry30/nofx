package trader

import (
	"testing"
	"time"
)

func TestNewAutoTrader(t *testing.T) {
	config := AutoTraderConfig{
		ID:             "test_trader",
		Name:           "Test Trader",
		AIModel:        "deepseek",
		Exchange:       "binance",
		InitialBalance: 1000.0,
		ScanInterval:   1 * time.Minute,
	}

	trader, err := NewAutoTrader(config)
	if err != nil {
		t.Fatalf("Failed to create AutoTrader: %v", err)
	}

	if trader.id != config.ID {
		t.Errorf("Expected ID %s, got %s", config.ID, trader.id)
	}
	if trader.name != config.Name {
		t.Errorf("Expected Name %s, got %s", config.Name, trader.name)
	}
	if trader.initialBalance != config.InitialBalance {
		t.Errorf("Expected InitialBalance %f, got %f", config.InitialBalance, trader.initialBalance)
	}
}
