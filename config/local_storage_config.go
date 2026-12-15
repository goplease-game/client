//go:build js && wasm

package config

import (
	"errors"
	"syscall/js"
)

// configKey is the localStorage key under which the config is stored.
const configKey = "goplease.config"

// localStorageConfig implements manager by reading and writing the config
// to the browser's localStorage; used on WASM builds.
type localStorageConfig struct{}

// newConfigManager returns a manager that loads and saves the config using
// the browser's localStorage.
func newConfigManager() manager {
	return &localStorageConfig{}
}

// load reads the config from localStorage. If no value is stored yet, it
// returns the embedded default config instead.
func (*localStorageConfig) load() ([]byte, error) {
	ls := js.Global().Get("localStorage")

	jsValue := ls.Call("getItem", configKey)
	if jsValue.IsNull() {
		return configDefaultYaml, nil
	}

	return []byte(jsValue.String()), nil
}

// save writes data to localStorage under configKey.
func (*localStorageConfig) save(data []byte) error {
	localStorage := js.Global().Get("localStorage")
	localStorage.Call("setItem", configKey, string(data))

	return nil
}

// errNoConfigFile is OpenFile's error in the browser.
var errNoConfigFile = errors.New("open config: no config file in the browser")

// OpenFile fails in the browser: the config is kept in localStorage, not in
// a file.
func OpenFile() error {
	return errNoConfigFile
}
