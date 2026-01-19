# Basic Example

This example demonstrates basic usage of the pushnotifications-go library.

## Features Demonstrated

- Creating a push notifications client
- Registering multiple platform providers (APNS, FCM)
- Sending single notifications
- Sending batch notifications to multiple platforms
- Handling results and errors

## Running the Example

Note: This example requires valid credentials for APNS and FCM. Update the configuration values in `main.go` with your actual credentials before running.

```bash
go run main.go
```

## Configuration

### APNS (iOS)
- Obtain a .p8 authentication key from Apple Developer Portal
- Get your Key ID and Team ID
- Specify your app's Bundle ID

### FCM (Android)
- Create a service account in Firebase Console
- Download the service account JSON credentials
- Get your Firebase Project ID
