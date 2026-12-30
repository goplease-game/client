//go:build !js

package savefile

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

// dir returns the directory the files are in, that of the game's settings.
var dir = func() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}

	return filepath.Join(base, "goplease"), nil
}

// The names of the files.
const (
	adventure = "adventure.json"
	history   = "history.json"
)

// load returns what is in the file; nil if there is none.
func load(name string) ([]byte, error) {
	d, err := dir()
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(filepath.Join(d, name)) //nolint:gosec // the game's own file
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return data, nil
}

// store keeps data in the file, in place of what there was. It is written beside that
// first, so that a game cut short leaves one of them whole.
func store(name string, data []byte) error {
	d, err := dir()
	if err != nil {
		return err
	}
	err = os.MkdirAll(d, 0o750) //nolint:mnd
	if err != nil {
		return err
	}
	path := filepath.Join(d, name)
	err = os.WriteFile(path+".new", data, 0o600) //nolint:mnd
	if err != nil {
		return err
	}

	return os.Rename(path+".new", path)
}

// remove removes the file, if there is one.
func remove(name string) error {
	d, err := dir()
	if err != nil {
		return err
	}
	err = os.Remove(filepath.Join(d, name))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}

	return nil
}
