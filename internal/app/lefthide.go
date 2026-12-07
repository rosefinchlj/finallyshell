package app

// The column on the terminal's left, the server monitor and the session
// list or connections, can be hidden (leftHidden): the blocks keep their
// places in the arrangement, and the terminal takes the column's width.
// The button at the title bar's left, the shortcut, and the Layout page
// show it again; while it is hidden the sessions show as tabs above the
// content (sessiontabs.go).

// setLeftPanelHidden hides the left column, or shows it, and saves the
// choice. The column slides to its state, in mainWindow.
func (a *App) setLeftPanelHidden(hidden bool) {
	if a.leftHidden == hidden {
		return
	}
	a.leftHidden = hidden
	if !a.leftAnimating {
		// A toggle on the way keeps the slide going from where it is.
		a.leftAnimating, a.leftFirst = true, true
	}
	a.saveLayout()
	a.redraw()
}

// toggleLeftPanel is the shortcut's: hides the left column, or shows it.
func (a *App) toggleLeftPanel() { a.setLeftPanelHidden(!a.leftHidden) }
