package pushnotifications

import (
	"context"
	"time"
)

// Platform represents the target platform for a push notification
type Platform string

const (
	PlatformAPNS    Platform = "apns"    // Apple Push Notification Service
	PlatformFCM     Platform = "fcm"     // Firebase Cloud Messaging
	PlatformWebPush Platform = "webpush" // Web Push
)

// Notification represents a push notification to be sent
type Notification struct {
	// Token is the device/registration token
	Token string

	// Platform specifies the target platform
	Platform Platform

	// Title of the notification
	Title string

	// Body is the main notification message
	Body string

	// Data contains custom key-value pairs
	Data map[string]interface{}

	// Badge number for iOS (optional)
	Badge *int

	// Sound to play (optional)
	Sound string

	// Priority of the notification (high/normal)
	Priority string

	// TTL (Time To Live) in seconds
	TTL int

	// Expiration time for the notification
	Expiration time.Time
}

// Result represents the result of sending a notification
type Result struct {
	// Success indicates if the notification was sent successfully
	Success bool

	// MessageID is the unique identifier for the sent message (if successful)
	MessageID string

	// Error contains error information if the send failed
	Error error

	// Token is the device token that was used
	Token string

	// Platform is the platform that was targeted
	Platform Platform
}

// Provider is the interface that all push notification providers must implement
type Provider interface {
	// Send sends a notification and returns the result
	Send(ctx context.Context, notification *Notification) (*Result, error)

	// SendBatch sends multiple notifications and returns the results
	SendBatch(ctx context.Context, notifications []*Notification) ([]*Result, error)

	// Close closes the provider and cleans up resources
	Close() error
}
