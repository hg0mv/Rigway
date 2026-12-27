package hub

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"log"
	"math"
	"net"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

// FlrigGateway answers the XML-RPC API of flrig, so that programs which
// talk to flrig (fldigi, Hamlib's FLRig backend in WSJT-X, JTDX, loggers)
// can control the radio through the hub. PTT goes through the hub's lock.
//
// XML-RPC is plain HTTP, and some clients open a new connection for every
// call, so a client is identified by its address, and a client that keys
// the radio and then goes silent is unkeyed after Idle.
type FlrigGateway struct {
	Hub  *Hub
	Xcvr string        // transceiver name reported by rig.get_xcvr
	Idle time.Duration // unkey a silent transmitting client after this; 0 = 30 s

	mu   sync.Mutex
	seen map[string]time.Time
}

// Serve answers flrig clients until the listener is closed.
func (g *FlrigGateway) Serve(ln net.Listener) error {
	g.mu.Lock()
	if g.seen == nil {
		g.seen = map[string]time.Time{}
	}
	g.mu.Unlock()
	if g.Idle == 0 {
		g.Idle = 30 * time.Second
	}
	done := make(chan struct{})
	defer close(done)
	go g.watch(done)
	srv := &http.Server{
		Handler:     g,
		ReadTimeout: time.Minute,
		IdleTimeout: 5 * time.Minute,
		ConnState: func(c net.Conn, s http.ConnState) {
			switch s {
			case http.StateNew:
				g.Hub.setCATClients(+1)
			case http.StateClosed, http.StateHijacked:
				g.Hub.setCATClients(-1)
			}
		},
		ErrorLog: log.New(io.Discard, "", 0),
	}
	return srv.Serve(ln)
}

// fromBrowser refuses requests that carry an Origin header. Flrig and TCI
// clients do not send one; a web page trying to reach the radio does.
func fromBrowser(w http.ResponseWriter, r *http.Request) bool {
	origin := r.Header.Get("Origin")
	if origin == "" {
		return false
	}
	log.Printf("%s: request from a web page refused (Origin: %q)", r.RemoteAddr, origin)
	http.Error(w, "Origin not allowed", http.StatusForbidden)
	return true
}

// watch unkeys a flrig client that holds the PTT but stopped talking.
func (g *FlrigGateway) watch(done <-chan struct{}) {
	t := time.NewTicker(time.Second)
	defer t.Stop()
	for {
		select {
		case <-done:
			return
		case <-t.C:
		}
		owner := g.Hub.PTTOwner()
		if !strings.HasPrefix(owner, "flrig@") {
			continue
		}
		g.mu.Lock()
		last := g.seen[owner]
		g.mu.Unlock()
		if time.Since(last) > g.Idle {
			log.Printf("%s silent for %s while transmitting, PTT released", owner, g.Idle)
			_ = g.Hub.ReleasePTT(owner)
		}
	}
}

func (g *FlrigGateway) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if fromBrowser(w, r) {
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "flrig XML-RPC: POST kell", http.StatusMethodNotAllowed)
		return
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	owner := "flrig@" + host
	g.mu.Lock()
	g.seen[owner] = time.Now()
	g.mu.Unlock()

	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		return
	}
	call, err := parseCall(body)
	var resp []byte
	if err != nil {
		resp = xrFault(-32700, "parse error: "+err.Error())
	} else {
		resp = g.call(owner, call)
	}
	w.Header().Set("Content-Type", "text/xml")
	w.Header().Set("Content-Length", strconv.Itoa(len(resp)))
	_, _ = w.Write(resp)
}

// xrCall is an XML-RPC methodCall.
type xrCall struct {
	Method string    `xml:"methodName"`
	Params []xrValue `xml:"params>param>value"`
}

// xrValue is an XML-RPC scalar: typed (<i4>, <double>, …) or a bare string.
type xrValue struct {
	Text    string  `xml:",chardata"`
	I4      *string `xml:"i4"`
	Int     *string `xml:"int"`
	Double  *string `xml:"double"`
	String  *string `xml:"string"`
	Boolean *string `xml:"boolean"`
}

func (v xrValue) str() string {
	for _, p := range []*string{v.I4, v.Int, v.Double, v.String, v.Boolean} {
		if p != nil {
			return strings.TrimSpace(*p)
		}
	}
	return strings.TrimSpace(v.Text)
}

func (v xrValue) num() (float64, error) { return strconv.ParseFloat(v.str(), 64) }

// Processing instructions such as Hamlib's <?clientid="hamlib(0)"?> are not
// well-formed XML, so they are dropped before decoding.
var procInst = regexp.MustCompile(`<\?[^>]*\?>`)

func parseCall(body []byte) (*xrCall, error) {
	body = procInst.ReplaceAll(body, nil)
	var c xrCall
	if err := xml.Unmarshal(body, &c); err != nil {
		return nil, err
	}
	c.Method = strings.TrimSpace(c.Method)
	if c.Method == "" {
		return nil, fmt.Errorf("no methodName")
	}
	return &c, nil
}

// Response helpers. Hamlib's reader is line based and its parser splits on
// < > and newlines, so the layout matters: the body ends with a newline
// after </methodResponse>, and an empty string is written as <value></value>.

func xrResponse(inner string) []byte {
	return []byte("<?xml version=\"1.0\"?>\r\n<methodResponse><params><param>\r\n\t" +
		inner + "\r\n</param></params></methodResponse>\r\n")
}

func xrString(s string) string {
	var b bytes.Buffer
	_ = xml.EscapeText(&b, []byte(s))
	return "<value>" + b.String() + "</value>"
}

func xrInt(n int) string { return fmt.Sprintf("<value><i4>%d</i4></value>", n) }

func xrDouble(f float64) string {
	return "<value><double>" + strconv.FormatFloat(f, 'f', -1, 64) + "</double></value>"
}

func xrArray(items []string) string {
	var b strings.Builder
	b.WriteString("<value><array><data>")
	for _, s := range items {
		b.WriteString(xrString(s))
	}
	b.WriteString("</data></array></value>")
	return b.String()
}

func xrFault(code int, msg string) []byte {
	var b bytes.Buffer
	_ = xml.EscapeText(&b, []byte(msg))
	return []byte(fmt.Sprintf("<?xml version=\"1.0\"?>\r\n<methodResponse><fault><value><struct>"+
		"<member><name>faultCode</name><value><i4>%d</i4></value></member>"+
		"<member><name>faultString</name><value>%s</value></member>"+
		"</struct></value></fault></methodResponse>\r\n", code, b.String()))
}

// flrigModes maps flrig's mode names to Hamlib's, in the order rig.get_modes
// lists them. Hamlib's FLRig backend knows every one of these names.
var flrigModes = []struct{ flrig, hamlib string }{
	{"LSB", "LSB"}, {"USB", "USB"}, {"CW", "CW"}, {"CW-R", "CWR"},
	{"AM", "AM"}, {"FM", "FM"}, {"DATA-L", "PKTLSB"}, {"DATA-U", "PKTUSB"},
	{"DATA-FM", "PKTFM"}, {"RTTY", "RTTY"}, {"RTTY-R", "RTTYR"},
}

func flrigToHamlib(m string) (string, bool) {
	m = strings.ToUpper(strings.TrimSpace(m))
	for _, e := range flrigModes {
		if e.flrig == m || e.hamlib == m {
			return e.hamlib, true
		}
	}
	// Spellings other flrig radio drivers use.
	switch m {
	case "D-USB", "USB-D", "USB-D1", "DATA", "PKTUSB", "DIGU":
		return "PKTUSB", true
	case "D-LSB", "LSB-D", "LSB-D1", "DATA-R", "PKTLSB", "DIGL":
		return "PKTLSB", true
	case "CW-L", "CWL", "CW-LSB":
		return "CWR", true
	case "CW-U", "CWU", "CW-USB":
		return "CW", true
	case "RTTY-L":
		return "RTTYR", true
	}
	return "", false
}

func hamlibToFlrig(m string) string {
	for _, e := range flrigModes {
		if e.hamlib == m {
			return e.flrig
		}
	}
	return m
}

var flrigMethods = []string{
	"main.get_version", "rig.get_xcvr", "rig.get_info",
	"rig.get_vfo", "rig.get_vfoA", "rig.set_vfo", "rig.set_vfoA",
	"rig.set_verify_vfoA", "rig.get_AB", "rig.set_AB", "rig.get_split",
	"rig.get_mode", "rig.get_modeA", "rig.set_mode", "rig.set_modeA",
	"rig.set_verify_mode", "rig.get_modes", "rig.get_sideband",
	"rig.get_bw", "rig.get_bwA", "rig.set_bw", "rig.set_bwA", "rig.set_bandwidth",
	"rig.get_ptt", "rig.set_ptt", "rig.set_ptt_fast", "rig.set_verify_ptt",
	"rig.get_smeter", "rig.get_DBM", "rig.get_pwrmeter_scale",
	"system.listMethods",
}

const flrigVersion = "2.0.5" // what main.get_version reports: new enough for every call above

// call runs one XML-RPC method and returns the whole response body.
func (g *FlrigGateway) call(owner string, c *xrCall) []byte {
	rg := g.Hub.Rig()
	arg := func() (xrValue, bool) {
		if len(c.Params) == 0 {
			return xrValue{}, false
		}
		return c.Params[0], true
	}
	fail := func(err error) []byte { return xrFault(-1, err.Error()) }
	ok := func() []byte { return xrResponse("<value></value>") }

	switch c.Method {
	case "main.get_version":
		return xrResponse(xrString(flrigVersion))
	case "rig.get_xcvr":
		return xrResponse(xrString(g.Xcvr))
	case "rig.get_info":
		f, _ := rg.Freq()
		m, _, _ := rg.Mode()
		return xrResponse(xrString(fmt.Sprintf("R:%s\nT:%s\nFA:%d\nM:%s\n", g.Xcvr, g.Xcvr, f, hamlibToFlrig(m))))
	case "system.listMethods":
		return xrResponse(xrArray(flrigMethods))

	case "rig.get_vfo", "rig.get_vfoA":
		f, err := rg.Freq()
		if err != nil {
			return fail(err)
		}
		return xrResponse(xrString(strconv.FormatInt(f, 10)))
	case "rig.set_vfo", "rig.set_vfoA", "rig.set_verify_vfoA":
		v, has := arg()
		if !has {
			return ok()
		}
		f, err := v.num()
		if err != nil || f <= 0 {
			return xrFault(-1, "bad frequency")
		}
		if err := rg.SetFreq(int64(math.Round(f))); err != nil {
			return fail(err)
		}
		return ok()

	// Only VFO A is offered: the hub drives the current VFO.
	case "rig.get_AB":
		return xrResponse(xrString("A"))
	case "rig.set_AB":
		if v, has := arg(); has && strings.ToUpper(v.str()) == "B" {
			return xrFault(-1, "only VFO A")
		}
		return ok()
	case "rig.get_split":
		return xrResponse(xrInt(0))

	case "rig.get_mode", "rig.get_modeA":
		m, _, err := rg.Mode()
		if err != nil {
			return fail(err)
		}
		return xrResponse(xrString(hamlibToFlrig(m)))
	case "rig.set_mode", "rig.set_modeA", "rig.set_verify_mode":
		v, has := arg()
		if !has {
			return ok()
		}
		m, known := flrigToHamlib(v.str())
		if !known {
			return xrFault(-1, "unsupported mode "+v.str())
		}
		if err := rg.SetMode(m, keepPassband); err != nil {
			return fail(err)
		}
		return ok()
	case "rig.get_modes":
		names := make([]string, len(flrigModes))
		for i, e := range flrigModes {
			names[i] = e.flrig
		}
		return xrResponse(xrArray(names))
	case "rig.get_sideband":
		m, _, err := rg.Mode()
		if err != nil {
			return fail(err)
		}
		sb := "U"
		if strings.Contains(m, "LSB") || m == "CWR" || m == "RTTY" {
			sb = "L"
		}
		return xrResponse(xrString(sb))

	case "rig.get_bwA":
		_, pb, err := rg.Mode()
		if err != nil {
			return fail(err)
		}
		return xrResponse(xrString(strconv.Itoa(pb)))
	case "rig.get_bw":
		_, pb, err := rg.Mode()
		if err != nil {
			return fail(err)
		}
		return xrResponse(xrArray([]string{strconv.Itoa(pb), ""}))
	case "rig.set_bw", "rig.set_bwA", "rig.set_bandwidth":
		v, has := arg()
		if !has {
			return ok() // Hamlib probes the method without an argument
		}
		bw, err := v.num()
		if err != nil || bw < 0 {
			return xrFault(-1, "bad bandwidth")
		}
		m, _, err := rg.Mode()
		if err != nil {
			return fail(err)
		}
		if err := rg.SetMode(m, int(bw)); err != nil {
			return fail(err)
		}
		return ok()

	case "rig.get_ptt":
		on, err := rg.PTT()
		if err != nil {
			return fail(err)
		}
		return xrResponse(xrInt(b2i(on)))
	case "rig.set_ptt", "rig.set_ptt_fast", "rig.set_verify_ptt":
		v, has := arg()
		if !has {
			return xrFault(-1, "missing argument")
		}
		on := v.str() != "0" && !strings.EqualFold(v.str(), "false")
		var err error
		if on {
			err = g.Hub.AcquirePTT(owner)
		} else {
			err = g.Hub.ReleasePTT(owner)
		}
		if err != nil {
			log.Printf("%s PTT request: %v", owner, err)
			return fail(err)
		}
		return ok()

	case "rig.get_DBM":
		s, err := rg.Strength()
		if err != nil {
			return fail(err)
		}
		return xrResponse(xrInt(s - 73)) // S9 = -73 dBm
	case "rig.get_smeter":
		s, err := rg.Strength()
		if err != nil {
			return fail(err)
		}
		// flrig's scale: 0..100, S9 at 50, S9+60 dB at 100.
		v := 50 + s*50/60
		if s < 0 {
			v = 50 + s*50/54
		}
		return xrResponse(xrInt(max(0, min(100, v))))
	case "rig.get_pwrmeter_scale":
		return xrResponse(xrString("1"))
	}
	return xrFault(-32601, "unknown method name: "+c.Method)
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}
