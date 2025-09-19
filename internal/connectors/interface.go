package connectors

import (
	"context"
	"fmt"
	"strings"

	"github.com/philletio/phillet-chain-connector/internal/connectors/ethereum"
	"github.com/philletio/phillet-chain-connector/internal/connectors/solana"
	"github.com/sirupsen/logrus"
)

// BlockchainConnector defines the interface for blockchain interactions
type BlockchainConnector interface {
	GetBalance(ctx context.Context, address, tokenAddress string) (string, error)
	SendTransaction(ctx context.Context, from, to, amount, privateKey string) (string, error)
	SendSignedTransaction(ctx context.Context, signedTx string) (string, error)
	GetTransaction(ctx context.Context, txHash string) (*TransactionData, error)
	GetBlock(ctx context.Context, blockNumber string) (*BlockData, error)
	GetNonce(ctx context.Context, address string) (uint64, error)
	EstimateGas(ctx context.Context, from, to, amount string) (uint64, error)
	GetGasPrice(ctx context.Context) (string, error)
	GetLogs(ctx context.Context, address, fromBlock, toBlock string) ([]*LogData, error)
	HealthCheck(ctx context.Context) error
	Close() error
}

// ConnectorType represents different blockchain types
type ConnectorType string

const (
	ConnectorTypeEthereum ConnectorType = "ethereum"
	ConnectorTypeSolana   ConnectorType = "solana"
)

// TransactionData represents transaction information
type TransactionData struct {
	Hash        string
	From        string
	To          string
	Amount      string
	Status      string
	BlockNumber string
	GasUsed     string
	GasPrice    string
	Timestamp   int64
}

// BlockData represents block information
type BlockData struct {
	Number          string
	Hash            string
	ParentHash      string
	Timestamp       int64
	Transactions    []string
	GasUsed         string
	GasLimit        string
	Difficulty      string
	TotalDifficulty string
}

// LogData represents event log information
type LogData struct {
	Address     string
	Topics      []string
	Data        string
	BlockNumber string
	TxHash      string
	TxIndex     uint
	BlockHash   string
	Index       uint
	Removed     bool
}

// ConnectorFactory creates blockchain connectors
type ConnectorFactory struct{}

// NewConnectorFactory creates a new connector factory
func NewConnectorFactory() *ConnectorFactory {
	return &ConnectorFactory{}
}

// CreateConnector creates a connector for the specified blockchain type
func (f *ConnectorFactory) CreateConnector(connectorType ConnectorType, rpcURL string, logger *logrus.Logger) (BlockchainConnector, error) {
	switch connectorType {
	case ConnectorTypeEthereum:
		// Create Ethereum connector
		config := ethereum.RPCConfig{
			RPCURL:  rpcURL,
			Network: "mainnet",
		}
		ethereumConnector, err := ethereum.NewConnector(config, logger)
		if err != nil {
			return nil, err
		}
		return &EthereumAdapter{connector: ethereumConnector}, nil
	case ConnectorTypeSolana:
		// Create Solana connector
		config := solana.RPCConfig{
			RPCURL:  rpcURL,
			WSURL:   strings.Replace(rpcURL, "https://", "wss://", 1),
			Network: "mainnet",
		}
		solanaConnector, err := solana.NewConnector(config, logger)
		if err != nil {
			return nil, err
		}
		return &SolanaAdapter{connector: solanaConnector}, nil
	default:
		return nil, fmt.Errorf("unsupported connector type: %s", connectorType)
	}
}

// CreateConnectorWithConfig creates a connector with specific configuration
func (f *ConnectorFactory) CreateConnectorWithConfig(connectorType ConnectorType, rpcURL, network string, logger *logrus.Logger) (BlockchainConnector, error) {
	switch connectorType {
	case ConnectorTypeEthereum:
		// Create Ethereum connector
		config := ethereum.RPCConfig{
			RPCURL:  rpcURL,
			Network: network,
		}
		ethereumConnector, err := ethereum.NewConnector(config, logger)
		if err != nil {
			return nil, err
		}
		return &EthereumAdapter{connector: ethereumConnector}, nil
	case ConnectorTypeSolana:
		// Create Solana connector
		config := solana.RPCConfig{
			RPCURL:  rpcURL,
			WSURL:   strings.Replace(rpcURL, "https://", "wss://", 1),
			Network: network,
		}
		solanaConnector, err := solana.NewConnector(config, logger)
		if err != nil {
			return nil, err
		}
		return &SolanaAdapter{connector: solanaConnector}, nil
	default:
		return nil, fmt.Errorf("unsupported connector type: %s", connectorType)
	}
}

// SolanaAdapter адаптирует Solana коннектор к общему интерфейсу
type SolanaAdapter struct {
	connector *solana.Connector
}

func (a *SolanaAdapter) GetBalance(ctx context.Context, address, tokenAddress string) (string, error) {
	return a.connector.GetBalance(ctx, address, tokenAddress)
}

func (a *SolanaAdapter) SendTransaction(ctx context.Context, from, to, amount, privateKey string) (string, error) {
	return a.connector.SendTransaction(ctx, from, to, amount, privateKey)
}

func (a *SolanaAdapter) SendSignedTransaction(ctx context.Context, signedTx string) (string, error) {
	// For Solana, we can use the same method as SendTransaction but pass the signedTx as privateKey
	return a.connector.SendTransaction(ctx, "", "", "", signedTx)
}

func (a *SolanaAdapter) GetTransaction(ctx context.Context, txHash string) (*TransactionData, error) {
	solanaTx, err := a.connector.GetTransaction(ctx, txHash)
	if err != nil {
		return nil, err
	}

	return &TransactionData{
		Hash:        solanaTx.Hash,
		From:        solanaTx.From,
		To:          solanaTx.To,
		Amount:      solanaTx.Amount,
		Status:      solanaTx.Status,
		BlockNumber: solanaTx.BlockNumber,
		GasUsed:     solanaTx.GasUsed,
		GasPrice:    solanaTx.GasPrice,
		Timestamp:   solanaTx.Timestamp,
	}, nil
}

func (a *SolanaAdapter) GetBlock(ctx context.Context, blockNumber string) (*BlockData, error) {
	solanaBlock, err := a.connector.GetBlock(ctx, blockNumber)
	if err != nil {
		return nil, err
	}

	return &BlockData{
		Number:          solanaBlock.Number,
		Hash:            solanaBlock.Hash,
		ParentHash:      solanaBlock.ParentHash,
		Timestamp:       solanaBlock.Timestamp,
		Transactions:    solanaBlock.Transactions,
		GasUsed:         solanaBlock.GasUsed,
		GasLimit:        solanaBlock.GasLimit,
		Difficulty:      solanaBlock.Difficulty,
		TotalDifficulty: solanaBlock.TotalDifficulty,
	}, nil
}

func (a *SolanaAdapter) GetNonce(ctx context.Context, address string) (uint64, error) {
	return a.connector.GetNonce(ctx, address)
}

func (a *SolanaAdapter) EstimateGas(ctx context.Context, from, to, amount string) (uint64, error) {
	return a.connector.EstimateGas(ctx, from, to, amount)
}

func (a *SolanaAdapter) GetGasPrice(ctx context.Context) (string, error) {
	return a.connector.GetGasPrice(ctx)
}

func (a *SolanaAdapter) GetLogs(ctx context.Context, address, fromBlock, toBlock string) ([]*LogData, error) {
	solanaLogs, err := a.connector.GetLogs(ctx, address, fromBlock, toBlock)
	if err != nil {
		return nil, err
	}

	logs := make([]*LogData, len(solanaLogs))
	for i, log := range solanaLogs {
		logs[i] = &LogData{
			Address:     log.Address,
			Topics:      log.Topics,
			Data:        log.Data,
			BlockNumber: log.BlockNumber,
			TxHash:      log.TxHash,
			TxIndex:     log.TxIndex,
			BlockHash:   log.BlockHash,
			Index:       log.Index,
			Removed:     log.Removed,
		}
	}

	return logs, nil
}

func (a *SolanaAdapter) HealthCheck(ctx context.Context) error {
	return a.connector.HealthCheck(ctx)
}

func (a *SolanaAdapter) Close() error {
	return a.connector.Close()
}

// EthereumAdapter adapts Ethereum connector to the common interface
type EthereumAdapter struct {
	connector *ethereum.Connector
}

func (a *EthereumAdapter) GetBalance(ctx context.Context, address, tokenAddress string) (string, error) {
	return a.connector.GetBalance(ctx, address, tokenAddress)
}

func (a *EthereumAdapter) SendTransaction(ctx context.Context, from, to, amount, privateKey string) (string, error) {
	return a.connector.SendTransaction(ctx, from, to, amount, privateKey)
}

func (a *EthereumAdapter) SendSignedTransaction(ctx context.Context, signedTx string) (string, error) {
	// For Ethereum, we can use the same method as SendTransaction but pass the signedTx as privateKey
	return a.connector.SendTransaction(ctx, "", "", "", signedTx)
}

func (a *EthereumAdapter) GetTransaction(ctx context.Context, txHash string) (*TransactionData, error) {
	ethereumTx, err := a.connector.GetTransaction(ctx, txHash)
	if err != nil {
		return nil, err
	}

	return &TransactionData{
		Hash:        ethereumTx.Hash,
		From:        ethereumTx.From,
		To:          ethereumTx.To,
		Amount:      ethereumTx.Amount,
		Status:      ethereumTx.Status,
		BlockNumber: ethereumTx.BlockNumber,
		GasUsed:     ethereumTx.GasUsed,
		GasPrice:    ethereumTx.GasPrice,
		Timestamp:   ethereumTx.Timestamp,
	}, nil
}

func (a *EthereumAdapter) GetBlock(ctx context.Context, blockNumber string) (*BlockData, error) {
	ethereumBlock, err := a.connector.GetBlock(ctx, blockNumber)
	if err != nil {
		return nil, err
	}

	return &BlockData{
		Number:          ethereumBlock.Number,
		Hash:            ethereumBlock.Hash,
		ParentHash:      ethereumBlock.ParentHash,
		Timestamp:       ethereumBlock.Timestamp,
		Transactions:    ethereumBlock.Transactions,
		GasUsed:         ethereumBlock.GasUsed,
		GasLimit:        ethereumBlock.GasLimit,
		Difficulty:      ethereumBlock.Difficulty,
		TotalDifficulty: ethereumBlock.TotalDifficulty,
	}, nil
}

func (a *EthereumAdapter) GetNonce(ctx context.Context, address string) (uint64, error) {
	return a.connector.GetNonce(ctx, address)
}

func (a *EthereumAdapter) EstimateGas(ctx context.Context, from, to, amount string) (uint64, error) {
	return a.connector.EstimateGas(ctx, from, to, amount)
}

func (a *EthereumAdapter) GetGasPrice(ctx context.Context) (string, error) {
	return a.connector.GetGasPrice(ctx)
}

func (a *EthereumAdapter) GetLogs(ctx context.Context, address, fromBlock, toBlock string) ([]*LogData, error) {
	ethereumLogs, err := a.connector.GetLogs(ctx, address, fromBlock, toBlock)
	if err != nil {
		return nil, err
	}

	logs := make([]*LogData, len(ethereumLogs))
	for i, log := range ethereumLogs {
		logs[i] = &LogData{
			Address:     log.Address,
			Topics:      log.Topics,
			Data:        log.Data,
			BlockNumber: log.BlockNumber,
			TxHash:      log.TxHash,
			TxIndex:     log.TxIndex,
			BlockHash:   log.BlockHash,
			Index:       log.Index,
			Removed:     log.Removed,
		}
	}

	return logs, nil
}

func (a *EthereumAdapter) HealthCheck(ctx context.Context) error {
	return a.connector.HealthCheck(ctx)
}

func (a *EthereumAdapter) Close() error {
	return a.connector.Close()
}

// ConnectorManager manages multiple blockchain connectors
type ConnectorManager struct {
	connectors map[string]BlockchainConnector
	Factory    *ConnectorFactory
}

// NewConnectorManager creates a new connector manager
func NewConnectorManager() *ConnectorManager {
	return &ConnectorManager{
		connectors: make(map[string]BlockchainConnector),
		Factory:    NewConnectorFactory(),
	}
}

// GetConnector returns a connector for the specified blockchain and network
func (m *ConnectorManager) GetConnector(blockchain, network, rpcURL string, logger *logrus.Logger) (BlockchainConnector, error) {
	key := fmt.Sprintf("%s-%s", blockchain, network)

	if connector, exists := m.connectors[key]; exists {
		return connector, nil
	}

	// Create connector based on blockchain type
	var connectorType ConnectorType
	switch blockchain {
	case "ethereum", "polygon", "bsc":
		connectorType = ConnectorTypeEthereum
	case "solana":
		connectorType = ConnectorTypeSolana
	default:
		return nil, fmt.Errorf("unsupported blockchain: %s", blockchain)
	}

	connector, err := m.Factory.CreateConnectorWithConfig(connectorType, rpcURL, network, logger)
	if err != nil {
		return nil, fmt.Errorf("failed to create connector for %s-%s: %w", blockchain, network, err)
	}

	// Cache the connector
	m.connectors[key] = connector

	return connector, nil
}

// Close closes all connectors
func (m *ConnectorManager) Close() error {
	for _, connector := range m.connectors {
		if err := connector.Close(); err != nil {
			return err
		}
	}
	return nil
}
