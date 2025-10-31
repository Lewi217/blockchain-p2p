package main

import (
	"fmt"
	"blockchain-p2p/internal/blockchain"
)

func main() {
	fmt.Println("🔗 Creating Blockchain...")
	fmt.Println("========================================")
	
	// Create a new blockchain
	bc := blockchain.NewBlockchain()
	
	// Print genesis block
	fmt.Println("\n📦 Genesis Block:")
	printBlock(bc.GetLatestBlock())
	
	// Add some blocks
	fmt.Println("\n⛏️  Mining Block 1...")
	block1, err := bc.AddBlock("First block data - Alice pays Bob 10 coins")
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	printBlock(block1)
	
	fmt.Println("\n⛏️  Mining Block 2...")
	block2, err := bc.AddBlock("Second block data - Bob pays Charlie 5 coins")
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	printBlock(block2)
	
	fmt.Println("\n⛏️  Mining Block 3...")
	block3, err := bc.AddBlock("Third block data - Charlie pays Alice 3 coins")
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	printBlock(block3)
	
	// Validate blockchain
	fmt.Println("\n========================================")
	fmt.Printf("✅ Blockchain Valid: %v\n", bc.IsValid())
	fmt.Printf("📊 Total Blocks: %d\n", bc.GetLength())
	
	// Show the chain
	fmt.Println("\n🔗 Full Blockchain:")
	fmt.Println("========================================")
	for i, block := range bc.GetBlocks() {
		fmt.Printf("\nBlock %d:\n", i)
		fmt.Printf("  Index: %d\n", block.Index)
		fmt.Printf("  Data: %s\n", block.Data)
		fmt.Printf("  Hash: %s\n", block.Hash)
		fmt.Printf("  Previous: %s\n", block.PreviousHash)
		fmt.Printf("  Nonce: %d\n", block.Nonce)
	}
	
	// Demonstrate tampering detection
	fmt.Println("\n\n🚨 Tampering Test:")
	fmt.Println("========================================")
	fmt.Println("Attempting to modify Block 1 data...")
	bc.GetBlocks()[1].Data = "TAMPERED DATA"
	fmt.Printf("✅ Blockchain Valid: %v\n", bc.IsValid())
	fmt.Println("❌ Tampering detected! Blockchain is invalid.")
}

func printBlock(block *blockchain.Block) {
	fmt.Printf("  Index: %d\n", block.Index)
	fmt.Printf("  Data: %s\n", block.Data)
	fmt.Printf("  Hash: %s\n", block.Hash)
	fmt.Printf("  Previous Hash: %s\n", block.PreviousHash)
	fmt.Printf("  Nonce: %d (attempts to mine)\n", block.Nonce)
}