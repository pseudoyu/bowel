package main

// The Android app this one replaces is a Flutter app over the same Go stores
// (mobile/bridge), installed as com.oboo.bowel. This app's Android build takes
// that package and key (scripts/build-android.sh), so installed over it, it is
// an update that finds the Flutter app's files. Those are in another folder,
// and a few are in Android's preferences rather than in the settings:
// migrateFlutter brings them here once, at the first start.

import (
	"encoding/json"
	"encoding/xml"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/oboo/moho/internal/core"
	"github.com/oboo/moho/internal/geodata"
)

// flutterData is where the Flutter app keeps its data, beside data (this
// app's folder, files/bowel): its Go stores in files/core, and its
// preferences in shared_prefs/bowel.xml.
func flutterData(data string) (dir, prefs string) {
	files := filepath.Dir(data)
	return filepath.Join(files, "core"), filepath.Join(filepath.Dir(files), "shared_prefs", "bowel.xml")
}

// migrateFlutter copies the Flutter app's data in old, and the preferences in
// prefs, into data, when data has no settings yet and old has. It reports
// whether it did. The settings are written last, so that an update cut short
// starts again at the next start. The Flutter app's files stay where they
// are.
func migrateFlutter(data, old, prefs string) (bool, error) {
	if exists(filepath.Join(data, "settings.json")) {
		return false, nil
	}
	raw, err := os.ReadFile(filepath.Join(old, "settings.json"))
	if err != nil {
		return false, nil // no Flutter app here before
	}
	var s map[string]json.RawMessage
	if err := json.Unmarshal(raw, &s); err != nil {
		return false, err
	}
	coreDir := filepath.Join(data, "core")
	if err := os.MkdirAll(coreDir, 0o700); err != nil {
		return false, err
	}
	for _, d := range []string{"providers", "rulesets"} {
		if err := copyTree(filepath.Join(old, d), filepath.Join(data, d)); err != nil {
			return false, err
		}
	}
	for _, f := range []string{"stats.json", "locations.json"} {
		if err := copyNew(filepath.Join(old, f), filepath.Join(data, f)); err != nil {
			return false, err
		}
	}
	// The core's own: the rule data, which the Flutter app may have
	// updated, and the nodes picked in the groups (mihomo's cache).
	for _, f := range []string{geodata.SiteFile, geodata.IPFile, "cache.db"} {
		if err := copyNew(filepath.Join(old, f), filepath.Join(coreDir, f)); err != nil {
			return false, err
		}
	}
	// And the state of the Tailscale node settings.Tailnet names, kept in
	// the core's folder, so that the node keeps its name and its login
	// once this app runs one: this is the only start that brings it.
	if err := copyTree(filepath.Join(old, core.TsnetStateDir), filepath.Join(coreDir, core.TsnetStateDir)); err != nil {
		return false, err
	}

	p := readPrefs(prefs)
	set := func(k string, v any) {
		if b, err := json.Marshal(v); err == nil {
			s[k] = b
		}
	}
	for _, k := range []string{"skin", "appearance", "borders"} {
		if v := p[k]; v != "" {
			set(k, v)
		}
	}
	switch {
	case p["accent"] != "":
		set("accent", p["accent"])
	case p["skin"] != "":
		set("accent", skinByID(p["skin"]).accent) // "" is the skin's own color
	}
	var apps []string
	for _, a := range strings.Split(p["vpnExcluded"], ",") {
		if a = strings.TrimSpace(a); a != "" {
			apps = append(apps, a)
		}
	}
	if len(apps) > 0 {
		set("vpnExcluded", apps)
	}
	out, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return false, err
	}
	tmp := filepath.Join(data, "settings.json.flutter")
	if err := os.WriteFile(tmp, out, 0o600); err != nil {
		return false, err
	}
	return true, os.Rename(tmp, filepath.Join(data, "settings.json"))
}

// readPrefs is the strings of an Android preferences file, which is all the
// Flutter app keeps there.
func readPrefs(path string) map[string]string {
	m := map[string]string{}
	b, err := os.ReadFile(path)
	if err != nil {
		return m
	}
	var doc struct {
		Strings []struct {
			Name  string `xml:"name,attr"`
			Value string `xml:",chardata"`
		} `xml:"string"`
	}
	if xml.Unmarshal(b, &doc) == nil {
		for _, s := range doc.Strings {
			m[s.Name] = s.Value
		}
	}
	return m
}

// copyTree copies the files under src that dst lacks; no src, nothing.
func copyTree(src, dst string) error {
	return filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			if path == src && os.IsNotExist(err) {
				return nil
			}
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		if d.IsDir() {
			return os.MkdirAll(filepath.Join(dst, rel), 0o700)
		}
		return copyNew(path, filepath.Join(dst, rel))
	})
}

// copyNew copies the file src to dst, unless there is no src or dst is there.
func copyNew(src, dst string) error {
	if exists(dst) {
		return nil
	}
	in, err := os.Open(src)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	defer in.Close()
	tmp := dst + ".part"
	out, err := os.OpenFile(tmp, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	if err := out.Close(); err != nil {
		return err
	}
	return os.Rename(tmp, dst)
}
