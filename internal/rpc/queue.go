package rpc

import (
	"errors"
	"strings"
)

// QueueMove moves the given torrents in the queue. method must be one
// of "queue-move-top", "queue-move-up", "queue-move-down" or
// "queue-move-bottom".
func (c *Client) QueueMove(method string, ids []int64) error {
	switch method {
	case "queue-move-top", "queue-move-up", "queue-move-down", "queue-move-bottom":
	default:
		return errors.New("queue-move: unknown method " + method)
	}
	return c.torrentIDsMethod(method, ids)
}

// TorrentStartNow starts the given torrents immediately, ignoring the
// download queue.
func (c *Client) TorrentStartNow(ids []int64) error {
	return c.torrentIDsMethod("torrent-start-now", ids)
}

// TorrentReannounce forces the given torrents to re-announce to their
// trackers.
func (c *Client) TorrentReannounce(ids []int64) error {
	return c.torrentIDsMethod("torrent-reannounce", ids)
}

// TorrentSetLocation moves the given torrents to the server-side
// location (a path on the daemon, not on this client) and moves the
// local data with them.
func (c *Client) TorrentSetLocation(ids []int64, location string) error {
	if len(ids) == 0 {
		return errors.New("torrent-set-location: no torrent ids")
	}
	if strings.TrimSpace(location) == "" {
		return errors.New("torrent-set-location: empty location")
	}
	_, err := c.doRequest("torrent-set-location", map[string]any{
		"ids":      ids,
		"location": location,
		"move":     true,
	})
	return err
}

// TorrentSetFields sends a generic torrent-set with the given fields
// (hyphenated daemon keys such as "download-limit", "seed-ratio-mode"
// or "labels"). The caller's map is not modified.
func (c *Client) TorrentSetFields(ids []int64, fields map[string]any) error {
	if len(ids) == 0 {
		return errors.New("torrent-set: no torrent ids")
	}
	if len(fields) == 0 {
		return errors.New("torrent-set: no fields")
	}
	args := make(map[string]any, len(fields)+1)
	for k, v := range fields {
		args[k] = v
	}
	args["ids"] = ids
	_, err := c.doRequest("torrent-set", args)
	return err
}
