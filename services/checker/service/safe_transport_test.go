package service

import (
	"context"
	"net"
	"net/http"
	"net/netip"
	"testing"
)

func TestIsPublicIP(t *testing.T) {
	tests := []struct {
		name string
		ip   string
		want bool
	}{
		{name: "public IPv4", ip: "1.1.1.1", want: true},
		{name: "public IPv6", ip: "2606:4700:4700::1111", want: true},
		{name: "private 10/8", ip: "10.0.0.1", want: false},
		{name: "private 172.16/12", ip: "172.16.0.1", want: false},
		{name: "private 192.168/16", ip: "192.168.1.1", want: false},
		{name: "loopback IPv4", ip: "127.0.0.1", want: false},
		{name: "link-local IPv4", ip: "169.254.1.1", want: false},
		{name: "shared address space", ip: "100.64.0.1", want: false},
		{name: "multicast IPv4", ip: "224.0.0.1", want: false},
		{name: "unspecified IPv4", ip: "0.0.0.0", want: false},
		{name: "loopback IPv6", ip: "::1", want: false},
		{name: "unique-local IPv6", ip: "fd00::1", want: false},
		{name: "link-local IPv6", ip: "fe80::1", want: false},
		{name: "multicast IPv6", ip: "ff02::1", want: false},
		{name: "IPv4-mapped private IPv6", ip: "::ffff:192.168.1.1", want: false},
		{name: "invalid address", ip: "not-an-ip", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ip, err := netip.ParseAddr(tt.ip)
			if err != nil {
				if tt.want {
					t.Fatalf("ParseAddr(%q): %v", tt.ip, err)
				}
				if isPublicIP(netip.Addr{}) {
					t.Fatal("invalid address should not be public")
				}
				return
			}

			if got := isPublicIP(ip); got != tt.want {
				t.Errorf("isPublicIP(%s) = %t, want %t", ip, got, tt.want)
			}
		})
	}
}

func TestSafeHTTPClientBlocksNonPublicDestination(t *testing.T) {
	client := newSafeHTTPClient()
	transport, ok := client.Transport.(*http.Transport)
	if !ok {
		t.Fatal("client.Transport is not *http.Transport")
	}

	_, err := transport.DialContext(
		context.Background(),
		"tcp",
		net.JoinHostPort("127.0.0.1", "80"),
	)
	if err == nil {
		t.Fatal("DialContext() succeeded for loopback destination; want rejection")
	}
}

func TestSafeHTTPClientRedirectPolicy(t *testing.T) {
	client := newSafeHTTPClient()
	checkRedirect := client.CheckRedirect
	if checkRedirect == nil {
		t.Fatal("CheckRedirect is nil")
	}

	tests := []struct {
		name    string
		url     string
		via     []*http.Request
		wantErr bool
	}{
		{
			name:    "allows HTTP redirect",
			url:     "http://example.com/path",
			wantErr: false,
		},
		{
			name:    "allows HTTPS redirect",
			url:     "https://example.com/path",
			wantErr: false,
		},
		{
			name:    "rejects unsupported scheme",
			url:     "ftp://example.com/file",
			wantErr: true,
		},
		{
			name:    "rejects URL credentials",
			url:     "https://user:pass@example.com/",
			wantErr: true,
		},
		{
			name:    "rejects empty hostname",
			url:     "https:///path",
			wantErr: true,
		},
		{
			name:    "rejects sixth redirect",
			url:     "https://example.com/",
			via:     makeRedirectChain(5),
			wantErr: true,
		},
		{
			name:    "allows fifth redirect",
			url:     "https://example.com/",
			via:     makeRedirectChain(4),
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req, err := http.NewRequest(http.MethodGet, tt.url, nil)
			if err != nil {
				t.Fatalf("NewRequest(%q): %v", tt.url, err)
			}

			err = checkRedirect(req, tt.via)
			if (err != nil) != tt.wantErr {
				t.Errorf("CheckRedirect() error = %v, wantErr %t", err, tt.wantErr)
			}
		})
	}
}

func makeRedirectChain(length int) []*http.Request {
	via := make([]*http.Request, length)
	for i := range via {
		via[i] = &http.Request{}
	}
	return via
}
