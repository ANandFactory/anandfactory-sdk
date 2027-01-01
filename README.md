# AnandFactory Go SDK

Go client library for the [AnandFactory](https://platform.anandfactory.com) device lifecycle platform. Manage products, revisions, programs, releases, stations, devices, media, and storage through a typed API.

## Packages

| Package | What it does |
|---------|-------------|
| `anandfactory/sdk` | Platform API client — products, revisions, releases, stations, runs, orgs, storage, IAM |
| `anandfactory/sdk/device` | Device-facing client — session auth, media streaming (WebSocket), device activation |
| `anandfactory/sdk/stream` | Low-level media stream transport (WebSocket framing, durable ack) |

## Install

```bash
go get anandfactory/sdk@latest
```

For device-side code:

```bash
go get anandfactory/sdk/device@latest
```

## Usage

### Platform API

```go
import anandfactory "anandfactory/sdk"

client := anandfactory.New("https://platform.anandfactory.com", "your-token")

// List products
products, err := client.ListProducts(ctx)

// Create a release
release, err := client.CreateRelease(ctx, productID, anandfactory.CreateReleaseRequest{
    RevisionID: revID,
    BuildRef:   "v1.2.0",
})

// Org storage
storage, err := client.GetOrgStorage(ctx, orgID)
err = client.TestOrgStorage(ctx, orgID)
```

### Device client

```go
import "anandfactory/sdk/device"

dev := device.New("https://platform.anandfactory.com", "device-serial", "device-token")

// Start media session (WebSocket)
session, err := dev.MediaStreamSession(ctx, rootID)

// Activate device with client token
err = dev.Activate(ctx, "ct_abc123")
```

## Build & test

```bash
make check     # vet + test all packages
make fmt       # gofmt
```

## Release

```bash
make release V=v0.2.0   # check → tag → GitHub Release
```

## License

Proprietary. Copyright AnandFactory.
