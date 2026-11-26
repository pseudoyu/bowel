package main

// The desktop app on Android (a proof of concept, not for main): the same
// views and the same core manager, with takeover meaning the VPN. While
// takeover is off no core runs (platformIdle); with it on, the config has TUN
// in it, and the core is started by the VPN service (internal/droidvpn)
// through the launcher, which hands it the TUN's descriptor. Only that start
// differs, through the core manager's Spawn. What asks for the VPN outside
// the window (its notification's button, the Quick Settings tile, the system
// for an always-on VPN) comes back here and turns the same switch (listenVPN).

import (
	"bufio"
	"context"
	"errors"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo"
	"gopkg.in/yaml.v3"

	"github.com/oboo/moho/internal/core"
	"github.com/oboo/moho/internal/droidvpn"
	"github.com/oboo/moho/internal/i18n"
	"github.com/oboo/moho/internal/routes"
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
	platformNoSystemProxy = true
	platformMigrate = func(data string) {
		old, prefs := flutterData(data)
		moved, err := migrateFlutter(data, old, prefs)
		if moved || err != nil {
			log.Println("android: the Flutter app's data, moved:", moved, "err:", err)
		}
	}
	platformSetup = androidSetup
	platformUseTunCore = androidUseTunCore
	platformConfig = androidConfig
	platformIdle = func(a *App, s settings.Settings) bool {
		idle := !a.tunWanted(s)
		if idle && vpnNow.Load() != nil {
			log.Println("android: takeover off, stopping the VPN; tun:", s.Tun, "paused:", s.Paused, "gone:", a.tunGone.Load(), "fault:", a.tunFault.Load() != nil)
		}
		return idle
	}
	// Only from Android 10 does Android say which app owns a connection
	// (droidvpn's ConnectionOwners answers the core).
	routes.AppRules = androidSDK() >= 29
}

func androidSDK() int {
	out, err := exec.Command("/system/bin/getprop", "ro.build.version.sdk").Output()
	if err != nil {
		return 0
	}
	n, _ := strconv.Atoi(strings.TrimSpace(string(out)))
	return n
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
	a.mon.OnTick(a.pushSpeed)
	// Android lets no app replace its own files: a new version is its
	// release page, for the browser (latestRelease). Asked for on 关于 only,
	// as the updater, which would look on its own, is off here.
	osUpdate.check = func(ctx context.Context) (*foundUpdate, error) {
		return latestRelease(ctx, a.http, mygo.App.Version())
	}
	phone = &phoneAPI{
		Apps: func() []PhoneApp {
			v, err := theVPN()
			if err != nil {
				return nil
			}
			var out []PhoneApp
			for _, p := range v.Apps() {
				out = append(out, PhoneApp{ID: p.ID, Name: p.Name})
			}
			return out
		},
		CanSeeApp: func(id string) bool {
			v, err := theVPN()
			return err == nil && v.CanSeeApp(id)
		},
		SetExcluded: a.setExcluded,
		OpenVPNSettings: func() error {
			v, err := theVPN()
			if err != nil {
				return err
			}
			return v.OpenVPNSettings()
		},
	}
	go a.listenVPN()
}

// listenVPN turns takeover on and off as the VPN is asked for outside the
// window, the way the switch in it does, so that the settings, the core and
// the VPN stay one thing.
func (a *App) listenVPN() {
	v, err := theVPN()
	if err != nil {
		log.Println("android: vpn:", err)
		return
	}
	v.OnAsk(func(on bool) {
		go func() {
			log.Println("android: vpn asked for from outside the window, on:", on)
			vpnOutside.Store(true)
			err := a.setTun(on)
			vpnOutside.Store(false)
			log.Println("android: vpn asked, on:", on, "running:", vpnNow.Load() != nil, "err:", err)
			if on && (err != nil || vpnNow.Load() == nil) {
				_ = v.Stop() // the service waits for a start that will not come
			}
		}()
	})
}

// pushSpeed gives the VPN's notification what goes through a node and what
// goes out directly, at each of the monitor's polls.
func (a *App) pushSpeed() {
	if vpnNow.Load() == nil {
		return
	}
	v, err := theVPN()
	if err != nil {
		return
	}
	s := a.mon.Split()
	v.SetSpeed(droidvpn.Speed{ProxyDown: s.ProxyDown, ProxyUp: s.ProxyUp, DirectDown: s.DirectDown, DirectUp: s.DirectUp})
}

// setExcluded keeps the apps left out of the VPN. The VPN names them as it
// is made, so one that runs starts again.
func (a *App) setExcluded(apps []string) error {
	if err := a.updateSettings(func(s *settings.Settings) { s.VPNExcluded = apps }); err != nil {
		return err
	}
	if vpnNow.Load() == nil {
		return nil
	}
	a.core.Stop()
	return a.applyConfig()
}

// vpnNow is the core the VPN runs, while it runs; vpnStarting is whether
// spawnVPN is starting one; vpnOutside is whether the start was asked for
// outside the window (listenVPN), where no one is there to answer a dialog.
var (
	vpnNow      atomic.Pointer[vpnCore]
	vpnStarting atomic.Bool
	vpnOutside  atomic.Bool
)

// androidUseTunCore stops a core that runs the wrong way for the config to
// come: a child when the VPN is wanted, the VPN's when it is not. Applying
// the config then starts the right one (spawnVPN). A VPN that is starting
// counts as running: the manager has no process to stop yet, and a Stop now
// would end the one it is about to get.
func androidUseTunCore(a *App, s settings.Settings) {
	running := vpnNow.Load() != nil || vpnStarting.Load() || a.core.Status().State == core.Starting
	if a.tunWanted(s) != running {
		log.Println("android: core runs the wrong way, stopping it; tun wanted:", a.tunWanted(s), "tun:", s.Tun, "paused:", s.Paused, "gone:", a.tunGone.Load(), "fault:", a.tunFault.Load() != nil)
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
	vpnStarting.Store(true)
	defer vpnStarting.Store(false)
	// The VPN's notification, with its speeds and its button, needs the
	// user's leave from Android 13: asked first, as the VPN's own follows,
	// and the VPN runs without it. Not from the tile or the system, whose
	// start would wait on a dialog under the shade, or with no window.
	if !vpnOutside.Load() {
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		if _, err := v.AskNotifications(ctx); err != nil {
			log.Println("android: notifications:", err)
		}
		cancel()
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
	v.SetExcluded(a.settings.Get().VPNExcluded)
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
			log.Println("android: the VPN's core ended:", s.Status, s.Error)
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

// tunFD is the TUN's descriptor in the core: mobile/android/launcher's.
const tunFD = 100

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
// mobile/bridge writes it: the app behind a connection asked only for the
// connections a rule for an app looks at, where Android answers at all, and
// a TUN that is the VPN's descriptor rather than a device the core makes.
func androidConfig(a *App, raw []byte) ([]byte, error) {
	var cfg map[string]any
	if err := yaml.Unmarshal(raw, &cfg); err != nil {
		return nil, err
	}
	cfg["find-process-mode"] = "off"
	if routes.AppRules {
		cfg["find-process-mode"] = "strict"
	}
	delete(cfg, "interface-name")
	if tun, ok := cfg["tun"].(map[string]any); ok {
		tun["stack"], tun["mtu"] = "gvisor", 1500
		tun["auto-route"], tun["auto-detect-interface"], tun["strict-route"] = false, false, false
		tun["inet4-address"] = []string{"198.18.0.1/30"}
		tun["dns-hijack"] = []string{"any:53"}
		delete(tun, "device")
		// A reload names the descriptor the running core was started with;
		// without it the core drops the TUN. The launcher puts it at the
		// same number at every start, so a config built before the core
		// ran, which a reload may still bring it, names it as well: as
		// the system starts an always-on VPN, the window's own start
		// builds one then.
		tun["file-descriptor"] = tunFD
	}
	return yaml.Marshal(cfg)
}
