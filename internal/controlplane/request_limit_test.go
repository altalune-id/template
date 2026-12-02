package controlplane

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"connectrpc.com/connect"

	blogv1 "altalune.id/template/gen/go/blog/v1"
	blogv1connect "altalune.id/template/gen/go/blog/v1/blogv1connect"
	"altalune.id/template/internal/apikey"
	"altalune.id/template/internal/apperror"
	"altalune.id/template/internal/platform"
	"altalune.id/template/internal/platform/authn"
	"altalune.id/template/internal/platform/tokens"
	"altalune.id/template/internal/testutil/fakes"
)

// TestServer_HandlerOptions_CapsDecompressedBody proves an anonymous gzip body that inflates past the limit is refused before auth runs.
func TestServer_HandlerOptions_CapsDecompressedBody(t *testing.T) {
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	s := &Server{
		Kernel: &platform.Kernel{Log: log, Reporter: apperror.NewReporter(log, false)},
		Authn:  authn.Chain{apikey.NewAuthenticator(fakes.NewAPIKey(), nil, apikey.Scheme{}, fakes.NewMembers()), tokens.NewAuthenticator(alwaysOKVerifier{}, authn.Scheme{Prefix: apikey.DefaultPrefix})},
	}

	const procedure = blogv1connect.BlogServiceDeletePostProcedure
	handler := connect.NewUnaryHandlerSimple(
		procedure,
		func(_ context.Context, _ *blogv1.DeletePostRequest) (*blogv1.DeletePostResponse, error) {
			return &blogv1.DeletePostResponse{}, nil
		},
		s.handlerOptions()...,
	)
	mux := http.NewServeMux()
	mux.Handle(procedure, handler)
	ts := httptest.NewServer(mux)
	t.Cleanup(ts.Close)

	client := connect.NewClient[blogv1.DeletePostRequest, blogv1.DeletePostResponse](http.DefaultClient, ts.URL+procedure, connect.WithSendGzip())

	t.Run("over-limit gzip body is refused", func(t *testing.T) {
		_, err := client.CallUnary(t.Context(), connect.NewRequest(&blogv1.DeletePostRequest{PostId: strings.Repeat("a", 8<<20)}))
		if connect.CodeOf(err) != connect.CodeResourceExhausted {
			t.Fatalf("code = %v, want %v (err: %v)", connect.CodeOf(err), connect.CodeResourceExhausted, err)
		}
	})

	t.Run("normal body reaches auth", func(t *testing.T) {
		_, err := client.CallUnary(t.Context(), connect.NewRequest(&blogv1.DeletePostRequest{PostId: "x"}))
		if connect.CodeOf(err) != connect.CodeUnauthenticated {
			t.Fatalf("code = %v, want %v (err: %v)", connect.CodeOf(err), connect.CodeUnauthenticated, err)
		}
	})
}
