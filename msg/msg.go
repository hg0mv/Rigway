// Package msg holds what Rigway says to its users: codes the browser can
// translate, and the English and Hungarian texts that belong to them.
package msg

import (
	"embed"
	"encoding/json"
	"errors"
	"io/fs"
	"net/http"
	"strings"
)

//go:embed en.json hu.json
var embedded embed.FS

// Files are the two dictionaries, en.json and hu.json.
var Files fs.FS = embedded

var catalogs = map[string]map[string]string{"en": load("en"), "hu": load("hu")}

func load(lang string) map[string]string {
	m := map[string]string{}
	b, err := embedded.ReadFile(lang + ".json")
	if err == nil {
		err = json.Unmarshal(b, &m)
	}
	if err != nil {
		panic("msg: " + lang + ": " + err.Error()) // built in, so a broken build
	}
	return m
}

// Message is a text for the user. It is also an error.
type Message struct {
	Code  string            `json:"code,omitempty"`
	Args  map[string]string `json:"args,omitempty"`
	Cause *Message          `json:"cause,omitempty"`
	Text  string            `json:"text"` // in English
}

func (m *Message) Error() string { return m.Text }

// New makes a message; kv are name-value pairs for the {name} places.
func New(code string, kv ...string) *Message {
	m := &Message{Code: code}
	for i := 0; i+1 < len(kv); i += 2 {
		if m.Args == nil {
			m.Args = map[string]string{}
		}
		m.Args[kv[i]] = kv[i+1]
	}
	m.Text = Translate("en", m)
	return m
}

// Wrap makes a message that says why, in its {cause} place.
func Wrap(code string, err error) *Message {
	m := &Message{Code: code, Cause: From(err)}
	m.Text = Translate("en", m)
	return m
}

// From returns the message within err; any other error keeps its own text.
func From(err error) *Message {
	var m *Message
	if errors.As(err, &m) {
		return m
	}
	return &Message{Text: err.Error()}
}

// Translate gives the text of m in lang ("en" or "hu").
func Translate(lang string, m *Message) string {
	tmpl, ok := catalogs[lang][m.Code]
	if !ok {
		if m.Text != "" {
			return m.Text
		}
		return m.Code
	}
	pairs := []string{}
	for k, v := range m.Args {
		pairs = append(pairs, "{"+k+"}", v)
	}
	if m.Cause != nil {
		pairs = append(pairs, "{cause}", Translate(lang, m.Cause))
	}
	return strings.NewReplacer(pairs...).Replace(tmpl)
}

// Lang picks the language of an Accept-Language header.
func Lang(acceptLanguage string) string {
	if strings.HasPrefix(strings.ToLower(strings.TrimSpace(acceptLanguage)), "hu") {
		return "hu"
	}
	return "en"
}

// Write answers a request with the message in err.
func Write(w http.ResponseWriter, status int, err error) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(From(err))
}
