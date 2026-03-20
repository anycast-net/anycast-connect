package proxy

import (
	"fmt"
	"io"
	"log"
	"net"
	"sync"
	"sync/atomic"
	"time"
)

// Session represents a proxied relay ↔ local connection.
type Session struct {
	SessionID string
	RelayHost string
	RelayPort int
	RelayToken string
	LocalAddr  string

	BytesIn  atomic.Int64
	BytesOut atomic.Int64
	done     chan struct{}
}

// Start connects to the relay and proxies to the local service.
func (s *Session) Start() error {
	s.done = make(chan struct{})

	// Connect to relay
	relayAddr := net.JoinHostPort(s.RelayHost, fmt.Sprintf("%d", s.RelayPort))
	relayConn, err := net.DialTimeout("tcp", relayAddr, 10*time.Second)
	if err != nil {
		return fmt.Errorf("failed to connect to relay %s: %w", relayAddr, err)
	}

	// Send auth token (relay expects token + newline as first message)
	_, err = relayConn.Write([]byte(s.RelayToken + "\n"))
	if err != nil {
		relayConn.Close()
		return fmt.Errorf("failed to send relay auth: %w", err)
	}

	// Connect to local service
	localConn, err := net.DialTimeout("tcp", s.LocalAddr, 5*time.Second)
	if err != nil {
		relayConn.Close()
		return fmt.Errorf("failed to connect to local service %s: %w", s.LocalAddr, err)
	}

	log.Printf("[proxy] session %s: relay %s ↔ local %s", s.SessionID[:8], relayAddr, s.LocalAddr)

	// Bidirectional proxy
	var wg sync.WaitGroup
	wg.Add(2)

	// relay → local
	go func() {
		defer wg.Done()
		n, _ := io.Copy(localConn, relayConn)
		s.BytesIn.Add(n)
		localConn.(*net.TCPConn).CloseWrite()
	}()

	// local → relay
	go func() {
		defer wg.Done()
		n, _ := io.Copy(relayConn, localConn)
		s.BytesOut.Add(n)
		relayConn.(*net.TCPConn).CloseWrite()
	}()

	go func() {
		wg.Wait()
		relayConn.Close()
		localConn.Close()
		close(s.done)
		log.Printf("[proxy] session %s: closed (in=%d out=%d)",
			s.SessionID[:8], s.BytesIn.Load(), s.BytesOut.Load())
	}()

	return nil
}

// Wait blocks until the session ends.
func (s *Session) Wait() {
	if s.done != nil {
		<-s.done
	}
}
