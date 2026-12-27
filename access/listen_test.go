package access

import (
	"net"
	"strconv"
	"testing"
	"time"
)

// lanIPv4 returns a non-loopback IPv4 address of this machine, or "".
func lanIPv4() string {
	addrs, _ := net.InterfaceAddrs()
	for _, a := range addrs {
		if n, ok := a.(*net.IPNet); ok && !n.IP.IsLoopback() && n.IP.To4() != nil {
			return n.IP.String()
		}
	}
	return ""
}

func hasIPv6() bool {
	ln, err := net.Listen("tcp", "[::1]:0")
	if err != nil {
		return false
	}
	ln.Close()
	return true
}

func listen(t *testing.T, addr string, lan bool) (net.Listener, string) {
	t.Helper()
	ln, err := Listen(addr, lan)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	return ln, strconv.Itoa(ln.Addr().(*net.TCPAddr).Port)
}

// connects dials addr and expects the connection to come out of Accept.
func connects(t *testing.T, ln net.Listener, addr string) {
	t.Helper()
	c, err := net.DialTimeout("tcp", addr, time.Second)
	if err != nil {
		t.Fatalf("%s: %v", addr, err)
	}
	defer c.Close()
	got := make(chan net.Conn, 1)
	go func() {
		s, err := ln.Accept()
		if err != nil {
			return
		}
		got <- s
	}()
	select {
	case s := <-got:
		s.Close()
	case <-time.After(time.Second):
		t.Fatalf("%s: a kapcsolat nem jött meg az Accept-ből", addr)
	}
}

func TestListenIsLoopbackByDefault(t *testing.T) {
	ln, port := listen(t, ":0", false)
	if !ln.Addr().(*net.TCPAddr).IP.IsLoopback() {
		t.Fatalf("cím: %s, want loopback", ln.Addr())
	}
	connects(t, ln, "127.0.0.1:"+port)
	if ip := lanIPv4(); ip != "" {
		if c, err := net.DialTimeout("tcp", ip+":"+port, time.Second); err == nil {
			c.Close()
			t.Fatalf("a hálózati címen (%s) is elérhető", ip)
		}
	}
}

func TestListenBothFamilies(t *testing.T) {
	if !hasIPv6() {
		t.Skip("nincs ::1")
	}
	ln, port := listen(t, ":0", false)
	connects(t, ln, "127.0.0.1:"+port)
	connects(t, ln, "[::1]:"+port)
}

func TestListenLAN(t *testing.T) {
	ln, _ := listen(t, ":0", true)
	if !ln.Addr().(*net.TCPAddr).IP.IsUnspecified() {
		t.Fatalf("cím: %s, want minden cím", ln.Addr())
	}
}

// Something else already listening on the port must not go unnoticed, or
// clients of "localhost" could reach that program instead.
func TestListenPortTaken(t *testing.T) {
	if !hasIPv6() {
		t.Skip("nincs ::1")
	}
	other, err := net.Listen("tcp", "[::1]:0")
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	port := strconv.Itoa(other.Addr().(*net.TCPAddr).Port)
	if ln, err := Listen(":"+port, false); err == nil {
		ln.Close()
		t.Fatal("foglalt port mellett sem adott hibát")
	}
}

func TestCloseFreesPort(t *testing.T) {
	ln, port := listen(t, ":0", false)
	ln.Close()
	if _, err := ln.Accept(); err == nil {
		t.Fatal("Accept a bezárás után is működik")
	}
	listen(t, ":"+port, false)
}
