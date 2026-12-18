# streamIt — Project Idea

## 1. Overview

**streamIt** is a lightweight, self-hostable watch-party application that lets a small group of people watch the same video together remotely.

One person creates a room and becomes its host. Other people join using a room invitation. Everyone watches the same video source, sees who is present, and communicates through a shared chat.

The host controls playback. The server distributes the authoritative playback state to every participant, allowing their video players to stay reasonably synchronized.

The initial version uses a single Go backend, one configured MP4 file, in-memory room management, WebSockets for realtime communication, and a separate browser frontend.

## 2. Problem

Watching videos together remotely requires more than sharing a video link.

Participants can:

- Start watching at different times.
- Pause or seek independently.
- Drift out of synchronization.
- Lose track of what others are watching or doing.
- Have difficulty coordinating playback.

streamIt addresses these problems through shared rooms, centralized playback control, and realtime communication.

## 3. MVP Goals

The first usable version should support:

- Creating a watch room.
- Joining a room using an invitation.
- Displaying participant presence.
- Sending and receiving chat messages.
- Host-controlled play, pause, and seek.
- Best-effort playback synchronization.
- Late-joiner playback-state recovery.
- Serving one configured MP4 file using HTTP Range requests.
- Running on a single Linux machine.
- Private remote access through Tailscale.
- Clear documentation and an open-source release.

## 4. Explicit Non-Goals

The initial version will not include:

- User registration or profiles.
- PostgreSQL or persistent storage.
- JWT authentication.
- Redis or horizontal scaling.
- Video upload functionality.
- FFmpeg transcoding.
- HLS/DASH packaging.
- OBS or live broadcasting.
- Public internet hosting.
- Payment or subscription systems.
- Complex monitoring infrastructure.

These features can become future extensions when the MVP demonstrates a real need for them.

## 5. Intended User Experience

1. The host starts streamIt and opens the web interface.
2. The host creates a room.
3. The server generates a room identifier and host credential.
4. The host shares the invitation with friends.
5. Participants join using a display name.
6. The browser loads the configured video from the Go server.
7. The host controls playback.
8. The server updates the authoritative playback state and broadcasts changes.
9. Each browser adjusts its own video player to follow the shared state.
10. Participants can chat and see who joins or leaves.

For the MVP, all rooms use the same configured video file. Room-specific media selection and uploads are future features.

## 6. User Roles

### Host

- Creates the room.
- Controls play, pause, and seek.
- Has playback authority over the room.

### Participant

- Joins with a display name.
- Receives playback updates.
- Sees participant presence.
- Sends chat messages.
- Cannot control playback.

The backend must enforce these permissions. Hiding playback controls in the frontend is not sufficient authorization.

## 7. Product Principles

### Keep the first version small

One server process and in-memory state are sufficient for the initial release.

### Prefer explicit implementations

Use Go's standard library wherever practical. Add external dependencies only when they provide a clear benefit.

### Maintain server-authoritative state

Clients send playback commands. The server validates those commands and broadcasts accepted state changes.

### Treat synchronization as best effort

Network latency, browser buffering, decoding, and device performance prevent guaranteed frame-perfect synchronization.

### Build safe boundaries

Validate incoming messages, limit resource consumption, and never allow clients to access arbitrary filesystem paths.

### Avoid unnecessary abstraction

Introduce packages and interfaces when they represent real responsibilities.

### Document limitations honestly

The project should clearly explain its setup, security assumptions, operational limitations, and deployment requirements.

## 8. Success Criteria

The MVP is complete when:

- Users can create and join rooms.
- Participants see accurate presence updates.
- Chat works across connected participants.
- Only the host can issue playback commands.
- Play, pause, and seek updates reach all participants.
- Late joiners receive the latest playback state.
- The browser can seek the MP4 through HTTP Range requests.
- Disconnected clients are cleaned up safely.
- Slow clients cannot block the entire room.
- The server shuts down cleanly.
- Tests pass, including the Go race detector.
- The application works remotely through Tailscale.
- The repository contains useful documentation and a license.

## 9. Future Possibilities

After completing and evaluating the MVP, consider:

1. PostgreSQL persistence.
2. User accounts and stronger authentication.
3. Multiple media files and uploads.
4. FFmpeg-based media validation and transcoding.
5. HLS streaming.
6. Live streaming with a separate live-edge synchronization model.
7. Metrics, profiling, and multi-instance coordination.

Live streaming is a separate architectural concern. It requires different synchronization semantics around live-edge position, latency, and seeking.
