package config

import "testing"

func TestBotUploadsDefaultsAreValid(t *testing.T) {
	if err := ValidateBotUploads(DefaultBotUploads()); err != nil {
		t.Fatal(err)
	}
}

func TestBotUploadsRanges(t *testing.T) {
	cases := []struct {
		name string
		set  func(*BotUploadsConfig)
	}{
		{"fetch timeout too short", func(u *BotUploadsConfig) { u.FetchTimeoutSec = 4 }},
		{"fetch timeout too long", func(u *BotUploadsConfig) { u.FetchTimeoutSec = 301 }},
		{"response too small", func(u *BotUploadsConfig) { u.MaxFetchResponseMB = 0 }},
		{"response too large", func(u *BotUploadsConfig) { u.MaxFetchResponseMB = 101 }},
		{"request too large", func(u *BotUploadsConfig) { u.MaxFetchRequestMB = 51 }},
		{"wall cap too short", func(u *BotUploadsConfig) { u.MaxEventWallSec = 1 }},
		{"crash limit zero", func(u *BotUploadsConfig) { u.CrashLimit = 0 }},
		{"crash window zero", func(u *BotUploadsConfig) { u.CrashWindowMin = 0 }},
		{"http default above max", func(u *BotUploadsConfig) { u.DefaultHTTPPerMinute = u.MaxHTTPPerMinute + 1 }},
		{"http max too high", func(u *BotUploadsConfig) { u.MaxHTTPPerMinute = 601 }},
	}
	for _, c := range cases {
		u := DefaultBotUploads()
		c.set(&u)
		if ValidateBotUploads(u) == nil {
			t.Errorf("%s: accepted", c.name)
		}
	}
}

func TestBotUploadsSettingsAreInTheSchema(t *testing.T) {
	for _, k := range []string{"fetch_timeout_sec", "max_fetch_response_mb", "max_fetch_request_mb", "default_http_per_minute", "max_http_per_minute",
		"max_event_wall_sec", "crash_limit", "crash_window_min", "max_call_ms", "max_memory_mb", "max_cpu_sec_per_minute", "max_calls_per_minute", "max_storage_kb", "max_package_mb"} {
		s, ok := LookupSetting("bots.uploads." + k)
		if !ok {
			t.Errorf("bots.uploads.%s is not an editable setting", k)
			continue
		}
		v := s.get(&Config{Bots: BotsConfig{Uploads: DefaultBotUploads()}})
		if n, _ := v.(int); n < s.Min || n > s.Max {
			t.Errorf("%s default %v is outside its range %d..%d", s.Key, v, s.Min, s.Max)
		}
	}
}
