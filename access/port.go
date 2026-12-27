package access

import (
	"errors"
	"net"
	"slices"
	"strconv"
)

// privatePorts are ports of the Fetch standard's "bad port" list that
// Chromium 159 and Firefox were both seen to refuse (4190 and 6679 are on the
// list but Chromium connects). Ones likely to be used by common services
// (X11, NFS, SIP, IRC on 6665-6669) are left out.
var privatePorts = []int{6566, 6697, 3659, 4045, 10080, 1719, 1720, 1723}

// BrowserBlocked reports whether web pages cannot reach the port.
func BrowserBlocked(port int) bool { return slices.Contains(privatePorts, port) }

// PrivatePort returns a free loopback port for a server that only Rigway
// may talk to and that cannot tell a web page from a program (rigctld).
func PrivatePort() (int, error) {
	for _, p := range privatePorts {
		ln, err := net.Listen("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(p)))
		if err == nil {
			ln.Close()
			return p, nil
		}
	}
	return 0, errors.New("nincs szabad belső port a rigctld számára (add meg: -internal-port)")
}
