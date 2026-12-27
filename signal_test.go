package main

import (
	"encoding/json"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// signalling serves a copy of the PHP script and returns a function that
// calls it, and the folder the copy lives in.
func signalling(t *testing.T, env ...string) (func(method, query, body string) (int, map[string]any), string) {
	if _, err := exec.LookPath("php"); err != nil {
		t.Skip("php is not installed")
	}
	dir := t.TempDir()
	script, err := os.ReadFile("site/api.php")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "api.php"), script, 0o600); err != nil {
		t.Fatal(err)
	}
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := l.Addr().String()
	l.Close()
	cmd := exec.Command("php", "-S", addr, "-t", dir)
	cmd.Env = append(os.Environ(), env...)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cmd.Process.Kill(); _ = cmd.Wait() })
	for end := time.Now().Add(3 * time.Second); ; time.Sleep(20 * time.Millisecond) {
		if c, err := net.Dial("tcp", addr); err == nil {
			c.Close()
			break
		}
		if time.Now().After(end) {
			t.Fatal("php did not start")
		}
	}
	return func(method, query, body string) (int, map[string]any) {
		req, _ := http.NewRequest(method, "http://"+addr+"/"+query, strings.NewReader(body))
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		raw, _ := io.ReadAll(resp.Body)
		var out map[string]any
		_ = json.Unmarshal(raw, &out)
		return resp.StatusCode, out
	}, dir
}

const sigStation = "AAAAAAAAAAAAAAAAAAAAAA"

func TestSignalRoundTrip(t *testing.T) {
	call, dir := signalling(t)
	if code, out := call("GET", "api.php?a=poll&station="+sigStation, ""); code != 200 || len(out) != 0 {
		t.Fatalf("empty poll: %d %v", code, out)
	}
	code, out := call("POST", "api.php?a=offer&station="+sigStation, `{"v":1,"sdp":"O","mac":"m"}`)
	sid, _ := out["sid"].(string)
	if code != 200 || len(sid) != 22 {
		t.Fatalf("offer: %d %v", code, out)
	}

	// The files on disk give nothing away when asked for directly.
	files, _ := filepath.Glob(filepath.Join(dir, "data", "*.offer.php"))
	if len(files) != 1 {
		t.Fatalf("stored offers: %v", files)
	}
	name := "data/" + filepath.Base(files[0])
	resp, err := exec.Command("php", files[0]).Output()
	if err != nil || len(resp) != 0 {
		t.Errorf("%s shows %q (%v)", name, resp, err)
	}

	code, out = call("GET", "api.php?a=poll&station="+sigStation, "")
	offer, _ := out["offer"].(map[string]any)
	if code != 200 || out["sid"] != sid || offer["sdp"] != "O" || offer["mac"] != "m" {
		t.Fatalf("poll: %d %v", code, out)
	}
	if _, out := call("GET", "api.php?a=poll&station="+sigStation, ""); len(out) != 0 {
		t.Errorf("handed out twice: %v", out)
	}
	q := "api.php?a=answer&station=" + sigStation + "&sid=" + sid
	if _, out := call("GET", q, ""); len(out) != 0 {
		t.Errorf("answer before there is one: %v", out)
	}
	if code, _ := call("POST", q, `{"v":1,"sdp":"A","mac":"n"}`); code != 200 {
		t.Fatalf("answer: %d", code)
	}
	code, out = call("GET", q, "")
	answer, _ := out["answer"].(map[string]any)
	if code != 200 || answer["sdp"] != "A" {
		t.Fatalf("get answer: %d %v", code, out)
	}
	if _, out := call("GET", q, ""); len(out) != 0 {
		t.Errorf("answer handed out twice: %v", out)
	}
}

func TestSignalRefuses(t *testing.T) {
	call, _ := signalling(t)
	ok := `{"v":1,"sdp":"O","mac":"m"}`
	for _, c := range []struct {
		name, method, query, body string
		code                      int
	}{
		{"short station", "POST", "api.php?a=offer&station=AAA", ok, 400},
		{"path in station", "GET", "api.php?a=poll&station=../../../etc/passwd0000", "", 400},
		{"no action", "GET", "api.php?station=" + sigStation, "", 400},
		{"not JSON", "POST", "api.php?a=offer&station=" + sigStation, "x", 400},
		{"too large", "POST", "api.php?a=offer&station=" + sigStation, `{"sdp":"` + strings.Repeat("a", 17000) + `"}`, 413},
		{"bad sid", "GET", "api.php?a=answer&station=" + sigStation + "&sid=x", "", 400},
		{"answer to nothing", "POST", "api.php?a=answer&station=" + sigStation + "&sid=" + sigStation, ok, 404},
	} {
		if code, _ := call(c.method, c.query, c.body); code != c.code {
			t.Errorf("%s: %d, want %d", c.name, code, c.code)
		}
	}
	// A station cannot be flooded: only a few offers wait.
	last := 0
	for range 8 {
		last, _ = call("POST", "api.php?a=offer&station="+sigStation, ok)
	}
	if last != 429 {
		t.Errorf("eighth waiting offer: %d", last)
	}
}

func TestSignalExpiryAndRate(t *testing.T) {
	call, dir := signalling(t, "RIGWAY_TTL=1", "RIGWAY_RATE=5")
	call("POST", "api.php?a=offer&station="+sigStation, `{"v":1,"sdp":"O","mac":"m"}`)
	time.Sleep(2100 * time.Millisecond)
	if _, out := call("GET", "api.php?a=poll&station="+sigStation, ""); len(out) != 0 {
		t.Errorf("an old offer was handed out: %v", out)
	}
	last := 0
	for range 6 {
		last, _ = call("GET", "api.php?a=poll&station="+sigStation, "")
	}
	if last != 429 {
		t.Errorf("over the rate limit: %d", last)
	}
	names, _ := filepath.Glob(filepath.Join(dir, "data", "*"))
	for _, n := range names {
		if strings.Contains(n, "127.0.0.1") {
			t.Errorf("an address is stored in a file name: %s", n)
		}
	}
}
