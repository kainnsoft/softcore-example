package unleash

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/Unleash/unleash-client-go/v4"
	"github.com/Unleash/unleash-client-go/v4/api"
)

const defaultReadyTimeout = 10 * time.Second

type Client struct {
	unleashClient *unleash.Client
	options       option
}

func New(
	ctx context.Context,
	opts ...Option,
) (*Client, error) {
	if opts == nil {
		return nil, errors.New("missing required options")
	}

	client := &Client{
		options: option{
			readyTimeout: defaultReadyTimeout,
			listener:     &unleash.NoopListener{},
		},
	}

	for _, opt := range opts {
		opt(&client.options)
	}

	if client.options.token != "" {
		client.options.customHeaders = http.Header{"Authorization": {client.options.token}}
	}

	unleashClient, err := unleash.NewClient(
		unleash.WithListener(client.options.listener),
		unleash.WithAppName(client.options.appName),
		unleash.WithUrl(client.options.url),
		unleash.WithCustomHeaders(client.options.customHeaders),
	)
	if err != nil {
		return nil, fmt.Errorf("unleash.NewClient: %w", err)
	}

	client.unleashClient = unleashClient

	if err = client.waitForReady(ctx); err != nil {
		return nil, fmt.Errorf("unleash.waitForReady: %w", err)
	}

	return client, nil
}

func (c *Client) IsEnabled(feature string) bool {
	return c.unleashClient.IsEnabled(feature)
}

func (c *Client) GetVariant(feature string) *api.Variant {
	return c.unleashClient.GetVariant(feature)
}

func (c *Client) Close() error {
	if err := c.unleashClient.Close(); err != nil {
		return fmt.Errorf("close unleash conn: %w", err)
	}

	return nil
}

func (c *Client) waitForReady(ctx context.Context) error {
	timeoutChan := time.After(c.options.readyTimeout)

	readyChan := c.unleashClient.Ready()

	select {
	case <-ctx.Done():
		return fmt.Errorf("context canceled: %w", ctx.Err())
	case <-timeoutChan:
		return fmt.Errorf("timeout while waiting for unleash client to be ready")
	case <-readyChan:
		return nil
	}
}
