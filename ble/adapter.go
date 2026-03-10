package ble

import (
	"context"
	"sync"

	"tinygo.org/x/bluetooth"
)

// Scanner manages BLE scanning.
type Scanner struct {
	adapter *bluetooth.Adapter
	mu      sync.Mutex
	running bool
}

// NewScanner creates a scanner wrapping the given adapter.
func NewScanner(adapter *bluetooth.Adapter) *Scanner {
	return &Scanner{adapter: adapter}
}

// Start begins a continuous background scan. onFound is called for each
// unique named device discovered. The scan runs until ctx is cancelled or Stop is called.
func (s *Scanner) Start(ctx context.Context, onFound func(addr bluetooth.Address, name string)) {
	s.mu.Lock()
	if s.running {
		s.mu.Unlock()
		return
	}
	s.running = true
	s.mu.Unlock()

	seen := make(map[string]bool)
	var seenMu sync.Mutex

	go func() {
		<-ctx.Done()
		s.Stop()
	}()

	go func() {
		_ = s.adapter.Scan(func(adapter *bluetooth.Adapter, result bluetooth.ScanResult) {
			key := result.Address.String()
			name := result.LocalName()
			if name == "" {
				return
			}

			seenMu.Lock()
			if seen[key] {
				seenMu.Unlock()
				return
			}
			seen[key] = true
			seenMu.Unlock()

			onFound(result.Address, name)
		})

		s.mu.Lock()
		s.running = false
		s.mu.Unlock()
	}()
}

// Stop halts the BLE scan.
func (s *Scanner) Stop() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.running {
		s.adapter.StopScan()
	}
}

// Adapter returns the underlying bluetooth adapter.
func (s *Scanner) Adapter() *bluetooth.Adapter {
	return s.adapter
}
