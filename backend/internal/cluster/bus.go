// Package cluster lets several Cove servers behind one address work as one: a message bus between them, small shared
// state with expiry, and leases. A server without cluster.redis_url never constructs a Node, so a single server has
// no Redis connection and behaves as before.
package cluster

import "sync"

// Message is one message received from another node.
type Message struct {
	// From is the node ID of the sender.
	From string
	Data []byte
}

// Bus carries messages between nodes. A node never receives its own messages. Publish and Send do not block the
// caller; messages from one node arrive in the order they were published, and handlers run one at a time. Delivery is
// at most once: whatever is published while a node is cut off is lost to it, so anything that must survive that lives
// in the shared database and the bus only announces the change.
type Bus interface {
	NodeID() string
	// Publish sends data to every other node.
	Publish(topic string, data []byte)
	// Send sends data to one node.
	Send(node, topic string, data []byte)
	// Subscribe sets the handler of a topic, replacing an earlier one. Handlers must not block for long.
	Subscribe(topic string, handler func(Message))
	Close() error
}

const busQueue = 4096

// Local is an in-process Bus: nodes of one Network exchange messages through memory. A server on its own is a Network
// of one, where publishing reaches nobody.
type Local struct {
	net   *Network
	id    string
	inbox chan localMessage
	done  chan struct{}

	mu       sync.RWMutex
	handlers map[string]func(Message)
	once     sync.Once
}

type localMessage struct {
	topic string
	msg   Message
}

// Network connects Local buses.
type Network struct {
	mu    sync.RWMutex
	nodes map[string]*Local
}

// NewNetwork returns an empty in-process network.
func NewNetwork() *Network { return &Network{nodes: map[string]*Local{}} }

// Join adds a node to the network.
func (n *Network) Join(id string) *Local {
	l := &Local{net: n, id: id, inbox: make(chan localMessage, busQueue), done: make(chan struct{}), handlers: map[string]func(Message){}}
	n.mu.Lock()
	n.nodes[id] = l
	n.mu.Unlock()
	go l.run()
	return l
}

func (l *Local) run() {
	for {
		select {
		case <-l.done:
			return
		case m := <-l.inbox:
			l.mu.RLock()
			h := l.handlers[m.topic]
			l.mu.RUnlock()
			if h != nil {
				h(m.msg)
			}
		}
	}
}

func (l *Local) deliver(from, topic string, data []byte) {
	m := localMessage{topic: topic, msg: Message{From: from, Data: append([]byte(nil), data...)}}
	select {
	case l.inbox <- m:
	case <-l.done:
	default:
	}
}

// NodeID implements Bus.
func (l *Local) NodeID() string { return l.id }

// Publish implements Bus.
func (l *Local) Publish(topic string, data []byte) {
	l.net.mu.RLock()
	defer l.net.mu.RUnlock()
	for id, n := range l.net.nodes {
		if id != l.id {
			n.deliver(l.id, topic, data)
		}
	}
}

// Send implements Bus.
func (l *Local) Send(node, topic string, data []byte) {
	l.net.mu.RLock()
	defer l.net.mu.RUnlock()
	if n := l.net.nodes[node]; n != nil && node != l.id {
		n.deliver(l.id, topic, data)
	}
}

// Subscribe implements Bus.
func (l *Local) Subscribe(topic string, handler func(Message)) {
	l.mu.Lock()
	l.handlers[topic] = handler
	l.mu.Unlock()
}

// Close implements Bus.
func (l *Local) Close() error {
	l.once.Do(func() {
		l.net.mu.Lock()
		delete(l.net.nodes, l.id)
		l.net.mu.Unlock()
		close(l.done)
	})
	return nil
}
