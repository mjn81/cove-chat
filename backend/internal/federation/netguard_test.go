package federation

import (
	"context"
	"crypto/tls"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"net/url"
	"sync/atomic"
	"testing"
)

func TestBlockedAddress(t *testing.T) {
	cases := []struct {
		ip                        string
		blocked, blockedIfPrivate bool // with the setting off, and on
	}{
		{"93.184.216.34", false, false},
		{"2606:4700::1111", false, false},
		{"10.0.0.5", true, false},
		{"172.16.1.1", true, false},
		{"192.168.1.10", true, false},
		{"100.64.0.1", true, false},
		{"fd12:3456::1", true, false},
		{"::ffff:10.0.0.1", true, false},
		{"127.0.0.1", true, true},
		{"127.8.8.8", true, true},
		{"::1", true, true},
		{"0.0.0.0", true, true},
		{"::", true, true},
		{"169.254.169.254", true, true},
		{"::ffff:127.0.0.1", true, true},
		{"::ffff:169.254.169.254", true, true},
		{"fe80::1", true, true},
		{"224.0.0.1", true, true},
		{"255.255.255.255", true, true},
		{"64:ff9b::7f00:1", true, true},
		{"2002:7f00:1::", true, true},
		{"fd00:ec2::254", true, true},
		{"100.100.100.200", true, true},
	}
	for _, c := range cases {
		ip := netip.MustParseAddr(c.ip)
		if got := blockedAddress(ip, false); got != c.blocked {
			t.Errorf("%s: blocked = %v, want %v", c.ip, got, c.blocked)
		}
		if got := blockedAddress(ip, true); got != c.blockedIfPrivate {
			t.Errorf("%s with private networks: blocked = %v, want %v", c.ip, got, c.blockedIfPrivate)
		}
	}
}

// The client the server really uses refuses this machine, by address and by a name that resolves to it, with and
// without the private-network setting.
func TestClientRefusesLoopback(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewTLSServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { hits.Add(1) }))
	defer srv.Close()
	u, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	for _, allowPrivate := range []bool{false, true} {
		client := newHTTPClient(allowPrivate, Options{})
		for _, target := range []string{srv.URL, "https://localhost:" + u.Port()} {
			res, err := client.Get(target)
			if err == nil {
				_ = res.Body.Close()
			}
			if !errors.Is(err, errBlockedAddress) {
				t.Errorf("GET %s (private=%v): %v, want the address refused", target, allowPrivate, err)
			}
		}
	}
	if hits.Load() != 0 {
		t.Errorf("%d requests reached the server", hits.Load())
	}
}

func TestClientDoesNotFollowRedirects(t *testing.T) {
	var followed atomic.Int32
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/elsewhere" {
			followed.Add(1)
			return
		}
		http.Redirect(w, r, "https://other.example.com/elsewhere", http.StatusFound)
	}))
	defer srv.Close()
	// The test-only dialer, so that the loopback server can be reached at all.
	client := newHTTPClient(false, Options{
		RootCAs: srv.Client().Transport.(*http.Transport).TLSClientConfig.RootCAs,
		Dial: func(ctx context.Context, network, _ string) (net.Conn, error) {
			return (&net.Dialer{}).DialContext(ctx, network, srv.Listener.Addr().String())
		},
	})
	res, err := client.Get("https://example.com/start")
	if err != nil {
		t.Fatal(err)
	}
	_ = res.Body.Close()
	if res.StatusCode != http.StatusFound || followed.Load() != 0 {
		t.Fatalf("status %d, followed %d times", res.StatusCode, followed.Load())
	}
}

func TestClientPresentsConfiguredCertificate(t *testing.T) {
	var presented atomic.Int32
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		presented.Store(int32(len(r.TLS.PeerCertificates)))
	}))
	srv.TLS = &tls.Config{ClientAuth: tls.RequestClientCert}
	srv.StartTLS()
	defer srv.Close()
	own := srv.TLS.Certificates[0] // any certificate will do: this server asks for one but does not verify it
	for want, cert := range map[int32]*tls.Certificate{0: nil, 1: &own} {
		client := newHTTPClient(false, Options{
			ClientCert: cert,
			RootCAs:    srv.Client().Transport.(*http.Transport).TLSClientConfig.RootCAs,
			Dial: func(ctx context.Context, network, _ string) (net.Conn, error) {
				return (&net.Dialer{}).DialContext(ctx, network, srv.Listener.Addr().String())
			},
		})
		res, err := client.Get("https://example.com/")
		if err != nil {
			t.Fatal(err)
		}
		_ = res.Body.Close()
		if presented.Load() != want {
			t.Fatalf("client certificates seen: %d, want %d", presented.Load(), want)
		}
	}
}
