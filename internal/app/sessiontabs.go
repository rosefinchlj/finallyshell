package app

import (
	"finallyshell/internal/widgets"
	"finallyshell/locales"

	"github.com/egoist/mygo/ui"
)

// sessionTabsHeight is the height of the row of the sessions' tabs.
const sessionTabsHeight = 34

// sessionTabsShown tells whether the row of the sessions' tabs shows: the
// left column hides, or hides on the way, and a session is open.
func (a *App) sessionTabsShown() bool {
	if !a.leftHidden || !a.layout.inColumn(-1) {
		return false
	}
	for _, s := range a.sessions {
		if !s.isPanelTab() && !s.isNewTab() {
			return true
		}
	}
	return false
}

// sessionTabs is the row of the sessions' tabs above the content while the
// left column is hidden: a click chooses a session, its x closes it, and
// the plus opens a new tab.
func (a *App) sessionTabs(c *ui.Context) {
	// The start page is the content when no session is open, not a tab:
	// it could be neither switched to nor closed (closing it puts a new
	// one in its place). Show the row once a session is open.
	real := 0
	for _, s := range a.sessions {
		if !s.isPanelTab() && !s.isNewTab() {
			real++
		}
	}
	if real == 0 {
		return
	}
	bg := theme.Background
	if micaOn(c) {
		bg = ui.Transparent
	}
	var closing *Session
	ui.Row(c).Height(sessionTabsHeight).Shrink(0).AlignItems(ui.Center).Padding(4, 6).Gap(4).Background(bg).Children(func() {
		ui.ScrollHorizontal(c).Grow(1).MinWidth(0).Gap(4).Children(func() {
			for i, s := range a.sessions {
				if s.isPanelTab() {
					continue
				}
				if a.sessionTab(c, s, i == a.active, i) {
					closing = s
				}
			}
		})
		if widgets.IconButton(c, "plus", locales.NewTab()).Clicked() {
			a.NewTab()
		}
	})
	// Closing a tab here would take it out of a.sessions while the rows
	// after it are still to be built, as it would in the session list
	// (sidebar.go): close it once the row is built, and run what its menu
	// asked for, as the rows around it.
	if closing != nil {
		a.requestCloseSession(closing)
	}
	if later := a.afterList; later != nil {
		a.afterList = nil
		later()
	}
}

// sessionTab is the tab of s, of the sessions' row, chosen when active;
// it reports whether the user asked to close it.
func (a *App) sessionTab(c *ui.Context, s *Session, active bool, i int) (closed bool) {
	row := ui.Row(c).Gap(6).Padding(4, 6).Radius(6).AlignItems(ui.Center).Shrink(0).
		Role(ui.RoleTab).Label(listLabel(s)).AccessSelected(active)
	if active {
		row.Background(chosenRow()).TextColor(theme.Text)
	} else if row.Hovered() {
		row.Background(theme.SurfaceHover)
	}
	if row.Clicked() {
		a.active = i
	}
	row.ContextMenu(func(m *ui.Menu) {
		closed = a.sessionMenu(m, s, false) || closed
	})
	row.Children(func() {
		sessionMark(c, s)
		if a.renaming(s) {
			ui.Box(c).Width(160).Children(func() { a.renameField(c, active) })
		} else {
			ui.Text(c, listLabel(s)).FontSize(12).SingleLine().Ellipsis("…").MaxWidth(180)
		}
		if active || row.Hovered() {
			if widgets.IconButton(c, "x", locales.CloseSession()).Size(16, 16).Clicked() {
				closed = true
			}
		}
	})
	return closed
}
