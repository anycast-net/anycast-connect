<p align="center">
  <a href="https://anycast.com"><img src="https://img.shields.io/badge/anycast.com-platform-6366f1" alt="Anycast Platform"></a>
  <a href="https://github.com/anycast-net/any/releases"><img src="https://img.shields.io/github/v/release/anycast-net/any" alt="Release"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-blue" alt="MIT License"></a>
</p>

# any — Anycast Connect

> Expose any local service to the Anycast mesh. No VPN, no port forwarding,
> no firewall changes. Connect from anywhere in seconds.

**[Sign up free](https://agents.anycast.com) · [Documentation](https://docs.anycast.com) · [Releases](https://github.com/anycast-net/any/releases)**

## Install

```bash
# macOS (Homebrew)
brew install anycast-net/tap/any

# Linux / macOS (one-liner)
curl -fsSL https://anycast.com/install | sh

# From source
go install github.com/anycast-net/any/cmd/any@latest
```

## Quick Start (60 seconds)

```bash
# 1. Get a token from https://agents.anycast.com/agents/tokens
# 2. Expose your local Postgres
any up --token agt_xxx --expose localhost:5432 --name "my-postgres"

# That's it. Your Postgres is now reachable from any Anycast agent worldwide.
```

## Usage

```bash
# Expose a local service
any up --token agt_xxx --expose localhost:5432 --name "my-postgres"

# Expose a web server
any up --token agt_xxx --expose localhost:8080

# Check status
any status

# Stop (Ctrl+C the running process)
any down

# Print version
any version
```

## CLI Flags

| Flag | Env Var | Description |
|------|---------|-------------|
| `--token` | `ANY_TOKEN` | Agent registration token (required) |
| `--expose` | `ANY_EXPOSE` | Local address to expose (required) |
| `--name` | `ANY_NAME` | Agent display name |
| `--rendezvous` | `ANY_RENDEZVOUS_URL` | Override rendezvous URL (skip discovery) |
| `--discover-url` | `ANY_DISCOVER_URL` | Override discovery endpoint |

## Config File

Create `~/.any/config.yaml`:

```yaml
token: agt_your_token_here
expose: localhost:5432
name: my-postgres
# discover_url: https://agents.anycast.com/api/agents/discover
```

Priority: CLI flags > environment variables > config file.

## Connect from SDKs

Once a service is exposed with `any up`, connect to it from any Anycast agent:

### TypeScript

```typescript
import { AnycastAgent } from '@anycast/agent';

const agent = new AnycastAgent({
  rendezvousUrl: 'wss://agents.anycast.com/rendezvous',
  token: 'agt_xxx',
});

await agent.connect();
const sessionId = agent.requestConnection('target-agent-id');
```

### Python

```python
from anycast_agent import AnycastAgent

agent = AnycastAgent(
    rendezvous_url="wss://agents.anycast.com/rendezvous",
    token="agt_xxx",
)

await agent.connect()
session_id = agent.request_connection("target-agent-id")
```

## How It Works

1. **Discovery** — `any` calls the Anycast discovery endpoint to find the nearest rendezvous server
2. **Registration** — connects via WebSocket, authenticates with your token
3. **Listening** — waits for incoming connection requests from other agents
4. **Relay proxy** — when a connection arrives, opens a TCP tunnel through the Anycast relay network to your local service
5. **Bidirectional** — data flows transparently: remote agent ↔ relay ↔ `any` binary ↔ local service

All traffic is routed through the nearest Anycast PoP automatically via BGP anycast routing.

## Persistent State

Agent identity is stored in `~/.any/state.json`. The same `machineId` + `token` combination always resolves to the same agent ID, so reconnections preserve your agent's identity.

## Building from Source

```bash
git clone https://github.com/anycast-net/any.git
cd any
make build          # current platform
make build-all      # all platforms
make release        # build + dist/
```

## License

MIT
