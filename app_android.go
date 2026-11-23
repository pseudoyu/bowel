package main

// The desktop app on Android (a proof of concept, not for main): the same
// views and the same core manager, with takeover meaning the VPN. While
// takeover is off the core runs as the app's child, as on Linux; with it on,
// the config has TUN in it, and the core is started by the VPN service
// (internal/droidvpn) through the launcher, which hands it the TUN's
// descriptor. Only that start differs, through the core manager's Spawn.

import (
	"bufio"
	"context"
	"errors"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/oboo/moho/internal/core"
	"github.com/oboo/moho/internal/droidvpn"
	"github.com/oboo/moho/internal/i18n"
	"github.com/oboo/moho/internal/settings"
)

func init() {
	// The core the child runs is the one the installer extracted beside
	// the app's own library.
	if os.Getenv("MOHO_CORE") == "" {
		if dir := ownLibraryDir(); dir != "" {
			os.Setenv("MOHO_CORE", filepath.Join(dir, "libmihomo.so"))
		}
	}
	// A VPN needs no installation, only the user's leave, asked as it starts.
	osTun.installed = func(string) bool { return true }
	osTun.needsRule = func(string) bool { return false }
	osTun.linkDNS = func(context.Context) (bool, bool) { return true, true }
	osTun.firewall = func() bool { return false }
	osDNS.supported = false
	platformSetup = androidSetup
	platformUseTunCore = androidUseTunCore
	platformConfig = androidConfig
}

// ownLibraryDir is the folder libmygoapp.so was loaded from: the app's
// nativeLibraryDir once the installer extracts its libraries.
func ownLibraryDir() string {
	f, err := os.Open("/proc/self/maps")
	if err != nil {
		return ""
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		if i := strings.Index(sc.Text(), "/"); i >= 0 && strings.HasSuffix(sc.Text(), "/libmygoapp.so") {
			return filepath.Dir(sc.Text()[i:])
		}
	}
	return ""
}

// androidSetup makes takeover the VPN: the system proxy, which an app
// cannot set, becomes TUN; TUN the user turned off stays off.
func androidSetup(a *App) {
	a.core.Spawn = a.spawnVPN
	if _, err := a.settings.Update(func(s *settings.Settings) {
		if s.SystemProxy {
			s.Tun, s.SystemProxy = true, false
		}
	}); err != nil {
		log.Println("android: settings:", err)
	}
}

// vpnNow is the core the VPN runs, while it runs.
var vpnNow atomic.Pointer[vpnCore]

// androidUseTunCore stops a core that runs the wrong way for the config to
// come: a child when the VPN is wanted, the VPN's when it is not. Applying
// the config then starts the right one (spawnVPN).
func androidUseTunCore(a *App, s settings.Settings) {
	if a.tunWanted(s) != (vpnNow.Load() != nil) {
		a.core.Stop()
	}
}

var (
	vpnOnce sync.Once
	vpnMod  droidvpn.VPN
	vpnErr  error
)

func theVPN() (droidvpn.VPN, error) {
	vpnOnce.Do(func() { vpnMod, vpnErr = droidvpn.NewVPN() })
	return vpnMod, vpnErr
}

// spawnVPN starts the core through the VPN service when the config it is
// to run has TUN in it, and leaves any other start to the manager.
func (a *App) spawnVPN(string) (core.Process, error) {
	if !configHasTun(a.core.ConfigPath()) {
		return nil, nil
	}
	v, err := theVPN()
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	ok, err := v.Prepare(ctx)
	cancel()
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, errors.New(i18n.T("没有得到 VPN 权限", "The VPN was not allowed"))
	}
	ctl, _ := a.core.ControllerFields()["external-controller-unix"].(string)
	var env []string
	if len(a.core.SafePaths) > 0 {
		env = append(env, "SAFE_PATHS="+strings.Join(a.core.SafePaths, string(os.PathListSeparator)))
	}
	if err := v.Start(a.core.Dir, ctl, env); err != nil {
		return nil, err
	}
	// The service says how it went: connecting, then on with the core's
	// process, or why not.
	deadline := time.Now().Add(45 * time.Second)
	for {
		s := v.State()
		switch {
		case s.Status == "on":
			p := &vpnCore{vpn: v, pid: s.Pid, done: make(chan struct{})}
			vpnNow.Store(p)
			go p.watch()
			return p, nil
		case s.Status == "error":
			return nil, errors.New(s.Error)
		case time.Now().After(deadline):
			_ = v.Stop()
			return nil, errors.New(i18n.T("VPN 没有起来", "The VPN did not come up"))
		}
		time.Sleep(100 * time.Millisecond)
	}
}

// vpnCore is the core the VPN service runs, as the manager sees a process.
type vpnCore struct {
	vpn  droidvpn.VPN
	pid  int
	done chan struct{}
	err  error
}

func (p *vpnCore) Pid() int    { return p.pid }
func (p *vpnCore) Wait() error { <-p.done; return p.err }
func (p *vpnCore) Stop()       { _ = p.vpn.Stop() }

// watch ends the process once the service no longer runs the core.
func (p *vpnCore) watch() {
	for {
		s := p.vpn.State()
		if s.Status != "on" || s.Pid != p.pid {
			if s.Status == "error" {
				p.err = errors.New(s.Error)
			}
			vpnNow.CompareAndSwap(p, nil)
			close(p.done)
			return
		}
		time.Sleep(300 * time.Millisecond)
	}
}

func configHasTun(path string) bool {
	raw, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	var cfg struct {
		Tun struct {
			Enable bool `yaml:"enable"`
		} `yaml:"tun"`
	}
	return yaml.Unmarshal(raw, &cfg) == nil && cfg.Tun.Enable
}

// androidConfig is the desktop's config with what a phone's core needs, as
// mobile/bridge writes it: no process lookup, which apps may not do, and a
// TUN that is the VPN's descriptor rather than a device the core makes.
func androidConfig(a *App, raw []byte) ([]byte, error) {
	var cfg map[string]any
	if err := yaml.Unmarshal(raw, &cfg); err != nil {
		return nil, err
	}
	cfg["find-process-mode"] = "off"
	delete(cfg, "interface-name")
	if tun, ok := cfg["tun"].(map[string]any); ok {
		tun["stack"], tun["mtu"] = "gvisor", 1500
		tun["auto-route"], tun["auto-detect-interface"], tun["strict-route"] = false, false, false
		tun["inet4-address"] = []string{"198.18.0.1/30"}
		tun["dns-hijack"] = []string{"any:53"}
		delete(tun, "device")
		// A reload names the descriptor the running core was started with;
		// without it the core drops the TUN. The launcher writes it.
		if b, err := os.ReadFile(filepath.Join(a.core.Dir, "tun.fd")); err == nil {
			if fd, err := strconv.Atoi(strings.TrimSpace(string(b))); err == nil {
				tun["file-descriptor"] = fd
			}
		}
	}
	return yaml.Marshal(cfg)
}
