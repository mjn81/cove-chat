package main

import (
	"math/rand"
	"net"
	"sync"
	"sync/atomic"
	"time"
)

// Impairment describes what the proxy does to each datagram travelling from the router to the subscriber.
type Impairment struct {
	Loss    float64       // probability in [0,1] that a datagram is dropped
	Delay   time.Duration // fixed one-way delay
	Jitter  time.Duration // each datagram's delay varies uniformly by up to +/- Jitter
	Reorder float64       // probability that a datagram is held back an extra ReorderBy, so later ones overtake it
	// ReorderBy is the extra hold of a reordered datagram; zero means 15 ms.
	ReorderBy time.Duration
}

// lossProxy forwards UDP between one client and the router on loopback, impairing the router-to-client direction
// only (the downlink of the subscriber under test). The client-to-router direction is passed through untouched.
type lossProxy struct {
	front, back *net.UDPConn
	imp         Impairment

	mu     sync.Mutex
	client *net.UDPAddr
	rng    *rand.Rand

	forwarded, dropped atomic.Uint64
	closed             atomic.Bool
}

// newLossProxy listens on 127.0.0.1 and relays to server. seed makes the loss pattern reproducible.
func newLossProxy(server string, imp Impairment, seed int64) (*lossProxy, error) {
	front, err := net.ListenUDP("udp", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		return nil, err
	}
	saddr, err := net.ResolveUDPAddr("udp", server)
	if err != nil {
		_ = front.Close()
		return nil, err
	}
	back, err := net.DialUDP("udp", nil, saddr)
	if err != nil {
		_ = front.Close()
		return nil, err
	}
	if imp.ReorderBy == 0 {
		imp.ReorderBy = 15 * time.Millisecond
	}
	p := &lossProxy{front: front, back: back, imp: imp, rng: rand.New(rand.NewSource(seed))}
	go p.up()
	go p.down()
	return p, nil
}

// Addr is the address the client should dial instead of the router.
func (p *lossProxy) Addr() string { return p.front.LocalAddr().String() }

// Dropped and Forwarded count router-to-client datagrams.
func (p *lossProxy) Dropped() uint64   { return p.dropped.Load() }
func (p *lossProxy) Forwarded() uint64 { return p.forwarded.Load() }

// Close stops the relay.
func (p *lossProxy) Close() {
	p.closed.Store(true)
	_ = p.front.Close()
	_ = p.back.Close()
}

func (p *lossProxy) up() {
	buf := make([]byte, 2048)
	for {
		n, from, err := p.front.ReadFromUDP(buf)
		if err != nil {
			return
		}
		p.mu.Lock()
		p.client = from
		p.mu.Unlock()
		if _, err := p.back.Write(buf[:n]); err != nil {
			return
		}
	}
}

// plan decides the fate of one datagram: whether to drop it and how long to hold it.
func (p *lossProxy) plan() (drop bool, hold time.Duration) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.imp.Loss > 0 && p.rng.Float64() < p.imp.Loss {
		return true, 0
	}
	hold = p.imp.Delay
	if p.imp.Jitter > 0 {
		hold += time.Duration((p.rng.Float64()*2 - 1) * float64(p.imp.Jitter))
	}
	if p.imp.Reorder > 0 && p.rng.Float64() < p.imp.Reorder {
		hold += p.imp.ReorderBy
	}
	return false, max(hold, 0)
}

func (p *lossProxy) down() {
	buf := make([]byte, 2048)
	for {
		n, err := p.back.Read(buf)
		if err != nil {
			return
		}
		drop, hold := p.plan()
		if drop {
			p.dropped.Add(1)
			continue
		}
		p.mu.Lock()
		c := p.client
		p.mu.Unlock()
		if c == nil {
			continue
		}
		pkt := append([]byte(nil), buf[:n]...)
		send := func() {
			if !p.closed.Load() {
				if _, err := p.front.WriteToUDP(pkt, c); err == nil {
					p.forwarded.Add(1)
				}
			}
		}
		if hold == 0 {
			send()
		} else {
			time.AfterFunc(hold, send)
		}
	}
}

func newRand(seed int64) *rand.Rand { return rand.New(rand.NewSource(seed)) }
