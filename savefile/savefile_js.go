//go:build js

package savefile

import (
	"errors"
	"fmt"
	"syscall/js"
)

// key is what the save is under in localStorage.
const key = "goplease.adventure"

// errStorage is the error of a browser that keeps nothing, or has no room left.
var errStorage = errors.New("the browser's storage cannot be used")

// call calls method of localStorage. A browser throws where it does not allow it, or
// has no room.
func call(method string, args ...any) (v js.Value, err error) {
	defer func() {
		if e := recover(); e != nil {
			err = fmt.Errorf("%w: %v", errStorage, e)
		}
	}()

	return js.Global().Get("localStorage").Call(method, args...), nil
}

// Load returns the save; nil if there is none.
func Load() ([]byte, error) {
	v, err := call("getItem", key)
	if err != nil {
		return nil, fmt.Errorf("load adventure: %w", err)
	}
	if v.IsNull() {
		return nil, nil
	}

	return []byte(v.String()), nil
}

// Store keeps data as the save, in place of the one before.
func Store(data []byte) error {
	_, err := call("setItem", key, string(data))
	if err != nil {
		return fmt.Errorf("save adventure: %w", err)
	}

	return nil
}

// Remove removes the save, if there is one.
func Remove() error {
	_, err := call("removeItem", key)
	if err != nil {
		return fmt.Errorf("remove adventure: %w", err)
	}

	return nil
}
