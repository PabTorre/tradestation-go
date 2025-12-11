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
                  const sym = order.Symbol || order.symbol || 'N/A';
                  const type = order.OrderType || order.order_type || 'N/A';
                  const leg = order.Legs && order.Legs.length > 0 ? order.Legs[0] : null;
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
      <h1>Order Management</h1>
      <p class="muted">View and manage all TradeStation orders with filtering by status, symbol, account, and order type</p>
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
          
          // Apply filters
          let filtered = allOrders;
          if (symbolFilter) {
            filtered = filtered.filter(o => (o.Symbol || o.symbol || '').toUpperCase().includes(symbolFilter));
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
          
          // Update status summary
          updateStatusSummary(filtered);
          
          // Render orders
          if (filtered.length === 0) {
            tbody.innerHTML = '<tr><td colspan="14" class="muted" style="text-align: center; padding: 2rem;">No orders found matching the selected filters.</td></tr>';
            return;
          }
          
          let html = '';
          filtered.forEach(order => {
            const orderId = order.OrderID || order.order_id || 'N/A';
            const accountId = order._accountId || order.AccountID || order.account_id || 'N/A';
            const symbol = order.Symbol || order.symbol || 'N/A';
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
            
            // Group badge
            let groupBadge = '';
            if (groupName) {
              groupBadge = '<span class="group-badge" title="Group: ' + escapeHtml(groupName) + '">' + escapeHtml(groupName) + '</span>';
            }
            
            html += '<tr>' +
              '<td><code>' + escapeHtml(orderId) + '</code></td>' +
              '<td>' + escapeHtml(accountId) + '</td>' +
              '<td><code>' + escapeHtml(symbol) + '</code>' + (groupBadge ? '<br>' + groupBadge : '') + '</td>' +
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
    </style>
`
