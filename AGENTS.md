# AnandFactory SDK — Agent Guide

## What this is

Go SDK for the AnandFactory device lifecycle platform. Two audiences: platform operators (orgs, stations, programs) and consumer devices (streaming, playback, sharing).

## Packages

- **Root** (`anandfactory`) — platform client: orgs, products, revisions, stations, releases, runs, IAM, files, services.
- **`device/`** — consumer device client: session auth, media streaming, HLS playback, share links, export, firmware updates.
- **`stream/`** — WebSocket ingest: `Dial` with auto-reconnect, frame encoding (Opus/H264/MJPEG), `AckTracker` for durable delivery.

## Device-facing contract (what anf-device-sdk must track)

- WS path: `/v1/vault/ingest/{rootID}` — rootID in URL is required for origin routing.
- HELLO fields: `root_id`, `uid`, `relay_id`, `lane` (0=audio, 10=video), `safe_seq`, `suppress_soft_ack`.
- Frame format: 41-byte LE header + payload. Header: version(1) + CRC32(4) + chunkSeq(8) + rootAt(8) + relayAt(8) + mediaType(1) + codec(1) + sampleRate(2) + channels(1) + durationMs(2) + liveOrdinal(4) + flags(1). CRC32 covers bytes[5:].
- Codecs: Opus=0, OpusFS320=1, PCM16=2, H264=16, H265=17, MJPEG=18.
- Ack protocol: server sends `{"ack": seq}` (soft) and `{"durable_ack": seq}` (persisted). Client tracks `safe_seq` for resume.
- HLS: `/v1/media/{rootID}/hls/playlist.m3u8`, init at `init.mp4`, segments at `seg/{range}.m4s`.
- Shares: `POST /v1/vault/{rootID}/shares` → token. Share page at `/share/{token}`.
- Video validation: H264/H265 must start with NAL start code, MJPEG must start with SOI marker.

## Versioning

Tagged with semver (`v0.1.0`+). Bump minor on device-facing API changes. `anf-device-sdk` pins to tags.

## Rules

- `CGO_ENABLED=0` — no CGO dependencies in the SDK.
- Run `go vet ./...` and `go test ./...` before committing.
- Upstream is `sdk/go/` inside the platform repo. Bare repo at `~/git/anandfactory-sdk.git` is synced via pre-push hook.
- Don't break existing device/ or stream/ signatures without bumping the minor version tag.
