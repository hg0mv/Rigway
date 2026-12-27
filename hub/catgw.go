package hub

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"net"
	"strings"
	"sync"
	"sync/atomic"
)

// CATGateway is a rigctld-compatible TCP server. Every client gets its own
// connection to the backend rigctld (which serializes access to the radio),
// while PTT commands are routed through the hub so that only one client can
// transmit at a time, and a client that disconnects while transmitting is
// unkeyed automatically.
type CATGateway struct {
	Hub     *Hub
	Backend string // address of rigctld
	seq     atomic.Int64
}

// Serve accepts clients until the listener is closed.
func (g *CATGateway) Serve(ln net.Listener) error {
	for {
		c, err := ln.Accept()
		if err != nil {
			return err
		}
		go g.handle(c)
	}
}

func (g *CATGateway) handle(client net.Conn) {
	id := fmt.Sprintf("cat#%d(%s)", g.seq.Add(1), client.RemoteAddr())
	defer client.Close()
	backend, err := net.Dial("tcp", g.Backend)
	if err != nil {
		log.Printf("%s: backend not reachable: %v", id, err)
		return
	}
	defer backend.Close()
	g.Hub.setCATClients(+1)
	defer g.Hub.setCATClients(-1)
	log.Printf("%s csatlakozott", id)
	defer log.Printf("%s lecsatlakozott", id)

	var wmu sync.Mutex // guards writes to client
	go func() {
		buf := make([]byte, 4096)
		for {
			n, err := backend.Read(buf)
			if n > 0 {
				wmu.Lock()
				_, werr := client.Write(buf[:n])
				wmu.Unlock()
				if werr != nil {
					return
				}
			}
			if err != nil {
				client.Close()
				return
			}
		}
	}()

	rd := bufio.NewReader(client)
	for {
		line, err := rd.ReadString('\n')
		if looksLikeHTTP(line) {
			// A web page can POST to this port and hide commands in the body.
			log.Printf("%s: HTTP request on the CAT gateway, closing", id)
			break
		}
		if line != "" {
			if on, ok := parsePTT(line); ok {
				reply := g.ptt(id, on)
				wmu.Lock()
				_, _ = io.WriteString(client, formatReply(line, on, reply))
				wmu.Unlock()
			} else if _, werr := io.WriteString(backend, line); werr != nil {
				break
			}
		}
		if err != nil {
			break
		}
	}
	if g.Hub.PTTOwner() == id {
		log.Printf("%s disconnected while transmitting, PTT released", id)
		_ = g.Hub.ReleasePTT(id)
	}
}

func (g *CATGateway) ptt(id string, on bool) int {
	var err error
	if on {
		err = g.Hub.AcquirePTT(id)
	} else {
		err = g.Hub.ReleasePTT(id)
	}
	switch {
	case err == nil:
		return 0
	case err == ErrPTTBusy:
		log.Printf("%s PTT request refused: %v", id, err)
		return -9 // RIG_EACCESS-like: busy
	default:
		log.Printf("%s PTT error: %v", id, err)
		return -1
	}
}

// looksLikeHTTP reports whether line is the request line of an HTTP request.
// No rigctld command starts with an HTTP method.
func looksLikeHTTP(line string) bool {
	method, _, ok := strings.Cut(line, " ")
	switch method {
	case "GET", "POST", "PUT", "HEAD", "OPTIONS", "DELETE", "PATCH", "CONNECT", "TRACE":
		return ok
	}
	return false
}

// parsePTT recognises rigctld set_ptt commands: "T 1", "\set_ptt 0",
// optionally with an extended-protocol prefix (+ ; | ,) and a VFO argument.
func parsePTT(line string) (on bool, ok bool) {
	s := strings.TrimSpace(line)
	s = strings.TrimLeft(s, "+;|,")
	f := strings.Fields(s)
	if len(f) < 2 {
		return false, false
	}
	if f[0] != "T" && f[0] != `\set_ptt` {
		return false, false
	}
	v := f[len(f)-1]
	return v != "0", true
}

// formatReply answers a PTT command the same way rigctld would, honouring
// the extended response prefix if the client used one.
func formatReply(line string, on bool, code int) string {
	s := strings.TrimSpace(line)
	if strings.HasPrefix(s, "+") {
		v := 0
		if on {
			v = 1
		}
		return fmt.Sprintf("set_ptt: %d\nRPRT %d\n", v, code)
	}
	return fmt.Sprintf("RPRT %d\n", code)
}
