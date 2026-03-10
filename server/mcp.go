package server

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"time"

	"lovense-mcp/ble"
	"lovense-mcp/device"
	"lovense-mcp/patterns"
	"lovense-mcp/store"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"tinygo.org/x/bluetooth"
)

// App holds the shared state for the MCP server.
type App struct {
	Registry *device.Registry
	Scanner  *ble.Scanner
	Store    *store.Store
	Patterns *patterns.PatternStore
}

// StartHealthMonitor runs a background loop that pings connected devices
// and marks them as disconnected if the ping fails.
func (a *App) StartHealthMonitor(ctx context.Context, interval time.Duration) {
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				for _, d := range a.Registry.Connected() {
					if err := d.Ping(); err != nil {
						log.Printf("Health check failed for %s (%s) — marking disconnected", d.Name, d.ID)
						d.Conn = nil
						d.State = device.Disconnected
					}
				}
			}
		}
	}()
}

// NewMCPServer creates and configures the MCP server with all tool definitions.
func NewMCPServer(app *App) *server.MCPServer {
	s := server.NewMCPServer(
		"lovense-mcp",
		"0.1.0",
		server.WithToolCapabilities(true),
	)

	// Device management
	s.AddTool(scanTool(), app.handleScan)
	s.AddTool(listToysTool(), app.handleListToys)
	s.AddTool(connectTool(), app.handleConnect)
	s.AddTool(disconnectTool(), app.handleDisconnect)

	// Control
	s.AddTool(controlTool(), app.handleControl)
	s.AddTool(stopTool(), app.handleStop)

	// Patterns
	s.AddTool(playPatternTool(), app.handlePlayPattern)
	s.AddTool(savePatternTool(), app.handleSavePattern)
	s.AddTool(deletePatternTool(), app.handleDeletePattern)
	s.AddTool(listPatternsTool(), app.handleListPatterns)

	return s
}

// --- Tool Definitions ---

func scanTool() mcp.Tool {
	return mcp.NewTool("scan",
		mcp.WithDescription("Scan for Lovense BLE devices. Returns a list of discovered devices with their name, MAC address, model (if identified), and connection status."),
	)
}

func listToysTool() mcp.Tool {
	return mcp.NewTool("list_toys",
		mcp.WithDescription("List connected Lovense toys with their model, battery level, and supported actions/capabilities."),
	)
}

func connectTool() mcp.Tool {
	return mcp.NewTool("connect",
		mcp.WithDescription("Connect to a discovered Lovense device by its MAC address."),
		mcp.WithString("device_id",
			mcp.Required(),
			mcp.Description("MAC address of the device to connect to"),
		),
	)
}

func disconnectTool() mcp.Tool {
	return mcp.NewTool("disconnect",
		mcp.WithDescription("Disconnect from a connected Lovense device."),
		mcp.WithString("device_id",
			mcp.Required(),
			mcp.Description("MAC address of the device to disconnect"),
		),
	)
}

func controlTool() mcp.Tool {
	return mcp.NewTool("control",
		mcp.WithDescription("Send a control command to a connected Lovense toy. Returns immediately. If duration is set, the command runs in the background and auto-stops. Any new command on the same device cancels the previous one."),
		mcp.WithString("device_id",
			mcp.Required(),
			mcp.Description("MAC address of the target device"),
		),
		mcp.WithString("action",
			mcp.Required(),
			mcp.Description("Action to perform: vibrate, rotate, oscillate, pump, finger, suction, depth, position"),
		),
		mcp.WithNumber("intensity",
			mcp.Required(),
			mcp.Description("Intensity level (typically 0-20, varies by action)"),
		),
		mcp.WithNumber("motor",
			mcp.Description("Motor index for multi-motor devices (0-2, default 0)"),
		),
		mcp.WithNumber("duration",
			mcp.Description("Seconds to run (0 or omitted = indefinite until stop is called)"),
		),
		mcp.WithNumber("loop_on",
			mcp.Description("Seconds ON per cycle (requires loop_off)"),
		),
		mcp.WithNumber("loop_off",
			mcp.Description("Seconds OFF per cycle (requires loop_on)"),
		),
	)
}

func stopTool() mcp.Tool {
	return mcp.NewTool("stop",
		mcp.WithDescription("Stop a device or all devices. Cancels any active timed command or pattern. If device_id is omitted, stops all connected devices."),
		mcp.WithString("device_id",
			mcp.Description("MAC address of device to stop (omit to stop all)"),
		),
	)
}

func playPatternTool() mcp.Tool {
	return mcp.NewTool("play_pattern",
		mcp.WithDescription("Play a pattern on a device. Provide either a saved pattern name or inline strengths. The pattern runs in the background. Any new command on the same device cancels the previous one."),
		mcp.WithString("device_id",
			mcp.Required(),
			mcp.Description("MAC address of the target device"),
		),
		mcp.WithString("action",
			mcp.Required(),
			mcp.Description("Action: vibrate, rotate, oscillate, etc."),
		),
		mcp.WithString("name",
			mcp.Description("Name of a saved pattern from the library (use list_patterns to see available)"),
		),
		mcp.WithString("strengths",
			mcp.Description("Comma-separated intensity values, e.g. '5,10,15,20,15,10,5' (used if name is not provided)"),
		),
		mcp.WithNumber("interval",
			mcp.Description("Milliseconds between each step (default from pattern or 300, minimum depends on action)"),
		),
		mcp.WithNumber("duration",
			mcp.Description("Total seconds to play (0 = play sequence once unless loop is true)"),
		),
		mcp.WithBoolean("loop",
			mcp.Description("Loop the pattern indefinitely (default false)"),
		),
		mcp.WithNumber("motor",
			mcp.Description("Motor index (default 0)"),
		),
	)
}

func savePatternTool() mcp.Tool {
	return mcp.NewTool("save_pattern",
		mcp.WithDescription("Create or update a named pattern in the pattern library."),
		mcp.WithString("name",
			mcp.Required(),
			mcp.Description("Pattern name (unique key)"),
		),
		mcp.WithString("strengths",
			mcp.Required(),
			mcp.Description("Comma-separated intensity values, e.g. '0,5,10,15,20,15,10,5'"),
		),
		mcp.WithNumber("interval",
			mcp.Description("Default interval in ms between steps (default 300)"),
		),
		mcp.WithString("description",
			mcp.Description("Human-readable description of the pattern"),
		),
	)
}

func deletePatternTool() mcp.Tool {
	return mcp.NewTool("delete_pattern",
		mcp.WithDescription("Delete a saved pattern from the pattern library."),
		mcp.WithString("name",
			mcp.Required(),
			mcp.Description("Pattern name to delete"),
		),
	)
}

func listPatternsTool() mcp.Tool {
	return mcp.NewTool("list_patterns",
		mcp.WithDescription("List all saved patterns in the pattern library with their strengths, interval, and description."),
	)
}

// --- Handlers ---

func (a *App) handleScan(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	devices := a.Registry.List()
	type devInfo struct {
		MAC       string `json:"mac"`
		Name      string `json:"name"`
		Model     string `json:"model,omitempty"`
		Connected bool   `json:"connected"`
	}

	var infos []devInfo
	for _, d := range devices {
		infos = append(infos, devInfo{
			MAC:       d.ID,
			Name:      d.Name,
			Model:     d.Model,
			Connected: d.State == device.Connected,
		})
	}

	data, _ := json.MarshalIndent(infos, "", "  ")
	return mcp.NewToolResultText(string(data)), nil
}

func (a *App) handleListToys(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	devices := a.Registry.Connected()

	type capInfo struct {
		Action string `json:"action"`
		Motor  int    `json:"motor"`
		Min    int    `json:"min"`
		Max    int    `json:"max"`
	}
	type toyInfo struct {
		MAC          string    `json:"mac"`
		Name         string    `json:"name"`
		Model        string    `json:"model"`
		Description  string    `json:"description,omitempty"`
		Battery      int       `json:"battery"`
		Capabilities []capInfo `json:"capabilities"`
	}

	var toys []toyInfo
	for _, d := range devices {
		var caps []capInfo
		for _, c := range d.Capabilities {
			caps = append(caps, capInfo{
				Action: c.Action,
				Motor:  c.Motor,
				Min:    c.Min,
				Max:    c.Max,
			})
		}
		toys = append(toys, toyInfo{
			MAC:          d.ID,
			Name:         d.Name,
			Model:        d.Model,
			Description:  d.Description,
			Battery:      d.Battery,
			Capabilities: caps,
		})
	}

	data, _ := json.MarshalIndent(toys, "", "  ")
	return mcp.NewToolResultText(string(data)), nil
}

func (a *App) handleConnect(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	deviceID, err := req.RequireString("device_id")
	if err != nil {
		return mcp.NewToolResultError("device_id is required"), nil
	}

	d := a.Registry.Get(deviceID)
	if d == nil {
		return mcp.NewToolResultError(fmt.Sprintf("device %s not found — run scan first", deviceID)), nil
	}

	if d.State == device.Connected {
		return mcp.NewToolResultText(fmt.Sprintf("already connected to %s (%s)", d.Name, d.Model)), nil
	}

	if err := a.connectDevice(d); err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("connect failed: %v", err)), nil
	}

	return mcp.NewToolResultText(fmt.Sprintf("connected to %s — model: %s, firmware: %s", d.Name, d.Model, d.Firmware)), nil
}

func (a *App) handleDisconnect(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	deviceID, err := req.RequireString("device_id")
	if err != nil {
		return mcp.NewToolResultError("device_id is required"), nil
	}

	d := a.Registry.Get(deviceID)
	if d == nil {
		return mcp.NewToolResultError(fmt.Sprintf("device %s not found", deviceID)), nil
	}

	if d.State != device.Connected {
		return mcp.NewToolResultText("device is not connected"), nil
	}

	d.CancelCommand()
	if err := d.Disconnect(); err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("disconnect failed: %v", err)), nil
	}

	return mcp.NewToolResultText(fmt.Sprintf("disconnected from %s", d.Name)), nil
}

func (a *App) handleControl(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	deviceID, err := req.RequireString("device_id")
	if err != nil {
		return mcp.NewToolResultError("device_id and action are required"), nil
	}
	action, err := req.RequireString("action")
	if err != nil {
		return mcp.NewToolResultError("device_id and action are required"), nil
	}
	intensity := req.GetInt("intensity", 0)
	motor := req.GetInt("motor", 0)
	duration := req.GetFloat("duration", 0)
	loopOn := req.GetFloat("loop_on", 0)
	loopOff := req.GetFloat("loop_off", 0)

	d := a.Registry.Get(deviceID)
	if d == nil {
		return mcp.NewToolResultError(fmt.Sprintf("device %s not found", deviceID)), nil
	}
	if d.State != device.Connected {
		return mcp.NewToolResultError(fmt.Sprintf("device %s is not connected", deviceID)), nil
	}

	action = strings.ToLower(action)

	// Validate capability.
	if err := d.Control(action, intensity, motor); err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	hasDuration := duration > 0
	hasLoop := loopOn > 0 && loopOff > 0

	if hasDuration || hasLoop {
		// Cancel previous command, start timed one in background.
		cmdCtx := d.StartCommand(context.Background())
		go d.RunTimed(cmdCtx, action, intensity, motor, duration, loopOn, loopOff)

		msg := fmt.Sprintf("OK — %s %s intensity=%d motor=%d", d.Model, action, intensity, motor)
		if hasDuration {
			msg += fmt.Sprintf(" duration=%.1fs", duration)
		}
		if hasLoop {
			msg += fmt.Sprintf(" loop=%.1fs on/%.1fs off", loopOn, loopOff)
		}
		return mcp.NewToolResultText(msg), nil
	}

	return mcp.NewToolResultText(fmt.Sprintf("OK — %s %s intensity=%d motor=%d (indefinite)", d.Model, action, intensity, motor)), nil
}

func (a *App) handleStop(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	deviceID := req.GetString("device_id", "")

	if deviceID != "" {
		d := a.Registry.Get(deviceID)
		if d == nil {
			return mcp.NewToolResultError(fmt.Sprintf("device %s not found", deviceID)), nil
		}
		if d.State != device.Connected {
			return mcp.NewToolResultError("device is not connected"), nil
		}
		d.CancelCommand()
		if err := d.Stop(); err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		return mcp.NewToolResultText(fmt.Sprintf("stopped %s", d.Name)), nil
	}

	connected := a.Registry.Connected()
	if len(connected) == 0 {
		return mcp.NewToolResultText("no connected devices"), nil
	}

	var stopped []string
	for _, d := range connected {
		d.CancelCommand()
		if err := d.Stop(); err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("failed to stop %s: %v", d.Name, err)), nil
		}
		stopped = append(stopped, d.Name)
	}

	return mcp.NewToolResultText(fmt.Sprintf("stopped: %s", strings.Join(stopped, ", "))), nil
}

func (a *App) handlePlayPattern(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	deviceID, err := req.RequireString("device_id")
	if err != nil {
		return mcp.NewToolResultError("device_id is required"), nil
	}
	action, err := req.RequireString("action")
	if err != nil {
		return mcp.NewToolResultError("action is required"), nil
	}
	action = strings.ToLower(action)

	patternName := req.GetString("name", "")
	strengthsStr := req.GetString("strengths", "")
	intervalMS := req.GetInt("interval", 0)
	duration := req.GetFloat("duration", 0)
	loop := req.GetBool("loop", false)
	motor := req.GetInt("motor", 0)

	d := a.Registry.Get(deviceID)
	if d == nil {
		return mcp.NewToolResultError(fmt.Sprintf("device %s not found", deviceID)), nil
	}
	if d.State != device.Connected {
		return mcp.NewToolResultError(fmt.Sprintf("device %s is not connected", deviceID)), nil
	}

	// Resolve pattern: from library or inline.
	var strengths []int
	if patternName != "" {
		p, err := a.Patterns.Get(patternName)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("pattern not found: %v", err)), nil
		}
		strengths, err = device.ParseStrengths(p.Strengths)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("invalid pattern data: %v", err)), nil
		}
		if intervalMS == 0 {
			intervalMS = p.IntervalMS
		}
	} else if strengthsStr != "" {
		strengths, err = device.ParseStrengths(strengthsStr)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("invalid strengths: %v", err)), nil
		}
	} else {
		return mcp.NewToolResultError("provide either 'name' (saved pattern) or 'strengths' (inline values)"), nil
	}

	if len(strengths) == 0 {
		return mcp.NewToolResultError("pattern has no strength values"), nil
	}

	if intervalMS == 0 {
		intervalMS = 300
	}

	// Clamp interval to minimum for this action.
	clamped, wasClamped := device.ClampInterval(action, intervalMS)
	intervalMS = clamped

	// Start pattern in background.
	cmdCtx := d.StartCommand(context.Background())
	go d.RunPattern(cmdCtx, action, strengths, intervalMS, motor, duration, loop)

	msg := fmt.Sprintf("OK — %s playing pattern on %s, %d steps @ %dms interval", d.Model, action, len(strengths), intervalMS)
	if patternName != "" {
		msg += fmt.Sprintf(" (pattern: %s)", patternName)
	}
	if duration > 0 {
		msg += fmt.Sprintf(", duration=%.1fs", duration)
	} else if loop {
		msg += ", looping"
	} else {
		msg += ", playing once"
	}
	if wasClamped {
		msg += fmt.Sprintf(" (interval clamped to %dms minimum for %s)", intervalMS, action)
	}
	return mcp.NewToolResultText(msg), nil
}

func (a *App) handleSavePattern(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	name, err := req.RequireString("name")
	if err != nil {
		return mcp.NewToolResultError("name is required"), nil
	}
	strengthsStr, err := req.RequireString("strengths")
	if err != nil {
		return mcp.NewToolResultError("strengths is required"), nil
	}
	intervalMS := req.GetInt("interval", 300)
	description := req.GetString("description", "")

	// Validate strengths are parseable.
	vals, err := device.ParseStrengths(strengthsStr)
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("invalid strengths: %v", err)), nil
	}
	if len(vals) == 0 {
		return mcp.NewToolResultError("strengths cannot be empty"), nil
	}

	p := patterns.Pattern{
		Name:        name,
		Strengths:   strengthsStr,
		IntervalMS:  intervalMS,
		Description: description,
	}
	if err := a.Patterns.Save(p); err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("save failed: %v", err)), nil
	}

	return mcp.NewToolResultText(fmt.Sprintf("saved pattern %q (%d steps, %dms interval)", name, len(vals), intervalMS)), nil
}

func (a *App) handleDeletePattern(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	name, err := req.RequireString("name")
	if err != nil {
		return mcp.NewToolResultError("name is required"), nil
	}

	if err := a.Patterns.Delete(name); err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	return mcp.NewToolResultText(fmt.Sprintf("deleted pattern %q", name)), nil
}

func (a *App) handleListPatterns(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	pats, err := a.Patterns.List()
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("list failed: %v", err)), nil
	}

	data, _ := json.MarshalIndent(pats, "", "  ")
	return mcp.NewToolResultText(string(data)), nil
}

// connectDevice performs BLE connection, Lovense verification, and identification.
func (a *App) connectDevice(d *device.Device) error {
	d.State = device.Connecting

	addr, err := parseMACAddress(d.ID)
	if err != nil {
		d.State = device.Disconnected
		return err
	}

	conn, err := ble.Connect(a.Scanner.Adapter(), addr)
	if err != nil {
		d.State = device.Disconnected
		return err
	}

	// Verify it's actually a Lovense device before proceeding.
	if !conn.HasLovenseService() {
		conn.Close()
		d.State = device.Disconnected
		a.Registry.Remove(d.ID)
		a.Store.AddToBlacklist(d.ID)
		a.Store.Save()
		return fmt.Errorf("%s is not a Lovense device — blacklisted", d.Name)
	}

	d.Conn = conn
	d.State = device.Connected

	if err := d.Identify(); err != nil {
		d.Model = "Unknown"
	}

	d.GetBattery()

	a.Store.Add(d.ID, d.Model, d.Name)
	a.Store.Save()

	return nil
}

func parseMACAddress(mac string) (bluetooth.Address, error) {
	mac = strings.ReplaceAll(mac, ":", "")
	mac = strings.ReplaceAll(mac, "-", "")
	if len(mac) != 12 {
		return bluetooth.Address{}, fmt.Errorf("invalid MAC address: %s", mac)
	}

	var addr bluetooth.MACAddress
	for i := 0; i < 6; i++ {
		var b byte
		_, err := fmt.Sscanf(mac[i*2:i*2+2], "%02x", &b)
		if err != nil {
			return bluetooth.Address{}, fmt.Errorf("invalid MAC byte: %s", mac[i*2:i*2+2])
		}
		addr.MAC[5-i] = b
	}

	return bluetooth.Address{MACAddress: addr}, nil
}
