// Package buildversion reports the build metadata embedded in a Tiir binary.
package buildversion

import (
	"encoding/json"
	"errors"
	"io"
	"runtime/debug"
)

// Info is the version report shared by the command line and HTTP server.
type Info struct {
	Go       string            `json:"go"`
	Path     string            `json:"path"`
	Settings map[string]string `json:"settings"`
}

// Read returns the running binary's build information, if available.
func Read() (Info, bool) {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return Info{}, false
	}
	settings := make(map[string]string, len(info.Settings))
	for _, setting := range info.Settings {
		settings[setting.Key] = setting.Value
	}
	return Info{Go: info.GoVersion, Path: info.Path, Settings: settings}, true
}

// Write prints the running binary's build information as JSON.
func Write(w io.Writer) error {
	info, ok := Read()
	if !ok {
		return errors.New("build information unavailable")
	}
	return json.NewEncoder(w).Encode(info)
}
