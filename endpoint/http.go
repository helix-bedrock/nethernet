package endpoint

// HTTP headers the endpoint reads and writes.
const (
	// headerContentType says what the body is.
	headerContentType = "Content-Type"
	// headerContentLength is the size of the body in bytes.
	headerContentLength = "Content-Length"
	// headerUserAgent names the program that asks.
	headerUserAgent = "User-Agent"
	// headerConnection says what becomes of the connection after the reply.
	headerConnection = "Connection"
	// headerDate is the time of the reply, which BDS does not send.
	headerDate = "Date"
)

// Values of the headers.
const (
	// contentSDP is the content type of offers and answers.
	contentSDP = "application/sdp"
	// contentJSON is the content type of a [Status].
	contentJSON = "application/json"
	// contentText is the content type of an error's text.
	contentText = "text/plain"
	// connectionClose is the [headerConnection] of a server that closes after each reply, as BDS does.
	connectionClose = "close"
	// clientUserAgent is the user agent the game sends.
	clientUserAgent = "libhttpclient/1.0.0.0"
)

// Query parameters of a status request.
const (
	// queryVersion is the game version of the client, [ClientInfo.Version].
	queryVersion = "version"
	// queryProtocol is the protocol version of the client, [ClientInfo.Protocol].
	queryProtocol = "protocol"
	// queryPlatform is the build platform of the client, [ClientInfo.Platform].
	queryPlatform = "platform"
	// queryNetworkID is the network ID of the client.
	queryNetworkID = "id"
)

// Schemes a server's address may have.
const (
	// schemeHTTP is plain HTTP.
	schemeHTTP = "http"
	// schemeHTTPS is HTTP over TLS.
	schemeHTTPS = "https"
)
