// Package access decides who may reach Rigway: where the gateways listen
// and who may use the web interface.
package access

import (
	"errors"
	"net"
	"sync"
)

// Listen opens a gateway port. The gateway protocols have no way to log in,
// so an address without a host (":4532") means this machine only, unless lan
// is set. "localhost" may mean 127.0.0.1 or ::1, so both are served. An
// address with a host is used as given.
func Listen(addr string, lan bool) (net.Listener, error) {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return nil, err
	}
	if host != "" || lan {
		return net.Listen("tcp", addr)
	}
	v4, err := net.Listen("tcp4", net.JoinHostPort("127.0.0.1", port))
	if err != nil {
		return nil, err
	}
	// A machine without IPv6 is fine; a taken port on ::1 is not.
	probe, err := net.Listen("tcp6", "[::1]:0")
	if err != nil {
		return v4, nil
	}
	probe.Close()
	_, port, _ = net.SplitHostPort(v4.Addr().String()) // the same one for port 0
	v6, err := net.Listen("tcp6", net.JoinHostPort("::1", port))
	if err != nil {
		v4.Close()
		return nil, err
	}
	return merge(v4, v6), nil
}

// merged serves several listeners as one, so that a gateway runs once.
type merged struct {
	lns   []net.Listener
	conns chan accepted
	done  chan struct{}
	once  sync.Once
}

type accepted struct {
	c   net.Conn
	err error
}

func merge(lns ...net.Listener) *merged {
	m := &merged{lns: lns, conns: make(chan accepted), done: make(chan struct{})}
	for _, ln := range lns {
		go m.accept(ln)
	}
	return m
}

func (m *merged) accept(ln net.Listener) {
	for {
		c, err := ln.Accept()
		select {
		case m.conns <- accepted{c, err}:
		case <-m.done:
			if c != nil {
				c.Close()
			}
			return
		}
		if errors.Is(err, net.ErrClosed) {
			return
		}
	}
}

func (m *merged) Accept() (net.Conn, error) {
	select {
	case <-m.done:
		return nil, net.ErrClosed
	default:
	}
	select {
	case a := <-m.conns:
		return a.c, a.err
	case <-m.done:
		return nil, net.ErrClosed
	}
}

func (m *merged) Close() error {
	var err error
	m.once.Do(func() {
		close(m.done)
		for _, ln := range m.lns {
			err = errors.Join(err, ln.Close())
		}
	})
	return err
}

// Addr is the first listener's address, which is the IPv4 one.
func (m *merged) Addr() net.Addr { return m.lns[0].Addr() }
