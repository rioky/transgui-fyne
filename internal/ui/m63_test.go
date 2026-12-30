package ui

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"
)

// TestM63AboutLinks checks the About tab's repo links are clickable
// Hyperlinks pointing at the original app and this rewrite.
func TestM63AboutLinks(t *testing.T) {
	cases := []struct{ raw, want string }{
		{"https://github.com/transmission-remote-gui/transgui", "https://github.com/transmission-remote-gui/transgui"},
		{"https://github.com/rioky/transgui-fyne", "https://github.com/rioky/transgui-fyne"},
	}
	for _, tc := range cases {
		row := aboutLinkRow("heading", tc.raw)
		box, ok := row.(*fyne.Container)
		if !ok {
			t.Fatalf("aboutLinkRow(%q) = %T, want *fyne.Container", tc.raw, row)
		}
		link, ok := box.Objects[len(box.Objects)-1].(*widget.Hyperlink)
		if !ok {
			t.Fatalf("aboutLinkRow(%q) last object = %T, want *widget.Hyperlink", tc.raw, box.Objects[len(box.Objects)-1])
		}
		if link.URL.String() != tc.want {
			t.Errorf("aboutLinkRow(%q) URL = %q, want %q", tc.raw, link.URL.String(), tc.want)
		}
	}
}
