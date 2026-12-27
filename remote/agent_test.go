package remote

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/pion/webrtc/v4"

	"github.com/hg0mv/Rigway/audio"
	"github.com/hg0mv/Rigway/hub"
	"github.com/hg0mv/Rigway/rig"
)

func freePort(t *testing.T) int {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port
}

func dummyHub(t *testing.T) *hub.Hub {
	if _, err := exec.LookPath("rigctld"); err != nil {
		t.Skip("rigctld is not installed")
	}
	d, err := rig.StartDaemon(context.Background(), rig.DaemonConfig{Model: 1, PTTType: "RIG", Port: freePort(t)})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(d.Stop)
	h := hub.New(rig.NewClient(d.Addr))
	ctx, cancel := context.WithCancel(context.Background())
	go h.Run(ctx, 50*time.Millisecond)
	t.Cleanup(func() { cancel(); h.Close(); h.Rig().Close() })
	return h
}

// signalling serves the real PHP script.
func signalling(t *testing.T) string {
	if _, err := exec.LookPath("php"); err != nil {
		t.Skip("php is not installed")
	}
	script, err := filepath.Abs("../site")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	raw, err := os.ReadFile(filepath.Join(script, "api.php"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "api.php"), raw, 0o600); err != nil {
		t.Fatal(err)
	}
	addr := fmt.Sprintf("127.0.0.1:%d", freePort(t))
	cmd := exec.Command("php", "-S", addr, "-t", dir)
	cmd.Env = append(os.Environ(), "RIGWAY_RATE=100000")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cmd.Process.Kill(); _ = cmd.Wait() })
	for end := time.Now().Add(3 * time.Second); ; time.Sleep(20 * time.Millisecond) {
		if c, err := net.Dial("tcp", addr); err == nil {
			c.Close()
			return "http://" + addr
		}
		if time.Now().After(end) {
			t.Fatal("php did not start")
		}
	}
}

// station is an agent with a dummy radio, paired through the PHP script.
func station(t *testing.T) (*Agent, *atomic.Pointer[hub.Hub], Settings) {
	a, cur, _, s := stationWithSound(t)
	return a, cur, s
}

// stationWithSound also gives the place of the sound engine, empty at first.
func stationWithSound(t *testing.T) (*Agent, *atomic.Pointer[hub.Hub], *atomic.Pointer[audio.Engine], Settings) {
	var cur atomic.Pointer[hub.Hub]
	var snd atomic.Pointer[audio.Engine]
	cur.Store(dummyHub(t))
	a := NewAgent(cur.Load, snd.Load)
	a.every, a.silence, a.loopback = 100*time.Millisecond, 400*time.Millisecond, true
	s := Settings{Enabled: true, Secret: NewSecret(), Server: signalling(t)}
	a.Apply(s)
	t.Cleanup(func() { a.Apply(Settings{}) })
	return a, &cur, &snd, s
}

type phone struct {
	pc    *webrtc.PeerConnection
	dc    *webrtc.DataChannel
	msgs  chan map[string]any
	voice *webrtc.TrackLocalStaticSample // what the phone says
	heard chan []byte                    // payloads of the radio's sound
}

// dial does what the phone page does, with the given secret. It returns nil if
// Rigway does not answer.
func dial(t *testing.T, s Settings, secret string) *phone {
	t.Helper()
	var se webrtc.SettingEngine
	se.SetIncludeLoopbackCandidate(true)
	pc, err := webrtc.NewAPI(webrtc.WithSettingEngine(se)).NewPeerConnection(webrtc.Configuration{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { pc.Close() })
	dc, err := pc.CreateDataChannel("ctl", nil)
	if err != nil {
		t.Fatal(err)
	}
	p := &phone{pc: pc, dc: dc, msgs: make(chan map[string]any, 200), heard: make(chan []byte, 1000)}
	p.voice, err = webrtc.NewTrackLocalStaticSample(webrtc.RTPCodecCapability{MimeType: webrtc.MimeTypePCMU, ClockRate: 8000}, "audio", "phone")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pc.AddTransceiverFromTrack(p.voice, webrtc.RTPTransceiverInit{Direction: webrtc.RTPTransceiverDirectionSendrecv}); err != nil {
		t.Fatal(err)
	}
	pc.OnTrack(func(tr *webrtc.TrackRemote, _ *webrtc.RTPReceiver) {
		for {
			packet, _, err := tr.ReadRTP()
			if err != nil {
				return
			}
			if tr.Codec().MimeType == webrtc.MimeTypePCMU {
				select {
				case p.heard <- packet.Payload:
				default:
				}
			}
		}
	})
	opened := make(chan struct{})
	dc.OnOpen(func() { close(opened) })
	dc.OnMessage(func(m webrtc.DataChannelMessage) {
		var v map[string]any
		if json.Unmarshal(m.Data, &v) == nil {
			select {
			case p.msgs <- v:
			default:
			}
		}
	})
	offer, err := pc.CreateOffer(nil)
	if err != nil {
		t.Fatal(err)
	}
	done := webrtc.GatheringCompletePromise(pc)
	if err := pc.SetLocalDescription(offer); err != nil {
		t.Fatal(err)
	}
	<-done
	sdp := pc.LocalDescription().SDP
	mac := OfferMAC(secret, sdp)
	body, _ := json.Marshal(signal{V: 1, SDP: sdp, MAC: mac})
	url := s.Server + "/api.php?station=" + Station(s.Secret)
	resp, err := http.Post(url+"&a=offer", "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	var posted struct{ SID string }
	err = json.NewDecoder(resp.Body).Decode(&posted)
	resp.Body.Close()
	if err != nil || posted.SID == "" {
		t.Fatalf("offer not taken: %v", err)
	}
	for end := time.Now().Add(3 * time.Second); time.Now().Before(end); time.Sleep(50 * time.Millisecond) {
		resp, err := http.Get(url + "&a=answer&sid=" + posted.SID)
		if err != nil {
			t.Fatal(err)
		}
		raw, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		var got struct{ Answer *signal }
		if json.Unmarshal(raw, &got) != nil || got.Answer == nil {
			continue
		}
		if got.Answer.MAC != AnswerMAC(secret, mac, got.Answer.SDP) {
			t.Fatal("answer with a bad MAC")
		}
		if err := pc.SetRemoteDescription(webrtc.SessionDescription{Type: webrtc.SDPTypeAnswer, SDP: got.Answer.SDP}); err != nil {
			t.Fatal(err)
		}
		select {
		case <-opened:
			return p
		case <-time.After(10 * time.Second):
			t.Fatal("the channel did not open")
		}
	}
	return nil
}

func (p *phone) send(t *testing.T, v string) {
	t.Helper()
	if err := p.dc.SendText(v); err != nil {
		t.Fatal(err)
	}
}

// await waits for a message that satisfies ok.
func (p *phone) await(t *testing.T, what string, ok func(map[string]any) bool) map[string]any {
	t.Helper()
	end := time.After(5 * time.Second)
	var last []map[string]any // what did come, if the awaited one does not
	for {
		select {
		case m := <-p.msgs:
			if ok(m) {
				return m
			}
			last = append(last[max(0, len(last)-3):], m)
		case <-end:
			t.Fatalf("no %s; the last messages: %v", what, last)
			return nil
		}
	}
}

func hasState(key string, want any) func(map[string]any) bool {
	return func(m map[string]any) bool {
		st, _ := m["state"].(map[string]any)
		return m["t"] == "state" && st[key] == want
	}
}

func owner(h *hub.Hub, want bool, d time.Duration) bool {
	for end := time.Now().Add(d); (h.PTTOwner() != "") != want; time.Sleep(20 * time.Millisecond) {
		if time.Now().After(end) {
			return false
		}
	}
	return true
}

func TestPhoneTunesAndTransmits(t *testing.T) {
	a, cur, s := station(t)
	h := cur.Load()
	p := dial(t, s, s.Secret)
	if p == nil {
		t.Fatal("no answer")
	}
	hello := p.await(t, "hello", func(m map[string]any) bool { return m["t"] == "hello" })
	you, _ := hello["you"].(string)
	if hello["v"] != float64(1) || you == "" || hello["version"] == "" {
		t.Fatalf("hello: %v", hello)
	}
	p.send(t, `{"t":"freq","hz":14074000}`)
	p.await(t, "new frequency", hasState("freq", float64(14074000)))
	p.send(t, `{"t":"mode","mode":"USB","passband":2400}`)
	p.await(t, "new mode", hasState("mode", "USB"))
	p.send(t, `{"t":"freq","hz":1}`)
	p.await(t, "range error", func(m map[string]any) bool {
		e, _ := m["error"].(map[string]any)
		return m["t"] == "error" && e["code"] == "err.freq_range"
	})

	p.send(t, `{"t":"ptt","on":true}`)
	p.await(t, "own PTT", hasState("pttOwner", you))
	for range 8 {
		time.Sleep(100 * time.Millisecond)
		p.send(t, `{"t":"alive"}`)
	}
	if h.PTTOwner() != you {
		t.Fatalf("beats did not hold the PTT: %q", h.PTTOwner())
	}
	if !owner(h, false, 2*time.Second) {
		t.Fatal("silence did not release")
	}

	p.send(t, `{"t":"ptt","on":true}`)
	if !owner(h, true, 2*time.Second) {
		t.Fatal("not keyed")
	}
	p.pc.Close()
	if !owner(h, false, 2*time.Second) {
		t.Fatal("closing did not release")
	}
	if n, err := a.Status(); err != nil || n > 1 {
		t.Errorf("status %d, %v", n, err)
	}
}

func TestStrangerGetsNoAnswer(t *testing.T) {
	a, _, s := station(t)
	if dial(t, s, NewSecret()) != nil {
		t.Fatal("answered an offer made without the secret")
	}
	if n, _ := a.Status(); n != 0 {
		t.Errorf("%d sessions", n)
	}
}

func TestRevokingReleases(t *testing.T) {
	a, cur, s := station(t)
	p := dial(t, s, s.Secret)
	p.send(t, `{"t":"ptt","on":true}`)
	h := cur.Load()
	if !owner(h, true, 2*time.Second) {
		t.Fatal("not keyed")
	}
	s.Secret = NewSecret()
	a.Apply(s)
	if h.PTTOwner() != "" {
		t.Fatal("still transmitting after the pairing was revoked")
	}
	if n, _ := a.Status(); n != 0 {
		t.Errorf("%d sessions", n)
	}
}

func TestSessionsFollowTheRadio(t *testing.T) {
	_, cur, s := station(t)
	old := cur.Load()
	p := dial(t, s, s.Secret)
	p.send(t, `{"t":"ptt","on":true}`)
	if !owner(old, true, 2*time.Second) {
		t.Fatal("not keyed")
	}
	next := dummyHub(t)
	cur.Store(next)
	if !owner(old, false, 2*time.Second) {
		t.Fatal("the old radio stayed keyed")
	}
	p.send(t, `{"t":"freq","hz":7074000}`)
	p.await(t, "state of the new radio", hasState("freq", float64(7074000)))
	if next.PTTOwner() != "" {
		t.Error("the new radio is keyed")
	}
}

func TestServerTroubleIsReportedAndSurvived(t *testing.T) {
	var cur atomic.Pointer[hub.Hub]
	a := NewAgent(cur.Load, nil)
	a.every = 50 * time.Millisecond
	var broken atomic.Bool
	broken.Store(true)
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if broken.Load() {
			http.Error(w, "<html>oops</html>", http.StatusBadGateway)
			return
		}
		_, _ = w.Write([]byte("{}"))
	})
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go func() { _ = http.Serve(l, mux) }()
	defer l.Close()
	a.Apply(Settings{Enabled: true, Secret: NewSecret(), Server: "http://" + l.Addr().String()})
	defer a.Apply(Settings{})
	wait := func(failing bool) bool {
		for end := time.Now().Add(3 * time.Second); time.Now().Before(end); time.Sleep(20 * time.Millisecond) {
			if _, err := a.Status(); (err != nil) == failing {
				return true
			}
		}
		return false
	}
	if !wait(true) {
		t.Fatal("no error reported")
	}
	broken.Store(false)
	if !wait(false) {
		t.Fatal("did not recover")
	}
}

// A paired phone that misbehaves must not take Rigway down, perhaps while the
// radio is transmitting.
func TestASecondChannelChangesNothing(t *testing.T) {
	_, cur, s := station(t)
	p := dial(t, s, s.Secret)
	p.await(t, "hello", func(m map[string]any) bool { return m["t"] == "hello" })
	second, err := p.pc.CreateDataChannel("ctl", nil)
	if err != nil {
		t.Fatal(err)
	}
	second.OnOpen(func() { _ = second.SendText(`{"t":"freq","hz":3573000}`) })
	p.send(t, `{"t":"ptt","on":true}`)
	h := cur.Load()
	if !owner(h, true, 2*time.Second) {
		t.Fatal("not keyed")
	}
	time.Sleep(500 * time.Millisecond)
	if f := h.Snapshot().Freq; f == 3573000 {
		t.Error("the second channel was obeyed")
	}
}

// Reloading the page leaves attempts behind that never open; they must not
// keep the phone itself out.
func TestAbandonedAttemptsMakeRoom(t *testing.T) {
	a, _, s := station(t)
	for range maxSessions {
		abandon(t, s)
	}
	if n, _ := a.Status(); n != maxSessions {
		t.Fatalf("%d attempts waiting", n)
	}
	p := dial(t, s, s.Secret)
	if p == nil {
		t.Fatal("no answer while abandoned attempts wait")
	}
	p.await(t, "hello", func(m map[string]any) bool { return m["t"] == "hello" })
}

// abandon offers like a phone and leaves before using the answer.
func abandon(t *testing.T, s Settings) {
	t.Helper()
	pc, err := webrtc.NewPeerConnection(webrtc.Configuration{})
	if err != nil {
		t.Fatal(err)
	}
	defer pc.Close()
	if _, err := pc.CreateDataChannel("ctl", nil); err != nil {
		t.Fatal(err)
	}
	offer, err := pc.CreateOffer(nil)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := json.Marshal(signal{V: 1, SDP: offer.SDP, MAC: OfferMAC(s.Secret, offer.SDP)})
	url := s.Server + "/api.php?station=" + Station(s.Secret)
	resp, err := http.Post(url+"&a=offer", "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	var posted struct{ SID string }
	err = json.NewDecoder(resp.Body).Decode(&posted)
	resp.Body.Close()
	if err != nil {
		t.Fatal(err)
	}
	for end := time.Now().Add(3 * time.Second); time.Now().Before(end); time.Sleep(50 * time.Millisecond) {
		resp, err := http.Get(url + "&a=answer&sid=" + posted.SID)
		if err != nil {
			t.Fatal(err)
		}
		raw, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if bytes.Contains(raw, []byte(`"answer"`)) {
			return
		}
	}
	t.Fatal("the abandoned offer got no answer")
}

// A shared hosting was seen to answer 502 to every POST that does not say
// what it carries: the phone's offer arrived, Rigway's answer never did.
func TestPostsSayTheirContentType(t *testing.T) {
	var got string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r.Header.Get("Content-Type")
		_, _ = w.Write([]byte("{}"))
	}))
	defer srv.Close()
	var out struct{}
	if err := NewAgent(nil, nil).call(context.Background(), srv.URL, signal{V: 1}, &out); err != nil {
		t.Fatal(err)
	}
	if got != "application/json" {
		t.Errorf("Content-Type %q", got)
	}
}
