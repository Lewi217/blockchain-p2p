package main

import (
	"flag"
	"log"

	"blockchain-p2p/internal/blockchain"
	"blockchain-p2p/internal/network"
	"blockchain-p2p/pkg/api"
)

func main() {
	// Parse command line flags
	apiPort := flag.String("api-port", "8080", "API server port")
	p2pPort := flag.String("p2p-port", "6001", "P2P server port")
	peers := flag.String("peers", "", "Comma-separated list of peer addresses (e.g., ws://localhost:6001/ws)")
	flag.Parse()

	log.Println("🔗 Initializing Blockchain...")
	
	// Create a new blockchain
	bc := blockchain.NewBlockchain()
	
	log.Printf("✅ Genesis block created: %s\n", bc.GetLatestBlock().Hash)
	
	// Create P2P node
	node := network.NewNode("ws://localhost:"+*p2pPort, bc)
	
	// Start P2P server in a goroutine
	go func() {
		log.Printf("🌐 Starting P2P server on port %s...", *p2pPort)
		err := node.Start(*p2pPort)
		if err != nil {
			log.Fatalf("❌ P2P server failed: %v", err)
		}
	}()
	
	// Connect to initial peers if provided
	if *peers != "" {
		log.Printf("🔗 Connecting to initial peers...")
		// Parse and connect to peers (simplified)
		// In production, you'd parse the comma-separated list properly
		err := node.ConnectToPeer(*peers)
		if err != nil {
			log.Printf("⚠️  Failed to connect to peer: %v", err)
		}
	}
	
	// Create API server
	apiServer := api.NewAPIServer(bc, node)
	
	// Start the API server
	log.Fatalf("❌ API server failed: %v", apiServer.Start(*apiPort))
}