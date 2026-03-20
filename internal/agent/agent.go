package agent

import (
	"encoding/json"
	"fmt"
	"log"
	"runtime"
	"sync"
	"time"

	"github.com/anycast-net/any/internal/proxy"
	"github.com/anycast-net/any/internal/state"
	"github.com/gorilla/websocket"
)

type Options struct {
	RendezvousURL string
	Token         string
	Name          string
	Expose        string // local address to proxy to
	State         *state.State
	Version       string
}

type Agent struct {
	opts           Options
	conn           *websocket.Conn
	mu             sync.Mutex
	done           chan struct{}
	registered     chan struct{}
	agentID        string
	reconnectDelay time.Duration
	sessions       map[string]*proxy.Session
	sessionsMu     sync.Mutex
}

const (
	heartbeatInterval = 25 * time.Second
	baseReconnect     = 3 * time.Second
	maxReconnect      = 30 * time.Second
)

func New(opts Options) *Agent {
	return &Agent{
		opts:           opts,
		done:           make(chan struct{}),
		registered:     make(chan struct{}),
		reconnectDelay: baseReconnect,
		sessions:       make(map[string]*proxy.Session),
	}
}

// Run connects and blocks until the agent is stopped.
// Handles reconnection automatically.
func (a *Agent) Run() error {
	for {
		err := a.connectAndServe()
		select {
		case <-a.done:
			return nil
		default:
		}

		if err != nil {
			log.Printf("[agent] disconnected: %v", err)
		}

		log.Printf("[agent] reconnecting in %s...", a.reconnectDelay)
		select {
		case <-time.After(a.reconnectDelay):
		case <-a.done:
			return nil
		}

		// Exponential backoff
		a.reconnectDelay = a.reconnectDelay * 2
		if a.reconnectDelay > maxReconnect {
			a.reconnectDelay = maxReconnect
		}
	}
}

// Stop shuts down the agent.
func (a *Agent) Stop() {
	select {
	case <-a.done:
	default:
		close(a.done)
	}
	a.mu.Lock()
	if a.conn != nil {
		a.conn.Close()
	}
	a.mu.Unlock()
}

// AgentID returns the assigned agent ID (empty before registration).
func (a *Agent) AgentID() string {
	return a.agentID
}

// WaitRegistered blocks until the agent has registered at least once.
func (a *Agent) WaitRegistered() {
	<-a.registered
}

func (a *Agent) connectAndServe() error {
	dialer := websocket.Dialer{
		HandshakeTimeout: 10 * time.Second,
	}

	log.Printf("[agent] connecting to %s", a.opts.RendezvousURL)

	conn, _, err := dialer.Dial(a.opts.RendezvousURL, nil)
	if err != nil {
		return fmt.Errorf("dial failed: %w", err)
	}

	a.mu.Lock()
	a.conn = conn
	a.mu.Unlock()

	defer func() {
		conn.Close()
		a.mu.Lock()
		a.conn = nil
		a.mu.Unlock()
	}()

	// Send register
	reg := RegisterMsg{
		Type:      "register",
		Token:     a.opts.Token,
		MachineID: a.opts.State.MachineID,
		PublicKey: a.opts.State.PublicKey,
		Version:   a.opts.Version,
		OS:        runtime.GOOS,
		Arch:      runtime.GOARCH,
	}
	if err := a.sendJSON(conn, reg); err != nil {
		return fmt.Errorf("register send failed: %w", err)
	}

	// Start heartbeat
	heartbeatDone := make(chan struct{})
	go a.heartbeatLoop(conn, heartbeatDone)
	defer close(heartbeatDone)

	// Read loop
	for {
		_, data, err := conn.ReadMessage()
		if err != nil {
			return fmt.Errorf("read error: %w", err)
		}

		var msg ServerMsg
		if err := json.Unmarshal(data, &msg); err != nil {
			log.Printf("[agent] invalid message: %s", string(data))
			continue
		}

		if err := a.handleMessage(msg); err != nil {
			return err
		}
	}
}

func (a *Agent) handleMessage(msg ServerMsg) error {
	switch msg.Type {
	case "registered":
		a.agentID = msg.AgentID
		a.opts.State.SetAgentID(msg.AgentID)
		a.reconnectDelay = baseReconnect // reset backoff
		log.Printf("[agent] registered as %s (tenant: %s, name: %s)", msg.AgentID, msg.TenantID, msg.Name)

		// Signal first registration
		select {
		case <-a.registered:
		default:
			close(a.registered)
		}

	case "heartbeat_ack":
		// OK

	case "connect_incoming":
		log.Printf("[agent] incoming connection from %s (%s) session=%s",
			msg.FromAgentID, msg.FromAgentName, msg.SessionID[:8])
		// V1: accept all incoming connections (auto-accept handled by rendezvous)

	case "relay_assigned":
		log.Printf("[agent] relay assigned for session %s: %s:%d",
			msg.SessionID[:8], msg.RelayHost, msg.RelayPort)
		a.handleRelay(msg)

	case "agent_status":
		log.Printf("[agent] peer %s is %s", msg.AgentID, msg.Status)

	case "error":
		if msg.Fatal {
			log.Printf("[agent] fatal error: %s (%s)", msg.Message, msg.Code)
			return fmt.Errorf("fatal: %s (%s)", msg.Message, msg.Code)
		}
		log.Printf("[agent] error: %s (%s)", msg.Message, msg.Code)

	default:
		log.Printf("[agent] unhandled message type: %s", msg.Type)
	}

	return nil
}

func (a *Agent) handleRelay(msg ServerMsg) {
	sess := &proxy.Session{
		SessionID:  msg.SessionID,
		RelayHost:  msg.RelayHost,
		RelayPort:  msg.RelayPort,
		RelayToken: msg.RelayToken,
		LocalAddr:  a.opts.Expose,
	}

	a.sessionsMu.Lock()
	a.sessions[msg.SessionID] = sess
	a.sessionsMu.Unlock()

	go func() {
		if err := sess.Start(); err != nil {
			log.Printf("[agent] proxy error for session %s: %v", msg.SessionID[:8], err)
		}
		sess.Wait()

		a.sessionsMu.Lock()
		delete(a.sessions, msg.SessionID)
		a.sessionsMu.Unlock()
	}()
}

func (a *Agent) heartbeatLoop(conn *websocket.Conn, done chan struct{}) {
	ticker := time.NewTicker(heartbeatInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			if err := a.sendJSON(conn, HeartbeatMsg{Type: "heartbeat"}); err != nil {
				log.Printf("[agent] heartbeat send failed: %v", err)
				return
			}
		case <-done:
			return
		case <-a.done:
			return
		}
	}
}

func (a *Agent) sendJSON(conn *websocket.Conn, v interface{}) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	return conn.WriteJSON(v)
}
