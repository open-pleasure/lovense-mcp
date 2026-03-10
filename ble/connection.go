package ble

import (
	"fmt"
	"strings"
	"sync"
	"time"

	"tinygo.org/x/bluetooth"
)

// Connection wraps a BLE device with Lovense TX/RX characteristics.
type Connection struct {
	device bluetooth.Device
	tx     bluetooth.DeviceCharacteristic
	rx     bluetooth.DeviceCharacteristic

	mu       sync.Mutex
	rxCh     chan string
	closed   bool
}

// Connect establishes a BLE connection, discovers GATT services, and finds TX/RX characteristics.
// Times out after 10 seconds.
func Connect(adapter *bluetooth.Adapter, addr bluetooth.Address) (*Connection, error) {
	type result struct {
		conn *Connection
		err  error
	}
	ch := make(chan result, 1)

	go func() {
		c, err := connectSync(adapter, addr)
		ch <- result{c, err}
	}()

	select {
	case r := <-ch:
		return r.conn, r.err
	case <-time.After(10 * time.Second):
		return nil, fmt.Errorf("connect timed out after 10s")
	}
}

func connectSync(adapter *bluetooth.Adapter, addr bluetooth.Address) (*Connection, error) {
	device, err := adapter.Connect(addr, bluetooth.ConnectionParams{})
	if err != nil {
		return nil, fmt.Errorf("connect: %w", err)
	}

	services, err := device.DiscoverServices(nil)
	if err != nil {
		device.Disconnect()
		return nil, fmt.Errorf("discover services: %w", err)
	}

	c := &Connection{
		device: device,
		rxCh:   make(chan string, 16),
	}

	var foundTX, foundRX bool
	for _, svc := range services {
		chars, err := svc.DiscoverCharacteristics(nil)
		if err != nil {
			continue
		}
		for i, ch := range chars {
			uuidStr := ch.UUID().String()
			if IsTXCharacteristic(uuidStr) {
				c.tx = chars[i]
				foundTX = true
			}
			if IsRXCharacteristic(uuidStr) {
				c.rx = chars[i]
				foundRX = true
			}
		}
		if foundTX {
			break
		}
	}

	if !foundTX {
		device.Disconnect()
		return nil, fmt.Errorf("no TX characteristic found")
	}

	if foundRX {
		err = c.rx.EnableNotifications(func(buf []byte) {
			c.mu.Lock()
			defer c.mu.Unlock()
			if c.closed {
				return
			}
			resp := strings.TrimSpace(string(buf))
			select {
			case c.rxCh <- resp:
			default:
			}
		})
		if err != nil {
			// Non-fatal.
		}
	}

	return c, nil
}

// IsLovense checks if the connected device has a known Lovense GATT service.
func IsLovense(adapter *bluetooth.Adapter, addr bluetooth.Address) (bool, error) {
	device, err := adapter.Connect(addr, bluetooth.ConnectionParams{})
	if err != nil {
		return false, err
	}
	defer device.Disconnect()

	services, err := device.DiscoverServices(nil)
	if err != nil {
		return false, err
	}
	for _, svc := range services {
		if IsLovenseServiceUUID(svc.UUID()) {
			return true, nil
		}
	}
	return false, nil
}

// HasLovenseService checks if any discovered service matches a known Lovense UUID.
// Call this on an already-connected Connection's device.
func (c *Connection) HasLovenseService() bool {
	services, err := c.device.DiscoverServices(nil)
	if err != nil {
		return false
	}
	for _, svc := range services {
		if IsLovenseServiceUUID(svc.UUID()) {
			return true
		}
	}
	return false
}

// Send writes a command string to the TX characteristic.
func (c *Connection) Send(cmd string) error {
	_, err := c.tx.WriteWithoutResponse([]byte(cmd))
	return err
}

// OnReceive sets a handler for incoming RX notifications.
// The handler runs in a separate goroutine.
func (c *Connection) OnReceive(handler func(data string)) {
	go func() {
		for msg := range c.rxCh {
			handler(msg)
		}
	}()
}

// SendAndWait sends a command and waits for an RX response within the timeout.
func (c *Connection) SendAndWait(cmd string, timeout time.Duration) (string, error) {
	// Drain any pending responses.
	for {
		select {
		case <-c.rxCh:
		default:
			goto send
		}
	}

send:
	if err := c.Send(cmd); err != nil {
		return "", err
	}

	select {
	case resp := <-c.rxCh:
		return resp, nil
	case <-time.After(timeout):
		return "", fmt.Errorf("timeout waiting for response to %q", cmd)
	}
}

// Close disconnects the BLE device.
func (c *Connection) Close() error {
	c.mu.Lock()
	c.closed = true
	close(c.rxCh)
	c.mu.Unlock()
	return c.device.Disconnect()
}
