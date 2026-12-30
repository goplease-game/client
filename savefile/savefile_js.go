//go:build js

package savefile

import (
	"errors"
	"fmt"
	"syscall/js"
)

// What the save and the history are under in localStorage.
const (
	adventure = "goplease.adventure"
	history   = "goplease.history"
)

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

// load returns what is kept under key; nil if there is nothing.
func load(key string) ([]byte, error) {
	v, err := call("getItem", key)
	if err != nil {
		return nil, err
	}
	if v.IsNull() {
		return nil, nil
	}

	return []byte(v.String()), nil
}

// store keeps data under key, in place of what there was.
func store(key string, data []byte) error {
	_, err := call("setItem", key, string(data))

	return err
}

// remove removes what is kept under key, if there is anything.
func remove(key string) error {
	_, err := call("removeItem", key)

	return err
}
