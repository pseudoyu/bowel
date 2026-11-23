package main

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// phoneTester draws the window as narrow as a phone's, on a phone's
// system, with its motion on: a page being left is still built while the
// one after it comes in.
func phoneTester(t *testing.T, u *UI) *ui.Tester {
	t.Helper()
	was, api := phoneOS, phone
	t.Cleanup(func() { phoneOS, phone = was, api })
	phoneOS = true
	phone = &phoneAPI{
		Apps:            func() []PhoneApp { return []PhoneApp{{"com.android.chrome", "Chrome"}} },
		CanSeeApp:       func(string) bool { return true },
		SetExcluded:     func([]string) error { return nil },
		OpenVPNSettings: func() error { return nil },
	}
	tt := ui.NewTester(u.view, 411, 866)
	tt.Advance(time.Second)
	return tt
}

// Every page of the 设置 tab comes in over the one before it and goes out
// again without the two, built in the same frames, getting in each other's way.
func TestPhoneSettingsPagesComeAndGo(t *testing.T) {
	u := fixtureUI()
	tt := phoneTester(t, u)
	u.page = "settings"
	tt.Frame()
	r := &u.phone.router
	for _, path := range []string{"/apps", "/s/general", "/s/about", "/routes"} {
		r.Push(path)
		for range 8 {
			tt.Advance(40 * time.Millisecond)
		}
		if got := r.Path(); got != path {
			t.Fatalf("pushed %s, at %s", path, got)
		}
		r.Back()
		for range 8 {
			tt.Advance(40 * time.Millisecond)
		}
	}
	// A group of 路由组 is a page over the list.
	r.Push("/routes")
	tt.Advance(time.Second)
	u.openRoutes("ai", "")
	r.Push(phoneGroupPath)
	for range 8 {
		tt.Advance(40 * time.Millisecond)
	}
	if !tt.HasText("AI 服务") {
		t.Error("the group's page does not show the group")
	}
	r.Back()
	for range 8 {
		tt.Advance(40 * time.Millisecond)
	}
	if got := r.Path(); got != "/routes" {
		t.Errorf("back from the group is at %s, want /routes", got)
	}
}

// Android's back is Escape and then the Back key: on a page of the 设置 tab
// it goes back a page and stays in the tab; on the tab's first page it goes
// to 代理; there, with nothing open, it is not taken, and leaves the app.
func TestPhoneBack(t *testing.T) {
	u := fixtureUI()
	tt := phoneTester(t, u)
	back := func() {
		tt.Key(0, ui.KeyEscape)
		tt.Key(0, ui.KeyBack)
		tt.Frame()
		// The Escape nothing took comes again in a frame after.
		tt.Key(0, ui.KeyEscape)
		tt.Frame()
		tt.Advance(time.Second)
	}
	u.page = "settings"
	tt.Frame()
	u.phone.router.Push("/s/general")
	tt.Advance(time.Second)
	back()
	if u.page != "settings" || u.phone.router.Path() != "/" {
		t.Fatalf("back from a page is at %s %s, want the list of 设置", u.page, u.phone.router.Path())
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if u.page != "home" {
		t.Errorf("back on the list of 设置 is at %s, want 代理", u.page)
	}
	u.home.x = "speed"
	tt.Advance(time.Second)
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if u.home.x != "" {
		t.Errorf("back with a cell open left %q open", u.home.x)
	}
}
