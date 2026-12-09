package worker

import (
	"net/url"
	"testing"
)

func TestBuildActionURL(t *testing.T) {
	got, err := buildActionURL("https://attendance.example", "/verify-email", "token +/=")
	if err != nil {
		t.Fatalf("buildActionURL: %v", err)
	}

	parsed, err := url.Parse(got)
	if err != nil {
		t.Fatalf("parse action URL: %v", err)
	}
	if parsed.Scheme != "https" || parsed.Host != "attendance.example" ||
		parsed.Path != "/verify-email" || parsed.Query().Get("token") != "token +/=" {
		t.Fatalf("unexpected action URL: %q", got)
	}
}

func TestBuildActionURLRejectsUnsafeFrontendURLs(t *testing.T) {
	tests := []struct {
		name    string
		baseURL string
		path    string
	}{
		{name: "invalid base URL", baseURL: "javascript:alert(1)", path: "/verify-email"},
		{name: "host-relative path", baseURL: "https://attendance.example", path: "//attacker.example"},
		{name: "query in configured path", baseURL: "https://attendance.example", path: "/verify-email?next=elsewhere"},
		{name: "fragment in configured path", baseURL: "https://attendance.example", path: "/verify-email#fragment"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, err := buildActionURL(test.baseURL, test.path, "token"); err == nil {
				t.Fatal("buildActionURL succeeded for invalid frontend URL")
			}
		})
	}
}
