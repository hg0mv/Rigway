// Package rig talks to a Hamlib rigctld daemon over TCP using the
// extended response protocol ("+" prefix), where every reply ends
// with an "RPRT <code>" line. That makes replies easy to delimit.
package rig

import (
	"bufio"
	"fmt"
	"net"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Client is a single, serialized connection to rigctld.
type Client struct {
	addr string
	mu   sync.Mutex
	conn net.Conn
	rd   *bufio.Reader
}

// Error is a non-zero RPRT code returned by rigctld.
type Error struct {
	Cmd  string
	Code int
}

func (e *Error) Error() string { return fmt.Sprintf("rigctld %q: RPRT %d", e.Cmd, e.Code) }

func NewClient(addr string) *Client { return &Client{addr: addr} }

func (c *Client) connect() error {
	if c.conn != nil {
		return nil
	}
	conn, err := net.DialTimeout("tcp", c.addr, 3*time.Second)
	if err != nil {
		return err
	}
	c.conn, c.rd = conn, bufio.NewReader(conn)
	return nil
}

func (c *Client) reset() {
	if c.conn != nil {
		c.conn.Close()
	}
	c.conn, c.rd = nil, nil
}

// Close closes the underlying connection.
func (c *Client) Close() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.reset()
}

// Do sends one command (without the "+" prefix) and returns the value
// lines of the reply, i.e. without the echo line and the RPRT line.
// A broken connection is re-established and the command retried once;
// the commands used here (get/set freq, mode, PTT) are idempotent.
func (c *Client) Do(cmd string) ([]string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	lines, err := c.do(cmd)
	if _, isRig := err.(*Error); err != nil && !isRig {
		c.reset()
		lines, err = c.do(cmd)
	}
	return lines, err
}

func (c *Client) do(cmd string) ([]string, error) {
	// Anything already waiting answers no question of ours.
	if c.rd != nil && c.rd.Buffered() > 0 {
		c.reset()
	}
	if err := c.connect(); err != nil {
		return nil, err
	}
	_ = c.conn.SetDeadline(time.Now().Add(3 * time.Second))
	if _, err := fmt.Fprintf(c.conn, "+%s\n", cmd); err != nil {
		c.reset()
		return nil, err
	}
	var lines []string
	first := true
	for {
		line, err := c.rd.ReadString('\n')
		if err != nil {
			c.reset()
			return nil, err
		}
		line = strings.TrimRight(line, "\r\n")
		if strings.HasPrefix(line, "RPRT ") {
			code, _ := strconv.Atoi(strings.TrimSpace(line[5:]))
			if code != 0 {
				return lines, &Error{Cmd: cmd, Code: code}
			}
			return lines, nil
		}
		if first && strings.HasSuffix(strings.SplitN(line, " ", 2)[0], ":") {
			first = false // echo line, e.g. "get_freq:" or "set_freq: 7074000"
			// The reply to something else: the connection is out of step.
			if want := echo(cmd); want != "" && strings.TrimSpace(line) != want {
				c.reset()
				return nil, fmt.Errorf("rigctld answered %q to %q", line, cmd)
			}
			continue
		}
		first = false
		lines = append(lines, line)
	}
}

// The long names rigctld repeats at the head of a reply.
var longName = map[string]string{"f": "get_freq", "F": "set_freq", "m": "get_mode", "M": "set_mode",
	"t": "get_ptt", "T": "set_ptt", "l": "get_level"}

// echo is the first line of the reply to cmd, or "" if not known.
func echo(cmd string) string {
	short, args, _ := strings.Cut(cmd, " ")
	if longName[short] == "" {
		return ""
	}
	return strings.TrimSpace(longName[short] + ": " + args)
}

// value strips a "Key: " prefix if present.
func value(line string) string {
	if i := strings.Index(line, ": "); i >= 0 {
		return strings.TrimSpace(line[i+2:])
	}
	return strings.TrimSpace(line)
}

func (c *Client) Freq() (int64, error) {
	l, err := c.Do("f")
	if err != nil {
		return 0, err
	}
	if len(l) < 1 {
		return 0, fmt.Errorf("empty get_freq reply")
	}
	f, err := strconv.ParseFloat(value(l[0]), 64)
	return int64(f), err
}

func (c *Client) SetFreq(hz int64) error {
	_, err := c.Do(fmt.Sprintf("F %d", hz))
	return err
}

func (c *Client) Mode() (string, int, error) {
	l, err := c.Do("m")
	if err != nil {
		return "", 0, err
	}
	if len(l) < 2 {
		return "", 0, fmt.Errorf("short get_mode reply")
	}
	pb, _ := strconv.Atoi(value(l[1]))
	return value(l[0]), pb, nil
}

func (c *Client) SetMode(mode string, passband int) error {
	_, err := c.Do(fmt.Sprintf("M %s %d", mode, passband))
	return err
}

func (c *Client) PTT() (bool, error) {
	l, err := c.Do("t")
	if err != nil {
		return false, err
	}
	if len(l) < 1 {
		return false, fmt.Errorf("empty get_ptt reply")
	}
	return value(l[0]) != "0", nil
}

func (c *Client) SetPTT(on bool) error {
	v := 0
	if on {
		v = 1
	}
	_, err := c.Do(fmt.Sprintf("T %d", v))
	return err
}

// Strength returns the S-meter reading in dB relative to S9.
func (c *Client) Strength() (int, error) {
	l, err := c.Do("l STRENGTH")
	if err != nil {
		return 0, err
	}
	if len(l) < 1 {
		return 0, fmt.Errorf("empty get_level reply")
	}
	v, err := strconv.Atoi(value(l[0]))
	return v, err
}
