//go:build js && wasm

package contentclient

import "syscall/js"

// systemName is the system the client runs on: in the browser, its user
// agent, which tells the browser and the operating system.
func systemName() string {
	ua := js.Global().Get("navigator").Get("userAgent")
	if ua.Type() != js.TypeString || ua.String() == "" {
		return "browser"
	}

	return ua.String()
}
