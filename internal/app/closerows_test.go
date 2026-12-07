package app

import (
	"slices"
	"testing"

	"finallyshell/locales"

	"github.com/egoist/mygo/ui"
)

// The session's menu closes the rows around it: the others, those above
// it and those below it in the list, or to the left and the right among
// the tabs.
func TestSessionCloseAround(t *testing.T) {
	a, _, tt, _, db := panelApp(t)
	coloredSession(t, a, "app-1", 2)
	tt.Frame()
	if got, want := rowNames(a), []string{"web-1", "db-1", "app-1"}; !slices.Equal(got, want) {
		t.Fatalf("rows %q, want %q", got, want)
	}
	openMenu := func(name string) {
		t.Helper()
		x, y := rowCenter(t, tt, name)
		tt.RightClickAt(x, y)
	}
	openMenu("db-1")
	if m := tt.Menu(); !slices.Contains(m, locales.CloseOthers()) ||
		!slices.Contains(m, locales.CloseAllAbove()) || !slices.Contains(m, locales.CloseAllBelow()) {
		t.Fatalf("menu %q", m)
	}
	if err := tt.ChooseMenuItem(locales.CloseAllAbove()); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if got, want := rowNames(a), []string{"db-1", "app-1"}; !slices.Equal(got, want) {
		t.Fatalf("after Close all above: rows %q, want %q", got, want)
	}

	// Below the first row: the ones after it.
	openMenu("db-1")
	if err := tt.ChooseMenuItem(locales.CloseAllBelow()); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if len(a.sessions) != 1 || a.sessions[0] != db {
		t.Fatalf("after Close all below: rows %q", rowNames(a))
	}

	// The others, with more than one around it.
	coloredSession(t, a, "app-2", 3)
	coloredSession(t, a, "app-3", 4)
	tt.Frame()
	openMenu("db-1")
	if err := tt.ChooseMenuItem(locales.CloseOthers()); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if got := rowNames(a); !slices.Equal(got, []string{"db-1"}) {
		t.Fatalf("after Close others: rows %q", got)
	}
}

// The tabs' menu has the same, as the left and the right of the row: the
// tab row takes the list's place while the left column hides.
func TestSessionTabsCloseLeftRight(t *testing.T) {
	a, _, tt, _, _ := panelApp(t)
	coloredSession(t, a, "app-1", 2)
	a.setLeftPanelHidden(true)
	tt.Frame()
	settleLeft(tt)
	if err := tt.RightClick("db-1"); err != nil {
		t.Fatal(err)
	}
	m := tt.Menu()
	if !slices.Contains(m, locales.CloseAllLeft()) || !slices.Contains(m, locales.CloseAllRight()) ||
		slices.Contains(m, locales.CloseAllAbove()) || slices.Contains(m, locales.CloseAllBelow()) {
		t.Fatalf("tabs' menu %q", m)
	}
	if err := tt.ChooseMenuItem(locales.CloseAllRight()); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if got, want := rowNames(a), []string{"web-1", "db-1"}; !slices.Equal(got, want) {
		t.Fatalf("after Close all to the right: rows %q, want %q", got, want)
	}
}

// With "Confirm before closing SSH sessions" on, closing the rows around
// one asks once about them all, as Close all does.
func TestSessionCloseAroundAsksOnce(t *testing.T) {
	a, p := testApp(t)
	for i, name := range []string{"web-1", "db-1", "app-1"} {
		coloredSession(t, a, name, i)
	}
	a.active = 0
	tt := ui.NewTester(a.View, 1280, 820)
	p.tt = tt
	tt.Frame()
	a.settings.ConfirmCloseSession = true
	closeOthers := func() {
		t.Helper()
		x, y := rowCenter(t, tt, "db-1")
		tt.RightClickAt(x, y)
		if err := tt.ChooseMenuItem(locales.CloseOthers()); err != nil {
			t.Fatal(err)
		}
	}

	p.answer = false
	closeOthers()
	p.until(t, "the canceled Close others", func() bool { return !a.askingCloseSession })
	q := p.questions()
	if len(q) != 1 || q[0].Message != locales.ConfirmCloseSessionsTitle(2) ||
		q[0].Detail != locales.ConfirmCloseSessionsNote() || q[0].OK != locales.Close() || q[0].Cancel != locales.Cancel() {
		t.Fatalf("questions %+v", q)
	}
	if len(a.sessions) != 3 {
		t.Fatalf("Cancel closed rows: %q", rowNames(a))
	}

	p.answer = true
	closeOthers()
	p.until(t, "the confirmed Close others", func() bool { return !a.askingCloseSession })
	if got := rowNames(a); !slices.Equal(got, []string{"db-1"}) || len(p.questions()) != 2 {
		t.Fatalf("rows %q, questions %d", got, len(p.questions()))
	}
}
