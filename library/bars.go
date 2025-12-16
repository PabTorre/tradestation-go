package tradestation

import (
	"fmt"
	"time"

	"github.com/sirupsen/logrus"
)

// Bar type is defined in markets.go

// BarInterval and BarUnit are defined in markets.go to avoid duplication

// GetHistoricalBars retrieves historical bars for a symbol
func (c *Client) GetHistoricalBars(symbol string, interval BarInterval, unit BarUnit, barsBack *int, startDate *time.Time, endDate *time.Time) ([]*Bar, error) {
	if c.api == nil {
		return nil, fmt.Errorf("tradestation API not initialized")
	}

	req := GetBarsRequest{
		Symbol:   symbol,
		Interval: interval,
		Unit:     unit,
	}

	if barsBack != nil && startDate == nil {
		req.BarsBack = barsBack
	} else if startDate != nil {
		req.FirstDate = startDate
	}

	if endDate != nil {
		req.LastDate = endDate
	}

	bars, err := c.api.GetBars(req)
	if err != nil {
		return nil, fmt.Errorf("getting historical bars: %w", err)
	}

	logrus.Debugf("retrieved %d bars for symbol %s", len(bars), symbol)
	return bars, nil
}

// GetDailyBars is a convenience method to get daily bars
func (c *Client) GetDailyBars(symbol string, barsBack int, startDate *time.Time) ([]*Bar, error) {
	barsBackPtr := &barsBack
	return c.GetHistoricalBars(symbol, "", UNIT_DAILY, barsBackPtr, startDate, nil)
}

// GetIntradayBars is a convenience method to get intraday bars
func (c *Client) GetIntradayBars(symbol string, interval BarInterval, barsBack int) ([]*Bar, error) {
	barsBackPtr := &barsBack
	return c.GetHistoricalBars(symbol, interval, UNIT_MINUTE, barsBackPtr, nil, nil)
}

// GetBarsRaw returns raw bar data in TradeStation format
func (c *Client) GetBarsRaw(symbol string, interval BarInterval, unit BarUnit, barsBack *int, startDate *time.Time, endDate *time.Time) ([]byte, error) {
	if c.api == nil {
		return nil, fmt.Errorf("tradestation API not initialized")
	}

	req := GetBarsRequest{
		Symbol:   symbol,
		Interval: interval,
		Unit:     unit,
	}

	if barsBack != nil && startDate == nil {
		req.BarsBack = barsBack
	} else if startDate != nil {
		req.FirstDate = startDate
	}

	if endDate != nil {
		req.LastDate = endDate
	}

	return c.api.GetBarsRaw(req)
}

