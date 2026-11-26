package main

// The phone's layout. A window as narrow as a phone's shows the same pages
// as the desktop's, built by the same functions from the same state, laid
// out for a narrow screen held in one hand: no title bar, the tabs in a
// bar at the bottom, the board's cells in rows, the settings as a page of
// their own with 路由组 under them. Only the layout changes: what a cell,
// a row or an option is, and what it does, is the desktop's. A wide window
// never comes here.
//
// It follows docs/mobile-ui-parity.md, which sets it beside the Flutter
// app's screens, and MyGo's own pattern for a narrow window
// (examples/gallery: one width under which the view is compact, the pages
// in a ui.Router).

import (
	"cmp"
	"fmt"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/mobile"

	"github.com/oboo/moho/internal/i18n"
	"github.com/oboo/moho/internal/routes"
	"github.com/oboo/moho/internal/settings"
)

// narrowWidth is the width under which a window is laid out as a phone's:
// the Flutter app's own, which calls a window narrower than 600 a phone.
const narrowWidth = 600

// narrow says that the frame being built is a phone's layout. The main
// window's view sets it for every frame from the window's width, and the
// other windows' views clear it, so what they share reads it as theirs.
var narrow bool

// gutter is the space left at the sides of a page: the desktop's 26, and
// 16 on a phone.
func gutter() float32 {
	if narrow {
		return 16
	}
	return 26
}

// phoneUI is what the phone's layout keeps: the pages of its 设置 tab, and
// the apps 不走 bowel 的 App lists.
type phoneUI struct {
	// router is the 设置 tab's pages: "/" lists the sections, "/s/{id}"
	// is one, "/routes" is 路由组 and "/apps" is 不走 bowel 的 App.
	router ui.Router

	apps     []PhoneApp // the installed apps, by name; nil until listed
	appsBusy bool       // a listing is under way
	appsDone bool       // listed, however many
	appQ     string     // what 搜索 App holds
	appList  ui.ListState

	inGroup bool // the page of 路由组 being built is a group's, not the list

	rest   bool      // back leaves the tab: its page has nothing open
	restAt time.Time // since when
}

// phoneTabs are the bar's tabs: the desktop's pages, with the settings,
// a window of their own there, in the place of 路由组, which is under them.
var phoneTabs = []struct {
	id   string
	icon *ui.SVG
}{
	// Lucide's gauge, audio-lines and layers (ISC licence), and the gear.
	{"home", icon(`<path d="m12 14 4-4"/><path d="M3.34 19a10 10 0 1 1 17.32 0"/>`)},
	{"activity", icon(`<path d="M2 10v3"/><path d="M6 6v11"/><path d="M10 3v18"/><path d="M14 8v7"/><path d="M18 5v13"/><path d="M22 10v3"/>`)},
	{"providers", icon(`<path d="M12.83 2.18a2 2 0 0 0-1.66 0L2.6 6.08a1 1 0 0 0 0 1.83l8.58 3.91a2 2 0 0 0 1.66 0l8.58-3.9a1 1 0 0 0 0-1.83z"/><path d="M2 12a1 1 0 0 0 .58.91l8.6 3.91a2 2 0 0 0 1.65 0l8.58-3.9A1 1 0 0 0 22 12"/><path d="M2 17a1 1 0 0 0 .58.91l8.6 3.91a2 2 0 0 0 1.65 0l8.58-3.9A1 1 0 0 0 22 17"/>`)},
	{"settings", gear},
}

// phoneTabName is a tab's name: the page's, as the desktop's tabs say it.
func phoneTabName(id string) string {
	for _, pg := range pages {
		if pg.id == id {
			return i18n.T(pg.zh, pg.en)
		}
	}
	return i18n.T("设置", "Settings")
}

// phoneMain is the window on a phone: the page, and the bar of tabs under
// it. What the desktop's title bar says beside its tabs, here is a line
// over the page, only while there is something to say.
func (u *UI) phoneMain(c *ui.Context, p *pal) {
	for _, m := range u.set.toasts {
		c.Toast(m)
	}
	u.set.toasts = nil
	// 路由组 is a page of the settings here: whatever sends the desktop's
	// window to its tab goes there.
	if u.page == "routes" {
		u.page = "settings"
		if !strings.HasPrefix(u.phone.router.Path(), "/routes") {
			u.phone.router.Push("/routes")
		}
		// Sent to a service of a group: to the group's own page.
		if u.routes.reveal != "" && u.phone.router.Path() != phoneGroupPath {
			u.phone.router.Push(phoneGroupPath)
		}
	}
	// Asked before the page is built: a back that closes what a page has
	// open must not, in the same frame, also leave the tab.
	rest := u.page != "home" && u.phoneAtRest()
	if rest && !u.phone.rest {
		u.phone.restAt = c.Now()
	}
	u.phone.rest = rest
	ui.Column(c.Key("main")).Grow(1).Children(func() {
		u.phoneNotice(c, p)
		ui.Box(c).Grow(1).Children(func() {
			ui.Column(c.Key(u.page)).Absolute().Fill().Children(func() {
				switch u.page {
				case "activity":
					u.activityPage(c, p)
				case "providers":
					u.providersPage(c, p)
				case "settings":
					u.phoneSettings(c, p)
				default:
					u.homePage(c, p)
					u.phoneState(c, p)
				}
			})
		})
		u.phoneBar(c, p, rest)
	})
}

// phoneBar is the bar of tabs: the toolkit's own for phones, in the
// skin's colors. Back on another tab's first page returns to 代理.
func (u *UI) phoneBar(c *ui.Context, p *pal, rest bool) {
	sel := 0
	var tabs []mobile.BarButton
	for i, t := range phoneTabs {
		if t.id == u.page {
			sel = i
		}
		warn := t.id == "providers" && u.providerWarn()
		tabs = append(tabs, mobile.BarButton{Label: phoneTabName(t.id), Icon: func(pt *ui.Painter, r ui.Rect, col ui.Color) {
			pt.Icon(t.icon, r, col)
			if warn {
				pt.Fill(ui.Rect{X: r.X + r.W - 3, Y: r.Y - 2, W: 7, H: 7}, p.warn, 3.5)
			}
		}})
	}
	was := sel
	bar := mobile.BottomBar(c, &sel, tabs...).BorderWidth(1, 0, 0, 0).BorderColor(p.hair2)
	if bar.Changed() && sel != was {
		u.phoneTab(phoneTabs[sel].id)
	}
	if rest {
		now := c.Now()
		c.OnWindowShortcut(0, ui.KeyEscape, func() {
			// Android's back comes as Escape, then as the Back key a
			// Router takes; the Escape nothing took comes again a frame
			// after the page it went back from is gone, and is not a
			// second back.
			if now.Sub(u.phone.restAt) > phoneBackGrace {
				u.phoneTab("home")
			}
		})
	}
}

// phoneTab goes to a tab, at its first page, with nothing open on the one
// left: a tab is a place, as on the desktop.
func (u *UI) phoneTab(id string) {
	u.home.x, u.home.sub = "", ""
	if id == "settings" && u.page != "settings" {
		u.phone.router = ui.Router{}
	}
	u.page = id
}

// phoneBackGrace is how long after a page closed a back is still the one
// that closed it.
const phoneBackGrace = 300 * time.Millisecond

// phoneAtRest says that the page shown has nothing of its own for back to
// close: back then leaves the tab.
func (u *UI) phoneAtRest() bool {
	switch u.page {
	case "activity":
		return u.act.open == ""
	case "providers":
		return u.prov.open == "" && u.prov.renaming == "" && u.prov.confirm == ""
	case "settings":
		return !u.phone.router.CanGoBack()
	}
	return true
}

// phoneNotice is the title bar's notices on a phone: what needs attention
// and the update's line, each on a line of its own over the page. Nothing
// to say, no line.
func (u *UI) phoneNotice(c *ui.Context, p *pal) {
	if is := u.snap.Issue; is != nil && u.snap.State != StateOff {
		ui.Row(c.Key("issue")).Padding(8, gutter(), 6, gutter()).Shrink(0).Children(func() { u.notice(c, p) })
	}
	if u.updateLine(c) != nil {
		ui.Row(c.Key("update-line")).Padding(6, gutter()).Shrink(0).Children(func() { u.updateNotice(c, p) })
	}
}

// phoneState is the title bar's state, on a phone over the board's map,
// its top row: out of the way of the thumb, where it is only read.
func (u *UI) phoneState(c *ui.Context, p *pal) {
	if u.home.x == "map" {
		return // the open map has its own head there
	}
	ui.Row(c.Key("state")).Absolute().Left(12).Top(10).IgnoreInput(true).Children(func() { u.statePill(c, p) })
}

// ---- The board ----

// phoneRows are the board's rows on a phone, top to bottom: what is read at
// the top, what is pressed under the thumb. 刚刚, the desktop's last cell,
// is 日志's first lines there, and has no cell here.
var phoneRows = [][]string{{"map"}, {"speed", "apps"}, {"routes"}, {"mode", "takeover"}, {"hero"}}

// The rows' heights at rest, in the order of phoneRows (the map takes
// what is left), and what a row and a cell beside the open one keep.
var phoneRowH = [...]float32{0, 112, 150, 108, 236}

const (
	phoneMapMin   = 96
	phoneStripH   = 52
	phoneMapStrip = 64
	phoneSideW    = 118
)

// phoneCells are the cells of the phone's board, in the order of its rows.
var phoneCells = func() []cell {
	var out []cell
	for r, row := range phoneRows {
		for i, id := range row {
			out = append(out, cell{id: id, r: r + 1, cols: []int{i + 1}})
		}
	}
	return out
}()

// boardCells are the cells the board shows: the desktop's, or a phone's.
func boardCells() []cell {
	if narrow {
		return phoneCells
	}
	return cells
}

// boardBoxes are the cells' rectangles on a board of w×h with cell x open,
// "" for none: the desktop's grid, or a phone's rows.
func (u *UI) boardBoxes(x string, w, h float32) map[string]ui.Rect {
	if narrow {
		return phoneBoxes(x, w, h)
	}
	cols, rows := u.tracks(x)
	return boxes(cols, rows, w, h)
}

// phoneBoxes lays the phone's rows out on a board of w×h (1 DIP gaps). At
// rest the map has what the other rows leave. With a cell open, its row
// has what the others, squeezed to strips, leave, and a cell beside it in
// its row keeps a narrow column.
func phoneBoxes(x string, w, h float32) map[string]ui.Rect {
	n := len(phoneRows)
	hs := make([]float32, n)
	open := -1
	for r, row := range phoneRows {
		for _, id := range row {
			if id == x {
				open = r
			}
		}
	}
	gaps := float32(n - 1)
	if open < 0 {
		var fixed float32
		for r := 1; r < n; r++ {
			hs[r] = phoneRowH[r]
			fixed += hs[r]
		}
		hs[0] = h - gaps - fixed
		if hs[0] < phoneMapMin {
			// A short screen: every row gives up its share.
			k := (h - gaps - phoneMapMin) / fixed
			for r := 1; r < n; r++ {
				hs[r] *= k
			}
			hs[0] = phoneMapMin
		}
	} else {
		var rest float32
		for r := range hs {
			if r == open {
				continue
			}
			hs[r] = phoneStripH
			if r == 0 {
				hs[r] = phoneMapStrip
			}
			rest += hs[r]
		}
		hs[open] = h - gaps - rest
	}
	out := map[string]ui.Rect{}
	var y float32
	for r, row := range phoneRows {
		if len(row) == 1 {
			out[row[0]] = ui.Rect{X: 0, Y: y, W: w, H: hs[r]}
		} else {
			left := (w - 1) / 2
			switch x {
			case row[0]:
				left = w - 1 - phoneSideW
			case row[1]:
				left = phoneSideW
			}
			out[row[0]] = ui.Rect{X: 0, Y: y, W: left, H: hs[r]}
			out[row[1]] = ui.Rect{X: left + 1, Y: y, W: w - 1 - left, H: hs[r]}
		}
		y += hs[r] + 1
	}
	return out
}

// ---- 设置 ----

// phoneSettings is the 设置 tab: the settings window's sidebar as a page,
// and each section it lists as a page pushed over it, as the toolkit's own
// narrow layout does (examples/gallery). 路由组, a tab on the desktop, is
// a page here too.
func (u *UI) phoneSettings(c *ui.Context, p *pal) {
	r := &u.phone.router
	r.View(c, func(rt *ui.Route) {
		switch {
		case rt.Match("/apps"):
			title := i18n.T("不走 bowel 的 App", "Apps that skip bowel")
			rt.Title(title)
			u.phonePageBar(c, p, title)
			u.phoneApps(c, p)
		case rt.Match(phoneGroupPath):
			title := i18n.T("路由组", "Routes")
			for _, rv := range u.snap.Routes {
				if rv.ID == u.routes.group {
					title = rv.Name
				}
			}
			rt.Title(title)
			u.phonePageBar(c, p, i18n.T("路由组", "Routes"))
			ui.Column(c).Grow(1).MinHeight(0).Children(func() { u.phone.inGroup = true; u.routesPage(c, p) })
		case rt.Match("/routes"):
			title := i18n.T("路由组", "Routes")
			rt.Title(title)
			u.phonePageBar(c, p, title)
			ui.Column(c).Grow(1).MinHeight(0).Children(func() { u.phone.inGroup = false; u.routesPage(c, p) })
		case rt.Match("/s/{id}"):
			u.set.section = rt.Param("id")
			sec := u.settingsSection()
			rt.Title(sec.name())
			u.phonePageBar(c, p, sec.name())
			ui.Scroll(c.Key(sec.id)).Grow(1).Padding(0, gutter(), 24, gutter()).Children(func() {
				ui.Column(c).Children(func() { sec.body(u, c, p, u.shownSettings()) })
			})
		default:
			rt.Title(i18n.T("设置", "Settings"))
			u.phoneSettingsList(c, p)
		}
	})
}

// phonePageBar is the bar over a page pushed in the 设置 tab: back, and
// the page's title.
func (u *UI) phonePageBar(c *ui.Context, p *pal, title string) {
	mobile.TopBar(c, mobile.TopBarOptions{Title: title, Background: &p.paper, Leading: func() { ui.BackButton(c, &u.phone.router) }})
}

// phoneSettingsList is the 设置 tab's first page: the sections, as the
// settings window's sidebar lists them, each a row to tap, with 路由组
// before them and the core's version and state after.
func (u *UI) phoneSettingsList(c *ui.Context, p *pal) {
	pageHead(c, p, "bowel", i18n.T("设置", "Settings"), "", false, nil)
	ui.Scroll(c.Key("sections")).Grow(1).Padding(0, 0, 24, 0).Children(func() {
		row := func(id string, pic *ui.SVG, name, value, path string) {
			e := mobile.ListRow(c.Key(id), mobile.RowOptions{Title: name, Disclosure: true,
				Leading:  func() { ui.Icon(c, pic).Size(20, 20).TextColor(p.ink2) },
				Trailing: func() { ui.Text(c, value).FontSize(13).TextColor(p.mute).NoWrap() },
			}).BorderWidth(0, 0, 1, 0).BorderColor(p.hair2)
			if e.Clicked() {
				u.phone.router.Push(path)
			}
		}
		groups := 0
		for _, rv := range u.snap.Routes {
			if rv.ID != "" {
				groups++
			}
		}
		head := func(s string) { kicker(c, p, s).Padding(18, 16, 4, 16) }
		if phone != nil {
			head(i18n.T("接管", "Takeover"))
			u.phoneVPNRows(c, p)
		}
		head(i18n.T("路由与规则", "Routes and rules"))
		row("routes", phoneRoutesIcon, i18n.T("路由组", "Routes"), itoa(groups), "/routes")
		head(i18n.T("选项", "Options"))
		for _, sec := range settingsSections {
			if !sectionShown(sec.id) {
				continue
			}
			value := ""
			switch sec.id {
			case "core":
				value = u.snap.Core.Version
			case "about":
				value = u.snap.Version
			}
			row(sec.id, sec.icon, sec.name(), value, "/s/"+sec.id)
		}
	})
}

// sectionShown says whether the settings list a section on this system.
// What a phone has no use for is left out of its list: there is no menu
// bar, no port for other programs' proxy settings to point at, and no
// terminal to set up.
func sectionShown(id string) bool {
	if !onPhone() {
		return true
	}
	switch id {
	case "inbound", "devnet", "mcp", "controller":
		return false
	}
	return true
}

// phoneOS is whether the system is a phone's: a variable for the tests,
// which draw a phone's screens on a desktop.
var phoneOS = runtime.GOOS == "android" || runtime.GOOS == "ios"

// onPhone says that the system is a phone's, whatever the window's width:
// what it has no way to do (a system proxy, a menu bar, a file manager) is
// left out, and its one way of taking over is called what it is, a VPN.
func onPhone() bool { return phoneOS }

// phoneRoutesIcon is 路由组's mark in the list: Lucide's split (ISC licence).
var phoneRoutesIcon = icon(`<path d="M16 3h5v5"/><path d="M8 3H3v5"/><path d="M12 22v-8.3a4 4 0 0 0-1.172-2.872L3 3"/><path d="m15 9 6-6"/>`)

// ---- 日志 ----

// phoneActList is the list of connections on a phone: the desktop table's
// columns do not fit, so a connection is two lines, where it goes and how
// it got there on the left, how fast and for how long on the right. The
// rest of the columns are in what a row opens into, as on the desktop.
func (u *UI) phoneActList(c *ui.Context, p *pal, rows []Conn) {
	a := &u.act
	a.list.Key = func(i int) any { return rows[i].ID }
	a.list.KeepOffset = true
	ui.List(c.Key("conns"), &a.list, len(rows), func(i int) { u.phoneActRow(c, p, i, rows[i]) }).
		Grow(1).Padding(0, 0, 16, 0).Children(func() { u.actEmpty(c, p, len(rows)) })
}

func (u *UI) phoneActRow(c *ui.Context, p *pal, i int, cn Conn) {
	a := &u.act
	id := cn.ID
	open := a.open == id
	ui.Column(c.Key(id)).Children(func() {
		row := ui.ButtonBase(c.Key("row")).Row().Gap(10).Padding(10, gutter()).AlignItems(ui.Center).BorderWidth(0, 0, 1, 0).BorderColor(p.hair2).
			Label(cn.App + " " + actTarget(cn))
		if open {
			row.Background(p.paper2)
		}
		row.OnClick(func() {
			if a.open == id {
				a.open = ""
			} else {
				a.open = id
				a.list.ScrollIntoView(i)
			}
		})
		ink, ink2 := p.ink, p.ink2
		if cn.Status != "active" {
			ink, ink2 = p.ink2, p.mute
		}
		row.Children(func() {
			ui.Box(c).Size(7, 7).Radius(p.r(4)).Background(actDot(p, cn)).Shrink(0)
			ui.Column(c).Gap(3).Grow(1).Shrink(1).Basis(0).MinWidth(0).Children(func() {
				host := cn.Host
				if host == "" {
					host = cn.IP
				}
				actClip(ui.RichText(c, ui.Span{Text: host, Size: 14, Weight: 600, Color: ink}, ui.Span{Text: fmt.Sprintf(":%d", cn.Port), Size: 11.5, Color: p.mute}))
				ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
					swatch(c, p.routeColor(cn.Route), 8).Shrink(0)
					spans := u.actWhere(p, cn, ink2)
					if cn.App != "" {
						spans = append(spans, ui.Span{Text: " · " + cn.App, Size: 12, Color: p.mute})
					}
					actClip(ui.RichText(c, spans...)).Grow(1).Shrink(1).Basis(0).MinWidth(0)
				})
			})
			ui.Column(c).Gap(3).AlignItems(ui.End).Shrink(0).Children(func() {
				rate := "—"
				if cn.Status == "active" {
					rate = fmtRate(cn.DownRate + cn.UpRate)
				}
				ui.Text(c, rate).FontSize(12.5).FontFeatures("tnum").TextColor(ink).NoWrap()
				word, col := actFmtDur(actDuration(cn, time.Now())), p.mute
				switch cn.Status {
				case "failed":
					word, col = i18n.T("失败", "Failed"), p.signal
				case "blocked":
					word, col = i18n.T("已拦截", "Blocked"), p.warn
				}
				ui.Text(c, word).FontSize(11.5).FontFeatures("tnum").TextColor(col).NoWrap()
			})
		})
		if open {
			u.actDetail(c, p, cn)
		}
	})
}

// ---- 接管, on a phone ----

// phoneVPNRows are the 设置 tab's first rows: the VPN and its switch, the
// apps left out of it, and the system's own setting that keeps it on.
func (u *UI) phoneVPNRows(c *ui.Context, p *pal) {
	t := u.snap.Takeover
	line := func(e ui.Element) ui.Element { return e.BorderWidth(0, 0, 1, 0).BorderColor(p.hair2) }
	value := func(s string) func() {
		return func() { ui.Text(c, s).FontSize(13).TextColor(p.mute).NoWrap() }
	}
	line(mobile.ListRow(c.Key("vpn"), mobile.RowOptions{Title: "VPN", Subtitle: u.tunStatus(), Trailing: func() {
		on := t.On && t.Tun.Wanted
		if toggle(c.Key("vpn-switch"), p, &on).Label(i18n.T("使用 VPN", "Use the VPN")).Disabled(u.pending("entry:tun")).Changed() && u.app != nil {
			u.do(func() error { return u.app.setTun(on) })
		}
	}}))
	left := len(u.shownSettings().VPNExcluded)
	word := i18n.T("无", "None")
	if left > 0 {
		word = fmt.Sprintf(i18n.T("%d 个", "%d"), left)
	}
	if line(mobile.ListRow(c.Key("apps"), mobile.RowOptions{Title: i18n.T("不走 bowel 的 App", "Apps that skip bowel"),
		Subtitle: i18n.T("排除列表：这些 App 直接联网，不经过 VPN", "Exclusion list: these apps connect directly, outside the VPN"), Disclosure: true, Trailing: value(word)})).Clicked() {
		u.phone.router.Push("/apps")
	}
	if line(mobile.ListRow(c.Key("always-on"), mobile.RowOptions{Title: i18n.T("始终开启 VPN", "Always-on VPN"),
		Subtitle: i18n.T("系统级，开机即接管", "The system's own: on from boot"), Disclosure: true, Trailing: value(i18n.T("系统设置", "System settings"))})).Clicked() {
		u.do(phone.OpenVPNSettings)
	}
}

// phoneTakeover is the open 接管 cell on a phone: its one way, the VPN,
// with what the desktop says of TUN, and the two rows that go with it.
func (u *UI) phoneTakeover(c *ui.Context, p *pal) {
	t := u.snap.Takeover
	u.detailHead(c, p, "takeover", i18n.T("接管", "Takeover"), func() { detailTitle(c, p, i18n.T("接管方式", "Takeover methods")) }, nil)
	ui.Scroll(c).Grow(1).Padding(4, gutter(), 18, gutter()).Children(func() {
		section(c, p, "VPN", i18n.T("这台设备上的所有应用", "Every app on this device"), func() {
			kv(c, p, [][2]string{{i18n.T("状态", "Status"), u.tunStatus()}, {i18n.T("协议栈", "Stack"), tunStackText(u.snap.Settings.TunStack)}, {"DNS", tunDNSText(u.snap.Settings)}})
		}, func() {
			on := t.On && t.Tun.Wanted
			if toggle(c.Key("tun"), p, &on).Label(i18n.T("使用 VPN", "Use the VPN")).Disabled(u.pending("entry:tun")).Changed() && u.app != nil {
				u.do(func() error { return u.app.setTun(on) })
			}
		})
		if phone == nil {
			return
		}
		section(c, p, i18n.T("不走 bowel 的 App", "Apps that skip bowel"), i18n.T("排除列表：这些 App 直接联网，不经过 VPN", "Exclusion list: these apps connect directly, outside the VPN"), func() {}, func() {
			btn(c.Key("apps"), p, i18n.T("选择…", "Choose…")).OnClick(func() {
				u.phoneTab("settings")
				u.phone.router.Push("/apps")
			})
		})
		section(c, p, i18n.T("始终开启 VPN", "Always-on VPN"), i18n.T("系统级，开机即接管", "The system's own: on from boot"), func() {}, func() {
			btn(c.Key("always-on"), p, i18n.T("系统设置", "System settings")).OnClick(func() { u.do(phone.OpenVPNSettings) })
		})
	})
}

// ---- 不走 bowel 的 App ----

// phoneLoadApps lists the installed apps once, off the window's thread:
// the system takes a moment over it.
func (u *UI) phoneLoadApps() {
	ph := &u.phone
	if phone == nil || ph.appsBusy || ph.appsDone {
		return
	}
	ph.appsBusy = true
	go func() {
		apps := phone.Apps()
		slices.SortFunc(apps, func(a, b PhoneApp) int {
			return cmp.Or(cmp.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)), cmp.Compare(a.ID, b.ID))
		})
		done := func() { ph.apps, ph.appsBusy, ph.appsDone = apps, false, true }
		if u.win != nil {
			u.win.Update(done)
		} else {
			done()
		}
	}()
}

// phoneExclude keeps the apps left out of the VPN, which starts again if
// it runs: on the page at once, as any option.
func (u *UI) phoneExclude(apps []string) {
	next := u.shownSettings().Clone()
	next.VPNExcluded = apps
	u.set.over = &next
	u.set.seq++
	if u.app == nil { // a test's UI, with no app behind it
		return
	}
	seq := u.set.seq
	go func() {
		err := phone.SetExcluded(apps)
		saved := u.app.settings.Get()
		u.settingsUpdate(func() {
			u.snap.Settings = saved
			if u.set.seq == seq {
				u.set.over = nil
			}
			if err != nil {
				u.set.toasts = append(u.set.toasts, err.Error())
			}
		})
	}()
}

// phoneApps is 不走 bowel 的 App: every app with a switch, off for one that
// stays out of bowel, and the list of those as text, to and from the
// clipboard, a package a line, as the Flutter app's.
func (u *UI) phoneApps(c *ui.Context, p *pal) {
	ph := &u.phone
	u.phoneLoadApps()
	out := u.shownSettings().VPNExcluded
	q := strings.ToLower(strings.TrimSpace(ph.appQ))
	var rows []PhoneApp
	for _, a := range ph.apps {
		if q == "" || strings.Contains(strings.ToLower(a.Name), q) || strings.Contains(strings.ToLower(a.ID), q) {
			rows = append(rows, a)
		}
	}
	// A package kept in the list that the system does not show: imported
	// from another phone, or since removed. It is listed, to be let go.
	for _, id := range out {
		if ph.appsDone && !slices.ContainsFunc(ph.apps, func(a PhoneApp) bool { return a.ID == id }) && (q == "" || strings.Contains(strings.ToLower(id), q)) {
			rows = append(rows, PhoneApp{ID: id})
		}
	}
	ui.Column(c).Gap(10).Padding(0, gutter(), 10, gutter()).Shrink(0).BorderWidth(0, 0, 1, 0).BorderColor(p.hair).Children(func() {
		ui.Text(c, i18n.T("关掉的 App 不走 bowel，直接联网，规则也管不到它。正在运行的 VPN 会重新连接一次。",
			"Apps turned off skip bowel and connect directly; no rule reaches them. A running VPN reconnects once.")).FontSize(12).TextColor(p.mute)
		// As the Flutter app says since 0.4.8: an app goes through a node
		// by a rule for it, in a route group, not here.
		ui.Text(c, i18n.T("这里不能给 App 指定节点。想让某个 App 走指定的路由组或节点，在路由组里给它加一条「应用」规则（需要 Android 10 及以上）。",
			"This list doesn't choose a node for an app. To send an app through a route group or node of your choice, add an “App” rule to that route group (Android 10 or later).")).FontSize(12).TextColor(p.mute)
		btn(c.Key("to-routes"), p, i18n.T("去路由组", "Open route groups")).AlignSelf(ui.Start).OnClick(func() { u.phone.router.Push("/routes") })
		ui.Text(c, i18n.T("导入导出的是不走 bowel 的包名，每行一个；别的客户端\"只代理选中 App\"的列表，在这里意思正好相反。",
			"Import and export carry the package names that skip bowel, one per line; another client's list of apps to proxy means the opposite here.")).FontSize(12).TextColor(p.mute)
		ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
			btn(c.Key("import"), p, i18n.T("从剪贴板导入", "Import from clipboard")).OnClick(func() {
				var ids []string
				for _, l := range strings.Fields(c.ReadClipboard()) {
					if strings.Contains(l, ".") && !slices.Contains(ids, l) {
						ids = append(ids, l)
					}
				}
				if len(ids) == 0 {
					u.toast(i18n.T("剪贴板里没有包名", "No package names on the clipboard"))
					return
				}
				u.phoneExclude(ids)
				u.toast(fmt.Sprintf(i18n.T("已导入 %d 个不走 bowel 的 App", "Imported %d apps left out of bowel"), len(ids)))
			})
			btn(c.Key("export"), p, i18n.T("导出到剪贴板", "Export to clipboard")).OnClick(func() {
				c.WriteClipboard(strings.Join(out, "\n"))
				u.toast(fmt.Sprintf(i18n.T("已复制 %d 个包名", "Copied %d package names"), len(out)))
			})
		})
		ui.SearchField(c.Key("app-q"), &ph.appQ).Placeholder(i18n.T("搜索 App", "Search apps")).Label(i18n.T("搜索 App", "Search apps"))
	})
	ph.appList.Key = func(i int) any { return rows[i].ID }
	ui.List(c.Key("app-list"), &ph.appList, len(rows), func(i int) {
		a := rows[i]
		name, gone := a.Name, a.Name == ""
		if gone {
			name = i18n.T("未安装", "Not installed")
		}
		on := !slices.Contains(out, a.ID)
		e := mobile.ListRow(c.Key(a.ID), mobile.RowOptions{Title: name, Subtitle: a.ID, Trailing: func() {
			if toggle(c.Key("on"), p, &on).Label(name).Changed() {
				next := slices.DeleteFunc(slices.Clone(out), func(id string) bool { return id == a.ID })
				if !on {
					next = append(next, a.ID)
				}
				u.phoneExclude(next)
			}
		}}).BorderWidth(0, 0, 1, 0).BorderColor(p.hair2)
		if gone {
			e.Opacity(.6)
		}
	}).Grow(1).Padding(0, 0, 16, 0).Children(func() {
		if len(rows) > 0 {
			return
		}
		msg := i18n.T("没有符合条件的 App", "No matching apps")
		if !ph.appsDone {
			msg = i18n.T("正在读取 App 列表…", "Listing the apps…")
		}
		ui.Text(c, msg).FontSize(12.5).TextColor(p.mute).Padding(40, gutter()).TextAlign(ui.Center).FillWidth()
	})
}

// ---- 路由组 ----

// phoneGroupPath is the page of the group chosen in 路由组.
const phoneGroupPath = "/routes/group"

// phoneRoutes is 路由组 on a phone. The desktop's two columns, the groups
// and the one chosen, are two pages: the list, and the group a tap on it
// pushes. Both are built by the desktop's own functions.
func (u *UI) phoneRoutes(c *ui.Context, p *pal, s settings.Settings, all []routes.Route, at, nsvc, nrules int) {
	st := &u.routes
	// Which of the two is being built, not where the router is: while one
	// comes in over the other, both are, in one frame.
	if u.phone.inGroup {
		main := ui.Scroll(c.Key("main:"+st.group)).Grow(1).Padding(8, gutter(), 24, gutter())
		st.main = ui.Local(main, "scroll", func() ui.ScrollState { return ui.ScrollState{} })
		mineUp := *ui.Local(main, "mine-up", func() bool { return hasMine(all[at]) })
		main.TrackScroll(st.main).Children(func() { u.routesGroup(c, p, all, all[at], mineUp) })
		return
	}
	ui.Scroll(c.Key("list")).Grow(1).Padding(0, 0, 24, 0).Children(func() {
		pageHead(c, p, i18n.T("路由组 · 流量往哪里去", "Routes · Where traffic goes"),
			fmt.Sprintf(i18n.T("%d 个路由组", "%d route groups"), len(all)),
			fmt.Sprintf(i18n.T("%d 个服务 · %d 条规则，写得越具体越优先", "%d services · %d rules, the more specific first"), nsvc, nrules), true, nil)
		u.routesTester(c, p, s, all)
		ui.Column(c).Gap(2).Padding(6, gutter()-10, 0, gutter()-10).Children(func() {
			for _, r := range all {
				if r.ID != routes.Default {
					u.routesItem(c, p, r)
				}
			}
			ui.Text(c, i18n.T("以上规则都没命中", "None of the rules above matched")).FontSize(11).FontWeight(600).TextColor(p.mute).SingleLine().Padding(8, 10, 2, 10)
			u.routesItem(c, p, all[slices.IndexFunc(all, func(r routes.Route) bool { return r.ID == routes.Default })])
			ui.Text(c, i18n.T("拖动可以调整顺序。规则集从上到下匹配；其他规则越具体越优先，同样具体时靠上的路由组优先。", "Drag to reorder. Rule sets match from the top down; other rules go most specific first, and of two equally specific ones the higher group's wins.")).
				FontSize(11).TextColor(p.mute).Padding(10, 10)
			btn(c.Key("new"), p, i18n.T("＋ 新建路由组", "＋ New route group")).AlignSelf(ui.Start).Margin(0, 10).OnClick(func() {
				u.newGroup(all)
				u.phone.router.Push(phoneGroupPath)
			})
		})
	})
}
