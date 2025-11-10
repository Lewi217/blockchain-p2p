package api

import (
	"encoding/json"
	"net/http"
	"strconv"

	"blockchain-p2p/internal/blockchain"
	"blockchain-p2p/internal/network"
	"github.com/gorilla/mux"
)

type APIServer struct {
	Blockchain *blockchain.Blockchain
	Node       *network.Node
}

// Response structures
type Response struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
}

type MineRequest struct {
	Data string `json:"data"`
}

// NewAPIServer creates a new API server
func NewAPIServer(bc *blockchain.Blockchain, node *network.Node) *APIServer {
	return &APIServer{
		Blockchain: bc,
		Node:       node,
	}
}

// GetBlockchain returns the entire blockchain
func (s *APIServer) GetBlockchain(w http.ResponseWriter, r *http.Request) {
	blocks := s.Blockchain.GetBlocks()
	
	response := Response{
		Success: true,
		Data: map[string]interface{}{
			"length": len(blocks),
			"blocks": blocks,
		},
	}
	
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// GetLatestBlock returns the latest block
func (s *APIServer) GetLatestBlock(w http.ResponseWriter, r *http.Request) {
	latestBlock := s.Blockchain.GetLatestBlock()
	
	if latestBlock == nil {
		response := Response{
			Success: false,
			Message: "No blocks found",
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(response)
		return
	}
	
	response := Response{
		Success: true,
		Data:    latestBlock,
	}
	
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// GetBlockByIndex returns a specific block by its index
func (s *APIServer) GetBlockByIndex(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	indexStr := vars["index"]
	
	index, err := strconv.ParseInt(indexStr, 10, 64)
	if err != nil {
		response := Response{
			Success: false,
			Message: "Invalid block index",
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(response)
		return
	}
	
	blocks := s.Blockchain.GetBlocks()
	
	if index < 0 || index >= int64(len(blocks)) {
		response := Response{
			Success: false,
			Message: "Block not found",
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(response)
		return
	}
	
	response := Response{
		Success: true,
		Data:    blocks[index],
	}
	
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// MineBlock mines a new block with the provided data
func (s *APIServer) MineBlock(w http.ResponseWriter, r *http.Request) {
	var req MineRequest
	
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		response := Response{
			Success: false,
			Message: "Invalid request body",
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(response)
		return
	}
	
	if req.Data == "" {
		response := Response{
			Success: false,
			Message: "Data field is required",
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(response)
		return
	}
	
	// Mine the block
	block, err := s.Blockchain.AddBlock(req.Data)
	if err != nil {
		response := Response{
			Success: false,
			Message: "Failed to mine block: " + err.Error(),
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(response)
		return
	}
	
	// Broadcast the new block to all peers
	s.Node.BroadcastNewBlock(block)
	
	response := Response{
		Success: true,
		Message: "Block mined successfully",
		Data:    block,
	}
	
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(response)
}

// ValidateBlockchain validates the entire blockchain
func (s *APIServer) ValidateBlockchain(w http.ResponseWriter, r *http.Request) {
	isValid := s.Blockchain.IsValid()
	
	response := Response{
		Success: true,
		Data: map[string]interface{}{
			"valid":  isValid,
			"length": s.Blockchain.GetLength(),
		},
	}
	
	if !isValid {
		response.Message = "Blockchain is invalid"
	} else {
		response.Message = "Blockchain is valid"
	}
	
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// GetStats returns blockchain statistics
func (s *APIServer) GetStats(w http.ResponseWriter, r *http.Request) {
	blocks := s.Blockchain.GetBlocks()
	latestBlock := s.Blockchain.GetLatestBlock()
	
	response := Response{
		Success: true,
		Data: map[string]interface{}{
			"total_blocks":      len(blocks),
			"latest_block_hash": latestBlock.Hash,
			"latest_block_index": latestBlock.Index,
			"is_valid":          s.Blockchain.IsValid(),
		},
	}
	
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// HealthCheck endpoint
func (s *APIServer) HealthCheck(w http.ResponseWriter, r *http.Request) {
	response := Response{
		Success: true,
		Message: "Blockchain node is running",
	}
	
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// ConnectToPeer connects to a new peer
func (s *APIServer) ConnectToPeer(w http.ResponseWriter, r *http.Request) {
	var req struct {
		PeerAddress string `json:"peer_address"`
	}
	
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		response := Response{
			Success: false,
			Message: "Invalid request body",
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(response)
		return
	}
	
	if req.PeerAddress == "" {
		response := Response{
			Success: false,
			Message: "peer_address is required",
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(response)
		return
	}
	
	err = s.Node.ConnectToPeer(req.PeerAddress)
	if err != nil {
		response := Response{
			Success: false,
			Message: "Failed to connect to peer: " + err.Error(),
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(response)
		return
	}
	
	response := Response{
		Success: true,
		Message: "Connected to peer successfully",
		Data: map[string]interface{}{
			"peer_address": req.PeerAddress,
		},
	}
	
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// GetPeers returns list of connected peers
func (s *APIServer) GetPeers(w http.ResponseWriter, r *http.Request) {
	peers := s.Node.GetPeerList()
	
	response := Response{
		Success: true,
		Data: map[string]interface{}{
			"count": len(peers),
			"peers": peers,
		},
	}
	
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// GetNodeInfo returns information about this node
func (s *APIServer) GetNodeInfo(w http.ResponseWriter, r *http.Request) {
	response := Response{
		Success: true,
		Data: map[string]interface{}{
			"node_id":       s.Node.ID,
			"address":       s.Node.Address,
			"peer_count":    s.Node.GetPeerCount(),
			"block_height":  s.Blockchain.GetLength(),
			"is_valid":      s.Blockchain.IsValid(),
		},
	}
	
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}