package app

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// TestCIDebugRows is a temporary diagnostic for the Linux gate: it logs
// the file table's row bounds and the choice after a Cmd-click.
func TestCIDebugRows(t *testing.T) {
	f := newMoveFixture(t)
	tt := f.tt
	dump := func(tag string) {
		for _, n := range []string{"a.out", "app.yaml", "big.log", "deploy.sh", "legacy.ini", "magpie", "rebel"} {
			if r, ok := tt.AccessByRole(ui.RoleRow, n); ok {
				t.Logf("%s %s: %+v", tag, n, r.Bounds)
			} else {
				t.Logf("%s %s: missing", tag, n)
			}
		}
		t.Logf("%s chosen=%q row=%d", tag, f.s.files.chosenNames(), f.s.files.row)
	}
	dump("start")
	tt.ClickAt(tableRowCenter(t, tt, "app.yaml"))
	dump("after-app")
	x, y := tableRowCenter(t, tt, "legacy.ini")
	t.Logf("cmd-click legacy at %v,%v", x, y)
	tt.ClickAtWith(ui.Cmd, x, y)
	dump("after-cmd")
}
