// Package observe serves the operational endpoints GET /healthz, GET /readyz and GET /metrics. None of them needs a
// session: orchestrators and scrapers call them without one. /metrics is off unless [metrics] enabled is set and can
// require a bearer token. Nothing exposed here contains message content or personal data.
package observe

import (
	"crypto/subtle"
	"net/http"
	"sync"
	"sync/atomic"

	"cove/backend/internal/mediarouter"
	"cove/backend/internal/rtc"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// Options configure a Server. Nil sources are skipped.
type Options struct {
	// MetricsEnabled switches GET /metrics on; when false it answers 404.
	MetricsEnabled bool
	// MetricsToken, when non-empty, must be presented as "Authorization: Bearer <token>".
	MetricsToken string
	// DBCheck is a trivial database read; readiness fails when it returns an error.
	DBCheck func() error
	// StorageCheck verifies the blob storage is usable; readiness fails when it returns an error.
	StorageCheck func() error
	// ClusterCheck verifies the shared Redis of a cluster; nil on a single server.
	ClusterCheck func() error
	// Connections returns the number of open WebSocket connections.
	Connections func() int
	// MessagesSent returns the number of messages stored since start.
	MessagesSent func() uint64
}

// Server holds the probe state and the metrics registry.
type Server struct {
	opts     Options
	shutting atomic.Bool
	reg      *prometheus.Registry

	mu         sync.RWMutex
	rooms      func() map[string][]string
	rtcStats   func() rtc.Stats
	mediaStats func() mediarouter.Stats
}

// New builds a Server with its own metrics registry (Go runtime and process collectors included).
func New(opts Options) *Server {
	s := &Server{opts: opts, reg: prometheus.NewRegistry()}
	s.reg.MustRegister(collectors.NewGoCollector(), collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}))
	s.reg.MustRegister(&collector{s: s})
	return s
}

// SetRTC wires the WebRTC SFU in after it has been constructed.
func (s *Server) SetRTC(m *rtc.Manager) {
	if m == nil {
		return
	}
	s.mu.Lock()
	s.rooms = m.ActiveRooms
	s.rtcStats = m.Stats
	s.mu.Unlock()
}

// SetMediaRouter wires the encrypted UDP media router in after it has been constructed.
func (s *Server) SetMediaRouter(r *mediarouter.Router) {
	if r == nil {
		return
	}
	s.mu.Lock()
	s.rooms = r.ActiveRooms
	s.mediaStats = r.Stats
	s.mu.Unlock()
}

// SetShuttingDown makes /readyz answer 503 from now on. Call it as soon as shutdown starts, before connections drain.
func (s *Server) SetShuttingDown() { s.shutting.Store(true) }

// Register mounts the three routes on mux.
func (s *Server) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /healthz", s.Healthz)
	mux.HandleFunc("GET /readyz", s.Readyz)
	mux.HandleFunc("GET /metrics", s.Metrics)
}

// Healthz answers 200 while the process runs.
//
// @Summary Liveness probe
// @Tags system
// @Success 200 {string} string "ok"
// @Router /healthz [get]
func (s *Server) Healthz(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write([]byte("ok\n"))
}

// Readyz answers 200 when a database read and a storage check succeed, and 503 during shutdown or when a check fails.
// The body names the failing check but never an error detail.
//
// @Summary Readiness probe
// @Tags system
// @Success 200 {string} string "ready"
// @Failure 503 {string} string "not ready"
// @Router /readyz [get]
func (s *Server) Readyz(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	fail := func(reason string) {
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = w.Write([]byte("not ready: " + reason + "\n"))
	}
	if s.shutting.Load() {
		fail("shutting down")
		return
	}
	if s.opts.DBCheck != nil && s.opts.DBCheck() != nil {
		fail("database")
		return
	}
	if s.opts.StorageCheck != nil && s.opts.StorageCheck() != nil {
		fail("storage")
		return
	}
	if s.opts.ClusterCheck != nil && s.opts.ClusterCheck() != nil {
		fail("redis")
		return
	}
	_, _ = w.Write([]byte("ready\n"))
}

// Metrics serves the Prometheus text format. It answers 404 when metrics are disabled and 401 when a token is
// configured and the request does not carry it.
//
// @Summary Prometheus metrics
// @Tags system
// @Produce plain
// @Success 200 {string} string "Prometheus text format"
// @Failure 401 {string} string "missing or wrong bearer token"
// @Failure 404 {string} string "metrics disabled"
// @Router /metrics [get]
func (s *Server) Metrics(w http.ResponseWriter, r *http.Request) {
	if !s.opts.MetricsEnabled {
		http.NotFound(w, r)
		return
	}
	if tok := s.opts.MetricsToken; tok != "" {
		got := r.Header.Get("Authorization")
		want := "Bearer " + tok
		if subtle.ConstantTimeCompare([]byte(got), []byte(want)) != 1 {
			w.Header().Set("WWW-Authenticate", `Bearer realm="metrics"`)
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
	}
	promhttp.HandlerFor(s.reg, promhttp.HandlerOpts{}).ServeHTTP(w, r)
}

// collector reads the live sources at scrape time, so nothing has to be incremented on the hot paths.
type collector struct{ s *Server }

var (
	descConns    = prometheus.NewDesc("cove_ws_connections", "Open WebSocket connections.", nil, nil)
	descMessages = prometheus.NewDesc("cove_messages_sent_total", "Messages stored since the process started.", nil, nil)
	descRooms    = prometheus.NewDesc("cove_call_rooms", "Active call rooms.", nil, nil)
	descPeople   = prometheus.NewDesc("cove_call_participants", "Participants in active calls.", nil, nil)
	descTracks   = prometheus.NewDesc("cove_sfu_published_tracks", "Tracks published to the SFU.", nil, nil)
	sfuCounters  = map[string]*prometheus.Desc{
		"joins":           prometheus.NewDesc("cove_sfu_joins_total", "Call joins accepted by the SFU.", nil, nil),
		"joins_rejected":  prometheus.NewDesc("cove_sfu_joins_rejected_total", "Call joins rejected (not a member, full, already in a call).", nil, nil),
		"packets_read":    prometheus.NewDesc("cove_sfu_packets_read_total", "RTP packets read from publishers.", nil, nil),
		"packets_relayed": prometheus.NewDesc("cove_sfu_packets_relayed_total", "RTP packets written to subscribers.", nil, nil),
		"bytes_relayed":   prometheus.NewDesc("cove_sfu_bytes_relayed_total", "Payload bytes written to subscribers.", nil, nil),
	}
	descMedia = prometheus.NewDesc("cove_udpmedia_packets_total", "UDP media router packets by outcome.", []string{"outcome"}, nil)
)

// Describe implements prometheus.Collector.
func (c *collector) Describe(ch chan<- *prometheus.Desc) {
	ch <- descConns
	ch <- descMessages
	ch <- descRooms
	ch <- descPeople
	ch <- descTracks
	for _, d := range sfuCounters {
		ch <- d
	}
	ch <- descMedia
}

// Collect implements prometheus.Collector.
func (c *collector) Collect(ch chan<- prometheus.Metric) {
	o := c.s.opts
	if o.Connections != nil {
		ch <- prometheus.MustNewConstMetric(descConns, prometheus.GaugeValue, float64(o.Connections()))
	}
	if o.MessagesSent != nil {
		ch <- prometheus.MustNewConstMetric(descMessages, prometheus.CounterValue, float64(o.MessagesSent()))
	}
	c.s.mu.RLock()
	rooms, rs, ms := c.s.rooms, c.s.rtcStats, c.s.mediaStats
	c.s.mu.RUnlock()
	if rooms != nil {
		r := rooms()
		people := 0
		for _, users := range r {
			people += len(users)
		}
		ch <- prometheus.MustNewConstMetric(descRooms, prometheus.GaugeValue, float64(len(r)))
		ch <- prometheus.MustNewConstMetric(descPeople, prometheus.GaugeValue, float64(people))
	}
	if rs != nil {
		st := rs()
		ch <- prometheus.MustNewConstMetric(descTracks, prometheus.GaugeValue, float64(st.PublishedTracks))
		for name, v := range map[string]uint64{"joins": st.JoinsTotal, "joins_rejected": st.JoinsRejected,
			"packets_read": st.PacketsRead, "packets_relayed": st.PacketsRelayed, "bytes_relayed": st.BytesRelayed} {
			ch <- prometheus.MustNewConstMetric(sfuCounters[name], prometheus.CounterValue, float64(v))
		}
	}
	if ms != nil {
		st := ms()
		for outcome, v := range map[string]uint64{
			"received": st.PacketsIn, "forwarded": st.Forwarded, "dropped_oversize": st.DroppedOversize,
			"dropped_not_cove": st.DroppedNotCove, "dropped_unknown_session": st.DroppedUnknownSession,
			"dropped_auth": st.DroppedAuth, "dropped_rate": st.DroppedRate, "dropped_wrong_addr": st.DroppedWrongAddr,
			"dropped_malformed": st.DroppedMalformed, "nacks_served": st.NacksServed, "resent": st.Resent,
			"read_errors": st.ReadErrors,
		} {
			ch <- prometheus.MustNewConstMetric(descMedia, prometheus.CounterValue, float64(v), outcome)
		}
	}
}
