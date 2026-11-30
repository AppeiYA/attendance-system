package tenant

import (
	"context"
	"testing"

	"github.com/google/uuid"
)

func TestWithTenant(t *testing.T) {
	id := uuid.New()
	ctx := WithTenant(context.Background(), id)
	got, ok := FromContext(ctx)
	if !ok || got != id {
		t.Fatalf("FromContext = (%v, %v), want (%v, true)", got, ok, id)
	}
}

func TestFromContext_NilUUIDIsNoTenant(t *testing.T) {
	ctx := WithTenant(context.Background(), uuid.Nil)
	if _, ok := FromContext(ctx); ok {
		t.Fatal("uuid.Nil must never count as a tenant")
	}
	if _, ok := FromContext(context.Background()); ok {
		t.Fatal("a context without a tenant must report no tenant")
	}
}
