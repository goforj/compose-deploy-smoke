package maintenance

import (
	"fmt"
	"goforj.dev/env/v3"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

const (
	driverMemory = "memory"
	driverCache  = "cache"

	maintenanceCacheKey = "goforj:maintenance"
	// Cache stores require a TTL, so use a bounded horizon that behaves as persistent operational state in practice.
	maintenanceCacheTTL        = 100 * 365 * 24 * time.Hour
	maintenanceRefreshInterval = 100 * time.Millisecond
)

// State owns the maintenance status observed by one HTTP runtime.
type State struct {
	driver   string
	forced   bool
	memory   atomic.Bool
	mu       sync.Mutex
	snapshot atomic.Pointer[stateSnapshot]
}

// stateSnapshot keeps cache-backed request checks off the network for a short, bounded interval.
type stateSnapshot struct {
	enabled   bool
	err       error
	checkedAt time.Time
}

// NewState builds the configured maintenance backend.
//
// APP_MAINTENANCE_DRIVER selects the maintenance mechanism. When it is cache,
// APP_MAINTENANCE_STORE selects one of the named stores generated under internal/resources/caches;
// the selected store keeps its own CACHE_* driver and connection configuration.
func NewState() (*State, error) {
	driver := strings.ToLower(strings.TrimSpace(env.Get("APP_MAINTENANCE_DRIVER", driverMemory)))
	forced := env.Get("APP_MAINTENANCE_ENABLED", false)
	if driver == "" {
		driver = driverMemory
	}
	switch driver {
	case driverMemory:
		return &State{driver: driver, forced: forced}, nil
	case driverCache:
		return nil, fmt.Errorf("maintenance: cache driver requires the Cache component")
	default:
		return nil, fmt.Errorf("maintenance: unsupported driver %q; expected memory or cache", driver)
	}
}

// NewMemoryState supplies isolated maintenance state for in-process application tests.
func NewMemoryState() *State {
	return &State{driver: driverMemory}
}

// Driver reports the configured maintenance mechanism.
func (s *State) Driver() string {
	return s.driver
}

// Enabled reports whether HTTP traffic should be gated.
func (s *State) Enabled() (bool, error) {
	if s.forced {
		return true, nil
	}
	if s.driver == driverMemory {
		return s.memory.Load(), nil
	}
	now := time.Now()
	if snapshot := s.snapshot.Load(); snapshot != nil && now.Sub(snapshot.checkedAt) < maintenanceRefreshInterval {
		return snapshot.enabled, snapshot.err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if snapshot := s.snapshot.Load(); snapshot != nil && now.Sub(snapshot.checkedAt) < maintenanceRefreshInterval {
		return snapshot.enabled, snapshot.err
	}
	return false, fmt.Errorf("maintenance: cache driver requires the Cache component")
}

// Enable gates HTTP traffic through the configured backend.
func (s *State) Enable() error {
	if s.driver == driverMemory {
		s.memory.Store(true)
		return nil
	}
	return fmt.Errorf("maintenance: cache driver requires the Cache component")
}

// Disable restores HTTP traffic unless the environment override remains active.
func (s *State) Disable() error {
	if s.driver == driverMemory {
		s.memory.Store(false)
		return nil
	}
	return fmt.Errorf("maintenance: cache driver requires the Cache component")
}

// invalidate makes a successful control request visible to the current process immediately.
func (s *State) invalidate(enabled bool) {
	s.mu.Lock()
	s.snapshot.Store(&stateSnapshot{enabled: enabled, checkedAt: time.Now()})
	s.mu.Unlock()
}
