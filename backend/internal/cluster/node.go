package cluster

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"cove/backend/internal/logger"

	"github.com/redis/go-redis/v9"
	"github.com/redis/go-redis/v9/maintnotifications"
)

// Options configures a Node.
type Options struct {
	// URL is a redis:// or rediss:// URL. It may carry a password and is never logged.
	URL string
	// NodeID names this node among the others; default the host name.
	NodeID string
	// Secret is shared by all nodes; the bus key and the key namespace are derived from it.
	Secret []byte

	// PingInterval is how often Redis is checked (default 1s).
	PingInterval time.Duration
	// TTL is how long presence, node registration and leases last without renewal (default 15s).
	TTL time.Duration
}

// Node is one server's connection to the cluster. It implements Bus over Redis publish/subscribe and offers the
// shared keys and leases the rest of the server needs.
type Node struct {
	id       string
	instance string
	rdb      *redis.Client
	seal     *sealer
	prefix   string
	nameKey  []byte
	ttl      time.Duration
	ping     time.Duration

	out chan outbound

	mu          sync.RWMutex
	handlers    map[string]func(Message)
	onReconnect []func()

	subscribed atomic.Bool
	pingOK     atomic.Bool
	// wasDown is set when the connection was lost and cleared when the reconnect callbacks have run.
	wasDown    atomic.Bool
	pubsubMu   sync.Mutex
	pubsub     *redis.PubSub
	lastNotice sync.Map // log message -> time, to say things once per interval

	ctx    context.Context
	cancel context.CancelFunc
	wg     sync.WaitGroup
	sendWG sync.WaitGroup
	closed atomic.Bool
}

var _ Bus = (*Node)(nil)

type outbound struct {
	channel string
	body    []byte
	done    chan struct{} // set for a flush marker
}

type frame struct {
	Topic string `json:"t"`
	From  string `json:"f"`
	Data  []byte `json:"d"`
}

type silentLogger struct{}

func (silentLogger) Printf(context.Context, string, ...interface{}) {}

// ValidateURL checks a Redis URL without connecting. The error never repeats the URL.
func ValidateURL(url string) error {
	if _, err := redis.ParseURL(url); err != nil {
		return errors.New("cluster.redis_url is not a valid redis:// or rediss:// URL")
	}
	return nil
}

// DefaultNodeID is the host name.
func DefaultNodeID() string {
	h, err := os.Hostname()
	if err != nil || h == "" {
		return "node"
	}
	return h
}

// Connect connects to Redis, subscribes to the bus and starts the health checks. It fails when Redis cannot be reached
// before ctx ends; later outages are survived and reported by Healthy.
func Connect(ctx context.Context, o Options) (*Node, error) {
	opts, err := redis.ParseURL(o.URL)
	if err != nil {
		return nil, errors.New("cluster: redis_url is not a valid redis:// or rediss:// URL")
	}
	if o.NodeID == "" {
		o.NodeID = DefaultNodeID()
	}
	if strings.ContainsAny(o.NodeID, "| \t\r\n") {
		return nil, errors.New("cluster: node_id cannot contain spaces or '|'")
	}
	if o.PingInterval <= 0 {
		o.PingInterval = time.Second
	}
	if o.TTL <= 0 {
		o.TTL = 15 * time.Second
	}
	s, err := newSealer(o.Secret)
	if err != nil {
		return nil, err
	}
	ns, err := derive(o.Secret, nil, namespaceInfo)
	if err != nil {
		return nil, err
	}
	nameKey, err := derive(o.Secret, nil, keysInfo)
	if err != nil {
		return nil, err
	}
	inst := make([]byte, 8)
	if _, err := rand.Read(inst); err != nil {
		return nil, err
	}

	redis.SetLogger(silentLogger{}) // its messages can include addresses; our own health checks report outages
	opts.DialTimeout = 2 * time.Second
	opts.ReadTimeout = 2 * time.Second
	opts.WriteTimeout = 2 * time.Second
	opts.DisableIdentity = true
	opts.MaintNotificationsConfig = &maintnotifications.Config{Mode: maintnotifications.ModeDisabled}
	// A retried PUBLISH can deliver twice, and callers already treat a failure as "Redis is unavailable".
	opts.MaxRetries = -1

	n := &Node{
		id:       o.NodeID,
		instance: hex.EncodeToString(inst),
		rdb:      redis.NewClient(opts),
		seal:     s,
		// The namespace comes from the shared secret, so two installations on one Redis never mix.
		prefix:   "cove:" + hex.EncodeToString(ns[:6]) + ":",
		nameKey:  nameKey,
		ttl:      o.TTL,
		ping:     o.PingInterval,
		out:      make(chan outbound, busQueue),
		handlers: map[string]func(Message){},
	}
	n.ctx, n.cancel = context.WithCancel(context.Background())

	for {
		ps, err := n.subscribe(ctx)
		if err == nil {
			n.pubsub = ps
			break
		}
		n.notice("cluster: waiting for Redis")
		select {
		case <-ctx.Done():
			n.cancel()
			_ = n.rdb.Close()
			return nil, errors.New("cluster: Redis cannot be reached (check cluster.redis_url or COVE_REDIS_URL)")
		case <-time.After(n.ping):
		}
	}
	n.pingOK.Store(true)
	n.subscribed.Store(true)

	n.wg.Add(2)
	go n.receive()
	go n.monitor()
	n.sendWG.Add(1)
	go n.sender()
	return n, nil
}

func (n *Node) broadcastChannel() string       { return n.prefix + "bus" }
func (n *Node) directChannel(id string) string { return n.prefix + "node:" + id }

// subscribe opens a subscription and waits until Redis has confirmed both channels.
func (n *Node) subscribe(ctx context.Context) (*redis.PubSub, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	if err := n.rdb.Ping(ctx).Err(); err != nil {
		return nil, err
	}
	ps := n.rdb.Subscribe(ctx, n.broadcastChannel(), n.directChannel(n.id))
	for confirmed := 0; confirmed < 2; {
		msg, err := ps.ReceiveTimeout(ctx, 2*time.Second)
		if err != nil {
			_ = ps.Close()
			return nil, err
		}
		if _, ok := msg.(*redis.Subscription); ok {
			confirmed++
		}
	}
	return ps, nil
}

// receive reads the subscription and runs handlers one at a time, resubscribing after a broken connection.
func (n *Node) receive() {
	defer n.wg.Done()
	for n.ctx.Err() == nil {
		n.pubsubMu.Lock()
		ps := n.pubsub
		n.pubsubMu.Unlock()
		if ps == nil {
			fresh, err := n.subscribe(n.ctx)
			if err != nil {
				select {
				case <-n.ctx.Done():
				case <-time.After(n.ping):
				}
				continue
			}
			n.pubsubMu.Lock()
			if n.ctx.Err() != nil {
				n.pubsubMu.Unlock()
				_ = fresh.Close()
				return
			}
			n.pubsub = fresh
			n.pubsubMu.Unlock()
			n.subscribed.Store(true)
			continue
		}
		msg, err := ps.Receive(n.ctx)
		if err != nil {
			n.dropSubscription(ps)
			continue
		}
		if m, ok := msg.(*redis.Message); ok {
			n.dispatch(m.Channel, []byte(m.Payload))
		}
	}
}

// dropSubscription discards a broken subscription; receive opens a new one.
func (n *Node) dropSubscription(ps *redis.PubSub) {
	n.pubsubMu.Lock()
	if n.pubsub == ps && ps != nil {
		n.pubsub = nil
		n.subscribed.Store(false)
		if n.ctx.Err() == nil {
			n.wasDown.Store(true)
		}
		_ = ps.Close()
	}
	n.pubsubMu.Unlock()
}

func (n *Node) dispatch(channel string, payload []byte) {
	plain, err := n.seal.open(channel, payload)
	if err != nil {
		n.notice("cluster: a bus message could not be opened; do all nodes use the same master password?")
		return
	}
	var f frame
	if err := json.Unmarshal(plain, &f); err != nil {
		n.notice("cluster: a bus message is malformed; do all nodes run the same version?")
		return
	}
	// Own broadcasts come back from Redis; the instance, not the node ID, identifies this process.
	from, instance, _ := strings.Cut(f.From, "|")
	if instance == n.instance {
		return
	}
	n.mu.RLock()
	h := n.handlers[f.Topic]
	n.mu.RUnlock()
	if h == nil {
		return
	}
	defer func() {
		if r := recover(); r != nil {
			logger.Errorf("cluster: handler of %q panicked: %v", f.Topic, r)
		}
	}()
	h(Message{From: from, Data: f.Data})
}

// monitor pings Redis, and after an outage runs the reconnect callbacks once the subscription is back.
func (n *Node) monitor() {
	defer n.wg.Done()
	t := time.NewTicker(n.ping)
	defer t.Stop()
	for {
		select {
		case <-n.ctx.Done():
			return
		case <-t.C:
		}
		ctx, cancel := context.WithTimeout(n.ctx, 2*time.Second)
		err := n.rdb.Ping(ctx).Err()
		cancel()
		if n.ctx.Err() != nil {
			return
		}
		if err != nil {
			if n.pingOK.Swap(false) {
				logger.Warnf("cluster: Redis is unreachable; this node is not ready until it returns")
			}
			n.wasDown.Store(true)
			// A hung connection would keep Receive waiting for ever, so give the subscription up.
			n.pubsubMu.Lock()
			ps := n.pubsub
			n.pubsubMu.Unlock()
			n.dropSubscription(ps)
			continue
		}
		n.pingOK.Store(true)
		if n.subscribed.Load() && n.wasDown.CompareAndSwap(true, false) {
			logger.Infof("cluster: Redis is back; resubscribed")
			n.mu.RLock()
			callbacks := append([]func(){}, n.onReconnect...)
			n.mu.RUnlock()
			for _, fn := range callbacks {
				fn()
			}
		}
	}
}

// sender publishes queued messages one at a time, which keeps their order.
func (n *Node) sender() {
	defer n.sendWG.Done()
	for m := range n.out {
		if m.done != nil {
			close(m.done)
			continue
		}
		// During an outage events are dropped at once rather than delivered late.
		if !n.pingOK.Load() {
			continue
		}
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		err := n.rdb.Publish(ctx, m.channel, m.body).Err()
		cancel()
		if err != nil {
			n.wasDown.Store(true)
			n.notice("cluster: publishing to Redis failed; other nodes miss events until it returns")
		}
	}
}

func (n *Node) enqueue(channel, topic string, data []byte) {
	plain, err := json.Marshal(frame{Topic: topic, From: n.id + "|" + n.instance, Data: data})
	if err != nil {
		logger.Errorf("cluster: encode %q: %v", topic, err)
		return
	}
	body, err := n.seal.seal(channel, plain)
	if err != nil {
		logger.Errorf("cluster: seal %q: %v", topic, err)
		return
	}
	n.pubsubMu.Lock()
	defer n.pubsubMu.Unlock()
	if n.closed.Load() {
		return
	}
	select {
	case n.out <- outbound{channel: channel, body: body}:
	default:
		n.notice("cluster: the outbound bus queue is full; dropping events")
	}
}

// Flush waits until everything published so far has been handed to Redis, or ctx ends.
func (n *Node) Flush(ctx context.Context) {
	done := make(chan struct{})
	n.pubsubMu.Lock()
	if n.closed.Load() {
		n.pubsubMu.Unlock()
		return
	}
	select {
	case n.out <- outbound{done: done}:
	default:
		n.pubsubMu.Unlock()
		return
	}
	n.pubsubMu.Unlock()
	select {
	case <-done:
	case <-ctx.Done():
	}
}

// notice logs a warning at most once every half minute.
func (n *Node) notice(msg string) {
	now := time.Now()
	if last, ok := n.lastNotice.Load(msg); ok && now.Sub(last.(time.Time)) < 30*time.Second {
		return
	}
	n.lastNotice.Store(msg, now)
	logger.Warnf("%s", msg)
}

// NodeID implements Bus.
func (n *Node) NodeID() string { return n.id }

// TTL is how long unrenewed shared state lasts; renew well within it.
func (n *Node) TTL() time.Duration { return n.ttl }

// Publish implements Bus.
func (n *Node) Publish(topic string, data []byte) { n.enqueue(n.broadcastChannel(), topic, data) }

// Send implements Bus.
func (n *Node) Send(node, topic string, data []byte) {
	if node != n.id {
		n.enqueue(n.directChannel(node), topic, data)
	}
}

// Subscribe implements Bus.
func (n *Node) Subscribe(topic string, handler func(Message)) {
	n.mu.Lock()
	n.handlers[topic] = handler
	n.mu.Unlock()
}

// OnReconnect adds a function run after an outage, once the node is subscribed again. Use it to reload whatever may
// have changed unheard and to restore keys Redis may have lost.
func (n *Node) OnReconnect(fn func()) {
	n.mu.Lock()
	n.onReconnect = append(n.onReconnect, fn)
	n.mu.Unlock()
}

// Healthy reports whether Redis answers and the node is subscribed.
func (n *Node) Healthy() bool {
	return !n.closed.Load() && n.pingOK.Load() && n.subscribed.Load()
}

// Check is Healthy as an error, for the readiness probe.
func (n *Node) Check(ctx context.Context) error {
	if !n.Healthy() {
		return errors.New("redis unreachable")
	}
	if err := n.rdb.Ping(ctx).Err(); err != nil {
		return fmt.Errorf("redis unreachable")
	}
	return nil
}

// Close publishes what is queued, then disconnects. Safe to call more than once.
func (n *Node) Close() error {
	flushCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	n.Flush(flushCtx)
	cancel()
	n.pubsubMu.Lock()
	if n.closed.Swap(true) {
		n.pubsubMu.Unlock()
		return nil
	}
	n.cancel()
	ps := n.pubsub
	n.pubsub = nil
	close(n.out)
	n.pubsubMu.Unlock()
	if ps != nil {
		_ = ps.Close()
	}
	n.sendWG.Wait()
	n.wg.Wait()
	return n.rdb.Close()
}

// DeriveKey returns a 32-byte key for another purpose from the shared secret, the same on every node.
func (n *Node) DeriveKey(purpose string) ([]byte, error) {
	return derive(n.seal.secret, nil, "cove cluster "+purpose+" v1")
}
