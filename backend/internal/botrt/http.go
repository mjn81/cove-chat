package botrt

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"syscall"
	"time"
	"unicode/utf8"

	"cove/backend/internal/botpkg"
	"cove/backend/internal/config"
)

// Fixed limits of http_fetch. The ones a server owner may tune (timeout, body sizes) are in bots.uploads and arrive as
// fetchLimits.
const (
	maxFetchRedirects = 3
	maxFetchHeaders   = 30
	// dialTimeout and tlsTimeout bound connecting; they are short on purpose, the overall timeout is the tunable one.
	dialTimeout = 10 * time.Second
	tlsTimeout  = 10 * time.Second
)

// fetchLimits are the owner-tunable limits of one http_fetch (bots.uploads.fetch_timeout_sec,
// max_fetch_response_mb, max_fetch_request_mb).
type fetchLimits struct {
	Timeout     time.Duration
	MaxResponse int
	MaxRequest  int
}

// fetchLimitsOf reads the limits from the uploads policy.
func fetchLimitsOf(pol config.BotUploadsConfig) fetchLimits {
	return fetchLimits{
		Timeout:     time.Duration(pol.FetchTimeoutSec) * time.Second,
		MaxResponse: pol.MaxFetchResponseMB << 20,
		MaxRequest:  pol.MaxFetchRequestMB << 20,
	}
}

// Errors of the fetch guard. A refused request never reaches the network.
var (
	errHostNotAllowed = errors.New("host is not on this bot's network.allow list")
	errNotHTTPS       = errors.New("only https addresses are allowed")
	errBlockedAddress = errors.New("the address is private, loopback or link-local")
	errBadPort        = errors.New("only port 443 is allowed")
)

// blockedPrefixes are address ranges a bot must never reach, on top of what netip classifies (loopback, private,
// link-local, multicast, unspecified).
var blockedPrefixes = []netip.Prefix{
	netip.MustParsePrefix("100.64.0.0/10"),   // carrier-grade NAT
	netip.MustParsePrefix("192.0.0.0/24"),    // IETF protocol assignments
	netip.MustParsePrefix("192.0.2.0/24"),    // documentation
	netip.MustParsePrefix("198.18.0.0/15"),   // benchmarking
	netip.MustParsePrefix("198.51.100.0/24"), // documentation
	netip.MustParsePrefix("203.0.113.0/24"),  // documentation
	netip.MustParsePrefix("240.0.0.0/4"),     // reserved
	netip.MustParsePrefix("64:ff9b::/96"),    // NAT64: embeds an IPv4 address we cannot vet here
	netip.MustParsePrefix("2002::/16"),       // 6to4
	netip.MustParsePrefix("2001:db8::/32"),   // documentation
}

// BlockedIP reports whether a bot may not connect to ip.
func BlockedIP(ip netip.Addr) bool {
	ip = ip.Unmap()
	if !ip.IsValid() || ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() ||
		ip.IsInterfaceLocalMulticast() || ip.IsMulticast() || ip.IsUnspecified() {
		return true
	}
	for _, p := range blockedPrefixes {
		if p.Contains(ip) {
			return true
		}
	}
	return false
}

// guardControl runs for every connection attempt, after DNS, with the very address about to be dialed. Checking here
// (and not before resolving) is what defeats DNS rebinding: a name that answers with a public address first and a
// private one second is refused on the second.
func guardControl(_, address string, _ syscall.RawConn) error {
	host, _, err := net.SplitHostPort(address)
	if err != nil {
		return errBlockedAddress
	}
	ip, err := netip.ParseAddr(host)
	if err != nil || BlockedIP(ip) {
		return errBlockedAddress
	}
	return nil
}

// newGuardedTransport is the transport of every bot request: no proxy, no keep-alive, every connection vetted by
// guardControl.
func newGuardedTransport() *http.Transport {
	d := &net.Dialer{Timeout: dialTimeout, Control: guardControl}
	return &http.Transport{
		Proxy:               nil,
		DialContext:         d.DialContext,
		TLSHandshakeTimeout: tlsTimeout,
		// No separate header timeout: the request context carries the whole fetch timeout, which an AI service
		// that thinks for a minute before it answers needs.
		DisableKeepAlives: true,
		ForceAttemptHTTP2: true,
	}
}

// fetchRequest is the request of http_fetch.
type fetchRequest struct {
	URL     string            `json:"url"`
	Method  string            `json:"method"`
	Headers map[string]string `json:"headers"`
	Body    string            `json:"body"`
	// TimeoutMS is optional and capped at bots.uploads.fetch_timeout_sec and at what is left of the event.
	TimeoutMS int `json:"timeout_ms"`
	// MaxBytes is optional: it caps the answer below the server limit, so a bot with little memory can read a big
	// file in parts (together with a Range header). A bigger answer comes back cut, with truncated set.
	MaxBytes int `json:"max_bytes"`
}

// fetchResponse is what http_fetch returns.
type fetchResponse struct {
	Status        int               `json:"status"`
	Headers       map[string]string `json:"headers"`
	Body          string            `json:"body"`
	BodyBase64    string            `json:"body_base64,omitempty"`
	Truncated     bool              `json:"truncated"`
	FinalURL      string            `json:"url"`
	ContentLength int64             `json:"content_length"`
}

var forbiddenRequestHeaders = map[string]bool{
	"host": true, "connection": true, "content-length": true, "transfer-encoding": true, "upgrade": true,
	"te": true, "trailer": true, "expect": true, "keep-alive": true, "proxy-authorization": true, "proxy-connection": true,
}

// checkURL applies the policy to one URL: https, no credentials, a host name (not an IP address) on the allow list,
// port 443.
func checkURL(raw string, allow []string) (*url.URL, error) {
	u, err := url.Parse(raw)
	if err != nil || u.Opaque != "" {
		return nil, errors.New("the url is not valid")
	}
	if u.Scheme != "https" {
		return nil, errNotHTTPS
	}
	if u.User != nil || u.Hostname() == "" {
		return nil, errors.New("the url must not carry credentials and needs a host")
	}
	host := strings.ToLower(strings.TrimSuffix(u.Hostname(), "."))
	if _, err := netip.ParseAddr(host); err == nil {
		return nil, errHostNotAllowed // IP addresses are never on a list
	}
	if !botpkg.HostAllowed(allow, host) {
		return nil, errHostNotAllowed
	}
	if p := u.Port(); p != "" && p != "443" {
		return nil, errBadPort
	}
	return u, nil
}

// doFetch runs one policy-checked request and reads a size-capped response.
func doFetch(ctx context.Context, client *http.Client, allow []string, botName string, lim fetchLimits, req fetchRequest) (*fetchResponse, error) {
	u, err := checkURL(req.URL, allow)
	if err != nil {
		return nil, err
	}
	method := strings.ToUpper(req.Method)
	if method == "" {
		method = http.MethodGet
	}
	switch method {
	case http.MethodGet, http.MethodHead, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
	default:
		return nil, fmt.Errorf("method %s is not allowed", method)
	}
	if len(req.Body) > lim.MaxRequest {
		return nil, errors.New("the request body is too large")
	}
	if len(req.Headers) > maxFetchHeaders {
		return nil, errors.New("too many headers")
	}
	timeout := lim.Timeout
	if req.TimeoutMS > 0 {
		timeout = min(timeout, time.Duration(req.TimeoutMS)*time.Millisecond)
	}
	maxBody := lim.MaxResponse
	if req.MaxBytes > 0 {
		maxBody = min(maxBody, req.MaxBytes)
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	var body io.Reader
	if req.Body != "" {
		body = strings.NewReader(req.Body)
	}
	hr, err := http.NewRequestWithContext(ctx, method, u.String(), body)
	if err != nil {
		return nil, errors.New("the request is not valid")
	}
	for k, v := range req.Headers {
		if forbiddenRequestHeaders[strings.ToLower(k)] || strings.ContainsAny(k+v, "\r\n") {
			return nil, fmt.Errorf("header %q is not allowed", k)
		}
		hr.Header.Set(k, v)
	}
	if hr.Header.Get("User-Agent") == "" {
		hr.Header.Set("User-Agent", "Cove-Bot/1 ("+botName+")")
	}
	// A copy of the client so the redirect policy can use this bot's allow list.
	c := *client
	c.Timeout = timeout
	c.CheckRedirect = func(r *http.Request, via []*http.Request) error {
		if len(via) > maxFetchRedirects {
			return errors.New("too many redirects")
		}
		if _, err := checkURL(r.URL.String(), allow); err != nil {
			return fmt.Errorf("redirect refused: %w", err)
		}
		return nil
	}
	resp, err := c.Do(hr)
	if err != nil {
		return nil, simplifyNetErr(err)
	}
	defer func() { _ = resp.Body.Close() }()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, int64(maxBody)+1))
	if err != nil && ctx.Err() == nil && len(raw) == 0 {
		return nil, simplifyNetErr(err)
	}
	out := &fetchResponse{Status: resp.StatusCode, Headers: map[string]string{}, FinalURL: resp.Request.URL.String(), ContentLength: resp.ContentLength}
	if len(raw) > maxBody {
		raw, out.Truncated = raw[:maxBody], true
	}
	for k, v := range resp.Header {
		if len(v) > 0 {
			out.Headers[strings.ToLower(k)] = v[0]
		}
	}
	if utf8.Valid(raw) {
		out.Body = string(raw)
	} else {
		out.BodyBase64 = encodeBase64(raw)
	}
	return out, nil
}

// simplifyNetErr keeps what a bot may learn about a failure to the reason, never the resolved address.
func simplifyNetErr(err error) error {
	switch {
	case errors.Is(err, errBlockedAddress):
		return errBlockedAddress
	case errors.Is(err, context.DeadlineExceeded):
		return errors.New("the request timed out")
	case errors.Is(err, errHostNotAllowed), errors.Is(err, errNotHTTPS), errors.Is(err, errBadPort):
		return err
	}
	var ue *url.Error
	if errors.As(err, &ue) && strings.Contains(ue.Error(), "redirect refused") {
		return errors.New("a redirect led somewhere that is not allowed")
	}
	if strings.Contains(err.Error(), errBlockedAddress.Error()) {
		return errBlockedAddress
	}
	return errors.New("the request failed")
}
