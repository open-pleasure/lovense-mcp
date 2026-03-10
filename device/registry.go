package device

import "sync"

// Registry is a thread-safe collection of discovered/connected devices.
type Registry struct {
	mu      sync.RWMutex
	devices map[string]*Device
}

// NewRegistry creates an empty device registry.
func NewRegistry() *Registry {
	return &Registry{
		devices: make(map[string]*Device),
	}
}

func (r *Registry) Add(d *Device) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.devices[d.ID] = d
}

func (r *Registry) Get(id string) *Device {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.devices[id]
}

func (r *Registry) List() []*Device {
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := make([]*Device, 0, len(r.devices))
	for _, d := range r.devices {
		result = append(result, d)
	}
	return result
}

func (r *Registry) Connected() []*Device {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var result []*Device
	for _, d := range r.devices {
		if d.State == Connected {
			result = append(result, d)
		}
	}
	return result
}

func (r *Registry) Remove(id string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if d, ok := r.devices[id]; ok {
		if d.Conn != nil {
			d.Conn.Close()
		}
		delete(r.devices, id)
	}
}
