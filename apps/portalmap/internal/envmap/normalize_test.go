package envmap

import (
	"errors"
	"testing"
)

func TestNormalizePackageName(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    string
		wantErr bool
	}{
		{name: "scoped", input: "@portal/web", want: "PORTAL_WEB"},
		{name: "dash and dots", input: "portal.web-api", want: "PORTAL_WEB_API"},
		{name: "collapse separators", input: "a---b///c", want: "A_B_C"},
		{name: "invalid", input: "___", wantErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := NormalizePackageName(tc.input)
			if tc.wantErr {
				if err == nil {
					t.Fatal("expected error")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("expected %q, got %q", tc.want, got)
			}
		})
	}
}

func TestBuildNormalizedMapCollision(t *testing.T) {
	_, err := BuildNormalizedMap([]string{"@portal/web", "portal-web"})
	if err == nil {
		t.Fatal("expected collision error")
	}

	var collision *CollisionError
	if !errors.As(err, &collision) {
		t.Fatalf("expected CollisionError, got %T", err)
	}
	if collision.Token != "PORTAL_WEB" {
		t.Fatalf("expected token PORTAL_WEB, got %q", collision.Token)
	}
}
