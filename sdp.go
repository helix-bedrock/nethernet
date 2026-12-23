package nethernet

// Words of the session descriptions NetherNet sends that the sdp package has no names for.
const (
	// attrICEUfrag is the attribute with the ICE user name fragment (RFC 8839).
	attrICEUfrag = "ice-ufrag"
	// attrICEPwd is the attribute with the ICE password (RFC 8839).
	attrICEPwd = "ice-pwd"
	// attrFingerprint is the attribute with the hash of the DTLS certificate: algorithm, space, value (RFC 8122).
	attrFingerprint = "fingerprint"
	// attrIdentity is the attribute with the base64 JSON of an identityData (RFC 8827).
	attrIdentity = "identity"
	// attrMaxMessageSize is the attribute with the largest SCTP message taken, in bytes (RFC 8841).
	attrMaxMessageSize = "max-message-size"
	// attrSCTPPort is the attribute with the SCTP port inside the DTLS transport (RFC 8841).
	attrSCTPPort = "sctp-port"

	// iceOptionTrickle is the ICE option saying that candidates may follow later (RFC 8840).
	iceOptionTrickle = "trickle"

	// networkInternet is the network type of an address: the Internet, the only one in use (RFC 8866).
	networkInternet = "IN"
	// addressIPv4 is the address type of an IPv4 address (RFC 8866).
	addressIPv4 = "IP4"
	// addressIPv6 is the address type of an IPv6 address (RFC 8866).
	addressIPv6 = "IP6"

	// mediaApplication is the media type of data channels (RFC 8841).
	mediaApplication = "application"
	// formatDataChannel is the media format of WebRTC data channels (RFC 8841).
	formatDataChannel = "webrtc-datachannel"
)

// protocolNames returns the transports below a data channel, outermost first, which the media
// line writes as UDP/DTLS/SCTP.
func protocolNames() []string { return []string{"UDP", "DTLS", "SCTP"} }

// Words between the values of an ICE candidate, in the form the C++ WebRTC library writes (RFC 8839).
const (
	// candidatePrefix starts a candidate that is sent on its own, not as an attribute.
	candidatePrefix = "candidate:"
	// candidateType is before the kind of the candidate (host, srflx, relay).
	candidateType = "typ"
	// candidateRelatedAddress is before the address a reflexive or relayed candidate was made from.
	candidateRelatedAddress = "raddr"
	// candidateRelatedPort is before the port a reflexive or relayed candidate was made from.
	candidateRelatedPort = "rport"
	// candidateGeneration is before the number of ICE restarts.
	candidateGeneration = "generation"
	// candidateUfrag is before the ICE user name fragment the candidate belongs to.
	candidateUfrag = "ufrag"
	// candidateNetworkID is before the number of the network interface.
	candidateNetworkID = "network-id"
	// candidateNetworkCost is before the cost of the network interface: 0 is the cheapest.
	candidateNetworkCost = "network-cost"
)
