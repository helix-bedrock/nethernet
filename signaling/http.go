package signaling

const (
	// headerAuthorization is the HTTP header with the sign-in token.
	headerAuthorization = "Authorization"
	// headerSessionID is the HTTP header with the UUID of the session.
	headerSessionID = "Session-Id"
	// headerRequestID is the HTTP header with the UUID of the request.
	headerRequestID = "Request-Id"
	// headerContentType is the HTTP header saying what the body is.
	headerContentType = "Content-Type"

	// bearerPrefix goes before a token in headerAuthorization.
	bearerPrefix = "Bearer "
	// contentForm is the content type of the token request.
	contentForm = "application/x-www-form-urlencoded"
)

// Schemes of the service's address: discovery names it as HTTP, it is asked over a WebSocket.
const (
	// schemeHTTP is plain HTTP, turned into schemeWS.
	schemeHTTP = "http"
	// schemeHTTPS is HTTP over TLS, turned into schemeWSS.
	schemeHTTPS = "https"
	// schemeWS is a plain WebSocket.
	schemeWS = "ws"
	// schemeWSS is a WebSocket over TLS.
	schemeWSS = "wss"
)
