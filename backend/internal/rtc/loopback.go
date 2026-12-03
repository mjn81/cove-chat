package rtc

import (
	"net"

	"github.com/pion/ice/v4"
	"github.com/pion/webrtc/v4"
)

// restrictToLoopback makes ICE gather only 127.0.0.1 candidates and turns mDNS off, so no socket opens on a LAN
// interface or the multicast group. See Config.LoopbackOnly.
func restrictToLoopback(se *webrtc.SettingEngine) {
	se.SetIPFilter(func(ip net.IP) bool { return ip.IsLoopback() })
	se.SetIncludeLoopbackCandidate(true)
	se.SetICEMulticastDNSMode(ice.MulticastDNSModeDisabled)
}
