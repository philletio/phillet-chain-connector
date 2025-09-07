package service

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/sirupsen/logrus"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/philletio/phillet-chain-connector/api/proto"
	"github.com/philletio/phillet-chain-connector/internal/config"
	"github.com/philletio/phillet-chain-connector/internal/connectors"
	"github.com/philletio/phillet-chain-connector/internal/repository"
)

type ChainConnectorService struct {
	proto.UnimplementedChainConnectorServiceServer
	repo         *repository.PostgresRepository
	cfg          *config.Config
	log          *logrus.Logger
	connectorMgr *connectors.ConnectorManager
}

func NewChainConnectorService(repo *repository.PostgresRepository, cfg *config.Config, log *logrus.Logger) *ChainConnectorService {
	return &ChainConnectorService{
		repo:         repo,
		cfg:          cfg,
		log:          log,
		connectorMgr: connectors.NewConnectorManager(),
	}
}

// createConnector создает коннектор для указанного блокчейна
func (s *ChainConnectorService) createConnector(blockchain proto.Blockchain, network proto.Network) (connectors.BlockchainConnector, error) {
	// Получаем RPC конфигурацию
	rpcConfig, err := s.cfg.GetRPCConfig(s.getBlockchainName(blockchain), s.getNetworkName(network))
	if err != nil {
		return nil, fmt.Errorf("failed to get RPC config: %w", err)
	}

	// Определяем тип коннектора
	var connectorType connectors.ConnectorType
	switch blockchain {
	case proto.Blockchain_BLOCKCHAIN_ETHEREUM, proto.Blockchain_BLOCKCHAIN_POLYGON, proto.Blockchain_BLOCKCHAIN_BSC:
		connectorType = connectors.ConnectorTypeEthereum
	case proto.Blockchain_BLOCKCHAIN_SOLANA:
		connectorType = connectors.ConnectorTypeSolana
	default:
		return nil, fmt.Errorf("unsupported blockchain: %s", blockchain)
	}

	// Создаем коннектор
	connector, err := s.connectorMgr.Factory.CreateConnector(connectorType, rpcConfig.URL, s.log)
	if err != nil {
		return nil, fmt.Errorf("failed to create connector: %w", err)
	}

	return connector, nil
}

// getBlockchainName конвертирует enum в строку
func (s *ChainConnectorService) getBlockchainName(blockchain proto.Blockchain) string {
	switch blockchain {
	case proto.Blockchain_BLOCKCHAIN_ETHEREUM:
		return "ethereum"
	case proto.Blockchain_BLOCKCHAIN_POLYGON:
		return "polygon"
	case proto.Blockchain_BLOCKCHAIN_BSC:
		return "bsc"
	case proto.Blockchain_BLOCKCHAIN_SOLANA:
		return "solana"
	default:
		return "unknown"
	}
}

// getNetworkName конвертирует enum в строку
func (s *ChainConnectorService) getNetworkName(network proto.Network) string {
	switch network {
	case proto.Network_NETWORK_MAINNET:
		return "mainnet"
	case proto.Network_NETWORK_TESTNET:
		return "testnet"
	case proto.Network_NETWORK_DEVNET:
		return "devnet"
	default:
		return "mainnet"
	}
}

func (s *ChainConnectorService) GetBalance(ctx context.Context, req *proto.GetBalanceRequest) (*proto.GetBalanceResponse, error) {
	s.log.WithFields(logrus.Fields{
		"blockchain": req.Blockchain,
		"network":    req.Network,
		"address":    req.Address,
		"token":      req.TokenAddress,
	}).Info("GetBalance called")

	// Создаем коннектор
	connector, err := s.createConnector(req.Blockchain, req.Network)
	if err != nil {
		return nil, fmt.Errorf("failed to create connector: %w", err)
	}

	// Получаем баланс
	balance, err := connector.GetBalance(ctx, req.Address, req.TokenAddress)
	if err != nil {
		return nil, fmt.Errorf("failed to get balance: %w", err)
	}

	// Определяем символ токена
	symbol := "SOL"
	if req.Blockchain == proto.Blockchain_BLOCKCHAIN_ETHEREUM {
		symbol = "ETH"
	} else if req.Blockchain == proto.Blockchain_BLOCKCHAIN_POLYGON {
		symbol = "MATIC"
	} else if req.Blockchain == proto.Blockchain_BLOCKCHAIN_BSC {
		symbol = "BNB"
	}

	// Определяем decimals
	decimals := int32(9) // По умолчанию для Solana
	if req.Blockchain != proto.Blockchain_BLOCKCHAIN_SOLANA {
		decimals = 18 // Для EVM блокчейнов
	}

	return &proto.GetBalanceResponse{
		Balance:          balance,
		FormattedBalance: balance,
		Symbol:           symbol,
		Decimals:         decimals,
		LastUpdated:      timestamppb.Now(),
	}, nil
}

func (s *ChainConnectorService) SendTransaction(ctx context.Context, req *proto.SendTransactionRequest) (*proto.SendTransactionResponse, error) {
	s.log.WithFields(logrus.Fields{
		"blockchain": req.Blockchain,
		"network":    req.Network,
		"signed_tx":  req.SignedTransaction,
	}).Info("SendTransaction called")

	// Создаем коннектор
	connector, err := s.createConnector(req.Blockchain, req.Network)
	if err != nil {
		return nil, fmt.Errorf("failed to create connector: %w", err)
	}

	// Отправляем транзакцию
	txHash, err := connector.SendTransaction(ctx, "", "", "", req.SignedTransaction)
	if err != nil {
		return &proto.SendTransactionResponse{
			TransactionHash: "",
			Success:         false,
			ErrorMessage:    err.Error(),
			Timestamp:       timestamppb.Now(),
		}, nil
	}

	return &proto.SendTransactionResponse{
		TransactionHash: txHash,
		Success:         true,
		ErrorMessage:    "",
		Timestamp:       timestamppb.Now(),
	}, nil
}

func (s *ChainConnectorService) GetTransaction(ctx context.Context, req *proto.GetTransactionRequest) (*proto.GetTransactionResponse, error) {
	s.log.WithFields(logrus.Fields{
		"blockchain": req.Blockchain,
		"network":    req.Network,
		"txHash":     req.TransactionHash,
	}).Info("GetTransaction called")

	// Создаем коннектор
	connector, err := s.createConnector(req.Blockchain, req.Network)
	if err != nil {
		return nil, fmt.Errorf("failed to create connector: %w", err)
	}

	// Получаем транзакцию
	txData, err := connector.GetTransaction(ctx, req.TransactionHash)
	if err != nil {
		return nil, fmt.Errorf("failed to get transaction: %w", err)
	}

	// Конвертируем статус
	var status proto.TransactionStatus
	switch txData.Status {
	case "confirmed":
		status = proto.TransactionStatus_TRANSACTION_STATUS_CONFIRMED
	case "pending":
		status = proto.TransactionStatus_TRANSACTION_STATUS_PENDING
	case "failed":
		status = proto.TransactionStatus_TRANSACTION_STATUS_FAILED
	default:
		status = proto.TransactionStatus_TRANSACTION_STATUS_UNSPECIFIED
	}

	return &proto.GetTransactionResponse{
		TransactionHash: txData.Hash,
		FromAddress:     txData.From,
		ToAddress:       txData.To,
		Value:           txData.Amount,
		GasPrice:        txData.GasPrice,
		GasUsed:         uint64(0),                // Solana не использует gas
		Nonce:           uint64(txData.Timestamp), // Используем timestamp как nonce
		BlockHash:       "",
		BlockNumber:     uint64(0),
		Status:          status,
		Timestamp:       timestamppb.New(time.Unix(txData.Timestamp, 0)),
		Logs:            []*proto.Log{},
	}, nil
}

func (s *ChainConnectorService) GetBlock(ctx context.Context, req *proto.GetBlockRequest) (*proto.GetBlockResponse, error) {
	s.log.WithFields(logrus.Fields{
		"blockchain":   req.Blockchain,
		"network":      req.Network,
		"block_number": req.GetBlockNumber(),
		"block_hash":   req.GetBlockHash(),
	}).Info("GetBlock called")

	// Создаем коннектор
	connector, err := s.createConnector(req.Blockchain, req.Network)
	if err != nil {
		return nil, fmt.Errorf("failed to create connector: %w", err)
	}

	// Получаем номер блока
	blockNumber := req.GetBlockNumber()
	if blockNumber == 0 {
		blockNumber = 1 // По умолчанию
	}

	// Получаем блок
	blockData, err := connector.GetBlock(ctx, fmt.Sprintf("%d", blockNumber))
	if err != nil {
		return nil, fmt.Errorf("failed to get block: %w", err)
	}

	// Конвертируем транзакции
	transactions := make([]*proto.Transaction, 0)
	for _, txHash := range blockData.Transactions {
		transactions = append(transactions, &proto.Transaction{
			Hash: txHash,
		})
	}

	return &proto.GetBlockResponse{
		BlockHash:       blockData.Hash,
		BlockNumber:     uint64(0), // Будет заполнено из blockNumber
		ParentHash:      blockData.ParentHash,
		Timestamp:       timestamppb.New(time.Unix(blockData.Timestamp, 0)),
		Miner:           "",
		Difficulty:      blockData.Difficulty,
		TotalDifficulty: blockData.TotalDifficulty,
		GasLimit:        uint64(0), // Solana не использует gas
		GasUsed:         uint64(0), // Solana не использует gas
		Transactions:    transactions,
	}, nil
}

func (s *ChainConnectorService) GetNonce(ctx context.Context, req *proto.GetNonceRequest) (*proto.GetNonceResponse, error) {
	s.log.WithFields(logrus.Fields{
		"blockchain": req.Blockchain,
		"network":    req.Network,
		"address":    req.Address,
	}).Info("GetNonce called")

	// Создаем коннектор
	connector, err := s.createConnector(req.Blockchain, req.Network)
	if err != nil {
		return nil, fmt.Errorf("failed to create connector: %w", err)
	}

	// Получаем nonce
	nonce, err := connector.GetNonce(ctx, req.Address)
	if err != nil {
		return nil, fmt.Errorf("failed to get nonce: %w", err)
	}

	return &proto.GetNonceResponse{
		Nonce:     nonce,
		Timestamp: timestamppb.Now(),
	}, nil
}

func (s *ChainConnectorService) EstimateGas(ctx context.Context, req *proto.EstimateGasRequest) (*proto.EstimateGasResponse, error) {
	s.log.WithFields(logrus.Fields{
		"blockchain": req.Blockchain,
		"network":    req.Network,
		"from":       req.FromAddress,
		"to":         req.ToAddress,
		"value":      req.Value,
		"data":       req.Data,
	}).Info("EstimateGas called")

	// Создаем коннектор
	connector, err := s.createConnector(req.Blockchain, req.Network)
	if err != nil {
		return nil, fmt.Errorf("failed to create connector: %w", err)
	}

	// Оцениваем gas
	gasLimit, err := connector.EstimateGas(ctx, req.FromAddress, req.ToAddress, req.Value)
	if err != nil {
		return nil, fmt.Errorf("failed to estimate gas: %w", err)
	}

	// Получаем цену газа
	gasPrice, err := connector.GetGasPrice(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get gas price: %w", err)
	}

	// Вычисляем общую стоимость
	gasPriceInt, _ := strconv.ParseUint(gasPrice, 10, 64)
	totalCost := gasLimit * gasPriceInt

	return &proto.EstimateGasResponse{
		GasLimit:  gasLimit,
		GasPrice:  gasPrice,
		TotalCost: fmt.Sprintf("%d", totalCost),
		Timestamp: timestamppb.Now(),
	}, nil
}

func (s *ChainConnectorService) GetGasPrice(ctx context.Context, req *proto.GetGasPriceRequest) (*proto.GetGasPriceResponse, error) {
	s.log.WithFields(logrus.Fields{
		"blockchain": req.Blockchain,
		"network":    req.Network,
	}).Info("GetGasPrice called")

	// Создаем коннектор
	connector, err := s.createConnector(req.Blockchain, req.Network)
	if err != nil {
		return nil, fmt.Errorf("failed to create connector: %w", err)
	}

	// Получаем цену газа
	gasPrice, err := connector.GetGasPrice(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get gas price: %w", err)
	}

	return &proto.GetGasPriceResponse{
		GasPrice:             gasPrice,
		MaxFeePerGas:         gasPrice,
		MaxPriorityFeePerGas: "0",
		Timestamp:            timestamppb.Now(),
	}, nil
}

func (s *ChainConnectorService) GetLogs(ctx context.Context, req *proto.GetLogsRequest) (*proto.GetLogsResponse, error) {
	s.log.WithFields(logrus.Fields{
		"blockchain": req.Blockchain,
		"network":    req.Network,
		"contract":   req.ContractAddress,
		"topics":     req.Topics,
		"from_block": req.FromBlock,
		"to_block":   req.ToBlock,
	}).Info("GetLogs called")

	// Создаем коннектор
	connector, err := s.createConnector(req.Blockchain, req.Network)
	if err != nil {
		return nil, fmt.Errorf("failed to create connector: %w", err)
	}

	// Получаем логи
	logs, err := connector.GetLogs(ctx, req.ContractAddress, fmt.Sprintf("%d", req.FromBlock), fmt.Sprintf("%d", req.ToBlock))
	if err != nil {
		return nil, fmt.Errorf("failed to get logs: %w", err)
	}

	// Конвертируем логи
	protoLogs := make([]*proto.Log, 0)
	for _, log := range logs {
		protoLogs = append(protoLogs, &proto.Log{
			Address:          log.Address,
			Topics:           log.Topics,
			Data:             log.Data,
			LogIndex:         uint64(log.TxIndex),
			TransactionIndex: uint64(log.TxIndex),
			Removed:          log.Removed,
		})
	}

	return &proto.GetLogsResponse{
		Logs:      protoLogs,
		Timestamp: timestamppb.Now(),
	}, nil
}

func (s *ChainConnectorService) HealthCheck(ctx context.Context, req *proto.HealthCheckRequest) (*proto.HealthCheckResponse, error) {
	s.log.Info("HealthCheck called")

	// Проверяем подключение к базе данных
	dbStatus := "healthy"
	if err := s.repo.Ping(ctx); err != nil {
		dbStatus = "unhealthy"
		s.log.WithError(err).Error("Database health check failed")
	}

	// Проверяем подключение к блокчейну
	blockchainStatus := "healthy"
	if req.Blockchain != proto.Blockchain_BLOCKCHAIN_UNSPECIFIED {
		connector, err := s.createConnector(req.Blockchain, req.Network)
		if err != nil {
			blockchainStatus = "unhealthy"
			s.log.WithError(err).Error("Blockchain health check failed")
		} else {
			if err := connector.HealthCheck(ctx); err != nil {
				blockchainStatus = "unhealthy"
				s.log.WithError(err).Error("Blockchain health check failed")
			}
		}
	}

	return &proto.HealthCheckResponse{
		Healthy:     dbStatus == "healthy" && blockchainStatus == "healthy",
		Status:      fmt.Sprintf("db:%s,blockchain:%s", dbStatus, blockchainStatus),
		BlockNumber: 0,
		Timestamp:   timestamppb.Now(),
		Version:     "1.0.0",
	}, nil
}
