package main

import (
	"strings"
	"testing"
)

func TestWithAppRole(t *testing.T) {
	dsn, err := withAppRole("host=localhost dbname=attendance", "attendance_app")
	if err != nil {
		t.Fatalf("withAppRole: %v", err)
	}
	if !strings.HasSuffix(dsn, "options='-c app.role=attendance_app'") {
		t.Fatalf("DSN = %q, want app.role startup option", dsn)
	}
}

func TestWithAppRoleRejectsInvalidRole(t *testing.T) {
	for _, role := range []string{"", "Attendance_App", "role-name", "role name", strings.Repeat("a", 64)} {
		t.Run(role, func(t *testing.T) {
			if _, err := withAppRole("host=localhost", role); err == nil {
				t.Fatalf("withAppRole accepted invalid role %q", role)
			}
		})
	}
}
