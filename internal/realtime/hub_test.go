package realtime

import (
	"sync"
	"testing"
)

func TestNewHub(t *testing.T) {
	h := NewHub()
	if h == nil {
		t.Fatal("NewHub() returned nil")
	}
	if got := h.Len(); got != 0 {
		t.Fatalf("Len() = %d, want 0", got)
	}
}

func TestCreateRoom(t *testing.T) {
	h := NewHub()

	room, hostToken, err := h.CreateRoom()
	if err != nil {
		t.Fatalf("CreateRoom() error = %v", err)
	}
	if room == nil {
		t.Fatal("CreateRoom() returned nil room")
	}
	if room.ID == "" {
		t.Error("room.ID is empty")
	}
	if hostToken == "" {
		t.Error("hostToken is empty")
	}
	if len(room.HostToken) == 0 {
		t.Error("room.HostToken is empty")
	}

	got, ok := h.GetRoom(room.ID)
	if !ok {
		t.Fatalf("GetRoom(%q) not found", room.ID)
	}
	if got != room {
		t.Error("GetRoom() returned a different room")
	}
	if got := h.Len(); got != 1 {
		t.Fatalf("Len() = %d, want 1", got)
	}
}

func TestCreateRoomUniqueIDsAndTokens(t *testing.T) {
	h := NewHub()
	const n = 100

	ids := make(map[string]struct{}, n)
	tokens := make(map[string]struct{}, n)

	for i := 0; i < n; i++ {
		room, token, err := h.CreateRoom()
		if err != nil {
			t.Fatalf("CreateRoom() error = %v", err)
		}

		if _, exists := ids[room.ID]; exists {
			t.Fatalf("duplicate room ID %q", room.ID)
		}
		ids[room.ID] = struct{}{}

		if _, exists := tokens[token]; exists {
			t.Fatalf("duplicate host token")
		}
		tokens[token] = struct{}{}
	}

	if got := h.Len(); got != n {
		t.Fatalf("Len() = %d, want %d", got, n)
	}
}

func TestGetRoomMissing(t *testing.T) {
	h := NewHub()

	room, ok := h.GetRoom("missing")
	if ok {
		t.Fatal("GetRoom() reported missing room as found")
	}
	if room != nil {
		t.Fatal("GetRoom() returned a non-nil room for a missing ID")
	}
}

func TestRemoveRoom(t *testing.T) {
	h := NewHub()

	room, _, err := h.CreateRoom()
	if err != nil {
		t.Fatalf("CreateRoom() error = %v", err)
	}

	if !h.RemoveRoom(room.ID) {
		t.Fatal("RemoveRoom() = false, want true")
	}
	if _, ok := h.GetRoom(room.ID); ok {
		t.Fatal("room still exists after RemoveRoom()")
	}
	if h.RemoveRoom(room.ID) {
		t.Fatal("second RemoveRoom() = true, want false")
	}
}

func TestCreateRoomConcurrent(t *testing.T) {
	h := NewHub()
	const n = 50

	var wg sync.WaitGroup
	wg.Add(n)

	for i := 0; i < n; i++ {
		go func() {
			defer wg.Done()
			if _, _, err := h.CreateRoom(); err != nil {
				t.Errorf("CreateRoom() error = %v", err)
			}
		}()
	}

	wg.Wait()

	if got := h.Len(); got != n {
		t.Fatalf("Len() = %d, want %d", got, n)
	}
}
