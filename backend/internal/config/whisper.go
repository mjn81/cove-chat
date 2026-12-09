package config

// WhisperConfig switches Whisper (end-to-end encrypted 1:1 secret chats) on or off for the whole server. Editable from
// the admin panel and applied live. Turning it off stops every session and hides Whisper in the clients; nothing is
// deleted (sessions only ever live in memory).
type WhisperConfig struct {
	Enabled bool `toml:"enabled"`
}
