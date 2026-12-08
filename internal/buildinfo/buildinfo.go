// Package buildinfo names the program variant selected at build time
package buildinfo

// Name is program's user-facing name
const Name = "mottydev"

// Version is the relase version. It is a overridden at build time with
//
// go build -ldflags ""-X mottydev/internal/buildinfo.Version=v0.1.0"
//
// and stays "dev" in a plain `go run` or `go build`
var Version = "dev"

// String returns the name and version as shown int the UI and in --version
func String() string {
	return Name + " " + Version
}
