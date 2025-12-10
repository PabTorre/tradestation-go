# Docker Deployment Guide

## Building the Image

### Basic Build
```bash
docker build -t tradestation-go:latest .
```

### Build with Specific Tag
```bash
docker build -t tradestation-go:v1.0.0 .
```

### Build for Different Architecture
```bash
docker buildx build --platform linux/amd64,linux/arm64 -t tradestation-go:latest .
```

## Running the Container

### Basic Run
```bash
docker run -d \
  --name tradestation-go \
  -p 3000:3000 \
  -e TRADESTATION_API_KEY=your_key \
  -e TRADESTATION_SECRET=your_secret \
  -e TRADESTATION_ACCOUNT_ID=your_account \
  -e TRADING_ENVIRONMENT=SIM \
  tradestation-go:latest
```

### With Docker Compose
```bash
# Create .env file with your credentials
cat > .env << EOF
TRADESTATION_API_KEY=your_key
TRADESTATION_SECRET=your_secret
TRADESTATION_ACCOUNT_ID=your_account
TRADING_ENVIRONMENT=SIM
EOF

# Start the service
docker-compose up -d
```

### With Persistent State
```bash
docker run -d \
  --name tradestation-go \
  -p 3000:3000 \
  -v tradestation-state:/app/.tradestation \
  -e TRADESTATION_API_KEY=your_key \
  -e TRADESTATION_SECRET=your_secret \
  -e TRADESTATION_ACCOUNT_ID=your_account \
  tradestation-go:latest
```

## Environment Variables

| Variable | Required | Default | Description |
|----------|----------|---------|-------------|
| `TRADESTATION_API_KEY` | Yes | - | TradeStation API key |
| `TRADESTATION_SECRET` | Yes | - | TradeStation API secret |
| `TRADESTATION_ACCOUNT_ID` | Yes | - | TradeStation account ID |
| `TRADING_ENVIRONMENT` | No | `SIM` | `SIM` or `LIVE` |
| `TRADESTATION_KEY_FILE` | No | `/app/.tradestation/key` | Encryption key file path |
| `TRADESTATION_STATE_FILE` | No | `/app/.tradestation/state.enc` | Auth state file path |
| `OAUTH2_CALLBACK_PORT` | No | `3001` | OAuth callback port |
| `TRADESTATION_DEBUG` | No | `false` | Enable debug logging |

## Image Details

- **Base Image**: `gcr.io/distroless/static-debian12:nonroot`
- **Go Version**: 1.23
- **Architecture**: linux/amd64
- **Size**: ~15-20MB (final image)
- **Security**: Non-root user, minimal attack surface

## Health Checks

The container includes a health check that runs every 30 seconds. You can check health status:

```bash
docker inspect --format='{{.State.Health.Status}}' tradestation-go
```

## Logs

View container logs:
```bash
docker logs tradestation-go
docker logs -f tradestation-go  # Follow logs
```

## Troubleshooting

### Container Won't Start
1. Check environment variables are set correctly
2. Verify API credentials are valid
3. Check logs: `docker logs tradestation-go`

### Authentication Issues
1. Ensure state volume is mounted for persistent auth
2. Check `TRADESTATION_STATE_FILE` path is writable
3. Verify OAuth callback port is accessible

### Build Issues
1. Ensure Go 1.23 is available in builder stage
2. Check all dependencies are in go.mod
3. Verify source code structure matches Dockerfile

## Production Deployment

For production, consider:
1. Using secrets management (Docker secrets, Kubernetes secrets, etc.)
2. Setting up proper logging aggregation
3. Configuring resource limits
4. Setting up monitoring and alerting
5. Using a reverse proxy (nginx, traefik) for HTTPS

