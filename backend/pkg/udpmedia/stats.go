package udpmedia

import (
	"encoding/binary"
	"sync"
	"time"
)

// CipherName names the AEAD that seals every packet (docs/udp-media.md section 3).
const CipherName = "AES-256-GCM"

// Stats is a snapshot of a Client's counters, for a call telemetry panel. Counters are cumulative since Dial.
//
// "Lost" counts gaps in the packet sequence numbers the server stamped on packets to this client (every packet type,
// not only media) that never filled in later. "Recovered" counts media packets that arrived after this client had
// asked for them with a NACK; a packet that was merely late may be counted as recovered. RTT comes from the HELLO
// timestamp the server echoes in HELLO_ACK (docs/udp-media.md section 4); it refreshes with each keepalive, about every
// 5 s, and is zero until the first answer.
type Stats struct {
	Cipher           string  `json:"cipher"`
	Epoch            uint8   `json:"epoch"`
	Ratchets         uint64  `json:"ratchets"`
	PacketsSent      uint64  `json:"packetsSent"`
	PacketsReceived  uint64  `json:"packetsReceived"`
	PacketsLost      uint64  `json:"packetsLost"`
	NacksSent        uint64  `json:"nacksSent"` // NACK items: fragments or whole frames asked for
	PacketsRecovered uint64  `json:"packetsRecovered"`
	BytesSent        uint64  `json:"bytesSent"`
	BytesReceived    uint64  `json:"bytesReceived"`
	BytesPerSecUp    float64 `json:"bytesPerSecUp"`
	BytesPerSecDown  float64 `json:"bytesPerSecDown"`
	RTTMillis        float64 `json:"rttMillis"`
	DroppedFrames    uint64  `json:"droppedFrames"`
}

// epochSeq tracks the sequence numbers seen in one epoch.
type epochSeq struct {
	epoch           uint8
	first, max, got uint64
}

// seqTracker counts packets lost from the gaps in the received sequence numbers. Reordered packets that arrive late
// fill their gap again, so only packets that never arrive are lost.
type seqTracker struct {
	mu     sync.Mutex
	epochs []*epochSeq // oldest first, at most 3
	folded uint64      // loss of epochs that are no longer tracked
}

func (t *seqTracker) record(epoch uint8, seq uint64) {
	t.mu.Lock()
	defer t.mu.Unlock()
	var e *epochSeq
	for _, x := range t.epochs {
		if x.epoch == epoch {
			e = x
			break
		}
	}
	if e == nil {
		e = &epochSeq{epoch: epoch, first: seq, max: seq}
		t.epochs = append(t.epochs, e)
		if len(t.epochs) > 3 {
			t.folded += t.epochs[0].lost()
			t.epochs = t.epochs[1:]
		}
	}
	e.got++
	e.max = max(e.max, seq)
	e.first = min(e.first, seq)
}

func (e *epochSeq) lost() uint64 {
	span := e.max - e.first + 1
	if span <= e.got {
		return 0
	}
	return span - e.got
}

func (t *seqTracker) lost() uint64 {
	t.mu.Lock()
	defer t.mu.Unlock()
	n := t.folded
	for _, e := range t.epochs {
		n += e.lost()
	}
	return n
}

// rateState remembers the previous snapshot so byte rates can be computed between two calls.
type rateState struct {
	mu          sync.Mutex
	at          time.Time
	sent, recv  uint64
	up, down    float64
	initialised bool
}

// minRateWindow is the shortest interval a rate is computed over; a snapshot taken sooner reuses the last rates.
const minRateWindow = 200 * time.Millisecond

// Stats returns a snapshot of the counters. Byte rates are measured since the previous call (the first call reports
// zero), so call it about once a second.
func (c *Client) Stats() Stats {
	now := c.now()
	st := Stats{
		Cipher:          CipherName,
		Epoch:           c.ring.Epoch(),
		Ratchets:        c.ring.Ratchets(),
		PacketsSent:     c.packetsSent.Load(),
		PacketsReceived: c.packetsRecv.Load(),
		PacketsLost:     c.seqs.lost(),
		NacksSent:       c.nacksSent.Load(),
		BytesSent:       c.sentBytes.Load(),
		BytesReceived:   c.recvBytes.Load(),
		RTTMillis:       float64(c.rttMicros.Load()) / 1000,
		DroppedFrames:   c.dropFrames.Load(),
	}
	c.mu.Lock()
	for _, r := range c.streams {
		st.PacketsRecovered += r.Recovered()
	}
	c.mu.Unlock()

	rs := &c.rates
	rs.mu.Lock()
	defer rs.mu.Unlock()
	switch {
	case !rs.initialised:
		rs.initialised, rs.at, rs.sent, rs.recv = true, now, st.BytesSent, st.BytesReceived
	case now.Sub(rs.at) >= minRateWindow:
		secs := now.Sub(rs.at).Seconds()
		rs.up = float64(st.BytesSent-rs.sent) / secs
		rs.down = float64(st.BytesReceived-rs.recv) / secs
		rs.at, rs.sent, rs.recv = now, st.BytesSent, st.BytesReceived
	}
	st.BytesPerSecUp, st.BytesPerSecDown = rs.up, rs.down
	return st
}

// noteHelloAck records the round trip time from a HELLO_ACK plaintext, which starts with the echoed HELLO ts_ms.
func (c *Client) noteHelloAck(pt []byte) {
	if len(pt) < 8 {
		return
	}
	sent := int64(binary.BigEndian.Uint64(pt))
	rtt := c.now().UnixMicro() - sent*1000
	if rtt < 0 || rtt > int64(time.Minute/time.Microsecond) {
		return // not an echo of a recent HELLO of ours
	}
	c.rttMicros.Store(rtt)
}
