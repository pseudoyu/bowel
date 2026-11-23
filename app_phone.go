package main

import (
	"maps"
	"time"

	"github.com/oboo/moho/internal/core"
	"github.com/oboo/moho/internal/mihomo"
	"github.com/oboo/moho/internal/settings"
)

// phone is what only a phone has, for the views to offer: nil on a desktop.
// app_android.go fills it. The apps left out of the VPN are in the settings
// (Settings.VPNExcluded), as everything else the user chose.
var phone *phoneAPI

type phoneAPI struct {
	// Apps lists the apps the launcher shows, by name, bowel itself left out.
	Apps func() []PhoneApp
	// CanSeeApp reports whether the system lets bowel see the package id:
	// one it cannot is not installed, and no rule for it will match.
	CanSeeApp func(id string) bool
	// SetExcluded keeps the apps, by package, that stay out of the VPN, and
	// starts a running VPN again, which takes them as it starts.
	SetExcluded func(apps []string) error
	// OpenVPNSettings opens the system's VPN settings, where "always-on VPN"
	// is: with it the system starts the VPN at boot and keeps it on.
	OpenVPNSettings func() error
}

// PhoneApp is an installed app: its package and the name the launcher shows.
type PhoneApp struct{ ID, Name string }

// platformIdle says, where the core only runs to take the traffic over (a
// phone, whose core is the VPN's), that settings s want none of it. Nil
// where the core always runs.
var platformIdle func(*App, settings.Settings) bool

func (a *App) resting() bool { return platformIdle != nil && platformIdle(a, a.settings.Get()) }

// rest is applyConfig where the core is not to run: it is stopped, and the
// nodes the views list are read from the providers' files, as the core
// would list them, with no tests, which only a core makes. What the user
// then picks is kept in the settings and goes into the config the core
// gets when takeover comes back.
func (a *App) rest() {
	a.core.Stop()
	nodes, known := map[string][]string{}, map[string]mihomo.Proxy{}
	for _, p := range a.providers.List() {
		if !p.Enabled {
			continue
		}
		for _, n := range a.providers.Names(p.ID) {
			full := n + core.NodeSep + p.ID
			nodes[p.ID] = append(nodes[p.ID], full)
			known[full] = mihomo.Proxy{Name: full}
		}
	}
	a.mu.Lock()
	a.proxies, a.provNodes, a.nodeProxies, a.nodeHome = maps.Clone(known), nodes, known, map[string]string{}
	a.nodesSig, a.nodesAt = 0, time.Time{}
	a.mu.Unlock()
	a.emit()
}
