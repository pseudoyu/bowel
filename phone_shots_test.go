package main

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/mobile"
	"github.com/oboo/moho/internal/i18n"
)

// TestPhoneShots renders the phone layout's screens, a window as narrow as
// a phone's, when BOWEL_PHONE_SHOTS names a directory:
//
//	BOWEL_PHONE_SHOTS=/tmp/phone CGO_ENABLED=0 go test -run PhoneShots .
//
// docs/mobile-ui-parity.md sets them beside the Flutter app's.
func TestPhoneShots(t *testing.T) {
	dir := os.Getenv("BOWEL_PHONE_SHOTS")
	if dir == "" {
		t.Skip("BOWEL_PHONE_SHOTS not set")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	defer i18n.Set("zh")
	i18n.Set("zh")
	// As on Android, where the toolkit's phone widgets are Material's.
	defer mobile.SetLook(mobile.Current())
	mobile.SetLook(mobile.Material)
	// A phone's system, and what only it has, with a few apps to list.
	defer func(os bool, api *phoneAPI) { phoneOS, phone = os, api }(phoneOS, phone)
	phoneOS = true
	phone = &phoneAPI{
		Apps: func() []PhoneApp {
			return []PhoneApp{{"com.android.chrome", "Chrome"}, {"com.google.android.gm", "Gmail"}, {"com.google.android.apps.maps", "Maps"},
				{"com.tencent.mm", "微信"}, {"com.eg.android.AlipayGphone", "支付宝"}, {"com.google.android.youtube", "YouTube"}, {"org.telegram.messenger", "Telegram"}}
		},
		CanSeeApp:       func(string) bool { return true },
		SetExcluded:     func([]string) error { return nil },
		OpenVPNSettings: func() error { return nil },
	}
	// As a phone's app has it: the VPN is its way of taking over.
	onVPN := func(u *UI) *UI {
		u.snap.Takeover.System = Entry{}
		u.snap.Takeover.Tun = Entry{Wanted: true, Status: "on"}
		u.snap.Settings.TunStack = "gvisor"
		return u
	}
	fixtureUI := func() *UI { return onVPN(fixtureUI()) }
	const w, h = 411, 866
	shot := func(name string, u *UI, dark bool, settle func(tt *ui.Tester)) {
		t.Helper()
		tt := ui.NewTesterWith(u.view, w, h, ui.TesterOptions{Dark: dark, Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetScale(2)
		tt.Advance(time.Second)
		if settle != nil {
			settle(tt)
			tt.Frame()
			tt.Advance(2 * time.Second)
		}
		f, err := os.Create(filepath.Join(dir, name+".png"))
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		if err := png.Encode(f, tt.Image()); err != nil {
			t.Fatal(err)
		}
	}
	for _, x := range []string{"", "map", "speed", "apps", "routes", "mode", "takeover", "hero"} {
		u := fixtureUI()
		name := "home"
		if x != "" {
			name += "-" + x
		}
		shot(name, u, false, func(*ui.Tester) { u.home.x = x })
	}
	shot("home-dark", fixtureUI(), true, nil)
	u := fixtureUI()
	shot("home-route-nodes", u, false, func(*ui.Tester) { u.home.x, u.home.sub = "routes", "ai" })
	shot("activity", actUI(), false, nil)
	u = actUI()
	shot("activity-logs", u, false, func(*ui.Tester) { u.act.logTab = true })
	shot("providers", providersUIFixture(), false, nil)
	u = fixtureUI()
	shot("settings", u, false, func(*ui.Tester) { u.page = "settings" })
	u = fixtureUI()
	shot("routes", u, false, func(*ui.Tester) { u.page = "routes" })
	u = fixtureUI()
	shot("routes-group", u, false, func(*ui.Tester) { u.openRoutes("ai", ""); u.routes.reveal = "x" })
	u = fixtureUI()
	shot("settings-general", u, false, func(*ui.Tester) { u.page = "settings"; u.phone.router.Push("/s/general") })
	u = fixtureUI()
	u.snap.Settings.VPNExcluded = []string{"com.tencent.mm", "com.eg.android.AlipayGphone"}
	shot("settings-apps", u, false, func(tt *ui.Tester) {
		u.page = "settings"
		u.phone.router.Push("/apps")
		tt.Frame()
		time.Sleep(50 * time.Millisecond) // the apps are listed off the window's thread
	})
	u = fixtureUI()
	u.snap.Providers, u.snap.Nodes, u.snap.Takeover.On = nil, nil, false
	u.setup.on = true
	shot("setup", u, false, nil)
	u = fixtureUI()
	u.snap.Takeover.On = false
	u.setup.on = true
	shot("setup-ready", u, false, nil)
	u = providersUIFixture()
	shot("provider-open", u, false, func(*ui.Tester) { u.prov.open = u.snap.Providers[0].ID })
	u = actUI()
	shot("activity-open", u, false, func(*ui.Tester) { u.act.open = u.act.conns[0].ID })
}
