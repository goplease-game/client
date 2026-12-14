//go:build !js || !wasm

package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/pkg/browser"
)

// osConfig implements manager by reading and writing the config file in the
// OS user config directory; used on non-WASM builds.
type osConfig struct{}

// newConfigManager returns a manager that loads and saves the config file
// from the OS user config directory.
func newConfigManager() manager {
	return &osConfig{}
}

// filePath is where the config file is, in the OS user config directory.
func filePath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}

	return filepath.Join(dir, osUserConfigGameDir, configFilename), nil
}

// load reads the config file from the OS user config directory. If the file
// does not exist, it returns the embedded default config instead.
func (*osConfig) load() ([]byte, error) {
	configPath, err := filePath()
	if err != nil {
		return nil, err
	}

	_, err = os.Stat(configPath)
	if os.IsNotExist(err) {
		return configDefaultYaml, nil
	}

	data, err := os.ReadFile(configPath) //nolint:gosec
	if err != nil {
		err = fmt.Errorf("read file '%s': %w", configPath, err)
		return nil, err
	}

	return data, nil
}

// save writes data to the config file in the OS user config directory,
// creating the directory if it does not already exist.
func (*osConfig) save(data []byte) error {
	configPath, err := filePath()
	if err != nil {
		return fmt.Errorf("save config: %w", err)
	}

	configDir := filepath.Dir(configPath)
	err = os.MkdirAll(configDir, 0o750)
	if err != nil {
		return fmt.Errorf("save config: mkdir %s: %w", configDir, err)
	}

	err = os.WriteFile(configPath, data, 0o600)
	if err != nil {
		return fmt.Errorf("save config: write %s: %w", configPath, err)
	}

	return nil
}

// OpenFile opens the config file in the app the system opens YAML files
// with, saving the config first if there is no file yet. The game reads the
// file only at start, and saving settings writes over it: edit it with the
// game closed, or restart the game after editing.
func OpenFile() error {
	configPath, err := filePath()
	if err != nil {
		return fmt.Errorf("open config: %w", err)
	}

	_, err = os.Stat(configPath)
	if os.IsNotExist(err) {
		err = Save()
		if err != nil {
			return fmt.Errorf("open config: %w", err)
		}
	}

	err = browser.OpenFile(configPath)
	if err != nil {
		return fmt.Errorf("open config %s: %w", configPath, err)
	}

	return nil
}
