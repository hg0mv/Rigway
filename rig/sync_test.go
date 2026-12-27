package rig

import (
	"bufio"
	"io"
	"net"
	"strings"
	"testing"
	"time"
)

// Hamlib's rigctld has been seen to answer a command twice after it dropped a
// connection. Read as they come, every later reply would be the one before:
// a refused "stop transmitting" would look accepted.
func TestASecondAnswerIsNotTakenForTheNextOne(t *testing.T) {
	for name, pause := range map[string]time.Duration{"at once": 0, "a little later": 20 * time.Millisecond} {
		t.Run(name, func(t *testing.T) {
			ln, err := net.Listen("tcp", "127.0.0.1:0")
			if err != nil {
				t.Fatal(err)
			}
			defer ln.Close()
			go func() {
				for first := true; ; first = false {
					c, err := ln.Accept()
					if err != nil {
						return
					}
					go func(twice bool) {
						defer c.Close()
						rd := bufio.NewReader(c)
						for {
							line, err := rd.ReadString('\n')
							if err != nil {
								return
							}
							reply := map[string]string{
								"+f":   "get_freq:\nFrequency: 14074000\nRPRT 0\n",
								"+T 1": "set_ptt: 1\nRPRT 0\n",
								"+T 0": "set_ptt: 0\nRPRT -6\n",
							}[strings.TrimSpace(line)]
							_, _ = io.WriteString(c, reply)
							if twice {
								twice = false
								time.Sleep(pause)
								_, _ = io.WriteString(c, reply)
							}
						}
					}(first)
				}
			}()

			c := NewClient(ln.Addr().String())
			defer c.Close()
			if err := c.SetPTT(true); err != nil {
				t.Fatal(err)
			}
			time.Sleep(2 * pause)
			if err := c.SetPTT(false); err == nil {
				t.Error("a refused release was reported as done")
			}
			if f, err := c.Freq(); err != nil || f != 14074000 {
				t.Errorf("frequency %d, %v", f, err)
			}
		})
	}
}
