package db

import (
	"cove/backend/internal/db/engine"
)

// Key layout of uploaded bots (docs/design/bot-packages.md):
//
//	botpkg:{bot_id}              models.BotPackage   install record of an uploaded bot
//	botkv:{bot_id}:{key}         botKV               one key of the bot's private key-value store
//	botlog:{bot_id}:{seq}        models.BotLogLine   the bot's log, newest has the highest (zero padded) sequence
//	bottm:{bot_id}:{name}        models.BotTimer     timers the bot set
const (
	prefixBotPackage = "botpkg:"
	prefixBotKV      = "botkv:"
	prefixBotLog     = "botlog:"
	prefixBotTimer   = "bottm:"
	prefixBotUsage   = "botuse:"
)

// BotUsageKey is the key of a bot's usage record (models.BotUsage: what the runtime measured).
func BotUsageKey(botID string) string { return prefixBotUsage + botID }

// BotPackageKey is the key of an uploaded bot's install record.
func BotPackageKey(botID string) string { return prefixBotPackage + botID }

// BotPackagePrefix is the prefix shared by all install records of uploaded bots.
func BotPackagePrefix() string { return prefixBotPackage }

// BotKVKey is the key of one entry of a bot's store.
func BotKVKey(botID, key string) string { return prefixBotKV + botID + ":" + key }

// BotKVPrefix is the prefix shared by a bot's store entries.
func BotKVPrefix(botID string) string { return prefixBotKV + botID + ":" }

// BotLogKey is the key of one log line; seq is a zero padded, increasing number.
func BotLogKey(botID, seq string) string { return prefixBotLog + botID + ":" + seq }

// BotLogPrefix is the prefix shared by a bot's log lines.
func BotLogPrefix(botID string) string { return prefixBotLog + botID + ":" }

// BotTimerKey is the key of one timer.
func BotTimerKey(botID, name string) string { return prefixBotTimer + botID + ":" + name }

// BotTimerPrefix is the prefix shared by a bot's timers.
func BotTimerPrefix(botID string) string { return prefixBotTimer + botID + ":" }

// BotTimersPrefix is the prefix shared by all timers of all bots.
func BotTimersPrefix() string { return prefixBotTimer }

// ScanRaw calls fn for every key under prefix with its raw JSON value, newest (highest key) first when reverse is
// set, stopping after limit keys (0 = no limit). A callback error stops the scan.
func (d *DB) ScanRaw(prefix string, reverse bool, limit int, fn func(key string, raw []byte) error) error {
	return d.eng.Scan([]byte(prefix), engine.ScanOpts{Reverse: reverse, Limit: limit}, func(k, v []byte) error {
		return fn(string(k), v)
	})
}

// CountPrefix counts the keys under prefix without reading values.
func (d *DB) CountPrefix(prefix string) (int, error) {
	n := 0
	err := d.eng.Scan([]byte(prefix), engine.ScanOpts{KeysOnly: true}, func(_, _ []byte) error {
		n++
		return nil
	})
	return n, err
}
