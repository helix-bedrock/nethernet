package discovery

import (
	"net"
	"strconv"
	"testing"
	"time"

	"github.com/helix-bedrock/nethernet"
)

// TestListenAddress checks the address forms a client gives to Listen, without a socket: they bind
// every interface, which a test must not do.
func TestListenAddress(t *testing.T) {
	for addr, want := range map[string]string{"": ":0", ":0": ":0", "127.0.0.1:7551": "127.0.0.1:7551"} {
		if got := listenAddress(addr); got != want {
			t.Errorf("listenAddress(%q) = %q, want %q", addr, got, want)
		}
	}
}

// TestListenBroadcastDefault checks that a listener away from the default port asks the default port
// of the whole network.
func TestListenBroadcastDefault(t *testing.T) {
	l, err := (ListenConfig{}).Listen("127.0.0.1:0")
	if err != nil {
		t.Fatalf("Listen: %v", err)
	}
	t.Cleanup(func() {
		if err := l.Close(); err != nil {
			t.Errorf("Close: %v", err)
		}
	})
	if localAddr, ok := l.conn.LocalAddr().(*net.UDPAddr); !ok || localAddr.Port == DefaultPort {
		t.Skipf("bound %v, the default port", l.conn.LocalAddr())
	}
	b := l.conf.BroadcastAddress
	if b == nil || !b.IP.Equal(net.IPv4bcast) || b.Port != DefaultPort {
		t.Fatalf("BroadcastAddress = %v, want %v:%d", b, net.IPv4bcast, DefaultPort)
	}
}

func TestHandlePacketUpdatesAddressForKnownSender(t *testing.T) {
	const (
		localID  uint64 = 1
		senderID uint64 = 2
	)
	l := &Listener{
		conf:      ListenConfig{NetworkID: localID},
		addresses: make(map[uint64]address),
	}
	packet := Marshal(&MessagePacket{RecipientID: localID, Data: "Ping"}, senderID)
	firstAddr := &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 19132}
	secondAddr := &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 19133}

	if err := l.handlePacket(packet, firstAddr); err != nil {
		t.Fatalf("handlePacket(firstAddr): %v", err)
	}
	if err := l.handlePacket(packet, secondAddr); err != nil {
		t.Fatalf("handlePacket(secondAddr): %v", err)
	}

	got := l.addresses[senderID]
	if got.addr != secondAddr {
		t.Fatalf("cached addr = %v, want %v", got.addr, secondAddr)
	}
}

func TestNotifyBroadcastsToMultipleSubscribers(t *testing.T) {
	const (
		localID  uint64 = 1
		senderID uint64 = 2
	)
	l := &Listener{
		conf:      ListenConfig{NetworkID: localID},
		notifiers: make(map[uint32]nethernet.Notifier),
	}

	first := newSignalRecorder()
	stopFirst := l.Notify(first)
	defer stopFirst()
	second := newSignalRecorder()
	stopSecond := l.Notify(second)
	defer stopSecond()

	signal := &nethernet.Signal{
		Type:         nethernet.SignalTypeOffer,
		ConnectionID: 42,
		Data:         "offer",
	}
	if err := l.handleMessage(&MessagePacket{RecipientID: localID, Data: signal.String()}, senderID); err != nil {
		t.Fatalf("handleMessage: %v", err)
	}
	assertSignalReceived(t, first, signal, senderID)
	assertSignalReceived(t, second, signal, senderID)

	stopFirst()

	signal.ConnectionID = 43
	if err := l.handleMessage(&MessagePacket{RecipientID: localID, Data: signal.String()}, senderID); err != nil {
		t.Fatalf("handleMessage after stop: %v", err)
	}
	assertNoSignalReceived(t, first)
	assertSignalReceived(t, second, signal, senderID)
}

type signalRecorder struct {
	signals chan *nethernet.Signal
}

func newSignalRecorder() *signalRecorder {
	return &signalRecorder{signals: make(chan *nethernet.Signal, 4)}
}

func (r *signalRecorder) NotifySignal(signal *nethernet.Signal) bool {
	delivered := *signal
	r.signals <- &delivered
	return true
}

func assertSignalReceived(t *testing.T, recorder *signalRecorder, want *nethernet.Signal, senderID uint64) {
	t.Helper()

	select {
	case got := <-recorder.signals:
		if got.Type != want.Type {
			t.Fatalf("signal type = %q, want %q", got.Type, want.Type)
		}
		if got.ConnectionID != want.ConnectionID {
			t.Fatalf("connection ID = %d, want %d", got.ConnectionID, want.ConnectionID)
		}
		if got.Data != want.Data {
			t.Fatalf("data = %q, want %q", got.Data, want.Data)
		}
		wantNetworkID := strconv.FormatUint(senderID, 10)
		if got.NetworkID != wantNetworkID {
			t.Fatalf("network ID = %q, want %q", got.NetworkID, wantNetworkID)
		}
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for signal")
	}
}

func assertNoSignalReceived(t *testing.T, recorder *signalRecorder) {
	t.Helper()

	select {
	case signal := <-recorder.signals:
		t.Fatalf("unexpected signal after stop: %#v", signal)
	case <-time.After(time.Millisecond * 50):
	}
}
