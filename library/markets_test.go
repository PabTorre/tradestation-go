package tradestation

import (
	"testing"
	"time"
)

func TestValidateAndFilterBars(t *testing.T) {
	// Create test bars with various scenarios
	now := time.Now()
	
	tests := []struct {
		name           string
		bars           []*Bar
		expectedCount  int
		expectedFiltered int
		description    string
	}{
		{
			name: "all valid bars",
			bars: []*Bar{
				{TimeStamp: now, Open: 100.0, High: 105.0, Low: 99.0, Close: 103.0},
				{TimeStamp: now.Add(time.Hour), Open: 103.0, High: 107.0, Low: 102.0, Close: 106.0},
			},
			expectedCount: 2,
			expectedFiltered: 0,
			description: "All bars should pass validation",
		},
		{
			name: "bar with zero timestamp",
			bars: []*Bar{
				{TimeStamp: now, Open: 100.0, High: 105.0, Low: 99.0, Close: 103.0},
				{TimeStamp: time.Time{}, Open: 103.0, High: 107.0, Low: 102.0, Close: 106.0}, // Zero time
			},
			expectedCount: 1,
			expectedFiltered: 1,
			description: "Bar with zero timestamp should be filtered",
		},
		{
			name: "bar with missing OHLC but has previous close",
			bars: []*Bar{
				{TimeStamp: now, Open: 100.0, High: 105.0, Low: 99.0, Close: 103.0},
				{TimeStamp: now.Add(time.Hour), Open: 0, High: 0, Low: 0, Close: 0}, // Missing OHLC
			},
			expectedCount: 2,
			expectedFiltered: 0,
			description: "Bar with missing OHLC should use lastValidClose",
		},
		{
			name: "bar with missing OHLC and no previous close",
			bars: []*Bar{
				{TimeStamp: now, Open: 0, High: 0, Low: 0, Close: 0}, // No valid OHLC, no previous close
			},
			expectedCount: 0,
			expectedFiltered: 1,
			description: "Bar with all-zero OHLC and no previous close should be filtered",
		},
		{
			name: "empty input",
			bars: []*Bar{},
			expectedCount: 0,
			expectedFiltered: 0,
			description: "Empty input should return empty result",
		},
		{
			name: "bar with partial OHLC",
			bars: []*Bar{
				{TimeStamp: now, Open: 100.0, High: 0, Low: 0, Close: 0}, // Only Open
			},
			expectedCount: 1,
			expectedFiltered: 0,
			description: "Bar with at least one OHLC value should pass",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			validBars, filteredCount := ValidateAndFilterBars(tt.bars)
			
			if len(validBars) != tt.expectedCount {
				t.Errorf("expected %d valid bars, got %d", tt.expectedCount, len(validBars))
			}
			
			if filteredCount != tt.expectedFiltered {
				t.Errorf("expected %d filtered bars, got %d", tt.expectedFiltered, filteredCount)
			}
			
			// Verify all returned bars have valid timestamps
			for i, bar := range validBars {
				if bar.TimeStamp.IsZero() {
					t.Errorf("bar %d has zero timestamp", i)
				}
			}
		})
	}
}

func TestValidateAndFilterBars_LastValidClose(t *testing.T) {
	// Test that lastValidClose is properly tracked and used
	now := time.Now()
	
	bars := []*Bar{
		{TimeStamp: now, Open: 100.0, High: 105.0, Low: 99.0, Close: 103.0},
		{TimeStamp: now.Add(time.Hour), Open: 0, High: 0, Low: 0, Close: 0}, // Missing OHLC
		{TimeStamp: now.Add(2 * time.Hour), Open: 0, High: 0, Low: 0, Close: 0}, // Missing OHLC
	}
	
	validBars, filteredCount := ValidateAndFilterBars(bars)
	
	if len(validBars) != 3 {
		t.Errorf("expected 3 valid bars (with lastValidClose used), got %d", len(validBars))
	}
	
	if filteredCount != 0 {
		t.Errorf("expected 0 filtered bars, got %d", filteredCount)
	}
	
	// Verify that missing OHLC values were filled with lastValidClose (103.0)
	if validBars[1].Open != 103.0 || validBars[1].Close != 103.0 {
		t.Errorf("expected bar 1 to have OHLC values of 103.0 (lastValidClose), got Open=%.2f, Close=%.2f", 
			validBars[1].Open, validBars[1].Close)
	}
	
	if validBars[2].Open != 103.0 || validBars[2].Close != 103.0 {
		t.Errorf("expected bar 2 to have OHLC values of 103.0 (lastValidClose), got Open=%.2f, Close=%.2f", 
			validBars[2].Open, validBars[2].Close)
	}
}
