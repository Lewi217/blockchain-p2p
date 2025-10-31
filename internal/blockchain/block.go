package blockchain

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"strconv"
	"time"
)

// Block represents a single block in the blockchain
type Block struct {
	Index        int64  `json:"index"`
	Timestamp    int64  `json:"timestamp"`
	Data         string `json:"data"`
	PreviousHash string `json:"previous_hash"`
	Hash         string `json:"hash"`
	Nonce        int64  `json:"nonce"`
}

// NewBlock creates a new block with the given data
func NewBlock(index int64, data string, previousHash string) *Block {
	block := &Block{
		Index:        index,
		Timestamp:    time.Now().Unix(),
		Data:         data,
		PreviousHash: previousHash,
		Nonce:        0,
	}
	return block
}

// CalculateHash generates the hash for a block
func (b *Block) CalculateHash() string {
	// Combine all block data into a single string
	record := strconv.FormatInt(b.Index, 10) +
		strconv.FormatInt(b.Timestamp, 10) +
		b.Data +
		b.PreviousHash +
		strconv.FormatInt(b.Nonce, 10)

	// Create SHA-256 hash
	h := sha256.New()
	h.Write([]byte(record))
	hashed := h.Sum(nil)
	
	return hex.EncodeToString(hashed)
}

// SetHash calculates and sets the block's hash
func (b *Block) SetHash() {
	b.Hash = b.CalculateHash()
}

// IsValid checks if the block's hash is valid
func (b *Block) IsValid() bool {
	return b.Hash == b.CalculateHash()
}

// ToJSON converts block to JSON string
func (b *Block) ToJSON() (string, error) {
	bytes, err := json.Marshal(b)
	if err != nil {
		return "", err
	}
	return string(bytes), nil
}

// FromJSON creates a block from JSON string
func FromJSON(jsonStr string) (*Block, error) {
	var block Block
	err := json.Unmarshal([]byte(jsonStr), &block)
	if err != nil {
		return nil, err
	}
	return &block, nil
}