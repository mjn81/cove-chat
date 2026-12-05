package cluster

import (
	"bytes"
	"context"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
)

var testSecret = []byte("0123456789abcdef0123456789abcdef")

// miniredis listens on 127.0.0.1 only.
func startRedis(t *testing.T) *miniredis.Miniredis {
	t.Helper()
	m := miniredis.NewMiniRedis()
	if err := m.StartAddr("127.0.0.1:0"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(m.Close)
	return m
}

func connectNode(t *testing.T, url, id string, secret []byte) *Node {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	n, err := Connect(ctx, Options{URL: url, NodeID: id, Secret: secret, PingInterval: 20 * time.Millisecond, TTL: 600 * time.Millisecond})
	if err != nil {
		t.Fatalf("connect %s: %v", id, err)
	}
	t.Cleanup(func() { _ = n.Close() })
	return n
}

func eventually(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", what)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func collect(b Bus, topic string) chan Message {
	ch := make(chan Message, 100)
	b.Subscribe(topic, func(m Message) { ch <- m })
	return ch
}

func receive(t *testing.T, ch chan Message) Message {
	t.Helper()
	select {
	case m := <-ch:
		return m
	case <-time.After(3 * time.Second):
		t.Fatal("no message")
		return Message{}
	}
}

func silent(t *testing.T, ch chan Message) {
	t.Helper()
	select {
	case m := <-ch:
		t.Fatalf("unexpected message from %s: %q", m.From, m.Data)
	case <-time.After(150 * time.Millisecond):
	}
}

func busContract(t *testing.T, a, b, c Bus) {
	t.Helper()
	atA, atB, atC := collect(a, "x"), collect(b, "x"), collect(c, "x")
	for _, s := range []string{"1", "2", "3"} {
		a.Publish("x", []byte(s))
	}
	for _, ch := range []chan Message{atB, atC} {
		for _, want := range []string{"1", "2", "3"} {
			if m := receive(t, ch); m.From != "a" || string(m.Data) != want {
				t.Fatalf("got %q from %q, want %q from a", m.Data, m.From, want)
			}
		}
	}
	silent(t, atA)
	b.Send("c", "x", []byte("only c"))
	if m := receive(t, atC); string(m.Data) != "only c" || m.From != "b" {
		t.Fatalf("direct message: %q from %q", m.Data, m.From)
	}
	silent(t, atA)
}

func TestLocalBus(t *testing.T) {
	net := NewNetwork()
	a, b, c := net.Join("a"), net.Join("b"), net.Join("c")
	defer func() { _ = a.Close(); _ = b.Close(); _ = c.Close() }()
	busContract(t, a, b, c)
}

func TestRedisBus(t *testing.T) {
	m := startRedis(t)
	url := "redis://" + m.Addr()
	busContract(t, connectNode(t, url, "a", testSecret), connectNode(t, url, "b", testSecret), connectNode(t, url, "c", testSecret))
}

func TestBusIsSealed(t *testing.T) {
	s, err := newSealer(testSecret)
	if err != nil {
		t.Fatal(err)
	}
	other, _ := newSealer(testSecret)
	plain := []byte("a very secret message")
	sealed, err := s.seal("cove:one", plain)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(sealed, plain) {
		t.Fatal("plaintext visible")
	}
	if got, err := other.open("cove:one", sealed); err != nil || !bytes.Equal(got, plain) {
		t.Fatalf("a node with the same secret must open it: %v", err)
	}
	if _, err := other.open("cove:two", sealed); err == nil {
		t.Fatal("the channel is associated data: another channel must not open it")
	}
	sealed[len(sealed)-1] ^= 1
	if _, err := other.open("cove:one", sealed); err == nil {
		t.Fatal("a changed message must not open")
	}
	stranger, _ := newSealer([]byte("another-secret-of-enough-length!"))
	sealed, _ = s.seal("cove:one", plain)
	if _, err := stranger.open("cove:one", sealed); err == nil {
		t.Fatal("another secret must not open it")
	}
}

func TestDifferentSecretsDoNotMix(t *testing.T) {
	m := startRedis(t)
	url := "redis://" + m.Addr()
	a := connectNode(t, url, "a", testSecret)
	b := connectNode(t, url, "b", []byte("another-secret-of-enough-length!"))
	got := collect(b, "x")
	a.Publish("x", []byte("hi"))
	silent(t, got)
	ctx := context.Background()
	if err := a.Set(ctx, "k", "v", time.Minute); err != nil {
		t.Fatal(err)
	}
	if _, ok, _ := b.Get(ctx, "k"); ok {
		t.Fatal("namespaces must differ")
	}
}

func TestBadURLIsNotRepeated(t *testing.T) {
	url := "redis://user:" + strings.Repeat("hunter", 1) + "2" + "@host:notaport"
	if err := ValidateURL(url); err == nil || strings.Contains(err.Error(), "hunter2") {
		t.Fatalf("error = %v", err)
	}
	if _, err := Connect(context.Background(), Options{URL: url, Secret: testSecret}); err == nil || strings.Contains(err.Error(), "hunter2") {
		t.Fatalf("error = %v", err)
	}
	if err := ValidateURL("rediss://:pw@redis.example:6380/1"); err != nil {
		t.Fatal(err)
	}
}

func TestSharedKeys(t *testing.T) {
	m := startRedis(t)
	url := "redis://" + m.Addr()
	a, b := connectNode(t, url, "a", testSecret), connectNode(t, url, "b", testSecret)
	ctx := context.Background()

	if ok, err := a.SetNX(ctx, "once", "1", time.Minute); !ok || err != nil {
		t.Fatalf("first SetNX: %v %v", ok, err)
	}
	if ok, err := b.SetNX(ctx, "once", "1", time.Minute); ok || err != nil {
		t.Fatalf("second SetNX: %v %v", ok, err)
	}
	for i := range int64(3) {
		if v, err := a.Incr(ctx, "n", time.Minute); err != nil || v != i+1 {
			t.Fatalf("Incr = %d %v", v, err)
		}
	}
	if v, err := b.Count(ctx, "n"); err != nil || v != 3 {
		t.Fatalf("Count = %d %v", v, err)
	}
	allowed := 0
	for i := range 10 {
		node := a
		if i%2 == 0 {
			node = b
		}
		if ok, err := node.Take(ctx, "bucket", 0.001, 4); err != nil {
			t.Fatal(err)
		} else if ok {
			allowed++
		}
	}
	if allowed != 4 {
		t.Fatalf("a bucket shared by two nodes allowed %d, want 4", allowed)
	}

	if err := a.PutField(ctx, "map", "a", "x", 50*time.Millisecond); err != nil {
		t.Fatal(err)
	}
	if err := b.PutField(ctx, "map", "b", "y", time.Minute); err != nil {
		t.Fatal(err)
	}
	time.Sleep(80 * time.Millisecond)
	f, err := a.Fields(ctx, "map")
	if err != nil || len(f) != 1 || f["b"] != "y" {
		t.Fatalf("fields = %v %v", f, err)
	}
}

func TestLeases(t *testing.T) {
	m := startRedis(t)
	url := "redis://" + m.Addr()
	a, b := connectNode(t, url, "a", testSecret), connectNode(t, url, "b", testSecret)
	ctx := context.Background()
	if o, err := a.Acquire(ctx, "room", time.Minute); err != nil || o != "a" {
		t.Fatalf("a acquires: %q %v", o, err)
	}
	if o, err := b.Acquire(ctx, "room", time.Minute); err != nil || o != "a" {
		t.Fatalf("b must see a: %q %v", o, err)
	}
	if ok, _ := b.Renew(ctx, "room", time.Minute); ok {
		t.Fatal("b cannot renew a's lease")
	}
	_ = b.Release(ctx, "room")
	if o, ok, _ := a.Owner(ctx, "room"); !ok || o != "a" {
		t.Fatal("b cannot release a's lease")
	}
	m.FastForward(2 * time.Minute)
	if o, err := b.Acquire(ctx, "room", time.Minute); err != nil || o != "b" {
		t.Fatalf("an expired lease is free: %q %v", o, err)
	}
}

func TestLeaderFailover(t *testing.T) {
	m := startRedis(t)
	url := "redis://" + m.Addr()
	a, b := connectNode(t, url, "a", testSecret), connectNode(t, url, "b", testSecret)
	var running [2]atomic.Bool
	var cancels [2]context.CancelFunc
	done := make(chan struct{}, 2)
	for i, n := range []*Node{a, b} {
		ctx, cancel := context.WithCancel(context.Background())
		cancels[i] = cancel
		go func() {
			n.RunWhileLeader(ctx, func(c context.Context) {
				running[i].Store(true)
				<-c.Done()
				running[i].Store(false)
			})
			done <- struct{}{}
		}()
		if i == 0 {
			eventually(t, "a to lead", running[0].Load)
		}
	}
	time.Sleep(300 * time.Millisecond)
	if running[1].Load() {
		t.Fatal("two leaders")
	}
	cancels[0]()
	<-done
	eventually(t, "b to take over", running[1].Load)
	if running[0].Load() {
		t.Fatal("two leaders")
	}
	cancels[1]()
	<-done
}

func TestRedisOutageAndRecovery(t *testing.T) {
	m := startRedis(t)
	url := "redis://" + m.Addr()
	a, b := connectNode(t, url, "a", testSecret), connectNode(t, url, "b", testSecret)
	got := collect(b, "x")
	var reconnected atomic.Int32
	b.OnReconnect(func() { reconnected.Add(1) })

	var leading atomic.Bool
	ctx, cancel := context.WithCancel(context.Background())
	finished := make(chan struct{})
	go func() {
		defer close(finished)
		a.RunWhileLeader(ctx, func(c context.Context) {
			leading.Store(true)
			<-c.Done()
			leading.Store(false)
		})
	}()
	defer func() { cancel(); <-finished }()
	eventually(t, "leadership", leading.Load)

	m.Close()
	eventually(t, "both nodes to notice", func() bool { return !a.Healthy() && !b.Healthy() })
	if a.Check(context.Background()) == nil {
		t.Fatal("Check must fail during an outage")
	}
	eventually(t, "the leader jobs to stop", func() bool { return !leading.Load() })
	start := time.Now()
	a.Publish("x", []byte("lost"))
	if _, err := a.Incr(context.Background(), "n", time.Minute); err == nil {
		t.Fatal("Incr must fail during an outage")
	}
	if time.Since(start) > time.Second {
		t.Fatal("callers must not hang during an outage")
	}

	if err := m.Restart(); err != nil {
		t.Fatal(err)
	}
	eventually(t, "recovery", func() bool { return a.Healthy() && b.Healthy() && reconnected.Load() > 0 })
	eventually(t, "messages to flow again", func() bool {
		a.Publish("x", []byte("back"))
		select {
		case msg := <-got:
			return string(msg.Data) == "back"
		case <-time.After(50 * time.Millisecond):
			return false
		}
	})
	eventually(t, "leadership again", leading.Load)
}
