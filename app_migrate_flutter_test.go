package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/oboo/moho/internal/provider"
	"github.com/oboo/moho/internal/routes"
	"github.com/oboo/moho/internal/settings"
)

// flutterFixture lays out an Android app's folder as the Flutter app leaves
// it: its Go stores in files/core, written by the same packages, and its
// preferences in shared_prefs/bowel.xml. It returns this app's folder,
// files/bowel, still empty.
func flutterFixture(t *testing.T, prefs string) (data string) {
	t.Helper()
	root := t.TempDir()
	old := filepath.Join(root, "files", "core")
	st, err := settings.Open(old)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.Update(func(s *settings.Settings) {
		s.Language = "ja"
		s.Mode = "global"
		s.Rules = []routes.UserRule{{Kind: routes.KindSuffix, Value: "example.com", Route: "ai"}, {Kind: "geo", Value: "youtube", Route: "stream"}}
		s.Tailnet = settings.Tailnet{On: true, Hostname: "bowel-android", StateID: "s1"}
	}); err != nil {
		t.Fatal(err)
	}
	ps, err := provider.Open(filepath.Join(old, "providers"))
	if err != nil {
		t.Fatal(err)
	}
	src := filepath.Join(root, "nodes.yaml")
	if err := os.WriteFile(src, []byte("proxies:\n  - {name: tokyo, type: ss, server: 192.0.2.1, port: 8388, cipher: aes-128-gcm, password: x}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := ps.AddFile(src); err != nil {
		t.Fatal(err)
	}
	for name, body := range map[string]string{
		"stats.json":                    `{"date":"2026-11-26","todayDown":1}`,
		"GeoSite.dat":                   "updated by the Flutter app",
		"cache.db":                      "picked nodes",
		"rulesets/index.json":           "[]",
		"tailscale/s1/tailscaled.state": "node key",
		"route-traffic.json":            "{}",
	} {
		p := filepath.Join(old, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if prefs != "" {
		p := filepath.Join(root, "shared_prefs", "bowel.xml")
		if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(prefs), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return filepath.Join(root, "files", "bowel")
}

const flutterPrefs = `<?xml version='1.0' encoding='utf-8' standalone='yes' ?>
<map>
    <string name="setupDone">1</string>
    <string name="skin">sakura</string>
    <string name="accent"></string>
    <string name="appearance">dark</string>
    <string name="borders">twisted</string>
    <string name="vpnExcluded">com.android.chrome,org.telegram.messenger</string>
</map>
`

// TestMigrateFlutter: installed over the Flutter app, this app starts with
// its settings, providers, rule data, picked nodes, Tailscale node and the
// preferences it kept outside the settings, and leaves the Flutter app's
// files as they were.
func TestMigrateFlutter(t *testing.T) {
	data := flutterFixture(t, flutterPrefs)
	old, prefs := flutterData(data)
	moved, err := migrateFlutter(data, old, prefs)
	if err != nil || !moved {
		t.Fatalf("moved %v, %v", moved, err)
	}
	st, err := settings.Open(data)
	if err != nil {
		t.Fatal(err)
	}
	s := st.Get()
	if s.Language != "ja" || s.Mode != "global" || len(s.Rules) != 2 || s.Rules[1].Value != "youtube" {
		t.Errorf("settings: language %q, mode %q, rules %v", s.Language, s.Mode, s.Rules)
	}
	if s.Tailnet.StateID != "s1" || !s.Tailnet.On {
		t.Errorf("tailnet: %+v", s.Tailnet)
	}
	if s.Skin != "sakura" || s.Accent != skinByID("sakura").accent || s.Appearance != "dark" || s.Borders != "twisted" {
		t.Errorf("look: skin %q accent %q appearance %q borders %q", s.Skin, s.Accent, s.Appearance, s.Borders)
	}
	if !slices.Equal(s.VPNExcluded, []string{"com.android.chrome", "org.telegram.messenger"}) {
		t.Errorf("apps left out: %q", s.VPNExcluded)
	}
	ps, err := provider.Open(filepath.Join(data, "providers"))
	if err != nil {
		t.Fatal(err)
	}
	if l := ps.List(); len(l) != 1 {
		t.Errorf("providers: %+v", l)
	} else if b, err := ps.Content(l[0].ID); err != nil || len(b) == 0 {
		t.Errorf("provider's nodes: %q, %v", b, err)
	}
	for _, f := range []string{"stats.json", "rulesets/index.json", "core/GeoSite.dat", "core/cache.db"} {
		want, _ := os.ReadFile(filepath.Join(old, filepath.Base(f)))
		if filepath.Dir(f) == "rulesets" {
			want, _ = os.ReadFile(filepath.Join(old, f))
		}
		if got, err := os.ReadFile(filepath.Join(data, f)); err != nil || string(got) != string(want) {
			t.Errorf("%s: %q, %v; want %q", f, got, err, want)
		}
	}
	if b, err := os.ReadFile(filepath.Join(data, "core", "tailscale", "s1", "tailscaled.state")); err != nil || string(b) != "node key" {
		t.Errorf("the Tailscale node's state: %q, %v", b, err)
	}
	if !exists(filepath.Join(old, "settings.json")) || !exists(filepath.Join(old, "tailscale", "s1", "tailscaled.state")) {
		t.Error("the Flutter app's files are gone")
	}
	if exists(filepath.Join(data, "settings.json.flutter")) {
		t.Error("the settings' temporary file stayed")
	}

	// Once: this app's own settings are not overwritten again.
	if _, err := st.Update(func(s *settings.Settings) { s.Mode = "rule" }); err != nil {
		t.Fatal(err)
	}
	if moved, err := migrateFlutter(data, old, prefs); moved || err != nil {
		t.Errorf("again: moved %v, %v", moved, err)
	}
	if st2, _ := settings.Open(data); st2.Get().Mode != "rule" {
		t.Error("a second start brought the Flutter app's settings back")
	}
}

// TestMigrateFlutterSkinOnly: a skin picked with its own color, and no
// preferences file at all.
func TestMigrateFlutterSkinOnly(t *testing.T) {
	data := flutterFixture(t, `<map><string name="skin">phosphor</string></map>`)
	old, prefs := flutterData(data)
	if moved, err := migrateFlutter(data, old, prefs); err != nil || !moved {
		t.Fatalf("moved %v, %v", moved, err)
	}
	st, _ := settings.Open(data)
	if s := st.Get(); s.Skin != "phosphor" || s.Accent != skinByID("phosphor").accent || len(s.VPNExcluded) != 0 {
		t.Errorf("skin %q accent %q apps %q", s.Skin, s.Accent, s.VPNExcluded)
	}

	data = flutterFixture(t, "")
	old, prefs = flutterData(data)
	if moved, err := migrateFlutter(data, old, prefs); err != nil || !moved {
		t.Fatalf("no preferences: moved %v, %v", moved, err)
	}
	st, _ = settings.Open(data)
	if s := st.Get(); s.Skin != settings.Defaults.Skin || s.Accent != settings.Defaults.Accent {
		t.Errorf("no preferences: skin %q accent %q", s.Skin, s.Accent)
	}
}

// TestMigrateFlutterNothing: a first install has nothing to bring.
func TestMigrateFlutterNothing(t *testing.T) {
	data := filepath.Join(t.TempDir(), "files", "bowel")
	old, prefs := flutterData(data)
	if moved, err := migrateFlutter(data, old, prefs); moved || err != nil {
		t.Errorf("moved %v, %v", moved, err)
	}
	if exists(data) {
		t.Error("made a folder for nothing")
	}
}
