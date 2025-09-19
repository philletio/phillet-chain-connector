package connectors

import (
	"testing"
	
	"github.com/stretchr/testify/assert"
)

func TestConnectorTypeConstants(t *testing.T) {
	assert.Equal(t, ConnectorType("ethereum"), ConnectorTypeEthereum)
	assert.Equal(t, ConnectorType("solana"), ConnectorTypeSolana)
}