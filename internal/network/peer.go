package network

import (
	"log"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

// Peer represents a connected peer
type Peer struct {
	ID         string
	Address    string
	Conn       *websocket.Conn
	SendQueue  chan []byte
	mu         sync.Mutex
	IsActive   bool
	LastSeen   time.Time
}

// NewPeer creates a new peer
func NewPeer(id string, address string, conn *websocket.Conn) *Peer {
	return &Peer{
		ID:        id,
		Address:   address,
		Conn:      conn,
		SendQueue: make(chan []byte, 256),
		IsActive:  true,
		LastSeen:  time.Now(),
	}
}

// Send queues a message to be sent to the peer
func (p *Peer) Send(data []byte) {
	if !p.IsActive {
		return
	}
	
	select {
	case p.SendQueue <- data:
	default:
		log.Printf("⚠️  Send queue full for peer %s", p.ID)
	}
}

// WritePump handles sending messages to the peer
func (p *Peer) WritePump() {
	ticker := time.NewTicker(30 * time.Second)
	defer func() {
		ticker.Stop()
		p.Close()
	}()

	for {
		select {
		case message, ok := <-p.SendQueue:
			if !ok {
				p.Conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			p.Conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			err := p.Conn.WriteMessage(websocket.TextMessage, message)
			if err != nil {
				log.Printf("❌ Write error to peer %s: %v", p.ID, err)
				return
			}

		case <-ticker.C:
			// Send ping to keep connection alive
			p.Conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := p.Conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

// ReadPump handles receiving messages from the peer
func (p *Peer) ReadPump(handler func(*Peer, []byte)) {
	defer p.Close()

	p.Conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	p.Conn.SetPongHandler(func(string) error {
		p.Conn.SetReadDeadline(time.Now().Add(60 * time.Second))
		return nil
	})

	for {
		_, message, err := p.Conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("❌ Read error from peer %s: %v", p.ID, err)
			}
			break
		}

		p.LastSeen = time.Now()
		handler(p, message)
	}
}

// Close closes the peer connection
func (p *Peer) Close() {
	p.mu.Lock()
	defer p.mu.Unlock()

	if !p.IsActive {
		return
	}

	p.IsActive = false
	close(p.SendQueue)
	p.Conn.Close()
	log.Printf("🔌 Peer %s disconnected", p.ID)
}

// PeerList manages a list of peers
type PeerList struct {
	peers map[string]*Peer
	mu    sync.RWMutex
}

// NewPeerList creates a new peer list
func NewPeerList() *PeerList {
	return &PeerList{
		peers: make(map[string]*Peer),
	}
}

// Add adds a peer to the list
func (pl *PeerList) Add(peer *Peer) {
	pl.mu.Lock()
	defer pl.mu.Unlock()
	pl.peers[peer.ID] = peer
	log.Printf("➕ Peer added: %s (%s)", peer.ID, peer.Address)
}

// Remove removes a peer from the list
func (pl *PeerList) Remove(peerID string) {
	pl.mu.Lock()
	defer pl.mu.Unlock()
	
	if peer, exists := pl.peers[peerID]; exists {
		peer.Close()
		delete(pl.peers, peerID)
		log.Printf("➖ Peer removed: %s", peerID)
	}
}

// Get retrieves a peer by ID
func (pl *PeerList) Get(peerID string) (*Peer, bool) {
	pl.mu.RLock()
	defer pl.mu.RUnlock()
	peer, exists := pl.peers[peerID]
	return peer, exists
}

// GetAll returns all active peers
func (pl *PeerList) GetAll() []*Peer {
	pl.mu.RLock()
	defer pl.mu.RUnlock()
	
	peers := make([]*Peer, 0, len(pl.peers))
	for _, peer := range pl.peers {
		if peer.IsActive {
			peers = append(peers, peer)
		}
	}
	return peers
}

// Count returns the number of active peers
func (pl *PeerList) Count() int {
	pl.mu.RLock()
	defer pl.mu.RUnlock()
	
	count := 0
	for _, peer := range pl.peers {
		if peer.IsActive {
			count++
		}
	}
	return count
}

// Broadcast sends a message to all peers
func (pl *PeerList) Broadcast(data []byte) {
	pl.mu.RLock()
	defer pl.mu.RUnlock()
	
	for _, peer := range pl.peers {
		if peer.IsActive {
			peer.Send(data)
		}
	}
}