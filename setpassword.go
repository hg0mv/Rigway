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
		fmt.Println("password removed: Rigway cannot be reached from other machines")
	} else {
		fmt.Println("password set; earlier logins have ended")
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
			return "", fmt.Errorf("no password on the input: %w", err)
		}
		return strings.TrimRight(line, "\r\n"), nil
	}
	read := func(prompt string) (string, error) {
		fmt.Print(prompt)
		b, err := term.ReadPassword(fd)
		fmt.Println()
		return string(b), err
	}
	first, err := read("New password (empty = remove): ")
	if err != nil {
		return "", err
	}
	second, err := read("Again: ")
	if err != nil {
		return "", err
	}
	if first != second {
		return "", errors.New("the two passwords differ")
	}
	return first, nil
}
