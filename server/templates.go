package main

const baseHTMLTemplate = `<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>TradeStation Go - %s</title>
  <link rel="preconnect" href="https://fonts.googleapis.com">
  <link rel="preconnect" href="https://fonts.gstatic.com" crossorigin>
  <link href="https://fonts.googleapis.com/css2?family=Space+Grotesk:wght@400;500;600&display=swap" rel="stylesheet">
  <style>
    :root {
      color-scheme: dark;
      --bg: #05060a;
      --panel: #0f111a;
      --panel-alt: #161829;
      --text: #f4f5fb;
      --muted: #8b93b7;
      --accent: #6c7bff;
      --positive: #5ce3b9;
      --warning: #ffb347;
      --danger: #ff6b8a;
      --border: rgba(255,255,255,.05);
    }
    * { box-sizing: border-box; }
    body {
      margin: 0;
      min-height: 100vh;
      font-family: 'Space Grotesk', system-ui, -apple-system, sans-serif;
      background: radial-gradient(circle at 20%% -10%%, rgba(108,123,255,.25), transparent 50%%), var(--bg);
      color: var(--text);
      padding: 2.5rem clamp(1.2rem, 5vw, 3rem);
    }
    nav {
      background: var(--panel);
      border-radius: 1rem;
      padding: 0.75rem 1.5rem;
      margin-bottom: 1.5rem;
      border: 1px solid var(--border);
      display: flex;
      flex-wrap: wrap;
      align-items: center;
      gap: 0.75rem;
    }
    nav a {
      color: var(--text);
      text-decoration: none;
      font-weight: 500;
      padding: 0.4rem 0.8rem;
      border-radius: 0.5rem;
      transition: background .2s;
    }
    nav a:hover {
      background: rgba(108,123,255,.12);
    }
    nav a.active {
      color: var(--accent);
    }
    .auth-section {
      display: flex;
      align-items: center;
      gap: 1rem;
      margin-left: auto;
    }
    .auth-info {
      font-size: .75rem;
      color: var(--muted);
    }
    .auth-info.authenticated {
      color: var(--positive);
    }
    .auth-info.unauthenticated {
      color: var(--danger);
    }
    .auth-btn {
      background: rgba(108,123,255,.15);
      border: 1px solid rgba(108,123,255,.3);
      border-radius: 999px;
      padding: .4rem 1rem;
      color: var(--accent);
      font-size: .85rem;
      font-weight: 500;
      cursor: pointer;
      transition: all .2s;
    }
    .auth-btn:hover {
      background: rgba(108,123,255,.25);
      border-color: var(--accent);
    }
    .card-grid {
      display: grid;
      grid-template-columns: repeat(auto-fit, minmax(280px, 1fr));
      gap: 1.5rem;
      margin-top: 2rem;
    }
    .card {
      background: var(--panel);
      border-radius: 1.25rem;
      padding: 1.5rem;
      border: 1px solid var(--border);
      transition: transform .2s, border-color .2s;
    }
    .card:hover {
      transform: translateY(-2px);
      border-color: rgba(108,123,255,.3);
    }
    .card h1 {
      margin: 0 0 0.5rem 0;
      font-size: clamp(1.5rem, 5vw, 2.4rem);
      letter-spacing: -0.02em;
      color: var(--text);
    }
    .card h2 {
      margin: 0 0 1rem 0;
      font-size: 1.3rem;
      color: var(--text);
    }
    .card h3 {
      margin: 0 0 0.5rem 0;
      font-size: 1rem;
      color: var(--muted);
      font-weight: 500;
    }
    .card p {
      margin: 0 0 1rem 0;
      color: var(--muted);
      font-size: 0.9rem;
      line-height: 1.5;
    }
    .stat-value {
      font-size: 2rem;
      font-weight: 600;
      color: var(--text);
      margin: 0.5rem 0;
    }
    .stat-label {
      font-size: 0.85rem;
      color: var(--muted);
      text-transform: uppercase;
      letter-spacing: 0.05em;
    }
    .status-badge {
      display: inline-block;
      padding: 0.25rem 0.75rem;
      border-radius: 12px;
      font-size: 0.75rem;
      font-weight: 500;
    }
    .status-badge.healthy {
      background: rgba(92,227,185,.15);
      color: var(--positive);
    }
    .status-badge.unhealthy {
      background: rgba(255,107,138,.15);
      color: var(--danger);
    }
    .status-badge.valid {
      background: rgba(92,227,185,.15);
      color: var(--positive);
    }
    .status-badge.invalid {
      background: rgba(255,107,138,.15);
      color: var(--danger);
    }
    table {
      width: 100%%;
      border-collapse: collapse;
      margin-top: 1rem;
    }
    table th,
    table td {
      padding: 0.75rem;
      text-align: left;
      border-bottom: 1px solid var(--border);
    }
    table th {
      background: var(--panel-alt);
      font-weight: 600;
      color: var(--text);
      font-size: 0.85rem;
      text-transform: uppercase;
      letter-spacing: 0.05em;
    }
    table tr:hover {
      background: var(--panel-alt);
    }
    code {
      background: var(--panel-alt);
      padding: 0.2rem 0.4rem;
      border-radius: 3px;
      font-family: 'Courier New', monospace;
      font-size: 0.875rem;
      color: var(--accent);
    }
    pre {
      background: var(--panel-alt);
      padding: 1rem;
      border-radius: 4px;
      overflow-x: auto;
      margin: 1rem 0;
    }
    .btn {
      background: rgba(108,123,255,.15);
      border: 1px solid rgba(108,123,255,.3);
      border-radius: 0.5rem;
      padding: 0.5rem 1rem;
      color: var(--accent);
      font-size: 0.875rem;
      font-weight: 500;
      cursor: pointer;
      transition: all .2s;
      text-decoration: none;
      display: inline-block;
    }
    .btn:hover {
      background: rgba(108,123,255,.25);
      border-color: var(--accent);
    }
    .btn-primary {
      background: var(--accent);
      color: white;
      border-color: var(--accent);
    }
    .btn-primary:hover {
      background: #5a6bff;
    }
    .positive {
      color: var(--positive);
    }
    .negative {
      color: var(--danger);
    }
    .muted {
      color: var(--muted);
    }
  </style>
  <script>
    window.handleAuthClick = async function() {
      try {
        const response = await fetch('/api/v1/auth', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({
            force: true,
            no_browser: true,
            callback_port: '3000'
          })
        });
        const data = await response.json();
        if (data.authorization_url) {
          window.open(data.authorization_url, 'tradestation-auth', 'width=600,height=700');
          setTimeout(function() {
            if (window.updateAuthStatus) {
              window.updateAuthStatus();
            }
          }, 2000);
        } else {
          alert('No authorization URL available. Auth may already be complete.');
          if (window.updateAuthStatus) {
            window.updateAuthStatus();
          }
        }
      } catch (err) {
        console.error('Failed to initiate auth:', err);
        alert('Failed to initiate authentication: ' + err.message);
      }
    };
  </script>
</head>
<body>
%s
  <div class="container">
    %s
  </div>
  
  <script>
    window.updateAuthStatus = async function() {
      try {
        const response = await fetch('/api/v1/auth/status');
        const data = await response.json();
        const authInfo = document.getElementById('auth-info');
        const authBtn = document.getElementById('auth-btn');
        
        if (!authInfo || !authBtn) return;
        
        if (data.access_token_valid) {
          const expiresAt = data.access_token_expires_at ? new Date(data.access_token_expires_at) : null;
          let statusText = 'Authenticated';
          if (expiresAt) {
            const mins = Math.floor((expiresAt - new Date()) / 60000);
            if (mins > 0) {
              statusText = 'Authenticated (' + mins + 'm)';
            }
          }
          authInfo.textContent = statusText;
          authInfo.className = 'auth-info authenticated';
          authBtn.textContent = 'Re-auth';
        } else if (data.requires_interaction) {
          authInfo.textContent = 'Auth required';
          authInfo.className = 'auth-info unauthenticated';
          authBtn.textContent = 'Auth';
        } else {
          authInfo.textContent = 'Checking...';
          authInfo.className = 'auth-info';
        }
      } catch (err) {
        console.error('Failed to fetch auth status:', err);
        const authInfo = document.getElementById('auth-info');
        if (authInfo) {
          authInfo.textContent = 'Auth status unknown';
        }
      }
    };
    
    document.addEventListener('DOMContentLoaded', function() {
      const authBtn = document.getElementById('auth-btn');
      if (authBtn) {
        authBtn.addEventListener('click', function(e) {
          e.preventDefault();
          window.handleAuthClick();
        });
      }
      if (window.updateAuthStatus) {
        window.updateAuthStatus();
        setInterval(window.updateAuthStatus, 60000);
      }
    });
  </script>
</body>
</html>`

const homePageContent = `
    <div class="card">
      <h1>TradeStation Go</h1>
      <p class="muted">Low-level broker manager service for TradeStation API interactions</p>
    </div>
    
    <div class="card-grid">
      <div class="card">
        <h3>Connection Status</h3>
        <div id="connection-status">
          <div class="stat-value" id="health-status">Loading...</div>
          <div class="stat-label">Service Health</div>
        </div>
        <div style="margin-top: 1rem;">
          <div id="auth-status-display">Loading auth status...</div>
        </div>
      </div>
      
      <div class="card">
        <h3>Account Summary</h3>
        <div id="account-summary">
          <div class="stat-value" id="account-count">-</div>
          <div class="stat-label">Total Accounts</div>
        </div>
        <div style="margin-top: 1rem;">
          <div id="account-details">Loading...</div>
        </div>
      </div>
      
      <div class="card">
        <h3>Quick Actions</h3>
        <div style="display: flex; flex-direction: column; gap: 0.75rem; margin-top: 1rem;">
          <a href="/accounts" class="btn">View Accounts</a>
          <a href="/positions" class="btn">View Positions</a>
          <a href="/api/" class="btn">API Documentation</a>
          <a href="/auth" class="btn">Authentication</a>
        </div>
      </div>
    </div>
    
    <script>
      async function updateHealthStatus() {
        try {
          const response = await fetch('/api/v1/health');
          const data = await response.json();
          const statusDiv = document.getElementById('health-status');
          if (data.status === 'healthy') {
            statusDiv.innerHTML = '<span class="status-badge healthy">Healthy</span>';
          } else {
            statusDiv.innerHTML = '<span class="status-badge unhealthy">Unhealthy</span>';
          }
        } catch (err) {
          document.getElementById('health-status').innerHTML = '<span class="status-badge unhealthy">Unhealthy</span>';
        }
      }
      
      async function updateAuthStatusDisplay() {
        try {
          const response = await fetch('/api/v1/auth/status');
          const data = await response.json();
          const displayDiv = document.getElementById('auth-status-display');
          
          let html = '<div style="font-size: 0.85rem;">';
          html += '<div style="margin-bottom: 0.5rem;">';
          html += '<strong>Access Token:</strong> ';
          html += data.access_token_valid ? 
            '<span class="status-badge valid">Valid</span>' : 
            '<span class="status-badge invalid">Invalid</span>';
          html += '</div>';
          html += '<div>';
          html += '<strong>Refresh Token:</strong> ';
          html += data.refresh_token_present ? 
            '<span class="status-badge valid">Present</span>' : 
            '<span class="status-badge invalid">Missing</span>';
          html += '</div>';
          if (data.access_token_expires_at) {
            const expiresAt = new Date(data.access_token_expires_at);
            const mins = Math.floor((expiresAt - new Date()) / 60000);
            html += '<div style="margin-top: 0.5rem; font-size: 0.75rem; color: var(--muted);">';
            html += 'Expires in: ' + mins + ' minutes';
            html += '</div>';
          }
          html += '</div>';
          displayDiv.innerHTML = html;
        } catch (err) {
          document.getElementById('auth-status-display').innerHTML = 
            '<div style="color: var(--danger);">Error loading auth status</div>';
        }
      }
      
      async function updateAccountSummary() {
        try {
          const response = await fetch('/api/v1/accounts', {
            headers: { 'Accept': 'application/json' }
          });
          const accounts = await response.json();
          
          const countDiv = document.getElementById('account-count');
          const detailsDiv = document.getElementById('account-details');
          
          const accountCount = Array.isArray(accounts) ? accounts.length : 0;
          countDiv.textContent = accountCount;
          
          if (accountCount === 0) {
            detailsDiv.innerHTML = '<div class="muted">No accounts found. Please authenticate first.</div>';
            return;
          }
          
          // Calculate totals
          let totalBuyingPower = 0;
          let totalEquity = 0;
          let totalPositions = 0;
          let totalOrders = 0;
          
          // Fetch balances and positions for each account
          for (const account of accounts) {
            const accountID = account.AccountID || account.account_id;
            if (!accountID) continue;
            
            try {
              // Get balances
              const balanceResp = await fetch('/api/v1/accounts/' + accountID + '/balances');
              if (balanceResp.ok) {
                const balance = await balanceResp.json();
                if (balance.BuyingPower) totalBuyingPower += balance.BuyingPower;
                if (balance.Equity) totalEquity += balance.Equity;
              }
              
              // Get positions count
              const posResp = await fetch('/api/v1/accounts/' + accountID + '/positions');
              if (posResp.ok) {
                const positions = await posResp.json();
                if (Array.isArray(positions)) {
                  totalPositions += positions.length;
                }
              }
              
              // Get orders count
              const ordersResp = await fetch('/api/v1/accounts/' + accountID + '/orders');
              if (ordersResp.ok) {
                const orders = await ordersResp.json();
                if (Array.isArray(orders)) {
                  totalOrders += orders.length;
                }
              }
            } catch (err) {
              console.error('Error fetching account data:', err);
            }
          }
          
          let html = '<div style="font-size: 0.85rem;">';
          html += '<div style="margin-bottom: 0.5rem;"><strong>Buying Power:</strong> $' + totalBuyingPower.toLocaleString('en-US', {minimumFractionDigits: 2, maximumFractionDigits: 2}) + '</div>';
          html += '<div style="margin-bottom: 0.5rem;"><strong>Equity:</strong> $' + totalEquity.toLocaleString('en-US', {minimumFractionDigits: 2, maximumFractionDigits: 2}) + '</div>';
          html += '<div style="margin-bottom: 0.5rem;"><strong>Open Positions:</strong> ' + totalPositions + '</div>';
          html += '<div><strong>Open Orders:</strong> ' + totalOrders + '</div>';
          html += '</div>';
          detailsDiv.innerHTML = html;
        } catch (err) {
          document.getElementById('account-details').innerHTML = 
            '<div style="color: var(--danger);">Error loading account data</div>';
        }
      }
      
      updateHealthStatus();
      updateAuthStatusDisplay();
      updateAccountSummary();
      setInterval(updateHealthStatus, 30000);
      setInterval(updateAuthStatusDisplay, 60000);
      setInterval(updateAccountSummary, 60000);
    </script>
`

const accountsPageContent = `
    <div class="card">
      <h1>Account Snapshot</h1>
      <p class="muted">View all TradeStation accounts with balances, positions, and orders</p>
    </div>
    
    <div class="card" id="accounts-list-card">
      <h2>Accounts</h2>
      <div id="accounts-content">Loading accounts...</div>
    </div>
    
    <script>
      async function loadAccounts() {
        try {
          const response = await fetch('/api/v1/accounts', {
            headers: { 'Accept': 'application/json' }
          });
          const accounts = await response.json();
          const contentDiv = document.getElementById('accounts-content');
          
          if (!Array.isArray(accounts) || accounts.length === 0) {
            contentDiv.innerHTML = '<p class="muted">No accounts found. Please authenticate first.</p>';
            return;
          }
          
          let html = '<table><thead><tr><th>Account ID</th><th>Type</th><th>Alias</th><th>Buying Power</th><th>Equity</th><th>Positions</th><th>Orders</th><th>Actions</th></tr></thead><tbody>';
          
          for (const account of accounts) {
            const accountId = account.AccountID || account.account_id || 'N/A';
            const accountType = account.AccountType || account.account_type || 'N/A';
            const alias = account.AccountAlias || account.account_alias || 'N/A';
            
            // Fetch balance, positions, and orders for each account
            let buyingPower = '-';
            let equity = '-';
            let positionsCount = '-';
            let ordersCount = '-';
            
            try {
              const balanceResp = await fetch('/api/v1/accounts/' + accountId + '/balances');
              if (balanceResp.ok) {
                const balance = await balanceResp.json();
                if (balance.BuyingPower) buyingPower = '$' + balance.BuyingPower.toLocaleString('en-US', {minimumFractionDigits: 2, maximumFractionDigits: 2});
                if (balance.Equity) equity = '$' + balance.Equity.toLocaleString('en-US', {minimumFractionDigits: 2, maximumFractionDigits: 2});
              }
              
              const posResp = await fetch('/api/v1/accounts/' + accountId + '/positions');
              if (posResp.ok) {
                const positions = await posResp.json();
                if (Array.isArray(positions)) positionsCount = positions.length;
              }
              
              const ordersResp = await fetch('/api/v1/accounts/' + accountId + '/orders');
              if (ordersResp.ok) {
                const orders = await ordersResp.json();
                if (Array.isArray(orders)) ordersCount = orders.length;
              }
            } catch (err) {
              console.error('Error fetching account details:', err);
            }
            
            html += '<tr>' +
              '<td><code>' + accountId + '</code></td>' +
              '<td>' + accountType + '</td>' +
              '<td>' + alias + '</td>' +
              '<td>' + buyingPower + '</td>' +
              '<td>' + equity + '</td>' +
              '<td>' + positionsCount + '</td>' +
              '<td>' + ordersCount + '</td>' +
              '<td><a href="/api/v1/accounts/' + accountId + '" class="btn" target="_blank">Raw JSON</a></td>' +
            '</tr>';
          }
          
          html += '</tbody></table>';
          contentDiv.innerHTML = html;
        } catch (err) {
          document.getElementById('accounts-content').innerHTML = 
            '<p style="color: var(--danger);">Error loading accounts: ' + err.message + '</p>';
        }
      }
      
      loadAccounts();
      setInterval(loadAccounts, 60000);
    </script>
`

const positionsPageContent = `
    <div class="card">
      <h1>Positions</h1>
      <p class="muted">View all open positions across accounts</p>
    </div>
    
    <div class="card">
      <h2>Select Account</h2>
      <div id="account-selector">Loading accounts...</div>
      <div id="positions-content" style="margin-top: 2rem;"></div>
    </div>
    
    <script>
      let selectedAccountId = null;
      
      async function loadAccounts() {
        try {
          const response = await fetch('/api/v1/accounts');
          const accounts = await response.json();
          const selectorDiv = document.getElementById('account-selector');
          
          if (!Array.isArray(accounts) || accounts.length === 0) {
            selectorDiv.innerHTML = '<p class="muted">No accounts found. Please authenticate first.</p>';
            return;
          }
          
          let html = '<select id="account-select" onchange="loadPositions()" style="padding: 0.5rem; font-size: 1rem; margin-top: 0.5rem; background: var(--panel-alt); color: var(--text); border: 1px solid var(--border); border-radius: 0.5rem; width: 100%%; max-width: 400px;">';
          html += '<option value="">Select an account...</option>';
          accounts.forEach(account => {
            const accountId = account.AccountID || account.account_id;
            const alias = account.AccountAlias || account.account_alias || 'N/A';
            html += '<option value="' + accountId + '">' + accountId + ' - ' + alias + '</option>';
          });
          html += '</select>';
          selectorDiv.innerHTML = html;
        } catch (err) {
          document.getElementById('account-selector').innerHTML = 
            '<p style="color: var(--danger);">Error loading accounts: ' + err.message + '</p>';
        }
      }
      
      async function loadPositions() {
        const select = document.getElementById('account-select');
        const accountId = select.value;
        if (!accountId) {
          document.getElementById('positions-content').innerHTML = '';
          return;
        }
        
        try {
          const response = await fetch('/api/v1/accounts/' + accountId + '/positions');
          const positions = await response.json();
          const contentDiv = document.getElementById('positions-content');
          
          if (!Array.isArray(positions) || positions.length === 0) {
            contentDiv.innerHTML = '<p class="muted">No positions found for this account.</p>';
            return;
          }
          
          let html = '<table><thead><tr><th>Symbol</th><th>Quantity</th><th>Avg Price</th><th>Current Price</th><th>Market Value</th><th>Unrealized P&L</th></tr></thead><tbody>';
          positions.forEach(pos => {
            const symbol = pos.Symbol || pos.symbol || 'N/A';
            const qty = pos.Quantity || pos.quantity || 0;
            const avgPrice = pos.AveragePrice || pos.average_price || 0;
            const currPrice = pos.CurrentPrice || pos.current_price || 0;
            const mktValue = pos.MarketValue || pos.market_value || 0;
            const unrealized = pos.UnrealizedProfitLoss || pos.unrealized_profit_loss || 0;
            const pnlClass = unrealized >= 0 ? 'positive' : 'negative';
            
            html += '<tr>' +
              '<td><code>' + symbol + '</code></td>' +
              '<td>' + qty + '</td>' +
              '<td>$' + avgPrice.toFixed(2) + '</td>' +
              '<td>$' + currPrice.toFixed(2) + '</td>' +
              '<td>$' + mktValue.toFixed(2) + '</td>' +
              '<td class="' + pnlClass + '">$' + unrealized.toFixed(2) + '</td>' +
            '</tr>';
          });
          html += '</tbody></table>';
          contentDiv.innerHTML = html;
        } catch (err) {
          document.getElementById('positions-content').innerHTML = 
            '<p style="color: var(--danger);">Error loading positions: ' + err.message + '</p>';
        }
      }
      
      loadAccounts();
    </script>
`

const authPageContent = `
    <div class="card">
      <h1>TradeStation Authentication</h1>
      <p class="muted">Manage your TradeStation API authentication and connection status</p>
    </div>
    
    <div class="card">
      <h2>Current Status</h2>
      <div id="current-auth-status">Loading...</div>
    </div>
    
    <div class="card">
      <h2>Actions</h2>
      <div style="display: flex; gap: 1rem; margin-top: 1rem;">
        <button class="btn btn-primary" onclick="initiateAuth()">Start Authentication</button>
        <button class="btn" onclick="forceReAuth()">Force Re-authentication</button>
        <button class="btn" onclick="refreshTokens()">Refresh Tokens</button>
      </div>
      <div id="auth-result" style="margin-top: 1.5rem;"></div>
    </div>
    
    <div class="card">
      <h2>Debug Information</h2>
      <details style="margin-top: 1rem;">
        <summary style="cursor: pointer; color: var(--accent);">View Raw Auth Status JSON</summary>
        <pre id="raw-auth-status" style="margin-top: 1rem;">Loading...</pre>
      </details>
    </div>
    
    <script>
      async function loadAuthStatus() {
        try {
          const response = await fetch('/api/v1/auth/status');
          const data = await response.json();
          const statusDiv = document.getElementById('current-auth-status');
          const rawDiv = document.getElementById('raw-auth-status');
          
          // Update raw JSON
          rawDiv.textContent = JSON.stringify(data, null, 2);
          
          // Build status display
          let html = '<div style="display: grid; grid-template-columns: repeat(auto-fit, minmax(200px, 1fr)); gap: 1rem;">';
          
          // Access Token Status
          html += '<div style="padding: 1rem; background: var(--panel-alt); border-radius: 0.5rem;">';
          html += '<div class="stat-label">Access Token</div>';
          html += '<div class="stat-value" style="font-size: 1.5rem;">';
          html += data.access_token_valid ? 
            '<span class="status-badge valid">Valid</span>' : 
            '<span class="status-badge invalid">Invalid</span>';
          html += '</div>';
          if (data.access_token_expires_at) {
            const expiresAt = new Date(data.access_token_expires_at);
            const now = new Date();
            const mins = Math.floor((expiresAt - now) / 60000);
            html += '<div style="margin-top: 0.5rem; font-size: 0.75rem; color: var(--muted);">';
            html += 'Expires in: ' + mins + ' minutes';
            html += '</div>';
          }
          html += '</div>';
          
          // Refresh Token Status
          html += '<div style="padding: 1rem; background: var(--panel-alt); border-radius: 0.5rem;">';
          html += '<div class="stat-label">Refresh Token</div>';
          html += '<div class="stat-value" style="font-size: 1.5rem;">';
          html += data.refresh_token_present ? 
            '<span class="status-badge valid">Present</span>' : 
            '<span class="status-badge invalid">Missing</span>';
          html += '</div>';
          if (data.refresh_token_last_update) {
            const lastUpdate = new Date(data.refresh_token_last_update);
            const now = new Date();
            const diffMins = Math.floor((now - lastUpdate) / 60000);
            html += '<div style="margin-top: 0.5rem; font-size: 0.75rem; color: var(--muted);">';
            html += 'Last update: ' + diffMins + ' minutes ago';
            html += '</div>';
          }
          html += '</div>';
          
          // Overall Status
          html += '<div style="padding: 1rem; background: var(--panel-alt); border-radius: 0.5rem;">';
          html += '<div class="stat-label">Overall Status</div>';
          html += '<div class="stat-value" style="font-size: 1.5rem;">';
          if (data.requires_interaction) {
            html += '<span class="status-badge invalid">Auth Required</span>';
          } else if (data.access_token_valid) {
            html += '<span class="status-badge valid">Authenticated</span>';
          } else {
            html += '<span class="status-badge invalid">Not Authenticated</span>';
          }
          html += '</div>';
          html += '</div>';
          
          html += '</div>';
          statusDiv.innerHTML = html;
        } catch (err) {
          document.getElementById('current-auth-status').innerHTML = 
            '<p style="color: var(--danger);">Error loading status: ' + err.message + '</p>';
        }
      }
      
      async function initiateAuth() {
        const resultDiv = document.getElementById('auth-result');
        resultDiv.innerHTML = '<p class="muted">Initiating authentication...</p>';
        
        try {
          const response = await fetch('/api/v1/auth', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({
              force: false,
              no_browser: true,
              callback_port: '3000'
            })
          });
          
          if (!response.ok) {
            throw new Error('Auth request failed: ' + response.statusText);
          }
          
          const data = await response.json();
          
          if (data.authorization_url) {
            resultDiv.innerHTML = '<div style="padding: 1rem; background: rgba(108,123,255,.15); border-radius: 0.5rem; margin-top: 1rem;">' +
              '<p><strong>Authorization URL received!</strong></p>' +
              '<p>Opening authorization window...</p>' +
              '<p><a href="' + data.authorization_url + '" target="_blank" style="color: var(--accent);">Click here if the popup was blocked</a></p>' +
              '</div>';
            window.open(data.authorization_url, 'tradestation-auth', 'width=600,height=700');
            setTimeout(loadAuthStatus, 3000);
          } else {
            resultDiv.innerHTML = '<div style="padding: 1rem; background: rgba(255,179,71,.15); border-radius: 0.5rem; margin-top: 1rem;">' +
              '<p>No authorization URL available. You may already be authenticated.</p>' +
              '</div>';
            loadAuthStatus();
          }
        } catch (err) {
          resultDiv.innerHTML = '<div style="padding: 1rem; background: rgba(255,107,138,.15); border-radius: 0.5rem; margin-top: 1rem;">' +
            '<p style="color: var(--danger);"><strong>Error:</strong> ' + err.message + '</p>' +
            '</div>';
        }
      }
      
      async function forceReAuth() {
        const resultDiv = document.getElementById('auth-result');
        resultDiv.innerHTML = '<p class="muted">Forcing re-authentication...</p>';
        
        try {
          const response = await fetch('/api/v1/auth', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({
              force: true,
              no_browser: true,
              callback_port: '3000'
            })
          });
          
          if (!response.ok) {
            throw new Error('Auth request failed: ' + response.statusText);
          }
          
          const data = await response.json();
          
          if (data.authorization_url) {
            resultDiv.innerHTML = '<div style="padding: 1rem; background: rgba(108,123,255,.15); border-radius: 0.5rem; margin-top: 1rem;">' +
              '<p><strong>Re-authentication initiated!</strong></p>' +
              '<p>Opening authorization window...</p>' +
              '<p><a href="' + data.authorization_url + '" target="_blank" style="color: var(--accent);">Click here if the popup was blocked</a></p>' +
              '</div>';
            window.open(data.authorization_url, 'tradestation-auth', 'width=600,height=700');
            setTimeout(loadAuthStatus, 3000);
          } else {
            resultDiv.innerHTML = '<div style="padding: 1rem; background: rgba(255,179,71,.15); border-radius: 0.5rem; margin-top: 1rem;">' +
              '<p>No authorization URL available.</p>' +
              '</div>';
            loadAuthStatus();
          }
        } catch (err) {
          resultDiv.innerHTML = '<div style="padding: 1rem; background: rgba(255,107,138,.15); border-radius: 0.5rem; margin-top: 1rem;">' +
            '<p style="color: var(--danger);"><strong>Error:</strong> ' + err.message + '</p>' +
            '</div>';
        }
      }
      
      async function refreshTokens() {
        const resultDiv = document.getElementById('auth-result');
        resultDiv.innerHTML = '<p class="muted">Refreshing tokens...</p>';
        
        try {
          // Call CheckAuth which will refresh tokens if needed
          const response = await fetch('/api/v1/auth/status');
          if (!response.ok) {
            throw new Error('Token refresh failed: ' + response.statusText);
          }
          
          resultDiv.innerHTML = '<div style="padding: 1rem; background: rgba(92,227,185,.15); border-radius: 0.5rem; margin-top: 1rem;">' +
            '<p style="color: var(--positive);"><strong>Tokens refreshed!</strong></p>' +
            '</div>';
          loadAuthStatus();
        } catch (err) {
          resultDiv.innerHTML = '<div style="padding: 1rem; background: rgba(255,107,138,.15); border-radius: 0.5rem; margin-top: 1rem;">' +
            '<p style="color: var(--danger);"><strong>Error:</strong> ' + err.message + '</p>' +
            '</div>';
        }
      }
      
      loadAuthStatus();
      setInterval(loadAuthStatus, 30000);
    </script>
`
