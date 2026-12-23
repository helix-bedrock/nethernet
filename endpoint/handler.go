package endpoint

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/netip"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/helix-bedrock/nethernet/internal/rnd"

	"github.com/helix-bedrock/nethernet"
)

// HandlerConfig represents a configuration for creating a Handler.
type HandlerConfig struct {
	// Logger is used to log messages produced when handling requests.
	// If nil, it will be set from [slog.Default].
	Logger *slog.Logger

	// NegotiationContext returns the [context.Context] that controls how long
	// the Handler waits for the listener to produce an SDP answer.
	// The resulting [context.Context] must be derived from the parent context.
	// If nil, a context with BDS's 10-second timeout will be returned.
	NegotiationContext func(parent context.Context) (context.Context, context.CancelFunc)

	// Credentials is an optional function that supplies ICE credentials
	// to the ICE gatherer used by the peer connection.
	// When nil, [Handler.Credentials] returns an empty [nethernet.Credentials]
	// with no STUN/TURN servers, which may reduce NAT traversal reliability.
	Credentials func(ctx context.Context) (*nethernet.Credentials, error)

	// NetworkID is the identifier assigned to this Handler.
	// It is used only for identifying Handler and is never transmitted to clients.
	// If empty, a random uint64 is generated and used.
	NetworkID string

	// DisablePongData specifies whether to disable syncing with the RakNet pong
	// data provided by the upstream game protocol. When set to true, [Handler.PongData]
	// becomes no-op.
	DisablePongData bool
}

// New returns a new [Handler] from the configuration.
// The resulting Handler can be passed directly to [http.ListenAndServeTLS]
// or assigned to [http.Server.Handler].
func (conf HandlerConfig) New() *Handler {
	if conf.Logger == nil {
		conf.Logger = slog.Default()
	}
	if conf.NegotiationContext == nil {
		conf.NegotiationContext = func(parent context.Context) (context.Context, context.CancelFunc) {
			return context.WithTimeout(parent, answerTimeout)
		}
	}
	if conf.NetworkID == "" {
		conf.NetworkID = strconv.FormatUint(rnd.Uint64(), 10)
	}

	h := &Handler{
		pending: make(map[connectionKey]chan<- *nethernet.Signal),

		conf: conf,
	}
	return h
}

// NewHandler creates a new [Handler] with default HandlerConfig values and returns it.
// It is equivalent to calling HandlerConfig{}.New().
func NewHandler() *Handler {
	var c HandlerConfig
	return c.New()
}

// ServeTLS is a utility method that sets up an HTTP/TLS server on the specified address
// using the TLS certificate and key file.
func (conf HandlerConfig) ServeTLS(address string, certFile, keyFile string) (*Handler, error) {
	cert, err := tls.LoadX509KeyPair(certFile, keyFile)
	if err != nil {
		return nil, fmt.Errorf("read certificate key pair: %w", err)
	}
	l, err := tls.Listen("tcp", address, &tls.Config{
		Certificates: []tls.Certificate{cert},
	})
	if err != nil {
		return nil, err
	}
	return conf.serve(l)
}

// Serve is a utility method that sets up an HTTP server on the specified address.
func (conf HandlerConfig) Serve(address string) (*Handler, error) {
	l, err := net.Listen("tcp", address)
	if err != nil {
		return nil, err
	}
	h := conf.New()
	var cancel context.CancelCauseFunc
	h.ctx, cancel = context.WithCancelCause(context.Background())
	go func() { cancel(h.ServeListener(l)) }()
	h.bind(l.Addr(), l.Close)
	return h, nil
}

// serve starts an HTTP server using the provided listener and returns the Handler attached to it.
func (conf HandlerConfig) serve(l net.Listener) (*Handler, error) {
	h := conf.New()
	var cancel context.CancelCauseFunc
	h.ctx, cancel = context.WithCancelCause(context.Background())
	server := &http.Server{
		Handler:     h,
		ReadTimeout: requestTimeout,
	}
	// Call [http.Server.Serve] in a goroutine since it is a blocking method.
	go func() {
		if err := server.Serve(l); err != nil {
			cancel(err)
		}
	}()
	h.bind(l.Addr(), server.Close)
	return h, nil
}

const (
	// joinPath is the path of the endpoint.
	joinPath = "/v1/join"
	// answerTimeout is how long BDS waits for an answer to an offer before a 504.
	answerTimeout = 10 * time.Second
)

// ServeTLS is a utility method that sets up an HTTP/TLS server on the specified
// address using the TLS certificate and key file. It is equivalent of
// calling HandlerConfig{}.ServeTLS().
func ServeTLS(address string, certFile, keyFile string) (*Handler, error) {
	var conf HandlerConfig
	return conf.ServeTLS(address, certFile, keyFile)
}

// Serve is a utility method that sets up an HTTP server on the specified address.
// It is equivalent of calling HandlerConfig{}.Serve().
func Serve(address string) (*Handler, error) {
	var conf HandlerConfig
	return conf.Serve(address)
}

// Handler is an [http.Handler] that negotiates incoming NetherNet connections
// over HTTP. Callers can create a Handler from [NewHandler] or [HandlerConfig.New],
// then pass it to [http.ListenAndServeTLS] or assign to [http.Server.Handler].
//
// Currently, Handler implements the following endpoints:
//   - GET /v1/join (ping)
//   - POST /v1/join/{networkID} (WebRTC negotiation)
//
// On an address join a Bedrock client discovers this endpoint by sending the
// GET /v1/join ping to each candidate URL in order, stopping at the first that
// responds: https://host:port, https://host (443), http://host:port, then
// http://host (80). An explicit port collapses the list to the https/http
// variants on that port. If none respond the client falls back to RakNet, so a
// server that serves this Handler is reached over NetherNet in preference to a
// RakNet listener on the same address.
type Handler struct {
	// pending tracks connection that are currently waiting for an SDP answer.
	// Each key identifies the connection with network ID and connection ID, and
	// each value is a channel where an offer or an error is sent.
	pending map[connectionKey]chan<- *nethernet.Signal
	// pendingMu guards pending from concurrent read/write access.
	pendingMu sync.RWMutex

	// connectionIDs counts the connections made, BDS's connection IDs.
	connectionIDs atomic.Uint64
	// conf is the HandlerConfig used to create this Handler.
	conf HandlerConfig

	// closeFunc and addr are the bound server's, and closed is set once Close was called: a
	// server bound after that is closed at once. boundMu guards them.
	closeFunc func() error
	addr      net.Addr
	closed    bool
	boundMu   sync.Mutex
	ctx       context.Context

	// notifier is the active Listener receiving HTTP endpoint offers.
	// The HTTP request-response model supports only one Listener because
	// each offer can produce only one SDP answer.
	notifier   nethernet.Notifier
	notifierID uint64
	notifierMu sync.RWMutex

	// current is the server status assigned to the Handler, and nonce and nonceAt its nonce
	// and when that was made. statusMu guards them.
	current  *Status
	nonce    string
	nonceAt  time.Time
	statusMu sync.Mutex

	// disableNotifyTypeCheck permits tests to register lightweight Notifier stubs.
	disableNotifyTypeCheck bool
}

// Signal delivers a signal to the pending negotiation identified by the
// [nethernet.Signal.NetworkID] and [nethernet.Signal.ConnectionID].
func (h *Handler) Signal(ctx context.Context, signal *nethernet.Signal) error {
	if signal.Type == nethernet.SignalTypeCandidate {
		return errors.New("disable trickle ICE in ListenConfig.DisableTrickleICE")
	}

	key := connectionKey{networkID: signal.NetworkID, connectionID: signal.ConnectionID}
	h.pendingMu.RLock()
	ch, ok := h.pending[key]
	h.pendingMu.RUnlock()
	if !ok {
		// The reply is sent or the request gone, so there is no one to tell. BDS drops it too.
		return nil
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case ch <- signal:
		return nil
	default:
		// Already answered.
		return nil
	}
}

// Notify registers n to receive incoming HTTP endpoint offers.
func (h *Handler) Notify(n nethernet.Notifier) (stop func()) {
	if n == nil {
		// Nothing to notify: register nothing instead of panicking.
		return func() {}
	}
	if _, ok := n.(*nethernet.Listener); !h.disableNotifyTypeCheck && !ok {
		h.conf.Logger.Error("nethernet/endpoint: Handler can only be used with *nethernet.Listener; notifier ignored", "type", fmt.Sprintf("%T", n))
		return func() {}
	}
	h.notifierMu.Lock()
	if h.notifier != nil {
		h.notifierMu.Unlock()
		h.conf.Logger.Error("nethernet/endpoint: Handler.Notify: a listener is already registered; notifier ignored")
		return func() {}
	}
	h.notifierID++
	id := h.notifierID
	h.notifier = n
	h.notifierMu.Unlock()

	return sync.OnceFunc(func() {
		h.notifierMu.Lock()
		if h.notifierID == id {
			h.notifier = nil
		}
		h.notifierMu.Unlock()
	})
}

// Context returns the background context of the underlying HTTP server, if one is bound
// to this Handler. Otherwise, Context always returns [context.Background].
func (h *Handler) Context() context.Context {
	if h.ctx == nil {
		return context.Background()
	}
	return h.ctx
}

// Close closes the underlying HTTP server, if one is bound. Otherwise, Close is no-op.
func (h *Handler) Close() error {
	h.boundMu.Lock()
	h.closed = true
	closeFunc := h.closeFunc
	h.boundMu.Unlock()
	if closeFunc == nil {
		return nil
	}
	return closeFunc()
}

// bind attaches a server to the Handler. If the Handler was already closed, so is the server.
func (h *Handler) bind(addr net.Addr, closeFunc func() error) {
	h.boundMu.Lock()
	h.addr, h.closeFunc = addr, closeFunc
	closed := h.closed
	h.boundMu.Unlock()
	if closed {
		_ = closeFunc()
	}
}

// Credentials returns a [nethernet.Credentials] using the [HandlerConfig.Credentials]
// if possible. Otherwise, it returns an empty [nethernet.Credentials].
// It is optimal for the caller to provide [HandlerConfig.Credentials] containing STUN/TURN
// servers in order to stabilize WebRTC peer negotiations.
func (h *Handler) Credentials(ctx context.Context) (*nethernet.Credentials, error) {
	if f := h.conf.Credentials; f != nil {
		return f(ctx)
	}
	return &nethernet.Credentials{}, nil
}

// NetworkID returns a network ID assigned for this Handler.
// This is never transmitted to clients and is currently only
// used for locally identifying this Handler.
func (h *Handler) NetworkID() string {
	return h.conf.NetworkID
}

// Addr returns the TCP address used by the underlying HTTP server.
// It may be nil if the Handler has not been created using [HandlerConfig.Serve]
// or [HandlerConfig.ServeTLS].
func (h *Handler) Addr() net.Addr {
	h.boundMu.Lock()
	defer h.boundMu.Unlock()
	return h.addr
}

// PongData is a no-op implementation of [nethernet.Signaling.PongData].
// It may become meaningful in the future if Mojang introduces an HTTP
// endpoint for serving MOTDs.
func (h *Handler) PongData(data []byte) {
	if h.conf.DisablePongData {
		return
	}
	status, err := RakNetPongData(data)
	if err != nil {
		h.conf.Logger.Error("error parsing RakNet pong data", "err", err)
		return
	}
	h.Status(status)
}

// Status sets the server status that the Handler responds with for HTTP requests
// sent by clients. Note that if the upstream game listener also provides pong data
// via [Handler.PongData], that data will take precedence, since [Handler.PongData]
// overwrites the status set here. Callers can set [HandlerConfig.DisablePongData]
// to true to disable this behavior.
func (h *Handler) Status(status Status) {
	status.DataVersion = statusDataVersion
	if status.Connection == 0 {
		status.Connection = statusConnectionNetherNet
	}
	h.statusMu.Lock()
	// BDS makes a new nonce when it announces, once the last is too old.
	if now := time.Now(); h.nonce == "" || now.Sub(h.nonceAt) > nonceLifetime {
		h.nonce, h.nonceAt = strconv.FormatUint(rnd.Uint64(), 16), now
	}
	status.Nonce = h.nonce
	h.current = &status
	h.statusMu.Unlock()
}

// Nonce returns the nonce of the current status, for other signaling channels to announce too.
func (h *Handler) Nonce() string {
	h.statusMu.Lock()
	defer h.statusMu.Unlock()
	return h.nonce
}

// statusBody is the status as JSON. Nil with no status.
func (h *Handler) statusBody() []byte {
	h.statusMu.Lock()
	defer h.statusMu.Unlock()
	if h.current == nil {
		return nil
	}
	b, err := json.Marshal(h.current)
	if err != nil {
		h.conf.Logger.Error("error encoding status", "error", err)
		return nil
	}
	return b
}

// handlePing handles a GET request to the /v1/join endpoint. It responds with
// the current server status, if one has been set by the caller via
// [Handler.Status] or by the upstream game listener via [Handler.PongData].
// Otherwise, the body is empty.
func (h *Handler) handlePing(w http.ResponseWriter) {
	status := h.statusBody()
	w.Header().Set(headerContentType, contentJSON)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(status)
}

// handleOffer handles a POST request to the /v1/join/{networkID} endpoint.
// It reads the SDP offer from the request body and forwards it to the
// registered listener via [Handler.negotiate]. Whatever the listener signals
// back for the connection is the reply, as BDS does.
func (h *Handler) handleOffer(w http.ResponseWriter, req *http.Request, networkID string) {
	log := h.conf.Logger.With("method", req.Method, "url", req.URL)
	id, err := strconv.ParseUint(networkID, 10, 64)
	if err != nil {
		log.Debug("network ID must be uint64", "error", err)
		writeText(w, http.StatusBadRequest, "Expected /v1/join/{networkId}")
		return
	}
	if id == 0 {
		writeText(w, http.StatusBadRequest, "Invalid networkId")
		return
	}
	log = log.With("networkID", networkID)

	b, err := io.ReadAll(http.MaxBytesReader(w, req.Body, maxRequestSize))
	if err != nil {
		// Too much, or the connection went: BDS drops it without a reply.
		log.Debug("error reading request body", "error", err)
		dropConnection(w)
		return
	}
	if len(b) == 0 {
		writeText(w, http.StatusBadRequest, "Missing SDP offer in request body")
		return
	}

	ctx, cancel := h.conf.NegotiationContext(req.Context())
	defer cancel()

	signal, err := h.negotiate(ctx, networkID, string(b))
	if err != nil {
		log.Error("error negotiating", slog.Any("error", err))
		if errors.Is(err, context.DeadlineExceeded) {
			writeText(w, http.StatusGatewayTimeout, "Gateway Timeout")
			return
		}
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	// BDS takes the third word of any signal as the answer, so an error's code is
	// sent as a 200 too.
	w.Header().Set(headerContentType, contentSDP)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(signal.Data))
}

// dropConnection closes the connection of w without a reply, if it can.
func dropConnection(w http.ResponseWriter) {
	conn, _, err := http.NewResponseController(w).Hijack()
	if err == nil {
		_ = conn.Close()
	}
}

// DisableTrickleICE always returns true as it is not supported because the HTTP
// request-response model requires the full SDP exchange to complete within a single round trip.
// A peer connection should wait for all local ICE candidates to be gathered and
// include them as SDP attributes in the initial offer.
func (h *Handler) DisableTrickleICE() bool {
	return true
}

// writeText writes the given text with the status code using the [http.ResponseWriter].
// It also sets the 'Content-Type' header to 'text/plain' so the HTTP server can skip
// inferring the content type for the response body.
func writeText(w http.ResponseWriter, statusCode int, text string) {
	w.Header().Set(headerContentType, contentText)
	w.WriteHeader(statusCode)
	_, _ = w.Write([]byte(text))
}

// negotiate notifies the SDP offer to the Listener registered to this server and
// returns the SDP answer generated by it. The context controls the deadline.
func (h *Handler) negotiate(ctx context.Context, networkID, offer string) (*nethernet.Signal, error) {
	h.notifierMu.RLock()
	notifier := h.notifier
	h.notifierMu.RUnlock()
	if notifier == nil {
		return nil, errors.New("nethernet/endpoint: no listener registered")
	}

	signal := &nethernet.Signal{
		Type:         nethernet.SignalTypeOffer,
		ConnectionID: h.connectionIDs.Add(1),
		Data:         offer,
		NetworkID:    networkID,
	}
	signal.Source, _ = ctx.Value(sourceContextKey{}).(netip.Addr)
	key := connectionKey{networkID: signal.NetworkID, connectionID: signal.ConnectionID}

	ch := make(chan *nethernet.Signal, 1)
	h.pendingMu.Lock()
	h.pending[key] = ch
	h.pendingMu.Unlock()

	defer func() {
		h.pendingMu.Lock()
		delete(h.pending, key)
		h.pendingMu.Unlock()
	}()

	if !notifier.NotifySignal(signal) {
		return nil, errors.New("nethernet/endpoint: offer not admitted")
	}

	// On a timeout BDS only forgets the request: the session goes on until ICE ends it.
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case result := <-ch:
		return result, nil
	}
}

// ServeHTTP implements [http.Handler], for serving behind another HTTP server.
// [Handler.ServeListener] is the way BDS serves.
func (h *Handler) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	w.Header().Set(headerConnection, connectionClose)
	w.Header()[headerDate] = nil
	h.route(w, req)
}

// route answers with BDS's routes: GET /v1/join with any query, and POST
// /v1/join/ followed by the rest of the target. Anything else is a 404.
func (h *Handler) route(w http.ResponseWriter, req *http.Request) {
	switch {
	case req.Method == http.MethodGet && req.URL.Path == joinPath:
		h.handlePing(w)
	case req.Method == http.MethodPost && strings.HasPrefix(req.URL.RequestURI(), joinPath+"/"):
		h.handleOffer(w, req, strings.TrimPrefix(req.URL.RequestURI(), joinPath+"/"))
	default:
		writeText(w, http.StatusNotFound, "Not Found")
	}
}

// connectionKey uniquely identifies a single in-progress negotiation.
type connectionKey struct {
	// networkID identifies which network this connection belongs to.
	networkID string
	// connectionID is the unique identifier assigned for this connection.
	connectionID uint64
}

// String returns a string representation for the connection key.
// It is used to populate a message for returning an error.
func (k connectionKey) String() string {
	return k.networkID + "/" + strconv.FormatUint(k.connectionID, 10)
}
