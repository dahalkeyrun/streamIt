package realtime

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"sync"
)

const (
	roomIDBytes    = 16
	hostTokenBytes = 32
)

// ErrRoomExists means the generated room ID collided with an existing room.
var ErrRoomExists = errors.New("room already exists")

// Hub is the registry for active rooms. It is safe for concurrent use.
type Hub struct {
	mu    sync.RWMutex
	rooms map[string]*Room
}

func NewHub() *Hub {
	return &Hub{
		rooms: make(map[string]*Room),
	}
}

func (h *Hub) CreateRoom() (*Room, string, error) {
	roomID, err := randomString(roomIDBytes)
	if err != nil {
		return nil, "", fmt.Errorf("generate room ID: %w", err)
	}

	hostToken, err := randomString(hostTokenBytes)
	if err != nil {
		return nil, "", fmt.Errorf("generate host token: %w", err)
	}

	room := NewRoom(roomID, []byte(hostToken))

	h.mu.Lock()
	defer h.mu.Unlock()

	if _, exists := h.rooms[roomID]; exists {
		return nil, "", fmt.Errorf("%w: %s", ErrRoomExists, roomID)
	}

	h.rooms[roomID] = room
	return room, hostToken, nil
}

// GetRoom returns the room with the given ID and whether it exists.
func (h *Hub) GetRoom(id string) (*Room, bool) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	room, ok := h.rooms[id]
	return room, ok
}

// RemoveRoom deletes a room and reports whether it existed.
func (h *Hub) RemoveRoom(id string) bool {
	h.mu.Lock()
	defer h.mu.Unlock()

	if _, ok := h.rooms[id]; !ok {
		return false
	}
	delete(h.rooms, id)
	return true
}

// Len returns the number of active rooms.
func (h *Hub) Len() int {
	h.mu.RLock()
	defer h.mu.RUnlock()

	return len(h.rooms)
}

func randomString(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}
