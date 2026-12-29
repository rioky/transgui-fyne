package ui

import (
	"testing"

	"fyne.io/fyne/v2/test"

	"transgui-fyne/internal/model"
)

func TestLimitModeNameRoundTrip(t *testing.T) {
	for mode, want := range map[int]string{
		0:  "Session",
		1:  "Global",
		2:  "Per-torrent",
		99: "Session", // unknown falls back to session
	} {
		if got := limitModeName(mode); got != want {
			t.Fatalf("limitModeName(%d) = %q, want %q", mode, got, want)
		}
		if got := limitModeForName(want); mode <= 2 && got != mode {
			t.Fatalf("limitModeForName(%q) = %d, want %d", want, got, mode)
		}
	}
}

func TestPopulateGeneralEditorPrefillsFromGeneralInfo(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	c := &controller{app: app}
	_ = c.buildGeneralEditor()
	if c.genDownloadLimitEntry == nil || c.genSeedRatioMode == nil {
		t.Fatal("editor controls not built")
	}
	c.populateGeneralEditor(&model.GeneralInfo{
		DownloadLimit: 512, DownloadLimited: true,
		UploadLimit: 256, UploadLimited: false,
		SeedRatioLimit: 2.5, SeedRatioMode: 2,
		SeedIdleLimit: 120, SeedIdleMode: 1,
		HonorsSessionLimits: true, SequentialDownload: true,
		PeerLimit: -1, Group: "movies", Labels: []string{"tv", "hd"},
	})
	if c.genDownloadLimitEntry.Text != "512" || !c.genDownloadLimitEnabled.Checked {
		t.Fatalf("download limit prefill wrong: %q checked=%v", c.genDownloadLimitEntry.Text, c.genDownloadLimitEnabled.Checked)
	}
	if c.genUploadLimitEntry.Text != "256" || c.genUploadLimitEnabled.Checked {
		t.Fatalf("upload limit prefill wrong: %q checked=%v", c.genUploadLimitEntry.Text, c.genUploadLimitEnabled.Checked)
	}
	if c.genSeedRatioEntry.Text != "2.5" || c.genSeedRatioMode.Selected != "Per-torrent" {
		t.Fatalf("seed ratio prefill wrong: %q mode=%q", c.genSeedRatioEntry.Text, c.genSeedRatioMode.Selected)
	}
	if c.genSeedIdleEntry.Text != "120" || c.genSeedIdleMode.Selected != "Global" {
		t.Fatalf("seed idle prefill wrong: %q mode=%q", c.genSeedIdleEntry.Text, c.genSeedIdleMode.Selected)
	}
	if c.genPeerLimitEntry.Text != "-1" || !c.genHonorsSessionLimits.Checked || !c.genSequentialDownload.Checked {
		t.Fatalf("peer/session/sequential prefill wrong: %q %v %v", c.genPeerLimitEntry.Text, c.genHonorsSessionLimits.Checked, c.genSequentialDownload.Checked)
	}
	if c.genGroupSelect.Selected != "movies" || c.genLabelsEntry.Text != "tv, hd" {
		t.Fatalf("group/labels prefill wrong: %q %q", c.genGroupSelect.Selected, c.genLabelsEntry.Text)
	}
	// Prefill must not leak a pending apply: suppress flag restored.
	if c.suppressGeneralEdit {
		t.Fatal("suppressGeneralEdit should be false after prefill")
	}
	c.setGeneralEditorEnabled(false)
	if !c.genDownloadLimitEntry.Disabled() || !c.genSeedRatioMode.Disabled() {
		t.Fatal("setGeneralEditorEnabled(false) should disable controls")
	}
}
