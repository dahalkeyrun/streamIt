package httpapi

import (
	"net/http"

	"github.com/dahalkeyrun/streamIt/internal/realtime"
)

func newRouter(hub *realtime.Hub) *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("streamIt is running"))
	})

	rooms := roomHandlers{hub: hub}
	mux.HandleFunc("POST /api/rooms", rooms.createRoom)
	mux.HandleFunc("GET /api/rooms/{id}", rooms.getRoom)

	return mux
}
