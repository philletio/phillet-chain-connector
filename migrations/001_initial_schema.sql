-- Initial database schema for Chain Connector Service

-- Enable UUID extension
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- Audit logs table
CREATE TABLE audit_logs (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    operation VARCHAR(100) NOT NULL,
    blockchain VARCHAR(50) NOT NULL,
    network VARCHAR(50) NOT NULL,
    resource_id VARCHAR(255),
    request_data JSONB,
    response_data JSONB,
    error_message TEXT,
    ip_address VARCHAR(45),
    user_agent TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Indexes for audit_logs
CREATE INDEX idx_audit_logs_blockchain_network ON audit_logs(blockchain, network);
CREATE INDEX idx_audit_logs_operation ON audit_logs(operation);
CREATE INDEX idx_audit_logs_created_at ON audit_logs(created_at);

-- Network status table
CREATE TABLE network_status (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    blockchain VARCHAR(50) NOT NULL,
    network VARCHAR(50) NOT NULL,
    url VARCHAR(500) NOT NULL,
    status VARCHAR(20) NOT NULL,
    block_number BIGINT NOT NULL,
    last_checked TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    response_time BIGINT NOT NULL,
    error_count INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    UNIQUE(blockchain, network)
);

-- Indexes for network_status
CREATE INDEX idx_network_status_blockchain_network ON network_status(blockchain, network);
CREATE INDEX idx_network_status_status ON network_status(status);
CREATE INDEX idx_network_status_last_checked ON network_status(last_checked);

-- Transaction cache table
CREATE TABLE transaction_cache (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    blockchain VARCHAR(50) NOT NULL,
    network VARCHAR(50) NOT NULL,
    transaction_hash VARCHAR(255) NOT NULL,
    from_address VARCHAR(255) NOT NULL,
    to_address VARCHAR(255) NOT NULL,
    value VARCHAR(100) NOT NULL,
    gas_price VARCHAR(100) NOT NULL,
    gas_used BIGINT NOT NULL,
    nonce BIGINT NOT NULL,
    block_hash VARCHAR(255) NOT NULL,
    block_number BIGINT NOT NULL,
    status VARCHAR(20) NOT NULL,
    logs JSONB,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    UNIQUE(blockchain, network, transaction_hash)
);

-- Indexes for transaction_cache
CREATE INDEX idx_transaction_cache_blockchain_network ON transaction_cache(blockchain, network);
CREATE INDEX idx_transaction_cache_from_address ON transaction_cache(from_address);
CREATE INDEX idx_transaction_cache_to_address ON transaction_cache(to_address);
CREATE INDEX idx_transaction_cache_block_number ON transaction_cache(block_number);
CREATE INDEX idx_transaction_cache_updated_at ON transaction_cache(updated_at);

-- Balance cache table
CREATE TABLE balance_cache (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    blockchain VARCHAR(50) NOT NULL,
    network VARCHAR(50) NOT NULL,
    address VARCHAR(255) NOT NULL,
    token_address VARCHAR(255),
    balance VARCHAR(100) NOT NULL,
    formatted_balance VARCHAR(100) NOT NULL,
    symbol VARCHAR(20) NOT NULL,
    decimals INTEGER NOT NULL,
    block_number BIGINT NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    UNIQUE(blockchain, network, address, COALESCE(token_address, ''))
);

-- Indexes for balance_cache
CREATE INDEX idx_balance_cache_blockchain_network ON balance_cache(blockchain, network);
CREATE INDEX idx_balance_cache_address ON balance_cache(address);
CREATE INDEX idx_balance_cache_token_address ON balance_cache(token_address);
CREATE INDEX idx_balance_cache_updated_at ON balance_cache(updated_at);

-- Gas price cache table
CREATE TABLE gas_price_cache (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    blockchain VARCHAR(50) NOT NULL,
    network VARCHAR(50) NOT NULL,
    gas_price VARCHAR(100) NOT NULL,
    max_fee_per_gas VARCHAR(100),
    max_priority_fee_per_gas VARCHAR(100),
    block_number BIGINT NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Indexes for gas_price_cache
CREATE INDEX idx_gas_price_cache_blockchain_network ON gas_price_cache(blockchain, network);
CREATE INDEX idx_gas_price_cache_created_at ON gas_price_cache(created_at);
CREATE INDEX idx_gas_price_cache_block_number ON gas_price_cache(block_number);