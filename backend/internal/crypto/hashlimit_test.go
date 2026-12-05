package crypto

import (
	"bytes"
	"runtime"
	"testing"
	"time"
)

func TestHashingTakesTurns(t *testing.T) {
	t.Cleanup(func() { LimitHashing(runtime.NumCPU(), false) })
	want := IDKey([]byte("password"), []byte("0123456789abcdef"), 1, 64, 1)
	LimitHashing(1, true)

	g := gate.Load()
	g.slots <- struct{}{} // a hash is already running
	done := make(chan []byte)
	go func() { done <- IDKey([]byte("password"), []byte("0123456789abcdef"), 1, 64, 1) }()
	select {
	case <-done:
		t.Fatal("a second hash ran while the only slot was taken")
	case <-time.After(50 * time.Millisecond):
	}
	<-g.slots
	if got := <-done; !bytes.Equal(got, want) {
		t.Fatal("the limit changed the derived key")
	}
}
