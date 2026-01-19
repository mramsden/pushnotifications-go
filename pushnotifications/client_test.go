package pushnotifications

import (
	"context"
	"errors"
	"testing"
)

// mockProvider is a mock implementation of Provider for testing
type mockProvider struct {
	sendFunc      func(ctx context.Context, notification *Notification) (*Result, error)
	sendBatchFunc func(ctx context.Context, notifications []*Notification) ([]*Result, error)
	closeFunc     func() error
}

func (m *mockProvider) Send(ctx context.Context, notification *Notification) (*Result, error) {
	if m.sendFunc != nil {
		return m.sendFunc(ctx, notification)
	}
	return &Result{Success: true, Token: notification.Token, Platform: notification.Platform}, nil
}

func (m *mockProvider) SendBatch(ctx context.Context, notifications []*Notification) ([]*Result, error) {
	if m.sendBatchFunc != nil {
		return m.sendBatchFunc(ctx, notifications)
	}
	results := make([]*Result, len(notifications))
	for i, n := range notifications {
		results[i] = &Result{Success: true, Token: n.Token, Platform: n.Platform}
	}
	return results, nil
}

func (m *mockProvider) Close() error {
	if m.closeFunc != nil {
		return m.closeFunc()
	}
	return nil
}

func TestNewClient(t *testing.T) {
	client := NewClient()
	if client == nil {
		t.Fatal("NewClient() returned nil")
	}
	if client.providers == nil {
		t.Fatal("client.providers is nil")
	}
}

func TestRegisterProvider(t *testing.T) {
	client := NewClient()
	provider := &mockProvider{}

	client.RegisterProvider(PlatformAPNS, provider)

	if client.providers[PlatformAPNS] != provider {
		t.Error("Provider was not registered correctly")
	}
}

func TestSend(t *testing.T) {
	client := NewClient()
	provider := &mockProvider{
		sendFunc: func(ctx context.Context, notification *Notification) (*Result, error) {
			return &Result{
				Success:   true,
				MessageID: "test-message-id",
				Token:     notification.Token,
				Platform:  notification.Platform,
			}, nil
		},
	}

	client.RegisterProvider(PlatformFCM, provider)

	notification := &Notification{
		Token:    "test-token",
		Platform: PlatformFCM,
		Title:    "Test",
		Body:     "Test notification",
	}

	result, err := client.Send(context.Background(), notification)
	if err != nil {
		t.Fatalf("Send() returned error: %v", err)
	}

	if !result.Success {
		t.Error("Expected successful result")
	}

	if result.MessageID != "test-message-id" {
		t.Errorf("Expected message ID 'test-message-id', got %s", result.MessageID)
	}
}

func TestSendNoProvider(t *testing.T) {
	client := NewClient()

	notification := &Notification{
		Token:    "test-token",
		Platform: PlatformAPNS,
		Title:    "Test",
		Body:     "Test notification",
	}

	result, err := client.Send(context.Background(), notification)
	if err == nil {
		t.Error("Expected error when no provider is registered")
	}

	if result.Success {
		t.Error("Expected unsuccessful result")
	}
}

func TestSendBatch(t *testing.T) {
	client := NewClient()
	provider := &mockProvider{}

	client.RegisterProvider(PlatformFCM, provider)

	notifications := []*Notification{
		{Token: "token1", Platform: PlatformFCM, Title: "Test 1", Body: "Body 1"},
		{Token: "token2", Platform: PlatformFCM, Title: "Test 2", Body: "Body 2"},
	}

	results, err := client.SendBatch(context.Background(), notifications)
	if err != nil {
		t.Fatalf("SendBatch() returned error: %v", err)
	}

	if len(results) != 2 {
		t.Errorf("Expected 2 results, got %d", len(results))
	}

	for _, result := range results {
		if !result.Success {
			t.Error("Expected successful result")
		}
	}
}

func TestClose(t *testing.T) {
	client := NewClient()
	closeCalled := false

	provider := &mockProvider{
		closeFunc: func() error {
			closeCalled = true
			return nil
		},
	}

	client.RegisterProvider(PlatformAPNS, provider)

	err := client.Close()
	if err != nil {
		t.Fatalf("Close() returned error: %v", err)
	}

	if !closeCalled {
		t.Error("Provider Close() was not called")
	}
}

func TestCloseWithError(t *testing.T) {
	client := NewClient()

	provider := &mockProvider{
		closeFunc: func() error {
			return errors.New("close error")
		},
	}

	client.RegisterProvider(PlatformAPNS, provider)

	err := client.Close()
	if err == nil {
		t.Error("Expected error from Close()")
	}
}
