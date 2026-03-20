package agent

// Client → Server messages

type RegisterMsg struct {
	Type      string `json:"type"`
	Token     string `json:"token"`
	MachineID string `json:"machineId"`
	PublicKey string `json:"publicKey"`
	Version   string `json:"version,omitempty"`
	OS        string `json:"os,omitempty"`
	Arch      string `json:"arch,omitempty"`
}

type HeartbeatMsg struct {
	Type string `json:"type"`
}

// Server → Client messages (parsed from JSON dynamically)

type ServerMsg struct {
	Type string `json:"type"`

	// registered
	AgentID  string `json:"agentId,omitempty"`
	TenantID string `json:"tenantId,omitempty"`
	Name     string `json:"name,omitempty"`

	// heartbeat_ack
	Timestamp int64 `json:"timestamp,omitempty"`

	// connect_incoming
	SessionID     string `json:"sessionId,omitempty"`
	FromAgentID   string `json:"fromAgentId,omitempty"`
	FromAgentName string `json:"fromAgentName,omitempty"`

	// relay_assigned
	RelayHost  string `json:"relayHost,omitempty"`
	RelayPort  int    `json:"relayPort,omitempty"`
	RelayToken string `json:"relayToken,omitempty"`

	// agent_status
	Status string `json:"status,omitempty"`

	// error
	Code    string `json:"code,omitempty"`
	Message string `json:"message,omitempty"`
	Fatal   bool   `json:"fatal,omitempty"`
}
