package cluster

import (
	"context"
	"errors"
	"strings"
	"time"

	"cove/backend/internal/logger"

	"github.com/redis/go-redis/v9"
)

// A lease is a key holding its owner that expires unless the owner renews it, so what a dead node held becomes free
// by itself.

var renewScript = redis.NewScript(`
if redis.call('GET', KEYS[1]) == ARGV[1] then return redis.call('PEXPIRE', KEYS[1], ARGV[2]) end
return 0`)

var releaseScript = redis.NewScript(`
if redis.call('GET', KEYS[1]) == ARGV[1] then return redis.call('DEL', KEYS[1]) end
return 0`)

func (n *Node) holder() string { return n.id + "|" + n.instance }

// Acquire takes the lease named key if it is free (or already this node's) and returns the node holding it
// afterwards.
func (n *Node) Acquire(ctx context.Context, key string, ttl time.Duration) (owner string, err error) {
	for attempt := 0; attempt < 3; attempt++ {
		ok, err := n.SetNX(ctx, key, n.holder(), ttl)
		if err != nil {
			return "", err
		}
		if ok {
			return n.id, nil
		}
		if renewed, err := n.Renew(ctx, key, ttl); err != nil {
			return "", err
		} else if renewed {
			return n.id, nil
		}
		other, ok, err := n.Owner(ctx, key)
		if err != nil {
			return "", err
		}
		if ok {
			return other, nil
		}
		// It expired between the two commands: try again.
	}
	return "", errors.New("cluster: lease changed hands repeatedly")
}

// Renew extends a lease this node holds; false means it no longer does.
func (n *Node) Renew(ctx context.Context, key string, ttl time.Duration) (bool, error) {
	ctx, cancel, err := n.op(ctx)
	if err != nil {
		return false, err
	}
	defer cancel()
	v, err := renewScript.Run(ctx, n.rdb, []string{n.key(key)}, n.holder(), ttl.Milliseconds()).Int64()
	return v == 1, err
}

// Release gives up a lease if this node holds it.
func (n *Node) Release(ctx context.Context, key string) error {
	ctx, cancel, err := n.op(ctx)
	if err != nil {
		return err
	}
	defer cancel()
	return releaseScript.Run(ctx, n.rdb, []string{n.key(key)}, n.holder()).Err()
}

// Owner returns the node holding the lease named key.
func (n *Node) Owner(ctx context.Context, key string) (string, bool, error) {
	v, ok, err := n.Get(ctx, key)
	if err != nil || !ok {
		return "", false, err
	}
	id, _, _ := strings.Cut(v, "|")
	return id, true, nil
}

const leaderKey = "leader"

// RunWhileLeader runs jobs on exactly one node. It blocks until ctx ends. Whenever this node holds the leader lease
// it calls run, whose context is cancelled as soon as the lease is lost or cannot be renewed (an outage stops the jobs
// everywhere rather than letting two nodes run them). run should return when its context ends.
func (n *Node) RunWhileLeader(ctx context.Context, run func(ctx context.Context)) {
	t := time.NewTicker(n.ttl / 3)
	defer t.Stop()
	var jobs *leaderJobs
	var lastRenewal time.Time
	_ = n.Forget(ctx, leaderKey)
	stop := func() {
		if jobs != nil {
			jobs.stop()
			jobs = nil
			logger.Infof("cluster: node %s is no longer the leader", n.id)
		}
	}
	for {
		if jobs == nil {
			if owner, err := n.Acquire(ctx, leaderKey, n.ttl); err == nil && owner == n.id {
				lastRenewal = time.Now()
				logger.Infof("cluster: node %s is the leader", n.id)
				jobs = startJobs(ctx, run)
			}
		} else {
			renewed, err := n.Renew(ctx, leaderKey, n.ttl)
			switch {
			case err == nil && renewed:
				lastRenewal = time.Now()
			case err == nil:
				stop() // another node took over
			case time.Since(lastRenewal) > n.ttl/2:
				stop() // the lease will expire before we can be sure of it
			}
		}
		select {
		case <-ctx.Done():
			stop()
			releaseCtx, c := context.WithTimeout(context.Background(), opTimeout)
			_ = n.Release(releaseCtx, leaderKey)
			c()
			return
		case <-t.C:
		}
	}
}

type leaderJobs struct {
	cancel context.CancelFunc
	done   chan struct{}
}

func startJobs(ctx context.Context, run func(ctx context.Context)) *leaderJobs {
	runCtx, cancel := context.WithCancel(ctx)
	j := &leaderJobs{cancel: cancel, done: make(chan struct{})}
	go func() {
		defer close(j.done)
		run(runCtx)
	}()
	return j
}

// stop cancels the jobs and waits for them to return.
func (j *leaderJobs) stop() {
	j.cancel()
	<-j.done
}

// WithLock runs fn while holding the lease named key, waiting until ctx ends for it to become free. The lease is
// renewed while fn runs. It serialises one-off work such as the writes a server makes at start-up.
func (n *Node) WithLock(ctx context.Context, key string, fn func() error) error {
	for {
		ok, err := n.SetNX(ctx, key, n.holder(), n.ttl)
		if err == nil && ok {
			break
		}
		select {
		case <-ctx.Done():
			return errors.New("cluster: timed out waiting for another node to finish starting")
		case <-time.After(200 * time.Millisecond):
		}
	}
	stop := make(chan struct{})
	done := make(chan struct{})
	go func() {
		defer close(done)
		t := time.NewTicker(n.ttl / 3)
		defer t.Stop()
		for {
			select {
			case <-stop:
				return
			case <-t.C:
				_, _ = n.Renew(context.Background(), key, n.ttl)
			}
		}
	}()
	defer func() {
		close(stop)
		<-done
		releaseCtx, c := context.WithTimeout(context.Background(), opTimeout)
		defer c()
		_ = n.Release(releaseCtx, key)
	}()
	return fn()
}

var forgetScript = redis.NewScript(`
local v = redis.call('GET', KEYS[1])
if v and string.sub(v, 1, string.len(ARGV[1])) == ARGV[1] then return redis.call('DEL', KEYS[1]) end
return 0`)

// Forget removes a lease left behind by an earlier process under this node's ID (one that stopped without releasing
// it), which this process could otherwise neither renew nor take until it expired. Call only at start-up.
func (n *Node) Forget(ctx context.Context, key string) error {
	ctx, cancel, err := n.op(ctx)
	if err != nil {
		return err
	}
	defer cancel()
	return forgetScript.Run(ctx, n.rdb, []string{n.key(key)}, n.id+"|").Err()
}
