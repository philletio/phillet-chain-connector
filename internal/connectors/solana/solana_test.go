package solana

import (
	"testing"
	
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/assert"
)

func TestNewConnector(t *testing.T) {
	logger := logrus.New()
	config := RPCConfig{
		RPCURL:  "https://api.mainnet-beta.solana.com",
		WSURL:   "wss://api.mainnet-beta.solana.com",
		Network: "mainnet",
	}
	
	connector, err := NewConnector(config, logger)
	
	assert.NoError(t, err)
	assert.NotNil(t, connector)
	assert.Equal(t, config.RPCURL, connector.rpcURL)
	assert.Equal(t, config.Network, connector.network)
}

func TestGenerateMockHash(t *testing.T) {
	logger := logrus.New()
	config := RPCConfig{
		RPCURL:  "https://api.mainnet-beta.solana.com",
		WSURL:   "wss://api.mainnet-beta.solana.com",
		Network: "mainnet",
	}
	
	connector, err := NewConnector(config, logger)
	assert.NoError(t, err)
	
	hash1 := connector.generateMockHash()
	hash2 := connector.generateMockHash()
	
	assert.NotEqual(t, hash1, hash2)
	assert.Len(t, hash1, 64) // 32 bytes = 64 hex characters
}