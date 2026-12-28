package bluetooth

import (
	"errors"
	"sort"
	"strings"
	"sync"
	"time"

	bt "tinygo.org/x/bluetooth"
)

// DiscoveredPeer is a BLE device seen during scanning.
type DiscoveredPeer struct {
	address bt.Address
	Address string
	Name    string
	RSSI    int16
}

// Scanner discovers nearby devices advertising the chat service.
type Scanner struct {
	adapter interface {
		Scan(func(*bt.Adapter, bt.ScanResult)) error
		StopScan() error
	}
	lifecycle sync.Mutex
	scanErr   error

	mu    sync.RWMutex
	peers map[string]DiscoveredPeer

	done chan struct{}
}

// NewScanner creates a scanner bound to the default adapter.
func NewScanner(adapter *bt.Adapter) *Scanner {
	return &Scanner{
		adapter: adapter,
		peers:   make(map[string]DiscoveredPeer),
	}
}

// Start runs scanning in a background goroutine until Stop is called.
func (s *Scanner) Start() error {
	s.lifecycle.Lock()
	defer s.lifecycle.Unlock()
	if s.done != nil {
		return errors.New("scan already active")
	}
	s.done = make(chan struct{})
	s.mu.Lock()
	s.peers = make(map[string]DiscoveredPeer)
	s.mu.Unlock()

	go s.run()
	return nil
}

func (s *Scanner) run() {
	defer close(s.done)

	s.scanErr = s.adapter.Scan(func(_ *bt.Adapter, result bt.ScanResult) {
		if !result.HasServiceUUID(ChatServiceUUID) {
			return
		}
		addr := result.Address.String()
		name := strings.TrimSpace(result.LocalName())
		if name == "" {
			name = addr
		}
		peer := DiscoveredPeer{
			Address: addr,
			address: result.Address,
			Name:    name,
			RSSI:    result.RSSI,
		}
		s.mu.Lock()
		s.peers[addr] = peer
		s.mu.Unlock()
	})
}

// Stop interrupts the blocking Scan call before waiting for its goroutine.
// A stop may arrive while the platform adapter is still starting up.
func (s *Scanner) Stop() error {
	s.lifecycle.Lock()
	defer s.lifecycle.Unlock()
	if s.done == nil {
		return nil
	}
	timeout := time.NewTimer(2 * time.Second)
	defer timeout.Stop()
	var stopped bool
	for {
		select {
		case <-s.done:
			s.done = nil
			return s.scanErr
		case <-timeout.C:
			return errors.New("Bluetooth adapter did not stop scanning")
		case <-time.After(20 * time.Millisecond):
			if !stopped {
				stopped = s.adapter.StopScan() == nil
			}
		}
	}
}

// List returns a snapshot of discovered peers.
func (s *Scanner) List() []DiscoveredPeer {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]DiscoveredPeer, 0, len(s.peers))
	for _, p := range s.peers {
		out = append(out, p)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].RSSI > out[j].RSSI })
	return out
}

// Find resolves a peer by address or case-insensitive name.
func (s *Scanner) Find(peer string) (DiscoveredPeer, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if p, ok := s.peers[peer]; ok {
		return p, true
	}
	lower := strings.ToLower(peer)
	for _, p := range s.peers {
		if strings.EqualFold(p.Address, peer) || strings.ToLower(p.Name) == lower {
			return p, true
		}
	}
	return DiscoveredPeer{}, false
}
