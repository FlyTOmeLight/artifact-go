// Package storagev1 provides the storage HTTP client.
package storagev1

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/FlyTOmeLight/server-go/constants"
	"resty.dev/v3"

	"github.com/FlyTOmeLight/artifact-go/sdk/go/internal/transport"
)

// ClientConfig configures the shared HTTP transport, without request credentials.
type ClientConfig struct {
	Endpoint string

	// Timeout is the request timeout; zero uses 30 seconds.
	Timeout time.Duration
}

// Client is safe for concurrent calls. Credentials belong to each request context.
type Client struct{ transport *resty.Client }

func NewClient(config ClientConfig) (*Client, error) {
	if config.Timeout < 0 {
		return nil, errors.New("storage SDK timeout must not be negative")
	}
	client, err := transport.New(config.Endpoint, config.Timeout)
	if err != nil {
		return nil, err
	}
	return &Client{transport: client}, nil
}

func (c *Client) Close() error {
	if c.transport == nil {
		return nil
	}
	return c.transport.Close()
}

// RequestIdentity carries this call's credential, selected scope, and correlation ID.
// Management calls need only the service credential; file calls use a verified user scope.
// The receiving service verifies the credential; the SDK does not authenticate it.
type RequestIdentity struct {
	BearerToken    string
	Session        string
	CSRFToken      string
	Origin         string
	TenantID       string
	ProjectID      string
	ResourceUserID *string
	RequestID      string
}

type identityKey struct{}

// WithRequestIdentity snapshots credentials for one call without changing the client.
// Session, CSRFToken and Origin carry the original call's browser credentials.
func WithRequestIdentity(ctx context.Context, identity RequestIdentity) context.Context {
	if identity.ResourceUserID != nil {
		user := *identity.ResourceUserID
		identity.ResourceUserID = &user
	}
	return context.WithValue(ctx, identityKey{}, identity)
}

func (c *Client) request(ctx context.Context) *resty.Request {
	req := c.transport.R().SetContext(ctx).SetHeader("Accept", "application/json")
	if identity, ok := ctx.Value(identityKey{}).(RequestIdentity); ok {
		if identity.Session != "" {
			req.SetCookies([]*http.Cookie{{Name: "forge_session", Value: identity.Session}})
		}
		if identity.CSRFToken != "" {
			req.SetHeader("X-CSRF-Token", identity.CSRFToken)
		}
		if identity.Origin != "" {
			req.SetHeader("Origin", identity.Origin)
		}
		if identity.BearerToken != "" {
			req.SetAuthToken(identity.BearerToken)
		}
		if identity.TenantID != "" {
			req.SetHeader(constants.HeaderTenantID, identity.TenantID)
		}
		if identity.ProjectID != "" {
			req.SetHeader(constants.HeaderProjectID, identity.ProjectID)
		}
		if identity.ResourceUserID != nil {
			req.SetHeader("X-Resource-User-ID", *identity.ResourceUserID)
		}
		if identity.RequestID != "" {
			req.SetHeader("X-Request-ID", identity.RequestID)
		}
	}
	return req
}
