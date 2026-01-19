package pushnotifications

import (
	"context"
	"fmt"
	"sync"
)

// Client manages multiple push notification providers
type Client struct {
	providers map[Platform]Provider
	mu        sync.RWMutex
}

// NewClient creates a new push notifications client
func NewClient() *Client {
	return &Client{
		providers: make(map[Platform]Provider),
	}
}

// RegisterProvider registers a provider for a specific platform
func (c *Client) RegisterProvider(platform Platform, provider Provider) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.providers[platform] = provider
}

// Send sends a single notification using the appropriate provider
func (c *Client) Send(ctx context.Context, notification *Notification) (*Result, error) {
	c.mu.RLock()
	provider, ok := c.providers[notification.Platform]
	c.mu.RUnlock()

	if !ok {
		return &Result{
			Success:  false,
			Token:    notification.Token,
			Platform: notification.Platform,
			Error:    fmt.Errorf("no provider registered for platform: %s", notification.Platform),
		}, fmt.Errorf("no provider registered for platform: %s", notification.Platform)
	}

	return provider.Send(ctx, notification)
}

// SendBatch sends multiple notifications concurrently
func (c *Client) SendBatch(ctx context.Context, notifications []*Notification) ([]*Result, error) {
	if len(notifications) == 0 {
		return []*Result{}, nil
	}

	// Group notifications by platform
	byPlatform := make(map[Platform][]*Notification)
	for _, notif := range notifications {
		byPlatform[notif.Platform] = append(byPlatform[notif.Platform], notif)
	}

	// Send to each platform concurrently
	results := make([]*Result, 0, len(notifications))
	var mu sync.Mutex
	var wg sync.WaitGroup
	var errs []error

	for platform, platformNotifs := range byPlatform {
		wg.Add(1)
		go func(p Platform, notifs []*Notification) {
			defer wg.Done()

			c.mu.RLock()
			provider, ok := c.providers[p]
			c.mu.RUnlock()

			if !ok {
				mu.Lock()
				for _, n := range notifs {
					results = append(results, &Result{
						Success:  false,
						Token:    n.Token,
						Platform: n.Platform,
						Error:    fmt.Errorf("no provider registered for platform: %s", p),
					})
				}
				errs = append(errs, fmt.Errorf("no provider registered for platform: %s", p))
				mu.Unlock()
				return
			}

			platformResults, err := provider.SendBatch(ctx, notifs)
			mu.Lock()
			results = append(results, platformResults...)
			if err != nil {
				errs = append(errs, err)
			}
			mu.Unlock()
		}(platform, platformNotifs)
	}

	wg.Wait()

	var finalErr error
	if len(errs) > 0 {
		finalErr = fmt.Errorf("encountered %d error(s) during batch send", len(errs))
	}

	return results, finalErr
}

// Close closes all registered providers
func (c *Client) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	var errs []error
	for platform, provider := range c.providers {
		if err := provider.Close(); err != nil {
			errs = append(errs, fmt.Errorf("error closing %s provider: %w", platform, err))
		}
	}

	if len(errs) > 0 {
		return fmt.Errorf("encountered %d error(s) while closing providers", len(errs))
	}

	return nil
}
