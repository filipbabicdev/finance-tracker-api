package mcpserver

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/filipbabicdev/finance-tracker-api/internal/handler"
	"github.com/gin-gonic/gin"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const testToken = "secret"

func callPing(t *testing.T, transport mcp.Transport) {
	t.Helper()
	ctx := context.Background()

	client := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "0"}, nil)
	session, err := client.Connect(ctx, transport, nil)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer session.Close()

	res, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "ping"})
	if err != nil {
		t.Fatalf("call ping: %v", err)
	}
	if res.IsError {
		t.Fatalf("ping returned a tool error: %+v", res.Content)
	}

	b, err := json.Marshal(res.StructuredContent)
	if err != nil {
		t.Fatalf("marshal result: %v", err)
	}
	var out pingOutput
	if err := json.Unmarshal(b, &out); err != nil {
		t.Fatalf("unmarshal result: %v", err)
	}
	if out.Status != "ok" {
		t.Errorf("expected status %q, got %q", "ok", out.Status)
	}
}

func TestPingInMemory(t *testing.T) {
	serverTransport, clientTransport := mcp.NewInMemoryTransports()
	session, err := New().Connect(context.Background(), serverTransport, nil)
	if err != nil {
		t.Fatalf("server connect: %v", err)
	}
	defer session.Close()

	callPing(t, clientTransport)
}

func newHTTPServer(t *testing.T) *httptest.Server {
	t.Helper()
	gin.SetMode(gin.TestMode)
	r := gin.New()
	handler.SetupMCPRoute(r.Group("/", handler.BearerAuth(testToken)), Handler(New()))
	srv := httptest.NewServer(r)
	t.Cleanup(srv.Close)
	return srv
}

type bearerTransport struct{ token string }

func (b bearerTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	req = req.Clone(req.Context())
	req.Header.Set("Authorization", "Bearer "+b.token)
	return http.DefaultTransport.RoundTrip(req)
}

func TestPingOverHTTP(t *testing.T) {
	srv := newHTTPServer(t)
	callPing(t, &mcp.StreamableClientTransport{
		Endpoint:   srv.URL + "/mcp",
		HTTPClient: &http.Client{Transport: bearerTransport{testToken}},
	})
}

func TestMCPRequiresToken(t *testing.T) {
	srv := newHTTPServer(t)
	res, err := http.Post(srv.URL+"/mcp", "application/json", nil)
	if err != nil {
		t.Fatalf("post: %v", err)
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", res.StatusCode)
	}
}
