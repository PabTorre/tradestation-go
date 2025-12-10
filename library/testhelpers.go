package tradestation

import (
	"context"
	"time"
)

// fixedClock is a test helper that provides a fixed time for testing
type fixedClock struct {
	now time.Time
}

func (c fixedClock) Now() time.Time {
	return c.now
}

// fakeAccount is a test helper that implements BrokerageAccount for testing
type fakeAccount struct {
	id         string
	alias      string
	accountTyp string
	balance    *Balance
	positions  []*Position
	orders     []*Order
	errBalance error
	errPos     error
	errOrders  error
}

func (a *fakeAccount) AccountID() string {
	return a.id
}

func (a *fakeAccount) Alias() string {
	return a.alias
}

func (a *fakeAccount) AccountType() string {
	return a.accountTyp
}

func (a *fakeAccount) GetBalances(ctx context.Context) (*Balance, error) {
	if a.errBalance != nil {
		return nil, a.errBalance
	}
	return a.balance, nil
}

func (a *fakeAccount) GetPositions(ctx context.Context) ([]*Position, error) {
	if a.errPos != nil {
		return nil, a.errPos
	}
	return a.positions, nil
}

func (a *fakeAccount) GetOrders(ctx context.Context) ([]*Order, error) {
	if a.errOrders != nil {
		return nil, a.errOrders
	}
	return a.orders, nil
}

// fakeClient is a test helper that implements BrokerageClient for testing
type fakeClient struct {
	accounts []BrokerageAccount
	err      error
}

func (c *fakeClient) Accounts(ctx context.Context) ([]BrokerageAccount, error) {
	if c.err != nil {
		return nil, c.err
	}
	return c.accounts, nil
}

// systemClock is defined in account_info.go

