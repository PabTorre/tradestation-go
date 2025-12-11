package main

import (
	"strings"
)

// renderNav renders the navigation bar with the specified active page
func renderNav(activePage string) string {
	var navHTML strings.Builder
	navHTML.WriteString(`  <nav>`)
	
	// Helper function to write a nav link
	writeLink := func(href, text string, isActive bool) {
		activeClass := ""
		if isActive {
			activeClass = ` class="active"`
		}
		navHTML.WriteString(`    <a href="` + href + `"` + activeClass + `>` + text + `</a>`)
	}
	
	writeLink("/", "Home", activePage == "/")
	writeLink("/accounts", "Accounts", activePage == "/accounts")
	writeLink("/orders", "Orders", activePage == "/orders")
	writeLink("/positions", "Positions", activePage == "/positions")
	writeLink("/marketdata", "Market Data", activePage == "/marketdata")
	writeLink("/api/", "API Docs", activePage == "/api/")
	writeLink("/auth", "Auth", activePage == "/auth")
	
	navHTML.WriteString(`    <div class="auth-section">
      <div class="auth-info" id="auth-info">Loading auth status…</div>
      <button class="auth-btn" id="auth-btn" onclick="handleAuthClick()">Auth</button>
    </div>
  </nav>`)

	return navHTML.String()
}

