package logging

import (
	"context"
	"log/slog"
	"sync"
	"testing"

	"github.com/aws/aws-lambda-go/lambdacontext"
)

// captureHandler is a minimal slog.Handler used to observe calls to WithAttrs.
type captureHandler struct {
	mu           sync.Mutex
	withAttrsLog [][]slog.Attr
}

func (h *captureHandler) Enabled(ctx context.Context, level slog.Level) bool {
	return true
}

func (h *captureHandler) Handle(ctx context.Context, r slog.Record) error {
	// We don't need to capture individual records for these tests.
	return nil
}

func (h *captureHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	h.mu.Lock()
	defer h.mu.Unlock()

	// Copy attrs so later modifications can't affect our log.
	copied := make([]slog.Attr, len(attrs))
	copy(copied, attrs)
	h.withAttrsLog = append(h.withAttrsLog, copied)

	// For testing purposes it's fine to return the same handler instance.
	return h
}

func (h *captureHandler) WithGroup(name string) slog.Handler {
	// Grouping is irrelevant for these tests.
	return h
}

func TestBuildLambdaAttrs(t *testing.T) {
	lc := &lambdacontext.LambdaContext{
		AwsRequestID: "aws-request-id-123",
	}

	// Set globals to predictable values.
	lambdacontext.FunctionName = "my-lambda-func"
	lambdacontext.FunctionVersion = "42"

	attrs := buildLambdaAttrs(lc)

	if len(attrs) != 3 {
		t.Fatalf("len(attrs) = %d, want 3", len(attrs))
	}

	// The helper from logging_apigw_test.go is reused here.
	a0, ok := attrs[0].(slog.Attr)
	if !ok {
		t.Fatalf("attrs[0] type = %T, want slog.Attr", attrs[0])
	}
	a1, ok := attrs[1].(slog.Attr)
	if !ok {
		t.Fatalf("attrs[1] type = %T, want slog.Attr", attrs[1])
	}
	a2, ok := attrs[2].(slog.Attr)
	if !ok {
		t.Fatalf("attrs[2] type = %T, want slog.Attr", attrs[2])
	}

	assertAttr(t, a0.Key, a0.Value.String(), "requestId", "aws-request-id-123")
	assertAttr(t, a1.Key, a1.Value.String(), "functionName", "my-lambda-func")
	assertAttr(t, a2.Key, a2.Value.String(), "functionVersion", "42")
}

func TestWithLambdaContext_NoLambdaContextReturnsBaseLogger(t *testing.T) {
	ctx := context.Background()

	base := logger
	got := WithLambdaContext(ctx)

	if got != base {
		t.Fatalf("WithLambdaContext(ctx without LambdaContext) = %p, want base logger %p", got, base)
	}
}

func TestWithLambdaContext_WithLambdaContextPassesLambdaAttrs(t *testing.T) {
	// Swap in a capture handler so we can see what attrs WithLambdaContext passes
	// to logger.With(...).
	origLogger := logger
	defer func() {
		logger = origLogger
	}()

	h := &captureHandler{}
	logger = slog.New(h)

	lc := &lambdacontext.LambdaContext{
		AwsRequestID: "req-123",
	}
	lambdacontext.FunctionName = "test-func"
	lambdacontext.FunctionVersion = "$LATEST"

	ctx := lambdacontext.NewContext(context.Background(), lc)

	// This should invoke logger.With(buildLambdaAttrs(lc)...),
	// which in turn calls Handler.WithAttrs on our captureHandler.
	_ = WithLambdaContext(ctx)

	h.mu.Lock()
	defer h.mu.Unlock()

	if len(h.withAttrsLog) != 1 {
		t.Fatalf("expected 1 call to WithAttrs, got %d", len(h.withAttrsLog))
	}

	attrs := h.withAttrsLog[0]
	if len(attrs) != 3 {
		t.Fatalf("len(attrs) in WithAttrs = %d, want 3", len(attrs))
	}

	a0 := attrs[0]
	a1 := attrs[1]
	a2 := attrs[2]

	assertAttr(t, a0.Key, a0.Value.String(), "requestId", "req-123")
	assertAttr(t, a1.Key, a1.Value.String(), "functionName", "test-func")
	assertAttr(t, a2.Key, a2.Value.String(), "functionVersion", "$LATEST")
}
