package device

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	"lovense-mcp/ble"
)

type DeviceState int

const (
	Disconnected DeviceState = iota
	Connecting
	Connected
)

func (s DeviceState) String() string {
	switch s {
	case Disconnected:
		return "disconnected"
	case Connecting:
		return "connecting"
	case Connected:
		return "connected"
	default:
		return "unknown"
	}
}

// Device represents a Lovense toy.
type Device struct {
	ID           string       // MAC address
	Name         string       // BLE advertised name
	Model        string       // e.g. "Hush", "Nora"
	Description  string       // LLM-friendly description of the toy
	Identifier   string       // e.g. "Z", "A" from DeviceType response
	Firmware     string       // from DeviceType response
	Battery      int          // 0-100, -1 if unknown
	State        DeviceState
	Capabilities []Capability
	Conn         *ble.Connection // nil if disconnected

	cmdMu     sync.Mutex
	cmdCancel context.CancelFunc // cancels active timed command
}

// Ping checks if the BLE connection is still alive by sending a no-op command.
func (d *Device) Ping() error {
	if d.Conn == nil {
		return fmt.Errorf("not connected")
	}
	return d.Conn.Send("Ping;")
}

// NewDevice creates a new device in disconnected state.
func NewDevice(mac, name string) *Device {
	return &Device{
		ID:      mac,
		Name:    name,
		Battery: -1,
		State:   Disconnected,
	}
}

// Identify sends DeviceType; and parses the response to set model info.
// Response format: "IDENTIFIER:FIRMWARE:MAC;" e.g. "Z:331:4C97A16866B3;"
func (d *Device) Identify() error {
	if d.Conn == nil {
		return fmt.Errorf("not connected")
	}

	resp, err := d.Conn.SendAndWait("DeviceType;", 3*time.Second)
	if err != nil {
		return fmt.Errorf("identify: %w", err)
	}

	resp = strings.TrimSuffix(resp, ";")
	parts := strings.Split(resp, ":")
	if len(parts) < 2 {
		return fmt.Errorf("unexpected DeviceType response: %q", resp)
	}

	d.Identifier = strings.ToUpper(parts[0])
	d.Firmware = parts[1]
	d.Model = ModelNameForIdentifier(d.Identifier)
	d.Description = DescriptionForModel(d.Model)
	d.Capabilities = CapabilitiesForIdentifier(d.Identifier)

	return nil
}

// Control sends a control command for a specific action and intensity.
func (d *Device) Control(action string, intensity int, motor int) error {
	if d.Conn == nil {
		return fmt.Errorf("not connected")
	}

	cap := d.findCapability(action, motor)
	if cap == nil {
		return fmt.Errorf("device %s does not support action %q motor %d", d.Model, action, motor)
	}

	if intensity < cap.Min || intensity > cap.Max {
		return fmt.Errorf("intensity %d out of range [%d, %d]", intensity, cap.Min, cap.Max)
	}

	cmd := buildCommand(action, intensity, motor)
	return d.Conn.Send(cmd)
}

// Stop sends stop commands for all active features.
func (d *Device) Stop() error {
	if d.Conn == nil {
		return fmt.Errorf("not connected")
	}

	// Send stop for each unique action type the device supports.
	sent := make(map[string]bool)
	for _, cap := range d.Capabilities {
		key := cap.Action
		if sent[key] {
			continue
		}
		sent[key] = true
		cmd := buildCommand(cap.Action, 0, cap.Motor)
		if err := d.Conn.Send(cmd); err != nil {
			return err
		}
	}
	return nil
}

// GetBattery sends Battery; and parses the response.
func (d *Device) GetBattery() (int, error) {
	if d.Conn == nil {
		return -1, fmt.Errorf("not connected")
	}

	resp, err := d.Conn.SendAndWait("Battery;", 3*time.Second)
	if err != nil {
		return -1, err
	}

	// Response is typically a number like "95;" or just "95"
	resp = strings.TrimSuffix(resp, ";")
	level, err := strconv.Atoi(resp)
	if err != nil {
		return -1, fmt.Errorf("unexpected battery response: %q", resp)
	}

	d.Battery = level
	return level, nil
}

// Disconnect closes the BLE connection.
func (d *Device) Disconnect() error {
	if d.Conn != nil {
		err := d.Conn.Close()
		d.Conn = nil
		d.State = Disconnected
		return err
	}
	return nil
}

func (d *Device) findCapability(action string, motor int) *Capability {
	for _, c := range d.Capabilities {
		if c.Action == action && c.Motor == motor {
			return &c
		}
	}
	return nil
}

// CancelCommand cancels any active timed command on this device and sends a stop.
func (d *Device) CancelCommand() {
	d.cmdMu.Lock()
	defer d.cmdMu.Unlock()
	if d.cmdCancel != nil {
		d.cmdCancel()
		d.cmdCancel = nil
	}
}

// StartCommand cancels any previous command and returns a new context for the new one.
// The caller must run the command in a goroutine using the returned context.
func (d *Device) StartCommand(parent context.Context) context.Context {
	d.cmdMu.Lock()
	defer d.cmdMu.Unlock()
	if d.cmdCancel != nil {
		d.cmdCancel()
	}
	ctx, cancel := context.WithCancel(parent)
	d.cmdCancel = cancel
	return ctx
}

// buildCommand constructs the BLE command string for an action.
func buildCommand(action string, intensity int, motor int) string {
	switch action {
	case "vibrate":
		if motor > 0 {
			return fmt.Sprintf("Vibrate%d:%d;", motor+1, intensity)
		}
		return fmt.Sprintf("Vibrate:%d;", intensity)
	case "rotate":
		return fmt.Sprintf("Rotate:%d;", intensity)
	case "oscillate":
		return fmt.Sprintf("Thrusting:%d;", intensity)
	case "pump":
		if intensity > 0 {
			return fmt.Sprintf("Air:In:%d;", intensity)
		}
		return "Air:Out:0;"
	case "finger":
		return fmt.Sprintf("Fingering:%d;", intensity)
	case "suction":
		return fmt.Sprintf("Suction:%d;", intensity)
	case "depth":
		return fmt.Sprintf("Depth:%d;", intensity)
	case "position":
		return fmt.Sprintf("Thrusting:%d;", intensity)
	default:
		return fmt.Sprintf("Vibrate:%d;", intensity)
	}
}
