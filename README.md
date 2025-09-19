# Chain Connector Service

A unified gRPC service for interacting with multiple blockchain networks including Ethereum, Polygon, BSC, and Solana.

## Table of Contents

- [Overview](#overview)
- [Features](#features)
- [Architecture](#architecture)
- [Supported Blockchains](#supported-blockchains)
- [Prerequisites](#prerequisites)
- [Installation](#installation)
- [Configuration](#configuration)
- [Usage](#usage)
- [API Reference](#api-reference)
- [Development](#development)
- [Testing](#testing)
- [Deployment](#deployment)
- [Contributing](#contributing)
- [License](#license)

## Overview

Chain Connector Service is a backend microservice that provides a unified interface for interacting with multiple blockchain networks. It exposes gRPC endpoints that allow clients to query blockchain data, send transactions, and monitor network status across different chains through a single integration point.

The service is designed to be lightweight, scalable, and easily extensible to support additional blockchain networks.

## Features

- **Multi-chain Support**: Unified interface for Ethereum, Polygon, BSC, and Solana
- **gRPC API**: High-performance RPC communication with type safety
- **Caching Layer**: PostgreSQL-based caching for improved performance
- **Health Monitoring**: Built-in health checks for all supported networks
- **Structured Logging**: JSON-formatted logs for better observability
- **Configuration Management**: Flexible configuration via YAML files and environment variables
- **Docker Support**: Containerized deployment with Docker Compose

## Architecture

The service follows a layered architecture:

```
┌────────────────────────────────────┐
│           gRPC Client              │
└─────────────────┬──────────────────┘
                  │
┌─────────────────▼──────────────────┐
│         gRPC Service               │
│  (chain_connector_service.go)      │
└─────────────────┬──────────────────┘
                  │
┌─────────────────▼──────────────────┐
│       Connector Manager            │
│      (connectors/interface.go)     │
└─────────────────┬──────────────────┘
                  │
┌─────────────────▼──────────────────┐
┌─────────────────▼──────────────────┐
│        Blockchain Connectors       │
│  ┌─────────────┐ ┌──────────────┐  │
│  │  Ethereum   │ │   Solana     │  │
│  │  Adapter    │ │   Adapter    │  │
│  └─────────────┘ └──────────────┘  │
└────────────────────────────────────┘
                  │
┌─────────────────▼──────────────────┐
│         External Networks          │
│  (Ethereum, Polygon, BSC, Solana)  │
└────────────────────────────────────┘
```

### Components

1. **gRPC Server**: Exposes the public API defined in [chain_connector.proto](api/proto/chain_connector.proto)
2. **Service Layer**: Implements business logic in [chain_connector_service.go](internal/service/chain_connector_service.go)
3. **Connector Manager**: Manages blockchain-specific connectors in [interface.go](internal/connectors/interface.go)
4. **Blockchain Adapters**: Chain-specific implementations for Ethereum and Solana
5. **Configuration**: Managed by [config.go](internal/config/config.go) using Viper
6. **Persistence**: PostgreSQL caching layer via [postgres.go](internal/repository/postgres.go)

## Supported Blockchains

| Blockchain | Networks        | Status |
|------------|-----------------|--------|
| Ethereum   | Mainnet, Testnet, Goerli, Sepolia | ✅ Active |
| Polygon    | Mainnet, Testnet | ✅ Active |
| BSC        | Mainnet, Testnet | ✅ Active |
| Solana     | Mainnet, Testnet, Devnet | ✅ Active |

## Prerequisites

- Go 1.24.2 or higher
- Docker and Docker Compose
- PostgreSQL 13+
- [Protocol Buffers Compiler](https://grpc.io/docs/protoc-installation/) (protoc)
- [grpcurl](https://github.com/fullstorydev/grpcurl) (for testing)

## Installation

1. Clone the repository:
   ```bash
   git clone https://github.com/philletio/phillet-chain-connector.git
   cd phillet-chain-connector
   ```

2. Install dependencies:
   ```bash
   go mod tidy
   ```

3. Generate protobuf files (if needed):
   ```bash
   protoc -I api/proto api/proto/chain_connector.proto --go_out=. --go-grpc_out=.
   ```

## Configuration

The service can be configured through a YAML file or environment variables. See [config.yaml](config.yaml) for the default configuration.

### Key Configuration Options

| Setting | Environment Variable | Default | Description |
|---------|----------------------|---------|-------------|
| gRPC Port | `SERVER_GRPC_PORT` | 50051 | Port for gRPC server |
| HTTP Port | `SERVER_HTTP_PORT` | 8080 | Port for HTTP server |
| Database Host | `DATABASE_HOST` | localhost | PostgreSQL host |
| Database Port | `DATABASE_PORT` | 5432 | PostgreSQL port |
| Database User | `DATABASE_USER` | phillet | PostgreSQL user |
| Database Password | `DATABASE_PASSWORD` | password | PostgreSQL password |
| Database Name | `DATABASE_DBNAME` | phillet_chain_connector | PostgreSQL database name |

### Blockchain RPC Configuration

Update the RPC URLs in [config.yaml](config.yaml) with your own API keys:

```yaml
chains:
  ethereum:
    mainnet:
      url: "https://mainnet.infura.io/v3/YOUR_INFURA_PROJECT_ID"
  solana:
    mainnet:
      url: "https://api.mainnet-beta.solana.com"
```

## Usage

### Running with Docker Compose (Recommended)

1. Start the services:
   ```bash
   docker-compose up -d
   ```

2. Run the Go service:
   ```bash
   go run cmd/grpc-server/main.go
   ```

### Running Directly

1. Start PostgreSQL:
   ```bash
   docker-compose up -d postgres
   ```

2. Run database migrations:
   ```bash
   psql -h localhost -U phillet -d phillet_chain_connector < migrations/001_initial_schema.sql
   ```

3. Start the service:
   ```bash
   go run cmd/grpc-server/main.go
   ```

## API Reference

The service exposes the following gRPC methods:

| Method | Description |
|--------|-------------|
| `GetBalance` | Get account balance for native or ERC-20 tokens |
| `SendTransaction` | Send a signed transaction to the network |
| `GetTransaction` | Get transaction details by hash |
| `GetBlock` | Get block information by number or hash |
| `GetNonce` | Get account nonce for transaction signing |
| `EstimateGas` | Estimate gas required for a transaction |
| `GetGasPrice` | Get current gas price |
| `GetLogs` | Get event logs for a contract |
| `HealthCheck` | Check service and network health |

### Example Usage with grpcurl

Get account balance:
```bash
grpcurl -plaintext -d '{"blockchain": "BLOCKCHAIN_ETHEREUM", "network": "NETWORK_MAINNET", "address": "0x742d35Cc6634C0532925a3b8D4C9db96C4b4d8b6"}' localhost:50051 localhost:50051 chain_connector.ChainConnectorService/GetBalance
```

Check service health:
```bash
grpcurl -plaintext localhost:50051 chain_connector.ChainConnectorService/HealthCheck
```

## Development

### Project Structure

```
.
├── api/proto/                 # Protocol Buffer definitions
├── cmd/grpc-server/          # Main application entry point
├── internal/
│   ├── config/               # Configuration management
│   ├── connectors/           # Blockchain connectors
│   ├── models/               # Data models
│   ├── repository/           # Database repository
│   └── service/              # Business logic
├── migrations/               # Database migrations
└── test_chain_connector.sh   # Test script
```

### Adding New Blockchain Support

1. Create a new connector in `internal/connectors/`
2. Implement the [BlockchainConnector](internal/connectors/interface.go#L12) interface
3. Add the connector to the [ConnectorManager](internal/connectors/interface.go#L328)
4. Update the configuration in [config.go](internal/config/config.go)

## Testing

Run the test script to verify the service:
```bash
./test_chain_connector.sh
```

This script will:
1. Start Docker services (PostgreSQL, Redis)
2. Run database migrations
3. Build and start the service
4. Test gRPC endpoints
5. Clean up resources

### Unit Tests

Run unit tests for individual packages:
```bash
go test ./...
```

## Deployment

### Building

Build the service binary:
```bash
go build -o bin/chain-connector cmd/grpc-server/main.go
```

### Running

Execute the binary:
```bash
./bin/chain-connector
```

### Environment Variables

For production deployments, configure using environment variables:

```bash
export SERVER_GRPC_PORT=50051
export DATABASE_HOST=your-db-host
export DATABASE_PASSWORD=your-db-password
./bin/chain-connector
```

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests if applicable
5. Run tests to ensure nothing is broken
6. Submit a pull request

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.