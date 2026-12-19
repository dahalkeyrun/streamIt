package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/dahalkeyrun/streamIt/internal/realtime"
)

func newTestRouter() (*realtime.Hub, http.Handler) {
	hub := realtime.NewHub()
	return hub, newRouter(hub)
}

func TestCreateRoom(t *testing.T) {
	hub, router := newTestRouter()

	req := httptest.NewRequest(http.MethodPost, "/api/rooms", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusCreated)
	}
	if got := rec.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", got)
	}
	if got := rec.Header().Get("Cache-Control"); got != "no-store" {
		t.Errorf("Cache-Control = %q, want no-store", got)
	}

	var resp createRoomResponse
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if resp.RoomID == "" {
		t.Error("room_id is empty")
	}
	if resp.HostToken == "" {
		t.Error("host_token is empty")
	}
	if got := rec.Header().Get("Location"); got != "/api/rooms/"+resp.RoomID {
		t.Errorf("Location = %q, want %q", got, "/api/rooms/"+resp.RoomID)
	}
	if _, ok := hub.GetRoom(resp.RoomID); !ok {
		t.Error("created room is not in the hub")
	}
}

func TestGetRoom(t *testing.T) {
	hub, router := newTestRouter()

	room, _, err := hub.CreateRoom()
	if err != nil {
		t.Fatalf("CreateRoom() error = %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/api/rooms/"+room.ID, nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	var resp roomInfoResponse
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if resp.RoomID != room.ID {
		t.Errorf("room_id = %q, want %q", resp.RoomID, room.ID)
	}
}

func TestGetRoomNotFound(t *testing.T) {
	_, router := newTestRouter()

	req := httptest.NewRequest(http.MethodGet, "/api/rooms/does-not-exist", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}

	var resp errorResponse
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if resp.Error == "" {
		t.Error("error message is empty")
	}
}

func TestMethodNotAllowed(t *testing.T) {
	_, router := newTestRouter()

	tests := []struct {
		method string
		path   string
	}{
		{http.MethodPost, "/healthz"},
		{http.MethodGet, "/api/rooms"},
		{http.MethodDelete, "/api/rooms/anything"},
	}

	for _, tc := range tests {
		t.Run(tc.method+" "+tc.path, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, tc.path, nil)
			rec := httptest.NewRecorder()

			router.ServeHTTP(rec, req)

			if rec.Code != http.StatusMethodNotAllowed {
				t.Errorf("status = %d, want %d", rec.Code, http.StatusMethodNotAllowed)
			}
		})
	}
}
