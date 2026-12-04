// Package clusternode assembles one server of a cluster: it connects the parts that keep state in memory to the
// shared Redis and runs the jobs only one server may run. main uses it, and so do the two-node tests.
package clusternode

import (
	"context"
	"sync"

	"cove/backend/internal/api"
	"cove/backend/internal/bots"
	"cove/backend/internal/calls"
	"cove/backend/internal/cluster"
	"cove/backend/internal/federation"
	"cove/backend/internal/mediarouter"
	"cove/backend/internal/store"
	"cove/backend/internal/ws"
)

// Parts are the pieces of a server that take part in a cluster.
type Parts struct {
	// API must be fully configured and its router not built yet.
	API  *api.Handler
	Hub  *ws.Hub
	Bots *bots.Dispatcher
	// Calls is this node's call engine; nil when it hosts no media.
	Calls calls.Engine
	// VoiceEnabled says whether calling is switched on: without it no signalling is relayed.
	VoiceEnabled bool
	// Federation talks to other servers; nil when the parts are assembled without it.
	Federation *federation.Service
}

// Member is a server that joined a cluster.
type Member struct {
	federation *federation.Service
	node       *cluster.Node
	hub        *ws.Hub
	calls      *calls.Router
	stopAPI    func()
	once       sync.Once
}

// Join connects the parts to the cluster. Call before serving.
func Join(n *cluster.Node, p Parts) *Member {
	store.OrderMessageIDsAcrossNodes()
	m := &Member{node: n, hub: p.Hub, federation: p.Federation}
	// Before the API joins, which applies the settings: only the leader may deliver to other servers.
	if p.Federation != nil {
		p.Federation.JoinCluster(n)
	}
	m.stopAPI = p.API.JoinCluster(n)
	// Before the hub joins: cleaning up after a previous process ends calls on whichever node hosts them.
	if p.VoiceEnabled {
		m.calls = calls.New(n, p.Calls, p.Hub)
		if _, rawUDP := p.Calls.(*mediarouter.Router); rawUDP {
			m.calls.SingleMediaNode()
		}
		p.Hub.SetRTCManager(m.calls)
	}
	p.Hub.SetCluster(n)
	if p.Bots != nil {
		p.Bots.SetCluster(n)
	}
	return m
}

// Lead blocks until ctx ends. While this node is the leader it runs jobs, together with the clean-up after nodes
// that died; jobs must return when its context ends.
func (m *Member) Lead(ctx context.Context, jobs func(ctx context.Context)) {
	m.node.RunWhileLeader(ctx, func(leading context.Context) {
		var wg sync.WaitGroup
		run := func(fn func(context.Context)) {
			wg.Add(1)
			go func() {
				defer wg.Done()
				fn(leading)
			}()
		}
		run(jobs)
		if m.federation != nil {
			run(m.federation.Lead)
		}
		run(m.hub.SweepDeadNodes)
		if m.calls != nil {
			run(m.calls.SweepOrphans)
		}
		wg.Wait()
	})
}

// Close releases what other nodes may take over. Call it during shutdown, before stopping the call engine and the
// hub; the connection itself is closed by the caller after the hub.
func (m *Member) Close() {
	m.once.Do(func() {
		if m.calls != nil {
			m.calls.Close()
		}
		m.stopAPI()
	})
}
