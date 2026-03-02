package config

import "testing"

func TestParseSuffix(t *testing.T) {
	tests := []struct {
		name    string
		raw     string
		want    int
		wantErr bool
	}{
		{name: "zero", raw: "0", want: 0},
		{name: "leading zero", raw: "00", want: 0},
		{name: "max", raw: "99", want: 99},
		{name: "negative", raw: "-1", wantErr: true},
		{name: "over max", raw: "100", wantErr: true},
		{name: "non integer", raw: "abc", wantErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ParseSuffix(tc.raw)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error for %q", tc.raw)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("expected %d, got %d", tc.want, got)
			}
		})
	}
}
