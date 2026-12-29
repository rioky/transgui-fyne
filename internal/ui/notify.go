package ui

import (
	"fyne.io/fyne/v2"

	"transgui-fyne/internal/i18n"
	"transgui-fyne/internal/model"
)

// isCompletionTransition reports whether next is a finished download
// compared with prev: prev was actively downloading with bytes still
// left and next is seeding (or waiting to seed) or has reached 100%
// progress. A newly-seen torrent (no prev) never counts, so the first
// poll after start does not spam notifications for already-finished
// torrents. The prev.Progress() < 1.0 guard also suppresses the brief
// downloading blip libtorrent reports for already-complete torrents
// at daemon startup (resume check), before it reports seeding.
func isCompletionTransition(prev, next model.Torrent, prevSeen bool) bool {
	if !prevSeen {
		return false
	}
	if prev.Status != model.StatusDownloading {
		return false
	}
	if prev.Progress() >= 1.0 {
		return false
	}
	return next.Status == model.StatusSeeding ||
		next.Status == model.StatusSeedingWait ||
		next.Progress() >= 1.0
}

// completedTorrents returns the torrents in next that completed since
// prevByID (id -> previous torrent). prevByID is the store state
// before the new snapshot was applied.
func completedTorrents(next []model.Torrent, prevByID map[int64]model.Torrent) []model.Torrent {
	var out []model.Torrent
	for _, t := range next {
		prev, seen := prevByID[t.ID]
		if isCompletionTransition(prev, t, seen) {
			out = append(out, t)
		}
	}
	return out
}

// freshCompletions drops completions for torrents already seen
// seeding/waiting-to-seed, then updates seenComplete from the whole
// snapshot: completed torrents are marked seen, and a torrent
// actively re-downloading (progress < 0.99) is unmarked so a later
// finish notifies again. This suppresses the brief downloading blip
// libtorrent reports for already-finished torrents at daemon start
// (resume check): their progress is ~1.0, so the mark survives the
// blip and the following seeding poll does not re-notify.
func freshCompletions(completed []model.Torrent, next []model.Torrent, seenComplete map[int64]bool) ([]model.Torrent, map[int64]bool) {
	if seenComplete == nil {
		seenComplete = make(map[int64]bool)
	}
	var fresh []model.Torrent
	for _, t := range completed {
		if !seenComplete[t.ID] {
			fresh = append(fresh, t)
		}
	}
	for _, t := range next {
		if t.IsCompleted() {
			seenComplete[t.ID] = true
		} else if t.Status == model.StatusDownloading && t.Progress() < 0.99 {
			delete(seenComplete, t.ID)
		}
	}
	return fresh, seenComplete
}

// notifyCompletion sends a desktop notification for one finished
// download. Mobile is skipped (no tray; scheduled notifications are
// not used). Called from fyne.Do in pollOnce.
func (c *controller) notifyCompletion(t model.Torrent) {
	if c.isMobile || !c.app.Preferences().BoolWithFallback(prefNotifications, true) {
		return
	}
	c.app.SendNotification(&fyne.Notification{
		Title:   i18n.T(i18n.KeyLabelDownloadComplete),
		Content: t.Name,
	})
}
