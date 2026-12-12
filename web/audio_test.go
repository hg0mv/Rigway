package web

import (
	"context"
	"net"
	"net/http/httptest"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/hg0mv/Rigway/audio"
	"github.com/hg0mv/Rigway/hub"
	"github.com/hg0mv/Rigway/rig"
)

func TestAudioOnlyTransmitsWithPTT(t *testing.T) {
	if _, err := exec.LookPath("rigctld"); err != nil {
		t.Skip("rigctld nincs telepítve")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	l, _ := net.Listen("tcp", "127.0.0.1:0")
	port := l.Addr().(*net.TCPAddr).Port
	l.Close()
	d, err := rig.StartDaemon(ctx, rig.DaemonConfig{Model: 1, PTTType: "RIG", Port: port})
	if err != nil {
		t.Fatal(err)
	}
	defer d.Stop()
	addr := d.Addr
	h := hub.New(rig.NewClient(addr))

	dev := audio.NewToneDevice()
	eng := audio.NewEngine(dev)
	if err := eng.Start(); err != nil {
		t.Fatal(err)
	}
	defer eng.Close()
	srv := httptest.NewServer(Handler(h, eng, nil))
	defer srv.Close()

	c, _, err := websocket.Dial(ctx, "ws"+strings.TrimPrefix(srv.URL, "http")+"/api/audio?id=tester", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer c.CloseNow()

	typ, data, err := c.Read(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if typ != websocket.MessageBinary || len(data) != 2*audio.FrameSamples {
		t.Fatalf("rx frame: type %v, %d bytes", typ, len(data))
	}

	frame := audio.Encode(make([]int16, audio.FrameSamples))
	_ = c.Write(ctx, websocket.MessageBinary, frame)
	time.Sleep(200 * time.Millisecond)
	if dev.Played() != 0 {
		t.Fatalf("TX audio reached the radio without PTT: %d samples", dev.Played())
	}

	if err := h.AcquirePTT("web:tester"); err != nil {
		t.Fatal(err)
	}
	_ = c.Write(ctx, websocket.MessageBinary, frame)
	deadline := time.Now().Add(2 * time.Second)
	for dev.Played() == 0 && time.Now().Before(deadline) {
		time.Sleep(20 * time.Millisecond)
	}
	if dev.Played() != audio.FrameSamples {
		t.Fatalf("TX audio with PTT: %d samples, want %d", dev.Played(), audio.FrameSamples)
	}

	// Another client's PTT must not let this browser's audio through.
	_ = h.ReleasePTT("web:tester")
	_ = h.AcquirePTT("cat#1")
	_ = c.Write(ctx, websocket.MessageBinary, frame)
	time.Sleep(200 * time.Millisecond)
	if dev.Played() != audio.FrameSamples {
		t.Fatalf("TX audio passed while another client transmits")
	}
	_ = h.ReleasePTT("cat#1")
}
