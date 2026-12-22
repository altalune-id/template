package boot

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestWebhookHTTPClient_OtelDisabled(t *testing.T) {
	c := webhookHTTPClient()
	require.NotContains(t, fmt.Sprintf("%T", c.Transport), "otelhttp", "webhook dispatch client must not wrap otelhttp: url.full would leak the endpoint URL, including any query-string token, into traces")
	require.Equal(t, webhookTimeout, c.Timeout, "the dispatch client must bound each delivery by webhookTimeout")
}
