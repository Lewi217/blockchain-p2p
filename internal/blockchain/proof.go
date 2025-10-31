package blockchain

import (
	"strings"
)

// MineBlock performs proof of work to mine a block
// It increments the nonce until the hash starts with 'difficulty' number of zeros
func MineBlock(block *Block, difficulty int) {
	// Create target string (e.g., "0000" for difficulty 4)
	target := strings.Repeat("0", difficulty)
	
	// Keep trying different nonces until we find a valid hash
	for {
		block.Hash = block.CalculateHash()
		
		// Check if hash starts with required zeros
		if strings.HasPrefix(block.Hash, target) {
			// Found valid hash!
			break
		}
		
		// Try next nonce
		block.Nonce++
	}
}

// IsValidProof checks if a block's hash satisfies the proof of work requirement
func IsValidProof(block *Block, difficulty int) bool {
	target := strings.Repeat("0", difficulty)
	return strings.HasPrefix(block.Hash, target)
}

// GetDifficulty calculates mining difficulty based on blockchain length
// This is a simple implementation - real blockchains adjust difficulty dynamically
func GetDifficulty(blockchainLength int) int {
	// Start with difficulty 2, increase every 10 blocks
	baseDifficulty := 2
	increase := blockchainLength / 10
	
	difficulty := baseDifficulty + increase
	
	// Cap maximum difficulty at 6 for this demo
	if difficulty > 6 {
		difficulty = 6
	}
	
	return difficulty
}