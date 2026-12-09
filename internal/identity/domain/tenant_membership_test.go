package domain

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestTenantLifecycle(t *testing.T) {
	tenant, err := NewTenant(uuid.New(), "Acme", "Acme-Inc")
	if err != nil {
		t.Fatalf("NewTenant: %v", err)
	}
	if tenant.Slug() != "acme-inc" {
		t.Fatalf("slug = %q", tenant.Slug())
	}
	if !tenant.IsActive() {
		t.Fatal("new tenant must be active")
	}

	tenant.Suspend()
	if tenant.IsActive() || tenant.Status() != TenantSuspended {
		t.Fatal("tenant must be suspended")
	}
	tenant.Activate()
	if !tenant.IsActive() {
		t.Fatal("tenant must be active again")
	}
}

func TestNewTenantRejectsInvalidSlug(t *testing.T) {
	for _, slug := range []string{"", "A", "with space", "-leading", "trailing-", "sym!bol"} {
		if _, err := NewTenant(uuid.New(), "Acme", slug); err == nil {
			t.Fatalf("slug %q should be rejected", slug)
		}
	}
}

func TestMembershipLifecycle(t *testing.T) {
	membership, err := NewMembership("mem-abc123", "usr-abc123", uuid.New(), RoleOwner)
	if err != nil {
		t.Fatalf("NewMembership: %v", err)
	}
	if !membership.IsActive() {
		t.Fatal("new membership must be active")
	}
	if !membership.Role().CanManage() {
		t.Fatal("owner must be able to manage")
	}

	if err := membership.ChangeRole(RoleMember); err != nil {
		t.Fatalf("ChangeRole: %v", err)
	}
	if membership.Role().CanManage() {
		t.Fatal("member must not be able to manage")
	}

	membership.Deactivate()
	if membership.IsActive() {
		t.Fatal("membership must be inactive")
	}
}

func TestOneTimeToken(t *testing.T) {
	now := time.Now().UTC()
	token, err := NewOneTimeToken("evt-1", "usr-1", "hash", now, time.Hour)
	if err != nil {
		t.Fatalf("NewOneTimeToken: %v", err)
	}
	if !token.IsActive(now) {
		t.Fatal("new token must be active")
	}
	if token.IsActive(now.Add(2 * time.Hour)) {
		t.Fatal("expired token must not be active")
	}

	if err := token.MarkUsed(now); err != nil {
		t.Fatalf("MarkUsed: %v", err)
	}
	if token.IsActive(now) {
		t.Fatal("used token must not be active")
	}
	if err := token.MarkUsed(now); err == nil {
		t.Fatal("second MarkUsed must fail")
	}
}
