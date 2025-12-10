//go:build integration

package tradestation

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/joho/godotenv"
)

func TestAccountSnapshotIntegrationSIM(t *testing.T) {
	if err := loadDotEnv(); err != nil {
		t.Logf("godotenv load: %v", err)
	}

	apiKey := os.Getenv("TRADESTATION_API_KEY")
	secret := os.Getenv("TRADESTATION_SECRET")
	accountID := os.Getenv("TRADESTATION_ACCOUNT_ID")

	if os.Getenv("TRADESTATION_ACCOUNT_ID") == "" {
		if equityAcct := os.Getenv("TRADESTATION_ACCOUNT_ID_EQUITY"); equityAcct != "" {
			if err := os.Setenv("TRADESTATION_ACCOUNT_ID", equityAcct); err != nil {
				t.Fatalf("failed to bind TRADESTATION_ACCOUNT_ID from equity env: %v", err)
			}
		}
	}

	if apiKey == "" || secret == "" || accountID == "" {
		t.Skipf("TradeStation credentials not provided in environment (key len=%d, secret len=%d, account len=%d)",
			len(apiKey), len(secret), len(accountID))
	}

	stateFile := os.Getenv("TRADESTATION_STATE_FILE")
	if stateFile == "" {
		if home, err := os.UserHomeDir(); err == nil {
			stateFile = filepath.Join(home, ".tradestation", "state.enc")
		} else {
			stateFile = filepath.Join(os.TempDir(), "tradestation_state.enc")
		}
	}
	if err := os.Setenv("TRADESTATION_STATE_FILE", stateFile); err != nil {
		t.Fatalf("failed to set TRADESTATION_STATE_FILE: %v", err)
	}

	if err := os.MkdirAll(filepath.Dir(stateFile), 0o700); err != nil {
		t.Fatalf("unable to create state directory: %v", err)
	}

	if _, err := os.Stat(stateFile); err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("stat state file: %v", err)
		}
		t.Logf("No existing TradeStation state file found at %s; starting interactive authorization.", stateFile)
	}

	env := os.Getenv("TRADING_ENVIRONMENT")
	if env != "" && env != "SIM" {
		t.Fatalf("expected TRADING_ENVIRONMENT=SIM for integration test, got %s", env)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	client, err := NewClient()
	if err != nil {
		t.Fatalf("failed to create TradeStation client: %v", err)
	}

	service := NewAccountInfoService(client, systemClock{})

	snapshot, err := service.GetSnapshot(ctx)
	if err != nil {
		t.Fatalf("failed to retrieve account snapshot: %v", err)
	}

	if len(snapshot.Accounts) == 0 {
		t.Fatal("expected at least one account in snapshot")
	}

	var totalBuyingPower float64
	for _, acct := range snapshot.Accounts {
		if acct.AccountID == "" {
			t.Error("account has empty AccountID")
		}
		if acct.Balance.CashBalance == 0 && acct.Balance.Equity == 0 {
			t.Errorf("account %s has zero cash and equity; unexpected for live data", acct.AccountID)
		}
		totalBuyingPower += acct.Balance.BuyingPower
	}

	if totalBuyingPower <= 0 {
		t.Error("total buying power should be positive in SIM account")
	}

	payload, err := json.MarshalIndent(snapshot, "", "  ")
	if err != nil {
		t.Fatalf("failed to marshal snapshot: %v", err)
	}

	t.Logf("TradeStation SIM snapshot:\n%s", string(payload))
}

// loadDotEnv is a test helper that loads .env files from common locations
func loadDotEnv() error {
	wd, err := os.Getwd()
	if err != nil {
		return err
	}
	paths := []string{
		filepath.Join(wd, ".env"),
		filepath.Join(wd, "..", ".env"),
		filepath.Join(wd, "..", "..", ".env"),
		filepath.Join(wd, "..", "..", "..", ".env"),
	}

	for _, path := range paths {
		if _, err := os.Stat(path); err == nil {
			return godotenv.Overload(path)
		}
	}

	return os.ErrNotExist
}
