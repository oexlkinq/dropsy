package connections

import (
	"sync"

	"github.com/oexlkinq/dropsy/services/piper"
)

// Connection represents a file transfer connection
type Connection struct {
	Piper    *piper.Piper
	Filename string
}

// Manager handles connection storage and retrieval
type Manager struct {
	connections map[string]*Connection
	mutex       sync.RWMutex
}

// NewManager creates a new connection manager
func NewManager() *Manager {
	return &Manager{
		connections: make(map[string]*Connection),
	}
}

// Store adds a connection to the manager
func (m *Manager) Store(id string, conn *Connection) {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	m.connections[id] = conn
}

// Get retrieves a connection by ID
func (m *Manager) Get(id string) *Connection {
	m.mutex.RLock()
	defer m.mutex.RUnlock()
	return m.connections[id]
}

// Remove deletes a connection by ID
func (m *Manager) Remove(id string) {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	delete(m.connections, id)
}

// Len returns the number of active connections
func (m *Manager) Len() int {
	m.mutex.RLock()
	defer m.mutex.RUnlock()
	return len(m.connections)
}
