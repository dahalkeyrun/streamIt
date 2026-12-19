package httpapi

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/dahalkeyrun/streamIt/internal/realtime"
)

type roomHandlers struct {
	hub *realtime.Hub
}

type createRoomResponse struct {
	RoomID    string `json:"room_id"`
	HostToken string `json:"host_token"`
}

type roomInfoResponse struct {
	RoomID string `json:"room_id"`
}

type errorResponse struct {
	Error string `json:"error"`
}

func (h roomHandlers) createRoom(w http.ResponseWriter, _ *http.Request) {
	room, hostToken, err := h.hub.CreateRoom()
	if err != nil {
		log.Printf("create room: %v", err)
		writeJSON(w, http.StatusInternalServerError, errorResponse{
			Error: "could not create room",
		})
		return
	}

	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Location", "/api/rooms/"+room.ID)
	writeJSON(w, http.StatusCreated, createRoomResponse{
		RoomID:    room.ID,
		HostToken: hostToken,
	})
}

func (h roomHandlers) getRoom(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	room, ok := h.hub.GetRoom(id)
	if !ok {
		writeJSON(w, http.StatusNotFound, errorResponse{
			Error: "room not found",
		})
		return
	}

	writeJSON(w, http.StatusOK, roomInfoResponse{
		RoomID: room.ID,
	})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		log.Printf("encode JSON response: %v", err)
	}
}
