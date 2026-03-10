package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"lovense-mcp/ble"
	"lovense-mcp/device"
	"lovense-mcp/patterns"
	mcpserver "lovense-mcp/server"
	"lovense-mcp/store"

	goserver "github.com/mark3labs/mcp-go/server"
	"tinygo.org/x/bluetooth"
)

func main() {
	log.SetFlags(log.Ltime)
	log.SetOutput(os.Stderr)

	// 1. Load persistent store.
	storePath := store.DefaultPath()
	log.Printf("Loading device store from %s", storePath)
	deviceStore, err := store.Load(storePath)
	if err != nil {
		log.Printf("Warning: could not load store: %v (starting fresh)", err)
		deviceStore, _ = store.Load(storePath)
	}
	log.Printf("Known devices: %d", len(deviceStore.Devices))

	// 2. Open pattern library.
	patternPath := patterns.DefaultPath()
	log.Printf("Opening pattern library at %s", patternPath)
	patternStore, err := patterns.Open(patternPath)
	if err != nil {
		log.Fatalf("Failed to open pattern library: %v", err)
	}
	defer patternStore.Close()

	// 3. Init Bluetooth adapter.
	adapter := bluetooth.DefaultAdapter
	log.Println("Enabling Bluetooth adapter...")
	if err := adapter.Enable(); err != nil {
		log.Fatalf("Failed to enable Bluetooth adapter: %v", err)
	}
	log.Println("Bluetooth adapter enabled")

	// 3. Create registry and scanner.
	registry := device.NewRegistry()
	scanner := ble.NewScanner(adapter)

	app := &mcpserver.App{
		Registry: registry,
		Scanner:  scanner,
		Store:    deviceStore,
		Patterns: patternStore,
	}

	// 4. Start background BLE scan.
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	knownMACs := deviceStore.KnownMACs()
	log.Printf("Starting background scan (known MACs: %v)", knownMACs)

	scanner.Start(ctx, func(addr bluetooth.Address, name string) {
		mac := addr.String()

		// Skip blacklisted (confirmed non-Lovense) devices.
		if deviceStore.IsBlacklisted(mac) {
			return
		}

		// Check if device is already in registry.
		existing := registry.Get(mac)
		if existing != nil {
			// Already connected or connecting — skip.
			if existing.State == device.Connected || existing.State == device.Connecting {
				return
			}
			// Disconnected known device rediscovered — try to reconnect.
			if deviceStore.IsKnown(mac) {
				log.Printf("Rediscovered known device %s [%s] — reconnecting", name, mac)
				go autoConnect(app, existing)
			}
			return
		}

		log.Printf("Discovered: %s [%s]", name, mac)

		// Add to registry as discovered (disconnected).
		d := device.NewDevice(mac, name)
		registry.Add(d)

		// Determine priority and auto-connect.
		isKnown := deviceStore.IsKnown(mac)
		isLovenseName := strings.HasPrefix(name, "LVS-") || strings.HasPrefix(name, "LOVE-")

		if isKnown {
			log.Printf("Known device %s — auto-connecting", mac)
			go autoConnect(app, d)
		} else if isLovenseName {
			log.Printf("Lovense-named device %s — auto-connecting", name)
			go autoConnect(app, d)
		}
	})

	// 5. Start health monitor for connected devices.
	app.StartHealthMonitor(ctx, 10*time.Second)

	// 6. Start MCP server on stdio.
	log.Println("Starting MCP server on stdio...")
	mcpSrv := mcpserver.NewMCPServer(app)
	stdio := goserver.NewStdioServer(mcpSrv)

	if err := stdio.Listen(ctx, os.Stdin, os.Stdout); err != nil {
		log.Fatalf("MCP server error: %v", err)
	}
}

func autoConnect(app *mcpserver.App, d *device.Device) {
	addr, err := parseMAC(d.ID)
	if err != nil {
		log.Printf("Invalid MAC %s: %v", d.ID, err)
		return
	}

	d.State = device.Connecting
	conn, err := ble.Connect(app.Scanner.Adapter(), addr)
	if err != nil {
		log.Printf("Connect failed for %s: %v", d.Name, err)
		d.State = device.Disconnected
		return
	}

	// Check if it's actually a Lovense device.
	if !conn.HasLovenseService() {
		log.Printf("%s is not a Lovense device — blacklisting and disconnecting", d.Name)
		conn.Close()
		d.State = device.Disconnected
		app.Registry.Remove(d.ID)
		app.Store.Remove(d.ID)
		app.Store.AddToBlacklist(d.ID)
		app.Store.Save()
		return
	}

	d.Conn = conn
	d.State = device.Connected
	log.Printf("Connected to %s [%s]", d.Name, d.ID)

	// Identify.
	if err := d.Identify(); err != nil {
		log.Printf("Could not identify %s: %v", d.Name, err)
	} else {
		log.Printf("Identified %s as %s (id=%s, fw=%s)", d.Name, d.Model, d.Identifier, d.Firmware)
	}

	// Get battery.
	if bat, err := d.GetBattery(); err == nil {
		log.Printf("Battery for %s: %d%%", d.Name, bat)
	}

	// Persist new device.
	app.Store.Add(d.ID, d.Model, d.Name)
	if err := app.Store.Save(); err != nil {
		log.Printf("Warning: could not save store: %v", err)
	}
}

func parseMAC(mac string) (bluetooth.Address, error) {
	mac = strings.ReplaceAll(mac, ":", "")
	mac = strings.ReplaceAll(mac, "-", "")
	if len(mac) != 12 {
		return bluetooth.Address{}, fmt.Errorf("invalid MAC: %s", mac)
	}
	var addr bluetooth.MACAddress
	for i := 0; i < 6; i++ {
		var b byte
		_, err := fmt.Sscanf(mac[i*2:i*2+2], "%02x", &b)
		if err != nil {
			return bluetooth.Address{}, err
		}
		addr.MAC[5-i] = b
	}
	return bluetooth.Address{MACAddress: addr}, nil
}
