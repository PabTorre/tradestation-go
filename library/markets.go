// Copyright (c) 2024 tradestation-go contributors
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in all
// copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
// SOFTWARE.

package tradestation

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/rs/zerolog/log"
)

type MarketFlags struct {
	IsBats         bool
	IsDelayed      bool
	IsHalted       bool
	IsHardToBorrow bool
}

type tsQuote struct {
	Ask                 string
	AskSize             string
	Bid                 string
	BidSize             string
	Close               string
	High                string
	Low                 string
	High52Week          string
	High52WeekTimestamp string
	Last                string
	MinPrice            string
	MaxPrice            string
	FirstNoticeDate     string
	LastTradingDate     string
	Low52Week           string
	Low52WeekTimestamp  string
	Flags               *MarketFlags
	NetChange           string
	NetChangePct        string
	Open                string
	PreviousClose       string
	PreviousVolume      string
	Restrictions        []string
	Symbol              string
	TickSizeTier        string
	TradeTime           string
	Volume              string
	LastSize            string
	LastVenue           string
	VWAP                string
}

type tsQuoteError struct {
	Symbol string
	Error  string
}

type quoteResponse struct {
	Quotes []*tsQuote
	Errors []*tsQuoteError
}

type Quote struct {
	Ask                 float64
	AskSize             int64
	Bid                 float64
	BidSize             int64
	Close               float64
	High                float64
	Low                 float64
	High52Week          float64
	High52WeekTimestamp time.Time
	Last                float64
	MinPrice            float64
	MaxPrice            float64
	FirstNoticeDate     time.Time
	LastTradingDate     time.Time
	Low52Week           float64
	Low52WeekTimestamp  time.Time
	Flags               *MarketFlags
	NetChange           float64
	NetChangePct        float64
	Open                float64
	PreviousClose       float64
	PreviousVolume      int64
	Restrictions        []string
	Symbol              string
	TickSizeTier        int64
	TradeTime           time.Time
	Volume              int64
	LastSize            int64
	LastVenue           string
	VWAP                float64
}

func min(a, b int) int {
	if a <= b {
		return a
	}
	return b
}

func (api *API) GetQuotes(tickers []string) ([]*Quote, error) {
	api.CheckAuth()
	nyc, err := time.LoadLocation("America/New_York")
	if err != nil {
		log.Error().Err(err).Msg("cannot load America/New_York timezone")
		return nil, err
	}

	limit := 100
	myQuotes := make([]*tsQuote, 0, len(tickers))

	for ii := 0; ii < len(tickers); ii += limit {
		batch := tickers[ii:min(ii+limit, len(tickers))]

		quotes := quoteResponse{
			Quotes: make([]*tsQuote, 0, len(batch)),
			Errors: make([]*tsQuoteError, 0, len(batch)),
		}
		resp, err := api.client.R().
			SetResult(&quotes).
			Get(fmt.Sprintf("/marketdata/quotes/%s", strings.Join(batch, ",")))
		if err != nil {
			log.Error().Err(err).Msg("account request failed")
			return nil, err
		}
		if resp.StatusCode() >= 400 {
			log.Error().Int("StatusCode", resp.StatusCode()).Strs("Tickers", tickers).Msg("invalid response from /marketdata/quotes")
			return nil, fmt.Errorf("%s %d", string(resp.Body()), resp.StatusCode())
		}
		if len(quotes.Errors) > 0 {
			for _, err := range quotes.Errors {
				log.Error().Str("ErrorMsg", err.Error).Str("Ticker", err.Symbol).Msg("quote request failed")
			}
			return nil, errors.New("quote download failed")
		}

		myQuotes = append(myQuotes, quotes.Quotes...)
	}

	// set api on returned accounts
	res := make([]*Quote, len(myQuotes))
	for idx, quote := range myQuotes {
		q := &Quote{
			Flags:        quote.Flags,
			Restrictions: quote.Restrictions,
			Symbol:       quote.Symbol,
			LastVenue:    quote.LastVenue,
		}

		if quote.Ask != "" {
			if q.Ask, err = strconv.ParseFloat(quote.Ask, 64); err != nil {
				log.Error().Err(err).Msg("error converting Ask to float64")
				return nil, err
			}
		}

		if quote.AskSize != "" {
			if q.AskSize, err = strconv.ParseInt(quote.AskSize, 10, 64); err != nil {
				log.Error().Err(err).Msg("error converting AskSize to int64")
				return nil, err
			}
		}

		if quote.Bid != "" {
			if q.Bid, err = strconv.ParseFloat(quote.Bid, 64); err != nil {
				log.Error().Err(err).Msg("error converting Bid to float64")
				return nil, err
			}
		}

		if quote.BidSize != "" {
			if q.BidSize, err = strconv.ParseInt(quote.BidSize, 10, 64); err != nil {
				log.Error().Err(err).Msg("error converting BidSize to int64")
				return nil, err
			}
		}

		if quote.Close != "" {
			if q.Close, err = strconv.ParseFloat(quote.Close, 64); err != nil {
				log.Error().Err(err).Msg("error converting Close to float64")
				return nil, err
			}
		}

		if quote.High != "" {
			if q.High, err = strconv.ParseFloat(quote.High, 64); err != nil {
				log.Error().Err(err).Msg("error converting High to float64")
				return nil, err
			}
		}

		if quote.Low != "" {
			if q.Low, err = strconv.ParseFloat(quote.Low, 64); err != nil {
				log.Error().Err(err).Msg("error converting Low to float64")
				return nil, err
			}
		}

		if quote.High52Week != "" {
			if q.High52Week, err = strconv.ParseFloat(quote.High52Week, 64); err != nil {
				log.Error().Err(err).Msg("error converting High52Week to float64")
				return nil, err
			}
		}

		if quote.Last != "" {
			if q.Last, err = strconv.ParseFloat(quote.Last, 64); err != nil {
				log.Error().Err(err).Msg("error converting Last to float64")
				return nil, err
			}
		}

		if quote.MinPrice != "" {
			if q.MinPrice, err = strconv.ParseFloat(quote.MinPrice, 64); err != nil {
				log.Error().Err(err).Msg("error converting MinPrice to float64")
				return nil, err
			}
		}

		if quote.MaxPrice != "" {
			if q.MaxPrice, err = strconv.ParseFloat(quote.MaxPrice, 64); err != nil {
				log.Error().Err(err).Msg("error converting MaxPrice to float64")
				return nil, err
			}
		}

		if quote.Low52Week != "" {
			if q.Low52Week, err = strconv.ParseFloat(quote.Low52Week, 64); err != nil {
				log.Error().Err(err).Msg("error converting Low52Week to float64")
				return nil, err
			}
		}

		if quote.NetChange != "" {
			if q.NetChange, err = strconv.ParseFloat(quote.NetChange, 64); err != nil {
				log.Error().Err(err).Msg("error converting NetChange to float64")
				return nil, err
			}
		}

		if quote.NetChangePct != "" {
			if q.NetChangePct, err = strconv.ParseFloat(quote.NetChangePct, 64); err != nil {
				log.Error().Err(err).Msg("error converting NetChangePct to float64")
				return nil, err
			}
		}

		if quote.Open != "" {
			if q.Open, err = strconv.ParseFloat(quote.Open, 64); err != nil {
				log.Error().Err(err).Msg("error converting Open to float64")
				return nil, err
			}
		}

		if quote.PreviousClose != "" {
			if q.PreviousClose, err = strconv.ParseFloat(quote.PreviousClose, 64); err != nil {
				log.Error().Err(err).Msg("error converting PreviousClose to float64")
				return nil, err
			}
		}

		if quote.VWAP != "" {
			if q.VWAP, err = strconv.ParseFloat(quote.VWAP, 64); err != nil {
				log.Error().Err(err).Msg("error converting VWAP to float64")
				return nil, err
			}
		}

		if quote.PreviousVolume != "" {
			if q.PreviousVolume, err = strconv.ParseInt(quote.PreviousVolume, 10, 64); err != nil {
				log.Error().Err(err).Msg("error converting PreviousVolume to int64")
				return nil, err
			}
		}

		if quote.High52WeekTimestamp != "" {
			if q.High52WeekTimestamp, err = time.Parse("2006-01-02T15:04:05Z", quote.High52WeekTimestamp); err != nil {
				log.Error().Err(err).Msg("error converting High52WeekTimestamp to time")
				return nil, err
			}
			q.High52WeekTimestamp = q.High52WeekTimestamp.In(nyc)
		}

		if quote.FirstNoticeDate != "" {
			if q.FirstNoticeDate, err = time.Parse("2006-01-02T15:04:05Z", quote.FirstNoticeDate); err != nil {
				log.Error().Err(err).Msg("error converting FirstNoticeDate to time")
				return nil, err
			}
			q.FirstNoticeDate = q.FirstNoticeDate.In(nyc)
		}

		if quote.LastTradingDate != "" {
			if q.LastTradingDate, err = time.Parse("2006-01-02T15:04:05Z", quote.LastTradingDate); err != nil {
				log.Error().Err(err).Msg("error converting LastTradingDate to time")
				return nil, err
			}
			q.LastTradingDate = q.LastTradingDate.In(nyc)
		}

		if quote.Low52WeekTimestamp != "" {
			if q.Low52WeekTimestamp, err = time.Parse("2006-01-02T15:04:05Z", quote.Low52WeekTimestamp); err != nil {
				log.Error().Err(err).Msg("error converting Low52WeekTimestamp to time")
				return nil, err
			}
			q.Low52WeekTimestamp = q.Low52WeekTimestamp.In(nyc)
		}

		if quote.TradeTime != "" {
			if q.TradeTime, err = time.Parse("2006-01-02T15:04:05Z", quote.TradeTime); err != nil {
				log.Error().Err(err).Msg("error converting TradeTime to time")
				return nil, err
			}
			q.TradeTime = q.TradeTime.In(nyc)
		}

		res[idx] = q
	}

	return res, nil
}

// BarInterval represents the interval for bar aggregation
type BarInterval string

const (
	INTERVAL_1_MIN   BarInterval = "1"
	INTERVAL_5_MIN   BarInterval = "5"
	INTERVAL_15_MIN  BarInterval = "15"
	INTERVAL_30_MIN  BarInterval = "30"
	INTERVAL_60_MIN  BarInterval = "60"
	INTERVAL_DAILY   BarInterval = "Daily"
)

// BarUnit represents the unit of time for bar intervals
type BarUnit string

const (
	UNIT_MINUTE  BarUnit = "Minute"
	UNIT_DAILY   BarUnit = "Daily"
	UNIT_WEEKLY  BarUnit = "Weekly"
	UNIT_MONTHLY BarUnit = "Monthly"
)

// SessionTemplate represents US equity session templates
type SessionTemplate string

const (
	SESSION_DEFAULT       SessionTemplate = "Default"
	SESSION_USEQ_PRE      SessionTemplate = "USEQPre"
	SESSION_USEQ_POST     SessionTemplate = "USEQPost"
	SESSION_USEQ_PRE_POST SessionTemplate = "USEQPreAndPost"
	SESSION_USEQ_24HOUR   SessionTemplate = "USEQ24Hour"
)

// BarStatus represents the status of a bar
type BarStatus string

const (
	BAR_STATUS_OPEN   BarStatus = "Open"
	BAR_STATUS_CLOSED BarStatus = "Closed"
)

// GetBarsRequest contains parameters for requesting historical bars
type GetBarsRequest struct {
	Symbol          string
	Interval        BarInterval // 1, 5, 15, 30, 60, or "Daily"
	Unit            BarUnit     // "Minute", "Daily", "Weekly", "Monthly"
	BarsBack        *int        // Number of bars back (mutually exclusive with FirstDate)
	FirstDate       *time.Time  // First date to fetch from (mutually exclusive with BarsBack)
	LastDate        *time.Time  // Last date (defaults to current time)
	SessionTemplate SessionTemplate
}

// tsBar represents the raw TradeStation API bar response
type tsBar struct {
	High            string
	Low             string
	Open            string
	Close           string
	TimeStamp       string
	TotalVolume     string
	DownTicks       int64
	DownVolume      int64
	OpenInterest    string
	IsRealtime      bool
	IsEndOfHistory  bool
	TotalTicks      int64
	UnchangedTicks  int64
	UnchangedVolume int64
	UpTicks         int64
	UpVolume        int64
	Epoch           int64
	BarStatus       string
}

// barsResponse represents the response from the barcharts endpoint
type barsResponse struct {
	Bars []*tsBar
}

// Bar represents a processed historical bar
type Bar struct {
	High            float64
	Low             float64
	Open            float64
	Close           float64
	TimeStamp       time.Time
	TotalVolume     int64
	DownTicks       int64
	DownVolume      int64
	OpenInterest    int64
	IsRealtime      bool
	IsEndOfHistory  bool
	TotalTicks      int64
	UnchangedTicks  int64
	UnchangedVolume int64
	UpTicks         int64
	UpVolume        int64
	Epoch           int64
	BarStatus       BarStatus
}

// GetBarsRaw retrieves raw bar data from TradeStation API
func (api *API) GetBarsRaw(req GetBarsRequest) ([]byte, error) {
	api.CheckAuth()

	// Build URL with path parameter
	url := fmt.Sprintf("/marketdata/barcharts/%s", req.Symbol)

	// Build query parameters
	params := make([]string, 0)

	// Set default unit if not specified
	if req.Unit == "" {
		req.Unit = UNIT_DAILY // Default to Daily
	}

	// Interval handling
	if req.Interval != "" {
		params = append(params, fmt.Sprintf("interval=%s", string(req.Interval)))
	} else if req.Unit == UNIT_MINUTE {
		params = append(params, "interval=1")
	} else {
		params = append(params, "interval=1")
	}

	params = append(params, fmt.Sprintf("unit=%s", string(req.Unit)))

	// BarsBack and FirstDate are mutually exclusive
	if req.BarsBack != nil {
		params = append(params, fmt.Sprintf("barsback=%d", *req.BarsBack))
	} else if req.FirstDate != nil {
		params = append(params, fmt.Sprintf("firstdate=%s", req.FirstDate.Format("2006-01-02T15:04:05Z")))
	}

	if req.LastDate != nil {
		params = append(params, fmt.Sprintf("lastdate=%s", req.LastDate.Format("2006-01-02T15:04:05Z")))
	}

	if req.SessionTemplate != "" {
		params = append(params, fmt.Sprintf("sessiontemplate=%s", string(req.SessionTemplate)))
	}

	if len(params) > 0 {
		url += "?" + strings.Join(params, "&")
	}

	// Make request and return raw response
	resp, err := api.client.R().Get(url)
	if err != nil {
		log.Error().Err(err).Str("Symbol", req.Symbol).Msg("bar request failed")
		return nil, err
	}

	if resp.StatusCode() >= 400 {
		log.Error().Int("StatusCode", resp.StatusCode()).Str("Symbol", req.Symbol).Str("URL", url).Msg("invalid response from /marketdata/barcharts")
		return nil, fmt.Errorf("%s %d", string(resp.Body()), resp.StatusCode())
	}

	// Return raw response body (TradeStation format: {"Bars": [...]})
	return resp.Body(), nil
}

// GetBars retrieves historical bars for a symbol
func (api *API) GetBars(req GetBarsRequest) ([]*Bar, error) {
	api.CheckAuth()
	nyc, err := time.LoadLocation("America/New_York")
	if err != nil {
		log.Error().Err(err).Msg("cannot load America/New_York timezone")
		return nil, err
	}

	// Build URL with path parameter
	url := fmt.Sprintf("/marketdata/barcharts/%s", req.Symbol)

	// Build query parameters
	params := make([]string, 0)

	// Set default unit if not specified
	if req.Unit == "" {
		req.Unit = UNIT_DAILY // Default to Daily
	}

	// Interval handling:
	// - For Minute bars, interval is required (number of minutes: 1, 5, 15, 30, 60, etc.)
	// - For Daily/Weekly/Monthly bars, interval defaults to "1" if not specified
	// - According to API docs, for non-minute units, interval must be 1
	if req.Interval != "" {
		params = append(params, fmt.Sprintf("interval=%s", string(req.Interval)))
	} else if req.Unit == UNIT_MINUTE {
		// For minute bars, default to 1 minute if not specified
		params = append(params, "interval=1")
	} else {
		// For Daily/Weekly/Monthly, interval defaults to 1
		params = append(params, "interval=1")
	}

	params = append(params, fmt.Sprintf("unit=%s", string(req.Unit)))

	// BarsBack and FirstDate are mutually exclusive
	if req.BarsBack != nil {
		params = append(params, fmt.Sprintf("barsback=%d", *req.BarsBack))
	} else if req.FirstDate != nil {
		params = append(params, fmt.Sprintf("firstdate=%s", req.FirstDate.Format("2006-01-02T15:04:05Z")))
	}

	if req.LastDate != nil {
		params = append(params, fmt.Sprintf("lastdate=%s", req.LastDate.Format("2006-01-02T15:04:05Z")))
	}

	if req.SessionTemplate != "" {
		params = append(params, fmt.Sprintf("sessiontemplate=%s", string(req.SessionTemplate)))
	}

	if len(params) > 0 {
		url += "?" + strings.Join(params, "&")
	}

	// Make request
	barsResp := barsResponse{
		Bars: make([]*tsBar, 0),
	}

	resp, err := api.client.R().
		SetResult(&barsResp).
		Get(url)
	if err != nil {
		log.Error().Err(err).Str("Symbol", req.Symbol).Msg("bar request failed")
		return nil, err
	}

	if resp.StatusCode() >= 400 {
		log.Error().Int("StatusCode", resp.StatusCode()).Str("Symbol", req.Symbol).Str("URL", url).Msg("invalid response from /marketdata/barcharts")
		return nil, fmt.Errorf("%s %d", string(resp.Body()), resp.StatusCode())
	}

	// Convert tsBar to Bar
	res := make([]*Bar, len(barsResp.Bars))
	for idx, tsBar := range barsResp.Bars {
		bar := &Bar{
			DownTicks:       tsBar.DownTicks,
			DownVolume:      tsBar.DownVolume,
			IsRealtime:      tsBar.IsRealtime,
			IsEndOfHistory:  tsBar.IsEndOfHistory,
			TotalTicks:      tsBar.TotalTicks,
			UnchangedTicks:  tsBar.UnchangedTicks,
			UnchangedVolume: tsBar.UnchangedVolume,
			UpTicks:         tsBar.UpTicks,
			UpVolume:        tsBar.UpVolume,
			Epoch:           tsBar.Epoch,
		}

		// Parse High
		if tsBar.High != "" {
			if bar.High, err = strconv.ParseFloat(tsBar.High, 64); err != nil {
				log.Error().Err(err).Msg("error converting High to float64")
				return nil, err
			}
		}

		// Parse Low
		if tsBar.Low != "" {
			if bar.Low, err = strconv.ParseFloat(tsBar.Low, 64); err != nil {
				log.Error().Err(err).Msg("error converting Low to float64")
				return nil, err
			}
		}

		// Parse Open
		if tsBar.Open != "" {
			if bar.Open, err = strconv.ParseFloat(tsBar.Open, 64); err != nil {
				log.Error().Err(err).Msg("error converting Open to float64")
				return nil, err
			}
		}

		// Parse Close
		if tsBar.Close != "" {
			if bar.Close, err = strconv.ParseFloat(tsBar.Close, 64); err != nil {
				log.Error().Err(err).Msg("error converting Close to float64")
				return nil, err
			}
		}

		// Parse TotalVolume
		if tsBar.TotalVolume != "" {
			if bar.TotalVolume, err = strconv.ParseInt(tsBar.TotalVolume, 10, 64); err != nil {
				log.Error().Err(err).Msg("error converting TotalVolume to int64")
				return nil, err
			}
		}

		// Parse OpenInterest
		if tsBar.OpenInterest != "" {
			if bar.OpenInterest, err = strconv.ParseInt(tsBar.OpenInterest, 10, 64); err != nil {
				log.Error().Err(err).Msg("error converting OpenInterest to int64")
				return nil, err
			}
		}

		// Parse TimeStamp
		if tsBar.TimeStamp != "" {
			if bar.TimeStamp, err = time.Parse("2006-01-02T15:04:05Z", tsBar.TimeStamp); err != nil {
				log.Error().Err(err).Str("TimeStamp", tsBar.TimeStamp).Msg("error converting TimeStamp to time")
				return nil, err
			}
			bar.TimeStamp = bar.TimeStamp.In(nyc)
		}

		// Parse BarStatus
		if tsBar.BarStatus != "" {
			bar.BarStatus = BarStatus(tsBar.BarStatus)
		}

		res[idx] = bar
	}

	return res, nil
}

// ValidateAndFilterBars validates and filters bar data for integrity.
// It removes bars with invalid timestamps, handles missing OHLC values,
// and ensures all returned bars have valid data suitable for charting.
// Returns a filtered slice of valid bars and the number of bars that were filtered out.
func ValidateAndFilterBars(bars []*Bar) ([]*Bar, int) {
	if len(bars) == 0 {
		return bars, 0
	}

	validBars := make([]*Bar, 0, len(bars))
	var lastValidClose float64
	filteredCount := 0

	for _, bar := range bars {
		// Check for valid timestamp (must not be zero time)
		if bar.TimeStamp.IsZero() {
			log.Warn().
				Float64("Open", bar.Open).
				Float64("High", bar.High).
				Float64("Low", bar.Low).
				Float64("Close", bar.Close).
				Msg("skipping bar with invalid timestamp (zero time)")
			filteredCount++
			continue
		}

		// Check if bar has any valid OHLC data
		hasValidOHLC := bar.Open > 0 || bar.High > 0 || bar.Low > 0 || bar.Close > 0

		if !hasValidOHLC {
			// If no valid OHLC and we have a lastValidClose, use it for all values
			if lastValidClose > 0 {
				bar.Open = lastValidClose
				bar.High = lastValidClose
				bar.Low = lastValidClose
				bar.Close = lastValidClose
				validBars = append(validBars, bar)
				// Don't update lastValidClose since we're using a placeholder
			} else {
				// No valid OHLC and no previous close to use - skip this bar
				log.Warn().
					Time("TimeStamp", bar.TimeStamp).
					Msg("skipping bar with all-zero/null OHLC values and no previous valid close")
				filteredCount++
				continue
			}
		} else {
			// Bar has at least one valid OHLC value
			// Fill in missing values with lastValidClose if available
			if bar.Open == 0 && lastValidClose > 0 {
				bar.Open = lastValidClose
			}
			if bar.High == 0 && lastValidClose > 0 {
				bar.High = lastValidClose
			}
			if bar.Low == 0 && lastValidClose > 0 {
				bar.Low = lastValidClose
			}
			if bar.Close == 0 && lastValidClose > 0 {
				bar.Close = lastValidClose
			}

			// Update lastValidClose if we have a valid close
			if bar.Close > 0 {
				lastValidClose = bar.Close
			} else if bar.High > 0 {
				// Fallback to high if close is missing
				lastValidClose = bar.High
			} else if bar.Low > 0 {
				// Fallback to low if both close and high are missing
				lastValidClose = bar.Low
			} else if bar.Open > 0 {
				// Fallback to open if only open is available
				lastValidClose = bar.Open
			}

			validBars = append(validBars, bar)
		}
	}

	if filteredCount > 0 {
		log.Info().
			Int("total_bars", len(bars)).
			Int("valid_bars", len(validBars)).
			Int("filtered_bars", filteredCount).
			Msg("bar validation completed")
	}

	return validBars, filteredCount
}

// GetDailyBars is a convenience method to get daily bars
func (api *API) GetDailyBars(symbol string, barsBack int, startDate *time.Time) ([]*Bar, error) {
	req := GetBarsRequest{
		Symbol:   symbol,
		Interval: INTERVAL_DAILY,
		Unit:     UNIT_DAILY,
	}
	if startDate != nil {
		req.FirstDate = startDate
	} else {
		req.BarsBack = &barsBack
	}
	return api.GetBars(req)
}

// GetIntradayBars is a convenience method to get intraday bars
func (api *API) GetIntradayBars(symbol string, interval BarInterval, barsBack int) ([]*Bar, error) {
	req := GetBarsRequest{
		Symbol:   symbol,
		Interval: interval,
		Unit:     UNIT_MINUTE,
		BarsBack: &barsBack,
	}
	return api.GetBars(req)
}

// Symbol represents symbol information
type PriceFormat struct {
	Format         string `json:"Format"`
	Decimals       string `json:"Decimals"`
	Fraction       string `json:"Fraction"`
	SubFraction    string `json:"SubFraction"`
	IncrementStyle string `json:"IncrementStyle"`
	Increment      string `json:"Increment"`
	PointValue     string `json:"PointValue"`
}

type QuantityFormat struct {
	Format                string `json:"Format"`
	Decimals              string `json:"Decimals"`
	IncrementStyle        string `json:"IncrementStyle"`
	Increment             string `json:"Increment"`
	MinimumTradeQuantity  string `json:"MinimumTradeQuantity"`
}

type Symbol struct {
	Symbol         string          `json:"Symbol"`
	Description    string          `json:"Description"`
	Exchange       string          `json:"Exchange"`
	Category       string          `json:"Category,omitempty"`
	SubCategory    string          `json:"SubCategory,omitempty"`
	AssetType      string          `json:"AssetType"`
	Country        string          `json:"Country"`
	Currency       string          `json:"Currency"`
	Root           string          `json:"Root"`
	Underlying     string          `json:"Underlying,omitempty"`
	FutureType     string          `json:"FutureType,omitempty"`
	PriceFormat    *PriceFormat    `json:"PriceFormat"`
	QuantityFormat *QuantityFormat `json:"QuantityFormat"`
	RawData        map[string]interface{} `json:"-"` // Store raw data for additional fields
}

// GetSymbolsRaw retrieves raw symbol information from TradeStation API
func (api *API) GetSymbolsRaw(symbols []string) ([]byte, error) {
	api.CheckAuth()

	limit := 100
	var allSymbols []map[string]interface{}
	var allErrors []interface{}

	for ii := 0; ii < len(symbols); ii += limit {
		batch := symbols[ii:min(ii+limit, len(symbols))]

		resp, err := api.client.R().
			Get(fmt.Sprintf("/marketdata/symbols/%s", strings.Join(batch, ",")))
		if err != nil {
			log.Error().Err(err).Msg("symbols request failed")
			return nil, err
		}
		if resp.StatusCode() >= 400 {
			log.Error().Int("StatusCode", resp.StatusCode()).Strs("Symbols", batch).Msg("invalid response from /marketdata/symbols")
			return nil, fmt.Errorf("%s %d", string(resp.Body()), resp.StatusCode())
		}

		var rawResp map[string]interface{}
		if err := json.Unmarshal(resp.Body(), &rawResp); err != nil {
			log.Error().Err(err).Str("body", string(resp.Body())).Msg("failed to unmarshal symbols response")
			return nil, fmt.Errorf("failed to unmarshal symbols response: %w", err)
		}

		// Extract Symbols array
		if symbolsArray, ok := rawResp["Symbols"].([]interface{}); ok {
			for _, item := range symbolsArray {
				if itemMap, ok := item.(map[string]interface{}); ok {
					allSymbols = append(allSymbols, itemMap)
				}
			}
		}

		// Extract Errors array
		if errorsArray, ok := rawResp["Errors"].([]interface{}); ok {
			allErrors = append(allErrors, errorsArray...)
		}
	}

	// Return in TradeStation format
	response := map[string]interface{}{
		"Symbols": allSymbols,
		"Errors":  allErrors,
	}

	return json.Marshal(response)
}

// GetSymbols retrieves symbol information for the given symbols
func (api *API) GetSymbols(symbols []string) ([]*Symbol, error) {
	api.CheckAuth()

	limit := 100
	mySymbols := make([]*Symbol, 0, len(symbols))

	for ii := 0; ii < len(symbols); ii += limit {
		batch := symbols[ii:min(ii+limit, len(symbols))]

		// TradeStation API returns symbol info - handle both array and object responses
		resp, err := api.client.R().
			Get(fmt.Sprintf("/marketdata/symbols/%s", strings.Join(batch, ",")))
		if err != nil {
			log.Error().Err(err).Msg("symbols request failed")
			return nil, err
		}
		if resp.StatusCode() >= 400 {
			log.Error().Int("StatusCode", resp.StatusCode()).Strs("Symbols", batch).Msg("invalid response from /marketdata/symbols")
			return nil, fmt.Errorf("%s %d", string(resp.Body()), resp.StatusCode())
		}
		
		// Debug: log raw response for first batch only
		if ii == 0 {
			log.Debug().Str("raw_response", string(resp.Body())).Msg("raw symbols API response")
		}

		// Parse response body - could be an array or an object
		var symbolsResp []map[string]interface{}
		var rawResp map[string]interface{}
		
		// Try to unmarshal as object first (TradeStation returns {"Symbols": [...], "Errors": []})
		if err := json.Unmarshal(resp.Body(), &rawResp); err != nil {
			log.Error().Err(err).Str("body", string(resp.Body())).Msg("failed to unmarshal symbols response as object")
			return nil, fmt.Errorf("failed to unmarshal symbols response: %w", err)
		}
		
		// Check if the object contains a "Symbols" array (TradeStation format)
		if symbolsArray, ok := rawResp["Symbols"].([]interface{}); ok {
			symbolsResp = make([]map[string]interface{}, len(symbolsArray))
			for i, item := range symbolsArray {
				if itemMap, ok := item.(map[string]interface{}); ok {
					symbolsResp[i] = itemMap
				}
			}
		} else {
			// Fallback: try as array directly
			if err := json.Unmarshal(resp.Body(), &symbolsResp); err == nil && len(symbolsResp) > 0 {
				// Successfully parsed as array
			} else {
				// If it's a single object, convert it to an array
				if _, ok := rawResp["Symbol"].(string); ok || len(rawResp) > 0 {
					symbolsResp = []map[string]interface{}{rawResp}
				} else {
					log.Error().Interface("response", rawResp).Msg("unexpected symbols response format")
					return nil, fmt.Errorf("unexpected symbols response format")
				}
			}
		}

		// Convert response to Symbol structs
		for _, symData := range symbolsResp {
			if symData == nil {
				continue
			}
			
			// Debug: log first symbol data structure
			if len(mySymbols) == 0 {
				log.Debug().Interface("symbol_data", symData).Msg("parsing symbol data")
				log.Debug().Strs("keys", getMapKeys(symData)).Msg("symbol data keys")
			}
			
			sym := &Symbol{}
			
			// Basic fields
			if val, ok := symData["Symbol"].(string); ok {
				sym.Symbol = val
			}
			if val, ok := symData["Description"].(string); ok {
				sym.Description = val
			}
			if val, ok := symData["Exchange"].(string); ok {
				sym.Exchange = val
			}
			if val, ok := symData["Category"].(string); ok {
				sym.Category = val
			}
			if val, ok := symData["SubCategory"].(string); ok {
				sym.SubCategory = val
			}
			
			// Additional fields from TradeStation API - use helper to convert interface{} to string
			if val := getStringValue(symData, "AssetType"); val != "" {
				sym.AssetType = val
			}
			if val := getStringValue(symData, "Country"); val != "" {
				sym.Country = val
			}
			if val := getStringValue(symData, "Currency"); val != "" {
				sym.Currency = val
			}
			if val := getStringValue(symData, "Root"); val != "" {
				sym.Root = val
			}
			if val, ok := symData["Underlying"].(string); ok {
				sym.Underlying = val
			}
			if val, ok := symData["FutureType"].(string); ok {
				sym.FutureType = val
			}
			
			// Parse PriceFormat
			if priceFormatData, ok := symData["PriceFormat"].(map[string]interface{}); ok {
				sym.PriceFormat = &PriceFormat{}
				sym.PriceFormat.Format = getStringValue(priceFormatData, "Format")
				sym.PriceFormat.Decimals = getStringValue(priceFormatData, "Decimals")
				sym.PriceFormat.Fraction = getStringValue(priceFormatData, "Fraction")
				sym.PriceFormat.SubFraction = getStringValue(priceFormatData, "SubFraction")
				sym.PriceFormat.IncrementStyle = getStringValue(priceFormatData, "IncrementStyle")
				sym.PriceFormat.Increment = getStringValue(priceFormatData, "Increment")
				sym.PriceFormat.PointValue = getStringValue(priceFormatData, "PointValue")
			}
			
			// Parse QuantityFormat
			if qtyFormatData, ok := symData["QuantityFormat"].(map[string]interface{}); ok {
				sym.QuantityFormat = &QuantityFormat{}
				sym.QuantityFormat.Format = getStringValue(qtyFormatData, "Format")
				sym.QuantityFormat.Decimals = getStringValue(qtyFormatData, "Decimals")
				sym.QuantityFormat.IncrementStyle = getStringValue(qtyFormatData, "IncrementStyle")
				sym.QuantityFormat.Increment = getStringValue(qtyFormatData, "Increment")
				sym.QuantityFormat.MinimumTradeQuantity = getStringValue(qtyFormatData, "MinimumTradeQuantity")
			}
			
			// Store raw data for any additional fields
			sym.RawData = symData
			
			// Debug: log final struct and test JSON encoding for first symbol
			if len(mySymbols) == 0 {
				testJSON, _ := json.Marshal(sym)
				log.Debug().
					Str("Symbol", sym.Symbol).
					Str("AssetType", sym.AssetType).
					Str("Country", sym.Country).
					Str("Currency", sym.Currency).
					Str("Root", sym.Root).
					Interface("PriceFormat", sym.PriceFormat).
					Interface("QuantityFormat", sym.QuantityFormat).
					Str("test_json", string(testJSON)).
					Msg("final symbol struct before encoding")
			}
			
			mySymbols = append(mySymbols, sym)
		}
	}

	return mySymbols, nil
}

// Helper function to get map keys for debugging
func getMapKeys(m map[string]interface{}) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}

// Helper function to safely extract string value from map
func getStringValue(m map[string]interface{}, key string) string {
	val, ok := m[key]
	if !ok {
		return ""
	}
	if str, ok := val.(string); ok {
		return str
	}
	// Try to convert other types to string
	return fmt.Sprintf("%v", val)
}

// OptionExpiration represents an option expiration date
type OptionExpiration struct {
	ExpirationDate time.Time
}

// GetOptionExpirations retrieves available expiration dates for an underlying symbol
func (api *API) GetOptionExpirations(underlying string) ([]*OptionExpiration, error) {
	api.CheckAuth()
	nyc, err := time.LoadLocation("America/New_York")
	if err != nil {
		log.Error().Err(err).Msg("cannot load America/New_York timezone")
		return nil, err
	}

	// TradeStation returns an array of expiration date strings
	var expirationsResp []string
	resp, err := api.client.R().
		SetResult(&expirationsResp).
		Get(fmt.Sprintf("/marketdata/options/expirations/%s", underlying))
	if err != nil {
		log.Error().Err(err).Str("Underlying", underlying).Msg("option expirations request failed")
		return nil, err
	}
	if resp.StatusCode() >= 400 {
		log.Error().Int("StatusCode", resp.StatusCode()).Str("Underlying", underlying).Msg("invalid response from /marketdata/options/expirations")
		return nil, fmt.Errorf("%s %d", string(resp.Body()), resp.StatusCode())
	}

	// Convert expiration date strings to OptionExpiration structs
	expirations := make([]*OptionExpiration, 0, len(expirationsResp))
	for _, expStr := range expirationsResp {
		exp := &OptionExpiration{}
		// Parse expiration date (usually in format "2024-01-19" or ISO 8601)
		parsed, err := time.Parse("2006-01-02", expStr)
		if err != nil {
			// Try ISO 8601 format
			parsed, err = time.Parse("2006-01-02T15:04:05Z", expStr)
			if err != nil {
				log.Warn().Str("Expiration", expStr).Msg("could not parse expiration date")
				continue
			}
		}
		exp.ExpirationDate = parsed.In(nyc)
		expirations = append(expirations, exp)
	}

	return expirations, nil
}

// OptionStrike represents an option strike price
type OptionStrike struct {
	StrikePrice float64
}

// GetOptionStrikes retrieves available strike prices for an underlying symbol
func (api *API) GetOptionStrikes(underlying string) ([]*OptionStrike, error) {
	api.CheckAuth()

	// TradeStation returns an array of strike price numbers (as strings or numbers)
	var strikesResp []interface{}
	resp, err := api.client.R().
		SetResult(&strikesResp).
		Get(fmt.Sprintf("/marketdata/options/strikes/%s", underlying))
	if err != nil {
		log.Error().Err(err).Str("Underlying", underlying).Msg("option strikes request failed")
		return nil, err
	}
	if resp.StatusCode() >= 400 {
		log.Error().Int("StatusCode", resp.StatusCode()).Str("Underlying", underlying).Msg("invalid response from /marketdata/options/strikes")
		return nil, fmt.Errorf("%s %d", string(resp.Body()), resp.StatusCode())
	}

	// Convert strike prices to OptionStrike structs
	strikes := make([]*OptionStrike, 0, len(strikesResp))
	for _, strikeVal := range strikesResp {
		strike := &OptionStrike{}
		switch v := strikeVal.(type) {
		case string:
			if strikePrice, err := strconv.ParseFloat(v, 64); err == nil {
				strike.StrikePrice = strikePrice
			} else {
				log.Warn().Interface("Strike", strikeVal).Msg("could not parse strike price")
				continue
			}
		case float64:
			strike.StrikePrice = v
		case int:
			strike.StrikePrice = float64(v)
		default:
			log.Warn().Interface("Strike", strikeVal).Msg("unexpected strike price type")
			continue
		}
		strikes = append(strikes, strike)
	}

	return strikes, nil
}

// OptionSpreadType represents an available option spread type
type OptionSpreadType struct {
	SpreadType     string
	Description    string
	NumLegs        int
	MaxExpirations int
}

// GetOptionSpreadTypes retrieves available option spread types
func (api *API) GetOptionSpreadTypes() ([]*OptionSpreadType, error) {
	api.CheckAuth()

	// TradeStation returns an array of spread type objects
	var spreadTypesResp []map[string]interface{}
	resp, err := api.client.R().
		SetResult(&spreadTypesResp).
		Get("/marketdata/options/spreadtypes")
	if err != nil {
		log.Error().Err(err).Msg("option spread types request failed")
		return nil, err
	}
	if resp.StatusCode() >= 400 {
		log.Error().Int("StatusCode", resp.StatusCode()).Msg("invalid response from /marketdata/options/spreadtypes")
		return nil, fmt.Errorf("%s %d", string(resp.Body()), resp.StatusCode())
	}

	// Convert response to OptionSpreadType structs
	spreadTypes := make([]*OptionSpreadType, 0, len(spreadTypesResp))
	for _, stData := range spreadTypesResp {
		st := &OptionSpreadType{}
		if val, ok := stData["SpreadType"].(string); ok {
			st.SpreadType = val
		}
		if val, ok := stData["Description"].(string); ok {
			st.Description = val
		}
		if val, ok := stData["NumLegs"].(float64); ok {
			st.NumLegs = int(val)
		} else if val, ok := stData["NumLegs"].(int); ok {
			st.NumLegs = val
		}
		if val, ok := stData["MaxExpirations"].(float64); ok {
			st.MaxExpirations = int(val)
		} else if val, ok := stData["MaxExpirations"].(int); ok {
			st.MaxExpirations = val
		}
		spreadTypes = append(spreadTypes, st)
	}

	return spreadTypes, nil
}

// GetOptionExpirationsRaw returns the raw TradeStation API response for option expirations
func (api *API) GetOptionExpirationsRaw(underlying string) ([]byte, error) {
	api.CheckAuth()
	resp, err := api.client.R().Get(fmt.Sprintf("/marketdata/options/expirations/%s", underlying))
	if err != nil {
		log.Error().Err(err).Str("Underlying", underlying).Msg("option expirations request failed")
		return nil, err
	}
	if resp.StatusCode() >= 400 {
		log.Error().Int("StatusCode", resp.StatusCode()).Str("Underlying", underlying).Msg("invalid response from /marketdata/options/expirations")
		return nil, fmt.Errorf("%s %d", string(resp.Body()), resp.StatusCode())
	}
	return resp.Body(), nil
}

// GetOptionStrikesRaw returns the raw TradeStation API response for option strikes
func (api *API) GetOptionStrikesRaw(underlying string) ([]byte, error) {
	api.CheckAuth()
	resp, err := api.client.R().Get(fmt.Sprintf("/marketdata/options/strikes/%s", underlying))
	if err != nil {
		log.Error().Err(err).Str("Underlying", underlying).Msg("option strikes request failed")
		return nil, err
	}
	if resp.StatusCode() >= 400 {
		log.Error().Int("StatusCode", resp.StatusCode()).Str("Underlying", underlying).Msg("invalid response from /marketdata/options/strikes")
		return nil, fmt.Errorf("%s %d", string(resp.Body()), resp.StatusCode())
	}
	return resp.Body(), nil
}

// GetOptionSpreadTypesRaw returns the raw TradeStation API response for option spread types
func (api *API) GetOptionSpreadTypesRaw() ([]byte, error) {
	api.CheckAuth()
	resp, err := api.client.R().Get("/marketdata/options/spreadtypes")
	if err != nil {
		log.Error().Err(err).Msg("option spread types request failed")
		return nil, err
	}
	if resp.StatusCode() >= 400 {
		log.Error().Int("StatusCode", resp.StatusCode()).Msg("invalid response from /marketdata/options/spreadtypes")
		return nil, fmt.Errorf("%s %d", string(resp.Body()), resp.StatusCode())
	}
	return resp.Body(), nil
}
