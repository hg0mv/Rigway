package access

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func newStore(t *testing.T) (*Store, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "rigway", "auth.json")
	return OpenStore(path), path
}

func setPassword(t *testing.T, s *Store, pw string) {
	t.Helper()
	if err := s.SetPassword(pw); err != nil {
		t.Fatal(err)
	}
}

func session(t *testing.T, s *Store, now time.Time) string {
	t.Helper()
	tok, err := s.NewSession(now)
	if err != nil {
		t.Fatal(err)
	}
	return tok
}

func TestNoPasswordByDefault(t *testing.T) {
	s, _ := newStore(t)
	if s.Enabled() || s.Check("") || s.Valid("", time.Now()) {
		t.Fatal("jelszó nélkül nem lehet belépni")
	}
	if _, err := s.NewSession(time.Now()); err == nil {
		t.Fatal("jelszó nélkül munkamenet jött létre")
	}
}

func TestSetAndCheck(t *testing.T) {
	s, path := newStore(t)
	setPassword(t, s, "hosszú jelszó")
	if !s.Enabled() || !s.Check("hosszú jelszó") || s.Check("más jelszó") {
		t.Fatal("rossz ellenőrzés")
	}
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), "hosszú jelszó") {
		t.Fatal("a fájlban olvasható a jelszó")
	}
	if fi, _ := os.Stat(path); fi.Mode().Perm() != 0o600 {
		t.Fatalf("mód %o, want 600", fi.Mode().Perm())
	}
	setPassword(t, s, "")
	if s.Enabled() || s.Check("hosszú jelszó") {
		t.Fatal("a törölt jelszó még él")
	}
	setPassword(t, s, "") // removing a missing password is not an error
}

func TestPasswordLength(t *testing.T) {
	s, _ := newStore(t)
	if err := s.SetPassword("árvíztű"); err == nil { // 7 characters, 10 bytes
		t.Error("7 karakteres jelszó elfogadva")
	}
	if err := s.SetPassword("árvíztűr"); err != nil {
		t.Errorf("8 karakteres jelszó: %v", err)
	}
	err := s.SetPassword(strings.Repeat("a", 73))
	if err == nil || !strings.Contains(err.Error(), "72") {
		t.Errorf("73 bájtos jelszó: %v", err)
	}
	if !s.Check("árvíztűr") {
		t.Error("a hibás kísérlet elrontotta a régi jelszót")
	}
}

func TestSessions(t *testing.T) {
	s, path := newStore(t)
	setPassword(t, s, "titkos jelszó")
	now := time.Now()
	tok := session(t, s, now)
	if !s.Valid(tok, now) || !s.Valid(tok, now.Add(SessionLife-time.Minute)) {
		t.Fatal("a friss munkamenet nem érvényes")
	}
	if s.Valid(tok, now.Add(SessionLife+time.Minute)) {
		t.Fatal("a lejárt munkamenet érvényes")
	}
	// A later expiry, or any other change, must break the signature.
	for _, bad := range []string{"", "x", "9" + tok, tok + "A", tok[:len(tok)-1]} {
		if s.Valid(bad, now) {
			t.Errorf("módosított token érvényes: %q", bad)
		}
	}
	if !OpenStore(path).Valid(tok, now) {
		t.Fatal("újraindítás után a munkamenet elveszett")
	}
}

func TestPasswordChangeEndsSessions(t *testing.T) {
	s, _ := newStore(t)
	setPassword(t, s, "titkos jelszó")
	tok := session(t, s, time.Now())
	setPassword(t, s, "titkos jelszó") // even the same password again
	if s.Valid(tok, time.Now()) {
		t.Fatal("a régi munkamenet él")
	}
}

func TestCorruptFileFailsClosed(t *testing.T) {
	s, path := newStore(t)
	setPassword(t, s, "titkos jelszó")
	tok := session(t, s, time.Now())
	good, _ := os.ReadFile(path)
	noSecret := good[:strings.Index(string(good), `"secret"`)]
	for _, content := range []string{"szemét", "{}", strings.TrimRight(string(noSecret), ", \n") + "}"} {
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		if s.Enabled() || s.Check("titkos jelszó") || s.Valid(tok, time.Now()) {
			t.Errorf("sérült fájl mellett is beenged: %q", content)
		}
	}
}
