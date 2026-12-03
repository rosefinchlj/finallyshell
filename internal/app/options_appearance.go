package app

import (
	"fmt"
	"math"
	"runtime"

	"finallyshell/internal/config"
	"finallyshell/internal/widgets"
	"finallyshell/locales"

	"github.com/egoist/mygo/ui"
)

// appearanceRow is the Appearance row of the General page: light,
// dark, or the system's appearance.
func (a *App) appearanceRow(c *ui.Context) {
	ui.Column(c).Gap(8).Padding(8, 0, 0, 0).Children(func() {
		ui.Text(c, locales.OptionsAppearance()).Bold()
		chosen := a.settings.Appearance.Normal()
		ui.RadioGroup(c, func() {
			ui.Radio(c, &chosen, config.AppearanceSystem, locales.AppearanceSystem())
			ui.Radio(c, &chosen, config.AppearanceLight, locales.AppearanceLight())
			ui.Radio(c, &chosen, config.AppearanceDark, locales.AppearanceDark())
		}).Row().Gap(16).Label(locales.OptionsAppearance())
		widgets.Muted(c, locales.AppearanceNote()).FontSize(12)
		if chosen != a.settings.Appearance.Normal() {
			a.setAppearance(chosen)
		}
	})
}

// setAppearance makes every window light, dark, or follow the system,
// and saves the choice; the system's, the default, leaves the key out.
func (a *App) setAppearance(ap config.Appearance) {
	ap = ap.Normal()
	a.plat.SetAppearance(ap)
	a.changeSettings(func() {
		a.settings.Appearance = ap
		if ap == config.AppearanceSystem {
			a.settings.Appearance = ""
		}
	})
}

// windowMaterialRow is the Window material row of the General page, on
// Windows 11: Mica, Acrylic, or the window's own background.
func (a *App) windowMaterialRow(c *ui.Context) {
	if runtime.GOOS != "windows" {
		return
	}
	ui.Column(c).Gap(8).Padding(8, 0, 0, 0).Children(func() {
		ui.Text(c, locales.OptionsWindowMaterial()).Bold()
		chosen := a.settings.WindowMaterial.Normal()
		ui.RadioGroup(c, func() {
			ui.Radio(c, &chosen, config.WindowMaterialMica, locales.WindowMaterialMica())
			ui.Radio(c, &chosen, config.WindowMaterialAcrylic, locales.WindowMaterialAcrylic())
			ui.Radio(c, &chosen, config.WindowMaterialSolid, locales.WindowMaterialSolid())
		}).Row().Gap(16).Label(locales.OptionsWindowMaterial())
		ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
			pct := float64(a.windowTransparency())
			if ui.Slider(c, &pct, 10, 100).Width(220).Label(locales.WindowTransparency()).
				Disabled(chosen == config.WindowMaterialSolid).Changed() {
				v := int(math.Round(pct))
				a.changeSettings(func() { a.settings.WindowTransparency = v })
			}
			ui.Text(c, fmt.Sprintf("%d%%", a.windowTransparency())).Width(40)
		})
		widgets.Muted(c, locales.WindowMaterialNote()).FontSize(12)
		if chosen != a.settings.WindowMaterial.Normal() {
			a.setWindowMaterial(chosen)
		}
	})
}

// setWindowMaterial sets the material behind the main window, and saves
// the choice.
func (a *App) setWindowMaterial(m config.WindowMaterial) {
	m = m.Normal()
	a.plat.SetWindowMaterial(m)
	a.changeSettings(func() { a.settings.WindowMaterial = m })
}
