package signaling

import "testing"

// TestConnectURLEscapesID checks that a sign-in ID cannot leave its place in the path, and that a
// UUID stays as it is.
func TestConnectURLEscapesID(t *testing.T) {
	const base = "https://example.invalid"
	for id, want := range map[string]string{
		"12345678-1234-1234-1234-123456789abc": "12345678-1234-1234-1234-123456789abc",
		"../../other?x":                        "..%2F..%2Fother%3Fx",
	} {
		got, err := connectURL(Config{URL: base, SignInID: id})
		if err != nil {
			t.Fatal(err)
		}
		if want = "wss://example.invalid/ws/v1.0/messaging/connect/" + titleProduction + "/" + want; got != want {
			t.Errorf("connectURL(%q) = %s, want %s", id, got, want)
		}
	}
}
