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

// BarStreamService manages streaming bars from TradeStation
type BarStreamService struct {
	client    *Client
	bars      map[string]*Bar
	barsMu    sync.RWMutex
	streams   map[string]context.CancelFunc
	streamsMu sync.Mutex
}

// NewBarStreamService creates a new bar streaming service
func NewBarStreamService(client *Client) *BarStreamService {
	return &BarStreamService{
		client:  client,
		bars:    make(map[string]*Bar),
		streams: make(map[string]context.CancelFunc),
	}
}

// Subscribe starts streaming bars for the given symbol
func (bs *BarStreamService) Subscribe(ctx context.Context, symbol string, interval BarInterval, unit BarUnit) error {
	bs.streamsMu.Lock()
	defer bs.streamsMu.Unlock()

	symbol = strings.ToUpper(symbol)
	streamKey := fmt.Sprintf("%s:%s:%s", symbol, interval, unit)

	// Unsubscribe if already subscribed with different params
	if cancel, exists := bs.streams[streamKey]; exists {
		cancel()
		delete(bs.streams, streamKey)
	}

	streamCtx, cancel := context.WithCancel(ctx)
	bs.streams[streamKey] = cancel

	go bs.streamBar(streamCtx, symbol, interval, unit)
	return nil
}

// streamBar maintains a streaming connection for a symbol's bars
func (bs *BarStreamService) streamBar(ctx context.Context, symbol string, interval BarInterval, unit BarUnit) {
	token := bs.getAccessToken()
	if token == "" {
		logrus.Warnf("bar stream service: not authenticated, cannot stream bars for %s", symbol)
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

	// Build stream URL with query parameters
	streamURL := fmt.Sprintf("%s/marketdata/stream/barcharts/%s", baseURL, symbol)
	params := []string{}
	
	if string(interval) != "" {
		params = append(params, fmt.Sprintf("interval=%s", string(interval)))
	} else if unit == UNIT_MINUTE {
		params = append(params, "interval=1") // Default for minute bars
	} else {
		params = append(params, "interval=1") // Default for daily/weekly/monthly
	}
	
	if string(unit) != "" {
		params = append(params, fmt.Sprintf("unit=%s", string(unit)))
	} else {
		params = append(params, "unit=Daily")
	}

	if len(params) > 0 {
		streamURL += "?" + strings.Join(params, "&")
	}

	logrus.Infof("bar stream service: starting stream for %s (interval=%s, unit=%s)", symbol, interval, unit)

	for {
		select {
		case <-ctx.Done():
			logrus.Infof("bar stream service: stopping stream for %s", symbol)
			return
		default:
			// Refresh token in case it expired
			token = bs.getAccessToken()
			if token == "" {
				logrus.Warnf("bar stream service: lost authentication for %s, retrying in 5s", symbol)
				select {
				case <-ctx.Done():
					return
				case <-time.After(5 * time.Second):
					continue
				}
			}
			if err := bs.connectAndStream(ctx, streamURL, symbol, token); err != nil {
				logrus.Warnf("bar stream service: stream error for %s: %v, retrying in 5s", symbol, err)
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
func (bs *BarStreamService) connectAndStream(ctx context.Context, url, symbol, token string) error {
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", token))
	req.Header.Set("Accept", "application/vnd.tradestation.streams.v2+json")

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

	logrus.Infof("bar stream service: connected to stream for %s", symbol)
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

		// Log raw line for debugging (first few lines)
		logrus.Debugf("bar stream service: raw message for %s: %s", symbol, line)

		// TradeStation streams JSON - parse bar data
		var rawData map[string]interface{}
		if err := json.Unmarshal([]byte(line), &rawData); err != nil {
			logrus.Warnf("bar stream service: failed to parse bar for %s: %v (line: %s)", symbol, err, line)
			continue
		}

		// Check for message type (Heartbeat, Error, or Bar)
		if msgType := rawData["MessageType"]; msgType != nil {
			msgTypeStr, _ := msgType.(string)
			if strings.EqualFold(msgTypeStr, "Heartbeat") {
				logrus.Debugf("bar stream service: heartbeat received for %s", symbol)
				continue
			}
			if strings.EqualFold(msgTypeStr, "Error") {
				errMsg := rawData["ErrorMessage"]
				logrus.Errorf("bar stream service: error message for %s: %v", symbol, errMsg)
				continue
			}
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

		// Convert to Bar
		bar := &Bar{}
		
		// Parse numeric fields
		if highVal := getValue("High"); highVal != nil {
			switch v := highVal.(type) {
			case string:
				if high, err := strconv.ParseFloat(v, 64); err == nil {
					bar.High = high
				}
			case float64:
				bar.High = v
			}
		}
		if lowVal := getValue("Low"); lowVal != nil {
			switch v := lowVal.(type) {
			case string:
				if low, err := strconv.ParseFloat(v, 64); err == nil {
					bar.Low = low
				}
			case float64:
				bar.Low = v
			}
		}
		if openVal := getValue("Open"); openVal != nil {
			switch v := openVal.(type) {
			case string:
				if open, err := strconv.ParseFloat(v, 64); err == nil {
					bar.Open = open
				}
			case float64:
				bar.Open = v
			}
		}
		if closeVal := getValue("Close"); closeVal != nil {
			switch v := closeVal.(type) {
			case string:
				if close, err := strconv.ParseFloat(v, 64); err == nil {
					bar.Close = close
				}
			case float64:
				bar.Close = v
			}
		}
		if volumeVal := getValue("TotalVolume"); volumeVal != nil {
			switch v := volumeVal.(type) {
			case string:
				if volume, err := strconv.ParseInt(v, 10, 64); err == nil {
					bar.TotalVolume = volume
				}
			case float64:
				bar.TotalVolume = int64(v)
			}
		}

		// Parse timestamp
		if tsVal := getValue("TimeStamp"); tsVal != nil {
			if tsStr, ok := tsVal.(string); ok {
				if parsed, err := time.Parse("2006-01-02T15:04:05Z", tsStr); err == nil {
					nyc, _ := time.LoadLocation("America/New_York")
					bar.TimeStamp = parsed.In(nyc)
				}
			}
		}

		// Parse bar status
		if statusVal := getValue("BarStatus"); statusVal != nil {
			if status, ok := statusVal.(string); ok {
				bar.BarStatus = BarStatus(status)
			}
		}

		// Parse boolean fields
		if isRealtime := getValue("IsRealtime"); isRealtime != nil {
			if rt, ok := isRealtime.(bool); ok {
				bar.IsRealtime = rt
			}
		}
		if isEndOfHistory := getValue("IsEndOfHistory"); isEndOfHistory != nil {
			if eoh, ok := isEndOfHistory.(bool); ok {
				bar.IsEndOfHistory = eoh
			}
		}

		// Parse integer fields
		if epochVal := getValue("Epoch"); epochVal != nil {
			switch v := epochVal.(type) {
			case string:
				if epoch, err := strconv.ParseInt(v, 10, 64); err == nil {
					bar.Epoch = epoch
				}
			case float64:
				bar.Epoch = int64(v)
			}
		}

		// Only update if we got meaningful bar data
		if bar.Close > 0 || bar.High > 0 || bar.Low > 0 || bar.Open > 0 {
			bs.updateBar(symbol, bar)
			logrus.Infof("bar stream service: updated bar for %s: O=%.2f H=%.2f L=%.2f C=%.2f V=%d Status=%s", 
				symbol, bar.Open, bar.High, bar.Low, bar.Close, bar.TotalVolume, bar.BarStatus)
		} else {
			logrus.Debugf("bar stream service: received message for %s but no valid bar data (High=%v Low=%v Open=%v Close=%v)", 
				symbol, getValue("High"), getValue("Low"), getValue("Open"), getValue("Close"))
		}
	}

	if err := scanner.Err(); err != nil && err != io.EOF {
		return fmt.Errorf("scanner error: %w", err)
	}

	return nil
}

// updateBar updates the cached bar data
func (bs *BarStreamService) updateBar(symbol string, bar *Bar) {
	bs.barsMu.Lock()
	defer bs.barsMu.Unlock()

	symbol = strings.ToUpper(symbol)
	bs.bars[symbol] = bar
}

// GetLatestBar returns the latest bar for a symbol
func (bs *BarStreamService) GetLatestBar(symbol string) *Bar {
	bs.barsMu.RLock()
	defer bs.barsMu.RUnlock()

	return bs.bars[strings.ToUpper(symbol)]
}

// Unsubscribe stops streaming bars for a symbol
func (bs *BarStreamService) Unsubscribe(symbol string, interval BarInterval, unit BarUnit) {
	bs.streamsMu.Lock()
	defer bs.streamsMu.Unlock()

	streamKey := fmt.Sprintf("%s:%s:%s", strings.ToUpper(symbol), interval, unit)
	if cancel, exists := bs.streams[streamKey]; exists {
		cancel()
		delete(bs.streams, streamKey)
	}
}

// Stop stops all streaming connections
func (bs *BarStreamService) Stop() {
	bs.streamsMu.Lock()
	defer bs.streamsMu.Unlock()

	for _, cancel := range bs.streams {
		cancel()
	}
	bs.streams = make(map[string]context.CancelFunc)
}

// getAccessToken gets the current access token from the client
func (bs *BarStreamService) getAccessToken() string {
	if bs.client == nil {
		return ""
	}
	return bs.client.GetAccessToken()
}

