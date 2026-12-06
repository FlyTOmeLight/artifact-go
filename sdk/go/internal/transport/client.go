package transport

import (
	"errors"
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/FlyTOmeLight/server-go/constants"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
	"resty.dev/v3"
)

// Match the body budget of server-go's sdk.DecodeError.
const maxErrorResponseBytes = 64 << 10

// New creates the shared SDK transport. The framework SDK does not expose
// cookie or redirect policy, which must be set before using request credentials.
func New(endpoint string, timeout time.Duration) (*resty.Client, error) {
	parsed, err := url.Parse(endpoint)
	if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return nil, errors.New("SDK endpoint must be an absolute HTTP or HTTPS URL")
	}
	if timeout == 0 {
		timeout = 30 * time.Second
	}
	client := resty.New().SetBaseURL(endpoint).SetCookieJar(nil)
	httpClient := client.Client()
	httpClient.Timeout = timeout
	httpClient.CheckRedirect = func(*http.Request, []*http.Request) error {
		return errors.New("SDK refuses HTTP redirects")
	}
	client.OnClose(httpClient.CloseIdleConnections)
	client.SetResponseMiddlewares(
		limitErrorResponse,
		resty.MiddlewareResponseAutoParse,
		resty.MiddlewareResponseSaveToFile,
	)
	client.AddRequestMiddleware(func(_ *resty.Client, req *resty.Request) error {
		ctx := req.Context()
		if id, ok := ctx.Value(constants.KeyRequestID).(string); ok && id != "" {
			if _, explicit := req.Header[http.CanonicalHeaderKey(constants.HeaderRequestID)]; !explicit {
				req.SetHeader(constants.HeaderRequestID, id)
			}
		}
		propagator := otel.GetTextMapPropagator()
		if len(propagator.Fields()) == 0 {
			propagator = propagation.TraceContext{}
		}
		propagator.Inject(ctx, propagation.HeaderCarrier(req.Header))
		return nil
	})
	return client, nil
}

// Resty installs decompression before this middleware and parses the body after it.
// Keep the HTTP status and headers available to sdk.Complete when the body is oversized.
func limitErrorResponse(_ *resty.Client, response *resty.Response) error {
	if response.IsStatusFailure() && response.Body != nil {
		response.Body = struct {
			io.Reader
			io.Closer
		}{Reader: io.LimitReader(response.Body, maxErrorResponseBytes), Closer: response.Body}
	}
	return nil
}
