package gui

import (
	"image/png"
	"os"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ICON_OUT=resources/icon.png go test -run TestIcon ./internal/gui
func TestIcon(t *testing.T) {
	out := os.Getenv("ICON_OUT")
	if out == "" {
		t.Skip("ICON_OUT not set")
	}
	view := func() {
		c := ui.Current()
		t := *c.Theme()
		t.Background = s.Transparent
		c.SetTheme(&t)
		// macOS icon grid: an 824-point rounded square in a 1024 canvas.
		ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			logo(412, 92, 250)
		})
	}
	tt := ui.NewTester(view, 512, 512)
	tt.SetScale(2)
	tt.Frame()
	f, err := os.Create(out)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, tt.Image()); err != nil {
		t.Fatal(err)
	}
}
