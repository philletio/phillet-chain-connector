package models

import (
	"time"

	"github.com/google/uuid"
)

// AuditLog представляет запись аудита
type AuditLog struct {
	ID           uuid.UUID              `json:"id" db:"id"`
	Operation    string                 `json:"operation" db:"operation"`
	Blockchain   string                 `json:"blockchain" db:"blockchain"`
	Network      string                 `json:"network" db:"network"`
	ResourceID   *string                `json:"resource_id" db:"resource_id"`
	RequestData  map[string]interface{} `json:"request_data" db:"request_data"`
	ResponseData map[string]interface{} `json:"response_data" db:"response_data"`
	ErrorMessage *string                `json:"error_message" db:"error_message"`
	IPAddress    *string                `json:"ip_address" db:"ip_address"`
	UserAgent    *string                `json:"user_agent" db:"user_agent"`
	CreatedAt    time.Time              `json:"created_at" db:"created_at"`
}

// NetworkStatus представляет статус сети
type NetworkStatus struct {
	ID           uuid.UUID `json:"id" db:"id"`
	Blockchain   string    `json:"blockchain" db:"blockchain"`
	Network      string    `json:"network" db:"network"`
	URL          string    `json:"url" db:"url"`
	Status       string    `json:"status" db:"status"`
	BlockNumber  uint64    `json:"block_number" db:"block_number"`
	LastChecked  time.Time `json:"last_checked" db:"last_checked"`
	ResponseTime int64     `json:"response_time" db:"response_time"` // в миллисекундах
	ErrorCount   int       `json:"error_count" db:"error_count"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time `json:"updated_at" db:"updated_at"`
}

// TransactionCache представляет кэш транзакций
type TransactionCache struct {
	ID              uuid.UUID              `json:"id" db:"id"`
	Blockchain      string                 `json:"blockchain" db:"blockchain"`
	Network         string                 `json:"network" db:"network"`
	TransactionHash string                 `json:"transaction_hash" db:"transaction_hash"`
	FromAddress     string                 `json:"from_address" db:"from_address"`
	ToAddress       string                 `json:"to_address" db:"to_address"`
	Value           string                 `json:"value" db:"value"`
	GasPrice        string                 `json:"gas_price" db:"gas_price"`
	GasUsed         uint64                 `json:"gas_used" db:"gas_used"`
	Nonce           uint64                 `json:"nonce" db:"nonce"`
	BlockHash       string                 `json:"block_hash" db:"block_hash"`
	BlockNumber     uint64                 `json:"block_number" db:"block_number"`
	Status          string                 `json:"status" db:"status"`
	Logs            map[string]interface{} `json:"logs" db:"logs"`
	CreatedAt       time.Time              `json:"created_at" db:"created_at"`
	UpdatedAt       time.Time              `json:"updated_at" db:"updated_at"`
}

// BalanceCache представляет кэш балансов
type BalanceCache struct {
	ID               uuid.UUID `json:"id" db:"id"`
	Blockchain       string    `json:"blockchain" db:"blockchain"`
	Network          string    `json:"network" db:"network"`
	Address          string    `json:"address" db:"address"`
	TokenAddress     *string   `json:"token_address" db:"token_address"`
	Balance          string    `json:"balance" db:"balance"`
	FormattedBalance string    `json:"formatted_balance" db:"formatted_balance"`
	Symbol           string    `json:"symbol" db:"symbol"`
	Decimals         int32     `json:"decimals" db:"decimals"`
	BlockNumber      uint64    `json:"block_number" db:"block_number"`
	CreatedAt        time.Time `json:"created_at" db:"created_at"`
	UpdatedAt        time.Time `json:"updated_at" db:"updated_at"`
}

// GasPriceCache представляет кэш цен газа
type GasPriceCache struct {
	ID                   uuid.UUID `json:"id" db:"id"`
	Blockchain           string    `json:"blockchain" db:"blockchain"`
	Network              string    `json:"network" db:"network"`
	GasPrice             string    `json:"gas_price" db:"gas_price"`
	MaxFeePerGas         *string   `json:"max_fee_per_gas" db:"max_fee_per_gas"`
	MaxPriorityFeePerGas *string   `json:"max_priority_fee_per_gas" db:"max_priority_fee_per_gas"`
	BlockNumber          uint64    `json:"block_number" db:"block_number"`
	CreatedAt            time.Time `json:"created_at" db:"created_at"`
}

// Request/Response модели для API

// GetBalanceRequest представляет запрос на получение баланса
type GetBalanceRequest struct {
	Blockchain   string `json:"blockchain" validate:"required"`
	Network      string `json:"network" validate:"required"`
	Address      string `json:"address" validate:"required"`
	TokenAddress string `json:"token_address"`
}

// GetBalanceResponse представляет ответ с балансом
type GetBalanceResponse struct {
	Balance          string    `json:"balance"`
	FormattedBalance string    `json:"formatted_balance"`
	Symbol           string    `json:"symbol"`
	Decimals         int32     `json:"decimals"`
	LastUpdated      time.Time `json:"last_updated"`
}

// SendTransactionRequest представляет запрос на отправку транзакции
type SendTransactionRequest struct {
	Blockchain        string `json:"blockchain" validate:"required"`
	Network           string `json:"network" validate:"required"`
	SignedTransaction string `json:"signed_transaction" validate:"required"`
}

// SendTransactionResponse представляет ответ с результатом отправки
type SendTransactionResponse struct {
	TransactionHash string    `json:"transaction_hash"`
	Success         bool      `json:"success"`
	ErrorMessage    string    `json:"error_message"`
	Timestamp       time.Time `json:"timestamp"`
}

// GetTransactionRequest представляет запрос на получение транзакции
type GetTransactionRequest struct {
	Blockchain      string `json:"blockchain" validate:"required"`
	Network         string `json:"network" validate:"required"`
	TransactionHash string `json:"transaction_hash" validate:"required"`
}

// GetTransactionResponse представляет ответ с информацией о транзакции
type GetTransactionResponse struct {
	TransactionHash string    `json:"transaction_hash"`
	FromAddress     string    `json:"from_address"`
	ToAddress       string    `json:"to_address"`
	Value           string    `json:"value"`
	GasPrice        string    `json:"gas_price"`
	GasUsed         uint64    `json:"gas_used"`
	Nonce           uint64    `json:"nonce"`
	BlockHash       string    `json:"block_hash"`
	BlockNumber     uint64    `json:"block_number"`
	Status          string    `json:"status"`
	Timestamp       time.Time `json:"timestamp"`
	Logs            []Log     `json:"logs"`
}

// Log представляет лог транзакции
type Log struct {
	Address          string   `json:"address"`
	Topics           []string `json:"topics"`
	Data             string   `json:"data"`
	LogIndex         uint64   `json:"log_index"`
	TransactionIndex uint64   `json:"transaction_index"`
	Removed          bool     `json:"removed"`
}

// GetBlockRequest представляет запрос на получение блока
type GetBlockRequest struct {
	Blockchain          string `json:"blockchain" validate:"required"`
	Network             string `json:"network" validate:"required"`
	BlockNumber         uint64 `json:"block_number"`
	BlockHash           string `json:"block_hash"`
	IncludeTransactions bool   `json:"include_transactions"`
}

// GetBlockResponse представляет ответ с информацией о блоке
type GetBlockResponse struct {
	BlockHash       string        `json:"block_hash"`
	BlockNumber     uint64        `json:"block_number"`
	ParentHash      string        `json:"parent_hash"`
	Timestamp       time.Time     `json:"timestamp"`
	Miner           string        `json:"miner"`
	Difficulty      string        `json:"difficulty"`
	TotalDifficulty string        `json:"total_difficulty"`
	GasLimit        uint64        `json:"gas_limit"`
	GasUsed         uint64        `json:"gas_used"`
	Transactions    []Transaction `json:"transactions"`
}

// Transaction представляет транзакцию в блоке
type Transaction struct {
	Hash     string `json:"hash"`
	From     string `json:"from"`
	To       string `json:"to"`
	Value    string `json:"value"`
	GasPrice string `json:"gas_price"`
	GasLimit uint64 `json:"gas_limit"`
	Nonce    uint64 `json:"nonce"`
	Data     string `json:"data"`
}

// GetNonceRequest представляет запрос на получение nonce
type GetNonceRequest struct {
	Blockchain string `json:"blockchain" validate:"required"`
	Network    string `json:"network" validate:"required"`
	Address    string `json:"address" validate:"required"`
}

// GetNonceResponse представляет ответ с nonce
type GetNonceResponse struct {
	Nonce     uint64    `json:"nonce"`
	Timestamp time.Time `json:"timestamp"`
}

// EstimateGasRequest представляет запрос на оценку газа
type EstimateGasRequest struct {
	Blockchain  string `json:"blockchain" validate:"required"`
	Network     string `json:"network" validate:"required"`
	FromAddress string `json:"from_address" validate:"required"`
	ToAddress   string `json:"to_address"`
	Value       string `json:"value"`
	Data        string `json:"data"`
}

// EstimateGasResponse представляет ответ с оценкой газа
type EstimateGasResponse struct {
	GasLimit  uint64    `json:"gas_limit"`
	GasPrice  string    `json:"gas_price"`
	TotalCost string    `json:"total_cost"`
	Timestamp time.Time `json:"timestamp"`
}

// GetGasPriceRequest представляет запрос на получение цены газа
type GetGasPriceRequest struct {
	Blockchain string `json:"blockchain" validate:"required"`
	Network    string `json:"network" validate:"required"`
}

// GetGasPriceResponse представляет ответ с ценой газа
type GetGasPriceResponse struct {
	GasPrice  string    `json:"gas_price"`
	Timestamp time.Time `json:"timestamp"`
}

// GetLogsRequest представляет запрос на получение логов
type GetLogsRequest struct {
	Blockchain      string   `json:"blockchain" validate:"required"`
	Network         string   `json:"network" validate:"required"`
	ContractAddress string   `json:"contract_address"`
	Topics          []string `json:"topics"`
	FromBlock       uint64   `json:"from_block"`
	ToBlock         uint64   `json:"to_block"`
}

// GetLogsResponse представляет ответ с логами
type GetLogsResponse struct {
	Logs      []Log     `json:"logs"`
	Timestamp time.Time `json:"timestamp"`
}

// HealthCheckRequest представляет запрос на проверку здоровья
type HealthCheckRequest struct {
	Blockchain string `json:"blockchain" validate:"required"`
	Network    string `json:"network" validate:"required"`
}

// HealthCheckResponse представляет ответ с состоянием здоровья
type HealthCheckResponse struct {
	Healthy     bool      `json:"healthy"`
	Status      string    `json:"status"`
	BlockNumber uint64    `json:"block_number"`
	Timestamp   time.Time `json:"timestamp"`
	Version     string    `json:"version"`
}
