package main

import "github.com/egoist/mygo/ui"

// phoneWidth is the width under which a page lays itself out for a phone:
// one column, sheets for menus, room for a thumb. Desktop windows are wider
// than this (the window's minimum), so their layouts are untouched.
const phoneWidth = 600

// The phone's type scale, in DIPs: 12 for times and tags, 13 for the line
// under a title, 14 and 15 for body and values, 16 for a row's title, 17
// for a section's, 20 and up for a page's and the big numbers. No half
// sizes: between two steps they read as a mistake. Weights are the
// desktop's; Android's text engine sets them a step heavier
// (third_party/mygo/internal/text/paint_android.go, paintWeight).

// onPhone is whether the window is laid out at a phone's width, followed
// where it is read in a binding.
func onPhone() bool {
	w := ui.Current().Size().Get().Width
	return w > 0 && w < phoneWidth
}

// phoneDef is a page registered with phonePage.
type phoneDef struct {
	pattern string
	build   func(u *UI, p *pal, r *ui.Route)
}

var phonePages []phoneDef

// phonePage registers a page pushed over the tabs at a path matching
// pattern ("/settings/routes", "/settings/routes/{id}"): build draws its
// body, under the shell's bar with its back button and r's title
// (r.Title). The body scrolls by itself, in a ui.Scroll of its own. Call
// it in an init: it is in the foundation, not the shell's file, so that a
// ported screen's init doesn't call a stub.
func phonePage(pattern string, build func(u *UI, p *pal, r *ui.Route)) {
	phonePages = append(phonePages, phoneDef{pattern, build})
}
