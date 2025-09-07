package config

import (
	"fmt"
	"strings"
	"time"

	"github.com/spf13/viper"
)

// Config представляет конфигурацию Chain Connector Service
type Config struct {
	Server   ServerConfig   `mapstructure:"server"`
	Database DatabaseConfig `mapstructure:"database"`
	Chains   ChainsConfig   `mapstructure:"chains"`
	Logging  LoggingConfig  `mapstructure:"logging"`
}

// ServerConfig конфигурация gRPC сервера
type ServerConfig struct {
	GRPCPort     int           `mapstructure:"grpc_port"`
	HTTPPort     int           `mapstructure:"http_port"`
	ReadTimeout  time.Duration `mapstructure:"read_timeout"`
	WriteTimeout time.Duration `mapstructure:"write_timeout"`
}

// DatabaseConfig конфигурация базы данных
type DatabaseConfig struct {
	Host            string        `mapstructure:"host"`
	Port            int           `mapstructure:"port"`
	User            string        `mapstructure:"user"`
	Password        string        `mapstructure:"password"`
	DBName          string        `mapstructure:"dbname"`
	SSLMode         string        `mapstructure:"sslmode"`
	MaxOpenConns    int           `mapstructure:"max_open_conns"`
	MaxIdleConns    int           `mapstructure:"max_idle_conns"`
	ConnMaxLifetime time.Duration `mapstructure:"conn_max_lifetime"`
}

// ChainsConfig конфигурация блокчейн сетей
type ChainsConfig struct {
	Ethereum EthereumConfig `mapstructure:"ethereum"`
	Polygon  PolygonConfig  `mapstructure:"polygon"`
	BSC      BSCConfig      `mapstructure:"bsc"`
	Solana   SolanaConfig   `mapstructure:"solana"`
}

// EthereumConfig конфигурация Ethereum сетей
type EthereumConfig struct {
	Mainnet RPCConfig `mapstructure:"mainnet"`
	Testnet RPCConfig `mapstructure:"testnet"`
	Goerli  RPCConfig `mapstructure:"goerli"`
	Sepolia RPCConfig `mapstructure:"sepolia"`
}

// PolygonConfig конфигурация Polygon сетей
type PolygonConfig struct {
	Mainnet RPCConfig `mapstructure:"mainnet"`
	Testnet RPCConfig `mapstructure:"testnet"`
}

// BSCConfig конфигурация BSC сетей
type BSCConfig struct {
	Mainnet RPCConfig `mapstructure:"mainnet"`
	Testnet RPCConfig `mapstructure:"testnet"`
}

// SolanaConfig конфигурация Solana сетей
type SolanaConfig struct {
	Mainnet RPCConfig `mapstructure:"mainnet"`
	Testnet RPCConfig `mapstructure:"testnet"`
	Devnet  RPCConfig `mapstructure:"devnet"`
}

// RPCConfig конфигурация RPC подключения
type RPCConfig struct {
	URL      string        `mapstructure:"url"`
	Timeout  time.Duration `mapstructure:"timeout"`
	Retries  int           `mapstructure:"retries"`
	APIKey   string        `mapstructure:"api_key"`
	Username string        `mapstructure:"username"`
	Password string        `mapstructure:"password"`
}

// LoggingConfig конфигурация логирования
type LoggingConfig struct {
	Level  string `mapstructure:"level"`
	Format string `mapstructure:"format"`
}

// Load загружает конфигурацию из файла и environment variables
func Load() (*Config, error) {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath("./config")
	viper.AddConfigPath(".")

	// Environment variables
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	viper.AutomaticEnv()

	// Default values
	setDefaults()

	// Read config file
	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, fmt.Errorf("failed to read config file: %w", err)
		}
	}

	var config Config
	if err := viper.Unmarshal(&config); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	if err := validateConfig(&config); err != nil {
		return nil, fmt.Errorf("config validation failed: %w", err)
	}

	return &config, nil
}

// setDefaults устанавливает значения по умолчанию
func setDefaults() {
	// Server defaults
	viper.SetDefault("server.grpc_port", 50053)
	viper.SetDefault("server.http_port", 8080)
	viper.SetDefault("server.read_timeout", "30s")
	viper.SetDefault("server.write_timeout", "30s")

	// Database defaults
	viper.SetDefault("database.host", "localhost")
	viper.SetDefault("database.port", 5432)
	viper.SetDefault("database.user", "postgres")
	viper.SetDefault("database.password", "password")
	viper.SetDefault("database.dbname", "phillet_chain_connector")
	viper.SetDefault("database.sslmode", "disable")
	viper.SetDefault("database.max_open_conns", 25)
	viper.SetDefault("database.max_idle_conns", 5)
	viper.SetDefault("database.conn_max_lifetime", "5m")

	// Ethereum defaults
	viper.SetDefault("chains.ethereum.mainnet.url", "https://mainnet.infura.io/v3/your-api-key")
	viper.SetDefault("chains.ethereum.mainnet.timeout", "30s")
	viper.SetDefault("chains.ethereum.mainnet.retries", 3)
	viper.SetDefault("chains.ethereum.testnet.url", "https://goerli.infura.io/v3/your-api-key")
	viper.SetDefault("chains.ethereum.testnet.timeout", "30s")
	viper.SetDefault("chains.ethereum.testnet.retries", 3)
	viper.SetDefault("chains.ethereum.goerli.url", "https://goerli.infura.io/v3/your-api-key")
	viper.SetDefault("chains.ethereum.goerli.timeout", "30s")
	viper.SetDefault("chains.ethereum.goerli.retries", 3)
	viper.SetDefault("chains.ethereum.sepolia.url", "https://sepolia.infura.io/v3/your-api-key")
	viper.SetDefault("chains.ethereum.sepolia.timeout", "30s")
	viper.SetDefault("chains.ethereum.sepolia.retries", 3)

	// Polygon defaults
	viper.SetDefault("chains.polygon.mainnet.url", "https://polygon-rpc.com")
	viper.SetDefault("chains.polygon.mainnet.timeout", "30s")
	viper.SetDefault("chains.polygon.mainnet.retries", 3)
	viper.SetDefault("chains.polygon.testnet.url", "https://rpc-mumbai.maticvigil.com")
	viper.SetDefault("chains.polygon.testnet.timeout", "30s")
	viper.SetDefault("chains.polygon.testnet.retries", 3)

	// BSC defaults
	viper.SetDefault("chains.bsc.mainnet.url", "https://bsc-dataseed1.binance.org")
	viper.SetDefault("chains.bsc.mainnet.timeout", "30s")
	viper.SetDefault("chains.bsc.mainnet.retries", 3)
	viper.SetDefault("chains.bsc.testnet.url", "https://data-seed-prebsc-1-s1.binance.org:8545")
	viper.SetDefault("chains.bsc.testnet.timeout", "30s")
	viper.SetDefault("chains.bsc.testnet.retries", 3)

	// Solana defaults
	viper.SetDefault("chains.solana.mainnet.url", "https://api.mainnet-beta.solana.com")
	viper.SetDefault("chains.solana.mainnet.timeout", "30s")
	viper.SetDefault("chains.solana.mainnet.retries", 3)
	viper.SetDefault("chains.solana.testnet.url", "https://api.testnet.solana.com")
	viper.SetDefault("chains.solana.testnet.timeout", "30s")
	viper.SetDefault("chains.solana.testnet.retries", 3)
	viper.SetDefault("chains.solana.devnet.url", "https://api.devnet.solana.com")
	viper.SetDefault("chains.solana.devnet.timeout", "30s")
	viper.SetDefault("chains.solana.devnet.retries", 3)

	// Logging defaults
	viper.SetDefault("logging.level", "info")
	viper.SetDefault("logging.format", "json")
}

// validateConfig валидирует конфигурацию
func validateConfig(config *Config) error {
	if config.Server.GRPCPort <= 0 || config.Server.GRPCPort > 65535 {
		return fmt.Errorf("invalid gRPC port: %d", config.Server.GRPCPort)
	}

	if config.Server.HTTPPort <= 0 || config.Server.HTTPPort > 65535 {
		return fmt.Errorf("invalid HTTP port: %d", config.Server.HTTPPort)
	}

	if config.Database.Host == "" {
		return fmt.Errorf("database host is required")
	}

	if config.Database.Port <= 0 || config.Database.Port > 65535 {
		return fmt.Errorf("invalid database port: %d", config.Database.Port)
	}

	if config.Database.User == "" {
		return fmt.Errorf("database user is required")
	}

	if config.Database.DBName == "" {
		return fmt.Errorf("database name is required")
	}

	return nil
}

// GetDSN возвращает строку подключения к базе данных
func (c *Config) GetDSN() string {
	return fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		c.Database.Host,
		c.Database.Port,
		c.Database.User,
		c.Database.Password,
		c.Database.DBName,
		c.Database.SSLMode,
	)
}

// GetRPCConfig возвращает RPC конфигурацию для указанной сети
func (c *Config) GetRPCConfig(blockchain, network string) (*RPCConfig, error) {
	switch strings.ToLower(blockchain) {
	case "ethereum":
		switch strings.ToLower(network) {
		case "mainnet":
			return &c.Chains.Ethereum.Mainnet, nil
		case "testnet":
			return &c.Chains.Ethereum.Testnet, nil
		case "goerli":
			return &c.Chains.Ethereum.Goerli, nil
		case "sepolia":
			return &c.Chains.Ethereum.Sepolia, nil
		default:
			return nil, fmt.Errorf("unsupported Ethereum network: %s", network)
		}
	case "polygon":
		switch strings.ToLower(network) {
		case "mainnet":
			return &c.Chains.Polygon.Mainnet, nil
		case "testnet":
			return &c.Chains.Polygon.Testnet, nil
		default:
			return nil, fmt.Errorf("unsupported Polygon network: %s", network)
		}
	case "bsc":
		switch strings.ToLower(network) {
		case "mainnet":
			return &c.Chains.BSC.Mainnet, nil
		case "testnet":
			return &c.Chains.BSC.Testnet, nil
		default:
			return nil, fmt.Errorf("unsupported BSC network: %s", network)
		}
	case "solana":
		switch strings.ToLower(network) {
		case "mainnet":
			return &c.Chains.Solana.Mainnet, nil
		case "testnet":
			return &c.Chains.Solana.Testnet, nil
		case "devnet":
			return &c.Chains.Solana.Devnet, nil
		default:
			return nil, fmt.Errorf("unsupported Solana network: %s", network)
		}
	default:
		return nil, fmt.Errorf("unsupported blockchain: %s", blockchain)
	}
}

// String возвращает строковое представление конфигурации (без паролей)
func (c *Config) String() string {
	return fmt.Sprintf("Server: gRPC=%d, HTTP=%d | Database: %s:%d/%s | Logging: %s",
		c.Server.GRPCPort,
		c.Server.HTTPPort,
		c.Database.Host,
		c.Database.Port,
		c.Database.DBName,
		c.Logging.Level,
	)
}
