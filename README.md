# Push Notifications Go

A Go library for sending push notifications across multiple platforms.

## Features

- Multi-platform support (iOS APNs, Android FCM, Web Push)
- Simple and intuitive API
- Concurrent notification delivery
- Error handling and retry mechanisms

## Installation

```bash
go get bitsden.com/pushnotifications-go
```

## Usage

```go
import "bitsden.com/pushnotifications-go/pushnotifications"

// Example usage will be added as the library develops
```

## Project Structure

```
.
├── pushnotifications/    # Core push notification functionality
├── apns/                # Apple Push Notification Service
├── fcm/                 # Firebase Cloud Messaging
├── webpush/            # Web Push notifications
└── examples/           # Usage examples
```

## Development

### Prerequisites

- Go 1.21 or higher

### Building

```bash
go build ./...
```

### Testing

```bash
go test ./...
```

## License

TBD
