// Package droidvpn is bowel's VPN on Android, a native module in Kotlin: a
// VpnService that hands the device's TUN to mihomo. The core and the
// launcher that passes it the TUN ship as native libraries of the module
// (kotlin/src/main/jniLibs, built by mobile/android/build.sh core), which
// the installer extracts, the one place the app may exec them from.
package droidvpn

import (
	"context"
	"io"
)

// VPN starts and stops the VPN service, which runs the core.
//
//mygo:native
type VPN interface {
	// Prepare asks the user to let the app run a VPN, unless it may
	// already, and reports whether it may.
	Prepare(ctx context.Context) (bool, error)
	// Start starts the service, which opens the TUN and runs the core in
	// dir: the launcher, which takes the TUN from it and execs mihomo
	// with its controller at ctl. env is added to the core's environment,
	// as KEY=value. It returns once the service is asked to start: OnState
	// tells how it goes.
	Start(dir, ctl string, env []string) error
	// Stop ends the core and the VPN.
	Stop() error
	// State is the VPN's state now.
	State() State
	// OnState calls f with each change of the VPN's state.
	OnState(f func(s State)) io.Closer
	// NativeLibraryDir is where the installer extracted the app's native
	// libraries, the core among them.
	NativeLibraryDir() string
}

// State is the VPN's state.
type State struct {
	// Status is "off", "connecting", "on" or "error".
	Status string
	// Pid is the core's process ID while it runs, else 0.
	Pid int
	// Error is why it stopped, with Status "error".
	Error string
}
