package remote

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"sync"
	"sync/atomic"
	"time"

	"github.com/pion/webrtc/v4"

	"github.com/hg0mv/Rigway/hub"
	"github.com/hg0mv/Rigway/msg"
	"github.com/hg0mv/Rigway/version"
)

// A phone that does not get through in this time is forgotten.
const connectWithin = 30 * time.Second

// session is one paired phone.
type session struct {
	a     *Agent
	pc    *webrtc.PeerConnection
	owner string      // its name at the PTT arbiter
	born  int64       // the order of arrival
	taken atomic.Bool // its channel has appeared
	up    atomic.Bool // and opened
	quit  chan struct{}
	once  sync.Once

	listening atomic.Bool // the phone wants to hear the radio
	spoken    atomic.Bool // its voice has been received

	mu     sync.Mutex // the radio it talks to, and its PTT there
	h      *hub.Hub
	watch  *hub.Watch
	closed bool
}

// command is what the phone page sends.
type command struct {
	T        string `json:"t"`
	Hz       int64  `json:"hz"`
	Mode     string `json:"mode"`
	Passband int    `json:"passband"`
	On       bool   `json:"on"`
}

// accept answers a verified offer and returns the complete answer SDP.
func (a *Agent) accept(ctx context.Context, s Settings, offer string) (string, error) {
	var se webrtc.SettingEngine
	se.SetIncludeLoopbackCandidate(a.loopback)
	pc, err := webrtc.NewAPI(webrtc.WithSettingEngine(se)).NewPeerConnection(a.config(s))
	if err != nil {
		return "", err
	}
	n := a.seq.Add(1)
	c := &session{a: a, pc: pc, quit: make(chan struct{}), born: n, owner: fmt.Sprintf("remote:%d", n)}
	a.mu.Lock()
	a.sessions[c] = struct{}{}
	a.mu.Unlock()

	opened := make(chan struct{})
	pc.OnDataChannel(func(dc *webrtc.DataChannel) {
		// One channel to a phone; anything further is not listened to.
		if dc.Label() != "ctl" || !c.taken.CompareAndSwap(false, true) {
			return
		}
		var once sync.Once
		dc.OnOpen(func() {
			once.Do(func() {
				c.up.Store(true)
				close(opened)
				log.Printf("%s: phone connected", c.owner)
				go c.report(dc)
			})
		})
		dc.OnMessage(func(m webrtc.DataChannelMessage) { c.obey(dc, m.Data) })
		dc.OnClose(c.close)
	})
	pc.OnTrack(func(t *webrtc.TrackRemote, _ *webrtc.RTPReceiver) {
		// One voice to a phone, as with the channel.
		if t.Kind() == webrtc.RTPCodecTypeAudio && c.spoken.CompareAndSwap(false, true) {
			c.speak(t)
		}
	})
	pc.OnConnectionStateChange(func(state webrtc.PeerConnectionState) {
		switch state {
		case webrtc.PeerConnectionStateDisconnected:
			c.unkey() // it may come back, but not transmitting
		case webrtc.PeerConnectionStateFailed, webrtc.PeerConnectionStateClosed:
			go c.close()
		}
	})
	go func() {
		select {
		case <-opened:
		case <-c.quit:
		case <-time.After(connectWithin):
			c.close()
		}
	}()

	sdp, err := answerTo(ctx, pc, offer, c.offerSound)
	if err != nil {
		c.close()
	}
	return sdp, err
}

// answerTo answers offer; add puts in what the answer has of its own.
func answerTo(ctx context.Context, pc *webrtc.PeerConnection, offer string, add func() error) (string, error) {
	if err := pc.SetRemoteDescription(webrtc.SessionDescription{Type: webrtc.SDPTypeOffer, SDP: offer}); err != nil {
		return "", err
	}
	if err := add(); err != nil {
		return "", err
	}
	answer, err := pc.CreateAnswer(nil)
	if err != nil {
		return "", err
	}
	gathered := webrtc.GatheringCompletePromise(pc)
	if err := pc.SetLocalDescription(answer); err != nil {
		return "", err
	}
	// No trickle: the answer goes out whole. An unreachable STUN server
	// must not hold it back for ever.
	select {
	case <-gathered:
	case <-time.After(5 * time.Second):
	case <-ctx.Done():
		return "", ctx.Err()
	}
	return pc.LocalDescription().SDP, nil
}

// makeRoom says whether another phone may be answered. When all places are
// taken, the oldest attempt that never got through gives up its own: a
// reloaded page leaves such behind.
func (a *Agent) makeRoom() bool {
	a.mu.Lock()
	n := len(a.sessions)
	var stale *session
	for c := range a.sessions {
		if !c.up.Load() && (stale == nil || c.born < stale.born) {
			stale = c
		}
	}
	a.mu.Unlock()
	if n < maxSessions {
		return true
	}
	if stale == nil {
		return false
	}
	stale.close()
	return true
}

// radio gives the hub of the moment. When the setup has changed, the PTT on
// the old one is let go first. c.mu is held.
func (c *session) radio() *hub.Hub {
	h := c.a.cur()
	if h != c.h {
		if c.watch != nil {
			c.watch.Gone(c.owner)
		}
		c.h, c.watch = h, nil
		if h != nil {
			c.watch = hub.NewWatch(h, c.a.silence)
		}
	}
	return c.h
}

func send(dc *webrtc.DataChannel, v any) {
	raw, err := json.Marshal(v)
	if err == nil {
		_ = dc.SendText(string(raw))
	}
}

// hasSound says whether there is a sound device just now.
func (c *session) hasSound() bool { return c.a.sound != nil && c.a.sound() != nil }

// report greets the phone and then keeps it told about the radio.
func (c *session) report(dc *webrtc.DataChannel) {
	sounds := c.hasSound()
	send(dc, map[string]any{"t": "hello", "v": 1, "version": version.String(), "you": c.owner, "audio": sounds})
	look := time.NewTicker(500 * time.Millisecond)
	defer look.Stop()
	var h *hub.Hub
	var states <-chan hub.State
	cancel := func() {}
	defer func() { cancel() }()
	for {
		c.mu.Lock()
		now := c.radio()
		c.mu.Unlock()
		if now != h && now != nil {
			cancel()
			h = now
			states, cancel = h.Subscribe()
		}
		select {
		case <-c.quit:
			return
		case <-look.C:
			// The sound device may start after the phone connects, or change.
			if now := c.hasSound(); now != sounds {
				sounds = now
				send(dc, map[string]any{"t": "audio", "on": sounds})
			}
		case s, ok := <-states:
			if !ok {
				states = nil // that radio is gone; the next look finds its successor
				continue
			}
			send(dc, map[string]any{"t": "state", "state": s})
		}
	}
}

// obey carries out one command of the phone.
func (c *session) obey(dc *webrtc.DataChannel, data []byte) {
	var cmd command
	if len(data) > 4096 || json.Unmarshal(data, &cmd) != nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	h := c.radio()
	if h == nil || c.closed {
		return
	}
	var err error
	switch cmd.T {
	case "freq":
		err = h.Tune(cmd.Hz)
	case "mode":
		err = h.SetModeChecked(cmd.Mode, cmd.Passband)
	case "ptt":
		if cmd.On {
			err = c.watch.Key(c.owner)
		} else if err = c.watch.Unkey(c.owner); errors.Is(err, hub.ErrPTTBusy) {
			err = nil // letting go of what another holds is no news
		}
	case "alive":
		c.watch.Beat(c.owner)
	case "audio":
		c.listening.Store(cmd.On)
	}
	if err != nil {
		send(dc, map[string]any{"t": "error", "error": msg.From(err)})
	}
}

// unkey releases the phone's PTT, if it holds it.
func (c *session) unkey() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.watch != nil {
		c.watch.Gone(c.owner)
	}
}

// close ends the session; when it returns, the phone holds no PTT.
func (c *session) close() {
	c.once.Do(func() {
		c.mu.Lock()
		c.closed = true
		if c.watch != nil {
			c.watch.Gone(c.owner)
		}
		c.mu.Unlock()
		close(c.quit)
		c.a.mu.Lock()
		delete(c.a.sessions, c)
		c.a.mu.Unlock()
		log.Printf("%s: phone disconnected", c.owner)
		go func() { _ = c.pc.Close() }()
	})
}
