# streamIt — Technical Architecture

## 1. Architecture Scope

This document describes the architecture of the initial weekend MVP.

The target is a single Go process running on one Linux machine and serving a small group of browser clients.

The backend will:

- Manage temporary watch rooms.
- Coordinate participants through WebSockets.
- Maintain authoritative playback state.
- Serve one configured MP4 file.
- Handle room and client lifecycles.

### Initial Constraints

- One Go server instance.
- One configured MP4 file shared by rooms.
- In-memory room and playback state.
- No database.
- No user-account system.
- Private deployment through Tailscale.
- Separate browser frontend.
- Best-effort playback synchronization.

## 2. High-Level Architecture

```mermaid
flowchart TD
    A[Host Browser] <-->|HTTP and WebSocket| S[Go HTTP Server]
    B[Participant Browser] <-->|HTTP and WebSocket| S

    S --> H[HTTP API]
    S --> W[WebSocket Endpoint]

    H --> M[Media Handler]
    M --> F[Configured MP4 File]

    W --> HUB[Room Hub]
    HUB --> R[Room Actor]

    R --> P[Playback State]
    R --> C[Connected Clients]
    R --> CHAT[Chat and Presence]
```

### Component Responsibilities

**Browser Client**

- Displays the room interface.
- Loads and plays the video.
- Displays chat and participant presence.
- Sends playback commands when authorized.
- Applies playback updates received from the server.

**HTTP API**

- Creates rooms.
- Retrieves public room information.
- Validates incoming HTTP requests.

**WebSocket Endpoint**

- Establishes persistent client connections.
- Handles connection admission.
- Connects clients to their room.

**Hub**

- Maintains the active room registry.
- Creates and retrieves rooms.
- Coordinates room lifecycle.

**Room Actor**

- Owns one room's mutable state.
- Processes join, leave, chat, and playback events.
- Broadcasts room updates.

**Media Handler**

- Serves the configured MP4 file.
- Supports HTTP Range requests.
- Does not expose arbitrary filesystem paths.

**Playback State**

- Stores the authoritative playback position.
- Tracks whether playback is running or paused.
- Tracks state versions and update timestamps.

## 3. Repository Structure

The following is the intended project structure. Create directories incrementally as implementation requires them.

```text
streamIt/
│
├── cmd/
│   └── server/
│       └── main.go
│
├── internal/
│   ├── config/
│   │   └── config.go
│   │
│   ├── httpapi/
│   │   ├── server.go
│   │   ├── routes.go
│   │   ├── middleware.go
│   │   ├── room_handlers.go
│   │   └── ws_handler.go
│   │
│   ├── realtime/
│   │   ├── hub.go
│   │   ├── room.go
│   │   ├── client.go
│   │   ├── protocol.go
│   │   └── sync.go
│   │
│   └── media/
│       └── serve.go
│
├── web/
│
├── media/
│   └── sample.mp4
│
├── docs/
│   ├── idea.md
│   └── architecture.md
│
├── deploy/
│
├── go.mod
├── go.sum
├── .env.example
├── .gitignore
├── Dockerfile
├── Makefile
├── LICENSE
└── README.md
```

### Package Responsibilities

**cmd/server**

Application entry point and dependency composition. Keep `main.go` small.

**internal/config**

Reads and validates environment-based configuration.

**internal/httpapi**

Owns HTTP server configuration, route registration, request validation, and HTTP handlers.

**internal/realtime**

Owns room management, WebSocket client lifecycle, protocol messages, and playback synchronization.

**internal/media**

Serves the configured media file.

The `internal` directory prevents packages outside the parent module tree from importing these implementation packages.

Do not create a package for every struct or helper. A package should represent a coherent responsibility.

## 4. Runtime Configuration

Initial environment variables:

| Variable   | Purpose               | Example            |
| ---------- | --------------------- | ------------------ |
| ADDR       | HTTP listen address   | :8080              |
| VIDEO_PATH | Configured media file | ./media/sample.mp4 |
| LOG_LEVEL  | Logging verbosity     | info               |

Use environment variables with sensible defaults.

A dotenv dependency is not required for the MVP.

Validate configuration during startup. Fail early with clear errors if the media file is missing or invalid.

## 5. HTTP API

Initial endpoints:

| Method | Path             | Purpose                          |
| ------ | ---------------- | -------------------------------- |
| GET    | /healthz         | Health check                     |
| POST   | /api/rooms       | Create a room                    |
| GET    | /api/rooms/{id}  | Retrieve public room information |
| GET    | /ws/rooms/{id}   | Establish WebSocket connection   |
| GET    | /media/video.mp4 | Serve the configured MP4         |

Use Go's standard `net/http` package and `http.NewServeMux`.

Use the routing capabilities available in the project's Go version. Validate HTTP methods explicitly where needed.

### Create Room

`POST /api/rooms`

The server generates:

- A cryptographically random room identifier.
- A high-entropy host credential.

Example response:

```json
{
  "room_id": "random-room-id",
  "host_token": "high-entropy-secret"
}
```

Never broadcast the host credential or write it to application logs.

### Retrieve Room

`GET /api/rooms/{id}`

Returns public room information, such as:

- Room existence.
- Participant count.
- Other non-sensitive metadata.

Never expose host credentials or internal room state.

### WebSocket Connection

`GET /ws/rooms/{id}`

The endpoint upgrades an eligible HTTP request to a WebSocket connection and establishes room membership.

The browser WebSocket API does not support arbitrary custom request headers.

For the private MVP, the client can provide its join credential in its first WebSocket message. Never put long-lived secrets in URL query parameters.

For a stronger future design, introduce short-lived, single-use join tickets issued through an HTTP endpoint.

## 6. In-Memory Domain Model

Conceptual playback state:

```go
type PlaybackState struct {
    Status    string
    Position  float64
    UpdatedAt time.Time
    Version   uint64
}
```

Conceptual room model:

```go
type Room struct {
    ID        string
    HostToken []byte
    Clients   map[string]*Client
    Playback  PlaybackState

    Join    chan *Client
    Leave   chan *Client
    Inbound chan ClientMessage
}
```

These are architectural examples. Refine their fields during implementation.

Consider storing a hash of the host token instead of the raw credential.

### Hub

The Hub maintains a registry of active rooms:

```text
Hub
 └── map[roomID]*Room
```

A mutex protects the room map because multiple HTTP and WebSocket handlers may access it concurrently.

Responsibilities:

- Create rooms.
- Retrieve rooms.
- Remove expired rooms.
- Coordinate room shutdown.

Do not hold the Hub mutex during network operations or while waiting for room actors.

### Room Actor

Each room has one goroutine that owns its mutable state.

It processes:

- Client joins.
- Client departures.
- Chat messages.
- Playback commands.
- Slow-client disconnections.
- Room expiration.

This actor-style design avoids concurrent mutation of room state.

The actor pattern is an application-level concurrency design built using goroutines and channels.

The room actor must never perform blocking WebSocket writes. It should enqueue messages into each client's bounded outbound channel.

### Client Lifecycle

Each WebSocket client has:

- One reader goroutine.
- One writer goroutine.
- A bounded outbound message queue.
- Connection cancellation and cleanup logic.

The room actor processes client events.

If a client's outbound queue fills, disconnect that client rather than blocking the room.

Ensure cleanup happens exactly once, even when read, write, and shutdown operations race.

Use the concurrency rules documented by the chosen WebSocket library.

## 7. WebSocket Protocol

Use a versioned JSON message envelope.

Example:

```json
{
  "v": 1,
  "type": "chat",
  "data": {
    "message": "Ready?"
  }
}
```

### Client-to-Server Events

| Event | Purpose                      | Permission       |
| ----- | ---------------------------- | ---------------- |
| join  | Join the room                | Admitted clients |
| ping  | Clock and latency estimation | All              |
| chat  | Send chat message            | All              |
| play  | Start playback               | Host             |
| pause | Pause playback               | Host             |
| seek  | Change playback position     | Host             |

### Server-to-Client Events

| Event    | Purpose                                       |
| -------- | --------------------------------------------- |
| welcome  | Confirm membership and send initial room data |
| state    | Send authoritative playback state             |
| presence | Announce participant arrival or departure     |
| chat     | Broadcast chat messages                       |
| pong     | Reply to timing probe                         |
| error    | Report rejected or malformed operations       |

### Validation Limits

Initial limits:

- Username: 32 characters.
- Chat message: 500 characters.
- WebSocket message: approximately 4 KiB.
- Outbound queue: approximately 32 messages per client.
- Limit active room and participant counts.

Validate:

- Message type.
- Payload structure.
- Authorization.
- Numeric ranges.
- Input lengths.

Never trust a connected client automatically.

## 8. Playback Synchronization

The server owns the authoritative playback state.

Clients send commands. The server validates them, updates the state, increments its version, and broadcasts the accepted result.

### Position Calculation

When paused:

```text
Expected position = Stored position
```

When playing:

```text
Expected position =
Stored position + elapsed time since UpdatedAt
```

Implement this calculation as a pure function so it can be tested independently.

### Playback Commands

**Play**

- Set status to playing.
- Set the authoritative starting position.

**Pause**

- Calculate the current authoritative position.
- Set status to paused.

**Seek**

- Validate the requested position against media duration.
- Update the position.
- Preserve the current play/pause state.

For every accepted state change:

- Increment the version.
- Broadcast the updated state.

Reject commands from non-host clients.

In the MVP, the host's last accepted command wins.

Do not trust client timestamps as authoritative server time.

### Clock Offset Estimation

Client and server clocks differ.

A timing probe can estimate their offset.

Let:

- `t0` = client send time.
- `ts` = server reply timestamp.
- `t1` = client receive time.

Estimated offset:

```text
offset = ts - (t0 + t1) / 2
```

This is an approximation. Prefer low-round-trip samples.

### Drift Correction

Periodically compare the browser's current playback position with the expected position.

Use three correction levels:

- Small drift: do nothing.
- Moderate drift: slightly adjust playback rate, then restore it to 1.0.
- Large drift: seek to the expected position.

Tune thresholds through real testing.

Account for:

- Browser buffering.
- Autoplay restrictions.
- Network latency.
- Video decoding delays.
- Device performance.

Do not promise frame-perfect synchronization.

## 9. Media Serving

Serve one fixed MP4 file from the configured path.

Use `http.ServeFile` or an equivalent fixed-file handler that supports HTTP Range requests.

### Why HTTP Range?

Browsers do not always download the entire video at once.

They request specific byte ranges to:

- Load video efficiently.
- Seek to different positions.
- Resume interrupted downloads.

A successful partial response normally returns:

```text
206 Partial Content
```

Test with:

```bash
curl -I http://localhost:8080/media/video.mp4

curl -i -H "Range: bytes=0-1023" \
  http://localhost:8080/media/video.mp4
```

Never accept arbitrary filesystem paths from clients.

The media route must always serve the configured file.

Use browser-compatible encoding, typically H.264 video and AAC audio.

The MVP does not transcode files. Unsupported codecs may fail in some browsers.

## 10. Security and Resource Boundaries

Private Tailscale access does not eliminate the need for basic security.

Implement:

- Cryptographically random room IDs and host credentials.
- Server-side host authorization.
- No long-lived secrets in query strings.
- No credential logging.
- WebSocket Origin validation.
- WebSocket message-size limits.
- Read deadlines and heartbeat handling.
- Username and chat-message length limits.
- Room and participant limits.
- Bounded outbound queues.
- Fixed media-file access.

Room IDs should be difficult to guess, but they are not a substitute for authorization.

Document that room state and chat are ephemeral and disappear when the server restarts.

## 11. Graceful Shutdown and Room Lifecycle

The server should:

1. Listen for termination signals.
2. Stop accepting new HTTP connections.
3. Allow in-flight HTTP requests to finish within a deadline.
4. Notify room actors and WebSocket clients.
5. Close connections and release goroutines.
6. Exit after cleanup or when the shutdown deadline expires.

Avoid a global HTTP `WriteTimeout` that would terminate long-lived WebSocket connections.

Configure suitable header and idle timeouts.

### Room Expiration

Do not immediately destroy a room when its last client disconnects.

Keep it alive for a short reconnect grace period, such as 30–60 seconds.

If nobody returns, remove the room.

Implement the timer in the room lifecycle and manage it explicitly.

## 12. Testing Plan

Prioritize correctness and concurrency behavior.

Test:

- Configuration parsing.
- Room creation and lookup.
- Room actor join and leave.
- Host authorization.
- Protocol validation.
- Playback state transitions.
- Position calculations.
- Client queue overflow.
- Disconnect cleanup.
- HTTP responses.
- Media Range requests.
- WebSocket integration.
- Graceful shutdown.

Run:

```bash
gofmt -w .
go test ./...
go test -race ./...
go vet ./...
go build ./cmd/server
```

The race detector is especially important because the project uses goroutines and shared resources.

## 13. Deployment Plan

### First: Native Linux Process

Build and run the Go binary directly on the Linux machine.

This keeps networking, configuration, and filesystem behavior easy to inspect.

### Private Access: Tailscale

Use Tailscale to provide private access to invited participants.

Tailscale Serve can expose the local application inside the tailnet.

All intended participants must have authorized tailnet access.

Documentation:

https://tailscale.com/kb/1242/tailscale-serve

### Containerization

Add Docker only after the native application works.

Use a multi-stage build and mount the media directory read-only.

Avoid a complex Tailscale-in-Docker setup for the initial release.

## 14. Implementation Sequence

1. Initialize Go module and first HTTP server.
2. Separate `main`, HTTP server, and routes.
3. Implement configuration and server lifecycle.
4. Define room and client models.
5. Implement the Hub and in-memory room creation.
6. Add room HTTP endpoints.
7. Implement WebSocket connections and protocol.
8. Implement client read/write lifecycle.
9. Implement room actor and presence.
10. Implement chat.
11. Serve the fixed MP4 with Range support.
12. Implement playback state and host commands.
13. Add clock estimation and drift correction.
14. Handle reconnects and room expiration.
15. Add tests, race checks, and graceful shutdown.
16. Deploy privately through Tailscale.
17. Complete documentation and publish the repository.

## 15. Definition of Done

The weekend MVP is complete when:

- Two or more users can join one room.
- Participants can see each other's presence.
- Chat works.
- Only the host can control playback.
- Play, pause, and seek synchronize across clients.
- Late joiners receive current playback state.
- The configured MP4 supports browser seeking.
- Slow clients cannot block the room.
- Disconnections do not crash the server.
- Graceful shutdown works.
- Tests and race detection pass.
- The application runs remotely through Tailscale.
- Documentation explains installation, configuration, and limitations.

This is a functional private prototype, not a production streaming service. Measure real synchronization and network behavior before expanding the architecture.
