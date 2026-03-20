package state

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
)

type State struct {
	AgentID   string `json:"agentId,omitempty"`
	MachineID string `json:"machineId"`
	PublicKey string `json:"publicKey"`
}

func stateDir() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".any")
}

func statePath() string {
	return filepath.Join(stateDir(), "state.json")
}

// Load reads persistent state from ~/.any/state.json.
// If no state file exists, generates a new machineId and publicKey.
func Load() *State {
	s := &State{}

	data, err := os.ReadFile(statePath())
	if err == nil {
		if json.Unmarshal(data, s) == nil && s.MachineID != "" {
			return s
		}
	}

	// Generate new identity
	s.MachineID = randomHex(16)
	s.PublicKey = randomHex(32)
	_ = s.Save()
	return s
}

// Save persists state to disk.
func (s *State) Save() error {
	if err := os.MkdirAll(stateDir(), 0700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(statePath(), data, 0600)
}

// SetAgentID updates the agentId and persists to disk.
func (s *State) SetAgentID(id string) {
	s.AgentID = id
	_ = s.Save()
}

func randomHex(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
