package access

import (
	"net"
	"strconv"
	"testing"
)

// The internal rigctld accepts anything, including the body of a web page's
// POST, so it must sit on a port browsers refuse to connect to.
func TestPrivatePortIsOneBrowsersRefuse(t *testing.T) {
	p, err := PrivatePort()
	if err != nil {
		t.Fatal(err)
	}
	if !BrowserBlocked(p) {
		t.Fatalf("%d portra a böngésző csatlakozik", p)
	}
	// 4190 and 6679 are on the standard's list, yet Chromium 159 connects.
	for _, p := range []int{4190, 6679, 4532, 4534, 8080, 12345} {
		if BrowserBlocked(p) {
			t.Errorf("%d nincs a tiltott portok között", p)
		}
	}
}

func TestPrivatePortSkipsTaken(t *testing.T) {
	first, err := PrivatePort()
	if err != nil {
		t.Fatal(err)
	}
	ln, err := net.Listen("tcp", "127.0.0.1:"+strconv.Itoa(first))
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	if second, err := PrivatePort(); err != nil || second == first || !BrowserBlocked(second) {
		t.Fatalf("foglalt port mellett: %d, %v", second, err)
	}
}
