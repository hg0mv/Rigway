package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/term"

	"github.com/hg0mv/Rigway/access"
)

// authPath is the password file, next to the settings file.
func authPath(configPath string) string {
	return filepath.Join(filepath.Dir(configPath), "auth.json")
}

// setPassword implements -set-password, for machines without a screen.
func setPassword(store *access.Store) error {
	pw, err := askPassword()
	if err != nil {
		return err
	}
	if err := store.SetPassword(pw); err != nil {
		return err
	}
	if pw == "" {
		fmt.Println("jelszó törölve: más gépről nem érhető el a Rigway")
	} else {
		fmt.Println("jelszó beállítva; a korábbi belépések megszűntek")
	}
	return nil
}

// askPassword reads the password twice from a terminal, without echo, or
// one line from a pipe.
func askPassword() (string, error) {
	fd := int(os.Stdin.Fd())
	if !term.IsTerminal(fd) {
		line, err := bufio.NewReader(os.Stdin).ReadString('\n')
		if err != nil && (err != io.EOF || line == "") {
			return "", fmt.Errorf("nem jött jelszó a bemeneten: %w", err)
		}
		return strings.TrimRight(line, "\r\n"), nil
	}
	read := func(prompt string) (string, error) {
		fmt.Print(prompt)
		b, err := term.ReadPassword(fd)
		fmt.Println()
		return string(b), err
	}
	first, err := read("Új jelszó (üres = törlés): ")
	if err != nil {
		return "", err
	}
	second, err := read("Még egyszer: ")
	if err != nil {
		return "", err
	}
	if first != second {
		return "", errors.New("a két jelszó nem egyezik")
	}
	return first, nil
}
