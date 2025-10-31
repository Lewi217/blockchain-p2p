package blockchain

import (
	"errors"
	"sync"
)

// Blockchain represents the entire chain of blocks
type Blockchain struct {
	Blocks []*Block
	mu     sync.RWMutex // Protects concurrent access
}

// NewBlockchain creates a new blockchain with genesis block
func NewBlockchain() *Blockchain {
	bc := &Blockchain{
		Blocks: make([]*Block, 0),
	}
	// Create genesis block (first block)
	genesisBlock := NewBlock(0, "Genesis Block", "0")
	genesisBlock.SetHash()
	bc.Blocks = append(bc.Blocks, genesisBlock)
	return bc
}

// GetLatestBlock returns the last block in the chain
func (bc *Blockchain) GetLatestBlock() *Block {
	bc.mu.RLock()
	defer bc.mu.RUnlock()
	
	if len(bc.Blocks) == 0 {
		return nil
	}
	return bc.Blocks[len(bc.Blocks)-1]
}

// AddBlock adds a new block to the blockchain
func (bc *Blockchain) AddBlock(data string) (*Block, error) {
	bc.mu.Lock()
	defer bc.mu.Unlock()

	previousBlock := bc.Blocks[len(bc.Blocks)-1]
	newBlock := NewBlock(previousBlock.Index+1, data, previousBlock.Hash)
	
	// Mine the block (proof of work)
	MineBlock(newBlock, 4) // difficulty of 4
	
	// Validate before adding
	if !bc.isValidNewBlock(newBlock, previousBlock) {
		return nil, errors.New("invalid block")
	}
	
	bc.Blocks = append(bc.Blocks, newBlock)
	return newBlock, nil
}

// AddBlockDirectly adds a block without mining (for receiving from network)
func (bc *Blockchain) AddBlockDirectly(block *Block) error {
	bc.mu.Lock()
	defer bc.mu.Unlock()

	if len(bc.Blocks) == 0 {
		return errors.New("blockchain is empty")
	}

	previousBlock := bc.Blocks[len(bc.Blocks)-1]
	
	if !bc.isValidNewBlock(block, previousBlock) {
		return errors.New("invalid block")
	}
	
	bc.Blocks = append(bc.Blocks, block)
	return nil
}

// isValidNewBlock checks if a new block is valid
func (bc *Blockchain) isValidNewBlock(newBlock, previousBlock *Block) bool {
	// Check index
	if previousBlock.Index+1 != newBlock.Index {
		return false
	}
	
	// Check previous hash
	if previousBlock.Hash != newBlock.PreviousHash {
		return false
	}
	
	// Check hash validity
	if !newBlock.IsValid() {
		return false
	}
	
	// Check proof of work (hash must start with required zeros)
	if !IsValidProof(newBlock, 4) {
		return false
	}
	
	return true
}

// IsValid checks if the entire blockchain is valid
func (bc *Blockchain) IsValid() bool {
	bc.mu.RLock()
	defer bc.mu.RUnlock()

	for i := 1; i < len(bc.Blocks); i++ {
		currentBlock := bc.Blocks[i]
		previousBlock := bc.Blocks[i-1]
		
		if !bc.isValidNewBlock(currentBlock, previousBlock) {
			return false
		}
	}
	return true
}

// ReplaceChain replaces the current chain with a new one if it's valid and longer
func (bc *Blockchain) ReplaceChain(newBlocks []*Block) error {
	bc.mu.Lock()
	defer bc.mu.Unlock()

	// New chain must be longer
	if len(newBlocks) <= len(bc.Blocks) {
		return errors.New("new chain is not longer than current chain")
	}
	
	// Validate the new chain
	if !bc.isChainValid(newBlocks) {
		return errors.New("new chain is invalid")
	}
	
	bc.Blocks = newBlocks
	return nil
}

// isChainValid validates an entire chain
func (bc *Blockchain) isChainValid(blocks []*Block) bool {
	if len(blocks) == 0 {
		return false
	}
	
	// Check genesis block
	if blocks[0].Index != 0 || blocks[0].PreviousHash != "0" {
		return false
	}
	
	for i := 1; i < len(blocks); i++ {
		if !bc.isValidNewBlock(blocks[i], blocks[i-1]) {
			return false
		}
	}
	return true
}

// GetLength returns the length of the blockchain
func (bc *Blockchain) GetLength() int {
	bc.mu.RLock()
	defer bc.mu.RUnlock()
	return len(bc.Blocks)
}

// GetBlocks returns a copy of all blocks
func (bc *Blockchain) GetBlocks() []*Block {
	bc.mu.RLock()
	defer bc.mu.RUnlock()
	
	blocks := make([]*Block, len(bc.Blocks))
	copy(blocks, bc.Blocks)
	return blocks
}