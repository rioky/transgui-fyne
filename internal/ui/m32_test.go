package ui

import (
	"image"
	"image/color"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"transgui-fyne/internal/model"
)

func capturePixel(t *testing.T, w fyne.Window, x, y int) color.RGBA {
	t.Helper()
	capt, ok := w.Canvas().(interface{ Capture() image.Image })
	if !ok {
		t.Fatalf("canvas %T has no Capture", w.Canvas())
	}
	img := capt.Capture()
	if x >= img.Bounds().Dx() || y >= img.Bounds().Dy() {
		t.Fatalf("pixel (%d,%d) outside %v", x, y, img.Bounds())
	}
	r, g, b, a := img.At(x, y).RGBA()
	return color.RGBA{uint8(r >> 8), uint8(g >> 8), uint8(b >> 8), uint8(a >> 8)}
}

// A dialog shown via showDialog must already be laid out (dim layer
// over the main content) on the first painted frame, not flash the
// undimmed main window first.
func TestM32DialogFirstPaintDimmed(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()

	// Main content: solid red, so an undimmed first frame is obvious.
	red := canvas.NewRectangle(color.NRGBA{255, 0, 0, 255})
	w := test.NewWindow(red)
	defer w.Close()
	w.Resize(fyne.NewSize(800, 600))
	red.Resize(fyne.NewSize(800, 600))
	if got := capturePixel(t, w, 10, 10); got != (color.RGBA{255, 0, 0, 255}) {
		t.Fatalf("before dialog: pixel(10,10) = %v, want red", got)
	}

	c := &controller{app: app, store: model.NewStore()}
	d := dialog.NewCustomConfirm("Confirm?", "OK", "Cancel",
		widget.NewLabel("Are you sure?"), func(bool) {}, w)
	c.showDialog(d, fyne.NewSize(0, 0))

	if got := capturePixel(t, w, 10, 10); got == (color.RGBA{255, 0, 0, 255}) {
		t.Fatal("first frame after showDialog: corner still undimmed red")
	}
	if got := capturePixel(t, w, 400, 300); got == (color.RGBA{255, 0, 0, 255}) {
		t.Fatal("first frame after showDialog: center still red (no dialog drawn)")
	}
	d.Hide()
}
