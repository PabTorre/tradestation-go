package tradestation

import (
	"context"
	"time"
)

type Clock interface {
	Now() time.Time
}

type systemClock struct{}

func (systemClock) Now() time.Time {
	return time.Now().UTC()
}

type BrokerageClient interface {
	Accounts(ctx context.Context) ([]BrokerageAccount, error)
}

type BrokerageAccount interface {
	AccountID() string
	Alias() string
	AccountType() string
	GetBalances(ctx context.Context) (*Balance, error)
	GetPositions(ctx context.Context) ([]*Position, error)
	GetOrders(ctx context.Context) ([]*Order, error)
}

type AccountInfoService struct {
	client BrokerageClient
	clock  Clock
}

func NewAccountInfoService(client BrokerageClient, clock Clock) *AccountInfoService {
	if client == nil {
		panic("account info service requires a brokerage client")
	}
	if clock == nil {
		clock = systemClock{}
	}
	return &AccountInfoService{
		client: client,
		clock:  clock,
	}
}

type AccountSnapshot struct {
	GeneratedAt time.Time
	Accounts    []AccountDetail
	Totals      SnapshotTotals
}

type AccountDetail struct {
	AccountID   string
	Alias       string
	AccountType string
	Balance     BalanceDetail
	Positions   []PositionDetail
	Orders      []OrderDetail
}

type BalanceDetail struct {
	BuyingPower          float64
	CashBalance          float64
	Equity               float64
	MarketValue          float64
	OvernightBuyingPower float64
	RealizedPnL          float64
	TodaysPnL            float64
	UnrealizedPnL        float64
}

type PositionDetail struct {
	AccountID   string
	Symbol      string
	Quantity    int64
	AverageCost float64
	MarketValue float64
	Unrealized  float64
}

type OrderDetail struct {
	AccountID               string
	OrderID                 string
	Status                  OrderStatus
	StatusDescription       string
	RejectReason            string
	GroupName               string
	OrderType               string
	OpenedAt                time.Time
	ClosedAt                time.Time
	LimitPrice              float64
	PriceUsedForBuyingPower float64
	StopPrice               float64
	FilledPrice             float64
	Legs                    []OrderLegDetail
}

type OrderLegDetail struct {
	Symbol            string
	Side              string
	QuantityOrdered   int64
	QuantityFilled    int64
	QuantityRemaining int64
}

type SnapshotTotals struct {
	TotalBuyingPower   float64
	TotalCash          float64
	TotalEquity        float64
	TotalMarketValue   float64
	TotalUnrealizedPnL float64
	TotalTodaysPnL     float64
	OpenOrders         int
	OpenPositions      int
}

func (s *AccountInfoService) GetSnapshot(ctx context.Context) (*AccountSnapshot, error) {
	accounts, err := s.client.Accounts(ctx)
	if err != nil {
		return nil, err
	}
	if len(accounts) == 0 {
		return &AccountSnapshot{
			GeneratedAt: s.clock.Now(),
			Accounts:    []AccountDetail{},
			Totals:      SnapshotTotals{},
		}, nil
	}

	now := s.clock.Now()
	details := make([]AccountDetail, 0, len(accounts))
	var totals SnapshotTotals

	for _, acct := range accounts {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		default:
		}

		balance, err := acct.GetBalances(ctx)
		if err != nil {
			return nil, err
		}

		positions, err := acct.GetPositions(ctx)
		if err != nil {
			return nil, err
		}

		orders, err := acct.GetOrders(ctx)
		if err != nil {
			return nil, err
		}

		mappedOrders := mapOrders(orders)
		for i := range mappedOrders {
			mappedOrders[i].AccountID = acct.AccountID()
		}

		detail := AccountDetail{
			AccountID:   acct.AccountID(),
			Alias:       acct.Alias(),
			AccountType: acct.AccountType(),
			Balance:     mapBalance(balance),
			Positions:   mapPositions(positions),
			Orders:      mappedOrders,
		}

		totals.TotalBuyingPower += detail.Balance.BuyingPower
		totals.TotalCash += detail.Balance.CashBalance
		totals.TotalEquity += detail.Balance.Equity
		totals.TotalMarketValue += detail.Balance.MarketValue
		totals.TotalUnrealizedPnL += detail.Balance.UnrealizedPnL
		totals.TotalTodaysPnL += detail.Balance.TodaysPnL
		totals.OpenPositions += countOpenPositions(detail.Positions)
		totals.OpenOrders += countOpenOrders(detail.Orders)

		details = append(details, detail)
	}

	return &AccountSnapshot{
		GeneratedAt: now,
		Accounts:    details,
		Totals:      totals,
	}, nil
}

func mapBalance(balance *Balance) BalanceDetail {
	if balance == nil {
		return BalanceDetail{}
	}
	return BalanceDetail{
		BuyingPower:          balance.BuyingPower,
		CashBalance:          balance.CashBalance,
		Equity:               balance.Equity,
		MarketValue:          balance.MarketValue,
		OvernightBuyingPower: balance.OvernightBuyingPower,
		RealizedPnL:          balance.RealizedProfitLoss,
		TodaysPnL:            balance.TodaysProfitLoss,
		UnrealizedPnL:        balance.UnrealizedProfitLoss,
	}
}

func mapPositions(positions []*Position) []PositionDetail {
	if len(positions) == 0 {
		return []PositionDetail{}
	}
	res := make([]PositionDetail, 0, len(positions))
	for _, pos := range positions {
		if pos == nil {
			continue
		}
		res = append(res, PositionDetail{
			AccountID:   pos.AccountID,
			Symbol:      pos.Symbol,
			Quantity:    pos.Quantity,
			AverageCost: pos.AveragePrice,
			MarketValue: pos.MarketValue,
			Unrealized:  pos.UnrealizedProfitLoss,
		})
	}
	return res
}

func mapOrders(orders []*Order) []OrderDetail {
	if len(orders) == 0 {
		return []OrderDetail{}
	}
	res := make([]OrderDetail, 0, len(orders))
	for _, order := range orders {
		if order == nil {
			continue
		}
		res = append(res, OrderDetail{
			OrderID:                 order.OrderID,
			Status:                  order.Status,
			StatusDescription:       order.StatusDescription,
			RejectReason:            order.RejectReason,
			GroupName:               order.GroupName,
			OrderType:               order.OrderType,
			OpenedAt:                order.OpenedDateTime,
			ClosedAt:                order.ClosedDateTime,
			LimitPrice:              order.LimitPrice,
			PriceUsedForBuyingPower: order.PriceUsedForBuyingPower,
			StopPrice:               order.StopPrice,
			FilledPrice:             order.FilledPrice,
			Legs:                    mapOrderLegs(order.Legs),
		})
	}
	return res
}

func mapOrderLegs(legs []*OrderLeg) []OrderLegDetail {
	if len(legs) == 0 {
		return []OrderLegDetail{}
	}
	res := make([]OrderLegDetail, 0, len(legs))
	for _, leg := range legs {
		if leg == nil {
			continue
		}
		res = append(res, OrderLegDetail{
			Symbol:            leg.Symbol,
			Side:              leg.BuyOrSell,
			QuantityOrdered:   leg.QuantityOrdered,
			QuantityFilled:    leg.ExecQuantity,
			QuantityRemaining: leg.QuantityRemaining,
		})
	}
	return res
}

func countOpenPositions(positions []PositionDetail) int {
	count := 0
	for _, pos := range positions {
		if pos.Quantity != 0 {
			count++
		}
	}
	return count
}

func countOpenOrders(orders []OrderDetail) int {
	count := 0
	for _, order := range orders {
		if isOrderOpen(order.Status) {
			count++
		}
	}
	return count
}

func isOrderOpen(status OrderStatus) bool {
	switch status {
	case RECEIVED, OPEN, QUEUED, CONDITION_MET, PARTIAL_FILL, PARTIAL_FILL_ALIVE, CANCEL_SENT, REPLACE_SENT:
		return true
	case FILLED, CANCELED, EXPIRED, REJECTED, BROKEN, OUT, TRADE_SERVER_CANCELED, CANCEL_REJECTED, TOO_LATE_TO_CANCEL, OSO_ORDER, REPLACED, SUSPENDED:
		return false
	default:
		return false
	}
}
