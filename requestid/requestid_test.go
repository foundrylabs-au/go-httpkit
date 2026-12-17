package requestid

import (
	"context"
	"testing"
)

func TestContextRoundTrip(t *testing.T) {
	ctx := WithContext(context.Background(), "request-123")
	if got := FromContext(ctx); got != "request-123" {
		t.Fatalf("FromContext() = %q, want request-123", got)
	}
}

func TestFromContextWithoutRequestID(t *testing.T) {
	if got := FromContext(context.Background()); got != "" {
		t.Fatalf("FromContext() = %q, want empty", got)
	}
}
