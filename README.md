# lovense-mcp

[![Build](https://github.com/open-pleasure/lovense-mcp/actions/workflows/build.yml/badge.svg)](https://github.com/open-pleasure/lovense-mcp/actions/workflows/build.yml)

A Go MCP server for direct BLE control of Lovense toys — no Lovense Connect app required.

```
AI Agent → MCP (stdio) → lovense-mcp → BLE → Toy
```

## Features

- **Direct BLE** — connects to toys over Bluetooth, no intermediary apps or cloud services
- **MCP interface** — works with any MCP-compatible AI client (Claude Code, Claude Desktop, etc.)
- **Auto-discovery** — background scanning with automatic reconnection
- **Pattern engine** — create, save, and play custom vibration patterns
- **Multi-device** — control multiple toys simultaneously
- **Health monitoring** — detects disconnected devices automatically
- **Smart filtering** — blacklists non-Lovense BLE devices to reduce noise

## Requirements

- Windows 10/11 with Bluetooth adapter
- Go 1.25+ (for building from source)

## Installation

### Download

Grab the latest `lovense-mcp.exe` from [Releases](https://github.com/open-pleasure/lovense-mcp/releases).

### Build from source

```bash
go build -o lovense-mcp.exe ./cmd/server/
```

## Setup

Add to your MCP client's config. For example, in Claude Desktop's `claude_desktop_config.json`:

```json
{
  "mcpServers": {
    "lovense-mcp": {
      "command": "C:\\path\\to\\lovense-mcp.exe"
    }
  }
}
```

## MCP Tools

| Tool | Description |
|------|-------------|
| `scan` | Discover nearby BLE devices |
| `list_toys` | List connected toys with model, description, battery, and capabilities |
| `connect` | Connect to a device by MAC address |
| `disconnect` | Disconnect from a device |
| `control` | Send vibrate/rotate/oscillate commands with optional duration and loop |
| `stop` | Stop one or all devices |
| `play_pattern` | Play a saved or inline vibration pattern |
| `save_pattern` | Save a named pattern to the library |
| `delete_pattern` | Delete a saved pattern |
| `list_patterns` | List all saved patterns |

## How it works

1. The server starts a background BLE scan
2. Known Lovense devices auto-connect; new `LVS-`/`LOVE-` prefixed devices are tried automatically
3. Connected devices are identified via the Lovense BLE protocol (`DeviceType;` command)
4. Non-Lovense devices are blacklisted to avoid future connection attempts
5. A health monitor pings connected devices every 10 seconds to detect drops
6. All control happens over MCP stdio — the AI agent sends tool calls, the server translates to BLE commands

## Data storage

Configuration is stored in `%APPDATA%/lovense-mcp/`:

- `devices.json` — known device MACs and blacklist
- `patterns.db` — saved vibration patterns (SQLite)

## Supported devices

All Lovense toys with BLE support, including: Hush, Lush, Nora, Max, Edge, Domi, Osci, Ferri, Calor, Diamo, Dolce, Gemini, Gravity, Gush, Hyphy, Flexer, Solace, Ridge, Vulse, Tenera, XMachine, and more.

## License

MIT
