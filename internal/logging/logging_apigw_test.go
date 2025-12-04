// file: logging_apigw_test.go
package logging

import (
	"context"
	"log/slog"
	"sync"
	"testing"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambdacontext"
)

// assertAttr is a test helper that compares an actual key/value pair
// (gotKey, gotValue) against an expected key/value pair (wantKey, wantValue)
// and reports a descriptive error on t if they do not match.
func assertAttr(t *testing.T, gotKey string, gotValue string, wantKey string, wantValue string) {
	t.Helper()
	if gotKey != wantKey || gotValue != wantValue {
		t.Errorf("%s = (%q, %q), want (%q, %q)", gotKey, gotKey, gotValue, wantKey, wantValue)
	}
}

// groupToMap converts a slice of slog.Attr (from a group) into a map for easier
// assertions. This avoids brittle ordering assumptions.
func groupToMap(attrs []slog.Attr) map[string]string {
	m := make(map[string]string, len(attrs))
	for _, a := range attrs {
		m[a.Key] = a.Value.String()
	}
	return m
}

// assertEqual is a small helper for string equality in tests.
func assertEqual(t *testing.T, name, got, want string) {
	t.Helper()
	if got != want {
		t.Errorf("%s = %q, want %q", name, got, want)
	}
}

func TestAPIGatewayProxyRequestAttrs(t *testing.T) {
	tests := []struct {
		name  string
		event events.APIGatewayProxyRequest
	}{
		{
			name: "basic request context",
			event: events.APIGatewayProxyRequest{
				RequestContext: events.APIGatewayProxyRequestContext{
					Path:       "/hello",
					Protocol:   "HTTP/1.1",
					HTTPMethod: "GET",
					Identity: events.APIGatewayRequestIdentity{
						SourceIP:  "192.0.2.1",
						UserAgent: "Mozilla/5.0",
					},
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := APIGatewayProxyRequestAttrs(tt.event)

			// group key
			if got.Key != "http" {
				t.Fatalf("group key = %q, want %q", got.Key, "http")
			}
			if got.Value.Kind() != slog.KindGroup {
				t.Fatalf("group kind = %v, want %v", got.Value.Kind(), slog.KindGroup)
			}

			// Use a map instead of relying on fixed ordering.
			groupMap := groupToMap(got.Value.Group())

			assertEqual(t, "http.path", groupMap["path"], "/hello")
			assertEqual(t, "http.protocol", groupMap["protocol"], "HTTP/1.1")
			assertEqual(t, "http.method", groupMap["method"], "GET")
			assertEqual(t, "http.sourceIp", groupMap["sourceIp"], "192.0.2.1")
			assertEqual(t, "http.userAgent", groupMap["userAgent"], "Mozilla/5.0")
		})
	}
}

// recordHandler is a minimal slog.Handler that captures log records so we can
// assert on them in tests.
type recordHandler struct {
	mu      sync.Mutex
	records []slog.Record
}

func (h *recordHandler) Enabled(ctx context.Context, level slog.Level) bool {
	return true
}

func (h *recordHandler) Handle(ctx context.Context, r slog.Record) error {
	h.mu.Lock()
	defer h.mu.Unlock()

	h.records = append(h.records, r.Clone())
	return nil
}

func (h *recordHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	// For these tests we don't need to distinguish handlers with different attrs;
	// returning the same handler is sufficient to capture all records.
	return h
}

func (h *recordHandler) WithGroup(name string) slog.Handler {
	// Grouping behavior is not relevant for these tests.
	return h
}

// findGroupAttr scans a slog.Record for a group attribute by key.
func findGroupAttr(rec slog.Record, key string) *slog.Attr {
	var found *slog.Attr
	rec.Attrs(func(a slog.Attr) bool {
		if a.Key == key {
			tmp := a
			found = &tmp
		}
		return true
	})
	return found
}

func TestLogAPIGatewayProxyRequest_WithLambdaContext(t *testing.T) {
	// Swap out the global logger so we can capture records.
	origLogger := logger
	defer func() { logger = origLogger }()

	h := &recordHandler{}
	logger = slog.New(h)

	// Set up a Lambda context so WithLambdaContext(ctx) returns a logger
	// enriched with Lambda metadata.
	lc := &lambdacontext.LambdaContext{
		AwsRequestID: "req-123",
	}
	lambdacontext.FunctionName = "my-func"
	lambdacontext.FunctionVersion = "$LATEST"

	ctx := lambdacontext.NewContext(context.Background(), lc)

	event := events.APIGatewayProxyRequest{
		RequestContext: events.APIGatewayProxyRequestContext{
			Path:       "/api/things",
			Protocol:   "HTTP/2.0",
			HTTPMethod: "POST",
			Identity: events.APIGatewayRequestIdentity{
				SourceIP:  "203.0.113.5",
				UserAgent: "TestAgent/1.0",
			},
		},
	}
	msg := "handling request"

	LogAPIGatewayProxyRequest(ctx, event, msg)

	h.mu.Lock()
	defer h.mu.Unlock()

	if len(h.records) != 1 {
		t.Fatalf("expected 1 log record, got %d", len(h.records))
	}

	rec := h.records[0]

	if rec.Message != msg {
		t.Fatalf("log message = %q, want %q", rec.Message, msg)
	}
	if rec.Level != slog.LevelInfo {
		t.Fatalf("log level = %v, want %v", rec.Level, slog.LevelInfo)
	}

	httpAttr := findGroupAttr(rec, "http")
	if httpAttr == nil {
		t.Fatalf("expected http group attribute on log record")
	}
	if httpAttr.Value.Kind() != slog.KindGroup {
		t.Fatalf("http attr kind = %v, want %v", httpAttr.Value.Kind(), slog.KindGroup)
	}

	groupMap := groupToMap(httpAttr.Value.Group())
	assertEqual(t, "http.path", groupMap["path"], "/api/things")
	assertEqual(t, "http.protocol", groupMap["protocol"], "HTTP/2.0")
	assertEqual(t, "http.method", groupMap["method"], "POST")
	assertEqual(t, "http.sourceIp", groupMap["sourceIp"], "203.0.113.5")
	assertEqual(t, "http.userAgent", groupMap["userAgent"], "TestAgent/1.0")
}

func TestLogAPIGatewayProxyRequest_WithoutLambdaContext(t *testing.T) {
	origLogger := logger
	defer func() { logger = origLogger }()

	h := &recordHandler{}
	logger = slog.New(h)

	ctx := context.Background()

	event := events.APIGatewayProxyRequest{
		Path:       "/health",
		HTTPMethod: "GET",
		RequestContext: events.APIGatewayProxyRequestContext{
			Path:       "/health",
			Protocol:   "HTTP/1.1",
			HTTPMethod: "GET",
			Identity: events.APIGatewayRequestIdentity{
				SourceIP:  "198.51.100.42",
				UserAgent: "curl/8.0",
			},
		},
	}

	msg := "health check"

	LogAPIGatewayProxyRequest(ctx, event, msg)

	h.mu.Lock()
	defer h.mu.Unlock()

	if len(h.records) != 1 {
		t.Fatalf("expected 1 log record, got %d", len(h.records))
	}

	rec := h.records[0]

	if rec.Message != msg {
		t.Fatalf("log message = %q, want %q", rec.Message, msg)
	}

	httpAttr := findGroupAttr(rec, "http")
	if httpAttr == nil {
		t.Fatalf("expected http group attribute on log record")
	}
	if httpAttr.Value.Kind() != slog.KindGroup {
		t.Fatalf("http attr kind = %v, want %v", httpAttr.Value.Kind(), slog.KindGroup)
	}

	groupMap := groupToMap(httpAttr.Value.Group())
	assertEqual(t, "http.path", groupMap["path"], "/health")
	assertEqual(t, "http.protocol", groupMap["protocol"], "HTTP/1.1")
	assertEqual(t, "http.method", groupMap["method"], "GET")
	assertEqual(t, "http.sourceIp", groupMap["sourceIp"], "198.51.100.42")
	assertEqual(t, "http.userAgent", groupMap["userAgent"], "curl/8.0")
}
