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

	// OnAsk calls f when the VPN is asked for outside the app's window:
	// on by the Quick Settings tile or by the system, which starts an
	// always-on VPN itself, and off by the notification's button, the
	// tile, or the user taking the VPN's permission back. What was asked
	// before anyone listened, as when the service started the app, is
	// told to the first f.
	OnAsk(f func(on bool)) io.Closer
	// AskNotifications asks the user, once Android 13 needs it, to let the
	// app show notifications, the VPN's among them, and reports whether it
	// may. The VPN runs either way.
	AskNotifications(ctx context.Context) (bool, error)
	// SetSpeed gives the VPN's notification the speeds to show.
	SetSpeed(s Speed)
	// SetExcluded names the apps, by package, that stay out of the VPN
	// and reach the network directly, from the VPN's next start.
	SetExcluded(apps []string)
	// Apps lists the apps the launcher shows, the app itself left out,
	// by name.
	Apps() []AppInfo
	// CanSeeApp reports whether the app can see the package id: one it
	// cannot is not installed, or hidden from it, and no rule matches it.
	CanSeeApp(id string) bool
	// OpenVPNSettings opens the system's VPN settings, where always-on is.
	OpenVPNSettings() error
}

// Speed is what goes through the VPN now, in bytes a second: through a
// node, and straight out.
type Speed struct {
	ProxyDown, ProxyUp, DirectDown, DirectUp int64
}

// AppInfo is an installed app: its package and the name the launcher shows.
type AppInfo struct {
	ID, Name string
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
