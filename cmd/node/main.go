package main

import (
	"flag"
	"log"

	"blockchain-p2p/internal/blockchain"
	"blockchain-p2p/pkg/api"
)

func main() {
	// Parse command line flags
	port := flag.String("port", "8080", "API server port")
	flag.Parse()

	log.Println("🔗 Initializing Blockchain...")
	
	// Create a new blockchain
	bc := blockchain.NewBlockchain()
	
	log.Printf("✅ Genesis block created: %s\n", bc.GetLatestBlock().Hash)
	
	// Create API server
	apiServer := api.NewAPIServer(bc)
	
	// Start the server
	log.Fatal(apiServer.Start(*port))
}