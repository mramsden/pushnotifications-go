package main

import (
	"context"
	"fmt"
	"log"

	"bitsden.com/pushnotifications-go/apns"
	"bitsden.com/pushnotifications-go/fcm"
	"bitsden.com/pushnotifications-go/pushnotifications"
)

func main() {
	// Create a new push notifications client
	client := pushnotifications.NewClient()
	defer client.Close()

	// Configure and register APNS provider for iOS
	apnsConfig := &apns.Config{
		KeyID:      "YOUR_KEY_ID",
		TeamID:     "YOUR_TEAM_ID",
		BundleID:   "com.example.app",
		PrivateKey: []byte("YOUR_P8_PRIVATE_KEY"),
		Production: false, // Use sandbox for testing
	}

	apnsProvider, err := apns.NewProvider(apnsConfig)
	if err != nil {
		log.Fatalf("Failed to create APNS provider: %v", err)
	}
	client.RegisterProvider(pushnotifications.PlatformAPNS, apnsProvider)

	// Configure and register FCM provider for Android
	fcmConfig := &fcm.Config{
		ProjectID:   "your-project-id",
		Credentials: []byte("YOUR_SERVICE_ACCOUNT_JSON"),
	}

	fcmProvider, err := fcm.NewProvider(fcmConfig)
	if err != nil {
		log.Fatalf("Failed to create FCM provider: %v", err)
	}
	client.RegisterProvider(pushnotifications.PlatformFCM, fcmProvider)

	// Send a single notification to iOS
	iosNotification := &pushnotifications.Notification{
		Token:    "ios-device-token",
		Platform: pushnotifications.PlatformAPNS,
		Title:    "Hello from Go!",
		Body:     "This is a test notification",
		Data: map[string]interface{}{
			"action": "open_app",
			"screen": "home",
		},
	}

	result, err := client.Send(context.Background(), iosNotification)
	if err != nil {
		log.Printf("Failed to send notification: %v", err)
	} else {
		fmt.Printf("Notification sent! Success: %v, MessageID: %s\n", result.Success, result.MessageID)
	}

	// Send batch notifications to multiple platforms
	notifications := []*pushnotifications.Notification{
		{
			Token:    "ios-token-1",
			Platform: pushnotifications.PlatformAPNS,
			Title:    "Batch Test",
			Body:     "iOS notification 1",
		},
		{
			Token:    "ios-token-2",
			Platform: pushnotifications.PlatformAPNS,
			Title:    "Batch Test",
			Body:     "iOS notification 2",
		},
		{
			Token:    "android-token-1",
			Platform: pushnotifications.PlatformFCM,
			Title:    "Batch Test",
			Body:     "Android notification 1",
		},
	}

	results, err := client.SendBatch(context.Background(), notifications)
	if err != nil {
		log.Printf("Batch send completed with errors: %v", err)
	}

	// Check results
	for i, result := range results {
		fmt.Printf("Result %d: Success=%v, Token=%s, Platform=%s\n",
			i+1, result.Success, result.Token, result.Platform)
		if result.Error != nil {
			fmt.Printf("  Error: %v\n", result.Error)
		}
	}
}
