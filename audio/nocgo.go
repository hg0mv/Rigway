//go:build !cgo

package audio

import "errors"

// Available reports whether real sound card support is compiled in.
const Available = false

var errNoCgo = errors.New("hangkártya-támogatás nélkül fordítva (CGO_ENABLED=0); fordítsd C-fordítóval")

func ListDevices() ([]string, []string, error) { return nil, nil, errNoCgo }

type SoundCard struct{}

func OpenSoundCard(string) (*SoundCard, error) { return nil, errNoCgo }
func (*SoundCard) Start(func([]int16)) error   { return errNoCgo }
func (*SoundCard) Play([]int16)                {}
func (*SoundCard) Close()                      {}
