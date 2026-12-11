//go:build !(js && wasm)

package contentclient

import (
	"runtime"

	"github.com/shirou/gopsutil/v3/host"
)

// systemName is the operating system the client runs on, such as
// "Microsoft Windows 11 Education". Unlike the user agent, it does not
// name the device.
func systemName() string {
	info, err := host.Info()
	if err != nil || info.Platform == "" {
		return runtime.GOOS
	}

	return info.Platform
}
