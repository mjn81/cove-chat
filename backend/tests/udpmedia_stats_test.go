package tests

import (
	"bytes"
	"context"
	"testing"
	"time"

	"cove/backend/internal/mediarouter"
	"cove/udpmedia"
)

func TestUDPMediaStats_CountersAndRates(t *testing.T) {
	e := newCallEnv(t, mediarouter.Config{BindAddr: "127.0.0.1"})
	e.addMember("a", "room")
	e.addMember("b", "room")
	a := e.join("a", "room")
	b := e.join("b", "room")

	first := a.client.Stats()
	if first.Cipher != "AES-256-GCM" {
		t.Fatalf("cipher %q", first.Cipher)
	}
	if first.Epoch != 0 || first.Ratchets != 0 {
		t.Fatalf("epoch %d ratchets %d", first.Epoch, first.Ratchets)
	}
	if first.PacketsSent == 0 || first.PacketsReceived == 0 {
		t.Fatalf("handshake not counted: %+v", first)
	}
	if first.BytesPerSecUp != 0 || first.BytesPerSecDown != 0 {
		t.Fatalf("first snapshot has no interval, rates must be zero: %+v", first)
	}

	sentBefore := first.PacketsSent
	_ = b.client.Stats() // starts the interval for b's download rate
	frame := mkFrame(6000, 3) // several fragments
	for i := 0; i < 20; i++ {
		if err := a.client.SendFrame(udpmedia.KindVideo, udpmedia.CodecH264, udpmedia.FlagKeyframe, uint32(i), frame); err != nil {
			t.Fatal(err)
		}
		if f, ok := b.recv(2 * time.Second); !ok || !bytes.Equal(f.Data, frame) {
			t.Fatalf("frame %d not delivered", i)
		}
	}
	time.Sleep(300 * time.Millisecond) // longer than the minimum rate window

	as, bs := a.client.Stats(), b.client.Stats()
	if as.PacketsSent < sentBefore+20*5 { // 6000 bytes is at least 5 fragments
		t.Errorf("a sent %d packets, started at %d", as.PacketsSent, sentBefore)
	}
	if as.BytesSent <= first.BytesSent || as.BytesPerSecUp <= 0 {
		t.Errorf("a upload not measured: %+v", as)
	}
	if bs.PacketsReceived < 20*5 || bs.BytesReceived == 0 || bs.BytesPerSecDown <= 0 {
		t.Errorf("b download not measured: %+v", bs)
	}
	if bs.PacketsLost != 0 || bs.NacksSent != 0 || bs.PacketsRecovered != 0 {
		t.Errorf("clean loopback should show no loss: %+v", bs)
	}
	if as.RTTMillis < 0 || as.RTTMillis > 1000 {
		t.Errorf("rtt %v ms", as.RTTMillis)
	}
}

func TestUDPMediaStats_LossNackAndRecovery(t *testing.T) {
	e := newCallEnv(t, mediarouter.Config{BindAddr: "127.0.0.1"})
	e.addMember("a", "room")
	e.addMember("b", "room")
	a := e.join("a", "room")

	bs := e.joinSignal("b", "room")
	largeSeen := 0
	proxy := newLossyProxy(t, e.addr, func(size int) bool {
		if size <= 300 {
			return false
		}
		largeSeen++
		return largeSeen == 2 // lose exactly the second media fragment
	})
	bc, err := udpmedia.Dial(proxy.addr(), bs.ring)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = bc.Close() })
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := bc.Handshake(ctx); err != nil {
		t.Fatal(err)
	}
	b := &party{user: "b", client: bc}

	video := mkFrame(6000, 5)
	if err := a.client.SendFrame(udpmedia.KindVideo, udpmedia.CodecH264, udpmedia.FlagKeyframe, 1, video); err != nil {
		t.Fatal(err)
	}
	if f, ok := b.recv(3 * time.Second); !ok || !bytes.Equal(f.Data, video) {
		t.Fatal("frame not recovered")
	}
	st := bc.Stats()
	if st.PacketsLost != 1 {
		t.Errorf("lost %d, want the one dropped fragment (its retransmission has a new sequence number)", st.PacketsLost)
	}
	if st.NacksSent == 0 || st.PacketsRecovered == 0 {
		t.Errorf("nacks %d recovered %d, want both above zero", st.NacksSent, st.PacketsRecovered)
	}
}

func TestUDPMediaStats_EpochAndRatchets(t *testing.T) {
	e := newCallEnv(t, mediarouter.Config{BindAddr: "127.0.0.1"})
	e.addMember("a", "room")
	e.addMember("b", "room")
	a := e.join("a", "room")
	b := e.join("b", "room")

	if err := a.ring.Rotate(); err != nil {
		t.Fatal(err)
	}
	frame := mkFrame(500, 1)
	if err := a.client.SendFrame(udpmedia.KindAudio, udpmedia.CodecOpus, 0, 1, frame); err != nil {
		t.Fatal(err)
	}
	if f, ok := b.recv(2 * time.Second); !ok || !bytes.Equal(f.Data, frame) {
		t.Fatal("frame not delivered after rotation")
	}
	if st := a.client.Stats(); st.Epoch != 1 || st.Ratchets != 1 {
		t.Errorf("sender: epoch %d ratchets %d, want 1 and 1", st.Epoch, st.Ratchets)
	}
}
