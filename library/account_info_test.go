package tradestation

import (
	"context"
	"testing"
	"time"
)

func TestAccountSnapshotAggregatesData(t *testing.T) {
	now := time.Date(2025, time.November, 12, 10, 15, 0, 0, time.UTC)
	acct := &fakeAccount{
		id:         "SIM12345",
		alias:      "Primary SIM",
		accountTyp: "Margin",
		balance: &Balance{
			AccountID:            "SIM12345",
			AccountType:          "Margin",
			BuyingPower:          12500.50,
			CashBalance:          5200.75,
			Equity:               17701.25,
			MarketValue:          12500.50,
			UnrealizedProfitLoss: 345.10,
			TodaysProfitLoss:     125.55,
		},
		positions: []*Position{
			{
				AccountID:            "SIM12345",
				Symbol:               "AAPL",
				Quantity:             50,
				AveragePrice:         180.25,
				MarketValue:          9150.75,
				UnrealizedProfitLoss: 210.40,
			},
			{
				AccountID:            "SIM12345",
				Symbol:               "MSFT",
				Quantity:             20,
				AveragePrice:         300.10,
				MarketValue:          6100.00,
				UnrealizedProfitLoss: 134.70,
			},
		},
		orders: []*Order{
			{
				OrderID:                 "ORD-1",
				AccountID:               "SIM12345",
				Status:                  OPEN,
				StatusDescription:       "Open",
				OrderType:               "Limit",
				OpenedDateTime:          time.Date(2025, time.November, 12, 9, 30, 0, 0, time.UTC),
				PriceUsedForBuyingPower: 175.00,
				FilledPrice:             0,
				Legs: []*OrderLeg{
					{
						Symbol:            "AAPL",
						BuyOrSell:         "BUY",
						QuantityOrdered:   10,
						QuantityRemaining: 6,
						ExecQuantity:      4,
					},
				},
			},
			{
				OrderID:                 "ORD-2",
				AccountID:               "SIM12345",
				Status:                  FILLED,
				StatusDescription:       "Filled",
				OrderType:               "Limit",
				OpenedDateTime:          time.Date(2025, time.November, 11, 20, 0, 0, 0, time.UTC),
				ClosedDateTime:          time.Date(2025, time.November, 12, 9, 45, 0, 0, time.UTC),
				PriceUsedForBuyingPower: 305.00,
				FilledPrice:             305.00,
				Legs: []*OrderLeg{
					{
						Symbol:          "MSFT",
						BuyOrSell:       "SELL",
						QuantityOrdered: 5,
						ExecQuantity:    5,
					},
				},
			},
		},
	}

	client := &fakeClient{accounts: []BrokerageAccount{acct}}
	svc := NewAccountInfoService(client, fixedClock{now: now})

	snapshot, err := svc.GetSnapshot(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if snapshot.GeneratedAt != now {
		t.Fatalf("expected snapshot time %v, got %v", now, snapshot.GeneratedAt)
	}

	if len(snapshot.Accounts) != 1 {
		t.Fatalf("expected 1 account, got %d", len(snapshot.Accounts))
	}

	detail := snapshot.Accounts[0]
	if detail.AccountID != "SIM12345" {
		t.Errorf("unexpected account id %s", detail.AccountID)
	}
	if detail.Balance.BuyingPower != 12500.50 {
		t.Errorf("unexpected buying power %.2f", detail.Balance.BuyingPower)
	}
	if len(detail.Positions) != 2 {
		t.Fatalf("expected 2 positions, got %d", len(detail.Positions))
	}
	if detail.Positions[0].Symbol != "AAPL" || detail.Positions[1].Symbol != "MSFT" {
		t.Errorf("unexpected positions %#v", detail.Positions)
	}
	if len(detail.Orders) != 2 {
		t.Fatalf("expected 2 orders, got %d", len(detail.Orders))
	}
	if detail.Orders[0].OrderID != "ORD-1" || detail.Orders[1].OrderID != "ORD-2" {
		t.Errorf("unexpected orders %#v", detail.Orders)
	}

	totals := snapshot.Totals
	if totals.TotalEquity != 17701.25 {
		t.Errorf("unexpected total equity %.2f", totals.TotalEquity)
	}
	if totals.TotalMarketValue != 12500.50 {
		t.Errorf("unexpected total market value %.2f", totals.TotalMarketValue)
	}
	if totals.TotalUnrealizedPnL != 345.10 {
		t.Errorf("unexpected total unrealized %.2f", totals.TotalUnrealizedPnL)
	}
	if totals.TotalTodaysPnL != 125.55 {
		t.Errorf("unexpected total today's pnl %.2f", totals.TotalTodaysPnL)
	}
	if totals.OpenOrders != 1 {
		t.Errorf("expected 1 open order, got %d", totals.OpenOrders)
	}
	if totals.OpenPositions != 2 {
		t.Errorf("expected 2 open positions, got %d", totals.OpenPositions)
	}
}

func TestAccountSnapshotPropagatesAccountError(t *testing.T) {
	expectedErr := context.DeadlineExceeded
	client := &fakeClient{
		err: expectedErr,
	}
	svc := NewAccountInfoService(client, fixedClock{now: time.Now()})

	_, err := svc.GetSnapshot(context.Background())
	if err != expectedErr {
		t.Fatalf("expected error %v, got %v", expectedErr, err)
	}
}

func TestAccountSnapshotStopsOnBalanceError(t *testing.T) {
	expectedErr := context.Canceled
	acct := &fakeAccount{
		id:         "SIM12345",
		accountTyp: "Margin",
		errBalance: expectedErr,
	}
	client := &fakeClient{accounts: []BrokerageAccount{acct}}
	svc := NewAccountInfoService(client, fixedClock{now: time.Now()})

	_, err := svc.GetSnapshot(context.Background())
	if err != expectedErr {
		t.Fatalf("expected error %v, got %v", expectedErr, err)
	}
}
