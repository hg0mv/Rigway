package remote

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/pion/webrtc/v4"

	"github.com/hg0mv/Rigway/audio"
	"github.com/hg0mv/Rigway/hub"
	"github.com/hg0mv/Rigway/msg"
)

const (
	maxSessions = 3
	maxBackoff  = time.Minute
)

// signal is an offer or an answer as the signalling server passes it on.
type signal struct {
	V   int    `json:"v"`
	SDP string `json:"sdp"`
	MAC string `json:"mac"`
}

// Agent waits for paired phones and serves them.
type Agent struct {
	cur    func() *hub.Hub      // the radio of the moment
	sound  func() *audio.Engine // and its sound, nil without a sound device
	client *http.Client

	// Changed by tests only.
	every, silence time.Duration
	loopback       bool

	apply    sync.Mutex // one Apply at a time
	stop     context.CancelFunc
	done     chan struct{}
	settings Settings

	mu       sync.Mutex
	sessions map[*session]struct{}
	err      *msg.Message
	seq      atomic.Int64
}

// NewAgent makes an agent that is off until Apply turns it on.
func NewAgent(cur func() *hub.Hub, sound func() *audio.Engine) *Agent {
	return &Agent{
		cur: cur, sound: sound, client: &http.Client{Timeout: 10 * time.Second},
		every: 5 * time.Second, silence: 2500 * time.Millisecond,
		sessions: map[*session]struct{}{},
	}
}

// Apply starts, stops or restarts remote access. When it returns, the
// sessions of the previous settings are closed and hold no PTT.
func (a *Agent) Apply(s Settings) {
	a.apply.Lock()
	defer a.apply.Unlock()
	if s == a.settings {
		return
	}
	a.settings = s
	if a.stop != nil {
		a.stop()
		<-a.done
		a.stop = nil
	}
	a.mu.Lock()
	open := make([]*session, 0, len(a.sessions))
	for c := range a.sessions {
		open = append(open, c)
	}
	a.err = nil
	a.mu.Unlock()
	for _, c := range open {
		c.close()
	}
	if !s.Enabled || s.Secret == "" {
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	a.stop, a.done = cancel, make(chan struct{})
	go a.run(ctx, s, a.done)
}

// Status tells how many phones are connected and what is wrong, if anything.
func (a *Agent) Status() (int, *msg.Message) {
	a.mu.Lock()
	defer a.mu.Unlock()
	return len(a.sessions), a.err
}

func (a *Agent) run(ctx context.Context, s Settings, done chan struct{}) {
	defer close(done)
	log.Printf("remote access on, through %s", s.Server)
	wait := a.every
	for {
		err := a.poll(ctx, s)
		if ctx.Err() != nil {
			log.Printf("remote access off")
			return
		}
		a.mu.Lock()
		if err != nil {
			if a.err == nil {
				log.Printf("remote access: %v", err)
			}
			a.err = msg.Wrap("remote.server_unreachable", err)
			wait = min(wait*2, max(maxBackoff, a.every))
		} else {
			a.err, wait = nil, a.every
		}
		a.mu.Unlock()
		select {
		case <-ctx.Done():
			log.Printf("remote access off")
			return
		case <-time.After(wait):
		}
	}
}

func endpoint(s Settings, query string) string {
	return strings.TrimRight(s.Server, "/") + "/api.php?station=" + Station(s.Secret) + "&" + query
}

// call talks to the signalling server; in is sent if not nil.
func (a *Agent) call(ctx context.Context, url string, in, out any) error {
	method, body := http.MethodGet, io.Reader(nil)
	if in != nil {
		raw, err := json.Marshal(in)
		if err != nil {
			return err
		}
		method, body = http.MethodPost, strings.NewReader(string(raw))
	}
	req, err := http.NewRequestWithContext(ctx, method, url, body)
	if err != nil {
		return err
	}
	if in != nil {
		req.Header.Set("Content-Type", "application/json") // some hostings insist
	}
	resp, err := a.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 64<<10)).Decode(out); err != nil {
		return fmt.Errorf("not a reply of the signalling script: %w", err)
	}
	return nil
}

// poll asks for a waiting offer and answers it.
func (a *Agent) poll(ctx context.Context, s Settings) error {
	var got struct {
		SID   string  `json:"sid"`
		Offer *signal `json:"offer"`
	}
	if err := a.call(ctx, endpoint(s, "a=poll"), nil, &got); err != nil || got.Offer == nil {
		return err
	}
	o := got.Offer
	// Only a paired phone can make this; its certificate is inside the SDP.
	if o.V != 1 || subtle.ConstantTimeCompare([]byte(o.MAC), []byte(OfferMAC(s.Secret, o.SDP))) != 1 {
		log.Printf("remote access: an offer without the pairing secret, ignored")
		return nil
	}
	if !a.makeRoom() {
		log.Printf("remote access: %d phones are connected already, offer ignored", maxSessions)
		return nil
	}
	answer, err := a.accept(ctx, s, o.SDP)
	if err != nil {
		log.Printf("remote access: cannot answer: %v", err)
		return nil
	}
	reply := signal{V: 1, SDP: answer, MAC: AnswerMAC(s.Secret, o.MAC, answer)}
	var out struct{}
	return a.call(ctx, endpoint(s, "a=answer&sid="+got.SID), reply, &out)
}

func (a *Agent) config(s Settings) webrtc.Configuration {
	var c webrtc.Configuration
	if s.STUN != "" {
		c.ICEServers = append(c.ICEServers, webrtc.ICEServer{URLs: []string{s.STUN}})
	}
	if s.TURN != "" {
		c.ICEServers = append(c.ICEServers, webrtc.ICEServer{URLs: []string{s.TURN}, Username: s.TURNUser, Credential: s.TURNPass})
	}
	return c
}
