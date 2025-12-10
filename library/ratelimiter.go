package tradestation

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/sirupsen/logrus"
)

// EndpointType represents different TradeStation API endpoints
type EndpointType string

const (
	EndpointAccounts  EndpointType = "accounts"
	EndpointOrders    EndpointType = "orders"
	EndpointPositions EndpointType = "positions"
	EndpointQuotes    EndpointType = "quotes"
)

// RateLimiter manages request pacing for TradeStation API endpoints.
// It ensures we don't exceed API rate limits while respecting context deadlines.
type RateLimiter struct {
	mu sync.RWMutex

	// Per-endpoint configuration
	configs map[EndpointType]*endpointConfig

	// Per-endpoint state
	lastRequest map[EndpointType]time.Time
	backoffUntil map[EndpointType]time.Time
}

// endpointConfig holds rate limiting configuration for a specific endpoint
type endpointConfig struct {
	// minInterval is the minimum time between requests for this endpoint
	minInterval time.Duration
	
	// maxBackoff is the maximum backoff duration (capped to prevent excessive waits)
	maxBackoff time.Duration
	
	// backoffMultiplier is applied on 429 errors (exponential backoff)
	backoffMultiplier float64
}

// NewRateLimiter creates a new rate limiter with sensible defaults.
// All intervals are in seconds to ensure HTTP requests complete within reasonable time.
func NewRateLimiter() *RateLimiter {
	rl := &RateLimiter{
		configs:     make(map[EndpointType]*endpointConfig),
		lastRequest: make(map[EndpointType]time.Time),
		backoffUntil: make(map[EndpointType]time.Time),
	}

	// Configure endpoints with reasonable intervals (all in seconds)
	rl.configs[EndpointAccounts] = &endpointConfig{
		minInterval:      5 * time.Minute,  // Accounts rarely change, cache for 5 minutes
		maxBackoff:        30 * time.Second, // Cap backoff at 30 seconds
		backoffMultiplier: 2.0,             // Double on each 429 error
	}

	rl.configs[EndpointOrders] = &endpointConfig{
		minInterval:      5 * time.Second,  // Orders can change frequently
		maxBackoff:        30 * time.Second, // Cap backoff at 30 seconds
		backoffMultiplier: 2.0,
	}

	rl.configs[EndpointPositions] = &endpointConfig{
		minInterval:      5 * time.Second,  // Positions change when orders change
		maxBackoff:        30 * time.Second, // Cap backoff at 30 seconds
		backoffMultiplier: 2.0,
	}

	rl.configs[EndpointQuotes] = &endpointConfig{
		minInterval:      2 * time.Second,  // Quotes can be requested more frequently
		maxBackoff:        30 * time.Second, // Cap backoff at 30 seconds
		backoffMultiplier: 2.0,
	}

	return rl
}

// WaitIfNeeded waits if necessary to respect rate limits, but ONLY if the wait
// can complete within the context deadline. Returns an error if the deadline
// would be exceeded.
//
// This method:
// 1. Checks context deadline FIRST
// 2. Calculates required wait time
// 3. Fails fast if deadline can't be met
// 4. Waits only if safe to do so
func (rl *RateLimiter) WaitIfNeeded(ctx context.Context, endpoint EndpointType) error {
	// Check if context is already cancelled
	if ctx != nil {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}
	}

	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()
	config, exists := rl.configs[endpoint]
	if !exists {
		// No rate limiting for unknown endpoints
		rl.lastRequest[endpoint] = now
		return nil
	}

	// Get context deadline if available
	var deadline time.Time
	var hasDeadline bool
	if ctx != nil {
		deadline, hasDeadline = ctx.Deadline()
	}

	// Check if we're in backoff
	if backoffUntil, ok := rl.backoffUntil[endpoint]; ok && now.Before(backoffUntil) {
		waitTime := backoffUntil.Sub(now)
		
		// If we have a deadline, check if we can complete the wait
		if hasDeadline {
			timeRemaining := deadline.Sub(now)
			if waitTime > timeRemaining {
				// Can't wait - deadline would be exceeded
				return fmt.Errorf("rate limiter backoff wait (%v) would exceed context deadline (%v remaining)", 
					waitTime, timeRemaining)
			}
		}
		
		// Cap wait time at maxBackoff (safety check)
		if waitTime > config.maxBackoff {
			logrus.Warnf("Rate limiter: endpoint %s has excessive backoff (%v), capping at %v", 
				endpoint, waitTime, config.maxBackoff)
			waitTime = config.maxBackoff
			rl.backoffUntil[endpoint] = now.Add(waitTime)
		}

		rl.mu.Unlock()
		logrus.Debugf("Rate limiter: endpoint %s in backoff, waiting %v", endpoint, waitTime)
		
		// Wait with context cancellation support
		select {
		case <-ctx.Done():
			rl.mu.Lock()
			return ctx.Err()
		case <-time.After(waitTime):
		}
		
		rl.mu.Lock()
		now = time.Now() // Update time after waiting
	}

	// Check minimum interval between requests
	lastReq, ok := rl.lastRequest[endpoint]
	if ok {
		timeSinceLast := now.Sub(lastReq)
		if timeSinceLast < config.minInterval {
			waitTime := config.minInterval - timeSinceLast
			
			// Check if we can complete the wait within deadline
			if hasDeadline {
				timeRemaining := deadline.Sub(now)
				if waitTime > timeRemaining {
					// Can't wait - deadline would be exceeded
					return fmt.Errorf("rate limiter wait (%v) would exceed context deadline (%v remaining)", 
						waitTime, timeRemaining)
				}
			}

			rl.mu.Unlock()
			logrus.Debugf("Rate limiter: endpoint %s needs to wait %v (last request was %v ago)", 
				endpoint, waitTime, timeSinceLast)
			
			// Wait with context cancellation support
			select {
			case <-ctx.Done():
				rl.mu.Lock()
				return ctx.Err()
			case <-time.After(waitTime):
			}
			
			rl.mu.Lock()
			now = time.Now() // Update time after waiting
		}
	}

	// Record this request
	rl.lastRequest[endpoint] = now
	return nil
}

// RecordError records an error response and applies backoff if it's a rate limit error (429).
// Non-rate-limit errors (like 400) are ignored.
func (rl *RateLimiter) RecordError(endpoint EndpointType, statusCode int) {
	if statusCode != 429 {
		// Not a rate limit error, don't apply backoff
		return
	}

	rl.mu.Lock()
	defer rl.mu.Unlock()

	config, exists := rl.configs[endpoint]
	if !exists {
		return
	}

	now := time.Now()
	
	// Get current backoff duration (starts at 0)
	currentBackoff := time.Duration(0)
	if backoffUntil, ok := rl.backoffUntil[endpoint]; ok && backoffUntil.After(now) {
		currentBackoff = backoffUntil.Sub(now)
	}
	
	// Calculate new backoff: start with minInterval, then double each time
	// But cap at maxBackoff
	baseBackoff := config.minInterval
	if currentBackoff > 0 {
		// Already in backoff, double it
		baseBackoff = currentBackoff * 2
	}
	
	newBackoff := baseBackoff
	if newBackoff > config.maxBackoff {
		newBackoff = config.maxBackoff
	}

	rl.backoffUntil[endpoint] = now.Add(newBackoff)
	logrus.Warnf("Rate limiter: endpoint %s received 429 error, applying backoff of %v", 
		endpoint, newBackoff)
}

// RecordSuccess records a successful request and clears any backoff for the endpoint.
func (rl *RateLimiter) RecordSuccess(endpoint EndpointType) {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	
	delete(rl.backoffUntil, endpoint)
}

// ResetBackoff clears backoff state for an endpoint (useful for manual recovery).
func (rl *RateLimiter) ResetBackoff(endpoint EndpointType) {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	
	delete(rl.backoffUntil, endpoint)
	logrus.Infof("Rate limiter: cleared backoff for endpoint %s", endpoint)
}

