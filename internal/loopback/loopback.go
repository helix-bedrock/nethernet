// Package loopback makes the WebRTC API the tests of this repo connect with. A test must never open a
// socket that other machines can reach: on Windows the firewall asks the user about each one.
package loopback

import (
	"net"

	"github.com/pion/webrtc/v4"
)

// Settings returns the settings of an API that gathers, listens and connects on loopback addresses
// only, server-reflexive candidates included. The caller still applies NetherNet's own settings.
func Settings() webrtc.SettingEngine {
	var se webrtc.SettingEngine
	se.SetIncludeLoopbackCandidate(true)
	se.SetIPFilter(func(ip net.IP) bool { return ip.IsLoopback() })
	return se
}

// API returns an API with [Settings] after apply, the function that applies NetherNet's own settings.
func API(apply func(*webrtc.SettingEngine)) *webrtc.API {
	se := Settings()
	apply(&se)
	return webrtc.NewAPI(webrtc.WithSettingEngine(se))
}
