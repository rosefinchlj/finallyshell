package app

import (
	"testing"

	"finallyshell/locales"

	"github.com/egoist/mygo/ui"
)

// The title bar the view draws takes the top of the window, with the
// window controls' room kept clear on the right, and the content starts
// under it.
func TestTitleBar(t *testing.T) {
	a, p := testApp(t)
	demoSession(a, "web-1", "45.56.78.90")
	a.active = 0
	a.EnableTitleBar()
	tt := ui.NewTester(a.View, 1280, 820)
	p.tt = tt
	tt.SetTitleBar(ui.TitleBar{Height: TitleBarHeight, Right: 138})
	tt.Frame()
	r, ok := tt.Find("web-1 — " + locales.AppTitle())
	if !ok {
		t.Fatalf("no title; texts %q", tt.Texts())
	}
	if r.Y < 0 || r.Y+r.H > TitleBarHeight {
		t.Errorf("the title at %+v, not in the title bar", r)
	}
	row, ok := tt.Find("web-1")
	if !ok {
		t.Fatalf("no session row; texts %q", tt.Texts())
	}
	if row.Y < TitleBarHeight {
		t.Errorf("the session row at %+v, over the title bar", row)
	}
	if want := float32(820 - TitleBarHeight); a.mainH != want {
		t.Errorf("the content %v DIPs high, want %v", a.mainH, want)
	}
	// The button at the title bar's left hides the left column, and shows
	// it again.
	if err := tt.Click(locales.HideLeftColumn()); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !a.leftHidden {
		t.Fatal("the title bar's button did not hide the left column")
	}
	if err := tt.Click(locales.ShowLeftPanel()); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.leftHidden {
		t.Error("the title bar's button did not show the left column")
	}
	saveShot(t, tt, "titlebar-en.png")
	// Its labels are the panel's, in the language of the app.
	p.SetLocale("zh-Hans")
	tt.Frame()
	if err := tt.Click("隐藏左侧栏"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !a.leftHidden {
		t.Error("隐藏左侧栏 did not hide the left column")
	}
	if err := tt.Click("显示左侧栏"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.leftHidden {
		t.Error("显示左侧栏 did not show the left column")
	}
}
