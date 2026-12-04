package app

import (
	"finallyshell/internal/icons"
	"finallyshell/internal/widgets"
	"finallyshell/locales"

	"github.com/egoist/mygo/ui"
)

// TitleBarHeight is the height of the title bar the main window's view
// draws on Windows, as Windows 11's own title bars are.
const TitleBarHeight = 32

// EnableTitleBar has the main window's view draw its title bar under the
// window controls: main() calls it on Windows, where the window hides its
// native title bar (TitleBarHidden). The controls are MyGo's, drawn as
// Windows 11 draws its own.
func (a *App) EnableTitleBar() { a.titleBarOn = true }

// titleBarHeight is the room the title bar takes in the frame c builds,
// none without one (macOS, Linux, tests).
func (a *App) titleBarHeight(c *ui.Context) float32 {
	if !a.titleBarOn {
		return 0
	}
	return max(c.TitleBar().Height, TitleBarHeight)
}

// micaOn tells whether the window's material shows behind what the view
// leaves unpainted: a window created with it on Windows 11 22H2 and
// later, with the system's transparency effects on, and not in high
// contrast. Windows draws a window that is not active solid, so what the
// view leaves unpainted shows the window's background there instead; the
// view keeps its transparency, as the user asked.
func micaOn(c *ui.Context) bool {
	p := c.Preferences()
	return c.Vibrancy() && !p.ReduceTransparency && !p.HighContrast
}

// windowTransparency is how much of the material shows through the
// window's background, in percent: 0, the default, reads as 100.
func (a *App) windowTransparency() int {
	n := a.settings.WindowTransparency
	if n <= 0 {
		return 100
	}
	return min(max(n, 10), 100)
}

// titleBar draws the title bar under the window controls: the app's icon
// and title at the left, with the room the controls take kept clear on the
// right, on the window's own surface so that it is one with what is under
// it. Dragging it moves the window, and a double click maximizes it, as a
// title bar does. Over Mica it leaves its background unpainted.
func (a *App) titleBar(c *ui.Context) {
	bar := c.TitleBar()
	bg := theme.Background
	if micaOn(c) {
		bg = ui.Transparent
	}
	ui.Row(c).Height(a.titleBarHeight(c)).Shrink(0).AlignItems(ui.Center).
		Padding(0, bar.Right, 0, bar.Left).
		Background(bg).DragWindow().Children(func() {
		ui.Row(c).PaddingX(12).Gap(8).AlignItems(ui.Center).Children(func() {
			icon, label := "chevron-left", locales.HideLeftColumn()
			if a.leftHidden {
				icon, label = "chevron-right", locales.ShowLeftPanel()
			}
			if widgets.IconButton(c, icon, label).Clicked() {
				a.toggleLeftPanel()
			}
			ui.Icon(c, icons.Get("square-terminal")).FontSize(14).TextColor(theme.Accent)
			title := locales.AppTitle()
			if s := a.current(); s != nil && !s.isNewTab() {
				title = s.label() + " — " + title
			}
			ui.Text(c, title).FontSize(12).Bold().TextColor(theme.Text).SingleLine()
		})
	})
}
