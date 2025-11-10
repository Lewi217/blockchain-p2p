package network

import (
	"encoding/json"
	"blockchain-p2p/internal/blockchain"
)

// MessageType defines the type of P2P message
type MessageType string

const (
	// Message types
	TypeQueryLatest    MessageType = "QUERY_LATEST"      // Request latest block
	TypeQueryAll       MessageType = "QUERY_ALL"         // Request entire blockchain
	TypeResponseBlock  MessageType = "RESPONSE_BLOCK"    // Send a block
	TypeResponseChain  MessageType = "RESPONSE_CHAIN"    // Send entire blockchain
	TypeNewBlock       MessageType = "NEW_BLOCK"         // Broadcast new block
	TypePeerDiscovery  MessageType = "PEER_DISCOVERY"    // Discover new peers
)

// Message represents a P2P message
type Message struct {
	Type MessageType `json:"type"`
	Data interface{} `json:"data"`
}

// NewMessage creates a new message
func NewMessage(msgType MessageType, data interface{}) *Message {
	return &Message{
		Type: msgType,
		Data: data,
	}
}

// ToJSON converts message to JSON string
func (m *Message) ToJSON() (string, error) {
	bytes, err := json.Marshal(m)
	if err != nil {
		return "", err
	}
	return string(bytes), nil
}

// FromJSON creates a message from JSON string
func FromJSON(jsonStr string) (*Message, error) {
	var msg Message
	err := json.Unmarshal([]byte(jsonStr), &msg)
	if err != nil {
		return nil, err
	}
	return &msg, nil
}

// ParseBlockFromMessage extracts a block from message data
func ParseBlockFromMessage(data interface{}) (*blockchain.Block, error) {
	jsonBytes, err := json.Marshal(data)
	if err != nil {
		return nil, err
	}
	
	var block blockchain.Block
	err = json.Unmarshal(jsonBytes, &block)
	if err != nil {
		return nil, err
	}
	
	return &block, nil
}

// ParseChainFromMessage extracts a blockchain from message data
func ParseChainFromMessage(data interface{}) ([]*blockchain.Block, error) {
	jsonBytes, err := json.Marshal(data)
	if err != nil {
		return nil, err
	}
	
	var blocks []*blockchain.Block
	err = json.Unmarshal(jsonBytes, &blocks)
	if err != nil {
		return nil, err
	}
	
	return blocks, nil
}

// CreateQueryLatestMessage creates a message to request the latest block
func CreateQueryLatestMessage() *Message {
	return NewMessage(TypeQueryLatest, nil)
}

// CreateQueryAllMessage creates a message to request the entire blockchain
func CreateQueryAllMessage() *Message {
	return NewMessage(TypeQueryAll, nil)
}

// CreateResponseBlockMessage creates a message with a block
func CreateResponseBlockMessage(block *blockchain.Block) *Message {
	return NewMessage(TypeResponseBlock, block)
}

// CreateResponseChainMessage creates a message with the entire blockchain
func CreateResponseChainMessage(blocks []*blockchain.Block) *Message {
	return NewMessage(TypeResponseChain, blocks)
}

// CreateNewBlockMessage creates a message to broadcast a new block
func CreateNewBlockMessage(block *blockchain.Block) *Message {
	return NewMessage(TypeNewBlock, block)
}