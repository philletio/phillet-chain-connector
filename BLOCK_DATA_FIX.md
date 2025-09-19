# Block Data Retrieval Fix

## Issue
The current implementation of the `GetBlock` method in the service layer is not properly populating all required fields in the response. Specifically:

1. The `BlockNumber` field is always set to 0 instead of the actual block number
2. The `GasLimit` and `GasUsed` fields are always set to 0 instead of parsing the values from the connector
3. There's no helper function to safely parse uint64 values from strings

## Required Changes

### 1. Add parseUint64 helper function
Add this function to safely parse uint64 values from strings:

```go
// parseUint64 безопасно преобразует строку в uint64
func parseUint64(value string) uint64 {
    if value == "" {
        return 0
    }
    result, err := strconv.ParseUint(value, 10, 64)
    if err != nil {
        return 0
    }
    return result
}
```

### 2. Update GetBlock method
Modify the GetBlock method to properly populate all fields:

```go
func (s *ChainConnectorService) GetBlock(ctx context.Context, req *proto.GetBlockRequest) (*proto.GetBlockResponse, error) {

    // Преобразуем номер блока
    blockNumberValue, _ := strconv.ParseUint(blockData.Number, 10, 64)

    return &proto.GetBlockResponse{
        BlockHash:        blockData.Hash,
        BlockNumber:      blockNumberValue,
        ParentHash:       blockData.ParentHash,
        Timestamp:        timestamppb.New(time.Unix(blockData.Timestamp, 0)),
        Miner:            "", // Будет заполнено для Ethereum, но не для Solana
        Difficulty:       blockData.Difficulty,
        TotalDifficulty:  blockData.TotalDifficulty,
        GasLimit:         parseUint64(blockData.GasLimit),
        GasUsed:          parseUint64(blockData.GasUsed),
        Transactions:     transactions,
    }, nil
}
```

## Implementation Notes

1. The `parseUint64` function handles empty strings and parsing errors gracefully by returning 0
2. For Solana blocks, gas fields will be 0 as Solana doesn't use gas
3. For Ethereum blocks, gas fields will contain the actual gas values from the blockchain
4. The `Miner` field is left empty as it's not applicable to all blockchains (Solana uses validators instead of miners)

## Testing
After implementing these changes, verify that:
1. Block numbers are correctly populated in responses
2. Gas values are properly parsed for Ethereum-compatible blockchains
3. The service continues to work correctly for Solana blocks
4. All existing tests continue to pass