package app

import (
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

// The app has a light and a dark look, and shows the one of the system's
// appearance, or the one the user chose in Options › General, which
// forces the app's appearance (options_appearance.go). Each window picks
// its look at the start of each frame (useTheme), from the appearance
// MyGo gives the frame.

// newTheme is MyGo's theme t with the metrics and fonts of Windows 11's
// Fluent design: 4 DIP corners, a compact spacing that keeps the app's
// dense layout, Segoe UI Variable for Latin text and a font that covers
// Chinese where it lacks it.
func newTheme(t *ui.Theme) *ui.Theme {
	t.Spacing = 3
	t.Radius = 4
	t.FontSize = 13
	t.FocusRingWidth = 2
	t.FocusRingOffset = 0
	t.Font = "Segoe UI Variable Text, Segoe UI, Microsoft YaHei UI, PingFang SC, Noto Sans CJK SC, WenQuanYi Zen Hei, system-ui"
	return t
}

// fluentTheme is t with Windows 11's Fluent colors: the fills and
// strokes of its controls, its text, accent and semantic colors.
func fluentTheme(t *ui.Theme) *ui.Theme {
	if t.Dark {
		t.Background = ui.Hex("#202020")
		t.Surface = ui.RGBA(255, 255, 255, 0.06)
		t.SurfaceHover = ui.RGBA(255, 255, 255, 0.10)
		t.SurfacePressed = ui.RGBA(255, 255, 255, 0.03)
		t.Border = ui.RGBA(255, 255, 255, 0.07)
		t.Text = ui.Hex("#ffffff")
		t.TextMuted = ui.RGBA(255, 255, 255, 0.77)
		t.Accent = ui.Hex("#60cdff")
		t.AccentHover = ui.Hex("#79d6ff")
		t.AccentPressed = ui.Hex("#4dbfe8")
		t.AccentText = ui.Hex("#000000")
		t.Selection = ui.RGBA(96, 205, 255, 0.35)
		t.Focus = ui.RGBA(96, 205, 255, 0.60)
		t.Danger = ui.Hex("#ff99a4")
		t.Warning = ui.Hex("#fce100")
		t.Success = ui.Hex("#6ccb5f")
		t.Inverse = ui.Hex("#2b2b2b")
		t.InverseText = ui.Hex("#ffffff")
		t.Scrollbar = ui.RGBA(255, 255, 255, 0.35)
		t.ScrollbarWidth = 4
		return t
	}
	t.Background = ui.Hex("#f3f3f3")
	t.Surface = ui.RGBA(255, 255, 255, 0.70)
	t.SurfaceHover = ui.RGBA(249, 249, 249, 0.50)
	t.SurfacePressed = ui.RGBA(249, 249, 249, 0.30)
	t.Border = ui.RGBA(0, 0, 0, 0.06)
	t.Text = ui.Hex("#1a1a1a")
	t.TextMuted = ui.Hex("#5d5d5d")
	t.Accent = ui.Hex("#005fb8")
	t.AccentHover = ui.Hex("#1a6fc4")
	t.AccentPressed = ui.Hex("#004a91")
	t.AccentText = ui.Hex("#ffffff")
	t.Selection = ui.RGBA(0, 95, 184, 0.25)
	t.Focus = ui.RGBA(0, 95, 184, 0.55)
	t.Danger = ui.Hex("#c42b1c")
	t.Warning = ui.Hex("#9d5d00")
	t.Success = ui.Hex("#0f7b0f")
	t.Inverse = ui.Hex("#f9f9f9")
	t.InverseText = ui.Hex("#1a1a1a")
	t.Scrollbar = ui.RGBA(0, 0, 0, 0.30)
	t.ScrollbarWidth = 4
	return t
}

// The app's two themes, made once: the light one and the dark one.
var (
	lightTheme = fluentTheme(newTheme(ui.LightTheme()))
	darkTheme  = fluentTheme(newTheme(ui.DarkTheme()))
)

// theme and colors are the theme and the palette of the window being
// built. useTheme sets them at the start of each window's frame; every
// window builds on the UI thread, one at a time, and all show the same
// appearance.
var (
	theme  = lightTheme
	colors = &lightColors
)

// look is the theme and palette of an appearance, made when the desktop's
// preferences change: the system's accent, contrast and text size.
type look struct {
	dark   bool
	mica   bool
	prefs  ui.Preferences
	theme  *ui.Theme
	colors *palette
	code   *editor.Theme
}

var currentLook look

// valid reports whether a look was made.
func (l look) valid() bool { return l.theme != nil }

// chosenRow is the background of a chosen row of a list: the accent faint
// over the side panel's color, as Windows 11's lists show a choice,
// rather than the solid accent the widgets draw.
func chosenRow() ui.Color { return theme.Accent.Mix(colors.sidebar, 0.86) }

// useTheme gives the frame c builds the app's theme for its appearance,
// and makes it, with its palette, theme and colors. The theme follows the
// desktop's accent color, high contrast and text size, as the default
// theme does.
func useTheme(c *ui.Context) {
	dark := c.Theme().Dark
	mica := micaOn(c)
	prefs := c.Preferences()
	if !currentLook.valid() || currentLook.dark != dark || currentLook.mica != mica || currentLook.prefs != prefs {
		base, pal, code := lightTheme, &lightColors, codeThemes[0]
		if dark {
			base, pal, code = darkTheme, &darkColors, codeThemes[1]
		}
		// A theme without the desktop's settings is the app's own, kept
		// as it is; one with them is its copy, which follows them.
		th := base
		if prefs.Accent.A > 0 || prefs.HighContrast || prefs.TextScale > 0 && prefs.TextScale != 1 {
			th = base.WithPreferences(prefs)
			code = newCodeTheme(th, pal)
		}
		if mica {
			// The material's tint shows through the app's layers, as
			// Windows 11's layer fills let it: in the light theme the
			// cards at half white, and the bands and tables translucent,
			// so that the page takes the window's color.
			u := *th
			th = &u
			p := *pal
			pal = &p
			if !dark {
				th.Surface = th.Surface.Alpha(0.5)
				p.tableHead = p.tableHead.Alpha(0.5)
				p.procHead = p.procHead.Alpha(0.5)
				p.procTable = p.procTable.Alpha(0.55)
				p.diskTable = p.diskTable.Alpha(0.55)
				p.note = p.note.Alpha(0.5)
			}
			code = newCodeTheme(th, pal)
		}
		currentLook = look{dark: dark, mica: mica, prefs: prefs, theme: th, colors: pal, code: code}
	}
	theme, colors = currentLook.theme, currentLook.colors
	c.SetTheme(theme)
}

// palette is the app's colors besides its theme's, for one appearance.
type palette struct {
	// sidebar is the gray of the side panel, as FinalShell's, and of the
	// bars around the file editor's text.
	sidebar ui.Color
	// line divides parts of a window: under tab strips and toolbars,
	// between toolbar groups, around the file editor's text.
	line ui.Color
	// rowLine is the fainter line between the rows of a list.
	rowLine ui.Color
	// frame outlines the side panel's tables and divides its halves.
	frame ui.Color
	// procTable and diskTable fill the side panel's tables; procHead
	// and procHeadText are the process table's header.
	procTable, diskTable   ui.Color
	procHead, procHeadText ui.Color
	// cpu, mem and swap fill the side panel's usage bars, with the
	// theme's text over them.
	cpu, mem, swap ui.Color
	// tx and rx are the upload and download speeds.
	tx, rx ui.Color
	// tableHead is the header row of the start page's table; note is the
	// box of details in a dialog.
	tableHead, note ui.Color
	// dangerBanner and warningBanner fill the file editor's notes above
	// the text.
	dangerBanner, warningBanner ui.Color
	// problemText and warningText are the shortcuts page's notes on a
	// key: one that cannot be used, and a conflict.
	problemText, warningText ui.Color
	// activeLine is the line with the caret in the file editor, and
	// lineNumber its line numbers.
	activeLine, lineNumber ui.Color
}

var lightColors = palette{
	sidebar:       ui.Hex("#f3f3f3"),
	line:          ui.Hex("#e5e5e5"),
	rowLine:       ui.Hex("#f0f0f0"),
	frame:         ui.Hex("#e5e5e5"),
	procTable:     ui.Hex("#ffffff"),
	diskTable:     ui.Hex("#ffffff"),
	procHead:      ui.Hex("#f3f3f3"),
	procHeadText:  ui.Hex("#5d5d5d"),
	cpu:           ui.Hex("#6ccb5f"),
	mem:           ui.Hex("#f0a35e"),
	swap:          ui.Hex("#7ab8e8"),
	tx:            ui.Hex("#c0501f"),
	rx:            ui.Hex("#0f7b0f"),
	tableHead:     ui.Hex("#f9f9f9"),
	note:          ui.Hex("#f5f5f5"),
	dangerBanner:  ui.Hex("#fde7e9"),
	warningBanner: ui.Hex("#fff4ce"),
	problemText:   ui.Hex("#c42b1c"),
	warningText:   ui.Hex("#9d5d00"),
	activeLine:    ui.Hex("#f5f5f5"),
	lineNumber:    ui.Hex("#8a8a8a"),
}

// darkColors are lightColors for the dark theme's background (#202020):
// the panels a little lighter than it, the tables in them darker, and
// the fills under text deep enough for the theme's light text.
var darkColors = palette{
	sidebar:       ui.Hex("#202020"),
	line:          ui.Hex("#3a3a3a"),
	rowLine:       ui.Hex("#2c2c2c"),
	frame:         ui.Hex("#3f3f3f"),
	procTable:     ui.Hex("#272727"),
	diskTable:     ui.Hex("#202020"),
	procHead:      ui.Hex("#2d2d2d"),
	procHeadText:  ui.Hex("#c5c5c5"),
	cpu:           ui.Hex("#4a7a4a"),
	mem:           ui.Hex("#8a5a2b"),
	swap:          ui.Hex("#3a5a7a"),
	tx:            ui.Hex("#f0a35e"),
	rx:            ui.Hex("#6ccb5f"),
	tableHead:     ui.Hex("#2b2b2b"),
	note:          ui.Hex("#2b2b2b"),
	dangerBanner:  ui.Hex("#442726"),
	warningBanner: ui.Hex("#433519"),
	problemText:   ui.Hex("#ff99a4"),
	warningText:   ui.Hex("#fce100"),
	activeLine:    ui.RGBA(255, 255, 255, 0.045),
	lineNumber:    ui.Hex("#8a8a8a"),
}

// Colors that read on both backgrounds.
var (
	// folderColor is the app's own folder icon.
	folderColor = ui.Hex("#eab308")
	// The side panel's charts: upload and download, and latency.
	txChart, rxChart, latencyChart = ui.Hex("#f0a35e"), ui.Hex("#6ccb5f"), ui.Hex("#60cdff")
)

// codeThemes are the file editor's colors on each theme: the editor's
// own, with the app's accent, and the line with the caret faint.
var codeThemes = [2]*editor.Theme{newCodeTheme(lightTheme, &lightColors), newCodeTheme(darkTheme, &darkColors)}

func newCodeTheme(t *ui.Theme, p *palette) *editor.Theme {
	th := editor.DefaultTheme(t)
	th.ActiveLine = p.activeLine
	th.LineNumber = p.lineNumber
	sel := float32(0.18)
	if t.Dark {
		sel = 0.35
	}
	th.Selection = t.Accent.Alpha(sel)
	th.InactiveSelection = t.Accent.Alpha(sel * 0.55)
	return th
}

// codeTheme is the file editor's colors in the window being built.
func codeTheme() *editor.Theme {
	if currentLook.valid() {
		return currentLook.code
	}
	if theme.Dark {
		return codeThemes[1]
	}
	return codeThemes[0]
}
