package realtime

import "time"

type PlaybackStatus string

const (
	StatusPaused  PlaybackStatus = "paused"
	StatusPlaying PlaybackStatus = "playing"
)

type PlaybackState struct {
	Status    PlaybackStatus
	Position  float64
	UpdatedAt time.Time
	Version   uint64
}

type Room struct {
	ID        string
	HostToken []byte
	Clients   map[string]*Client
	Playback  PlaybackState
}

func NewRoom(id string, hostToken []byte) *Room {
	return &Room{
		ID:        id,
		HostToken: append([]byte(nil), hostToken...),
		Clients:   make(map[string]*Client),
		Playback: PlaybackState{
			Status: StatusPaused,
		},
	}
}
