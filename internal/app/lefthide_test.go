package app

import (
	"slices"
	"testing"
	"time"

	"finallyshell/internal/config"
	"finallyshell/locales"

	"github.com/egoist/mygo/ui"
)

// The left column hides to a strip at the window's left edge, and the
// terminal takes its width; the strip and the shortcut show it again, and
// the choice is kept at the next start.
// settleLeft finishes the left column's slide, which takes 180 ms.
func settleLeft(tt *ui.Tester) {
	tt.Advance(250 * time.Millisecond)
	tt.Frame()
}

func TestLeftPanelHidden(t *testing.T) {
	a, p, tt, _, _ := panelApp(t)
	// The session fills its screen with a color of its own; the same
	// shows at the left column's x once the terminal takes the width.
	termBg := pixel(tt, 700, 400, 1)
	if got := pixel(tt, 60, 400, 1); got == termBg {
		t.Fatal("the terminal shows at the left column's x already")
	}
	a.setLeftPanelHidden(true)
	tt.Frame()
	settleLeft(tt)
	if !a.leftHidden || !config.LoadSettings().LeftPanelHidden {
		t.Fatalf("hidden %v, saved %v", a.leftHidden, config.LoadSettings().LeftPanelHidden)
	}
	if m := a.layoutNow(1280, 820); !m.leftHidden || m.hasLT || m.hasLB {
		t.Errorf("layout hidden %v, left %v/%v", m.leftHidden, m.hasLT, m.hasLB)
	}
	if r, ok := tt.Find("web-1"); !ok || r.Y > 60 {
		t.Errorf("the session tab at %+v, not above the content", r)
	}
	if got := pixel(tt, 60, 400, 1); got != termBg {
		t.Errorf("the terminal does not take the width: %v, want %v", got, termBg)
	}
	if _, ok := tt.Find(locales.ShowLeftPanel()); ok {
		t.Error("a strip's Show button, which the title bar's makes unnecessary")
	}
	saveShot(t, tt, "left-hidden-en.png")

	// The shortcut shows it again.
	k := a.shortcut(scToggleLeftPanel)
	tt.Key(k.Mods, k.Key)
	tt.Frame()
	settleLeft(tt)
	if a.leftHidden || config.LoadSettings().LeftPanelHidden {
		t.Errorf("shown %v, saved %v", a.leftHidden, config.LoadSettings().LeftPanelHidden)
	}
	if r, ok := tt.Find("web-1"); !ok || r.Y < 300 {
		t.Fatalf("the session row at %+v; texts %q", r, tt.Texts())
	}

	// Chinese.
	p.SetLocale("zh-Hans")
	tt.Frame()
	tt.Key(k.Mods, k.Key)
	tt.Frame()
	if !a.leftHidden || tt.HasText("显示左侧栏") {
		t.Errorf("hidden %v, or a strip's label", a.leftHidden)
	}
	saveShot(t, tt, "left-hidden-zh.png")
	tt.Key(k.Mods, k.Key)
	tt.Frame()
	if a.leftHidden {
		t.Error("the Chinese view did not show the left column")
	}
}

// leftPanelHidden is read back at the next start.
func TestLeftPanelHiddenRestored(t *testing.T) {
	a, p := testApp(t)
	a.setLeftPanelHidden(true)
	b := New(p)
	if !b.leftHidden {
		t.Error("not read back")
	}
	tt := ui.NewTester(b.View, 1280, 820)
	tt.Frame()
	if m := b.layoutNow(1280, 820); !m.leftHidden || m.hasLT || m.hasLB {
		t.Errorf("layout hidden %v, left %v/%v", m.leftHidden, m.hasLT, m.hasLB)
	}
	a.setLeftPanelHidden(false)
	if b := New(p); b.leftHidden {
		t.Error("shown not read back")
	}
}

// With the left column hidden and no session open, the row of tabs is not
// there: the start page's tab could be neither switched to nor closed
// (closing it puts a new one in its place).
func TestLeftPanelHiddenStartPage(t *testing.T) {
	a, p := testApp(t)
	a.NewTab()
	a.setLeftPanelHidden(true)
	tt := ui.NewTester(a.View, 1280, 820)
	p.tt = tt
	tt.Frame()
	if r, ok := tt.AccessByRole(ui.RoleTab, locales.NewTab()); ok {
		t.Errorf("a tab for the start page: %+v", r.Bounds)
	}
}

// Closing a tab from the row above the content closes it after the row
// is built: it used to close during the loop over the sessions, which
// left the rows after it to build with a session that was gone.
func TestLeftPanelHiddenClosesTab(t *testing.T) {
	a, _, tt, web, _ := panelApp(t)
	a.setLeftPanelHidden(true)
	tt.Frame()
	settleLeft(tt)
	if err := tt.Click(locales.CloseSession()); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	for _, s := range a.sessions {
		if s == web {
			t.Error("the tab did not close")
		}
	}
}

// The row of tabs above the content has the session row's menu, not only
// Close: reconnect, duplicate, move to a window, and rename, which the
// tab shows as a field.
func TestLeftPanelHiddenTabMenu(t *testing.T) {
	a, _, tt, web, _ := panelApp(t)
	a.setLeftPanelHidden(true)
	tt.Frame()
	settleLeft(tt)
	r, ok := tt.AccessByRole(ui.RoleTab, web.label())
	if !ok {
		t.Fatalf("no tab for %s; texts %q", web.label(), tt.Texts())
	}
	tt.RightClickAt(r.Bounds.X+r.Bounds.W/2, r.Bounds.Y+r.Bounds.H/2)
	menu := tt.Menu()
	for _, item := range []string{locales.Reconnect(), locales.DuplicateSession(), locales.Disconnect(), locales.Close()} {
		if !slices.Contains(menu, item) {
			t.Errorf("no %q in %q", item, menu)
		}
	}
	if err := tt.ChooseMenuItem(locales.Rename()); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.rename.s != web || !tt.Focused(locales.Rename()) {
		t.Fatalf("renaming %v, focused %v", a.rename.s, tt.Focused(locales.Rename()))
	}
	tt.Type("web-main")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if got := web.label(); got != "web-main" {
		t.Errorf("the tab reads %q", got)
	}
}

// Hiding and showing the column slides: it takes the 180 ms, not a frame.
func TestLeftPanelSlide(t *testing.T) {
	a, _, tt, _, _ := panelApp(t)
	termBg := pixel(tt, 700, 400, 1)
	a.setLeftPanelHidden(true)
	tt.Frame()
	tt.Advance(30 * time.Millisecond)
	tt.Frame()
	if !a.leftAnimating {
		t.Fatal("the column hid in one frame")
	}
	if got := pixel(tt, 60, 400, 1); got == termBg {
		t.Errorf("the terminal took the width at once: %v", got)
	}
	if a.tabsSlide <= 0 || a.tabsSlide >= sessionTabsHeight {
		t.Errorf("the tabs row %v DIPs in the middle of the slide", a.tabsSlide)
	}
	settleLeft(tt)
	if a.leftAnimating || !a.leftHidden {
		t.Fatalf("after the slide: animating %v, hidden %v", a.leftAnimating, a.leftHidden)
	}
	if got := pixel(tt, 60, 400, 1); got != termBg {
		t.Errorf("the terminal did not take the width: %v, want %v", got, termBg)
	}
	if a.tabsSlide < sessionTabsHeight-0.5 {
		t.Errorf("the tabs row %v DIPs, want %v", a.tabsSlide, sessionTabsHeight)
	}
	a.setLeftPanelHidden(false)
	tt.Frame()
	tt.Advance(60 * time.Millisecond)
	tt.Frame()
	if !a.leftAnimating {
		t.Fatal("the column showed in one frame")
	}
	settleLeft(tt)
	if a.leftAnimating || a.leftHidden {
		t.Fatalf("after the slide: animating %v, hidden %v", a.leftAnimating, a.leftHidden)
	}
}
