package realtime

const (
	MaxUsernameLength    = 32
	MaxChatMessageLength = 500
	MaxMessageBytes      = 4 * 1024
	OutboundQueueSize    = 32
)

type Client struct {
	ID     string
	Name   string
	IsHost bool
	Send   chan []byte
}

func NewClient(id, name string, isHost bool) *Client {
	return &Client{
		ID:     id,
		Name:   name,
		IsHost: isHost,
		Send:   make(chan []byte, OutboundQueueSize),
	}
}
