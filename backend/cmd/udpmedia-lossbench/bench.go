package main

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"sort"
	"sync"
	"time"

	"cove/backend/internal/mediarouter"
	"cove/backend/internal/models"
	"cove/udpmedia"
)

// Scenario is one measured run: a publisher sends video frames through an in-process router to a subscriber whose
// downlink goes through the impairing proxy.
type Scenario struct {
	Imp        Impairment
	Frames     int           // frames the publisher sends
	FPS        int           // frames per second
	FrameBytes int           // encoded frame size (3000 is 3 packets)
	KeyEvery   int           // every Nth frame is a keyframe (the first always is)
	Settle     time.Duration // how long to wait after the last frame for stragglers and NACK recovery
	Seed       int64
}

// Result is what one scenario measured. Latencies are publisher send to subscriber delivery on the same machine.
type Result struct {
	LossPct         float64
	FramesSent      int
	FramesDelivered int
	DeliveredPct    float64
	LostPackets     uint64 // downlink packets that never arrived (sequence gaps), including retransmissions
	NackItems       uint64
	Recovered       uint64 // packets that arrived after a NACK asked for them
	MedianMs        float64
	P95Ms           float64
	ProxyDropped    uint64
}

// epoch anchors frame timestamps to the monotonic clock, which is much finer than the wall clock on Windows.
var epoch = time.Now()

type members struct{}

func (members) GetUserChannel(userID, channelID string) (*models.UserChannel, error) {
	return &models.UserChannel{UserID: userID, ChannelID: channelID, Status: models.StatusActive}, nil
}

// signals captures the call_joined answers the router would send over WebSocket.
type signals struct {
	mu sync.Mutex
	ch map[string]chan json.RawMessage
}

func (s *signals) SendToUser(userID string, msg *models.WSMessage) bool {
	if msg.Type != mediarouter.MsgJoined {
		return true
	}
	s.mu.Lock()
	c := s.ch[userID]
	s.mu.Unlock()
	if c != nil {
		c <- msg.Payload
	}
	return true
}
func (s *signals) BroadcastVoiceState(string, []string) {}

func (s *signals) expect(user string) chan json.RawMessage {
	c := make(chan json.RawMessage, 1)
	s.mu.Lock()
	if s.ch == nil {
		s.ch = map[string]chan json.RawMessage{}
	}
	s.ch[user] = c
	s.mu.Unlock()
	return c
}

// join runs the signalling half of a join and returns the client's keyring.
func join(r *mediarouter.Router, sig *signals, user, room string) (*udpmedia.Keyring, error) {
	cj, req, err := udpmedia.NewClientJoin()
	if err != nil {
		return nil, err
	}
	answer := sig.expect(user)
	payload, _ := json.Marshal(mediarouter.JoinPayload{ChannelID: room, Media: &req})
	if err := r.HandleSignal(user, user, mediarouter.MsgJoin, payload); err != nil {
		return nil, err
	}
	select {
	case raw := <-answer:
		var jp mediarouter.JoinedPayload
		if err := json.Unmarshal(raw, &jp); err != nil {
			return nil, err
		}
		return cj.Complete(jp.Media, room, user)
	case <-time.After(3 * time.Second):
		return nil, errors.New("no call_joined from the router")
	}
}

// Run measures one scenario. Everything listens on 127.0.0.1.
func Run(ctx context.Context, sc Scenario) (Result, error) {
	res := Result{LossPct: sc.Imp.Loss * 100, FramesSent: sc.Frames}
	sig := &signals{}
	router := mediarouter.New(mediarouter.Config{BindAddr: "127.0.0.1", SessionPPS: 20000, SessionBurst: 20000, ResendPPS: 20000}, members{}, sig)
	conn, err := net.ListenUDP("udp", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		return res, err
	}
	done := make(chan struct{})
	go func() { router.Serve(conn); close(done) }()
	defer func() { _ = conn.Close(); router.Stop(); <-done }()
	addr := conn.LocalAddr().String()

	pubRing, err := join(router, sig, "pub", "room")
	if err != nil {
		return res, err
	}
	subRing, err := join(router, sig, "sub", "room")
	if err != nil {
		return res, err
	}
	proxy, err := newLossProxy(addr, sc.Imp, sc.Seed)
	if err != nil {
		return res, err
	}
	defer proxy.Close()

	pub, err := udpmedia.Dial(addr, pubRing)
	if err != nil {
		return res, err
	}
	defer func() { _ = pub.Close() }()
	sub, err := udpmedia.Dial(proxy.Addr(), subRing)
	if err != nil {
		return res, err
	}
	defer func() { _ = sub.Close() }()
	hctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := pub.Handshake(hctx); err != nil {
		return res, fmt.Errorf("publisher handshake: %w", err)
	}
	// The subscriber's HELLO can itself be lost; Handshake retries every 500 ms.
	if err := sub.Handshake(hctx); err != nil {
		return res, fmt.Errorf("subscriber handshake: %w", err)
	}
	_ = sub.Stats() // starts the rate interval

	var mu sync.Mutex
	var lat []float64
	delivered := 0
	recvDone := make(chan struct{})
	go func() {
		defer close(recvDone)
		for f := range sub.Frames() {
			if len(f.Data) < 8 {
				continue
			}
			sent := time.Duration(binary.BigEndian.Uint64(f.Data))
			mu.Lock()
			delivered++
			lat = append(lat, float64(time.Since(epoch)-sent)/float64(time.Millisecond))
			mu.Unlock()
		}
	}()
	// A frame must not be older than this to count as caught up; keyframe requests from the subscriber are relayed to
	// the publisher, which answers them with a keyframe of its own.
	go func() {
		for range pub.KeyframeRequests() {
			// handled by the sender loop through forceKey
			forceKey.Store(true)
		}
	}()

	payload := make([]byte, max(sc.FrameBytes, 8))
	interval := time.Second / time.Duration(max(sc.FPS, 1))
	tick := time.NewTicker(interval)
	defer tick.Stop()
	for i := 0; i < sc.Frames; i++ {
		select {
		case <-ctx.Done():
			return res, ctx.Err()
		case <-tick.C:
		}
		binary.BigEndian.PutUint64(payload, uint64(time.Since(epoch)))
		var flags uint8
		if i == 0 || (sc.KeyEvery > 0 && i%sc.KeyEvery == 0) || forceKey.Swap(false) {
			flags = udpmedia.FlagKeyframe
		}
		if err := pub.SendFrame(udpmedia.KindVideo, udpmedia.CodecH264, flags, uint32(i), payload); err != nil {
			return res, err
		}
	}
	time.Sleep(sc.Settle)
	st := sub.Stats()
	_ = sub.Close()
	<-recvDone

	mu.Lock()
	defer mu.Unlock()
	res.FramesDelivered = delivered
	if sc.Frames > 0 {
		res.DeliveredPct = 100 * float64(delivered) / float64(sc.Frames)
	}
	res.LostPackets, res.NackItems, res.Recovered = st.PacketsLost, st.NacksSent, st.PacketsRecovered
	res.ProxyDropped = proxy.Dropped()
	res.MedianMs, res.P95Ms = percentile(lat, 50), percentile(lat, 95)
	return res, nil
}

// percentile returns the p-th percentile (nearest rank) of v in milliseconds, or 0 for no samples.
func percentile(v []float64, p float64) float64 {
	if len(v) == 0 {
		return 0
	}
	s := append([]float64(nil), v...)
	sort.Float64s(s)
	idx := int(float64(len(s))*p/100+0.999999) - 1
	return s[min(max(idx, 0), len(s)-1)]
}
