package cluster

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

// Shared keys. Values stored here are node IDs, user IDs, counters and timestamps: never message content or tokens.
// Whisper never uses them. Every method fails when Redis is unreachable; callers then fall back to what this node
// knows on its own.

// opTimeout bounds one command, so an outage slows a request down by at most this much.
const opTimeout = time.Second

func (n *Node) key(parts ...string) string { return n.prefix + strings.Join(parts, ":") }

// HashName hides a user name or address used as part of a key.
func (n *Node) HashName(value string) string { return keyedHash(n.nameKey, value) }

// op returns a bounded context, or an error at once while Redis is known to be down.
func (n *Node) op(ctx context.Context) (context.Context, context.CancelFunc, error) {
	if !n.pingOK.Load() || n.closed.Load() {
		return nil, nil, errUnavailable
	}
	c, cancel := context.WithTimeout(ctx, opTimeout)
	return c, cancel, nil
}

var errUnavailable = errors.New("cluster: Redis is unavailable")

// Get returns a key's value; ok is false when it does not exist.
func (n *Node) Get(ctx context.Context, key string) (string, bool, error) {
	ctx, cancel, err := n.op(ctx)
	if err != nil {
		return "", false, err
	}
	defer cancel()
	v, err := n.rdb.Get(ctx, n.key(key)).Result()
	if errors.Is(err, redis.Nil) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return v, true, nil
}

// Set stores a value that expires after ttl.
func (n *Node) Set(ctx context.Context, key, value string, ttl time.Duration) error {
	ctx, cancel, err := n.op(ctx)
	if err != nil {
		return err
	}
	defer cancel()
	return n.rdb.Set(ctx, n.key(key), value, ttl).Err()
}

// SetNX stores a value only when the key does not exist and reports whether it did.
func (n *Node) SetNX(ctx context.Context, key, value string, ttl time.Duration) (bool, error) {
	ctx, cancel, err := n.op(ctx)
	if err != nil {
		return false, err
	}
	defer cancel()
	err = n.rdb.SetArgs(ctx, n.key(key), value, redis.SetArgs{Mode: "NX", TTL: ttl}).Err()
	if errors.Is(err, redis.Nil) {
		return false, nil
	}
	return err == nil, err
}

// Delete removes keys.
func (n *Node) Delete(ctx context.Context, keys ...string) error {
	ctx, cancel, err := n.op(ctx)
	if err != nil {
		return err
	}
	defer cancel()
	full := make([]string, len(keys))
	for i, k := range keys {
		full[i] = n.key(k)
	}
	return n.rdb.Del(ctx, full...).Err()
}

var incrScript = redis.NewScript(`
local v = redis.call('INCR', KEYS[1])
if v == 1 then redis.call('PEXPIRE', KEYS[1], ARGV[1]) end
return v`)

// Incr counts within a window that starts with the first increment and lasts ttl.
func (n *Node) Incr(ctx context.Context, key string, ttl time.Duration) (int64, error) {
	ctx, cancel, err := n.op(ctx)
	if err != nil {
		return 0, err
	}
	defer cancel()
	return incrScript.Run(ctx, n.rdb, []string{n.key(key)}, ttl.Milliseconds()).Int64()
}

// Count reads a counter kept by Incr; a missing one is zero.
func (n *Node) Count(ctx context.Context, key string) (int64, error) {
	v, ok, err := n.Get(ctx, key)
	if err != nil || !ok {
		return 0, err
	}
	return strconv.ParseInt(v, 10, 64)
}

// takeScript is a token bucket: tokens refill at ARGV[1] per second up to ARGV[2]; ARGV[3] is the time in ms.
var takeScript = redis.NewScript(`
local rate, burst, now = tonumber(ARGV[1]), tonumber(ARGV[2]), tonumber(ARGV[3])
local b = redis.call('HMGET', KEYS[1], 'tokens', 'at')
local tokens, at = tonumber(b[1]), tonumber(b[2])
if tokens == nil or at == nil then tokens, at = burst, now end
if now > at then
  tokens = math.min(burst, tokens + (now - at) * rate / 1000)
  at = now
end
local allowed = 0
if tokens >= 1 then
  tokens = tokens - 1
  allowed = 1
end
-- Plain decimals: not every Lua reads exponent notation back.
redis.call('HSET', KEYS[1], 'tokens', string.format('%.9f', tokens), 'at', string.format('%.0f', at))
redis.call('PEXPIRE', KEYS[1], math.ceil(burst / rate * 1000) + 1000)
return allowed`)

// Take removes one token from the cluster-wide bucket named key and reports whether there was one.
func (n *Node) Take(ctx context.Context, key string, rate float64, burst int) (bool, error) {
	if rate <= 0 || burst <= 0 {
		return true, nil
	}
	ctx, cancel, err := n.op(ctx)
	if err != nil {
		return false, err
	}
	defer cancel()
	v, err := takeScript.Run(ctx, n.rdb, []string{n.key(key)}, rate, burst, time.Now().UnixMilli()).Int64()
	if err != nil {
		return false, err
	}
	return v == 1, nil
}

// Fields of a map expire on their own: each is stored as "<expiry unix ms>|<value>", which lets one node's entry in
// a shared map lapse when that node stops renewing it.

// PutField sets one field of a shared map for ttl.
func (n *Node) PutField(ctx context.Context, key, field, value string, ttl time.Duration) error {
	ctx, cancel, err := n.op(ctx)
	if err != nil {
		return err
	}
	defer cancel()
	p := n.rdb.Pipeline()
	p.HSet(ctx, n.key(key), field, strconv.FormatInt(time.Now().Add(ttl).UnixMilli(), 10)+"|"+value)
	// The whole map goes when nothing renews any field for several lifetimes.
	p.PExpire(ctx, n.key(key), 4*ttl)
	_, err = p.Exec(ctx)
	return err
}

// DeleteField removes one field.
func (n *Node) DeleteField(ctx context.Context, key, field string) error {
	ctx, cancel, err := n.op(ctx)
	if err != nil {
		return err
	}
	defer cancel()
	return n.rdb.HDel(ctx, n.key(key), field).Err()
}

// Fields returns the unexpired fields of a shared map.
func (n *Node) Fields(ctx context.Context, key string) (map[string]string, error) {
	ctx, cancel, err := n.op(ctx)
	if err != nil {
		return nil, err
	}
	defer cancel()
	all, err := n.rdb.HGetAll(ctx, n.key(key)).Result()
	if err != nil {
		return nil, err
	}
	now := time.Now().UnixMilli()
	live := make(map[string]string, len(all))
	for f, v := range all {
		at, value, ok := strings.Cut(v, "|")
		ms, err := strconv.ParseInt(at, 10, 64)
		if ok && err == nil && ms > now {
			live[f] = value
		}
	}
	return live, nil
}

// AddMember records a member of a set that does not expire.
func (n *Node) AddMember(ctx context.Context, key, member string) error {
	ctx, cancel, err := n.op(ctx)
	if err != nil {
		return err
	}
	defer cancel()
	return n.rdb.SAdd(ctx, n.key(key), member).Err()
}

// RemoveMember removes a member of a set.
func (n *Node) RemoveMember(ctx context.Context, key, member string) error {
	ctx, cancel, err := n.op(ctx)
	if err != nil {
		return err
	}
	defer cancel()
	return n.rdb.SRem(ctx, n.key(key), member).Err()
}

// Members lists a set.
func (n *Node) Members(ctx context.Context, key string) ([]string, error) {
	ctx, cancel, err := n.op(ctx)
	if err != nil {
		return nil, err
	}
	defer cancel()
	return n.rdb.SMembers(ctx, n.key(key)).Result()
}
