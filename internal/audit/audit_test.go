package audit

import (
	"context"
	"net"
	"testing"
)

func TestWithRemoteAddress(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want string
	}{
		{"ipv4 with port", "192.0.2.10:4321", "192.0.2.10"},
		{"ipv6 with port", "[2001:db8::1]:4321", "2001:db8::1"},
		{"invalid address", "not-an-ip:4321", ""},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := RemoteAddress(WithRemoteAddress(context.Background(), test.raw))
			if got != test.want {
				t.Fatalf("RemoteAddress() = %q, want %q", got, test.want)
			}
			if got != "" && net.ParseIP(got) == nil {
				t.Fatalf("RemoteAddress() = %q, want a valid IP", got)
			}
		})
	}
}
