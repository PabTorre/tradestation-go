package main

const baseHTMLTemplate = `<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>TradeStation Go - %s</title>
  <style>
    * {
      margin: 0;
      padding: 0;
      box-sizing: border-box;
    }
    
    body {
      font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, Oxygen, Ubuntu, Cantarell, sans-serif;
      background: #f5f5f5;
      color: #333;
      line-height: 1.6;
    }
    
    nav {
      background: #1a1a1a;
      color: #fff;
      padding: 1rem 2rem;
      display: flex;
      align-items: center;
      gap: 2rem;
      box-shadow: 0 2px 4px rgba(0,0,0,0.1);
    }
    
    nav a {
      color: #fff;
      text-decoration: none;
      padding: 0.5rem 1rem;
      border-radius: 4px;
      transition: background 0.2s;
    }
    
    nav a:hover {
      background: rgba(255,255,255,0.1);
    }
    
    nav a.active {
      background: rgba(255,255,255,0.2);
      font-weight: 600;
    }
    
    .auth-section {
      margin-left: auto;
      display: flex;
      align-items: center;
      gap: 1rem;
    }
    
    .auth-info {
      font-size: 0.875rem;
      color: #ccc;
    }
    
    .auth-info.authenticated {
      color: #4caf50;
    }
    
    .auth-info.unauthenticated {
      color: #f44336;
    }
    
    .auth-btn {
      background: #4caf50;
      color: white;
      border: none;
      padding: 0.5rem 1.5rem;
      border-radius: 4px;
      cursor: pointer;
      font-size: 0.875rem;
      font-weight: 500;
      transition: background 0.2s;
    }
    
    .auth-btn:hover {
      background: #45a049;
    }
    
    .auth-btn:active {
      background: #3d8b40;
    }
    
    .container {
      max-width: 1200px;
      margin: 2rem auto;
      padding: 0 2rem;
    }
    
    .card {
      background: white;
      border-radius: 8px;
      padding: 2rem;
      box-shadow: 0 2px 4px rgba(0,0,0,0.1);
      margin-bottom: 2rem;
    }
    
    .card h1 {
      margin-bottom: 1rem;
      color: #1a1a1a;
    }
    
    .card h2 {
      margin-top: 2rem;
      margin-bottom: 1rem;
      color: #333;
      font-size: 1.25rem;
    }
    
    table {
      width: 100%;
      border-collapse: collapse;
      margin-top: 1rem;
    }
    
    table th,
    table td {
      padding: 0.75rem;
      text-align: left;
      border-bottom: 1px solid #e0e0e0;
    }
    
    table th {
      background: #f5f5f5;
      font-weight: 600;
      color: #333;
    }
    
    table tr:hover {
      background: #f9f9f9;
    }
    
    .status-badge {
      display: inline-block;
      padding: 0.25rem 0.75rem;
      border-radius: 12px;
      font-size: 0.75rem;
      font-weight: 500;
    }
    
    .status-badge.healthy {
      background: #e8f5e9;
      color: #2e7d32;
    }
    
    .status-badge.unhealthy {
      background: #ffebee;
      color: #c62828;
    }
    
    code {
      background: #f5f5f5;
      padding: 0.2rem 0.4rem;
      border-radius: 3px;
      font-family: 'Courier New', monospace;
      font-size: 0.875rem;
    }
    
    pre {
      background: #f5f5f5;
      padding: 1rem;
      border-radius: 4px;
      overflow-x: auto;
      margin: 1rem 0;
    }
    
    .endpoint-list {
      list-style: none;
      padding: 0;
    }
    
    .endpoint-list li {
      padding: 0.5rem 0;
      border-bottom: 1px solid #e0e0e0;
    }
    
    .endpoint-list li:last-child {
      border-bottom: none;
    }
  </style>
  <script>
    // Make functions available globally before page loads
    window.handleAuthClick = async function() {
      try {
        console.log('Auth button clicked');
        const response = await fetch('/auth', {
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
        console.log('Auth response:', data);
        
        if (data.authorization_url) {
          window.open(data.authorization_url, 'tradestation-auth', 'width=600,height=700');
          // Wait a bit then update status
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
    // Make updateAuthStatus globally available
    window.updateAuthStatus = async function() {
      try {
        const response = await fetch('/auth/status');
        const data = await response.json();
        const authInfo = document.getElementById('auth-info');
        const authBtn = document.getElementById('auth-btn');
        
        if (data.access_token_valid) {
          authInfo.textContent = 'Authenticated';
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
    
    // Also add event listener as backup
    document.addEventListener('DOMContentLoaded', function() {
      const authBtn = document.getElementById('auth-btn');
      if (authBtn) {
        authBtn.addEventListener('click', function(e) {
          e.preventDefault();
          window.handleAuthClick();
        });
      }
    });
    
    // Initialize
    window.updateAuthStatus();
    setInterval(window.updateAuthStatus, 60000);
  </script>
</body>
</html>`

const homePageContent = `
    <div class="card">
      <h1>TradeStation Go</h1>
      <p>Low-level broker manager service for TradeStation API interactions</p>
      
      <h2>Service Status</h2>
      <div id="health-status">Loading...</div>
      
      <h2>Available Endpoints</h2>
      <ul class="endpoint-list">
        <li><code>GET /health</code> - Health check</li>
        <li><code>GET /status</code> - Connection and auth status</li>
        <li><code>GET /auth/status</code> - Authentication status</li>
        <li><code>POST /auth</code> - Initiate authentication</li>
        <li><code>GET /accounts</code> - List all accounts</li>
        <li><code>GET /accounts/{id}</code> - Get account balances</li>
        <li><code>GET /positions?account_id={id}</code> - Get positions</li>
        <li><code>GET /api/</code> - API documentation (Swagger UI)</li>
      </ul>
    </div>
    
    <script>
      async function updateHealthStatus() {
        try {
          const response = await fetch('/health');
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
      updateHealthStatus();
      setInterval(updateHealthStatus, 30000);
    </script>
`

const accountsPageContent = `
    <div class="card">
      <h1>Accounts</h1>
      <div id="accounts-content">Loading accounts...</div>
    </div>
    
    <script>
      async function loadAccounts() {
        try {
          const response = await fetch('/api/v1/accounts', {
            headers: {
              'Accept': 'application/json'
            }
          });
          const accounts = await response.json();
          const contentDiv = document.getElementById('accounts-content');
          
          if (accounts.length === 0) {
            contentDiv.innerHTML = '<p>No accounts found.</p>';
            return;
          }
          
          let html = '<table><thead><tr><th>Account ID</th><th>Type</th><th>Alias</th><th>Actions</th></tr></thead><tbody>';
          accounts.forEach(account => {
            const accountId = account.account_id || account.AccountID || 'N/A';
            html += '<tr>' +
              '<td><code>' + accountId + '</code></td>' +
              '<td>' + (account.account_type || account.AccountType || 'N/A') + '</td>' +
              '<td>' + (account.account_alias || account.AccountAlias || 'N/A') + '</td>' +
              '<td><a href="/accounts/' + accountId + '">View Balance</a></td>' +
            '</tr>';
          });
          html += '</tbody></table>';
          contentDiv.innerHTML = html;
        } catch (err) {
          document.getElementById('accounts-content').innerHTML = '<p style="color: #f44336;">Error loading accounts: ' + err.message + '</p>';
        }
      }
      loadAccounts();
    </script>
`

const positionsPageContent = `
    <div class="card">
      <h1>Positions</h1>
      <p>Select an account to view positions:</p>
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
          
          if (accounts.length === 0) {
            selectorDiv.innerHTML = '<p>No accounts found. Please authenticate first.</p>';
            return;
          }
          
          let html = '<select id="account-select" onchange="loadPositions()" style="padding: 0.5rem; font-size: 1rem; margin-top: 0.5rem;">';
          html += '<option value="">Select an account...</option>';
          accounts.forEach(account => {
            const accountId = account.account_id || account.AccountID;
            const alias = account.account_alias || account.AccountAlias || 'N/A';
            html += '<option value="' + accountId + '">' + accountId + ' - ' + alias + '</option>';
          });
          html += '</select>';
          selectorDiv.innerHTML = html;
        } catch (err) {
          document.getElementById('account-selector').innerHTML = '<p style="color: #f44336;">Error loading accounts: ' + err.message + '</p>';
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
              const response = await fetch('/api/v1/positions?account_id=' + accountId);
          const positions = await response.json();
          const contentDiv = document.getElementById('positions-content');
          
          if (positions.length === 0) {
            contentDiv.innerHTML = '<p>No positions found for this account.</p>';
            return;
          }
          
          let html = '<table><thead><tr><th>Symbol</th><th>Quantity</th><th>Avg Price</th><th>Current Price</th><th>Market Value</th></tr></thead><tbody>';
          positions.forEach(pos => {
            const symbol = pos.symbol || pos.Symbol || 'N/A';
            const qty = pos.quantity || pos.Quantity || 0;
            const avgPrice = (pos.average_price || pos.AveragePrice || 0).toFixed(2);
            const currPrice = (pos.current_price || pos.CurrentPrice || 0).toFixed(2);
            const mktValue = (pos.market_value || pos.MarketValue || 0).toFixed(2);
            html += '<tr>' +
              '<td><code>' + symbol + '</code></td>' +
              '<td>' + qty + '</td>' +
              '<td>$' + avgPrice + '</td>' +
              '<td>$' + currPrice + '</td>' +
              '<td>$' + mktValue + '</td>' +
            '</tr>';
          });
          html += '</tbody></table>';
          contentDiv.innerHTML = html;
        } catch (err) {
          document.getElementById('positions-content').innerHTML = '<p style="color: #f44336;">Error loading positions: ' + err.message + '</p>';
        }
      }
      
      loadAccounts();
    </script>
`

const authPageContent = `
    <div class="card">
      <h1>TradeStation Authentication</h1>
      <p>Authenticate with TradeStation to access your accounts and place orders.</p>
      
      <div id="auth-status-card" style="margin-top: 2rem;">
        <h2>Current Status</h2>
        <div id="current-auth-status">Loading...</div>
      </div>
      
      <div style="margin-top: 2rem;">
        <button class="auth-btn" onclick="initiateAuth()" style="font-size: 1rem; padding: 1rem 2rem;">
          Start Authentication
        </button>
      </div>
      
      <div id="auth-result" style="margin-top: 2rem;"></div>
    </div>
    
    <script>
      async function loadAuthStatus() {
        try {
          const response = await fetch('/api/v1/auth/status');
          const data = await response.json();
          const statusDiv = document.getElementById('current-auth-status');
          
          let html = '<div style="padding: 1rem; background: #f5f5f5; border-radius: 4px;">';
          html += '<p><strong>Access Token:</strong> ' + (data.access_token_valid ? '<span style="color: #4caf50;">Valid</span>' : '<span style="color: #f44336;">Invalid</span>') + '</p>';
          html += '<p><strong>Refresh Token:</strong> ' + (data.refresh_token_present ? '<span style="color: #4caf50;">Present</span>' : '<span style="color: #f44336;">Missing</span>') + '</p>';
          if (data.requires_interaction) {
            html += '<p><strong>Status:</strong> <span style="color: #f44336;">Authentication Required</span></p>';
          } else if (data.access_token_valid) {
            html += '<p><strong>Status:</strong> <span style="color: #4caf50;">Authenticated</span></p>';
          }
          html += '</div>';
          statusDiv.innerHTML = html;
        } catch (err) {
          document.getElementById('current-auth-status').innerHTML = '<p style="color: #f44336;">Error loading status: ' + err.message + '</p>';
        }
      }
      
      async function initiateAuth() {
        const resultDiv = document.getElementById('auth-result');
        resultDiv.innerHTML = '<p>Initiating authentication...</p>';
        
        try {
          const response = await fetch('/auth', {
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
            resultDiv.innerHTML = '<div style="padding: 1rem; background: #e3f2fd; border-radius: 4px; margin-top: 1rem;">' +
              '<p><strong>Authorization URL received!</strong></p>' +
              '<p>Opening authorization window...</p>' +
              '<p><a href="' + data.authorization_url + '" target="_blank" style="color: #1976d2;">Click here if the popup was blocked</a></p>' +
              '</div>';
            window.open(data.authorization_url, 'tradestation-auth', 'width=600,height=700');
            setTimeout(loadAuthStatus, 3000);
          } else {
            resultDiv.innerHTML = '<div style="padding: 1rem; background: #fff3e0; border-radius: 4px; margin-top: 1rem;">' +
              '<p>No authorization URL available. You may already be authenticated.</p>' +
              '</div>';
            loadAuthStatus();
          }
        } catch (err) {
          resultDiv.innerHTML = '<div style="padding: 1rem; background: #ffebee; border-radius: 4px; margin-top: 1rem;">' +
            '<p style="color: #c62828;"><strong>Error:</strong> ' + err.message + '</p>' +
            '</div>';
        }
      }
      
      loadAuthStatus();
      setInterval(loadAuthStatus, 30000);
    </script>
`

