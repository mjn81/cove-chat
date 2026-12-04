package bots

import (
	"context"
	"encoding/json"
	"strconv"
	"time"

	"cove/backend/internal/cluster"
	"cove/backend/internal/logger"
)

// With several servers a bot may connect to any of them. Each node records in Redis how many gateway connections
// of a bot it holds; an event is pushed to the local ones and forwarded, sealed, over the bus to the other nodes that
// have some. Events are built on the node where they happened, so each one is delivered, and each webhook queued, once.

const (
	botEventTopic      = "bot_event"
	botDisconnectTopic = "bot_disconnect"
)

type botEvent struct {
	Bot   string `json:"bot"`
	Event wire   `json:"event"`
	// Fallback asks the receiving node to use the webhook if the bot has gone from it: nobody else has this event.
	Fallback bool `json:"fallback,omitempty"`
}

func botKey(botID string) string { return "bot:" + botID }

// SetCluster connects the dispatcher to the other nodes. Call once, before serving.
func (d *Dispatcher) SetCluster(n *cluster.Node) {
	d.cluster = n
	n.Subscribe(botEventTopic, d.onBotEvent)
	n.Subscribe(botDisconnectTopic, func(m cluster.Message) { d.disconnectLocal(string(m.Data)) })
	n.OnReconnect(d.registerAll)
	d.wg.Add(1)
	go func() {
		defer d.wg.Done()
		t := time.NewTicker(n.TTL() / 3)
		defer t.Stop()
		for {
			select {
			case <-d.ctx.Done():
				return
			case <-t.C:
				d.registerAll()
			}
		}
	}()
}

// register records this node's connection count of a bot.
func (d *Dispatcher) register(botID string) {
	if d.cluster == nil {
		return
	}
	d.mu.RLock()
	count := len(d.sessions[botID])
	d.mu.RUnlock()
	ctx := context.Background()
	if count == 0 {
		_ = d.cluster.DeleteField(ctx, botKey(botID), d.cluster.NodeID())
		return
	}
	_ = d.cluster.PutField(ctx, botKey(botID), d.cluster.NodeID(), strconv.Itoa(count), d.cluster.TTL())
}

func (d *Dispatcher) registerAll() {
	d.mu.RLock()
	ids := make([]string, 0, len(d.sessions))
	for id := range d.sessions {
		ids = append(ids, id)
	}
	d.mu.RUnlock()
	for _, id := range ids {
		d.register(id)
	}
}

// remoteSessions returns the other nodes holding gateway connections of the bot, with their counts. During a Redis
// outage it is empty.
func (d *Dispatcher) remoteSessions(botID string) map[string]int {
	if d.cluster == nil {
		return nil
	}
	fields, err := d.cluster.Fields(context.Background(), botKey(botID))
	if err != nil {
		return nil
	}
	out := map[string]int{}
	for node, v := range fields {
		if count, err := strconv.Atoi(v); err == nil && node != d.cluster.NodeID() && count > 0 {
			out[node] = count
		}
	}
	return out
}

// openSessions counts the bot's gateway connections on all nodes.
func (d *Dispatcher) openSessions(botID string) int {
	d.mu.RLock()
	n := len(d.sessions[botID])
	d.mu.RUnlock()
	for _, count := range d.remoteSessions(botID) {
		n += count
	}
	return n
}

// forward hands an event to the other nodes with connections of the bot and reports whether there was one.
func (d *Dispatcher) forward(botID string, ev wire, sentHere bool) bool {
	nodes := d.remoteSessions(botID)
	if len(nodes) == 0 {
		return false
	}
	body, err := json.Marshal(botEvent{Bot: botID, Event: ev, Fallback: !sentHere && len(nodes) == 1})
	if err != nil {
		return false
	}
	for node := range nodes {
		d.cluster.Send(node, botEventTopic, body)
	}
	return true
}

func (d *Dispatcher) onBotEvent(m cluster.Message) {
	var e botEvent
	if err := json.Unmarshal(m.Data, &e); err != nil {
		logger.Warnf("bots: malformed event from node %s", m.From)
		return
	}
	if !d.enabled() || d.pushLocal(e.Bot, e.Event) || !e.Fallback {
		return
	}
	d.webhook(e.Bot, e.Event)
}
