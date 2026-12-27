package ui

import (
	"bytes"
	"image"
	_ "image/png"
	"testing"

	"fyne.io/fyne/v2/test"
)

func TestShortenLocationDisplay(t *testing.T) {
	const defaultDir = "/home/user/Downloads"
	cases := []struct {
		name       string
		dir        string
		defaultDir string
		want       string
	}{
		{
			name:       "subdirectory of default",
			dir:        "/home/user/Downloads/Torrents",
			defaultDir: defaultDir,
			want:       "Torrents",
		},
		{
			name:       "default itself",
			dir:        defaultDir,
			defaultDir: defaultDir,
			want:       "Downloads",
		},
		{
			name:       "unrelated",
			dir:        "/other",
			defaultDir: defaultDir,
			want:       "/other",
		},
		{
			name:       "empty default",
			dir:        "/home/user/Downloads/Torrents",
			defaultDir: "",
			want:       "/home/user/Downloads/Torrents",
		},
		{
			name:       "empty dir",
			dir:        "",
			defaultDir: defaultDir,
			want:       "",
		},
		{
			name:       "trailing slash on dir",
			dir:        "/home/user/Downloads/Torrents/",
			defaultDir: defaultDir,
			want:       "Torrents",
		},
		{
			name:       "trailing slash on default",
			dir:        "/home/user/Downloads/Torrents",
			defaultDir: defaultDir + "/",
			want:       "Torrents",
		},
		{
			name:       "trailing slash on both, default itself",
			dir:        defaultDir + "/",
			defaultDir: defaultDir + "/",
			want:       "Downloads",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := shortenLocationDisplay(tc.dir, tc.defaultDir); got != tc.want {
				t.Fatalf("shortenLocationDisplay(%q, %q) = %q, want %q", tc.dir, tc.defaultDir, got, tc.want)
			}
		})
	}
}

func TestSidebarLocationButtonTextShortens(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	if got := sidebarLocationButtonText("/home/user/Downloads/Torrents", 3, "/home/user/Downloads"); got != "Torrents (3)" {
		t.Fatalf("shortened location text = %q, want %q", got, "Torrents (3)")
	}
	if got := sidebarLocationButtonText("/home/user/Downloads", 2, "/home/user/Downloads"); got != "Downloads (2)" {
		t.Fatalf("default location text = %q, want %q", got, "Downloads (2)")
	}
	if got := sidebarLocationButtonText("/dl", 2, ""); got != "/dl (2)" {
		t.Fatalf("unshortened location text = %q, want %q", got, "/dl (2)")
	}
	if got := sidebarLocationButtonText("", 1, "/home/user/Downloads"); got != "Unknown (1)" {
		t.Fatalf("unknown location text = %q, want %q", got, "Unknown (1)")
	}
}

func TestFilterStatusIconNonNilForAllFilters(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	for _, f := range sidebarFiltersOrder {
		if res := filterStatusIcon(f); res == nil {
			t.Fatalf("filterStatusIcon(%v) = nil", f)
		}
	}
}

func TestProgressFillWidthClamps(t *testing.T) {
	cases := []struct {
		width    float32
		progress float64
		want     float32
	}{
		{width: 100, progress: 1.5, want: 100},
		{width: 100, progress: -0.2, want: 0},
		{width: 100, progress: 0.5, want: 50},
		{width: 100, progress: 0, want: 0},
		{width: 100, progress: 1, want: 100},
		{width: 100, progress: 0.25, want: 25},
		{width: 0, progress: 0.5, want: 0},
		{width: -10, progress: 0.5, want: 0},
	}
	for _, tc := range cases {
		if got := progressFillWidth(tc.width, tc.progress); got != tc.want {
			t.Fatalf("progressFillWidth(%v, %v) = %v, want %v", tc.width, tc.progress, got, tc.want)
		}
	}
}

func TestTransparentTrayResourceDecodes16x16Transparent(t *testing.T) {
	r := transparentTrayResource()
	if r == nil {
		t.Fatal("transparentTrayResource returned nil")
	}
	if got := transparentTrayResource(); got != r {
		t.Fatal("transparentTrayResource returned a different resource on second call, want cached")
	}
	img, _, err := image.Decode(bytes.NewReader(r.Content()))
	if err != nil {
		t.Fatalf("decode transparent tray PNG: %v", err)
	}
	bounds := img.Bounds()
	if bounds.Dx() != 16 || bounds.Dy() != 16 {
		t.Fatalf("PNG size = %dx%d, want 16x16", bounds.Dx(), bounds.Dy())
	}
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			if _, _, _, a := img.At(x, y).RGBA(); a != 0 {
				t.Fatalf("pixel (%d,%d) alpha = %d, want 0", x, y, a)
			}
		}
	}
}
