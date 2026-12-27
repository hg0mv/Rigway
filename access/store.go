package access

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"
)

// SessionLife is how long a login lasts.
const SessionLife = 30 * 24 * time.Hour

const (
	minPasswordRunes = 8
	maxPasswordBytes = 72 // bcrypt ignores the rest
	secretBytes      = 32
)

// PasswordError says why a new password was not accepted; other errors of
// SetPassword are failures of the machine.
type PasswordError string

func (e PasswordError) Error() string { return string(e) }

// Store keeps the password hash and the session signing key in a file of
// its own (not in config.json, which the wizard rewrites as a whole). Every
// call reads the file, so a password set from the command line takes effect
// in a running server.
type Store struct{ path string }

// OpenStore uses the file at path; it need not exist.
func OpenStore(path string) *Store { return &Store{path: path} }

type credentials struct {
	Hash   []byte `json:"hash"`
	Secret []byte `json:"secret"`
}

// load returns the credentials, or false if there is no usable password. A
// missing, unreadable or damaged file lets nobody in from outside.
func (s *Store) load() (credentials, bool) {
	var c credentials
	b, err := os.ReadFile(s.path)
	if err != nil || json.Unmarshal(b, &c) != nil {
		return credentials{}, false
	}
	if len(c.Hash) == 0 || len(c.Secret) < secretBytes {
		return credentials{}, false
	}
	return c, true
}

// Enabled reports whether a password is set.
func (s *Store) Enabled() bool {
	_, ok := s.load()
	return ok
}

// SetPassword stores a new password and ends every session; an empty one
// removes the password.
func (s *Store) SetPassword(pw string) error {
	if pw == "" {
		if err := os.Remove(s.path); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		return nil
	}
	if utf8.RuneCountInString(pw) < minPasswordRunes {
		return PasswordError("a jelszó legalább 8 karakter legyen")
	}
	if len(pw) > maxPasswordBytes {
		return PasswordError("a jelszó túl hosszú: legfeljebb 72 bájt (ékezetes betűből kevesebb fér el)")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(pw), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	secret := make([]byte, secretBytes)
	if _, err := rand.Read(secret); err != nil {
		return err
	}
	return s.save(credentials{Hash: hash, Secret: secret})
}

// save writes the file atomically, readable by the owner only.
func (s *Store) save(c credentials) error {
	dir := filepath.Dir(s.path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	b, err := json.Marshal(c)
	if err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, "auth-*.tmp") // mode 0600
	if err != nil {
		return err
	}
	defer os.Remove(f.Name()) // fails once renamed
	_, err = f.Write(append(b, '\n'))
	if err := errors.Join(err, f.Close()); err != nil {
		return err
	}
	return os.Rename(f.Name(), s.path)
}

// Check reports whether pw is the password.
func (s *Store) Check(pw string) bool {
	c, ok := s.load()
	return ok && len(pw) <= maxPasswordBytes && bcrypt.CompareHashAndPassword(c.Hash, []byte(pw)) == nil
}

// A session token is its expiry time and a signature over it, so the server
// keeps no list and a login survives a restart.
func sign(secret []byte, expiry string) string {
	m := hmac.New(sha256.New, secret)
	m.Write([]byte(expiry))
	return expiry + "." + base64.RawURLEncoding.EncodeToString(m.Sum(nil))
}

// NewSession returns a token valid for SessionLife from now.
func (s *Store) NewSession(now time.Time) (string, error) {
	c, ok := s.load()
	if !ok {
		return "", errors.New("nincs jelszó beállítva")
	}
	return sign(c.Secret, strconv.FormatInt(now.Add(SessionLife).Unix(), 10)), nil
}

// Valid reports whether token was issued for the current password and has
// not expired.
func (s *Store) Valid(token string, now time.Time) bool {
	c, ok := s.load()
	if !ok {
		return false
	}
	expiry, _, _ := strings.Cut(token, ".")
	t, err := strconv.ParseInt(expiry, 10, 64)
	return err == nil && hmac.Equal([]byte(token), []byte(sign(c.Secret, expiry))) && now.Unix() < t
}
