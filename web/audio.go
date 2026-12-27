package web

import (
	"context"
	"github.com/hg0mv/Rigway/msg"
	"net/http"
	"time"

	"github.com/coder/websocket"

	"github.com/hg0mv/Rigway/audio"
	"github.com/hg0mv/Rigway/hub"
)

// audioHandler streams RX audio to the browser as binary WebSocket messages
// (16-bit little-endian mono PCM at audio.Rate) and accepts TX audio in the
// same format. TX audio is only passed to the radio while this browser holds
// the PTT, so an open microphone can never key or feed the radio by itself.
func audioHandler(h *hub.Hub, eng *audio.Engine) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.URL.Query().Get("id")
		if !validID.MatchString(id) {
			msg.Write(w, http.StatusBadRequest, msg.New("err.bad_id"))
			return
		}
		if eng == nil {
			msg.Write(w, http.StatusServiceUnavailable, msg.New("audio.disabled"))
			return
		}
		c, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		defer c.CloseNow()
		c.SetReadLimit(64 << 10)
		owner := "web:" + id
		ctx, cancel := context.WithCancel(r.Context())
		defer cancel()

		rx, unsub := eng.Subscribe()
		defer unsub()
		go func() {
			defer cancel()
			for frame := range rx {
				wctx, wcancel := context.WithTimeout(ctx, 2*time.Second)
				err := c.Write(wctx, websocket.MessageBinary, audio.Encode(frame))
				wcancel()
				if err != nil {
					return
				}
			}
		}()

		for {
			typ, data, err := c.Read(ctx)
			if err != nil {
				return
			}
			if typ != websocket.MessageBinary {
				continue
			}
			if h.PTTOwner() == owner {
				eng.Transmit(audio.Decode(data))
			}
		}
	}
}
