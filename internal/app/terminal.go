package app

import (
	"time"

	"finallyshell/locales"

	"github.com/egoist/mygo/ui"
)

// terminalCard is the terminal as a card, inset from what is around it
// and rounded, as Windows 11 apps show their content. The start page is
// not a terminal: it shows the window's own background, without the
// terminal's image.
func (a *App) terminalCard(c *ui.Context) {
	s := a.current()
	if s == nil || s.isNewTab() {
		a.startPage(c, s)
		return
	}
	ui.Column(c).Fill().Padding(4).Children(func() {
		ui.Column(c).Grow(1).MinHeight(0).Children(func() {
			card := a.terminalBackdrop(c, 10).Fill().ClipInset(0, 0, 0, 0, 10)
			a.cardBackdrop = true
			card.Children(func() { a.terminalArea(c) })
			a.cardBackdrop = false
			a.recordTerminalArea(card)
		})
		// The command bar is under the card, not in it, so that its
		// corners show the window's background.
		if a.commandBarOn() {
			a.commandBar(c, s)
		}
	})
}

// recordTerminalArea keeps the terminal area's height with the panel as
// it is, when the panel is not sliding: the slide keeps the terminal at
// the height it will have when the panel settles, so that its grid does
// not resize with each frame.
func (a *App) recordTerminalArea(card ui.Element) {
	if a.bottomAnimating || a.layout[blockPanel] != slotUnderTerminal || a.panelMaximized() || a.panelRowOf(a.current()) != nil {
		return
	}
	h := card.Bounds().H
	if h <= 0 {
		return
	}
	if a.bottomHidden {
		a.termAreaCollapsed = h
	} else {
		a.termAreaExpanded = h
	}
}

// terminalCardFixed is terminalCard while the bottom panel slides: the
// card keeps the height it is drawn at, but the terminal itself is as high
// as it will be when the panel settles (h), so its grid does not resize
// frame by frame with the slide.
func (a *App) terminalCardFixed(c *ui.Context, h float32) {
	s := a.current()
	if s == nil || s.isNewTab() || s.term() == nil {
		a.terminalCard(c)
		return
	}
	ui.Column(c).Fill().Padding(4).Children(func() {
		ui.Column(c).Grow(1).MinHeight(0).Children(func() {
			card := a.terminalBackdrop(c, 10).Fill().ClipInset(0, 0, 0, 0, 10)
			a.cardBackdrop = true
			card.Children(func() {
				ui.Column(c).Height(max(h, 0)).FillWidth().MinHeight(0).Children(func() { a.terminalArea(c) })
			})
			a.cardBackdrop = false
		})
		if a.commandBarOn() {
			a.commandBar(c, s)
		}
	})
}

// terminalArea shows the active session's terminal, its panes, or what
// keeps it from showing.
func (a *App) terminalArea(c *ui.Context) {
	s := a.current()
	if s == nil || s.isNewTab() {
		a.startPage(c, s)
		return
	}
	colors := a.termColors()
	termText := colors.Foreground
	bg := colors.Background
	if a.cardBackdrop {
		// The card behind draws the background, its image included.
		bg = ui.Transparent
	}
	area := ui.Column(c.Key(s.ID)).Fill().Background(bg)
	a.reconnectShortcut(area, s)
	area.Children(func() {
		if s.status != statusConnected {
			a.statusBanner(c, s)
		}
		if s.term() != nil {
			// The terminal comes in after the wait: down a little and
			// transparent, then up and opaque, as a page opening; another
			// session's fades in as the tab is chosen. A terminal built at
			// once, as a test sets it, shows as it is.
			comeIn := !s.termIn && s.termSeen
			switchIn := s.termIn && a.lastTermID != 0 && a.lastTermID != s.ID
			s.termIn = true
			a.lastTermID = s.ID
			pose := ui.Pose{}
			d := 160 * time.Millisecond
			switch {
			case comeIn:
				pose = ui.Pose{Y: 6, Fade: 1}
				c.Invalidate()
			case switchIn:
				pose = ui.Pose{Fade: 1}
				d = 100 * time.Millisecond
				c.Invalidate()
			}
			pane := ui.Box(c).Fill().Children(func() { a.paneArea(c, s) })
			pane.AnimatePose(pose, ui.Animation{Duration: d})
			if a.commandBarOn() && !a.cardBackdrop {
				a.commandBar(c, s)
			}
			return
		}
		s.termSeen, s.termIn = true, false
		connecting := s.status == statusConnecting
		msg := ui.Column(c.Key(connecting)).Grow(1).Center().Gap(12)
		if !connecting {
			// For the key that connects again.
			msg.Focusable().FocusRing(false).AutoFocus()
		}
		msg.Children(func() {
			if s.status == statusConnecting {
				ui.Spinner(c).TextColor(termText).FontSize(22)
				ui.Text(c, locales.ConnectingTo(s.target())).TextColor(termText)
			} else {
				ui.Text(c, s.statusText()).TextColor(termText).FontSize(15)
			}
		})
		if a.commandBarOn() && !a.cardBackdrop {
			a.commandBar(c, s) // disabled, until the shell is there
		}
	})
}

// statusBanner is the bar over the terminal of a session that is not
// connected, with what went wrong and a button to connect again.
func (a *App) statusBanner(c *ui.Context, s *Session) {
	if s.status == statusConnecting && s.term() == nil {
		return
	}
	bg := ui.Hex("#7f1d1d")
	if s.status == statusConnecting {
		bg = ui.Hex("#713f12")
	}
	ui.Row(c).Background(bg).Padding(6, 10).Gap(10).Children(func() {
		msg := s.statusText()
		if s.err != nil {
			msg = describeError(s.err)
		}
		ui.Text(c, msg).TextColor(ui.Hex("#fef2f2")).Grow(1).MinWidth(0)
		if s.status != statusConnecting && isAgentError(s.err) && ui.Button(c, locales.AgentSettings()).Clicked() {
			a.openAgentSettings()
		}
		if s.status != statusConnecting && ui.Button(c, locales.Reconnect()).Clicked() {
			a.reconnect(s)
		}
	})
}
