# Blockchain Relayer Farm

A robust, production-grade transaction relayer service for blockchain networks. This service accepts external transaction requests and routes them through managed relayer accounts, enabling flexible transaction submission strategies and account abstraction patterns.

## Overview

Blockchain Relayer Farm is a Go-based microservice that abstracts blockchain transaction submission behind a managed infrastructure layer. Instead of directly submitting transactions to the blockchain, clients can delegate transaction execution to this service, which:

- Routes requests through a pool of pre-funded relayer accounts
- Automatically manages account nonces to prevent conflicts
- Keeps relayer accounts funded with sufficient balance
- Dynamically adjusts gas prices based on network conditions
- Tracks transaction lifecycle from submission through confirmation
- Provides idempotent transaction submission (preventing duplicates)

## Architecture

The service follows a **clean layered architecture** pattern:

```
┌─────────────────────────────────────────┐
│         HTTP API (Gin)                  │
│     POST /api/v1/relay                  │
│     POST /api/v1/relay/:id              │
├─────────────────────────────────────────┤
│      Controller Layer                   │
│   (Request parsing & routing)           │
├─────────────────────────────────────────┤
│      Service Layer                      │
│   • RelayRequestManagerService          │
│   • RelayerService                      │
│   • FundingService                      │
│   • GasPriceService                     │
│   • AccountService                      │
│   • LockService                         │
├─────────────────────────────────────────┤
│      Repository Layer                   │
│   (Data access abstraction)             │
├─────────────────────────────────────────┤
│      External Systems                   │
│   • MySQL Database (GORM)               │
│   • Redis (distributed locks)           │
│   • Ethereum RPC Nodes                  │
│   • Smart Contracts (ERC-20, Multicall) │
└─────────────────────────────────────────┘
```

## Key Features

### 1. Multi-Network Support
- Extensible architecture supporting multiple EVM-compatible blockchains
- Per-network configuration for gas prices, funding amounts, and node endpoints
- Currently configured for Polygon (expandable to Ethereum, Optimism, Base, Arbitrum, etc.)

### 2. Relayer Account Management
- HD wallet derivation using BIP-44 standard
- Configurable account pool per network
- Automatic account selection based on availability
- Nonce management to prevent transaction conflicts

### 3. Automated Account Funding
- Background process monitors relayer account balances
- Batch funding via Multicall3 smart contract
- Configurable minimum balance thresholds per network
- Funding account validation on startup

### 4. Dynamic Gas Price Management
- Periodic fetching of current network gas prices
- Network-specific price multipliers for optimization
- Cached pricing to reduce RPC calls
- Configurable refresh intervals

### 5. Transaction Tracking
- Complete request lifecycle tracking (PENDING → SUBMITTED → SUCCESSFUL/FAILED)
- Transaction hash association
- Async confirmation monitoring
- Deterministic request ID generation (SHA-256 hash)

### 6. Request Deduplication
- Idempotent transaction submission
- Duplicate detection via deterministic request ID
- Safe for retry scenarios

### 7. Distributed Locking
- Redis-based coordination for multi-instance deployments
- Prevents concurrent nonce usage
- Atomic account assignment

## Technology Stack

| Component | Technology | Version |
|-----------|-----------|---------|
| **Language** | Go | 1.23.0 |
| **Web Framework** | Gin | v1.10.0 |
| **ORM** | GORM | v1.25.12 |
| **Database** | MySQL | (via driver v1.5.7) |
| **Cache/Locks** | Redis | (via go-redis v9.6.1) |
| **Blockchain** | go-ethereum | v1.14.10 |
| **HD Wallet** | go-ethereum-hdwallet | v0.1.2 |
| **DI Container** | samber/do | v1.6.0 |
| **Config** | YAML/yaml.v3 | v3.0.1 |

## Getting Started

### Prerequisites

- Go 1.23+
- MySQL 8.0+
- Redis 7.0+
- Ethereum RPC endpoint(s) (Infura, Alchemy, or local node)
- Relayer account funding (native tokens for target network)

### Installation

1. **Clone the repository:**
```bash
git clone https://github.com/srkyaganti/blockchain-relayer-farm.git
cd blockchain-relayer-farm
```

2. **Install dependencies:**
```bash
go mod download
```

3. **Set up database:**
```bash
# Create database
mysql -u root -p -e "CREATE DATABASE relayer_farm;"

# Run migrations
mysql -u root -p relayer_farm < resources/init000.sql
```

4. **Configure environment:**
```bash
# Edit with your settings (see Configuration section)
edit envs/config.yaml
```

5. **Run the service:**
```bash
go run app/main.go
```

## Configuration

### Environment Variables

The service reads configuration from `envs/config.yaml`. Key configuration sections:

#### Database
```yaml
database:
  host: localhost
  port: 3306
  user: relayer
  password: your_secure_password
  name: relayer_farm
```

#### Redis
```yaml
redis:
  host: localhost
  port: 6379
  password: ""
  db: 0
```

#### Networks
```yaml
networks:
  - name: polygon
    chain_id: 137
    enabled: true
    rpc_url: https://polygon-rpc.com/
    relayer_accounts: 5
    funding_interval_seconds: 3600
    min_balance_wei: 1000000000000000000  # 1 token
```

#### Funding Account
```yaml
funding:
  mnemonic: "your twelve word seed phrase here..."
  account_index: 0  # Derivation path: m/44'/60'/0'/0/0
```

See `envs/config.example.yaml` for complete reference.

## API Documentation

### Relay Transaction

**Endpoint:** `POST /api/v1/relay`

Submit a transaction to be relayed through the service.

**Request Body:**
```json
{
  "from": "0x...",           // Recipient of transaction (who called the function)
  "to": "0x...",             // Target contract address
  "value": "0",              // ETH value to send (in wei)
  "data": "0x...",           // Encoded function call
  "network": "polygon"       // Target network
}
```

**Response (Success - 200):**
```json
{
  "id": "abc123def456...",   // Deterministic relay request ID
  "from": "0x...",
  "to": "0x...",
  "network": "polygon",
  "status": "PENDING",
  "created_at": "2025-12-03T10:30:00Z"
}
```

**Response (Error - 400):**
```json
{
  "error": "Invalid network or missing required fields"
}
```

**Status Codes:**
- `200` - Request accepted and queued for relay
- `400` - Invalid request parameters
- `500` - Internal server error

---

### Get Relay Status

**Endpoint:** `POST /api/v1/relay/:id`

Query the status of a previously submitted relay request.

**URL Parameters:**
- `id` - Relay request ID from submission response

**Response (Success - 200):**
```json
{
  "id": "abc123def456...",
  "from": "0x...",
  "to": "0x...",
  "network": "polygon",
  "status": "SUCCESSFUL",
  "relay_transaction_hash": "0x...",
  "relay_attempt_count": 1,
  "created_at": "2025-12-03T10:30:00Z",
  "completed_at": "2025-12-03T10:32:15Z"
}
```

**Status Values:**
- `PENDING` - Awaiting relay submission
- `SUBMITTED` - Submitted to blockchain, awaiting confirmation
- `SUCCESSFUL` - Transaction confirmed on blockchain
- `FAILED` - Transaction failed or max retries exceeded
- `CANCELLED` - Request was cancelled

---

## Project Structure

```
blockchain-relayer-farm/
├── app/
│   └── main.go                      # Application entry point
├── internal/
│   ├── accessor/
│   │   └── blockchain_accessor.go   # Ethereum RPC interactions
│   ├── boot/
│   │   └── boot.go                  # Dependency injection setup
│   ├── config/
│   │   └── config.go                # Configuration loading
│   ├── constants/
│   │   ├── network.go               # Network definitions
│   │   ├── relay_attempt_status.go  # Status constants
│   │   └── relay_status.go          # Request status constants
│   ├── controller/
│   │   └── relay_controller.go      # HTTP request handlers
│   ├── errors/
│   │   ├── app_error.go             # Custom error types
│   │   └── codes.go                 # Error codes
│   ├── model/
│   │   ├── relay_attempt.go         # Attempt database model
│   │   └── relay_request.go         # Request database model
│   ├── repository/
│   │   ├── relay_attempt_repository.go
│   │   └── relay_request_repository.go
│   ├── service/
│   │   ├── account_service.go       # HD wallet management
│   │   ├── erc20_service.go         # Token operations
│   │   ├── funding_service.go       # Account funding logic
│   │   ├── gas_price_service.go     # Dynamic gas pricing
│   │   ├── lock_service.go          # Redis locks
│   │   ├── relay_request_manager_service.go
│   │   └── relayer_service.go       # Core relay logic
│   ├── router/
│   │   └── router.go                # Route definitions
│   └── types/
│       ├── account.go
│       ├── gas_price.go
│       ├── relay_request.go
│       ├── relay_response.go
│       ├── relay_attempt_config.go
│       └── get_relay_status.go
├── resources/
│   ├── abis/                        # Smart contract ABIs
│   │   ├── ERC20.abi
│   │   └── Multicall3.abi
│   ├── generated/                   # Go bindings from ABIs
│   │   ├── ERC20.go
│   │   └── Multicall3.go
│   └── init000.sql                  # Database schema
├── Dockerfile                        # Container image definition
├── go.mod / go.sum                  # Go dependencies
├── envs/
│   ├── config.yaml                  # Runtime configuration
│   └── config.example.yaml          # Configuration template
└── README.md                         # This file
```

## Database Schema

### relay_requests
Stores submitted relay requests and their status.

| Column | Type | Purpose |
|--------|------|---------|
| id | UUID | Deterministic ID (SHA-256 hash of request) |
| from_address | VARCHAR(255) | Original transaction sender |
| to_address | VARCHAR(255) | Target contract/address |
| value | DECIMAL(78,0) | ETH value (wei) |
| data | LONGTEXT | Encoded function call |
| network | VARCHAR(50) | Target network |
| status | VARCHAR(20) | Current status |
| created_at | TIMESTAMP | Creation time |
| updated_at | TIMESTAMP | Last update |

**Indexes:**
- PRIMARY KEY (id)
- network, status (query optimization)
- created_at (pagination)

### relay_attempts
Tracks individual relay attempts for each request.

| Column | Type | Purpose |
|--------|------|---------|
| id | UUID | Unique attempt ID |
| relay_request_id | UUID | Reference to relay_requests |
| relayer_address | VARCHAR(255) | Account used for relay |
| transaction_hash | VARCHAR(255) | Blockchain transaction hash |
| gas_used | BIGINT | Gas consumed |
| status | VARCHAR(20) | Attempt status |
| created_at | TIMESTAMP | Creation time |

**Indexes:**
- PRIMARY KEY (id)
- relay_request_id (foreign key optimization)
- transaction_hash (unique lookup)

## Development

### Building

```bash
go build -o relayer-farm app/main.go
```

### Running with Docker

```bash
docker build -t blockchain-relayer-farm .
docker run -e CONFIG_PATH=/etc/config/config.yaml \
           -v $(pwd)/envs/config.yaml:/etc/config/config.yaml \
           blockchain-relayer-farm
```

### Docker Compose (Local Development)

Create a `docker-compose.yml`:

```yaml
version: '3.8'
services:
  mysql:
    image: mysql:8.0
    environment:
      MYSQL_ROOT_PASSWORD: root
      MYSQL_DATABASE: relayer_farm
    ports:
      - "3306:3306"
    volumes:
      - ./resources/init000.sql:/docker-entrypoint-initdb.d/init.sql

  redis:
    image: redis:7-alpine
    ports:
      - "6379:6379"

  relayer:
    build: .
    depends_on:
      - mysql
      - redis
    ports:
      - "8080:8080"
    environment:
      CONFIG_PATH: /etc/config/config.yaml
    volumes:
      - ./envs/config.yaml:/etc/config/config.yaml
```

Then run:
```bash
docker-compose up
```

## Workflow Examples

### Example 1: Relay a Token Transfer

```bash
curl -X POST http://localhost:8080/api/v1/relay \
  -H "Content-Type: application/json" \
  -d '{
    "from": "0x1234567890123456789012345678901234567890",
    "to": "0xToken_Contract_Address",
    "value": "0",
    "data": "0xa9059cbb0000000000000000000000001234567890123456789012345678901234567890",
    "network": "polygon"
  }'
```

Response:
```json
{
  "id": "abc123def456...",
  "status": "PENDING",
  "created_at": "2025-12-03T10:30:00Z"
}
```

### Example 2: Check Relay Status

```bash
curl -X POST http://localhost:8080/api/v1/relay/abc123def456... \
  -H "Content-Type: application/json"
```

Response:
```json
{
  "id": "abc123def456...",
  "status": "SUCCESSFUL",
  "relay_transaction_hash": "0x...",
  "completed_at": "2025-12-03T10:32:15Z"
}
```

## Performance Characteristics

- **Transaction Throughput:** Depends on network capacity and configured relayer accounts
- **Confirmation Latency:** ~12-30 seconds after blockchain confirmation
- **Database Query Time:** <50ms for typical status queries
- **Lock Contention:** Minimal with Redis-based distributed locks

## Security Considerations

### Current Implementation
- Transactions signed on relayer accounts (private keys in service)
- Redis used for distributed locking (unencrypted communication)
- No API authentication (use network-level security)
- No rate limiting (implement at API gateway)

### Deployment Recommendations
- Run service within private network (no public internet exposure)
- Use TLS for Redis communication
- Implement API key/JWT authentication at gateway
- Add rate limiting and DDoS protection
- Use secrets management (HashiCorp Vault, AWS Secrets Manager)
- Enable database encryption at rest
- Monitor account balances for depletion attacks

## Troubleshooting

### Service Won't Start
1. Check MySQL connection: `mysql -u user -p -h host relayer_farm -e "SELECT 1;"`
2. Check Redis connection: `redis-cli ping`
3. Verify configuration file exists and is valid YAML
4. Check logs for specific error messages

### Transactions Not Relaying
1. Verify relayer accounts have sufficient balance
2. Check network RPC endpoint connectivity
3. Review gas price settings (may be too low)
4. Check relay request status endpoint for error details
5. Examine database for failed attempts

### High Gas Prices
1. Check gas price multiplier configuration
2. Verify network gas price data is updating
3. Consider increasing gas price update frequency

## Contributing

Contributions welcome! Please:
1. Fork the repository
2. Create a feature branch
3. Submit a pull request with clear description
4. Follow existing code style and patterns

## License

[Specify your license here - e.g., MIT, Apache 2.0]

## Support

For issues, questions, or suggestions:
- Open an issue on GitHub
- Check existing documentation
- Review database schema and models

## Roadmap

- [ ] Multi-signature support for funding
- [ ] Enhanced gas price optimization
- [ ] WebSocket support for real-time status updates
- [ ] Metrics and monitoring dashboard
- [ ] Advanced retry strategies
- [ ] Support for Layer 2 fast exits