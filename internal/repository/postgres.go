package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/sirupsen/logrus"

	"github.com/philletio/phillet-chain-connector/internal/models"
)

// PostgresRepository реализует репозиторий для работы с PostgreSQL
type PostgresRepository struct {
	db     *sql.DB
	logger *logrus.Logger
}

// NewPostgresRepository создает новый репозиторий
func NewPostgresRepository(dsn string, logger *logrus.Logger) (*PostgresRepository, error) {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// Проверяем подключение
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return &PostgresRepository{
		db:     db,
		logger: logger,
	}, nil
}

// Close закрывает подключение к базе данных
func (r *PostgresRepository) Close() error {
	return r.db.Close()
}

// Ping проверяет подключение к базе данных
func (r *PostgresRepository) Ping(ctx context.Context) error {
	return r.db.PingContext(ctx)
}

// CreateAuditLog создает запись аудита
func (r *PostgresRepository) CreateAuditLog(ctx context.Context, auditLog *models.AuditLog) error {
	query := `
		INSERT INTO audit_logs (
			id, operation, blockchain, network, resource_id, 
			request_data, response_data, error_message, 
			ip_address, user_agent, created_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
	`

	requestData, err := json.Marshal(auditLog.RequestData)
	if err != nil {
		return fmt.Errorf("failed to marshal request data: %w", err)
	}

	responseData, err := json.Marshal(auditLog.ResponseData)
	if err != nil {
		return fmt.Errorf("failed to marshal response data: %w", err)
	}

	_, err = r.db.ExecContext(ctx, query,
		auditLog.ID,
		auditLog.Operation,
		auditLog.Blockchain,
		auditLog.Network,
		auditLog.ResourceID,
		requestData,
		responseData,
		auditLog.ErrorMessage,
		auditLog.IPAddress,
		auditLog.UserAgent,
		auditLog.CreatedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to create audit log: %w", err)
	}

	return nil
}

// GetAuditLogs возвращает записи аудита с фильтрацией
func (r *PostgresRepository) GetAuditLogs(ctx context.Context, blockchain, network, operation string, limit, offset int) ([]*models.AuditLog, error) {
	query := `
		SELECT id, operation, blockchain, network, resource_id, 
		       request_data, response_data, error_message, 
		       ip_address, user_agent, created_at
		FROM audit_logs
		WHERE ($1 = '' OR blockchain = $1)
		  AND ($2 = '' OR network = $2)
		  AND ($3 = '' OR operation = $3)
		ORDER BY created_at DESC
		LIMIT $4 OFFSET $5
	`

	rows, err := r.db.QueryContext(ctx, query, blockchain, network, operation, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to query audit logs: %w", err)
	}
	defer rows.Close()

	var auditLogs []*models.AuditLog
	for rows.Next() {
		auditLog := &models.AuditLog{}
		var requestData, responseData []byte

		err := rows.Scan(
			&auditLog.ID,
			&auditLog.Operation,
			&auditLog.Blockchain,
			&auditLog.Network,
			&auditLog.ResourceID,
			&requestData,
			&responseData,
			&auditLog.ErrorMessage,
			&auditLog.IPAddress,
			&auditLog.UserAgent,
			&auditLog.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan audit log: %w", err)
		}

		if len(requestData) > 0 {
			if err := json.Unmarshal(requestData, &auditLog.RequestData); err != nil {
				return nil, fmt.Errorf("failed to unmarshal request data: %w", err)
			}
		}

		if len(responseData) > 0 {
			if err := json.Unmarshal(responseData, &auditLog.ResponseData); err != nil {
				return nil, fmt.Errorf("failed to unmarshal response data: %w", err)
			}
		}

		auditLogs = append(auditLogs, auditLog)
	}

	return auditLogs, nil
}

// CreateNetworkStatus создает или обновляет статус сети
func (r *PostgresRepository) CreateNetworkStatus(ctx context.Context, status *models.NetworkStatus) error {
	query := `
		INSERT INTO network_status (
			id, blockchain, network, url, status, block_number, 
			last_checked, response_time, error_count, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		ON CONFLICT (blockchain, network) 
		DO UPDATE SET
			url = EXCLUDED.url,
			status = EXCLUDED.status,
			block_number = EXCLUDED.block_number,
			last_checked = EXCLUDED.last_checked,
			response_time = EXCLUDED.response_time,
			error_count = EXCLUDED.error_count,
			updated_at = EXCLUDED.updated_at
	`

	_, err := r.db.ExecContext(ctx, query,
		status.ID,
		status.Blockchain,
		status.Network,
		status.URL,
		status.Status,
		status.BlockNumber,
		status.LastChecked,
		status.ResponseTime,
		status.ErrorCount,
		status.CreatedAt,
		status.UpdatedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to create/update network status: %w", err)
	}

	return nil
}

// GetNetworkStatus возвращает статус сети
func (r *PostgresRepository) GetNetworkStatus(ctx context.Context, blockchain, network string) (*models.NetworkStatus, error) {
	query := `
		SELECT id, blockchain, network, url, status, block_number, 
		       last_checked, response_time, error_count, created_at, updated_at
		FROM network_status
		WHERE blockchain = $1 AND network = $2
	`

	status := &models.NetworkStatus{}
	err := r.db.QueryRowContext(ctx, query, blockchain, network).Scan(
		&status.ID,
		&status.Blockchain,
		&status.Network,
		&status.URL,
		&status.Status,
		&status.BlockNumber,
		&status.LastChecked,
		&status.ResponseTime,
		&status.ErrorCount,
		&status.CreatedAt,
		&status.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get network status: %w", err)
	}

	return status, nil
}

// CreateTransactionCache создает или обновляет кэш транзакции
func (r *PostgresRepository) CreateTransactionCache(ctx context.Context, cache *models.TransactionCache) error {
	query := `
		INSERT INTO transaction_cache (
			id, blockchain, network, transaction_hash, from_address, 
			to_address, value, gas_price, gas_used, nonce, 
			block_hash, block_number, status, logs, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16)
		ON CONFLICT (blockchain, network, transaction_hash) 
		DO UPDATE SET
			from_address = EXCLUDED.from_address,
			to_address = EXCLUDED.to_address,
			value = EXCLUDED.value,
			gas_price = EXCLUDED.gas_price,
			gas_used = EXCLUDED.gas_used,
			nonce = EXCLUDED.nonce,
			block_hash = EXCLUDED.block_hash,
			block_number = EXCLUDED.block_number,
			status = EXCLUDED.status,
			logs = EXCLUDED.logs,
			updated_at = EXCLUDED.updated_at
	`

	logsData, err := json.Marshal(cache.Logs)
	if err != nil {
		return fmt.Errorf("failed to marshal logs: %w", err)
	}

	_, err = r.db.ExecContext(ctx, query,
		cache.ID,
		cache.Blockchain,
		cache.Network,
		cache.TransactionHash,
		cache.FromAddress,
		cache.ToAddress,
		cache.Value,
		cache.GasPrice,
		cache.GasUsed,
		cache.Nonce,
		cache.BlockHash,
		cache.BlockNumber,
		cache.Status,
		logsData,
		cache.CreatedAt,
		cache.UpdatedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to create/update transaction cache: %w", err)
	}

	return nil
}

// GetTransactionCache возвращает кэш транзакции
func (r *PostgresRepository) GetTransactionCache(ctx context.Context, blockchain, network, txHash string) (*models.TransactionCache, error) {
	query := `
		SELECT id, blockchain, network, transaction_hash, from_address, 
		       to_address, value, gas_price, gas_used, nonce, 
		       block_hash, block_number, status, logs, created_at, updated_at
		FROM transaction_cache
		WHERE blockchain = $1 AND network = $2 AND transaction_hash = $3
	`

	cache := &models.TransactionCache{}
	var logsData []byte

	err := r.db.QueryRowContext(ctx, query, blockchain, network, txHash).Scan(
		&cache.ID,
		&cache.Blockchain,
		&cache.Network,
		&cache.TransactionHash,
		&cache.FromAddress,
		&cache.ToAddress,
		&cache.Value,
		&cache.GasPrice,
		&cache.GasUsed,
		&cache.Nonce,
		&cache.BlockHash,
		&cache.BlockNumber,
		&cache.Status,
		&logsData,
		&cache.CreatedAt,
		&cache.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get transaction cache: %w", err)
	}

	if len(logsData) > 0 {
		if err := json.Unmarshal(logsData, &cache.Logs); err != nil {
			return nil, fmt.Errorf("failed to unmarshal logs: %w", err)
		}
	}

	return cache, nil
}

// CreateBalanceCache создает или обновляет кэш баланса
func (r *PostgresRepository) CreateBalanceCache(ctx context.Context, cache *models.BalanceCache) error {
	query := `
		INSERT INTO balance_cache (
			id, blockchain, network, address, token_address, 
			balance, formatted_balance, symbol, decimals, 
			block_number, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
		ON CONFLICT (blockchain, network, address, COALESCE(token_address, '')) 
		DO UPDATE SET
			balance = EXCLUDED.balance,
			formatted_balance = EXCLUDED.formatted_balance,
			symbol = EXCLUDED.symbol,
			decimals = EXCLUDED.decimals,
			block_number = EXCLUDED.block_number,
			updated_at = EXCLUDED.updated_at
	`

	_, err := r.db.ExecContext(ctx, query,
		cache.ID,
		cache.Blockchain,
		cache.Network,
		cache.Address,
		cache.TokenAddress,
		cache.Balance,
		cache.FormattedBalance,
		cache.Symbol,
		cache.Decimals,
		cache.BlockNumber,
		cache.CreatedAt,
		cache.UpdatedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to create/update balance cache: %w", err)
	}

	return nil
}

// GetBalanceCache возвращает кэш баланса
func (r *PostgresRepository) GetBalanceCache(ctx context.Context, blockchain, network, address, tokenAddress string) (*models.BalanceCache, error) {
	query := `
		SELECT id, blockchain, network, address, token_address, 
		       balance, formatted_balance, symbol, decimals, 
		       block_number, created_at, updated_at
		FROM balance_cache
		WHERE blockchain = $1 AND network = $2 AND address = $3 AND COALESCE(token_address, '') = COALESCE($4, '')
	`

	cache := &models.BalanceCache{}
	err := r.db.QueryRowContext(ctx, query, blockchain, network, address, tokenAddress).Scan(
		&cache.ID,
		&cache.Blockchain,
		&cache.Network,
		&cache.Address,
		&cache.TokenAddress,
		&cache.Balance,
		&cache.FormattedBalance,
		&cache.Symbol,
		&cache.Decimals,
		&cache.BlockNumber,
		&cache.CreatedAt,
		&cache.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get balance cache: %w", err)
	}

	return cache, nil
}

// CreateGasPriceCache создает кэш цены газа
func (r *PostgresRepository) CreateGasPriceCache(ctx context.Context, cache *models.GasPriceCache) error {
	query := `
		INSERT INTO gas_price_cache (
			id, blockchain, network, gas_price, max_fee_per_gas, 
			max_priority_fee_per_gas, block_number, created_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`

	_, err := r.db.ExecContext(ctx, query,
		cache.ID,
		cache.Blockchain,
		cache.Network,
		cache.GasPrice,
		cache.MaxFeePerGas,
		cache.MaxPriorityFeePerGas,
		cache.BlockNumber,
		cache.CreatedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to create gas price cache: %w", err)
	}

	return nil
}

// GetLatestGasPriceCache возвращает последнюю цену газа
func (r *PostgresRepository) GetLatestGasPriceCache(ctx context.Context, blockchain, network string) (*models.GasPriceCache, error) {
	query := `
		SELECT id, blockchain, network, gas_price, max_fee_per_gas, 
		       max_priority_fee_per_gas, block_number, created_at
		FROM gas_price_cache
		WHERE blockchain = $1 AND network = $2
		ORDER BY created_at DESC
		LIMIT 1
	`

	cache := &models.GasPriceCache{}
	err := r.db.QueryRowContext(ctx, query, blockchain, network).Scan(
		&cache.ID,
		&cache.Blockchain,
		&cache.Network,
		&cache.GasPrice,
		&cache.MaxFeePerGas,
		&cache.MaxPriorityFeePerGas,
		&cache.BlockNumber,
		&cache.CreatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get latest gas price cache: %w", err)
	}

	return cache, nil
}

// CleanupOldCache очищает старые записи кэша
func (r *PostgresRepository) CleanupOldCache(ctx context.Context, olderThan time.Duration) error {
	// Очищаем старые записи аудита
	auditQuery := `DELETE FROM audit_logs WHERE created_at < $1`
	_, err := r.db.ExecContext(ctx, auditQuery, time.Now().Add(-olderThan))
	if err != nil {
		return fmt.Errorf("failed to cleanup old audit logs: %w", err)
	}

	// Очищаем старые записи кэша транзакций
	txQuery := `DELETE FROM transaction_cache WHERE updated_at < $1`
	_, err = r.db.ExecContext(ctx, txQuery, time.Now().Add(-olderThan))
	if err != nil {
		return fmt.Errorf("failed to cleanup old transaction cache: %w", err)
	}

	// Очищаем старые записи кэша балансов
	balanceQuery := `DELETE FROM balance_cache WHERE updated_at < $1`
	_, err = r.db.ExecContext(ctx, balanceQuery, time.Now().Add(-olderThan))
	if err != nil {
		return fmt.Errorf("failed to cleanup old balance cache: %w", err)
	}

	// Очищаем старые записи кэша цен газа
	gasQuery := `DELETE FROM gas_price_cache WHERE created_at < $1`
	_, err = r.db.ExecContext(ctx, gasQuery, time.Now().Add(-olderThan))
	if err != nil {
		return fmt.Errorf("failed to cleanup old gas price cache: %w", err)
	}

	return nil
}

// GetStats возвращает статистику использования
func (r *PostgresRepository) GetStats(ctx context.Context) (map[string]interface{}, error) {
	stats := make(map[string]interface{})

	// Количество записей аудита
	var auditCount int64
	err := r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM audit_logs").Scan(&auditCount)
	if err != nil {
		return nil, fmt.Errorf("failed to get audit count: %w", err)
	}
	stats["audit_logs_count"] = auditCount

	// Количество кэшированных транзакций
	var txCount int64
	err = r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM transaction_cache").Scan(&txCount)
	if err != nil {
		return nil, fmt.Errorf("failed to get transaction cache count: %w", err)
	}
	stats["transaction_cache_count"] = txCount

	// Количество кэшированных балансов
	var balanceCount int64
	err = r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM balance_cache").Scan(&balanceCount)
	if err != nil {
		return nil, fmt.Errorf("failed to get balance cache count: %w", err)
	}
	stats["balance_cache_count"] = balanceCount

	// Количество кэшированных цен газа
	var gasCount int64
	err = r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM gas_price_cache").Scan(&gasCount)
	if err != nil {
		return nil, fmt.Errorf("failed to get gas price cache count: %w", err)
	}
	stats["gas_price_cache_count"] = gasCount

	// Количество сетей
	var networkCount int64
	err = r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM network_status").Scan(&networkCount)
	if err != nil {
		return nil, fmt.Errorf("failed to get network status count: %w", err)
	}
	stats["network_status_count"] = networkCount

	return stats, nil
}
