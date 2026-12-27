package hub

import (
	"context"
	"fmt"
	"log"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/coder/websocket"
)

// TCIGateway speaks the CAT part of TCI (Transceiver Control Interface,
// the WebSocket protocol of ExpertSDR), which loggers and digital-mode
// programs such as JTDX, MSHV, Log4OM and N1MM+ use. The radio appears as a
// single receiver (trx 0) with one VFO (vfo 0); the IF offset is always 0.
//
// TCI messages are text frames of the form "name:arg1,arg2;". A command
// with all its arguments sets a value, the same name with fewer arguments
// asks for it, and the server answers both with the current value. Every
// change of the radio is also sent to every client unasked.
type TCIGateway struct {
	Hub    *Hub
	Device string // device name sent to clients
	seq    atomic.Int64
}

// TCIVersion is the protocol version announced to clients.
const TCIVersion = "1.9"

// Serve accepts TCI clients until the listener is closed.
func (g *TCIGateway) Serve(ln net.Listener) error {
	srv := &http.Server{Handler: http.HandlerFunc(g.serveWS), ReadHeaderTimeout: 10 * time.Second}
	return srv.Serve(ln)
}

func (g *TCIGateway) serveWS(w http.ResponseWriter, r *http.Request) {
	if fromBrowser(w, r) {
		return
	}
	c, err := websocket.Accept(w, r, nil)
	if err != nil {
		return
	}
	c.SetReadLimit(64 << 10)
	id := fmt.Sprintf("tci#%d(%s)", g.seq.Add(1), r.RemoteAddr)
	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()
	defer c.CloseNow()
	g.Hub.setCATClients(+1)
	defer g.Hub.setCATClients(-1)
	log.Printf("%s csatlakozott", id)
	defer log.Printf("%s lecsatlakozott", id)
	defer func() {
		if g.Hub.PTTOwner() == id {
			log.Printf("%s disconnected while transmitting, PTT released", id)
			_ = g.Hub.ReleasePTT(id)
		}
	}()

	out := make(chan string, 64)
	send := func(msgs ...string) {
		for _, m := range msgs {
			select {
			case out <- m:
			default: // a client that does not read loses messages, not the hub
			}
		}
	}
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case m := <-out:
				wctx, wcancel := context.WithTimeout(ctx, 5*time.Second)
				err := c.Write(wctx, websocket.MessageText, []byte(m))
				wcancel()
				if err != nil {
					cancel()
					return
				}
			}
		}
	}()

	// Greeting: what the "device" is, then its state, then ready.
	updates, unsub := g.Hub.Subscribe()
	defer unsub()
	s := <-updates
	dev := g.Device
	if dev == "" {
		dev = "Rigway"
	}
	send("protocol:Rigway,"+TCIVersion+";", "device:"+tciArg(dev)+";", "receive_only:false;",
		"trx_count:1;", "channels_count:1;", "vfo_limits:10000,1300000000;", "if_limits:-48000,48000;",
		"modulations_list:"+strings.Join(tciModes, ",")+";")
	send(tciState(s)...)
	send("rx_enable:0,true;", "split_enable:0,false;", "tune:0,false;", "ready;", "start;")

	go func() {
		last := s
		for {
			select {
			case <-ctx.Done():
				return
			case s, ok := <-updates:
				if !ok {
					cancel() // the hub is gone (reconfigured); the client reconnects
					return
				}
				send(tciDiff(last, s)...)
				last = s
			}
		}
	}()

	for {
		typ, data, err := c.Read(ctx)
		if err != nil {
			return
		}
		if typ != websocket.MessageText {
			continue // audio and IQ streams are not offered
		}
		for _, m := range strings.Split(string(data), ";") {
			if m = strings.TrimSpace(m); m != "" {
				send(g.handle(id, m)...)
			}
		}
	}
}

// tciArg replaces the characters that separate TCI messages and arguments;
// clients split on spaces too.
func tciArg(s string) string {
	return strings.NewReplacer(",", "-", ";", "-", ":", "-", " ", "-").Replace(strings.TrimSpace(s))
}

// tciModes is the modulations_list; the radio's own mode is reported with
// the nearest of these.
var tciModes = []string{"AM", "LSB", "USB", "CW", "NFM", "WFM", "DIGL", "DIGU"}

func hamlibToTCI(m string) string {
	switch m {
	case "USB", "LSB", "AM", "WFM":
		return strings.ToLower(m)
	case "CW", "CWR":
		return "cw"
	case "FM", "FMN", "PKTFM":
		return "nfm"
	case "PKTUSB", "RTTYR":
		return "digu"
	case "PKTLSB", "RTTY":
		return "digl"
	case "AMN", "SAM", "PKTAM":
		return "am"
	}
	return strings.ToLower(m)
}

func tciToHamlib(m string) (string, bool) {
	switch strings.ToLower(m) {
	case "usb":
		return "USB", true
	case "lsb":
		return "LSB", true
	case "cw":
		return "CW", true
	case "am", "sam", "dsb":
		return "AM", true
	case "nfm":
		return "FM", true
	case "wfm":
		return "WFM", true
	case "digu":
		return "PKTUSB", true
	case "digl":
		return "PKTLSB", true
	}
	return "", false
}

func tciFreq(f int64) []string {
	v := strconv.FormatInt(f, 10)
	return []string{"dds:0," + v + ";", "if:0,0,0;", "vfo:0,0," + v + ";"}
}

func tciState(s State) []string {
	var m []string
	if s.Freq > 0 {
		m = append(m, tciFreq(s.Freq)...)
	}
	if s.Mode != "" {
		m = append(m, "modulation:0,"+hamlibToTCI(s.Mode)+";")
	}
	return append(m, "trx:0,"+strconv.FormatBool(s.PTT)+";")
}

// tciDiff lists the messages that tell a client what changed from a to b.
func tciDiff(a, b State) []string {
	var m []string
	if b.Freq != a.Freq && b.Freq > 0 {
		m = append(m, tciFreq(b.Freq)...)
	}
	if b.Mode != a.Mode && b.Mode != "" && hamlibToTCI(b.Mode) != hamlibToTCI(a.Mode) {
		m = append(m, "modulation:0,"+hamlibToTCI(b.Mode)+";")
	}
	if b.PTT != a.PTT {
		m = append(m, "trx:0,"+strconv.FormatBool(b.PTT)+";")
	}
	return m
}

// handle runs one message (without the trailing ';') and returns the reply.
func (g *TCIGateway) handle(id, msg string) []string {
	name, rest, _ := strings.Cut(msg, ":")
	name = strings.ToLower(strings.TrimSpace(name))
	var args []string
	if rest != "" {
		args = strings.Split(rest, ",")
		for i := range args {
			args[i] = strings.TrimSpace(args[i])
		}
	}
	rg := g.Hub.Rig()
	if len(args) > 0 && args[0] != "0" {
		return nil // only trx 0 exists
	}
	freqReply := func() []string {
		f, err := rg.Freq()
		if err != nil {
			return nil
		}
		g.Hub.update(func(s *State) { s.Freq = f })
		return tciFreq(f)
	}

	switch name {
	case "vfo", "dds":
		// vfo:trx,vfo[,freq]  dds:trx[,freq]
		valIdx := 2
		if name == "dds" {
			valIdx = 1
		}
		if name == "vfo" && len(args) >= 2 && args[1] != "0" {
			// VFO B is not offered; report A's frequency so clients stay sane.
			if len(args) > valIdx {
				return nil
			}
		}
		if len(args) > valIdx {
			f, err := strconv.ParseFloat(args[valIdx], 64)
			if err != nil || f <= 0 {
				return nil
			}
			if err := rg.SetFreq(int64(f)); err != nil {
				log.Printf("%s: %v", id, err)
			}
		}
		if name == "vfo" && len(args) >= 2 {
			r := freqReply()
			if len(r) == 3 && args[1] != "0" {
				r[2] = strings.Replace(r[2], "vfo:0,0,", "vfo:0,"+args[1]+",", 1)
			}
			return r
		}
		return freqReply()
	case "if":
		return []string{"if:0," + argOr(args, 1, "0") + ",0;"}
	case "modulation":
		if len(args) > 1 {
			if m, ok := tciToHamlib(args[1]); ok {
				if err := rg.SetMode(m, keepPassband); err != nil {
					log.Printf("%s: %v", id, err)
				}
			}
		}
		m, _, err := rg.Mode()
		if err != nil {
			return nil
		}
		g.Hub.update(func(s *State) { s.Mode = m })
		return []string{"modulation:0," + hamlibToTCI(m) + ";"}
	case "trx":
		if len(args) > 1 {
			on, _ := strconv.ParseBool(args[1])
			var err error
			if on {
				err = g.Hub.AcquirePTT(id)
			} else {
				err = g.Hub.ReleasePTT(id)
			}
			if err != nil {
				log.Printf("%s PTT request: %v", id, err)
			}
			// The answer to a set says whether this client transmits, so a
			// refused key-up reads as "false".
			return []string{"trx:0," + strconv.FormatBool(g.Hub.PTTOwner() == id) + ";"}
		}
		return []string{"trx:0," + strconv.FormatBool(g.Hub.Snapshot().PTT) + ";"}
	case "tune":
		return []string{"tune:0,false;"}
	case "split_enable":
		return []string{"split_enable:0,false;"}
	case "rx_enable":
		return []string{"rx_enable:0,true;"}
	case "protocol":
		return []string{"protocol:Rigway," + TCIVersion + ";"}
	}
	// Everything else (audio, IQ, spots, DSP settings) is not offered and,
	// as with ExpertSDR, ignored.
	return nil
}

func argOr(a []string, i int, def string) string {
	if i < len(a) {
		return a[i]
	}
	return def
}
