package gifs

// Config is what main passes in; it mirrors config.GifsConfig without importing it.
type Config struct {
	APIKey        string
	Rating        string
	RatePerMinute int
	// DevBaseURL and AllowLoopback point the provider at a local mock (see config.GifsConfig).
	DevBaseURL    string
	AllowLoopback bool
}

// NewConfiguredService builds the GIPHY provider, its guarded client and the service. Loopback is allowed only
// when a dev base URL is set as well, so the switch can never open the proxy to local addresses by itself.
func NewConfiguredService(c Config) *Service {
	g := NewGiphy(nil, GiphyOptions{APIKey: c.APIKey, BaseURL: c.DevBaseURL, Rating: c.Rating})
	client := NewClient(ClientOptions{Hosts: g.Hosts(), AllowLoopback: c.AllowLoopback && c.DevBaseURL != ""})
	g.client = client
	return NewService(g, client, c.RatePerMinute)
}
