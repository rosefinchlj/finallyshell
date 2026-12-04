package app

import (
	"testing"

	"finallyshell/locales"

	"github.com/egoist/mygo/ui"
)

// The Connections page deletes the hosts chosen together, asking once.
func TestDeleteSelectedHosts(t *testing.T) {
	a, _, tt := connPageApp(t, "en")
	x, y := connRow(t, tt, "web-1")
	tt.ClickAt(x, y)
	tt.Frame()
	if err := tt.ClickWith(ui.Ctrl, "web-2"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if got := a.connTree.selectedItems(); len(got) != 2 {
		t.Fatalf("selected %v", got)
	}
	connMenu(t, tt, "web-2", locales.DeleteSelected())
	if !tt.HasText(locales.DeleteSelectedTitle(2)) || !tt.HasText(locales.DeleteSelectedBody()) {
		t.Fatalf("no question; texts %q", tt.Texts())
	}
	if err := tt.Click(locales.Delete()); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !a.hosts.Host("web-1").Deleted() || !a.hosts.Host("web-2").Deleted() {
		t.Errorf("web-1 %v, web-2 %v", a.hosts.Host("web-1").Deleted(), a.hosts.Host("web-2").Deleted())
	}
	if got := a.connTree.selectedItems(); len(got) != 0 {
		t.Errorf("still selected %v", got)
	}
}
