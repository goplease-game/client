//go:build !js

package savefile

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

// dir returns the directory the save is in, that of the game's settings.
var dir = func() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}

	return filepath.Join(base, "goplease"), nil
}

const name = "adventure.json"

// Load returns the save; nil if there is none.
func Load() ([]byte, error) {
	d, err := dir()
	if err != nil {
		return nil, fmt.Errorf("load adventure: %w", err)
	}
	data, err := os.ReadFile(filepath.Join(d, name)) //nolint:gosec // the game's own file
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("load adventure: %w", err)
	}

	return data, nil
}

// Store keeps data as the save, in place of the one before. It is written beside that
// one first, so that a game cut short leaves one of them whole.
func Store(data []byte) error {
	d, err := dir()
	if err != nil {
		return fmt.Errorf("save adventure: %w", err)
	}
	err = os.MkdirAll(d, 0o750) //nolint:mnd
	if err != nil {
		return fmt.Errorf("save adventure: %w", err)
	}
	path := filepath.Join(d, name)
	err = os.WriteFile(path+".new", data, 0o600) //nolint:mnd
	if err != nil {
		return fmt.Errorf("save adventure: %w", err)
	}
	err = os.Rename(path+".new", path)
	if err != nil {
		return fmt.Errorf("save adventure: %w", err)
	}

	return nil
}

// Remove removes the save, if there is one.
func Remove() error {
	d, err := dir()
	if err != nil {
		return fmt.Errorf("remove adventure: %w", err)
	}
	err = os.Remove(filepath.Join(d, name))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("remove adventure: %w", err)
	}

	return nil
}
