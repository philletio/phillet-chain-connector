package service

import (
	"testing"
	
	"github.com/stretchr/testify/assert"
	"github.com/philletio/phillet-chain-connector/api/proto"
)

func TestGetBlockchainName(t *testing.T) {
	// Create a new service instance
	service := &ChainConnectorService{}
	
	tests := []struct {
		blockchain proto.Blockchain
		expected   string
	}{
		{proto.Blockchain_BLOCKCHAIN_ETHEREUM, "ethereum"},
		{proto.Blockchain_BLOCKCHAIN_POLYGON, "polygon"},
		{proto.Blockchain_BLOCKCHAIN_BSC, "bsc"},
		{proto.Blockchain_BLOCKCHAIN_SOLANA, "solana"},
		{proto.Blockchain_BLOCKCHAIN_UNSPECIFIED, "unknown"},
	}
	
	for _, test := range tests {
		result := service.getBlockchainName(test.blockchain)
		assert.Equal(t, test.expected, result)
	}
}

func TestGetNetworkName(t *testing.T) {
	// Create a new service instance
	service := &ChainConnectorService{}
	
	tests := []struct {
		network  proto.Network
		expected string
	}{
		{proto.Network_NETWORK_MAINNET, "mainnet"},
		{proto.Network_NETWORK_TESTNET, "testnet"},
		{proto.Network_NETWORK_DEVNET, "devnet"},
		{proto.Network_NETWORK_UNSPECIFIED, "mainnet"},
	}
	
	for _, test := range tests {
		result := service.getNetworkName(test.network)
		assert.Equal(t, test.expected, result)
	}
}