package main

import (
	"runtime"
	"slices"
	"testing"

	"finallyshell/internal/app"
	"finallyshell/internal/config"

	"github.com/egoist/mygo"
)

func TestMainWindowOptionsFitsWorkArea(t *testing.T) {
	for _, tt := range []struct {
		name          string
		workArea      mygo.Rectangle
		size, minSize mygo.Size
	}{
		{"1080p at 100%", mygo.Rectangle{Width: 1920, Height: 1032}, mygo.Size{Width: 1280, Height: 820}, mygo.Size{Width: 900, Height: 560}},
		{"1080p at 150%", mygo.Rectangle{Width: 1280, Height: 672}, mygo.Size{Width: 1279, Height: 671}, mygo.Size{Width: 900, Height: 560}},
		{"smaller than minimum", mygo.Rectangle{Width: 800, Height: 500}, mygo.Size{Width: 799, Height: 499}, mygo.Size{Width: 799, Height: 499}},
		{"no work area", mygo.Rectangle{}, mygo.Size{Width: 1280, Height: 820}, mygo.Size{Width: 900, Height: 560}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			opts := mainWindowOptions(tt.workArea, config.WindowMaterialMica)
			size := mygo.Size{Width: opts.Width, Height: opts.Height}
			minSize := mygo.Size{Width: opts.MinWidth, Height: opts.MinHeight}
			if size != tt.size || minSize != tt.minSize {
				t.Errorf("size = %v, minimum = %v, want %v and %v", size, minSize, tt.size, tt.minSize)
			}
		})
	}
}

// On Windows the main window hides its native title bar for the view's
// own, and asks for Mica behind what the view leaves unpainted.
func TestMainWindowOptionsChrome(t *testing.T) {
	opts := mainWindowOptions(mygo.Rectangle{}, config.WindowMaterialMica)
	if runtime.GOOS != "windows" {
		if opts.TitleBarStyle != "" || opts.Vibrancy != "" {
			t.Errorf("chrome on %s: %+v", runtime.GOOS, opts)
		}
		return
	}
	if opts.TitleBarStyle != mygo.TitleBarHidden || opts.TitleBarHeight != app.TitleBarHeight ||
		opts.Vibrancy != mygo.VibrancyMica {
		t.Errorf("chrome %+v", opts)
	}
}

// A dialog is owned by its parent and cannot be minimized; a top-level
// window, as the file editor's, has no owner, is not modal and can be
// minimized. Both open centered over the parent.
func TestSecondaryWindowOptions(t *testing.T) {
	parent := new(mygo.Window)
	bounds := mygo.Rectangle{X: 100, Y: 200, Width: 1280, Height: 820}
	spec := app.WindowSpec{Title: func() string { return "Editor" }, Width: 1000, Height: 700}
	owned := secondaryWindowOptions(spec, parent, bounds)
	if owned.Parent != parent || !owned.DisableMinimize || owned.Modal || owned.AlwaysOnTop {
		t.Fatalf("owned window options %+v", owned)
	}
	spec.TopLevel = true
	top := secondaryWindowOptions(spec, parent, bounds)
	if top.Parent != nil || top.DisableMinimize || top.Modal || top.AlwaysOnTop || top.Panel {
		t.Fatalf("top-level window options %+v", top)
	}
	if top.X != 240 || top.Y != 260 || top.X != owned.X || top.Y != owned.Y {
		t.Errorf("owned position (%d, %d), top-level position (%d, %d)", owned.X, owned.Y, top.X, top.Y)
	}
	if top.Title != "Editor" || top.Width != 1000 || top.Height != 700 || !top.UseContentSize {
		t.Errorf("top-level window options %+v", top)
	}
	spec.TopLevel, spec.Modal = false, true
	modal := secondaryWindowOptions(spec, parent, bounds)
	if modal.Parent != parent || !modal.Modal || !modal.DisableMinimize {
		t.Errorf("modal dialog options %+v", modal)
	}
}

// fakeFront records what bringToFront does to a window.
type fakeFront struct {
	minimized bool
	calls     []string
}

func (w *fakeFront) IsMinimized() bool { return w.minimized }
func (w *fakeFront) Restore()          { w.minimized = false; w.calls = append(w.calls, "restore") }
func (w *fakeFront) Focus()            { w.calls = append(w.calls, "focus") }

// Opening a file again focuses the editor's window, which is restored
// first when it is minimized.
func TestBringToFront(t *testing.T) {
	w := &fakeFront{minimized: true}
	bringToFront(w)
	if w.minimized || !slices.Equal(w.calls, []string{"restore", "focus"}) {
		t.Errorf("minimized: %v, still minimized %v", w.calls, w.minimized)
	}
	w = &fakeFront{}
	bringToFront(w)
	if !slices.Equal(w.calls, []string{"focus"}) {
		t.Errorf("shown: %v", w.calls)
	}
}

// The window asks for the material the settings choose.
func TestMainWindowOptionsMaterial(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("Windows 11's materials")
	}
	for _, tc := range []struct {
		m    config.WindowMaterial
		want mygo.Vibrancy
	}{
		{config.WindowMaterialMica, mygo.VibrancyMica},
		{config.WindowMaterialAcrylic, mygo.VibrancyAcrylic},
		{config.WindowMaterialSolid, ""},
	} {
		if got := mainWindowOptions(mygo.Rectangle{}, tc.m).Vibrancy; got != tc.want {
			t.Errorf("%q asks for %q, want %q", tc.m, got, tc.want)
		}
	}
}
