package store

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"time"
)

type KnownDevice struct {
	MAC      string    `json:"mac"`
	Model    string    `json:"model"`
	Name     string    `json:"name"`
	LastSeen time.Time `json:"last_seen"`
}

type Store struct {
	mu        sync.Mutex
	path      string
	Devices   []KnownDevice `json:"devices"`
	Blacklist []string      `json:"blacklist,omitempty"`
}

// DefaultPath returns the platform-appropriate config file path.
func DefaultPath() string {
	var dir string
	switch runtime.GOOS {
	case "windows":
		dir = os.Getenv("APPDATA")
		if dir == "" {
			dir = filepath.Join(os.Getenv("USERPROFILE"), "AppData", "Roaming")
		}
	default:
		dir = os.Getenv("XDG_CONFIG_HOME")
		if dir == "" {
			dir = filepath.Join(os.Getenv("HOME"), ".config")
		}
	}
	return filepath.Join(dir, "lovense-mcp", "devices.json")
}

func Load(path string) (*Store, error) {
	s := &Store{path: path}
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return s, nil
		}
		return nil, err
	}
	if err := json.Unmarshal(data, s); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *Store) Save() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	dir := filepath.Dir(s.path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.path, data, 0644)
}

func (s *Store) Add(mac, model, name string) {
	// Only persist confirmed Lovense devices (non-empty model).
	if model == "" || model == "Unknown" {
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	for i, d := range s.Devices {
		if d.MAC == mac {
			s.Devices[i].Model = model
			s.Devices[i].Name = name
			s.Devices[i].LastSeen = time.Now()
			return
		}
	}
	s.Devices = append(s.Devices, KnownDevice{
		MAC:      mac,
		Model:    model,
		Name:     name,
		LastSeen: time.Now(),
	})
}

func (s *Store) Remove(mac string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for i, d := range s.Devices {
		if d.MAC == mac {
			s.Devices = append(s.Devices[:i], s.Devices[i+1:]...)
			return
		}
	}
}

func (s *Store) IsKnown(mac string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	for _, d := range s.Devices {
		if d.MAC == mac {
			return true
		}
	}
	return false
}

func (s *Store) KnownMACs() []string {
	s.mu.Lock()
	defer s.mu.Unlock()

	macs := make([]string, len(s.Devices))
	for i, d := range s.Devices {
		macs[i] = d.MAC
	}
	return macs
}

// IsBlacklisted returns true if the MAC is in the blacklist.
func (s *Store) IsBlacklisted(mac string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	for _, m := range s.Blacklist {
		if m == mac {
			return true
		}
	}
	return false
}

// AddToBlacklist adds a MAC to the blacklist (non-Lovense device).
func (s *Store) AddToBlacklist(mac string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for _, m := range s.Blacklist {
		if m == mac {
			return
		}
	}
	s.Blacklist = append(s.Blacklist, mac)
}
