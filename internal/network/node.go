package network

import (
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"

	"blockchain-p2p/internal/blockchain"
	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true 
	},
}


type Node struct {
	ID         string
	Address    string
	Blockchain *blockchain.Blockchain
	Peers      *PeerList
	mu         sync.RWMutex
}


func NewNode(address string, bc *blockchain.Blockchain) *Node {
	return &Node{
		ID:         uuid.New().String()[:8],
		Address:    address,
		Blockchain: bc,
		Peers:      NewPeerList(),
	}
}


func (n *Node) HandleWebSocket(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("❌ WebSocket upgrade failed: %v", err)
		return
	}

	peer := NewPeer(uuid.New().String()[:8], r.RemoteAddr, conn)
	n.Peers.Add(peer)


	n.sendLatestBlock(peer)

	
	go peer.WritePump()
	go peer.ReadPump(n.handleMessage)
}

func (n *Node) ConnectToPeer(peerAddress string) error {
	for _, peer := range n.Peers.GetAll() {
		if peer.Address == peerAddress {
			return fmt.Errorf("already connected to %s", peerAddress)
		}
	}

	log.Printf("🔗 Connecting to peer: %s", peerAddress)

	conn, _, err := websocket.DefaultDialer.Dial(peerAddress, nil)
	if err != nil {
		return fmt.Errorf("failed to connect: %v", err)
	}

	peer := NewPeer(uuid.New().String()[:8], peerAddress, conn)
	n.Peers.Add(peer)


	n.queryLatestBlock(peer)


	go peer.WritePump()
	go peer.ReadPump(n.handleMessage)

	log.Printf("✅ Connected to peer: %s", peerAddress)
	return nil
}


func (n *Node) handleMessage(peer *Peer, data []byte) {
	msg, err := FromJSON(string(data))
	if err != nil {
		log.Printf("❌ Failed to parse message: %v", err)
		return
	}

	log.Printf("📨 Received %s from peer %s", msg.Type, peer.ID)

	switch msg.Type {
	case TypeQueryLatest:
		n.sendLatestBlock(peer)

	case TypeQueryAll:
		n.sendBlockchain(peer)

	case TypeResponseBlock:
		n.handleBlockResponse(peer, msg)

	case TypeResponseChain:
		n.handleChainResponse(msg)

	case TypeNewBlock:
		n.handleNewBlock(msg)
	}
}


func (n *Node) handleBlockResponse(peer *Peer, msg *Message) {
	block, err := ParseBlockFromMessage(msg.Data)
	if err != nil {
		log.Printf("❌ Failed to parse block: %v", err)
		return
	}

	latestBlock := n.Blockchain.GetLatestBlock()


	if block.Index > latestBlock.Index {
		if block.PreviousHash == latestBlock.Hash {
			log.Printf("📦 Adding block #%d from peer %s", block.Index, peer.ID)
			err := n.Blockchain.AddBlockDirectly(block)
			if err != nil {
				log.Printf("❌ Failed to add block: %v", err)
				return
			}
			n.broadcastNewBlock(block)
		} else if block.Index > latestBlock.Index+1 {
			log.Printf("⚠️  We're behind, requesting full blockchain from peer %s", peer.ID)
			n.queryBlockchain(peer)
		}
	}
}


func (n *Node) handleChainResponse(msg *Message) {
	chain, err := ParseChainFromMessage(msg.Data)
	if err != nil {
		log.Printf("❌ Failed to parse chain: %v", err)
		return
	}

	if len(chain) == 0 {
		return
	}

	latestReceived := chain[len(chain)-1]
	latestLocal := n.Blockchain.GetLatestBlock()


	if latestReceived.Index > latestLocal.Index {
		log.Printf("🔄 Received longer chain (length: %d), attempting to replace...", len(chain))
		err := n.Blockchain.ReplaceChain(chain)
		if err != nil {
			log.Printf("❌ Failed to replace chain: %v", err)
		} else {
			log.Printf("✅ Blockchain replaced with longer valid chain")
		}
	}
}


func (n *Node) handleNewBlock(msg *Message) {
	block, err := ParseBlockFromMessage(msg.Data)
	if err != nil {
		log.Printf("❌ Failed to parse new block: %v", err)
		return
	}

	latestBlock := n.Blockchain.GetLatestBlock()

	
	if block.Index == latestBlock.Index+1 && block.PreviousHash == latestBlock.Hash {
		log.Printf("📦 Adding new mined block #%d", block.Index)
		err := n.Blockchain.AddBlockDirectly(block)
		if err != nil {
			log.Printf("❌ Failed to add new block: %v", err)
		}
	}
}


func (n *Node) sendLatestBlock(peer *Peer) {
	latestBlock := n.Blockchain.GetLatestBlock()
	msg := CreateResponseBlockMessage(latestBlock)
	
	jsonData, err := msg.ToJSON()
	if err != nil {
		log.Printf("❌ Failed to serialize message: %v", err)
		return
	}
	
	peer.Send([]byte(jsonData))
}

func (n *Node) sendBlockchain(peer *Peer) {
	blocks := n.Blockchain.GetBlocks()
	msg := CreateResponseChainMessage(blocks)
	
	jsonData, err := msg.ToJSON()
	if err != nil {
		log.Printf("❌ Failed to serialize message: %v", err)
		return
	}
	
	peer.Send([]byte(jsonData))
}

func (n *Node) queryLatestBlock(peer *Peer) {
	msg := CreateQueryLatestMessage()
	jsonData, _ := msg.ToJSON()
	peer.Send([]byte(jsonData))
}

func (n *Node) queryBlockchain(peer *Peer) {
	msg := CreateQueryAllMessage()
	jsonData, _ := msg.ToJSON()
	peer.Send([]byte(jsonData))
}

func (n *Node) BroadcastNewBlock(block *blockchain.Block) {
	msg := CreateNewBlockMessage(block)
	jsonData, err := msg.ToJSON()
	if err != nil {
		log.Printf("❌ Failed to serialize message: %v", err)
		return
	}
	
	log.Printf("📢 Broadcasting new block #%d to %d peers", block.Index, n.Peers.Count())
	n.Peers.Broadcast([]byte(jsonData))
}

func (n *Node) broadcastNewBlock(block *blockchain.Block) {
	n.BroadcastNewBlock(block)
}

func (n *Node) GetPeerCount() int {
	return n.Peers.Count()
}

func (n *Node) GetPeerList() []map[string]interface{} {
	peers := n.Peers.GetAll()
	result := make([]map[string]interface{}, len(peers))
	
	for i, peer := range peers {
		result[i] = map[string]interface{}{
			"id":        peer.ID,
			"address":   peer.Address,
			"active":    peer.IsActive,
			"last_seen": peer.LastSeen.Format(time.RFC3339),
		}
	}
	
	return result
}

func (n *Node) Start(port string) error {
	http.HandleFunc("/ws", n.HandleWebSocket)
	
	address := ":" + port
	n.Address = "ws://localhost" + address
	
	log.Printf("🌐 P2P Node started")
	log.Printf("   Node ID: %s", n.ID)
	log.Printf("   WebSocket: %s/ws", n.Address)
	
	return http.ListenAndServe(address, nil)
}