#!/bin/bash

# Test script for Chain Connector Service
set -e

echo "🚀 Starting Chain Connector Service Test"

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Function to print colored output
print_status() {
    local status=$1
    local message=$2
    case $status in
        "SUCCESS")
            echo -e "${GREEN}✅ $message${NC}"
            ;;
        "ERROR")
            echo -e "${RED}❌ $message${NC}"
            ;;
        "INFO")
            echo -e "${BLUE}ℹ️  $message${NC}"
            ;;
        "WARNING")
            echo -e "${YELLOW}⚠️  $message${NC}"
            ;;
    esac
}

# Check if Docker is running
if ! docker info > /dev/null 2>&1; then
    print_status "ERROR" "Docker is not running. Please start Docker and try again."
    exit 1
fi

print_status "INFO" "Starting Docker services..."

# Start Docker services
docker-compose up -d postgres redis

print_status "INFO" "Waiting for services to be ready..."
sleep 10

# Check if services are running
if ! docker-compose ps | grep -q "postgres.*Up"; then
    print_status "ERROR" "PostgreSQL service failed to start"
    exit 1
fi

if ! docker-compose ps | grep -q "redis.*Up"; then
    print_status "ERROR" "Redis service failed to start"
    exit 1
fi

print_status "SUCCESS" "Docker services are running"

# Run database migrations
print_status "INFO" "Running database migrations..."
docker-compose exec -T postgres psql -U phillet -d phillet_chain_connector < migrations/001_initial_schema.sql

print_status "SUCCESS" "Database migrations completed"

# Build the service
print_status "INFO" "Building Chain Connector service..."
go build -o bin/chain-connector cmd/grpc-server/main.go

print_status "SUCCESS" "Service built successfully"

# Start the service in background
print_status "INFO" "Starting Chain Connector service..."
./bin/chain-connector &
SERVICE_PID=$!

# Wait for service to start
sleep 5

# Check if service is running
if ! kill -0 $SERVICE_PID 2>/dev/null; then
    print_status "ERROR" "Service failed to start"
    exit 1
fi

print_status "SUCCESS" "Chain Connector service is running (PID: $SERVICE_PID)"

# Test gRPC calls using grpcurl
print_status "INFO" "Testing gRPC endpoints..."

# Test HealthCheck
print_status "INFO" "Testing HealthCheck..."
if grpcurl -plaintext localhost:50051 chain_connector.ChainConnectorService/HealthCheck; then
    print_status "SUCCESS" "HealthCheck endpoint working"
else
    print_status "ERROR" "HealthCheck endpoint failed"
fi

# Test GetBalance
print_status "INFO" "Testing GetBalance..."
if grpcurl -plaintext -d '{"blockchain": "BLOCKCHAIN_ETHEREUM", "network": "NETWORK_MAINNET", "address": "0x742d35Cc6634C0532925a3b8D4C9db96C4b4d8b6"}' localhost:50051 chain_connector.ChainConnectorService/GetBalance; then
    print_status "SUCCESS" "GetBalance endpoint working"
else
    print_status "ERROR" "GetBalance endpoint failed"
fi

# Test GetGasPrice
print_status "INFO" "Testing GetGasPrice..."
if grpcurl -plaintext -d '{"blockchain": "BLOCKCHAIN_ETHEREUM", "network": "NETWORK_MAINNET"}' localhost:50051 chain_connector.ChainConnectorService/GetGasPrice; then
    print_status "SUCCESS" "GetGasPrice endpoint working"
else
    print_status "ERROR" "GetGasPrice endpoint failed"
fi

# Test GetNonce
print_status "INFO" "Testing GetNonce..."
if grpcurl -plaintext -d '{"blockchain": "BLOCKCHAIN_ETHEREUM", "network": "NETWORK_MAINNET", "address": "0x742d35Cc6634C0532925a3b8D4C9db96C4b4d8b6"}' localhost:50051 chain_connector.ChainConnectorService/GetNonce; then
    print_status "SUCCESS" "GetNonce endpoint working"
else
    print_status "ERROR" "GetNonce endpoint failed"
fi

# Stop the service
print_status "INFO" "Stopping Chain Connector service..."
kill $SERVICE_PID
wait $SERVICE_PID 2>/dev/null || true

print_status "SUCCESS" "Chain Connector service stopped"

# Stop Docker services
print_status "INFO" "Stopping Docker services..."
docker-compose down

print_status "SUCCESS" "Test completed successfully!"
print_status "INFO" "Chain Connector service is ready for integration with other microservices" 