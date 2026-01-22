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
          
          let html = '<table><thead><tr><th></th><th>Account ID</th><th>Type</th><th>Alias</th><th>Buying Power</th><th>Equity</th><th>Cash</th><th>Positions</th><th>Orders</th><th>Actions</th></tr></thead><tbody>';
          
          for (const account of accounts) {
            const accountId = account.AccountID || account.account_id || 'N/A';
            const accountType = account.AccountType || account.account_type || 'N/A';
            const alias = account.AccountAlias || account.account_alias || 'N/A';
            
            // Fetch balance, positions, and orders for each account
            let buyingPower = '-';
            let equity = '-';
            let cash = '-';
            let marketValue = '-';
            let todaysPnL = '-';
            let unrealizedPnL = '-';
            let positionsCount = '-';
            let ordersCount = '-';
            let balanceData = null;
            let positionsData = [];
            let ordersData = [];
            
            try {
              const balanceResp = await fetch('/api/v1/accounts/' + accountId + '/balances');
              if (balanceResp.ok) {
                balanceData = await balanceResp.json();
                if (balanceData.BuyingPower) buyingPower = '$' + balanceData.BuyingPower.toLocaleString('en-US', {minimumFractionDigits: 2, maximumFractionDigits: 2});
                if (balanceData.Equity) equity = '$' + balanceData.Equity.toLocaleString('en-US', {minimumFractionDigits: 2, maximumFractionDigits: 2});
                if (balanceData.CashBalance) cash = '$' + balanceData.CashBalance.toLocaleString('en-US', {minimumFractionDigits: 2, maximumFractionDigits: 2});
                if (balanceData.MarketValue) marketValue = '$' + balanceData.MarketValue.toLocaleString('en-US', {minimumFractionDigits: 2, maximumFractionDigits: 2});
                if (balanceData.TodaysProfitLoss !== undefined) {
                  const pnl = balanceData.TodaysProfitLoss;
                  todaysPnL = (pnl >= 0 ? '+' : '') + '$' + pnl.toLocaleString('en-US', {minimumFractionDigits: 2, maximumFractionDigits: 2});
                }
                if (balanceData.UnrealizedProfitLoss !== undefined) {
                  const pnl = balanceData.UnrealizedProfitLoss;
                  unrealizedPnL = (pnl >= 0 ? '+' : '') + '$' + pnl.toLocaleString('en-US', {minimumFractionDigits: 2, maximumFractionDigits: 2});
                }
              }
              
              const posResp = await fetch('/api/v1/accounts/' + accountId + '/positions');
              if (posResp.ok) {
                positionsData = await posResp.json();
                if (Array.isArray(positionsData)) positionsCount = positionsData.length;
              }
              
              const ordersResp = await fetch('/api/v1/accounts/' + accountId + '/orders');
              if (ordersResp.ok) {
                ordersData = await ordersResp.json();
                if (Array.isArray(ordersData)) ordersCount = ordersData.length;
              }
            } catch (err) {
              console.error('Error fetching account details:', err);
            }
            
            const rowId = 'account-row-' + accountId.replace(/[^a-zA-Z0-9]/g, '-');
            const detailsId = 'account-details-' + accountId.replace(/[^a-zA-Z0-9]/g, '-');
            
            html += '<tr id="' + rowId + '">' +
              '<td><button class="btn" onclick="toggleAccountDetails(\'' + accountId + '\')" style="padding: 0.25rem 0.5rem; font-size: 0.75rem;">▼</button></td>' +
              '<td><code>' + accountId + '</code></td>' +
              '<td>' + accountType + '</td>' +
              '<td>' + alias + '</td>' +
              '<td>' + buyingPower + '</td>' +
              '<td>' + equity + '</td>' +
              '<td>' + cash + '</td>' +
              '<td>' + positionsCount + '</td>' +
              '<td>' + ordersCount + '</td>' +
              '<td><a href="/api/v1/accounts/' + accountId + '" class="btn" target="_blank" style="font-size: 0.75rem; padding: 0.25rem 0.5rem;">Raw JSON</a></td>' +
            '</tr>' +
            '<tr id="' + detailsId + '" style="display: none;"><td colspan="10">' +
              '<div style="padding: 1.5rem; background: var(--panel-alt); border-radius: 0.5rem; margin: 0.5rem 0;">' +
              '<div style="display: grid; grid-template-columns: repeat(auto-fit, minmax(250px, 1fr)); gap: 1rem; margin-bottom: 1.5rem;">' +
              '<div><div class="stat-label">Market Value</div><div class="stat-value">' + marketValue + '</div></div>' +
              '<div><div class="stat-label">Today\'s P&L</div><div class="stat-value" style="color: ' + (parseFloat(todaysPnL.replace(/[^0-9.-]/g, '')) >= 0 ? 'var(--positive)' : 'var(--danger)') + ';">' + todaysPnL + '</div></div>' +
              '<div><div class="stat-label">Unrealized P&L</div><div class="stat-value" style="color: ' + (parseFloat(unrealizedPnL.replace(/[^0-9.-]/g, '')) >= 0 ? 'var(--positive)' : 'var(--danger)') + ';">' + unrealizedPnL + '</div></div>' +
              '</div>' +
              '<div style="margin-top: 1rem;"><h3 style="font-size: 1rem; margin-bottom: 0.5rem;">Positions</h3>' +
              (positionsData.length > 0 ? 
                '<table style="font-size: 0.85rem;"><thead><tr><th>Symbol</th><th>Qty</th><th>Avg Price</th><th>Current Price</th><th>Market Value</th><th>Unrealized P&L</th></tr></thead><tbody>' +
                positionsData.map(pos => {
                  const sym = pos.Symbol || pos.symbol || 'N/A';
                  const qty = pos.Quantity || pos.quantity || 0;
                  const avg = pos.AveragePrice || pos.average_price || 0;
                  const curr = pos.CurrentPrice || pos.current_price || 0;
                  const mkt = pos.MarketValue || pos.market_value || 0;
                  const pnl = pos.UnrealizedProfitLoss || pos.unrealized_profit_loss || 0;
                  const pnlClass = pnl >= 0 ? 'positive' : 'negative';
                  return '<tr><td><code>' + sym + '</code></td><td>' + qty + '</td><td>$' + avg.toFixed(2) + '</td><td>$' + curr.toFixed(2) + '</td><td>$' + mkt.toFixed(2) + '</td><td class="' + pnlClass + '">$' + pnl.toFixed(2) + '</td></tr>';
                }).join('') +
                '</tbody></table>' :
                '<p class="muted">No positions</p>') +
              '</div>' +
              '<div style="margin-top: 1rem;"><h3 style="font-size: 1rem; margin-bottom: 0.5rem;">Recent Orders</h3>' +
              (ordersData.length > 0 ? 
                '<table style="font-size: 0.85rem;"><thead><tr><th>Order ID</th><th>Symbol</th><th>Type</th><th>Side</th><th>Status</th><th>Qty</th><th>Price</th></tr></thead><tbody>' +
                ordersData.slice(0, 10).map(order => {
                  const oid = order.OrderID || order.order_id || 'N/A';
                  // Extract symbol from first leg (like we do in orders page)
                  const leg = order.Legs && order.Legs.length > 0 ? order.Legs[0] : null;
                  const sym = leg ? (leg.Symbol || leg.symbol || 'N/A') : (order.Symbol || order.symbol || 'N/A');
                  const type = order.OrderType || order.order_type || 'N/A';
                  const side = leg ? (leg.BuyOrSell || leg.buy_or_sell || 'N/A') : 'N/A';
                  const status = order.Status || order.status || 'N/A';
                  const qty = leg ? (leg.QuantityOrdered || leg.quantity_ordered || 0) : 0;
                  const price = order.LimitPrice || order.limit_price || order.FilledPrice || order.filled_price || 0;
                  return '<tr><td><code style="font-size: 0.7rem;">' + oid.substring(0, 8) + '...</code></td><td>' + sym + '</td><td>' + type + '</td><td>' + side + '</td><td>' + status + '</td><td>' + qty + '</td><td>' + (price > 0 ? '$' + price.toFixed(2) : '—') + '</td></tr>';
                }).join('') +
                '</tbody></table>' :
                '<p class="muted">No orders</p>') +
              '</div>' +
              '</div>' +
            '</td></tr>';
          }
          
          html += '</tbody></table>';
          contentDiv.innerHTML = html;
          
          // Store account data for toggle function
          window.accountData = {};
          accounts.forEach(account => {
            const accountId = account.AccountID || account.account_id;
            window.accountData[accountId] = account;
          });
        } catch (err) {
          document.getElementById('accounts-content').innerHTML = 
            '<p style="color: var(--danger);">Error loading accounts: ' + err.message + '</p>';
        }
      }
      
      function toggleAccountDetails(accountId) {
        const detailsId = 'account-details-' + accountId.replace(/[^a-zA-Z0-9]/g, '-');
        const detailsRow = document.getElementById(detailsId);
        const button = event.target;
        if (detailsRow.style.display === 'none') {
          detailsRow.style.display = 'table-row';
          button.textContent = '▲';
        } else {
          detailsRow.style.display = 'none';
          button.textContent = '▼';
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
      
      let allAccountsList = [];
      
      async function loadAccounts() {
        try {
          const response = await fetch('/api/v1/accounts');
          allAccountsList = await response.json();
          const selectorDiv = document.getElementById('account-selector');
          
          if (!Array.isArray(allAccountsList) || allAccountsList.length === 0) {
            selectorDiv.innerHTML = '<p class="muted">No accounts found. Please authenticate first.</p>';
            return;
          }
          
          let html = '<select id="account-select" onchange="loadPositions()" style="padding: 0.5rem; font-size: 1rem; margin-top: 0.5rem; background: var(--panel-alt); color: var(--text); border: 1px solid var(--border); border-radius: 0.5rem; width: 100%%; max-width: 400px;">';
          html += '<option value="">Select an account...</option>';
          html += '<option value="ALL" selected>All Accounts</option>';
          allAccountsList.forEach(account => {
            const accountId = account.AccountID || account.account_id;
            const alias = account.AccountAlias || account.account_alias || 'N/A';
            html += '<option value="' + accountId + '">' + accountId + ' - ' + alias + '</option>';
          });
          html += '</select>';
          selectorDiv.innerHTML = html;
          
          // Auto-load positions for "All Accounts" on initial load
          if (document.getElementById('account-select').value === 'ALL') {
            loadPositions();
          }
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
        
        const contentDiv = document.getElementById('positions-content');
        contentDiv.innerHTML = '<p class="muted">Loading positions...</p>';
        
        try {
          let allPositions = [];
          
          if (accountId === 'ALL') {
            // Fetch positions from all accounts
            if (!Array.isArray(allAccountsList) || allAccountsList.length === 0) {
              contentDiv.innerHTML = '<p class="muted">No accounts available.</p>';
              return;
            }
            
            for (const account of allAccountsList) {
              const accId = account.AccountID || account.account_id;
              try {
                const response = await fetch('/api/v1/accounts/' + accId + '/positions');
                if (response.ok) {
                  const positions = await response.json();
                  if (Array.isArray(positions)) {
                    // Add account ID to each position
                    positions.forEach(pos => {
                      pos._accountId = accId;
                      pos._accountAlias = account.AccountAlias || account.account_alias || accId;
                    });
                    allPositions = allPositions.concat(positions);
                  }
                }
              } catch (err) {
                console.error('Error loading positions for account ' + accId + ':', err);
              }
            }
          } else {
            // Fetch positions from single account
            const response = await fetch('/api/v1/accounts/' + accountId + '/positions');
            const positions = await response.json();
            if (Array.isArray(positions)) {
              // Add account ID to each position
              const account = allAccountsList.find(a => (a.AccountID || a.account_id) === accountId);
              positions.forEach(pos => {
                pos._accountId = accountId;
                pos._accountAlias = account ? (account.AccountAlias || account.account_alias || accountId) : accountId;
              });
              allPositions = positions;
            }
          }
          
          if (!Array.isArray(allPositions) || allPositions.length === 0) {
            contentDiv.innerHTML = '<p class="muted">No positions found' + (accountId === 'ALL' ? ' across all accounts' : ' for this account') + '.</p>';
            return;
          }
          
          // Fetch live quotes for all symbols (make individual requests since endpoint handles single symbol)
          const symbols = [...new Set(allPositions.map(pos => pos.Symbol || pos.symbol).filter(s => s && s !== 'N/A'))];
          const quoteMap = {};
          if (symbols.length > 0) {
            try {
              // Fetch quotes for each symbol individually
              const quotePromises = symbols.map(async (symbol) => {
                try {
                  const quotesResponse = await fetch('/api/v1/quotes/' + encodeURIComponent(symbol));
                  if (quotesResponse.ok) {
                    const quote = await quotesResponse.json();
                    const sym = quote.Symbol || quote.symbol || symbol;
                    quoteMap[sym] = quote;
                  }
                } catch (err) {
                  console.error('Error fetching quote for ' + symbol + ':', err);
                }
              });
              
              // Wait for all quote requests to complete
              await Promise.all(quotePromises);
            } catch (err) {
              console.error('Error fetching quotes:', err);
            }
          }
          
          // Calculate totals
          let totalMarketValue = 0;
          let totalUnrealized = 0;
          
          // Group positions by symbol if showing all accounts
          const positionsBySymbol = {};
          if (accountId === 'ALL') {
            allPositions.forEach(pos => {
              const symbol = pos.Symbol || pos.symbol || 'N/A';
              if (!positionsBySymbol[symbol]) {
                positionsBySymbol[symbol] = [];
              }
              positionsBySymbol[symbol].push(pos);
            });
          }
          
          // Build table header
          let html = '<table><thead><tr>';
          if (accountId === 'ALL') {
            html += '<th>Account</th>';
          }
          html += '<th>Symbol</th><th>Quantity</th><th>Avg Price</th><th>Current Price</th><th>Market Value</th><th>Unrealized P&L</th><th>P&L %</th></tr></thead><tbody>';
          
          // Render positions
          if (accountId === 'ALL') {
            // Show all positions grouped by symbol
            Object.keys(positionsBySymbol).sort().forEach(symbol => {
              const symbolPositions = positionsBySymbol[symbol];
              symbolPositions.forEach((pos, idx) => {
                const accountId = pos._accountId || 'N/A';
                const accountAlias = pos._accountAlias || accountId;
                const qty = pos.Quantity || pos.quantity || 0;
                const avgPrice = pos.AveragePrice || pos.average_price || 0;
                let currPrice = pos.CurrentPrice || pos.current_price || 0;
                
                // Use live quote if available
                if (quoteMap[symbol]) {
                  const quote = quoteMap[symbol];
                  currPrice = quote.Last || quote.last || quote.Bid || quote.bid || currPrice;
                }
                
                const mktValue = pos.MarketValue || pos.market_value || (currPrice * qty);
                const unrealized = pos.UnrealizedProfitLoss || pos.unrealized_profit_loss || ((currPrice - avgPrice) * qty);
                const pnlPercent = avgPrice > 0 ? ((currPrice - avgPrice) / avgPrice * 100) : 0;
                const pnlClass = unrealized >= 0 ? 'positive' : 'negative';
                
                totalMarketValue += mktValue;
                totalUnrealized += unrealized;
                
                html += '<tr>' +
                  '<td><code style="font-size: 0.85rem;">' + accountId + '</code><br><span style="font-size: 0.75rem; color: var(--muted);">' + accountAlias + '</span></td>' +
                  '<td><code>' + symbol + '</code></td>' +
                  '<td>' + qty + '</td>' +
                  '<td>$' + avgPrice.toFixed(2) + '</td>' +
                  '<td><strong>$' + currPrice.toFixed(2) + '</strong></td>' +
                  '<td>$' + mktValue.toFixed(2) + '</td>' +
                  '<td class="' + pnlClass + '"><strong>$' + unrealized.toFixed(2) + '</strong></td>' +
                  '<td class="' + pnlClass + '">' + (pnlPercent >= 0 ? '+' : '') + pnlPercent.toFixed(2) + '%</td>' +
                '</tr>';
              });
            });
          } else {
            // Show positions for single account
            allPositions.forEach(pos => {
              const symbol = pos.Symbol || pos.symbol || 'N/A';
              const qty = pos.Quantity || pos.quantity || 0;
              const avgPrice = pos.AveragePrice || pos.average_price || 0;
              let currPrice = pos.CurrentPrice || pos.current_price || 0;
              
              // Use live quote if available
              if (quoteMap[symbol]) {
                const quote = quoteMap[symbol];
                currPrice = quote.Last || quote.last || quote.Bid || quote.bid || currPrice;
              }
              
              const mktValue = pos.MarketValue || pos.market_value || (currPrice * qty);
              const unrealized = pos.UnrealizedProfitLoss || pos.unrealized_profit_loss || ((currPrice - avgPrice) * qty);
              const pnlPercent = avgPrice > 0 ? ((currPrice - avgPrice) / avgPrice * 100) : 0;
              const pnlClass = unrealized >= 0 ? 'positive' : 'negative';
              
              totalMarketValue += mktValue;
              totalUnrealized += unrealized;
              
              html += '<tr>' +
                '<td><code>' + symbol + '</code></td>' +
                '<td>' + qty + '</td>' +
                '<td>$' + avgPrice.toFixed(2) + '</td>' +
                '<td><strong>$' + currPrice.toFixed(2) + '</strong></td>' +
                '<td>$' + mktValue.toFixed(2) + '</td>' +
                '<td class="' + pnlClass + '"><strong>$' + unrealized.toFixed(2) + '</strong></td>' +
                '<td class="' + pnlClass + '">' + (pnlPercent >= 0 ? '+' : '') + pnlPercent.toFixed(2) + '%</td>' +
              '</tr>';
            });
          }
          
          html += '</tbody></table>';
          
          // Add summary
          const summaryHtml = '<div style="margin-top: 1.5rem; padding: 1rem; background: var(--panel-alt); border-radius: 0.5rem; display: grid; grid-template-columns: repeat(auto-fit, minmax(200px, 1fr)); gap: 1rem;">' +
            '<div><div class="stat-label">Total Positions</div><div class="stat-value" style="font-size: 1.5rem;">' + allPositions.length + '</div></div>' +
            '<div><div class="stat-label">Total Market Value</div><div class="stat-value" style="font-size: 1.5rem;">$' + totalMarketValue.toLocaleString('en-US', {minimumFractionDigits: 2, maximumFractionDigits: 2}) + '</div></div>' +
            '<div><div class="stat-label">Total Unrealized P&L</div><div class="stat-value" style="font-size: 1.5rem; color: ' + (totalUnrealized >= 0 ? 'var(--positive)' : 'var(--danger)') + ';">' + 
              (totalUnrealized >= 0 ? '+' : '') + '$' + totalUnrealized.toLocaleString('en-US', {minimumFractionDigits: 2, maximumFractionDigits: 2}) + '</div></div>' +
            '</div>';
          
          contentDiv.innerHTML = summaryHtml + html;
        } catch (err) {
          document.getElementById('positions-content').innerHTML = 
            '<p style="color: var(--danger);">Error loading positions: ' + err.message + '</p>';
        }
      }
      
      // Auto-refresh positions every 60 seconds
      loadAccounts().then(() => {
        if (document.getElementById('account-select') && document.getElementById('account-select').value === 'ALL') {
          loadPositions();
        }
        setInterval(() => {
          if (document.getElementById('account-select') && document.getElementById('account-select').value) {
            loadPositions();
          }
        }, 60000);
      });
      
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

const ordersPageContent = `
    <div class="card">
      <div style="display: flex; justify-content: space-between; align-items: center; flex-wrap: wrap; gap: 1rem;">
        <div>
          <h1 style="margin: 0;">Order Management</h1>
          <p class="muted" style="margin: 0.5rem 0 0 0;">View and manage all TradeStation orders with filtering by status, symbol, account, and order type</p>
        </div>
        <a href="/orders/test" class="btn btn-primary" style="text-decoration: none; display: inline-block;">Order Entry</a>
      </div>
    </div>
    
    <div class="card">
      <div style="display: flex; flex-wrap: wrap; gap: 1rem; align-items: flex-end; margin-bottom: 1.5rem;">
        <div style="display: flex; flex-direction: column; gap: 0.5rem;">
          <label style="font-size: 0.75rem; color: var(--muted); text-transform: uppercase; letter-spacing: 0.1em;">Account</label>
          <select id="account-filter" style="padding: 0.5rem; background: var(--panel-alt); color: var(--text); border: 1px solid var(--border); border-radius: 0.5rem; min-width: 200px;">
            <option value="">All Accounts</option>
          </select>
        </div>
        <div style="display: flex; flex-direction: column; gap: 0.5rem;">
          <label style="font-size: 0.75rem; color: var(--muted); text-transform: uppercase; letter-spacing: 0.1em;">Status</label>
          <select id="status-filter" style="padding: 0.5rem; background: var(--panel-alt); color: var(--text); border: 1px solid var(--border); border-radius: 0.5rem; min-width: 200px;">
            <option value="">All Statuses</option>
            <option value="OPN">Open (OPN)</option>
            <option value="FLL">Filled (FLL)</option>
            <option value="CAN">Canceled (CAN)</option>
            <option value="REJ">Rejected (REJ)</option>
            <option value="FPR">Partial Fill Alive (FPR)</option>
            <option value="ACK">Received (ACK)</option>
          </select>
        </div>
        <div style="display: flex; flex-direction: column; gap: 0.5rem;">
          <label style="font-size: 0.75rem; color: var(--muted); text-transform: uppercase; letter-spacing: 0.1em;">Symbol</label>
          <input type="text" id="symbol-filter" placeholder="All symbols" style="padding: 0.5rem; background: var(--panel-alt); color: var(--text); border: 1px solid var(--border); border-radius: 0.5rem; min-width: 150px; text-transform: uppercase;">
        </div>
        <div style="display: flex; flex-direction: column; gap: 0.5rem;">
          <label style="font-size: 0.75rem; color: var(--muted); text-transform: uppercase; letter-spacing: 0.1em;">Side</label>
          <select id="side-filter" style="padding: 0.5rem; background: var(--panel-alt); color: var(--text); border: 1px solid var(--border); border-radius: 0.5rem; min-width: 150px;">
            <option value="">All Sides</option>
            <option value="BUY">BUY</option>
            <option value="SELL">SELL</option>
            <option value="BUYTOCOVER">BUYTOCOVER</option>
            <option value="SELLSHORT">SELLSHORT</option>
          </select>
        </div>
        <div style="display: flex; flex-direction: column; gap: 0.5rem;">
          <label style="font-size: 0.75rem; color: var(--muted); text-transform: uppercase; letter-spacing: 0.1em;">Order Type</label>
          <select id="order-type-filter" style="padding: 0.5rem; background: var(--panel-alt); color: var(--text); border: 1px solid var(--border); border-radius: 0.5rem; min-width: 150px;">
            <option value="">All Types</option>
            <option value="Market">Market</option>
            <option value="Limit">Limit</option>
            <option value="StopMarket">StopMarket</option>
            <option value="StopLimit">StopLimit</option>
          </select>
        </div>
        <button class="btn btn-primary" onclick="loadOrders()" style="margin-top: 1.5rem;">Refresh</button>
        <button class="btn" onclick="cancelAllOrders()" style="margin-top: 1.5rem;">Cancel All Open</button>
      </div>
      
      <div id="status-summary" style="margin-bottom: 1rem; padding: 1rem; background: var(--panel-alt); border-radius: 0.5rem; font-size: 0.85rem; color: var(--muted);">
        Loading status summary...
      </div>
      
      <div style="overflow-x: auto;">
        <table>
          <thead>
            <tr>
              <th>Order ID</th>
              <th>Account</th>
              <th>Symbol</th>
              <th>Type</th>
              <th>Side</th>
              <th>Status</th>
              <th>Qty Ordered</th>
              <th>Qty Filled</th>
              <th>Qty Remaining</th>
              <th>Price</th>
              <th>Filled Price</th>
              <th>Opened</th>
              <th>Closed</th>
              <th>Actions</th>
            </tr>
          </thead>
          <tbody id="orders-body">
            <tr><td colspan="14" class="muted" style="text-align: center; padding: 2rem;">Loading orders...</td></tr>
          </tbody>
        </table>
      </div>
    </div>
    
    <script>
      let allOrders = [];
      let accountsList = [];
      
      async function loadAccounts() {
        try {
          const response = await fetch('/api/v1/accounts', {
            headers: { 'Accept': 'application/json' }
          });
          accountsList = await response.json();
          const select = document.getElementById('account-filter');
          select.innerHTML = '<option value="">All Accounts</option>';
          if (Array.isArray(accountsList)) {
            accountsList.forEach(account => {
              const accountId = account.AccountID || account.account_id;
              const alias = account.AccountAlias || account.account_alias || '';
              const label = alias ? accountId + ' - ' + alias : accountId;
              select.innerHTML += '<option value="' + accountId + '">' + label + '</option>';
            });
          }
        } catch (err) {
          console.error('Error loading accounts:', err);
        }
      }
      
      async function loadOrders() {
        const accountFilter = document.getElementById('account-filter').value;
        const statusFilter = document.getElementById('status-filter').value;
        const symbolFilter = document.getElementById('symbol-filter').value.toUpperCase();
        const sideFilter = document.getElementById('side-filter').value;
        const orderTypeFilter = document.getElementById('order-type-filter').value;
        
        const tbody = document.getElementById('orders-body');
        tbody.innerHTML = '<tr><td colspan="14" class="muted" style="text-align: center; padding: 2rem;">Loading orders...</td></tr>';
        
        try {
          // Get all accounts or specific account
          const accountsToCheck = accountFilter ? 
            accountsList.filter(a => (a.AccountID || a.account_id) === accountFilter) : 
            accountsList;
          
          if (!Array.isArray(accountsToCheck) || accountsToCheck.length === 0) {
            tbody.innerHTML = '<tr><td colspan="14" class="muted" style="text-align: center; padding: 2rem;">No accounts found. Please authenticate first.</td></tr>';
            return;
          }
          
          // Fetch orders from all accounts
          allOrders = [];
          for (const account of accountsToCheck) {
            const accountId = account.AccountID || account.account_id;
            try {
              let url = '/api/v1/accounts/' + accountId + '/orders';
              if (statusFilter) {
                url += '?status=' + statusFilter;
              }
              const response = await fetch(url);
              if (response.ok) {
                const orders = await response.json();
                if (Array.isArray(orders)) {
                  orders.forEach(order => {
                    order._accountId = accountId;
                    allOrders.push(order);
                  });
                }
              }
            } catch (err) {
              console.error('Error loading orders for account ' + accountId + ':', err);
            }
          }
          
          // Apply filters and extract symbols from legs
          let filtered = allOrders.map(order => {
            // Extract symbol from first leg
            const leg = order.Legs && order.Legs.length > 0 ? order.Legs[0] : null;
            const symbol = leg ? (leg.Symbol || leg.symbol || 'N/A') : (order.Symbol || order.symbol || 'N/A');
            return { ...order, _extractedSymbol: symbol };
          });
          
          if (symbolFilter) {
            filtered = filtered.filter(o => (o._extractedSymbol || '').toUpperCase().includes(symbolFilter));
          }
          if (sideFilter) {
            filtered = filtered.filter(o => {
              const leg = o.Legs && o.Legs.length > 0 ? o.Legs[0] : null;
              const side = leg ? (leg.BuyOrSell || leg.buy_or_sell || '') : '';
              return side.toUpperCase() === sideFilter;
            });
          }
          if (orderTypeFilter) {
            filtered = filtered.filter(o => (o.OrderType || o.order_type || '') === orderTypeFilter);
          }
          
          // Sort orders: grouped orders together, then by group name, then by opened time
          filtered.sort((a, b) => {
            const groupA = (a.GroupName || a.group_name || '').toLowerCase();
            const groupB = (b.GroupName || b.group_name || '').toLowerCase();
            
            // If both have groups, sort by group name
            if (groupA && groupB) {
              if (groupA !== groupB) {
                return groupA.localeCompare(groupB);
              }
            } else if (groupA && !groupB) {
              return -1; // Grouped orders first
            } else if (!groupA && groupB) {
              return 1; // Non-grouped orders after
            }
            
            // Within same group (or both ungrouped), sort by opened time
            const timeA = a.OpenedDateTime || a.opened_date_time || a.OpenedAt || a.opened_at || '';
            const timeB = b.OpenedDateTime || b.opened_date_time || b.OpenedAt || b.opened_at || '';
            return timeB.localeCompare(timeA); // Most recent first
          });
          
          // Update status summary
          updateStatusSummary(filtered);
          
          // Render orders
          if (filtered.length === 0) {
            tbody.innerHTML = '<tr><td colspan="14" class="muted" style="text-align: center; padding: 2rem;">No orders found matching the selected filters.</td></tr>';
            return;
          }
          
          let html = '';
          let lastGroupName = null;
          filtered.forEach((order, index) => {
            const orderId = order.OrderID || order.order_id || 'N/A';
            const accountId = order._accountId || order.AccountID || order.account_id || 'N/A';
            const symbol = order._extractedSymbol || 'N/A';
            const orderType = order.OrderType || order.order_type || 'N/A';
            const status = order.Status || order.status || 'N/A';
            const statusDesc = order.StatusDescription || order.status_description || status;
            const groupName = order.GroupName || order.group_name || '';
            
            // Get leg information
            const leg = order.Legs && order.Legs.length > 0 ? order.Legs[0] : null;
            const side = leg ? (leg.BuyOrSell || leg.buy_or_sell || 'N/A') : 'N/A';
            const qtyOrdered = leg ? (leg.QuantityOrdered || leg.quantity_ordered || 0) : 0;
            const qtyFilled = leg ? (leg.ExecQuantity || leg.exec_quantity || leg.QuantityFilled || leg.quantity_filled || 0) : 0;
            const qtyRemaining = leg ? (leg.QuantityRemaining || leg.quantity_remaining || 0) : 0;
            
            const limitPrice = order.LimitPrice || order.limit_price || 0;
            const stopPrice = order.StopPrice || order.stop_price || 0;
            const filledPrice = order.FilledPrice || order.filled_price || 0;
            
            const openedAt = order.OpenedDateTime || order.opened_date_time || order.OpenedAt || order.opened_at;
            const closedAt = order.ClosedDateTime || order.closed_date_time || order.ClosedAt || order.closed_at;
            
            const openedStr = openedAt ? new Date(openedAt).toLocaleString() : '—';
            const closedStr = closedAt ? new Date(closedAt).toLocaleString() : '—';
            
            // Determine price to display
            let priceStr = '—';
            if (filledPrice > 0) {
              priceStr = '$' + filledPrice.toFixed(2);
            } else if (limitPrice > 0) {
              priceStr = '$' + limitPrice.toFixed(2);
            } else if (stopPrice > 0) {
              priceStr = 'Stop: $' + stopPrice.toFixed(2);
            }
            
            // Status badge
            const statusClass = getStatusClass(status);
            const statusBadge = '<span class="status-badge ' + statusClass + '">' + escapeHtml(statusDesc) + '</span>';
            
            // Cancel button (only for open orders)
            let cancelBtn = '—';
            if (isOpenStatus(status)) {
              cancelBtn = '<button class="cancel-btn" onclick="cancelOrder(\'' + escapeHtml(orderId) + '\', \'' + escapeHtml(symbol) + '\')">Cancel</button>';
            }
            
            // Determine if this is the first order in a new group
            const isNewGroup = groupName && groupName !== lastGroupName;
            const isGroupMember = groupName && groupName === lastGroupName;
            const isUngrouped = !groupName;
            
            if (isNewGroup) {
              lastGroupName = groupName;
            } else if (isUngrouped && lastGroupName) {
              // Transition from grouped to ungrouped - add spacing
              lastGroupName = null;
            }
            
            // Build row with group indicator
            let rowStyle = '';
            let groupIndicator = '';
            let groupLabel = '';
            
            if (groupName) {
              // Colored vertical bar indicator on the left
              rowStyle = 'border-left: 3px solid var(--accent); background: rgba(108,123,255,0.03);';
              if (isNewGroup) {
                // First row in group - show group label as a small badge
                groupLabel = '<span class="group-indicator-badge" title="Group: ' + escapeHtml(groupName) + '">' + escapeHtml(groupName) + '</span>';
              }
            }
            
            html += '<tr data-group="' + escapeHtml(groupName) + '" style="' + rowStyle + '">' +
              '<td style="position: relative;">' +
              (groupLabel ? groupLabel : '') +
              '<code>' + escapeHtml(orderId) + '</code>' +
              '</td>' +
              '<td>' + escapeHtml(accountId) + '</td>' +
              '<td><code>' + escapeHtml(symbol) + '</code></td>' +
              '<td>' + escapeHtml(orderType) + '</td>' +
              '<td>' + escapeHtml(side) + '</td>' +
              '<td>' + statusBadge + '</td>' +
              '<td>' + qtyOrdered + '</td>' +
              '<td>' + qtyFilled + '</td>' +
              '<td>' + qtyRemaining + '</td>' +
              '<td>' + priceStr + '</td>' +
              '<td>' + (filledPrice > 0 ? '$' + filledPrice.toFixed(2) : '—') + '</td>' +
              '<td style="font-size: 0.85rem; color: var(--muted);">' + openedStr + '</td>' +
              '<td style="font-size: 0.85rem; color: var(--muted);">' + closedStr + '</td>' +
              '<td>' + cancelBtn + '</td>' +
            '</tr>';
          });
          
          tbody.innerHTML = html;
        } catch (err) {
          tbody.innerHTML = '<tr><td colspan="14" style="color: var(--danger); text-align: center; padding: 2rem;">Error loading orders: ' + escapeHtml(err.message) + '</td></tr>';
        }
      }
      
      function getStatusClass(status) {
        const statusUpper = String(status).toUpperCase();
        if (statusUpper === 'FLL' || statusUpper === 'FILLED') return 'valid';
        if (statusUpper === 'OPN' || statusUpper === 'OPEN' || statusUpper === 'ACK' || statusUpper === 'FPR') return 'healthy';
        if (statusUpper === 'CAN' || statusUpper === 'CANCELED' || statusUpper === 'EXP' || statusUpper === 'EXPIRED') return 'muted';
        if (statusUpper === 'REJ' || statusUpper === 'REJECTED') return 'invalid';
        return 'muted';
      }
      
      function isOpenStatus(status) {
        const statusUpper = String(status).toUpperCase();
        return statusUpper === 'OPN' || statusUpper === 'OPEN' || 
               statusUpper === 'ACK' || statusUpper === 'FPR' || 
               statusUpper === 'DON' || statusUpper === 'QUEUED';
      }
      
      function updateStatusSummary(orders) {
        const summaryDiv = document.getElementById('status-summary');
        const statusCounts = {};
        orders.forEach(order => {
          const status = String(order.Status || order.status || 'UNKNOWN').toUpperCase();
          statusCounts[status] = (statusCounts[status] || 0) + 1;
        });
        
        const statusNames = {
          'OPN': 'Open',
          'FLL': 'Filled',
          'CAN': 'Canceled',
          'REJ': 'Rejected',
          'FPR': 'Partial Fill',
          'ACK': 'Received',
          'EXP': 'Expired',
          'FLP': 'Partial Fill',
          'UCH': 'Replaced',
          'UCN': 'Cancel Sent',
          'TSC': 'Trade Server Canceled',
          'RJC': 'Cancel Rejected',
          'DON': 'Queued',
          'RSN': 'Replace Sent',
          'CND': 'Condition Met',
          'OSO': 'OSO Order',
          'SUS': 'Suspended',
          'LAT': 'Too Late to Cancel',
          'BRO': 'Broken',
          'OUT': 'Out'
        };
        
        let html = '<strong>Status Summary:</strong> ';
        const parts = [];
        Object.keys(statusCounts).sort().forEach(status => {
          const name = statusNames[status] || status;
          parts.push(name + ': ' + statusCounts[status]);
        });
        html += parts.join(' • ') || 'No orders';
        summaryDiv.innerHTML = html;
      }
      
      async function cancelOrder(orderId, symbol) {
        if (!confirm('Cancel order ' + orderId + ' for ' + symbol + '?')) {
          return;
        }
        
        try {
          const response = await fetch('/api/v1/orders/' + encodeURIComponent(orderId), {
            method: 'DELETE'
          });
          
          if (response.ok || response.status === 204) {
            alert('Order canceled successfully');
            loadOrders();
          } else {
            const error = await response.text();
            alert('Failed to cancel order: ' + error);
          }
        } catch (err) {
          console.error('Failed to cancel order:', err);
          alert('Failed to cancel order. Check console for details.');
        }
      }
      
      async function cancelAllOrders() {
        if (!confirm('Cancel ALL open orders? This action cannot be undone.')) {
          return;
        }
        
        // Get all accounts
        const accountsToCheck = document.getElementById('account-filter').value ? 
          accountsList.filter(a => (a.AccountID || a.account_id) === document.getElementById('account-filter').value) : 
          accountsList;
        
        if (!Array.isArray(accountsToCheck) || accountsToCheck.length === 0) {
          alert('No accounts available');
          return;
        }
        
        let totalCanceled = 0;
        for (const account of accountsToCheck) {
          const accountId = account.AccountID || account.account_id;
          try {
            const response = await fetch('/api/v1/orders/cancel-all?account_id=' + encodeURIComponent(accountId), {
              method: 'DELETE'
            });
            if (response.ok) {
              const data = await response.json();
              totalCanceled += data.orders ? data.orders.length : 0;
            }
          } catch (err) {
            console.error('Error canceling orders for account ' + accountId + ':', err);
          }
        }
        
        alert('Canceled ' + totalCanceled + ' orders');
        loadOrders();
      }
      
      function escapeHtml(text) {
        const div = document.createElement('div');
        div.textContent = text;
        return div.innerHTML;
      }
      
      // Filter event listeners
      document.getElementById('account-filter').addEventListener('change', loadOrders);
      document.getElementById('status-filter').addEventListener('change', loadOrders);
      document.getElementById('symbol-filter').addEventListener('input', function(e) {
        e.target.value = e.target.value.toUpperCase();
        clearTimeout(window.symbolFilterTimeout);
        window.symbolFilterTimeout = setTimeout(loadOrders, 500);
      });
      document.getElementById('side-filter').addEventListener('change', loadOrders);
      document.getElementById('order-type-filter').addEventListener('change', loadOrders);
      
      // Initialize
      loadAccounts().then(() => {
        loadOrders();
        setInterval(loadOrders, 60000); // Auto-refresh every 60 seconds
      });
    </script>
    
    <style>
      .group-badge {
        display: inline-block;
        padding: 0.2rem 0.5rem;
        background: rgba(108,123,255,0.15);
        color: var(--accent);
        border-radius: 0.375rem;
        font-size: 0.7rem;
        font-weight: 500;
        margin-top: 0.25rem;
      }
      .cancel-btn {
        background: rgba(255,107,138,.15);
        border: 1px solid rgba(255,107,138,.3);
        border-radius: 0.5rem;
        padding: 0.3rem 0.7rem;
        color: var(--danger);
        font-size: 0.75rem;
        font-weight: 500;
        cursor: pointer;
        transition: all .2s;
      }
      .cancel-btn:hover {
        background: rgba(255,107,138,.25);
        border-color: var(--danger);
      }
      .group-indicator-badge {
        display: inline-block;
        position: absolute;
        left: -0.5rem;
        top: 50%;
        transform: translateY(-50%);
        background: var(--accent);
        color: var(--bg);
        font-size: 0.65rem;
        font-weight: 600;
        padding: 0.15rem 0.4rem;
        border-radius: 0.25rem;
        white-space: nowrap;
        max-width: 120px;
        overflow: hidden;
        text-overflow: ellipsis;
        box-shadow: 0 2px 4px rgba(0,0,0,0.2);
        z-index: 1;
        pointer-events: none;
      }
      tr[data-group]:not([data-group=""]) {
        border-left: 3px solid var(--accent);
        background: rgba(108,123,255,0.03);
      }
      tr[data-group]:not([data-group=""]):hover {
        background: rgba(108,123,255,0.08);
        border-left-color: var(--accent);
      }
      tr[data-group=""] {
        border-left: none;
        background: transparent;
      }
      tr[data-group=""]:hover {
        background: rgba(108,123,255,.08);
      }
      /* Add subtle spacing between groups */
      tr[data-group]:not([data-group=""]) + tr[data-group]:not([data-group=""]) {
        border-top: 1px solid rgba(108,123,255,0.1);
      }
      tr[data-group]:not([data-group=""]) + tr[data-group=""] {
        border-top: 1px solid rgba(255,255,255,0.05);
      }
    </style>
`

const marketDataPageContent = `
    <div class="card">
      <h1>Market Data Tester</h1>
      <p class="muted">Interactive tool to test all market data endpoints including quotes, bars, symbols, and options</p>
    </div>
    
    <div class="card">
      <div style="display: flex; gap: 0.5rem; margin-bottom: 1.5rem; border-bottom: 1px solid var(--border);">
        <button class="tab-btn active" onclick="switchTab('quotes')" id="tab-quotes">Quotes</button>
        <button class="tab-btn" onclick="switchTab('bars')" id="tab-bars">Historical Bars</button>
        <button class="tab-btn" onclick="switchTab('symbols')" id="tab-symbols">Symbol Info</button>
        <button class="tab-btn" onclick="switchTab('options')" id="tab-options">Options</button>
        <button class="tab-btn" onclick="switchTab('streaming')" id="tab-streaming">Streaming</button>
      </div>
      
      <!-- Quotes Tab -->
      <div id="tab-content-quotes" class="tab-content active">
        <h2>Quote Tester</h2>
        <div style="display: flex; gap: 1rem; margin-bottom: 1rem; align-items: flex-end;">
          <div style="flex: 1;">
            <label style="display: block; margin-bottom: 0.5rem; font-size: 0.85rem; color: var(--muted);">Symbols (comma-separated)</label>
            <input type="text" id="quote-symbols" placeholder="AAPL,MSFT,GOOGL" style="width: 100%; padding: 0.5rem; background: var(--panel-alt); color: var(--text); border: 1px solid var(--border); border-radius: 0.5rem; text-transform: uppercase;">
          </div>
          <button class="btn btn-primary" onclick="fetchQuotes()">Get Quotes</button>
        </div>
        <div id="quote-results" style="margin-top: 1rem;"></div>
      </div>
      
      <!-- Bars Tab -->
      <div id="tab-content-bars" class="tab-content">
        <h2>Historical Bars Tester</h2>
        <div style="display: grid; grid-template-columns: repeat(auto-fit, minmax(200px, 1fr)); gap: 1rem; margin-bottom: 1rem;">
          <div>
            <label style="display: block; margin-bottom: 0.5rem; font-size: 0.85rem; color: var(--muted);">Symbol</label>
            <input type="text" id="bars-symbol" placeholder="AAPL" style="width: 100%; padding: 0.5rem; background: var(--panel-alt); color: var(--text); border: 1px solid var(--border); border-radius: 0.5rem; text-transform: uppercase;">
          </div>
          <div>
            <label style="display: block; margin-bottom: 0.5rem; font-size: 0.85rem; color: var(--muted);">Interval</label>
            <input type="number" id="bars-interval" value="1" min="1" style="width: 100%; padding: 0.5rem; background: var(--panel-alt); color: var(--text); border: 1px solid var(--border); border-radius: 0.5rem;">
          </div>
          <div>
            <label style="display: block; margin-bottom: 0.5rem; font-size: 0.85rem; color: var(--muted);">Unit</label>
            <select id="bars-unit" style="width: 100%; padding: 0.5rem; background: var(--panel-alt); color: var(--text); border: 1px solid var(--border); border-radius: 0.5rem;">
              <option value="Minute">Minute</option>
              <option value="Daily" selected>Daily</option>
              <option value="Weekly">Weekly</option>
              <option value="Monthly">Monthly</option>
            </select>
          </div>
          <div>
            <label style="display: block; margin-bottom: 0.5rem; font-size: 0.85rem; color: var(--muted);">Bars Back</label>
            <input type="number" id="bars-back" value="100" min="1" style="width: 100%; padding: 0.5rem; background: var(--panel-alt); color: var(--text); border: 1px solid var(--border); border-radius: 0.5rem;">
          </div>
        </div>
        <button class="btn btn-primary" onclick="fetchBars()">Get Bars</button>
        <div id="bars-results" style="margin-top: 1rem;"></div>
      </div>
      
      <!-- Symbols Tab -->
      <div id="tab-content-symbols" class="tab-content">
        <h2>Symbol Info Tester</h2>
        <div style="display: flex; gap: 1rem; margin-bottom: 1rem; align-items: flex-end;">
          <div style="flex: 1;">
            <label style="display: block; margin-bottom: 0.5rem; font-size: 0.85rem; color: var(--muted);">Symbols (comma-separated)</label>
            <input type="text" id="symbols-input" placeholder="AAPL,MSFT,GOOGL" style="width: 100%; padding: 0.5rem; background: var(--panel-alt); color: var(--text); border: 1px solid var(--border); border-radius: 0.5rem; text-transform: uppercase;">
          </div>
          <button class="btn btn-primary" onclick="fetchSymbolInfo()">Get Symbol Info</button>
        </div>
        <div id="symbols-results" style="margin-top: 1rem;"></div>
      </div>
      
      <!-- Options Tab -->
      <div id="tab-content-options" class="tab-content">
        <h2>Options Data Tester</h2>
        <div style="display: flex; gap: 1rem; margin-bottom: 1rem; align-items: flex-end;">
          <div style="flex: 1;">
            <label style="display: block; margin-bottom: 0.5rem; font-size: 0.85rem; color: var(--muted);">Underlying Symbol</label>
            <input type="text" id="options-underlying" placeholder="AAPL" style="width: 100%; padding: 0.5rem; background: var(--panel-alt); color: var(--text); border: 1px solid var(--border); border-radius: 0.5rem; text-transform: uppercase;">
          </div>
          <button class="btn btn-primary" onclick="fetchOptionExpirations()">Get Expirations</button>
          <button class="btn" onclick="fetchOptionStrikes()">Get Strikes</button>
          <button class="btn" onclick="fetchSpreadTypes()">Get Spread Types</button>
        </div>
        <div id="options-results" style="margin-top: 1rem;"></div>
      </div>
      
      <!-- Streaming Tab -->
      <div id="tab-content-streaming" class="tab-content">
        <h2>Streaming Tester</h2>
        <div style="margin-bottom: 2rem;">
          <h3 style="font-size: 1rem; margin-bottom: 1rem;">Quote Stream</h3>
          <div style="display: flex; gap: 1rem; margin-bottom: 1rem; align-items: flex-end;">
            <div style="flex: 1;">
              <label style="display: block; margin-bottom: 0.5rem; font-size: 0.85rem; color: var(--muted);">Symbols (comma-separated)</label>
              <input type="text" id="stream-symbols" placeholder="AAPL,MSFT" style="width: 100%; padding: 0.5rem; background: var(--panel-alt); color: var(--text); border: 1px solid var(--border); border-radius: 0.5rem; text-transform: uppercase;">
            </div>
            <button class="btn btn-primary" onclick="startQuoteStream()">Start Quote Stream</button>
            <button class="btn" onclick="stopQuoteStream()">Stop Quote Stream</button>
          </div>
          <div id="stream-status" style="margin-bottom: 1rem; padding: 0.75rem; background: var(--panel-alt); border-radius: 0.5rem; font-size: 0.85rem;">
            <span id="stream-status-text">Not connected</span>
          </div>
          <div id="stream-results" style="max-height: 400px; overflow-y: auto; padding: 1rem; background: var(--panel-alt); border-radius: 0.5rem; font-family: monospace; font-size: 0.85rem;"></div>
        </div>
        
        <div style="margin-top: 2rem; border-top: 1px solid var(--border); padding-top: 2rem;">
          <h3 style="font-size: 1rem; margin-bottom: 1rem;">Bars Stream</h3>
          <div style="display: grid; grid-template-columns: repeat(auto-fit, minmax(200px, 1fr)); gap: 1rem; margin-bottom: 1rem;">
            <div>
              <label style="display: block; margin-bottom: 0.5rem; font-size: 0.85rem; color: var(--muted);">Symbol</label>
              <input type="text" id="bars-stream-symbol" placeholder="AAPL" style="width: 100%; padding: 0.5rem; background: var(--panel-alt); color: var(--text); border: 1px solid var(--border); border-radius: 0.5rem; text-transform: uppercase;">
            </div>
            <div>
              <label style="display: block; margin-bottom: 0.5rem; font-size: 0.85rem; color: var(--muted);">Interval</label>
              <input type="number" id="bars-stream-interval" value="1" min="1" style="width: 100%; padding: 0.5rem; background: var(--panel-alt); color: var(--text); border: 1px solid var(--border); border-radius: 0.5rem;">
            </div>
            <div>
              <label style="display: block; margin-bottom: 0.5rem; font-size: 0.85rem; color: var(--muted);">Unit</label>
              <select id="bars-stream-unit" style="width: 100%; padding: 0.5rem; background: var(--panel-alt); color: var(--text); border: 1px solid var(--border); border-radius: 0.5rem;">
                <option value="Minute" selected>Minute</option>
                <option value="Daily">Daily</option>
                <option value="Weekly">Weekly</option>
                <option value="Monthly">Monthly</option>
              </select>
            </div>
          </div>
          <button class="btn btn-primary" onclick="startBarsStream()">Start Bars Stream</button>
          <button class="btn" onclick="stopBarsStream()">Stop Bars Stream</button>
          <div id="bars-stream-status" style="margin-top: 1rem; padding: 0.75rem; background: var(--panel-alt); border-radius: 0.5rem; font-size: 0.85rem;">
            <span id="bars-stream-status-text">Not connected</span>
          </div>
          <div id="bars-stream-results" style="margin-top: 1rem; max-height: 400px; overflow-y: auto; padding: 1rem; background: var(--panel-alt); border-radius: 0.5rem; font-family: monospace; font-size: 0.85rem;"></div>
        </div>
      </div>
    </div>
    
    <script src="https://cdn.jsdelivr.net/npm/lightweight-charts@4.1.3/dist/lightweight-charts.standalone.production.js"></script>
    <script>
      let currentTab = 'quotes';
      let quoteStreamEventSource = null;
      let barsStreamEventSource = null;
      let barsChart = null;
      
      function switchTab(tabName) {
        currentTab = tabName;
        // Hide all tabs
        document.querySelectorAll('.tab-content').forEach(tab => {
          tab.classList.remove('active');
        });
        document.querySelectorAll('.tab-btn').forEach(btn => {
          btn.classList.remove('active');
        });
        // Show selected tab
        document.getElementById('tab-content-' + tabName).classList.add('active');
        document.getElementById('tab-' + tabName).classList.add('active');
      }
      
      async function fetchQuotes() {
        const symbols = document.getElementById('quote-symbols').value.trim().toUpperCase();
        if (!symbols) {
          alert('Please enter at least one symbol');
          return;
        }
        
        const resultsDiv = document.getElementById('quote-results');
        resultsDiv.innerHTML = '<p class="muted">Loading quotes...</p>';
        
        try {
          const symbolList = symbols.split(',').map(s => s.trim()).filter(s => s);
          const quotes = [];
          
          // Fetch quotes individually
          for (const symbol of symbolList) {
            try {
              const response = await fetch('/api/v1/quotes/' + encodeURIComponent(symbol));
              if (response.ok) {
                const quote = await response.json();
                quotes.push(quote);
              } else {
                quotes.push({ Symbol: symbol, Error: 'Not found' });
              }
            } catch (err) {
              quotes.push({ Symbol: symbol, Error: err.message });
            }
          }
          
          if (quotes.length === 0) {
            resultsDiv.innerHTML = '<p class="muted">No quotes found</p>';
            return;
          }
          
          let html = '<table><thead><tr><th>Symbol</th><th>Last</th><th>Bid</th><th>Ask</th><th>Volume</th><th>Change</th><th>Change %</th><th>High</th><th>Low</th></tr></thead><tbody>';
          quotes.forEach(quote => {
            if (quote.Error) {
              html += '<tr><td><code>' + quote.Symbol + '</code></td><td colspan="8" class="muted">' + quote.Error + '</td></tr>';
            } else {
              const last = quote.Last || quote.last || 0;
              const bid = quote.Bid || quote.bid || 0;
              const ask = quote.Ask || quote.ask || 0;
              const volume = quote.Volume || quote.volume || quote.PreviousVolume || quote.previous_volume || 0;
              const change = quote.NetChange || quote.net_change || quote.Change || quote.change || 0;
              const changePercent = quote.NetChangePct || quote.net_change_pct || quote.ChangePercent || quote.change_percent || 0;
              const high = quote.High || quote.high || 0;
              const low = quote.Low || quote.low || 0;
              const changeClass = change >= 0 ? 'positive' : 'negative';
              
              html += '<tr>' +
                '<td><code>' + (quote.Symbol || quote.symbol || 'N/A') + '</code></td>' +
                '<td><strong>$' + last.toFixed(2) + '</strong></td>' +
                '<td>$' + bid.toFixed(2) + '</td>' +
                '<td>$' + ask.toFixed(2) + '</td>' +
                '<td>' + volume.toLocaleString() + '</td>' +
                '<td class="' + changeClass + '">' + (change >= 0 ? '+' : '') + change.toFixed(2) + '</td>' +
                '<td class="' + changeClass + '">' + (changePercent >= 0 ? '+' : '') + changePercent.toFixed(2) + '%</td>' +
                '<td>$' + high.toFixed(2) + '</td>' +
                '<td>$' + low.toFixed(2) + '</td>' +
              '</tr>';
            }
          });
          html += '</tbody></table>';
          resultsDiv.innerHTML = html;
        } catch (err) {
          resultsDiv.innerHTML = '<p style="color: var(--danger);">Error: ' + escapeHtml(err.message) + '</p>';
        }
      }
      
      async function fetchBars() {
        const symbol = document.getElementById('bars-symbol').value.trim().toUpperCase();
        const interval = document.getElementById('bars-interval').value;
        const unit = document.getElementById('bars-unit').value;
        const barsBack = document.getElementById('bars-back').value;
        
        if (!symbol) {
          alert('Please enter a symbol');
          return;
        }
        
        const resultsDiv = document.getElementById('bars-results');
        resultsDiv.innerHTML = '<p class="muted">Loading bars...</p>';
        
        try {
          const url = '/api/v1/marketdata/bars/' + encodeURIComponent(symbol) + 
            '?interval=' + interval + '&unit=' + unit + '&barsback=' + barsBack;
          const response = await fetch(url);
          
          if (!response.ok) {
            const error = await response.json();
            throw new Error(error.error || 'Failed to fetch bars');
          }
          
          const data = await response.json();
          // TradeStation format: {"Bars": [...]}
          const bars = data.Bars || data.bars || [];
          
          if (bars.length === 0) {
            resultsDiv.innerHTML = '<p class="muted">No bars found</p>';
            return;
          }
          
          // Destroy existing chart
          if (barsChart) {
            barsChart.remove();
            barsChart = null;
          }
          
          // Create chart with more space
          const chartDiv = document.createElement('div');
          chartDiv.style.marginBottom = '1rem';
          chartDiv.innerHTML = '<div id="bars-chart-container" style="width: 100%; height: 600px;"></div>';
          resultsDiv.innerHTML = '';
          resultsDiv.appendChild(chartDiv);
          
          const chartContainer = document.getElementById('bars-chart-container');
          if (!chartContainer) {
            console.error('Chart container element not found!');
            return;
          }
          
          
          // Parse dates properly - handle TradeStation format (TimeStamp as ISO string or Epoch as number)
          const parseBarTime = (bar) => {
            // TradeStation format: TimeStamp is ISO string, Epoch is milliseconds
            if (bar.TimeStamp) {
              const ts = bar.TimeStamp;
              if (typeof ts === 'string') {
                const date = new Date(ts);
                if (!isNaN(date.getTime())) return date;
              }
            }
            // Fallback to Epoch (TradeStation provides this in milliseconds)
            if (bar.Epoch !== undefined && bar.Epoch !== null) {
              const epoch = typeof bar.Epoch === 'string' ? parseFloat(bar.Epoch) : bar.Epoch;
              if (!isNaN(epoch) && epoch > 0) {
                // Epoch is already in milliseconds in TradeStation format
                return new Date(epoch);
              }
            }
            // Last resort: try other common field names
            if (bar.Time) {
              const date = new Date(bar.Time);
              if (!isNaN(date.getTime())) return date;
            }
            return new Date();
          };
          
          // Sort bars chronologically (oldest to newest) - ensures left-to-right time progression
          // TradeStation may return bars in any order, so we always sort by timestamp
          const chronologicalBars = [...bars].sort((a, b) => {
            const timeA = parseBarTime(a).getTime();
            const timeB = parseBarTime(b).getTime();
            return timeA - timeB; // Ascending order (oldest first, newest last)
          });
          
          // Convert to TradingView format and filter invalid bars
          let lastValidClose = null;
          const chartData = chronologicalBars
            .map(b => {
              const date = parseBarTime(b);
              if (isNaN(date.getTime())) {
                console.error('Invalid timestamp for bar:', b);
                return null;
              }
              
              const open = parseFloat(b.Open || b.open || '0');
              const high = parseFloat(b.High || b.high || '0');
              const low = parseFloat(b.Low || b.low || '0');
              const close = parseFloat(b.Close || b.close || '0');
              
              // Use previous close if current bar has null/zero values
              const finalOpen = (open > 0 || high > 0 || low > 0 || close > 0) ? open : (lastValidClose || 0);
              const finalHigh = (high > 0) ? high : (lastValidClose || 0);
              const finalLow = (low > 0) ? low : (lastValidClose || 0);
              const finalClose = (close > 0) ? close : (lastValidClose || 0);
              
              if (finalClose > 0) {
                lastValidClose = finalClose;
              }
              
              // Check if bar has valid data
              if (finalOpen === 0 && finalHigh === 0 && finalLow === 0 && finalClose === 0) {
                return null; // Skip invalid bar
              }
              
              return {
                time: Math.floor(date.getTime() / 1000), // Convert to seconds for TradingView
                open: finalOpen,
                high: finalHigh,
                low: finalLow,
                close: finalClose
              };
            })
            .filter(d => d !== null); // Remove invalid bars
          
          // Check if we have valid data
          if (chartData.length === 0) {
            resultsDiv.innerHTML = '<p style="color: var(--danger);">No valid bar data found</p>';
            return;
          }
          
          // Create TradingView chart with basic configuration
          if (barsChart) {
            barsChart.remove();
            barsChart = null;
          }
          
          // Verify TradingView library is loaded
          if (typeof LightweightCharts === 'undefined') {
            console.error('TradingView Lightweight Charts library not loaded!');
            console.log('Available globals:', Object.keys(window).filter(k => k.toLowerCase().includes('chart') || k.toLowerCase().includes('lightweight')));
            resultsDiv.innerHTML = '<p style="color: var(--danger);">Error: Charting library failed to load. Please refresh the page.</p>';
            return;
          }
          
          console.log('LightweightCharts object:', LightweightCharts);
          console.log('LightweightCharts type:', typeof LightweightCharts);
          console.log('LightweightCharts keys:', Object.keys(LightweightCharts || {}));
          console.log('Has createChart?', typeof LightweightCharts?.createChart);
          console.log('LightweightCharts methods:', Object.keys(LightweightCharts || {}).filter(k => typeof LightweightCharts[k] === 'function'));
          
          // Create TradingView chart with time scale configuration for left-to-right chronological display
          try {
            barsChart = LightweightCharts.createChart(chartContainer, {
              layout: {
                background: { color: '#0f111a' },
                textColor: '#f4f5fb'
              },
              grid: {
                vertLines: { color: 'rgba(255,255,255,0.08)' },
                horzLines: { color: 'rgba(255,255,255,0.08)' }
              },
              width: chartContainer.clientWidth,
              height: 600,
              timeScale: {
                timeVisible: true,
                secondsVisible: false
              },
              crosshair: {
                mode: LightweightCharts.CrosshairMode.Normal
              }
            });
            console.log('TradingView chart created successfully');
            console.log('Chart object type:', typeof barsChart);
            console.log('Chart object keys:', Object.keys(barsChart || {}));
            console.log('Has addCandlestickSeries?', typeof barsChart?.addCandlestickSeries);
            console.log('Chart prototype:', Object.getPrototypeOf(barsChart || {}));
            console.log('addCandlestickSeries in chart?', 'addCandlestickSeries' in (barsChart || {}));
            
            // Check if method exists (may be on prototype, so check directly)
            if (!barsChart || typeof barsChart.addCandlestickSeries !== 'function') {
              // Try to get all properties including non-enumerable ones
              const allProps = [];
              let obj = barsChart;
              while (obj && obj !== Object.prototype) {
                allProps.push(...Object.getOwnPropertyNames(obj));
                obj = Object.getPrototypeOf(obj);
              }
              const methods = [...new Set(allProps)].filter(k => typeof barsChart[k] === 'function' && k.startsWith('add')).slice(0, 10);
              console.error('All chart properties:', allProps.slice(0, 30));
              console.error('Chart methods starting with "add":', methods);
              throw new Error('Chart object missing addCandlestickSeries method. Methods starting with "add": ' + methods.join(', ') + '. Please check TradingView library version.');
            }
            
            // Add candlestick series
            const candlestickSeries = barsChart.addCandlestickSeries({
              upColor: '#5ce3b9',
              downColor: '#ff6b8a',
              borderVisible: true,
              wickUpColor: '#5ce3b9',
              wickDownColor: '#ff6b8a'
            });
            
            // Set data (already sorted chronologically - oldest to newest)
            candlestickSeries.setData(chartData);
            console.log('Chart data set:', chartData.length, 'bars');
          } catch (error) {
            console.error('Failed to create TradingView chart:', error);
            console.error('Error details:', error.stack);
            resultsDiv.innerHTML = '<p style="color: var(--danger);">Error creating chart: ' + error.message + '</p>';
            return;
          }
          
          // Add data table with all TradeStation fields
          const tableDiv = document.createElement('div');
          tableDiv.style.marginTop = '1rem';
          tableDiv.style.overflowX = 'auto';
          let tableHtml = '<table style="font-size: 0.85rem; width: 100%;"><thead><tr>' +
            '<th>Time</th><th>Open</th><th>High</th><th>Low</th><th>Close</th>' +
            '<th>Total Volume</th><th>Bar Status</th>' +
            '<th>Up Ticks</th><th>Up Volume</th><th>Down Ticks</th><th>Down Volume</th>' +
            '<th>Total Ticks</th><th>Unchanged Ticks</th><th>Unchanged Volume</th>' +
            '<th>Open Interest</th><th>Is Realtime</th><th>End of History</th>' +
            '</tr></thead><tbody>';
          chronologicalBars.slice(-20).forEach(bar => {
            const date = parseBarTime(bar);
            const time = date.toLocaleString();
            const open = parseFloat(bar.Open || bar.open || 0);
            const high = parseFloat(bar.High || bar.high || 0);
            const low = parseFloat(bar.Low || bar.low || 0);
            const close = parseFloat(bar.Close || bar.close || 0);
            const totalVolume = bar.TotalVolume || bar.total_volume || bar.Volume || bar.volume || '0';
            const barStatus = bar.BarStatus || bar.bar_status || bar.Status || bar.status || '—';
            const upTicks = bar.UpTicks || bar.up_ticks || 0;
            const upVolume = bar.UpVolume || bar.up_volume || 0;
            const downTicks = bar.DownTicks || bar.down_ticks || 0;
            const downVolume = bar.DownVolume || bar.down_volume || 0;
            const totalTicks = bar.TotalTicks || bar.total_ticks || 0;
            const unchangedTicks = bar.UnchangedTicks || bar.unchanged_ticks || 0;
            const unchangedVolume = bar.UnchangedVolume || bar.unchanged_volume || 0;
            const openInterest = bar.OpenInterest || bar.open_interest || '0';
            const isRealtime = bar.IsRealtime || bar.is_realtime || false;
            const isEndOfHistory = bar.IsEndOfHistory || bar.is_end_of_history || false;
            
            tableHtml += '<tr>' +
              '<td>' + time + '</td>' +
              '<td>$' + open.toFixed(2) + '</td>' +
              '<td>$' + high.toFixed(2) + '</td>' +
              '<td>$' + low.toFixed(2) + '</td>' +
              '<td>$' + close.toFixed(2) + '</td>' +
              '<td>' + parseFloat(totalVolume).toLocaleString() + '</td>' +
              '<td>' + escapeHtml(String(barStatus)) + '</td>' +
              '<td>' + upTicks.toLocaleString() + '</td>' +
              '<td>' + upVolume.toLocaleString() + '</td>' +
              '<td>' + downTicks.toLocaleString() + '</td>' +
              '<td>' + downVolume.toLocaleString() + '</td>' +
              '<td>' + totalTicks.toLocaleString() + '</td>' +
              '<td>' + unchangedTicks.toLocaleString() + '</td>' +
              '<td>' + unchangedVolume.toLocaleString() + '</td>' +
              '<td>' + parseFloat(openInterest).toLocaleString() + '</td>' +
              '<td>' + (isRealtime ? 'Yes' : 'No') + '</td>' +
              '<td>' + (isEndOfHistory ? 'Yes' : 'No') + '</td>' +
            '</tr>';
          });
          tableHtml += '</tbody></table>';
          tableDiv.innerHTML = tableHtml;
          resultsDiv.appendChild(tableDiv);
        } catch (err) {
          resultsDiv.innerHTML = '<p style="color: var(--danger);">Error: ' + escapeHtml(err.message) + '</p>';
        }
      }
      
      async function fetchSymbolInfo() {
        const symbols = document.getElementById('symbols-input').value.trim().toUpperCase();
        if (!symbols) {
          alert('Please enter at least one symbol');
          return;
        }
        
        const resultsDiv = document.getElementById('symbols-results');
        resultsDiv.innerHTML = '<p class="muted">Loading symbol info...</p>';
        
        try {
          const symbolList = symbols.split(',').map(s => s.trim()).filter(s => s);
          const url = '/api/v1/marketdata/symbols/' + symbolList.join(',');
          const response = await fetch(url);
          
          if (!response.ok) {
            const error = await response.json();
            throw new Error(error.error || 'Failed to fetch symbol info');
          }
          
          const data = await response.json();
          // TradeStation format: {"Symbols": [...], "Errors": []}
          const symbolInfo = data.Symbols || data.symbols || [];
          const errors = data.Errors || data.errors || [];
          
          if (symbolInfo.length === 0 && errors.length === 0) {
            resultsDiv.innerHTML = '<p class="muted">No symbol info found</p>';
            return;
          }
          
          // Show errors if any
          let html = '';
          if (errors.length > 0) {
            html += '<div style="margin-bottom: 1rem; padding: 0.75rem; background: rgba(255,107,138,0.1); border: 1px solid rgba(255,107,138,0.3); border-radius: 0.5rem;">';
            html += '<strong style="color: var(--danger);">Errors:</strong><ul style="margin: 0.5rem 0 0 1.5rem; color: var(--danger);">';
            errors.forEach(err => {
              const errMsg = typeof err === 'string' ? err : (err.Error || err.error || JSON.stringify(err));
              html += '<li>' + escapeHtml(errMsg) + '</li>';
            });
            html += '</ul></div>';
          }
          
          if (symbolInfo.length > 0) {
            html += '<table style="font-size: 0.9rem;"><thead><tr><th>Symbol</th><th>Description</th><th>Asset Type</th><th>Exchange</th><th>Country</th><th>Currency</th><th>Root</th><th>Price Format</th><th>Quantity Format</th></tr></thead><tbody>';
            symbolInfo.forEach(sym => {
              const symbol = sym.Symbol || sym.symbol || 'N/A';
              const desc = sym.Description || sym.description || '—';
              const assetType = sym.AssetType || sym.asset_type || '—';
              const exchange = sym.Exchange || sym.exchange || '—';
              const country = sym.Country || sym.country || '—';
              const currency = sym.Currency || sym.currency || '—';
              const root = sym.Root || sym.root || '—';
              
              // Format PriceFormat info
              let priceFormatStr = '—';
              if (sym.PriceFormat || sym.price_format) {
                const pf = sym.PriceFormat || sym.price_format;
                const parts = [];
                if (pf.Format) parts.push('Format: ' + pf.Format);
                if (pf.Decimals) parts.push('Decimals: ' + pf.Decimals);
                if (pf.Fraction) parts.push('Fraction: ' + pf.Fraction);
                if (pf.SubFraction) parts.push('SubFraction: ' + pf.SubFraction);
                if (pf.Increment) parts.push('Increment: ' + pf.Increment);
                if (pf.PointValue) parts.push('PointValue: ' + pf.PointValue);
                priceFormatStr = parts.length > 0 ? parts.join(', ') : '—';
              }
              
              // Format QuantityFormat info
              let qtyFormatStr = '—';
              if (sym.QuantityFormat || sym.quantity_format) {
                const qf = sym.QuantityFormat || sym.quantity_format;
                const parts = [];
                if (qf.Format) parts.push('Format: ' + qf.Format);
                if (qf.Decimals) parts.push('Decimals: ' + qf.Decimals);
                if (qf.Increment) parts.push('Increment: ' + qf.Increment);
                if (qf.MinimumTradeQuantity) parts.push('MinQty: ' + qf.MinimumTradeQuantity);
                qtyFormatStr = parts.length > 0 ? parts.join(', ') : '—';
              }
              
              html += '<tr>' +
                '<td><code>' + escapeHtml(symbol) + '</code></td>' +
                '<td>' + escapeHtml(desc) + '</td>' +
                '<td>' + escapeHtml(assetType) + '</td>' +
                '<td>' + escapeHtml(exchange) + '</td>' +
                '<td>' + escapeHtml(country) + '</td>' +
                '<td>' + escapeHtml(currency) + '</td>' +
                '<td>' + escapeHtml(root) + '</td>' +
                '<td style="font-size: 0.8rem; color: var(--muted);">' + escapeHtml(priceFormatStr) + '</td>' +
                '<td style="font-size: 0.8rem; color: var(--muted);">' + escapeHtml(qtyFormatStr) + '</td>' +
              '</tr>';
              
              // Add row for futures-specific info if applicable
              if (assetType === 'FUTURE' || sym.FutureType || sym.future_type || sym.Underlying || sym.underlying) {
                const futureType = sym.FutureType || sym.future_type || '—';
                const underlying = sym.Underlying || sym.underlying || '—';
                if (futureType !== '—' || underlying !== '—') {
                  html += '<tr style="background: rgba(108,123,255,0.05);">' +
                    '<td colspan="2" style="font-size: 0.8rem; color: var(--muted);"><em>Future Details:</em></td>' +
                    '<td colspan="7" style="font-size: 0.8rem; color: var(--muted);">' +
                    (futureType !== '—' ? 'Type: ' + escapeHtml(futureType) : '') +
                    (underlying !== '—' ? (futureType !== '—' ? ' | ' : '') + 'Underlying: ' + escapeHtml(underlying) : '') +
                    '</td>' +
                  '</tr>';
                }
              }
            });
            html += '</tbody></table>';
          }
          
          resultsDiv.innerHTML = html;
        } catch (err) {
          resultsDiv.innerHTML = '<p style="color: var(--danger);">Error: ' + escapeHtml(err.message) + '</p>';
        }
      }
      
      async function fetchOptionExpirations() {
        const underlying = document.getElementById('options-underlying').value.trim().toUpperCase();
        if (!underlying) {
          alert('Please enter an underlying symbol');
          return;
        }
        
        const resultsDiv = document.getElementById('options-results');
        resultsDiv.innerHTML = '<p class="muted">Loading expirations...</p>';
        
        try {
          const response = await fetch('/api/v1/marketdata/options/expirations/' + encodeURIComponent(underlying));
          if (!response.ok) {
            let errorMsg = 'Failed to fetch expirations';
            try {
              const error = await response.json();
              errorMsg = error.error || errorMsg;
            } catch (e) {
              errorMsg = 'HTTP ' + response.status;
            }
            throw new Error(errorMsg);
          }
          
          const data = await response.json();
          // TradeStation format: {"Expirations": [...]}
          const expirations = data.Expirations || data.expirations || [];
          
          let html = '<h3>Expirations for ' + underlying + '</h3>';
          if (expirations.length === 0) {
            html += '<p class="muted">No expirations found</p>';
          } else {
            html += '<ul style="list-style: none; padding: 0;">';
            expirations.forEach(exp => {
              // TradeStation format: {"Date": "...", "Type": "..."}
              const date = exp.Date || exp.ExpirationDate || exp.expiration_date || 'N/A';
              const type = exp.Type || exp.type || '';
              const dateStr = typeof date === 'string' ? date : (date.toISOString ? date.toISOString() : String(date));
              html += '<li style="padding: 0.5rem; background: var(--panel-alt); border-radius: 0.5rem; margin-bottom: 0.5rem;">' + 
                      escapeHtml(dateStr) + (type ? ' <span style="color: var(--muted); font-size: 0.85rem;">(' + escapeHtml(type) + ')</span>' : '') + 
                      '</li>';
            });
            html += '</ul>';
          }
          resultsDiv.innerHTML = html;
        } catch (err) {
          resultsDiv.innerHTML = '<p style="color: var(--danger);">Error: ' + escapeHtml(err.message) + '</p>';
        }
      }
      
      async function fetchOptionStrikes() {
        const underlying = document.getElementById('options-underlying').value.trim().toUpperCase();
        if (!underlying) {
          alert('Please enter an underlying symbol');
          return;
        }
        
        const resultsDiv = document.getElementById('options-results');
        resultsDiv.innerHTML = '<p class="muted">Loading strikes...</p>';
        
        try {
          const response = await fetch('/api/v1/marketdata/options/strikes/' + encodeURIComponent(underlying));
          if (!response.ok) {
            let errorMsg = 'Failed to fetch strikes';
            try {
              const error = await response.json();
              errorMsg = error.error || errorMsg;
            } catch (e) {
              errorMsg = 'HTTP ' + response.status;
            }
            throw new Error(errorMsg);
          }
          
          const data = await response.json();
          // TradeStation format: {"SpreadType": "...", "Strikes": [[...]]}
          const spreadType = data.SpreadType || data.spread_type || '';
          const strikes = data.Strikes || data.strikes || [];
          
          let html = '<h3>Strikes for ' + underlying;
          if (spreadType) {
            html += ' <span style="color: var(--muted); font-size: 0.9rem;">(' + escapeHtml(spreadType) + ')</span>';
          }
          html += '</h3>';
          
          if (strikes.length === 0) {
            html += '<p class="muted">No strikes found</p>';
          } else {
            html += '<div style="display: grid; grid-template-columns: repeat(auto-fill, minmax(100px, 1fr)); gap: 0.5rem;">';
            // Strikes is an array of arrays (each inner array represents strikes for a single spread)
            strikes.forEach((strikeGroup, idx) => {
              if (Array.isArray(strikeGroup)) {
                strikeGroup.forEach(strike => {
                  const price = typeof strike === 'string' ? parseFloat(strike) : (typeof strike === 'number' ? strike : 0);
                  if (!isNaN(price) && price > 0) {
                    html += '<div style="padding: 0.5rem; background: var(--panel-alt); border-radius: 0.5rem; text-align: center;">$' + price.toFixed(2) + '</div>';
                  }
                });
              } else {
                // Fallback: if it's not nested, treat as single strike
                const price = typeof strikeGroup === 'string' ? parseFloat(strikeGroup) : (typeof strikeGroup === 'number' ? strikeGroup : 0);
                if (!isNaN(price) && price > 0) {
                  html += '<div style="padding: 0.5rem; background: var(--panel-alt); border-radius: 0.5rem; text-align: center;">$' + price.toFixed(2) + '</div>';
                }
              }
            });
            html += '</div>';
          }
          resultsDiv.innerHTML = html;
        } catch (err) {
          resultsDiv.innerHTML = '<p style="color: var(--danger);">Error: ' + escapeHtml(err.message) + '</p>';
        }
      }
      
      async function fetchSpreadTypes() {
        const resultsDiv = document.getElementById('options-results');
        resultsDiv.innerHTML = '<p class="muted">Loading spread types...</p>';
        
        try {
          const response = await fetch('/api/v1/marketdata/options/spreadtypes');
          if (!response.ok) {
            let errorMsg = 'Failed to fetch spread types';
            try {
              const error = await response.json();
              errorMsg = error.error || errorMsg;
            } catch (e) {
              errorMsg = 'HTTP ' + response.status;
            }
            throw new Error(errorMsg);
          }
          
          const data = await response.json();
          // TradeStation format: {"SpreadTypes": [...]}
          const spreadTypes = data.SpreadTypes || data.spread_types || [];
          
          let html = '<h3>Option Spread Types</h3>';
          if (spreadTypes.length === 0) {
            html += '<p class="muted">No spread types found</p>';
          } else {
            html += '<table><thead><tr><th>Name</th><th>Strike Interval</th><th>Expiration Interval</th></tr></thead><tbody>';
            spreadTypes.forEach(st => {
              // TradeStation format: {"Name": "...", "StrikeInterval": bool, "ExpirationInterval": bool}
              const name = st.Name || st.SpreadType || st.spread_type || 'N/A';
              const strikeInterval = st.StrikeInterval !== undefined ? st.StrikeInterval : (st.strike_interval !== undefined ? st.strike_interval : false);
              const expirationInterval = st.ExpirationInterval !== undefined ? st.ExpirationInterval : (st.expiration_interval !== undefined ? st.expiration_interval : false);
              html += '<tr>' +
                '<td><code>' + escapeHtml(String(name)) + '</code></td>' +
                '<td>' + (strikeInterval ? 'Yes' : 'No') + '</td>' +
                '<td>' + (expirationInterval ? 'Yes' : 'No') + '</td>' +
              '</tr>';
            });
            html += '</tbody></table>';
          }
          resultsDiv.innerHTML = html;
        } catch (err) {
          resultsDiv.innerHTML = '<p style="color: var(--danger);">Error: ' + escapeHtml(err.message) + '</p>';
        }
      }
      
      function startQuoteStream() {
        const symbols = document.getElementById('stream-symbols').value.trim().toUpperCase();
        if (!symbols) {
          alert('Please enter at least one symbol');
          return;
        }
        
        stopQuoteStream(); // Stop any existing stream
        
        const symbolList = symbols.split(',').map(s => s.trim()).filter(s => s);
        const url = '/api/v1/stream/marketdata/quotes/' + symbolList.join(',');
        
        quoteStreamEventSource = new EventSource(url);
        const resultsDiv = document.getElementById('stream-results');
        const statusText = document.getElementById('stream-status-text');
        
        statusText.textContent = 'Connecting...';
        statusText.style.color = 'var(--warning)';
        
        quoteStreamEventSource.onopen = () => {
          statusText.textContent = 'Connected - Streaming quotes for: ' + symbolList.join(', ');
          statusText.style.color = 'var(--positive)';
          resultsDiv.innerHTML = '<div style="color: var(--positive);">Stream started at ' + new Date().toLocaleTimeString() + '</div>';
        };
        
        quoteStreamEventSource.onmessage = (event) => {
          try {
            // Skip heartbeat messages
            if (!event.data || event.data.startsWith(':')) {
              return;
            }
            
            // SSE format is "data: {json}\n\n" - EventSource automatically extracts the data part
            // But we need to handle the JSON parsing carefully
            let data;
            try {
              data = JSON.parse(event.data);
            } catch (parseErr) {
              // If direct parsing fails, the data might be malformed
              // Try to clean it up - remove any leading/trailing whitespace or "data:" prefix
              let cleanedData = event.data.trim();
              if (cleanedData.startsWith('data:')) {
                cleanedData = cleanedData.substring(5).trim();
              }
              try {
                data = JSON.parse(cleanedData);
              } catch (e2) {
                // If still fails, log but don't show error to user (might be partial data)
                console.warn('Could not parse stream data:', cleanedData.substring(0, 100), e2);
                return;
              }
            }
            
            // Handle event messages
            if (data && typeof data === 'object' && data.event) {
              if (data.event === 'connected') {
                return; // Already handled in onopen
              }
              if (data.event === 'disconnected') {
                statusText.textContent = 'Disconnected';
                statusText.style.color = 'var(--muted)';
                return;
              }
              return;
            }
            
            // Handle quote data - GetQuotes returns a map {SYMBOL: QuoteData}
            if (!data || typeof data !== 'object' || Array.isArray(data)) {
              // If it's an array, something went wrong - skip it
              if (Array.isArray(data)) {
                console.warn('Received array instead of map in stream:', data);
                return;
              }
              return;
            }
            
            const time = new Date().toLocaleTimeString();
            let hasValidQuotes = false;
            
            Object.keys(data).forEach(symbol => {
              const quote = data[symbol];
              if (!quote || typeof quote !== 'object') {
                return;
              }
              
              const last = quote.Last || quote.last || 0;
              const bid = quote.Bid || quote.bid || 0;
              const ask = quote.Ask || quote.ask || 0;
              const volume = quote.Volume || quote.volume || 0;
              
              if (last === 0 && bid === 0 && ask === 0) {
                return; // Skip invalid entries
              }
              
              hasValidQuotes = true;
              resultsDiv.innerHTML = '<div style="margin-bottom: 0.5rem; padding: 0.5rem; background: rgba(108,123,255,0.1); border-radius: 0.25rem;">' +
                '<strong>' + symbol + '</strong> Last: $' + last.toFixed(2) + 
                ' | Bid: $' + bid.toFixed(2) + ' | Ask: $' + ask.toFixed(2) +
                (volume > 0 ? ' | Vol: ' + volume.toLocaleString() : '') +
                ' <span style="color: var(--muted); font-size: 0.75rem;">' + time + '</span>' +
                '</div>' + resultsDiv.innerHTML;
            });
            
            // Only keep messages if we had valid quotes
            if (hasValidQuotes) {
              // Keep only last 50 messages
              const messages = resultsDiv.querySelectorAll('div');
              if (messages.length > 50) {
                messages[messages.length - 1].remove();
              }
            }
          } catch (err) {
            // Silently handle errors - don't spam the UI
            console.error('Stream parse error:', err, 'Data length:', event.data ? event.data.length : 0);
          }
        };
        
        quoteStreamEventSource.onerror = (err) => {
          statusText.textContent = 'Connection error';
          statusText.style.color = 'var(--danger)';
          console.error('SSE error:', err);
        };
      }
      
      function stopQuoteStream() {
        if (quoteStreamEventSource) {
          quoteStreamEventSource.close();
          quoteStreamEventSource = null;
          document.getElementById('stream-status-text').textContent = 'Not connected';
          document.getElementById('stream-status-text').style.color = 'var(--muted)';
        }
      }
      
      function startBarsStream() {
        const symbol = document.getElementById('bars-stream-symbol').value.trim().toUpperCase();
        const interval = document.getElementById('bars-stream-interval').value;
        const unit = document.getElementById('bars-stream-unit').value;
        
        if (!symbol) {
          alert('Please enter a symbol');
          return;
        }
        
        stopBarsStream(); // Stop any existing stream
        
        const url = '/api/v1/stream/marketdata/bars/' + encodeURIComponent(symbol) + 
                    '?interval=' + interval + '&unit=' + unit;
        
        barsStreamEventSource = new EventSource(url);
        const resultsDiv = document.getElementById('bars-stream-results');
        const statusText = document.getElementById('bars-stream-status-text');
        
        statusText.textContent = 'Connecting...';
        statusText.style.color = 'var(--warning)';
        
        barsStreamEventSource.onopen = () => {
          statusText.textContent = 'Connected - Streaming bars for: ' + symbol;
          statusText.style.color = 'var(--positive)';
          resultsDiv.innerHTML = '<div style="color: var(--positive);">Stream started at ' + new Date().toLocaleTimeString() + '</div>';
        };
        
        barsStreamEventSource.onmessage = (event) => {
          try {
            // Skip heartbeat messages
            if (!event.data || event.data.startsWith(':')) {
              return;
            }
            
            const data = JSON.parse(event.data);
            
            // Handle connection event
            if (data.event === 'connected') {
              return; // Already handled in onopen
            }
            
            // Handle bar data - check for bar fields (Open, High, Low, Close)
            if (data && (data.Open !== undefined || data.High !== undefined || data.Low !== undefined || data.Close !== undefined)) {
              const bar = data;
              
              // Parse timestamp
              let barTime = new Date().toLocaleTimeString();
              if (bar.TimeStamp) {
                try {
                  barTime = new Date(bar.TimeStamp).toLocaleTimeString();
                } catch (e) {
                  // Use current time if parsing fails
                }
              } else if (bar.Epoch) {
                try {
                  barTime = new Date(parseFloat(bar.Epoch)).toLocaleTimeString();
                } catch (e) {
                  // Use current time if parsing fails
                }
              }
              
              const open = parseFloat(bar.Open || bar.open || 0);
              const high = parseFloat(bar.High || bar.high || 0);
              const low = parseFloat(bar.Low || bar.low || 0);
              const close = parseFloat(bar.Close || bar.close || 0);
              const volume = parseFloat(bar.TotalVolume || bar.total_volume || bar.Volume || bar.volume || 0);
              const barStatus = bar.BarStatus || bar.bar_status || bar.Status || bar.status || '—';
              
              const html = '<div style="margin-bottom: 0.5rem; padding: 0.5rem; background: rgba(108,123,255,0.05); border-radius: 0.25rem; border-left: 2px solid var(--accent);">' +
                '<strong>' + symbol + '</strong> ' +
                'O: $' + open.toFixed(2) + ' ' +
                'H: $' + high.toFixed(2) + ' ' +
                'L: $' + low.toFixed(2) + ' ' +
                'C: $' + close.toFixed(2) + ' ' +
                'V: ' + volume.toLocaleString() + ' ' +
                'Status: ' + escapeHtml(String(barStatus)) + ' ' +
                '<span style="color: var(--muted); font-size: 0.8rem;">(' + barTime + ')</span>' +
                '</div>';
              
              resultsDiv.innerHTML = html + resultsDiv.innerHTML;
              
              // Keep only last 50 entries
              const entries = resultsDiv.querySelectorAll('div');
              if (entries.length > 50) {
                entries[entries.length - 1].remove();
              }
            }
          } catch (err) {
            console.error('Error parsing bars stream data:', err, event.data);
          }
        };
        
        barsStreamEventSource.onerror = (err) => {
          console.error('Bars stream error:', err);
          
          // Check if the connection is closed
          if (barsStreamEventSource.readyState === EventSource.CLOSED) {
            statusText.textContent = 'Stream closed - attempting to reconnect...';
            statusText.style.color = 'var(--warning)';
            
            // Attempt to reconnect after a short delay
            setTimeout(() => {
              if (barsStreamEventSource && barsStreamEventSource.readyState === EventSource.CLOSED) {
                console.log('Attempting to reconnect bars stream...');
                stopBarsStream();
                startBarsStream();
              }
            }, 2000);
          } else {
            statusText.textContent = 'Stream error - check console';
            statusText.style.color = 'var(--danger)';
          }
        };
      }
      
      function stopBarsStream() {
        if (barsStreamEventSource) {
          barsStreamEventSource.close();
          barsStreamEventSource = null;
          document.getElementById('bars-stream-status-text').textContent = 'Not connected';
          document.getElementById('bars-stream-status-text').style.color = 'var(--muted)';
        }
      }
      
      function escapeHtml(text) {
        const div = document.createElement('div');
        div.textContent = text;
        return div.innerHTML;
      }
    </script>
    
    <style>
      .tab-btn {
        background: transparent;
        border: none;
        border-bottom: 2px solid transparent;
        padding: 0.75rem 1.5rem;
        color: var(--muted);
        cursor: pointer;
        font-size: 0.9rem;
        font-weight: 500;
        transition: all 0.2s;
      }
      .tab-btn:hover {
        color: var(--text);
        background: rgba(108,123,255,0.1);
      }
      .tab-btn.active {
        color: var(--accent);
        border-bottom-color: var(--accent);
      }
      .tab-content {
        display: none;
      }
      .tab-content.active {
        display: block;
      }
    </style>
`

const orderTesterPageContent = `
    <div class="card">
      <h1>Order Placement Tester</h1>
      <p class="muted">Interactive tool to test order placement endpoints. Preview orders before placing them.</p>
    </div>
    
    <div class="card">
      <div style="display: flex; gap: 0.5rem; margin-bottom: 1.5rem; border-bottom: 1px solid var(--border);">
        <button class="tab-btn active" onclick="switchOrderTab('single')" id="tab-single">Single Order</button>
        <button class="tab-btn" onclick="switchOrderTab('bracket')" id="tab-bracket">Bracket Order</button>
        <button class="tab-btn" onclick="switchOrderTab('oco')" id="tab-oco">OCO Order</button>
        <button class="tab-btn" onclick="switchOrderTab('group')" id="tab-group">Group Order</button>
        <button class="tab-btn" onclick="switchOrderTab('history')" id="tab-history">Order History</button>
      </div>
      
      <!-- Single Order Tab -->
      <div id="order-tab-single" class="tab-content active">
        <h2>Single Order Form</h2>
        <div style="display: grid; grid-template-columns: repeat(auto-fit, minmax(250px, 1fr)); gap: 1rem; margin-bottom: 1rem;">
          <div>
            <label style="display: block; margin-bottom: 0.5rem; font-size: 0.85rem; color: var(--muted);">Account ID *</label>
            <select id="single-account" style="width: 100%; padding: 0.5rem; background: var(--panel-alt); color: var(--text); border: 1px solid var(--border); border-radius: 0.5rem;">
              <option value="">Loading accounts...</option>
            </select>
          </div>
          <div>
            <label style="display: block; margin-bottom: 0.5rem; font-size: 0.85rem; color: var(--muted);">Symbol *</label>
            <input type="text" id="single-symbol" placeholder="AAPL" style="width: 100%; padding: 0.5rem; background: var(--panel-alt); color: var(--text); border: 1px solid var(--border); border-radius: 0.5rem; text-transform: uppercase;">
          </div>
          <div>
            <label style="display: block; margin-bottom: 0.5rem; font-size: 0.85rem; color: var(--muted);">Quantity *</label>
            <input type="number" id="single-quantity" placeholder="10" min="1" style="width: 100%; padding: 0.5rem; background: var(--panel-alt); color: var(--text); border: 1px solid var(--border); border-radius: 0.5rem;">
          </div>
          <div>
            <label style="display: block; margin-bottom: 0.5rem; font-size: 0.85rem; color: var(--muted);">Order Type *</label>
            <select id="single-order-type" style="width: 100%; padding: 0.5rem; background: var(--panel-alt); color: var(--text); border: 1px solid var(--border); border-radius: 0.5rem;" onchange="updateSingleOrderFields()">
              <option value="Market">Market</option>
              <option value="Limit">Limit</option>
              <option value="StopMarket">Stop Market</option>
              <option value="StopLimit">Stop Limit</option>
            </select>
          </div>
          <div>
            <label style="display: block; margin-bottom: 0.5rem; font-size: 0.85rem; color: var(--muted);">Trade Action *</label>
            <select id="single-action" style="width: 100%; padding: 0.5rem; background: var(--panel-alt); color: var(--text); border: 1px solid var(--border); border-radius: 0.5rem;">
              <option value="BUY">BUY</option>
              <option value="SELL">SELL</option>
              <option value="BUYTOCOVER">BUY TO COVER</option>
              <option value="SELLSHORT">SELL SHORT</option>
            </select>
          </div>
          <div id="single-limit-price-container" style="display: none;">
            <label style="display: block; margin-bottom: 0.5rem; font-size: 0.85rem; color: var(--muted);">Limit Price *</label>
            <input type="number" id="single-limit-price" step="0.01" placeholder="150.00" style="width: 100%; padding: 0.5rem; background: var(--panel-alt); color: var(--text); border: 1px solid var(--border); border-radius: 0.5rem;">
          </div>
          <div id="single-stop-price-container" style="display: none;">
            <label style="display: block; margin-bottom: 0.5rem; font-size: 0.85rem; color: var(--muted);">Stop Price *</label>
            <input type="number" id="single-stop-price" step="0.01" placeholder="145.00" style="width: 100%; padding: 0.5rem; background: var(--panel-alt); color: var(--text); border: 1px solid var(--border); border-radius: 0.5rem;">
          </div>
          <div>
            <label style="display: block; margin-bottom: 0.5rem; font-size: 0.85rem; color: var(--muted);">Time In Force *</label>
            <select id="single-duration" style="width: 100%; padding: 0.5rem; background: var(--panel-alt); color: var(--text); border: 1px solid var(--border); border-radius: 0.5rem;">
              <option value="DAY">DAY</option>
              <option value="GTC" selected>GTC (Good Till Canceled)</option>
              <option value="IOC">IOC (Immediate or Cancel)</option>
              <option value="FOK">FOK (Fill or Kill)</option>
            </select>
          </div>
          <div>
            <label style="display: block; margin-bottom: 0.5rem; font-size: 0.85rem; color: var(--muted);">Route</label>
            <input type="text" id="single-route" placeholder="Intelligent" value="Intelligent" style="width: 100%; padding: 0.5rem; background: var(--panel-alt); color: var(--text); border: 1px solid var(--border); border-radius: 0.5rem;">
          </div>
        </div>
        <div style="display: flex; gap: 1rem;">
          <button class="btn" onclick="previewSingleOrder()">Preview Order</button>
          <button class="btn btn-primary" onclick="placeSingleOrder()">Place Order</button>
        </div>
        <div id="single-order-results" style="margin-top: 1rem;"></div>
      </div>
      
      <!-- Bracket Order Tab -->
      <div id="order-tab-bracket" class="tab-content">
        <h2>Bracket Order Form</h2>
        <p class="muted" style="margin-bottom: 1rem;">Place an entry order with stop loss and optional target. All orders are for the same symbol and side.</p>
        <div style="display: grid; grid-template-columns: repeat(auto-fit, minmax(250px, 1fr)); gap: 1rem; margin-bottom: 1rem;">
          <div>
            <label style="display: block; margin-bottom: 0.5rem; font-size: 0.85rem; color: var(--muted);">Account ID *</label>
            <select id="bracket-account" style="width: 100%; padding: 0.5rem; background: var(--panel-alt); color: var(--text); border: 1px solid var(--border); border-radius: 0.5rem;">
              <option value="">Loading accounts...</option>
            </select>
          </div>
          <div>
            <label style="display: block; margin-bottom: 0.5rem; font-size: 0.85rem; color: var(--muted);">Symbol *</label>
            <input type="text" id="bracket-symbol" placeholder="AAPL" style="width: 100%; padding: 0.5rem; background: var(--panel-alt); color: var(--text); border: 1px solid var(--border); border-radius: 0.5rem; text-transform: uppercase;">
          </div>
          <div>
            <label style="display: block; margin-bottom: 0.5rem; font-size: 0.85rem; color: var(--muted);">Quantity *</label>
            <input type="number" id="bracket-quantity" placeholder="10" min="1" style="width: 100%; padding: 0.5rem; background: var(--panel-alt); color: var(--text); border: 1px solid var(--border); border-radius: 0.5rem;">
          </div>
          <div>
            <label style="display: block; margin-bottom: 0.5rem; font-size: 0.85rem; color: var(--muted);">Entry Price (Limit) *</label>
            <input type="number" id="bracket-entry" step="0.01" placeholder="150.00" style="width: 100%; padding: 0.5rem; background: var(--panel-alt); color: var(--text); border: 1px solid var(--border); border-radius: 0.5rem;">
          </div>
          <div>
            <label style="display: block; margin-bottom: 0.5rem; font-size: 0.85rem; color: var(--muted);">Stop Loss Price *</label>
            <input type="number" id="bracket-stop" step="0.01" placeholder="145.00" style="width: 100%; padding: 0.5rem; background: var(--panel-alt); color: var(--text); border: 1px solid var(--border); border-radius: 0.5rem;">
          </div>
          <div>
            <label style="display: block; margin-bottom: 0.5rem; font-size: 0.85rem; color: var(--muted);">Target Price (Optional)</label>
            <input type="number" id="bracket-target" step="0.01" placeholder="160.00" style="width: 100%; padding: 0.5rem; background: var(--panel-alt); color: var(--text); border: 1px solid var(--border); border-radius: 0.5rem;">
          </div>
          <div>
            <label style="display: block; margin-bottom: 0.5rem; font-size: 0.85rem; color: var(--muted);">Time In Force *</label>
            <select id="bracket-duration" style="width: 100%; padding: 0.5rem; background: var(--panel-alt); color: var(--text); border: 1px solid var(--border); border-radius: 0.5rem;">
              <option value="DAY">DAY</option>
              <option value="GTC" selected>GTC (Good Till Canceled)</option>
            </select>
          </div>
        </div>
        <div style="display: flex; gap: 1rem;">
          <button class="btn" onclick="previewBracketOrder()">Preview Order</button>
          <button class="btn btn-primary" onclick="placeBracketOrder()">Place Bracket Order</button>
        </div>
        <div id="bracket-order-results" style="margin-top: 1rem;"></div>
      </div>
      
      <!-- OCO Order Tab -->
      <div id="order-tab-oco" class="tab-content">
        <h2>OCO (One-Cancels-Other) Order Form</h2>
        <p class="muted" style="margin-bottom: 1rem;">Place multiple orders where if one is filled, the others are cancelled. Minimum 2 orders required.</p>
        <div style="margin-bottom: 1rem;">
          <label style="display: block; margin-bottom: 0.5rem; font-size: 0.85rem; color: var(--muted);">Account ID *</label>
          <select id="oco-account" style="width: 100%; max-width: 300px; padding: 0.5rem; background: var(--panel-alt); color: var(--text); border: 1px solid var(--border); border-radius: 0.5rem; margin-bottom: 1rem;">
            <option value="">Loading accounts...</option>
          </select>
        </div>
        <div id="oco-orders-container">
          <div class="oco-order-item" style="margin-bottom: 1rem; padding: 1rem; background: var(--panel-alt); border-radius: 0.5rem; border: 1px solid var(--border);">
            <h3 style="font-size: 0.9rem; margin-bottom: 0.75rem; color: var(--muted);">Order 1</h3>
            <div style="display: grid; grid-template-columns: repeat(auto-fit, minmax(200px, 1fr)); gap: 1rem;">
              <div>
                <label style="display: block; margin-bottom: 0.5rem; font-size: 0.85rem; color: var(--muted);">Symbol *</label>
                <input type="text" class="oco-symbol" placeholder="AAPL" style="width: 100%; padding: 0.5rem; background: var(--bg); color: var(--text); border: 1px solid var(--border); border-radius: 0.5rem; text-transform: uppercase;">
              </div>
              <div>
                <label style="display: block; margin-bottom: 0.5rem; font-size: 0.85rem; color: var(--muted);">Quantity *</label>
                <input type="number" class="oco-quantity" placeholder="10" min="1" style="width: 100%; padding: 0.5rem; background: var(--bg); color: var(--text); border: 1px solid var(--border); border-radius: 0.5rem;">
              </div>
              <div>
                <label style="display: block; margin-bottom: 0.5rem; font-size: 0.85rem; color: var(--muted);">Order Type *</label>
                <select class="oco-order-type" onchange="updateOCOOrderFields(this)" style="width: 100%; padding: 0.5rem; background: var(--bg); color: var(--text); border: 1px solid var(--border); border-radius: 0.5rem;">
                  <option value="Market">Market</option>
                  <option value="Limit">Limit</option>
                  <option value="StopMarket">Stop Market</option>
                  <option value="StopLimit">Stop Limit</option>
                </select>
              </div>
              <div>
                <label style="display: block; margin-bottom: 0.5rem; font-size: 0.85rem; color: var(--muted);">Trade Action *</label>
                <select class="oco-action" style="width: 100%; padding: 0.5rem; background: var(--bg); color: var(--text); border: 1px solid var(--border); border-radius: 0.5rem;">
                  <option value="BUY">BUY</option>
                  <option value="SELL">SELL</option>
                  <option value="BUYTOCOVER">BUY TO COVER</option>
                  <option value="SELLSHORT">SELL SHORT</option>
                </select>
              </div>
              <div class="oco-limit-price-container" style="display: none;">
                <label style="display: block; margin-bottom: 0.5rem; font-size: 0.85rem; color: var(--muted);">Limit Price</label>
                <input type="number" class="oco-limit-price" step="0.01" placeholder="150.00" style="width: 100%; padding: 0.5rem; background: var(--bg); color: var(--text); border: 1px solid var(--border); border-radius: 0.5rem;">
              </div>
              <div class="oco-stop-price-container" style="display: none;">
                <label style="display: block; margin-bottom: 0.5rem; font-size: 0.85rem; color: var(--muted);">Stop Price</label>
                <input type="number" class="oco-stop-price" step="0.01" placeholder="145.00" style="width: 100%; padding: 0.5rem; background: var(--bg); color: var(--text); border: 1px solid var(--border); border-radius: 0.5rem;">
              </div>
              <div>
                <label style="display: block; margin-bottom: 0.5rem; font-size: 0.85rem; color: var(--muted);">Time In Force</label>
                <select class="oco-duration" style="width: 100%; padding: 0.5rem; background: var(--bg); color: var(--text); border: 1px solid var(--border); border-radius: 0.5rem;">
                  <option value="DAY">DAY</option>
                  <option value="GTC" selected>GTC</option>
                  <option value="IOC">IOC</option>
                  <option value="FOK">FOK</option>
                </select>
              </div>
            </div>
          </div>
        </div>
        <div style="display: flex; gap: 1rem; margin-bottom: 1rem;">
          <button class="btn" onclick="addOCOOrder()">Add Order</button>
          <button class="btn" onclick="removeOCOOrder()">Remove Last Order</button>
        </div>
        <div style="display: flex; gap: 1rem;">
          <button class="btn" onclick="previewOCOOrder()">Preview Order</button>
          <button class="btn btn-primary" onclick="placeOCOOrder()">Place OCO Order</button>
        </div>
        <div id="oco-order-results" style="margin-top: 1rem;"></div>
      </div>
      
      <!-- Group Order Tab -->
      <div id="order-tab-group" class="tab-content">
        <h2>Group Order Form (NORMAL)</h2>
        <p class="muted" style="margin-bottom: 1rem;">Place multiple independent orders together. All orders are placed but are independent - filling one does not cancel others.</p>
        <div style="margin-bottom: 1rem;">
          <label style="display: block; margin-bottom: 0.5rem; font-size: 0.85rem; color: var(--muted);">Account ID *</label>
          <select id="group-account" style="width: 100%; max-width: 300px; padding: 0.5rem; background: var(--panel-alt); color: var(--text); border: 1px solid var(--border); border-radius: 0.5rem; margin-bottom: 1rem;">
            <option value="">Loading accounts...</option>
          </select>
        </div>
        <div id="group-orders-container">
          <div class="group-order-item" style="margin-bottom: 1rem; padding: 1rem; background: var(--panel-alt); border-radius: 0.5rem; border: 1px solid var(--border);">
            <h3 style="font-size: 0.9rem; margin-bottom: 0.75rem; color: var(--muted);">Order 1</h3>
            <div style="display: grid; grid-template-columns: repeat(auto-fit, minmax(200px, 1fr)); gap: 1rem;">
              <div>
                <label style="display: block; margin-bottom: 0.5rem; font-size: 0.85rem; color: var(--muted);">Symbol *</label>
                <input type="text" class="group-symbol" placeholder="AAPL" style="width: 100%; padding: 0.5rem; background: var(--bg); color: var(--text); border: 1px solid var(--border); border-radius: 0.5rem; text-transform: uppercase;">
              </div>
              <div>
                <label style="display: block; margin-bottom: 0.5rem; font-size: 0.85rem; color: var(--muted);">Quantity *</label>
                <input type="number" class="group-quantity" placeholder="10" min="1" style="width: 100%; padding: 0.5rem; background: var(--bg); color: var(--text); border: 1px solid var(--border); border-radius: 0.5rem;">
              </div>
              <div>
                <label style="display: block; margin-bottom: 0.5rem; font-size: 0.85rem; color: var(--muted);">Order Type *</label>
                <select class="group-order-type" style="width: 100%; padding: 0.5rem; background: var(--bg); color: var(--text); border: 1px solid var(--border); border-radius: 0.5rem;">
                  <option value="Market">Market</option>
                  <option value="Limit">Limit</option>
                  <option value="StopMarket">Stop Market</option>
                  <option value="StopLimit">Stop Limit</option>
                </select>
              </div>
              <div>
                <label style="display: block; margin-bottom: 0.5rem; font-size: 0.85rem; color: var(--muted);">Trade Action *</label>
                <select class="group-action" style="width: 100%; padding: 0.5rem; background: var(--bg); color: var(--text); border: 1px solid var(--border); border-radius: 0.5rem;">
                  <option value="BUY">BUY</option>
                  <option value="SELL">SELL</option>
                  <option value="BUYTOCOVER">BUY TO COVER</option>
                  <option value="SELLSHORT">SELL SHORT</option>
                </select>
              </div>
              <div class="group-limit-price-container" style="display: none;">
                <label style="display: block; margin-bottom: 0.5rem; font-size: 0.85rem; color: var(--muted);">Limit Price</label>
                <input type="number" class="group-limit-price" step="0.01" placeholder="150.00" style="width: 100%; padding: 0.5rem; background: var(--bg); color: var(--text); border: 1px solid var(--border); border-radius: 0.5rem;">
              </div>
              <div class="group-stop-price-container" style="display: none;">
                <label style="display: block; margin-bottom: 0.5rem; font-size: 0.85rem; color: var(--muted);">Stop Price</label>
                <input type="number" class="group-stop-price" step="0.01" placeholder="145.00" style="width: 100%; padding: 0.5rem; background: var(--bg); color: var(--text); border: 1px solid var(--border); border-radius: 0.5rem;">
              </div>
              <div>
                <label style="display: block; margin-bottom: 0.5rem; font-size: 0.85rem; color: var(--muted);">Time In Force</label>
                <select class="group-duration" style="width: 100%; padding: 0.5rem; background: var(--bg); color: var(--text); border: 1px solid var(--border); border-radius: 0.5rem;">
                  <option value="DAY">DAY</option>
                  <option value="GTC" selected>GTC</option>
                  <option value="IOC">IOC</option>
                  <option value="FOK">FOK</option>
                </select>
              </div>
            </div>
          </div>
        </div>
        <div style="display: flex; gap: 1rem; margin-bottom: 1rem;">
          <button class="btn" onclick="addGroupOrder()">Add Order</button>
          <button class="btn" onclick="removeGroupOrder()">Remove Last Order</button>
        </div>
        <div style="display: flex; gap: 1rem;">
          <button class="btn" onclick="previewGroupOrder()">Preview Order</button>
          <button class="btn btn-primary" onclick="placeGroupOrder()">Place Group Order</button>
        </div>
        <div id="group-order-results" style="margin-top: 1rem;"></div>
      </div>
      
      <!-- Order History Tab -->
      <div id="order-tab-history" class="tab-content">
        <h2>Recent Test Orders</h2>
        <div style="margin-bottom: 1rem;">
          <label style="display: block; margin-bottom: 0.5rem; font-size: 0.85rem; color: var(--muted);">Account ID</label>
          <select id="history-account" style="width: 100%; max-width: 300px; padding: 0.5rem; background: var(--panel-alt); color: var(--text); border: 1px solid var(--border); border-radius: 0.5rem; margin-bottom: 1rem;">
            <option value="">All Accounts</option>
          </select>
          <button class="btn btn-primary" onclick="loadOrderHistory()">Refresh Orders</button>
        </div>
        <div id="order-history-results"></div>
      </div>
    </div>
    
    <script>
      let accounts = [];
      let orderHistory = [];
      
      // Load accounts on page load
      async function loadAccounts() {
        try {
          const response = await fetch('/api/v1/accounts');
          if (response.ok) {
            accounts = await response.json();
            updateAccountSelects();
          }
        } catch (err) {
          console.error('Failed to load accounts:', err);
        }
      }
      
      function updateAccountSelects() {
        const selects = ['single-account', 'bracket-account', 'oco-account', 'group-account', 'history-account'];
        selects.forEach(selectId => {
          const select = document.getElementById(selectId);
          if (select) {
            select.innerHTML = selectId === 'history-account' ? '<option value="">All Accounts</option>' : '<option value="">Select Account...</option>';
            accounts.forEach(acc => {
              const option = document.createElement('option');
              option.value = acc.AccountID;
              option.textContent = acc.AccountID + (acc.AccountAlias ? ' (' + acc.AccountAlias + ')' : '');
              select.appendChild(option);
            });
          }
        });
      }
      
      function switchOrderTab(tabName) {
        document.querySelectorAll('.tab-content').forEach(tab => tab.classList.remove('active'));
        document.querySelectorAll('.tab-btn').forEach(btn => btn.classList.remove('active'));
        document.getElementById('order-tab-' + tabName).classList.add('active');
        document.getElementById('tab-' + tabName).classList.add('active');
        
        if (tabName === 'history') {
          loadOrderHistory();
        }
      }
      
      function updateSingleOrderFields() {
        const orderType = document.getElementById('single-order-type').value;
        const limitContainer = document.getElementById('single-limit-price-container');
        const stopContainer = document.getElementById('single-stop-price-container');
        
        limitContainer.style.display = (orderType === 'Limit' || orderType === 'StopLimit') ? 'block' : 'none';
        stopContainer.style.display = (orderType === 'StopMarket' || orderType === 'StopLimit') ? 'block' : 'none';
      }
      
      function buildOrderRequest(accountId, symbol, quantity, orderType, action, limitPrice, stopPrice, duration, route) {
        const order = {
          AccountID: accountId,
          Symbol: symbol.toUpperCase(),
          Quantity: String(quantity),
          OrderType: orderType,
          TradeAction: action,
          TimeInForce: {
            Duration: duration
          }
        };
        
        if (route) {
          order.Route = route;
        }
        
        if (limitPrice && (orderType === 'Limit' || orderType === 'StopLimit')) {
          order.LimitPrice = String(limitPrice);
        }
        
        if (stopPrice && (orderType === 'StopMarket' || orderType === 'StopLimit')) {
          order.StopPrice = String(stopPrice);
        }
        
        return order;
      }
      
      async function previewSingleOrder() {
        const accountId = document.getElementById('single-account').value;
        const symbol = document.getElementById('single-symbol').value.trim();
        const quantity = document.getElementById('single-quantity').value;
        const orderType = document.getElementById('single-order-type').value;
        const action = document.getElementById('single-action').value;
        const limitPrice = document.getElementById('single-limit-price').value;
        const stopPrice = document.getElementById('single-stop-price').value;
        const duration = document.getElementById('single-duration').value;
        const route = document.getElementById('single-route').value.trim() || 'Intelligent';
        
        if (!accountId || !symbol || !quantity) {
          alert('Please fill in all required fields');
          return;
        }
        
        if ((orderType === 'Limit' || orderType === 'StopLimit') && !limitPrice) {
          alert('Limit price is required for ' + orderType + ' orders');
          return;
        }
        
        if ((orderType === 'StopMarket' || orderType === 'StopLimit') && !stopPrice) {
          alert('Stop price is required for ' + orderType + ' orders');
          return;
        }
        
        const order = buildOrderRequest(accountId, symbol, quantity, orderType, action, limitPrice, stopPrice, duration, route);
        
        const resultsDiv = document.getElementById('single-order-results');
        resultsDiv.innerHTML = '<p class="muted">Previewing order...</p>';
        
        try {
          const response = await fetch('/api/v1/orders/confirm', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify(order)
          });
          
          const data = await response.json();
          
          if (response.ok) {
            let html = '<div style="padding: 1rem; background: var(--panel-alt); border-radius: 0.5rem; border: 1px solid var(--border);">';
            html += '<h3 style="margin-top: 0;">Order Preview</h3>';
            html += '<table style="width: 100%; border-collapse: collapse;">';
            html += '<tr><td style="padding: 0.5rem; border-bottom: 1px solid var(--border);"><strong>Symbol:</strong></td><td style="padding: 0.5rem; border-bottom: 1px solid var(--border);">' + (data.Symbol || order.Symbol) + '</td></tr>';
            html += '<tr><td style="padding: 0.5rem; border-bottom: 1px solid var(--border);"><strong>Quantity:</strong></td><td style="padding: 0.5rem; border-bottom: 1px solid var(--border);">' + (data.Quantity || order.Quantity) + '</td></tr>';
            html += '<tr><td style="padding: 0.5rem; border-bottom: 1px solid var(--border);"><strong>Trade Action:</strong></td><td style="padding: 0.5rem; border-bottom: 1px solid var(--border);">' + (data.TradeAction || order.TradeAction) + '</td></tr>';
            html += '<tr><td style="padding: 0.5rem; border-bottom: 1px solid var(--border);"><strong>Estimated Price:</strong></td><td style="padding: 0.5rem; border-bottom: 1px solid var(--border);">$' + (data.EstimatedPrice || data.EstimatedPriceDisplay || 'N/A') + '</td></tr>';
            html += '<tr><td style="padding: 0.5rem; border-bottom: 1px solid var(--border);"><strong>Estimated Cost:</strong></td><td style="padding: 0.5rem; border-bottom: 1px solid var(--border);">$' + (data.EstimatedCost || data.EstimatedCostDisplay || 'N/A') + '</td></tr>';
            html += '<tr><td style="padding: 0.5rem; border-bottom: 1px solid var(--border);"><strong>Estimated Commission:</strong></td><td style="padding: 0.5rem; border-bottom: 1px solid var(--border);">$' + (data.EstimatedCommission || data.EstimatedCommissionDisplay || 'N/A') + '</td></tr>';
            if (data.SummaryMessage) {
              html += '<tr><td colspan="2" style="padding: 0.5rem;"><strong>Summary:</strong> ' + escapeHtml(data.SummaryMessage) + '</td></tr>';
            }
            html += '</table></div>';
            resultsDiv.innerHTML = html;
          } else {
            resultsDiv.innerHTML = '<div style="padding: 1rem; background: rgba(255,107,138,0.1); border-radius: 0.5rem; border: 1px solid var(--danger); color: var(--danger);">Error: ' + escapeHtml(data.error || 'Unknown error') + '</div>';
          }
        } catch (err) {
          document.getElementById('single-order-results').innerHTML = '<div style="padding: 1rem; background: rgba(255,107,138,0.1); border-radius: 0.5rem; border: 1px solid var(--danger); color: var(--danger);">Error: ' + escapeHtml(err.message) + '</div>';
        }
      }
      
      async function placeSingleOrder() {
        const accountId = document.getElementById('single-account').value;
        const symbol = document.getElementById('single-symbol').value.trim();
        const quantity = document.getElementById('single-quantity').value;
        const orderType = document.getElementById('single-order-type').value;
        const action = document.getElementById('single-action').value;
        const limitPrice = document.getElementById('single-limit-price').value;
        const stopPrice = document.getElementById('single-stop-price').value;
        const duration = document.getElementById('single-duration').value;
        const route = document.getElementById('single-route').value.trim() || 'Intelligent';
        
        if (!accountId || !symbol || !quantity) {
          alert('Please fill in all required fields');
          return;
        }
        
        if ((orderType === 'Limit' || orderType === 'StopLimit') && !limitPrice) {
          alert('Limit price is required for ' + orderType + ' orders');
          return;
        }
        
        if ((orderType === 'StopMarket' || orderType === 'StopLimit') && !stopPrice) {
          alert('Stop price is required for ' + orderType + ' orders');
          return;
        }
        
        const order = buildOrderRequest(accountId, symbol, quantity, orderType, action, limitPrice, stopPrice, duration, route);
        
        const resultsDiv = document.getElementById('single-order-results');
        resultsDiv.innerHTML = '<p class="muted">Placing order...</p>';
        
        try {
          const response = await fetch('/api/v1/orders', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify(order)
          });
          
          const data = await response.json();
          
          if (response.ok) {
            let html = '<div style="padding: 1rem; background: rgba(92,227,185,0.1); border-radius: 0.5rem; border: 1px solid var(--positive); color: var(--positive);">';
            html += '<strong>✓ Order Placed Successfully</strong><br>';
            html += 'Order ID: ' + (data.OrderID || 'N/A') + '<br>';
            html += 'Status: ' + (data.Status || data.StatusDescription || 'N/A');
            html += '</div>';
            resultsDiv.innerHTML = html;
            
            // Add to history
            orderHistory.unshift({
              orderId: data.OrderID,
              accountId: accountId,
              symbol: symbol,
              quantity: quantity,
              orderType: orderType,
              action: action,
              status: data.Status || 'UNKNOWN',
              timestamp: new Date().toISOString()
            });
          } else {
            resultsDiv.innerHTML = '<div style="padding: 1rem; background: rgba(255,107,138,0.1); border-radius: 0.5rem; border: 1px solid var(--danger); color: var(--danger);">Error: ' + escapeHtml(data.error || 'Unknown error') + '</div>';
          }
        } catch (err) {
          resultsDiv.innerHTML = '<div style="padding: 1rem; background: rgba(255,107,138,0.1); border-radius: 0.5rem; border: 1px solid var(--danger); color: var(--danger);">Error: ' + escapeHtml(err.message) + '</div>';
        }
      }
      
      async function placeBracketOrder() {
        const accountId = document.getElementById('bracket-account').value;
        const symbol = document.getElementById('bracket-symbol').value.trim();
        const quantity = document.getElementById('bracket-quantity').value;
        const entry = document.getElementById('bracket-entry').value;
        const stop = document.getElementById('bracket-stop').value;
        const target = document.getElementById('bracket-target').value;
        
        if (!accountId || !symbol || !quantity || !entry || !stop) {
          alert('Please fill in all required fields');
          return;
        }
        
        const bracketRequest = {
          account_id: accountId,
          symbol: symbol,
          quantity: parseInt(quantity),
          entry: parseFloat(entry),
          stop: parseFloat(stop)
        };
        
        if (target) {
          bracketRequest.target = parseFloat(target);
        }
        
        const resultsDiv = document.getElementById('bracket-order-results');
        resultsDiv.innerHTML = '<p class="muted">Placing bracket order...</p>';
        
        try {
          const response = await fetch('/api/v1/orders/bracket', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify(bracketRequest)
          });
          
          const data = await response.json();
          
          if (response.ok) {
            let html = '<div style="padding: 1rem; background: rgba(92,227,185,0.1); border-radius: 0.5rem; border: 1px solid var(--positive); color: var(--positive);">';
            html += '<strong>✓ Bracket Order Placed Successfully</strong><br>';
            if (Array.isArray(data)) {
              html += 'Orders placed: ' + data.length + '<br>';
              data.forEach((order, idx) => {
                html += 'Order ' + (idx + 1) + ' ID: ' + (order.OrderID || 'N/A') + '<br>';
              });
            }
            html += '</div>';
            resultsDiv.innerHTML = html;
          } else {
            resultsDiv.innerHTML = '<div style="padding: 1rem; background: rgba(255,107,138,0.1); border-radius: 0.5rem; border: 1px solid var(--danger); color: var(--danger);">Error: ' + escapeHtml(data.error || 'Unknown error') + '</div>';
          }
        } catch (err) {
          resultsDiv.innerHTML = '<div style="padding: 1rem; background: rgba(255,107,138,0.1); border-radius: 0.5rem; border: 1px solid var(--danger); color: var(--danger);">Error: ' + escapeHtml(err.message) + '</div>';
        }
      }
      
      async function previewBracketOrder() {
        const accountId = document.getElementById('bracket-account').value;
        const symbol = document.getElementById('bracket-symbol').value.trim();
        const quantity = document.getElementById('bracket-quantity').value;
        const entry = document.getElementById('bracket-entry').value;
        const stop = document.getElementById('bracket-stop').value;
        const target = document.getElementById('bracket-target').value;
        const duration = document.getElementById('bracket-duration').value;
        
        if (!accountId || !symbol || !quantity || !entry || !stop) {
          alert('Please fill in all required fields');
          return;
        }
        
        const orders = [
          buildOrderRequest(accountId, symbol, quantity, 'Limit', 'BUY', entry, null, duration, 'Intelligent'),
          buildOrderRequest(accountId, symbol, quantity, 'StopMarket', 'SELL', null, stop, duration, 'Intelligent')
        ];
        
        if (target) {
          orders.push(buildOrderRequest(accountId, symbol, quantity, 'Limit', 'SELL', target, null, duration, 'Intelligent'));
        }
        
        const groupRequest = {
          Type: 'BRK',
          Orders: orders
        };
        
        const resultsDiv = document.getElementById('bracket-order-results');
        resultsDiv.innerHTML = '<p class="muted">Previewing bracket order...</p>';
        
        try {
          const response = await fetch('/api/v1/orders/confirm-group', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify(groupRequest)
          });
          
          const data = await response.json();
          
          if (response.ok && data.Confirmations) {
            let html = '<div style="padding: 1rem; background: var(--panel-alt); border-radius: 0.5rem; border: 1px solid var(--border);">';
            html += '<h3 style="margin-top: 0;">Bracket Order Preview</h3>';
            data.Confirmations.forEach((conf, idx) => {
              html += '<div style="margin-bottom: 1rem; padding: 0.75rem; background: var(--bg); border-radius: 0.5rem;">';
              html += '<strong>Order ' + (idx + 1) + ':</strong><br>';
              html += 'Estimated Cost: $' + (conf.EstimatedCost || conf.EstimatedCostDisplay || 'N/A') + '<br>';
              html += 'Estimated Commission: $' + (conf.EstimatedCommission || conf.EstimatedCommissionDisplay || 'N/A');
              if (conf.SummaryMessage) {
                html += '<br>Summary: ' + escapeHtml(conf.SummaryMessage);
              }
              html += '</div>';
            });
            html += '</div>';
            resultsDiv.innerHTML = html;
          } else {
            resultsDiv.innerHTML = '<div style="padding: 1rem; background: rgba(255,107,138,0.1); border-radius: 0.5rem; border: 1px solid var(--danger); color: var(--danger);">Error: ' + escapeHtml(data.error || 'Unknown error') + '</div>';
          }
        } catch (err) {
          resultsDiv.innerHTML = '<div style="padding: 1rem; background: rgba(255,107,138,0.1); border-radius: 0.5rem; border: 1px solid var(--danger); color: var(--danger);">Error: ' + escapeHtml(err.message) + '</div>';
        }
      }
      
      function addOCOOrder() {
        const container = document.getElementById('oco-orders-container');
        const orderCount = container.children.length + 1;
        const orderDiv = document.createElement('div');
        orderDiv.className = 'oco-order-item';
        orderDiv.style.cssText = 'margin-bottom: 1rem; padding: 1rem; background: var(--panel-alt); border-radius: 0.5rem; border: 1px solid var(--border);';
        orderDiv.innerHTML = '<h3 style="font-size: 0.9rem; margin-bottom: 0.75rem; color: var(--muted);">Order ' + orderCount + '</h3>' +
          '<div style="display: grid; grid-template-columns: repeat(auto-fit, minmax(200px, 1fr)); gap: 1rem;">' +
          '<div><label style="display: block; margin-bottom: 0.5rem; font-size: 0.85rem; color: var(--muted);">Symbol *</label>' +
          '<input type="text" class="oco-symbol" placeholder="AAPL" style="width: 100%; padding: 0.5rem; background: var(--bg); color: var(--text); border: 1px solid var(--border); border-radius: 0.5rem; text-transform: uppercase;"></div>' +
          '<div><label style="display: block; margin-bottom: 0.5rem; font-size: 0.85rem; color: var(--muted);">Quantity *</label>' +
          '<input type="number" class="oco-quantity" placeholder="10" min="1" style="width: 100%; padding: 0.5rem; background: var(--bg); color: var(--text); border: 1px solid var(--border); border-radius: 0.5rem;"></div>' +
          '<div><label style="display: block; margin-bottom: 0.5rem; font-size: 0.85rem; color: var(--muted);">Order Type *</label>' +
          '<select class="oco-order-type" onchange="updateOCOOrderFields(this)" style="width: 100%; padding: 0.5rem; background: var(--bg); color: var(--text); border: 1px solid var(--border); border-radius: 0.5rem;">' +
          '<option value="Market">Market</option><option value="Limit">Limit</option><option value="StopMarket">Stop Market</option><option value="StopLimit">Stop Limit</option></select></div>' +
          '<div><label style="display: block; margin-bottom: 0.5rem; font-size: 0.85rem; color: var(--muted);">Trade Action *</label>' +
          '<select class="oco-action" style="width: 100%; padding: 0.5rem; background: var(--bg); color: var(--text); border: 1px solid var(--border); border-radius: 0.5rem;">' +
          '<option value="BUY">BUY</option><option value="SELL">SELL</option><option value="BUYTOCOVER">BUY TO COVER</option><option value="SELLSHORT">SELL SHORT</option></select></div>' +
          '<div class="oco-limit-price-container" style="display: none;"><label style="display: block; margin-bottom: 0.5rem; font-size: 0.85rem; color: var(--muted);">Limit Price</label>' +
          '<input type="number" class="oco-limit-price" step="0.01" placeholder="150.00" style="width: 100%; padding: 0.5rem; background: var(--bg); color: var(--text); border: 1px solid var(--border); border-radius: 0.5rem;"></div>' +
          '<div class="oco-stop-price-container" style="display: none;"><label style="display: block; margin-bottom: 0.5rem; font-size: 0.85rem; color: var(--muted);">Stop Price</label>' +
          '<input type="number" class="oco-stop-price" step="0.01" placeholder="145.00" style="width: 100%; padding: 0.5rem; background: var(--bg); color: var(--text); border: 1px solid var(--border); border-radius: 0.5rem;"></div>' +
          '<div><label style="display: block; margin-bottom: 0.5rem; font-size: 0.85rem; color: var(--muted);">Time In Force</label>' +
          '<select class="oco-duration" style="width: 100%; padding: 0.5rem; background: var(--bg); color: var(--text); border: 1px solid var(--border); border-radius: 0.5rem;">' +
          '<option value="DAY">DAY</option><option value="GTC" selected>GTC</option><option value="IOC">IOC</option><option value="FOK">FOK</option></select></div>' +
          '</div>';
        container.appendChild(orderDiv);
      }
      
      function removeOCOOrder() {
        const container = document.getElementById('oco-orders-container');
        if (container.children.length > 1) {
          container.removeChild(container.lastChild);
        }
      }
      
      function updateOCOOrderFields(select) {
        const orderItem = select.closest('.oco-order-item');
        const orderType = select.value;
        const limitContainer = orderItem.querySelector('.oco-limit-price-container');
        const stopContainer = orderItem.querySelector('.oco-stop-price-container');
        
        limitContainer.style.display = (orderType === 'Limit' || orderType === 'StopLimit') ? 'block' : 'none';
        stopContainer.style.display = (orderType === 'StopMarket' || orderType === 'StopLimit') ? 'block' : 'none';
      }
      
      function collectOCOOrders() {
        const accountId = document.getElementById('oco-account').value;
        const orders = [];
        const orderItems = document.querySelectorAll('.oco-order-item');
        
        orderItems.forEach(item => {
          const symbol = item.querySelector('.oco-symbol').value.trim();
          const quantity = item.querySelector('.oco-quantity').value;
          const orderType = item.querySelector('.oco-order-type').value;
          const action = item.querySelector('.oco-action').value;
          const limitPrice = item.querySelector('.oco-limit-price')?.value;
          const stopPrice = item.querySelector('.oco-stop-price')?.value;
          const duration = item.querySelector('.oco-duration').value;
          
          if (symbol && quantity) {
            orders.push(buildOrderRequest(accountId, symbol, quantity, orderType, action, limitPrice, stopPrice, duration, 'Intelligent'));
          }
        });
        
        return orders;
      }
      
      async function placeOCOOrder() {
        const accountId = document.getElementById('oco-account').value;
        if (!accountId) {
          alert('Please select an account');
          return;
        }
        
        const orders = collectOCOOrders();
        if (orders.length < 2) {
          alert('OCO orders require at least 2 orders');
          return;
        }
        
        const groupRequest = {
          Type: 'OCO',
          Orders: orders
        };
        
        const resultsDiv = document.getElementById('oco-order-results');
        resultsDiv.innerHTML = '<p class="muted">Placing OCO order...</p>';
        
        try {
          const response = await fetch('/api/v1/orders/oco', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify(groupRequest)
          });
          
          const data = await response.json();
          
          if (response.ok) {
            let html = '<div style="padding: 1rem; background: rgba(92,227,185,0.1); border-radius: 0.5rem; border: 1px solid var(--positive); color: var(--positive);">';
            html += '<strong>✓ OCO Order Placed Successfully</strong><br>';
            if (Array.isArray(data)) {
              html += 'Orders placed: ' + data.length + '<br>';
              data.forEach((order, idx) => {
                html += 'Order ' + (idx + 1) + ' ID: ' + (order.OrderID || 'N/A') + '<br>';
              });
            }
            html += '</div>';
            resultsDiv.innerHTML = html;
          } else {
            resultsDiv.innerHTML = '<div style="padding: 1rem; background: rgba(255,107,138,0.1); border-radius: 0.5rem; border: 1px solid var(--danger); color: var(--danger);">Error: ' + escapeHtml(data.error || 'Unknown error') + '</div>';
          }
        } catch (err) {
          resultsDiv.innerHTML = '<div style="padding: 1rem; background: rgba(255,107,138,0.1); border-radius: 0.5rem; border: 1px solid var(--danger); color: var(--danger);">Error: ' + escapeHtml(err.message) + '</div>';
        }
      }
      
      async function previewOCOOrder() {
        const accountId = document.getElementById('oco-account').value;
        if (!accountId) {
          alert('Please select an account');
          return;
        }
        
        const orders = collectOCOOrders();
        if (orders.length < 2) {
          alert('OCO orders require at least 2 orders');
          return;
        }
        
        const groupRequest = {
          Type: 'OCO',
          Orders: orders
        };
        
        const resultsDiv = document.getElementById('oco-order-results');
        resultsDiv.innerHTML = '<p class="muted">Previewing OCO order...</p>';
        
        try {
          const response = await fetch('/api/v1/orders/confirm-group', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify(groupRequest)
          });
          
          const data = await response.json();
          
          if (response.ok && data.Confirmations) {
            let html = '<div style="padding: 1rem; background: var(--panel-alt); border-radius: 0.5rem; border: 1px solid var(--border);">';
            html += '<h3 style="margin-top: 0;">OCO Order Preview</h3>';
            data.Confirmations.forEach((conf, idx) => {
              html += '<div style="margin-bottom: 1rem; padding: 0.75rem; background: var(--bg); border-radius: 0.5rem;">';
              html += '<strong>Order ' + (idx + 1) + ':</strong><br>';
              html += 'Estimated Cost: $' + (conf.EstimatedCost || conf.EstimatedCostDisplay || 'N/A') + '<br>';
              html += 'Estimated Commission: $' + (conf.EstimatedCommission || conf.EstimatedCommissionDisplay || 'N/A');
              if (conf.SummaryMessage) {
                html += '<br>Summary: ' + escapeHtml(conf.SummaryMessage);
              }
              html += '</div>';
            });
            html += '</div>';
            resultsDiv.innerHTML = html;
          } else {
            resultsDiv.innerHTML = '<div style="padding: 1rem; background: rgba(255,107,138,0.1); border-radius: 0.5rem; border: 1px solid var(--danger); color: var(--danger);">Error: ' + escapeHtml(data.error || 'Unknown error') + '</div>';
          }
        } catch (err) {
          resultsDiv.innerHTML = '<div style="padding: 1rem; background: rgba(255,107,138,0.1); border-radius: 0.5rem; border: 1px solid var(--danger); color: var(--danger);">Error: ' + escapeHtml(err.message) + '</div>';
        }
      }
      
      function addGroupOrder() {
        const container = document.getElementById('group-orders-container');
        const orderCount = container.children.length + 1;
        const orderDiv = document.createElement('div');
        orderDiv.className = 'group-order-item';
        orderDiv.style.cssText = 'margin-bottom: 1rem; padding: 1rem; background: var(--panel-alt); border-radius: 0.5rem; border: 1px solid var(--border);';
        orderDiv.innerHTML = '<h3 style="font-size: 0.9rem; margin-bottom: 0.75rem; color: var(--muted);">Order ' + orderCount + '</h3>' +
          '<div style="display: grid; grid-template-columns: repeat(auto-fit, minmax(200px, 1fr)); gap: 1rem;">' +
          '<div><label style="display: block; margin-bottom: 0.5rem; font-size: 0.85rem; color: var(--muted);">Symbol *</label>' +
          '<input type="text" class="group-symbol" placeholder="AAPL" style="width: 100%; padding: 0.5rem; background: var(--bg); color: var(--text); border: 1px solid var(--border); border-radius: 0.5rem; text-transform: uppercase;"></div>' +
          '<div><label style="display: block; margin-bottom: 0.5rem; font-size: 0.85rem; color: var(--muted);">Quantity *</label>' +
          '<input type="number" class="group-quantity" placeholder="10" min="1" style="width: 100%; padding: 0.5rem; background: var(--bg); color: var(--text); border: 1px solid var(--border); border-radius: 0.5rem;"></div>' +
          '<div><label style="display: block; margin-bottom: 0.5rem; font-size: 0.85rem; color: var(--muted);">Order Type *</label>' +
          '<select class="group-order-type" onchange="updateGroupOrderFields(this)" style="width: 100%; padding: 0.5rem; background: var(--bg); color: var(--text); border: 1px solid var(--border); border-radius: 0.5rem;">' +
          '<option value="Market">Market</option><option value="Limit">Limit</option><option value="StopMarket">Stop Market</option><option value="StopLimit">Stop Limit</option></select></div>' +
          '<div><label style="display: block; margin-bottom: 0.5rem; font-size: 0.85rem; color: var(--muted);">Trade Action *</label>' +
          '<select class="group-action" style="width: 100%; padding: 0.5rem; background: var(--bg); color: var(--text); border: 1px solid var(--border); border-radius: 0.5rem;">' +
          '<option value="BUY">BUY</option><option value="SELL">SELL</option><option value="BUYTOCOVER">BUY TO COVER</option><option value="SELLSHORT">SELL SHORT</option></select></div>' +
          '<div class="group-limit-price-container" style="display: none;"><label style="display: block; margin-bottom: 0.5rem; font-size: 0.85rem; color: var(--muted);">Limit Price</label>' +
          '<input type="number" class="group-limit-price" step="0.01" placeholder="150.00" style="width: 100%; padding: 0.5rem; background: var(--bg); color: var(--text); border: 1px solid var(--border); border-radius: 0.5rem;"></div>' +
          '<div class="group-stop-price-container" style="display: none;"><label style="display: block; margin-bottom: 0.5rem; font-size: 0.85rem; color: var(--muted);">Stop Price</label>' +
          '<input type="number" class="group-stop-price" step="0.01" placeholder="145.00" style="width: 100%; padding: 0.5rem; background: var(--bg); color: var(--text); border: 1px solid var(--border); border-radius: 0.5rem;"></div>' +
          '<div><label style="display: block; margin-bottom: 0.5rem; font-size: 0.85rem; color: var(--muted);">Time In Force</label>' +
          '<select class="group-duration" style="width: 100%; padding: 0.5rem; background: var(--bg); color: var(--text); border: 1px solid var(--border); border-radius: 0.5rem;">' +
          '<option value="DAY">DAY</option><option value="GTC" selected>GTC</option><option value="IOC">IOC</option><option value="FOK">FOK</option></select></div>' +
          '</div>';
        container.appendChild(orderDiv);
      }
      
      function removeGroupOrder() {
        const container = document.getElementById('group-orders-container');
        if (container.children.length > 1) {
          container.removeChild(container.lastChild);
        }
      }
      
      function updateGroupOrderFields(select) {
        const orderItem = select.closest('.group-order-item');
        const orderType = select.value;
        const limitContainer = orderItem.querySelector('.group-limit-price-container');
        const stopContainer = orderItem.querySelector('.group-stop-price-container');
        
        limitContainer.style.display = (orderType === 'Limit' || orderType === 'StopLimit') ? 'block' : 'none';
        stopContainer.style.display = (orderType === 'StopMarket' || orderType === 'StopLimit') ? 'block' : 'none';
      }
      
      function collectGroupOrders() {
        const accountId = document.getElementById('group-account').value;
        const orders = [];
        const orderItems = document.querySelectorAll('.group-order-item');
        
        orderItems.forEach(item => {
          const symbol = item.querySelector('.group-symbol').value.trim();
          const quantity = item.querySelector('.group-quantity').value;
          const orderType = item.querySelector('.group-order-type').value;
          const action = item.querySelector('.group-action').value;
          const limitPrice = item.querySelector('.group-limit-price')?.value;
          const stopPrice = item.querySelector('.group-stop-price')?.value;
          const duration = item.querySelector('.group-duration').value;
          
          if (symbol && quantity) {
            orders.push(buildOrderRequest(accountId, symbol, quantity, orderType, action, limitPrice, stopPrice, duration, 'Intelligent'));
          }
        });
        
        return orders;
      }
      
      async function placeGroupOrder() {
        const accountId = document.getElementById('group-account').value;
        if (!accountId) {
          alert('Please select an account');
          return;
        }
        
        const orders = collectGroupOrders();
        if (orders.length === 0) {
          alert('Please add at least one order');
          return;
        }
        
        const groupRequest = {
          Type: 'NORMAL',
          Orders: orders
        };
        
        const resultsDiv = document.getElementById('group-order-results');
        resultsDiv.innerHTML = '<p class="muted">Placing group order...</p>';
        
        try {
          const response = await fetch('/api/v1/orders/group', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify(groupRequest)
          });
          
          const data = await response.json();
          
          if (response.ok) {
            let html = '<div style="padding: 1rem; background: rgba(92,227,185,0.1); border-radius: 0.5rem; border: 1px solid var(--positive); color: var(--positive);">';
            html += '<strong>✓ Group Order Placed Successfully</strong><br>';
            if (data.orders && Array.isArray(data.orders)) {
              html += 'Orders placed: ' + data.orders.length + '<br>';
              data.orders.forEach((order, idx) => {
                html += 'Order ' + (idx + 1) + ' ID: ' + (order.OrderID || 'N/A') + '<br>';
              });
            } else if (Array.isArray(data)) {
              html += 'Orders placed: ' + data.length + '<br>';
              data.forEach((order, idx) => {
                html += 'Order ' + (idx + 1) + ' ID: ' + (order.OrderID || 'N/A') + '<br>';
              });
            }
            html += '</div>';
            resultsDiv.innerHTML = html;
          } else {
            resultsDiv.innerHTML = '<div style="padding: 1rem; background: rgba(255,107,138,0.1); border-radius: 0.5rem; border: 1px solid var(--danger); color: var(--danger);">Error: ' + escapeHtml(data.error || 'Unknown error') + '</div>';
          }
        } catch (err) {
          resultsDiv.innerHTML = '<div style="padding: 1rem; background: rgba(255,107,138,0.1); border-radius: 0.5rem; border: 1px solid var(--danger); color: var(--danger);">Error: ' + escapeHtml(err.message) + '</div>';
        }
      }
      
      async function previewGroupOrder() {
        const accountId = document.getElementById('group-account').value;
        if (!accountId) {
          alert('Please select an account');
          return;
        }
        
        const orders = collectGroupOrders();
        if (orders.length === 0) {
          alert('Please add at least one order');
          return;
        }
        
        const groupRequest = {
          Type: 'NORMAL',
          Orders: orders
        };
        
        const resultsDiv = document.getElementById('group-order-results');
        resultsDiv.innerHTML = '<p class="muted">Previewing group order...</p>';
        
        try {
          const response = await fetch('/api/v1/orders/confirm-group', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify(groupRequest)
          });
          
          const data = await response.json();
          
          if (response.ok && data.Confirmations) {
            let html = '<div style="padding: 1rem; background: var(--panel-alt); border-radius: 0.5rem; border: 1px solid var(--border);">';
            html += '<h3 style="margin-top: 0;">Group Order Preview</h3>';
            data.Confirmations.forEach((conf, idx) => {
              html += '<div style="margin-bottom: 1rem; padding: 0.75rem; background: var(--bg); border-radius: 0.5rem;">';
              html += '<strong>Order ' + (idx + 1) + ':</strong><br>';
              html += 'Estimated Cost: $' + (conf.EstimatedCost || conf.EstimatedCostDisplay || 'N/A') + '<br>';
              html += 'Estimated Commission: $' + (conf.EstimatedCommission || conf.EstimatedCommissionDisplay || 'N/A');
              if (conf.SummaryMessage) {
                html += '<br>Summary: ' + escapeHtml(conf.SummaryMessage);
              }
              html += '</div>';
            });
            html += '</div>';
            resultsDiv.innerHTML = html;
          } else {
            resultsDiv.innerHTML = '<div style="padding: 1rem; background: rgba(255,107,138,0.1); border-radius: 0.5rem; border: 1px solid var(--danger); color: var(--danger);">Error: ' + escapeHtml(data.error || 'Unknown error') + '</div>';
          }
        } catch (err) {
          resultsDiv.innerHTML = '<div style="padding: 1rem; background: rgba(255,107,138,0.1); border-radius: 0.5rem; border: 1px solid var(--danger); color: var(--danger);">Error: ' + escapeHtml(err.message) + '</div>';
        }
      }
      
      async function loadOrderHistory() {
        const accountId = document.getElementById('history-account').value;
        const resultsDiv = document.getElementById('order-history-results');
        resultsDiv.innerHTML = '<p class="muted">Loading orders...</p>';
        
        try {
          let allOrders = [];
          
          if (accountId) {
            const response = await fetch('/api/v1/accounts/' + encodeURIComponent(accountId) + '/orders');
            if (response.ok) {
              allOrders = await response.json();
            }
          } else {
            for (const acc of accounts) {
              try {
                const response = await fetch('/api/v1/accounts/' + encodeURIComponent(acc.AccountID) + '/orders');
                if (response.ok) {
                  const orders = await response.json();
                  allOrders = allOrders.concat(orders);
                }
              } catch (err) {
                console.error('Failed to load orders for account', acc.AccountID, err);
              }
            }
          }
          
          if (allOrders.length === 0) {
            resultsDiv.innerHTML = '<p class="muted">No orders found</p>';
            return;
          }
          
          // Sort by opened date (most recent first)
          allOrders.sort((a, b) => {
            const dateA = a.OpenedDateTime || '';
            const dateB = b.OpenedDateTime || '';
            return dateB.localeCompare(dateA);
          });
          
          // Show last 50 orders
          const recentOrders = allOrders.slice(0, 50);
          
          let html = '<table style="width: 100%; border-collapse: collapse;"><thead><tr>' +
            '<th style="padding: 0.75rem; text-align: left; border-bottom: 2px solid var(--border);">Order ID</th>' +
            '<th style="padding: 0.75rem; text-align: left; border-bottom: 2px solid var(--border);">Account</th>' +
            '<th style="padding: 0.75rem; text-align: left; border-bottom: 2px solid var(--border);">Symbol</th>' +
            '<th style="padding: 0.75rem; text-align: left; border-bottom: 2px solid var(--border);">Type</th>' +
            '<th style="padding: 0.75rem; text-align: left; border-bottom: 2px solid var(--border);">Action</th>' +
            '<th style="padding: 0.75rem; text-align: right; border-bottom: 2px solid var(--border);">Qty</th>' +
            '<th style="padding: 0.75rem; text-align: left; border-bottom: 2px solid var(--border);">Status</th>' +
            '<th style="padding: 0.75rem; text-align: left; border-bottom: 2px solid var(--border);">Actions</th>' +
            '</tr></thead><tbody>';
          
          recentOrders.forEach(order => {
            const status = order.Status || 'UNKNOWN';
            const statusColor = status === 'FLL' ? 'var(--positive)' : (status === 'OPN' || status === 'FPR' || status === 'ACK') ? 'var(--accent)' : (status === 'CAN' || status === 'REJ') ? 'var(--danger)' : 'var(--muted)';
            
            html += '<tr>';
            html += '<td style="padding: 0.75rem; border-bottom: 1px solid var(--border);"><code>' + escapeHtml(order.OrderID || 'N/A') + '</code></td>';
            html += '<td style="padding: 0.75rem; border-bottom: 1px solid var(--border);">' + escapeHtml(order.AccountID || 'N/A') + '</td>';
            html += '<td style="padding: 0.75rem; border-bottom: 1px solid var(--border);"><strong>' + escapeHtml(order.Symbol || 'N/A') + '</strong></td>';
            html += '<td style="padding: 0.75rem; border-bottom: 1px solid var(--border);">' + escapeHtml(order.OrderType || 'N/A') + '</td>';
            html += '<td style="padding: 0.75rem; border-bottom: 1px solid var(--border);">' + escapeHtml(order.TradeAction || 'N/A') + '</td>';
            html += '<td style="padding: 0.75rem; border-bottom: 1px solid var(--border); text-align: right;">' + (order.Quantity || 'N/A') + '</td>';
            html += '<td style="padding: 0.75rem; border-bottom: 1px solid var(--border);"><span style="color: ' + statusColor + ';">' + escapeHtml(status) + '</span></td>';
            html += '<td style="padding: 0.75rem; border-bottom: 1px solid var(--border);">';
            if (status === 'OPN' || status === 'FPR' || status === 'ACK') {
              html += '<button class="btn" style="padding: 0.25rem 0.5rem; font-size: 0.75rem;" onclick="cancelOrder(\'' + escapeHtml(order.OrderID) + '\')">Cancel</button>';
            }
            html += '</td>';
            html += '</tr>';
          });
          
          html += '</tbody></table>';
          resultsDiv.innerHTML = html;
        } catch (err) {
          resultsDiv.innerHTML = '<div style="padding: 1rem; background: rgba(255,107,138,0.1); border-radius: 0.5rem; border: 1px solid var(--danger); color: var(--danger);">Error: ' + escapeHtml(err.message) + '</div>';
        }
      }
      
      async function cancelOrder(orderId) {
        if (!confirm('Are you sure you want to cancel order ' + orderId + '?')) {
          return;
        }
        
        try {
          const response = await fetch('/api/v1/orders/' + encodeURIComponent(orderId), {
            method: 'DELETE'
          });
          
          if (response.ok) {
            alert('Order cancelled successfully');
            loadOrderHistory();
          } else {
            const data = await response.json();
            alert('Error cancelling order: ' + (data.error || 'Unknown error'));
          }
        } catch (err) {
          alert('Error cancelling order: ' + err.message);
        }
      }
      
      function escapeHtml(text) {
        const div = document.createElement('div');
        div.textContent = text;
        return div.innerHTML;
      }
      
      // Initialize on page load
      loadAccounts();
      updateSingleOrderFields();
      
      // Initialize OCO and Group order fields for existing orders
      document.querySelectorAll('.oco-order-type').forEach(select => {
        updateOCOOrderFields(select);
      });
      document.querySelectorAll('.group-order-type').forEach(select => {
        updateGroupOrderFields(select);
      });
    </script>
`
