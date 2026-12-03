package rtc

import (
	"github.com/pion/interceptor"
	"github.com/pion/webrtc/v4"
)

// newLoopbackPeerConnection is webrtc.NewPeerConnection with default codecs and interceptors, restricted to loopback so
// test runs open no LAN sockets (see Config.LoopbackOnly).
func newLoopbackPeerConnection() (*webrtc.PeerConnection, error) {
	m := &webrtc.MediaEngine{}
	if err := m.RegisterDefaultCodecs(); err != nil {
		return nil, err
	}
	reg := &interceptor.Registry{}
	if err := webrtc.RegisterDefaultInterceptors(m, reg); err != nil {
		return nil, err
	}
	se := webrtc.SettingEngine{}
	se.SetNetworkTypes([]webrtc.NetworkType{webrtc.NetworkTypeUDP4})
	restrictToLoopback(&se)
	api := webrtc.NewAPI(webrtc.WithMediaEngine(m), webrtc.WithInterceptorRegistry(reg), webrtc.WithSettingEngine(se))
	return api.NewPeerConnection(webrtc.Configuration{})
}
