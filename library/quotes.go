package tradestation

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
)

// QuoteService manages streaming quotes from TradeStation
type QuoteService struct {
	client    *Client
	quotes    map[string]*QuoteData
	quotesMu  sync.RWMutex
	streams   map[string]context.CancelFunc
	streamsMu sync.Mutex
}

// QuoteData holds the latest quote information for a symbol
type QuoteData struct {
	Symbol      string    `json:"symbol"`
	Last        float64   `json:"last"`
	Bid         float64   `json:"bid"`
	Ask         float64   `json:"ask"`
	Volume      int64     `json:"volume"`
	LastUpdated time.Time `json:"last_updated"`
}

// NewQuoteService creates a new quote service
func NewQuoteService(client *Client) *QuoteService {
	return &QuoteService{
		client:  client,
		quotes:  make(map[string]*QuoteData),
		streams: make(map[string]context.CancelFunc),
	}
}

// Subscribe starts streaming quotes for the given symbols
func (qs *QuoteService) Subscribe(ctx context.Context, symbols []string) error {
	qs.streamsMu.Lock()
	defer qs.streamsMu.Unlock()

	// Unsubscribe from symbols we no longer need
	for symbol, cancel := range qs.streams {
		found := false
		for _, s := range symbols {
			if strings.EqualFold(s, symbol) {
				found = true
				break
			}
		}
		if !found {
			cancel()
			delete(qs.streams, symbol)
		}
	}

	// Subscribe to new symbols
	for _, symbol := range symbols {
		symbol = strings.ToUpper(symbol)
		if _, exists := qs.streams[symbol]; exists {
			continue // Already subscribed
		}

		streamCtx, cancel := context.WithCancel(ctx)
		qs.streams[symbol] = cancel

		go qs.streamQuote(streamCtx, symbol)
	}

	return nil
}

// streamQuote maintains a streaming connection for a single symbol
func (qs *QuoteService) streamQuote(ctx context.Context, symbol string) {
	// Get access token from client
	// We need to ensure auth is checked - this will be done via the client's API
	// For now, we'll get the token through a method we need to add to Client
	token := qs.getAccessToken()
	if token == "" {
		logrus.Warnf("quote service: not authenticated, cannot stream quotes for %s", symbol)
		return
	}

	// Get base URL from viper (same way API does)
	baseURL := viper.GetString("sim")
	if viper.GetString("mode") == "live" {
		baseURL = viper.GetString("live")
	}
	if baseURL == "" {
		baseURL = "https://sim.api.tradestation.com/v3"
	}

	streamURL := fmt.Sprintf("%s/marketdata/stream/quotes/%s", baseURL, symbol)
	
	logrus.Infof("quote service: starting stream for %s", symbol)

	for {
		select {
		case <-ctx.Done():
			logrus.Infof("quote service: stopping stream for %s", symbol)
			return
		default:
			// Refresh token in case it expired
			token = qs.getAccessToken()
			if token == "" {
				logrus.Warnf("quote service: lost authentication for %s, retrying in 5s", symbol)
				select {
				case <-ctx.Done():
					return
				case <-time.After(5 * time.Second):
					continue
				}
			}
			if err := qs.connectAndStream(ctx, streamURL, symbol, token); err != nil {
				logrus.Warnf("quote service: stream error for %s: %v, retrying in 5s", symbol, err)
				select {
				case <-ctx.Done():
					return
				case <-time.After(5 * time.Second):
					// Retry
				}
			}
		}
	}
}

// connectAndStream establishes the HTTP stream connection
func (qs *QuoteService) connectAndStream(ctx context.Context, url, symbol, token string) error {
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", token))
	req.Header.Set("Accept", "application/json")

	client := &http.Client{
		Timeout: 0, // No timeout for streaming
	}

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status: %d", resp.StatusCode)
	}

	logrus.Infof("quote service: connected to stream for %s", symbol)
	scanner := bufio.NewScanner(resp.Body)
	for scanner.Scan() {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		// TradeStation streams JSON with numeric fields as strings
		// Unmarshal into a map to handle case variations, then convert
		var rawData map[string]interface{}
		if err := json.Unmarshal([]byte(line), &rawData); err != nil {
			logrus.Warnf("quote service: failed to parse quote for %s: %v", symbol, err)
			continue
		}

		// Helper to get value from map (case-insensitive)
		getValue := func(key string) interface{} {
			for k, v := range rawData {
				if strings.EqualFold(k, key) {
					return v
				}
			}
			return nil
		}

		// Convert fields to proper types
		quote := &Quote{}
		
		if symbolVal := getValue("Symbol"); symbolVal != nil {
			if s, ok := symbolVal.(string); ok {
				quote.Symbol = s
			}
		}
		if quote.Symbol == "" {
			quote.Symbol = symbol // Fallback to the symbol from URL
		}

		if lastVal := getValue("Last"); lastVal != nil {
			switch v := lastVal.(type) {
			case string:
				if last, err := strconv.ParseFloat(v, 64); err == nil {
					quote.Last = last
				}
			case float64:
				quote.Last = v
			}
		}
		if bidVal := getValue("Bid"); bidVal != nil {
			switch v := bidVal.(type) {
			case string:
				if bid, err := strconv.ParseFloat(v, 64); err == nil {
					quote.Bid = bid
				}
			case float64:
				quote.Bid = v
			}
		}
		if askVal := getValue("Ask"); askVal != nil {
			switch v := askVal.(type) {
			case string:
				if ask, err := strconv.ParseFloat(v, 64); err == nil {
					quote.Ask = ask
				}
			case float64:
				quote.Ask = v
			}
		}
		if volumeVal := getValue("Volume"); volumeVal != nil {
			switch v := volumeVal.(type) {
			case string:
				if volume, err := strconv.ParseInt(v, 10, 64); err == nil {
					quote.Volume = volume
				}
			case float64:
				quote.Volume = int64(v)
			}
		}

		qs.updateQuote(symbol, quote)
		// Only log updates if we got meaningful data
		if quote.Last > 0 || quote.Bid > 0 || quote.Ask > 0 {
			logrus.Debugf("quote service: updated quote for %s: Last=%.2f, Bid=%.2f, Ask=%.2f", symbol, quote.Last, quote.Bid, quote.Ask)
		}
	}

	if err := scanner.Err(); err != nil && err != io.EOF {
		return fmt.Errorf("scanner error: %w", err)
	}

	return nil
}

// updateQuote updates the cached quote data
func (qs *QuoteService) updateQuote(symbol string, quote *Quote) {
	qs.quotesMu.Lock()
	defer qs.quotesMu.Unlock()

	symbol = strings.ToUpper(symbol)
	
	// Get existing quote to preserve values that aren't being updated
	existing := qs.quotes[symbol]
	
	// Only update fields that have meaningful values (> 0 for prices, >= 0 for volume)
	newQuote := &QuoteData{
		Symbol:      symbol,
		LastUpdated: time.Now(),
	}
	
	// Preserve or update Last
	if quote.Last > 0 {
		newQuote.Last = quote.Last
	} else if existing != nil {
		newQuote.Last = existing.Last
	}
	
	// Preserve or update Bid
	if quote.Bid > 0 {
		newQuote.Bid = quote.Bid
	} else if existing != nil {
		newQuote.Bid = existing.Bid
	}
	
	// Preserve or update Ask
	if quote.Ask > 0 {
		newQuote.Ask = quote.Ask
	} else if existing != nil {
		newQuote.Ask = existing.Ask
	}
	
	// Preserve or update Volume
	if quote.Volume > 0 {
		newQuote.Volume = quote.Volume
	} else if existing != nil {
		newQuote.Volume = existing.Volume
	}
	
	qs.quotes[symbol] = newQuote
}

// GetQuote returns the latest quote for a symbol
func (qs *QuoteService) GetQuote(symbol string) *QuoteData {
	qs.quotesMu.RLock()
	defer qs.quotesMu.RUnlock()

	return qs.quotes[strings.ToUpper(symbol)]
}

// GetQuotes returns quotes for multiple symbols
func (qs *QuoteService) GetQuotes(symbols []string) map[string]*QuoteData {
	qs.quotesMu.RLock()
	defer qs.quotesMu.RUnlock()

	result := make(map[string]*QuoteData)
	for _, symbol := range symbols {
		symbol = strings.ToUpper(symbol)
		if quote := qs.quotes[symbol]; quote != nil {
			result[symbol] = quote
		}
	}
	return result
}

// Unsubscribe stops streaming quotes for a symbol
func (qs *QuoteService) Unsubscribe(symbol string) {
	qs.streamsMu.Lock()
	defer qs.streamsMu.Unlock()

	if cancel, exists := qs.streams[strings.ToUpper(symbol)]; exists {
		cancel()
		delete(qs.streams, strings.ToUpper(symbol))
	}
}

// Stop stops all streaming connections
func (qs *QuoteService) Stop() {
	qs.streamsMu.Lock()
	defer qs.streamsMu.Unlock()

	for _, cancel := range qs.streams {
		cancel()
	}
	qs.streams = make(map[string]context.CancelFunc)
}

// UpdateQuoteFromRest updates the quote cache from a REST API quote
// Only updates if we don't have a recent streaming quote (within 30 seconds)
func (qs *QuoteService) UpdateQuoteFromRest(symbol string, quote *Quote) {
	qs.quotesMu.Lock()
	defer qs.quotesMu.Unlock()

	symbol = strings.ToUpper(symbol)
	existing := qs.quotes[symbol]
	
	// Don't overwrite recent streaming quotes (within 30 seconds)
	if existing != nil && time.Since(existing.LastUpdated) < 30*time.Second {
		// Only update if REST quote has values that streaming doesn't
		updated := false
		if quote.Last > 0 && existing.Last == 0 {
			existing.Last = quote.Last
			updated = true
		}
		if quote.Bid > 0 && existing.Bid == 0 {
			existing.Bid = quote.Bid
			updated = true
		}
		if quote.Ask > 0 && existing.Ask == 0 {
			existing.Ask = quote.Ask
			updated = true
		}
		if quote.Volume > 0 && existing.Volume == 0 {
			existing.Volume = quote.Volume
			updated = true
		}
		if updated {
			existing.LastUpdated = time.Now()
		}
		return
	}
	
	// Otherwise, create/update with REST data
	qs.quotes[symbol] = &QuoteData{
		Symbol:      symbol,
		Last:        quote.Last,
		Bid:         quote.Bid,
		Ask:         quote.Ask,
		Volume:      quote.Volume,
		LastUpdated: time.Now(),
	}
}

// getAccessToken gets the current access token from the client
func (qs *QuoteService) getAccessToken() string {
	// Access the API through the client - we need to add a method to Client
	// For now, use reflection or add a method to Client
	if qs.client == nil {
		return ""
	}
	
	// We'll need to add GetAccessToken() method to Client
	// For now, let's add it
	return qs.client.GetAccessToken()
}

