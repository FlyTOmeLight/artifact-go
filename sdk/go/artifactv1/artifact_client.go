package artifactv1

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/FlyTOmeLight/server-go/constants"
	"resty.dev/v3"

	"github.com/FlyTOmeLight/artifact-go/sdk/go/internal/transport"
)

type ClientConfig struct {
	Endpoint string

	// Timeout is the request timeout; zero uses 30 seconds.
	Timeout time.Duration
}

// Client is safe for concurrent calls. Identity belongs to each request context.
type Client struct{ transport *resty.Client }

func NewClient(config ClientConfig) (*Client, error) {
	if config.Timeout < 0 {
		return nil, errors.New("artifact SDK timeout must not be negative")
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
		if identity.ProjectID != nil && *identity.ProjectID != "" {
			req.SetHeader(constants.HeaderProjectID, *identity.ProjectID)
		}
		if identity.PropagatedUserID != "" {
			req.SetHeader(constants.HeaderImpersonateTenantID, identity.TenantID)
			req.SetHeader(constants.HeaderImpersonateUserID, identity.PropagatedUserID)
			if identity.ProjectID != nil {
				req.SetHeader(constants.HeaderImpersonateProjectID, *identity.ProjectID)
			}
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
