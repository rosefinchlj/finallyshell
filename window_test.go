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
			opts := mainWindowOptions(tt.workArea)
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
	opts := mainWindowOptions(mygo.Rectangle{})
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
	// A main window after the first draws its own title bar as the first
	// does, on Windows: its view's height grows by the bar it draws.
	mainSpec := app.WindowSpec{Title: func() string { return "Main" }, Width: 1000, Height: 700, MinHeight: 500, Main: true}
	main := secondaryWindowOptions(mainSpec, parent, bounds)
	if runtime.GOOS == "windows" {
		if main.TitleBarStyle != mygo.TitleBarHidden || main.TitleBarHeight != app.TitleBarHeight ||
			main.Vibrancy != mygo.VibrancyMica || main.Height != 700+app.TitleBarHeight ||
			main.MinHeight != 500+app.TitleBarHeight {
			t.Errorf("main window options %+v", main)
		}
	} else if main.TitleBarStyle != "" || main.Vibrancy != "" || main.Height != 700 || main.MinHeight != 500 {
		t.Errorf("main window chrome on %s: %+v", runtime.GOOS, main)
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

// A window opened at a point has its content's corner there, below a
// title bar as thick as its parent's, and stays on the work area; one
// that would open at (0, 0), which MyGo centers, opens a DIP lower.
func TestPlaceAt(t *testing.T) {
	parent := mygo.Rectangle{X: 100, Y: 100, Width: 1282, Height: 851}
	content := mygo.Rectangle{X: 101, Y: 130, Width: 1280, Height: 820}
	work := mygo.Rectangle{X: 0, Y: 25, Width: 1920, Height: 1055}
	size := mygo.Size{Width: 1280, Height: 820}
	for _, tt := range []struct {
		name string
		at   mygo.Point
		x, y int
	}{
		{"inside", mygo.Point{X: 300, Y: 200}, 299, 170},
		{"past the right and bottom", mygo.Point{X: 1900, Y: 1000}, 1920 - 1282, 1080 - 851},
		{"past the left and top", mygo.Point{X: -50, Y: 10}, 0, 25},
	} {
		x, y := placeAt(tt.at, size, parent, content, work)
		if x != tt.x || y != tt.y {
			t.Errorf("%s: (%d, %d), want (%d, %d)", tt.name, x, y, tt.x, tt.y)
		}
	}
	corner := mygo.Rectangle{Width: 1920, Height: 1040}
	if x, y := placeAt(mygo.Point{X: -50, Y: -50}, size, parent, content, corner); x != 0 || y != 1 {
		t.Errorf("at the corner: (%d, %d)", x, y)
	}
	if x, y := placeAt(mygo.Point{X: 5000, Y: 300}, size, parent, content, mygo.Rectangle{}); x != 4999 || y != 270 {
		t.Errorf("no work area: (%d, %d)", x, y)
	}
}

// The settings' material names the material MyGo asks the window for.
func TestWindowVibrancy(t *testing.T) {
	for _, tc := range []struct {
		m    config.WindowMaterial
		want mygo.Vibrancy
	}{
		{config.WindowMaterialMica, mygo.VibrancyMica},
		{config.WindowMaterialAcrylic, mygo.VibrancyAcrylic},
		{config.WindowMaterialSolid, ""},
	} {
		want := tc.want
		if runtime.GOOS != "windows" {
			// The materials are Windows 11's.
			want = ""
		}
		if got := windowVibrancy(tc.m); got != want {
			t.Errorf("%q asks for %q, want %q", tc.m, got, want)
		}
	}
}
