package hub

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/hg0mv/Rigway/rig"
)

func TestParseCall(t *testing.T) {
	// Exactly what Hamlib's FLRig backend sends (processing instruction,
	// untyped and typed values).
	body := "<?xml version=\"1.0\"?>\r\n<?clientid=\"hamlib(0)\"?>\r\n<methodCall><methodName>rig.set_vfoA</methodName>\r\n" +
		"<params><param><value><double>14074000</double></value></param></params></methodCall>\r\n"
	c, err := parseCall([]byte(body))
	if err != nil {
		t.Fatal(err)
	}
	if c.Method != "rig.set_vfoA" || len(c.Params) != 1 || c.Params[0].str() != "14074000" {
		t.Fatalf("got %+v", c)
	}
	c, err = parseCall([]byte(`<methodCall><methodName>rig.set_mode</methodName><params><param><value>DATA-U</value></param></params></methodCall>`))
	if err != nil || c.Params[0].str() != "DATA-U" {
		t.Fatalf("untyped value: %+v %v", c, err)
	}
	if m, ok := flrigToHamlib("DATA-U"); !ok || m != "PKTUSB" {
		t.Fatalf("DATA-U -> %q", m)
	}
	if hamlibToFlrig("CWR") != "CW-R" {
		t.Fatal("CWR")
	}
}

func startFlrigTest(t *testing.T) (*Hub, string, func()) {
	t.Helper()
	if _, err := exec.LookPath("rigctld"); err != nil {
		t.Skip("rigctld nincs telepítve")
	}
	ctx, cancel := context.WithCancel(context.Background())
	d, err := rig.StartDaemon(ctx, rig.DaemonConfig{Model: 1, PTTType: "RIG", Port: freePort(t)})
	if err != nil {
		cancel()
		t.Fatal(err)
	}
	h := New(rig.NewClient(d.Addr))
	go h.Run(ctx, 50*time.Millisecond)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	g := &FlrigGateway{Hub: h, Xcvr: "Dummy", Idle: 500 * time.Millisecond}
	go g.Serve(ln)
	return h, ln.Addr().String(), func() { ln.Close(); h.Rig().Close(); d.Stop(); cancel() }
}

func xmlrpc(t *testing.T, addr, method, param string) string {
	t.Helper()
	body := "<?xml version=\"1.0\"?>\r\n<methodCall><methodName>" + method + "</methodName>\r\n"
	if param != "" {
		body += "<params><param><value>" + param + "</value></param></params>"
	}
	body += "</methodCall>\r\n"
	resp, err := http.Post("http://"+addr+"/RPC2", "text/xml", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return string(b)
}

func TestFlrigGateway(t *testing.T) {
	h, addr, stop := startFlrigTest(t)
	defer stop()

	if r := xmlrpc(t, addr, "rig.set_vfoA", "<double>7074000</double>"); strings.Contains(r, "fault") {
		t.Fatal(r)
	}
	if r := xmlrpc(t, addr, "rig.get_vfoA", ""); !strings.Contains(r, "<value>7074000</value>") {
		t.Fatalf("get_vfoA: %s", r)
	}
	if r := xmlrpc(t, addr, "rig.set_mode", "DATA-U"); strings.Contains(r, "fault") {
		t.Fatal(r)
	}
	if r := xmlrpc(t, addr, "rig.get_modeA", ""); !strings.Contains(r, "<value>DATA-U</value>") {
		t.Fatalf("get_modeA: %s", r)
	}
	if r := xmlrpc(t, addr, "rig.get_modeB", ""); !strings.Contains(r, "unknown") {
		t.Fatalf("unsupported methods must say unknown: %s", r)
	}
	if !strings.HasSuffix(xmlrpc(t, addr, "rig.get_AB", ""), "</methodResponse>\r\n") {
		t.Fatal("Hamlib needs a newline after </methodResponse>")
	}

	// PTT goes through the hub's lock.
	if err := h.AcquirePTT("web:x"); err != nil {
		t.Fatal(err)
	}
	if r := xmlrpc(t, addr, "rig.set_ptt", "<i4>1</i4>"); !strings.Contains(r, "fault") {
		t.Fatalf("flrig must not key while the web transmits: %s", r)
	}
	h.ReleasePTT("web:x")
	if r := xmlrpc(t, addr, "rig.set_ptt", "<i4>1</i4>"); strings.Contains(r, "fault") {
		t.Fatal(r)
	}
	if !strings.HasPrefix(h.PTTOwner(), "flrig@") {
		t.Fatalf("owner %q", h.PTTOwner())
	}
	// A silent transmitting client is unkeyed after Idle.
	deadline := time.Now().Add(3 * time.Second)
	for h.PTTOwner() != "" && time.Now().Before(deadline) {
		time.Sleep(50 * time.Millisecond)
	}
	if on, _ := h.Rig().PTT(); on || h.PTTOwner() != "" {
		t.Fatal("silent flrig client should be unkeyed")
	}
}

// Hamlib's own FLRig backend (rigctl -m 4) is the client most programs use.
func TestFlrigWithHamlibClient(t *testing.T) {
	if _, err := exec.LookPath("rigctl"); err != nil {
		t.Skip("rigctl nincs telepítve")
	}
	h, addr, stop := startFlrigTest(t)
	defer stop()
	run := func(args ...string) string {
		t.Helper()
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		out, err := exec.CommandContext(ctx, "rigctl", append([]string{"-m", "4", "-r", addr}, args...)...).CombinedOutput()
		if err != nil {
			t.Fatalf("rigctl %v: %v\n%s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	run("F", "14074000", "M", "PKTUSB", "2400")
	if f, _ := h.Rig().Freq(); f != 14074000 {
		t.Fatalf("freq %d", f)
	}
	if m, _, _ := h.Rig().Mode(); m != "PKTUSB" {
		t.Fatalf("mode %q", m)
	}
	out := run("f", "m")
	if !strings.Contains(out, "14074000") || !strings.Contains(out, "PKTUSB") {
		t.Fatalf("rigctl read back:\n%s", out)
	}
	run("T", "1")
	if !strings.HasPrefix(h.PTTOwner(), "flrig@") {
		t.Fatalf("owner after T 1: %q", h.PTTOwner())
	}
	if out := run("t"); !strings.HasSuffix(out, "1") {
		t.Fatalf("t: %s", out)
	}
	run("T", "0")
	if h.PTTOwner() != "" {
		t.Fatal(fmt.Sprintf("owner after T 0: %q", h.PTTOwner()))
	}
}
