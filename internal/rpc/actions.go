package rpc

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// AddOptions carries optional arguments for torrent-add. A nil
// *AddOptions means defaults (no download-dir override, not paused).
type AddOptions struct {
	// DownloadDir, if non-empty, is sent as "download-dir".
	DownloadDir string
	// Paused, if true, sends "paused": true.
	Paused bool
}

// AddResult is the outcome of a torrent-add: ID is the new torrent's
// id, or the existing torrent's id when Duplicate is true (the daemon
// answered torrent-duplicate instead of torrent-added).
type AddResult struct {
	ID        int64
	Duplicate bool
}

// TorrentAdd adds a torrent by filename/path or magnet URI.
func (c *Client) TorrentAdd(filename string, opts *AddOptions) (AddResult, error) {
	if strings.TrimSpace(filename) == "" {
		return AddResult{}, errors.New("torrent-add: empty filename")
	}
	args := map[string]any{"filename": filename}
	applyAddOptions(args, opts)
	return c.addTorrent(args)
}

// TorrentAddMagnet adds a torrent by magnet URI. opts carries the
// shared download-dir / paused choice (nil = defaults).
func (c *Client) TorrentAddMagnet(magnetURI string, opts *AddOptions) (AddResult, error) {
	magnetURI = strings.TrimSpace(magnetURI)
	if !strings.HasPrefix(magnetURI, "magnet:") {
		return AddResult{}, fmt.Errorf("torrent-add: not a magnet URI: %q", magnetURI)
	}
	return c.TorrentAdd(magnetURI, opts)
}

// TorrentAddMetainfo adds a torrent from raw .torrent file contents,
// sent base64-encoded as "metainfo" (works for a remote daemon that
// cannot see local files).
func (c *Client) TorrentAddMetainfo(data []byte, opts *AddOptions) (AddResult, error) {
	if len(data) == 0 {
		return AddResult{}, errors.New("torrent-add: empty metainfo")
	}
	args := map[string]any{"metainfo": base64.StdEncoding.EncodeToString(data)}
	applyAddOptions(args, opts)
	return c.addTorrent(args)
}

func applyAddOptions(args map[string]any, opts *AddOptions) {
	if opts == nil {
		return
	}
	if opts.DownloadDir != "" {
		args["download-dir"] = opts.DownloadDir
	}
	if opts.Paused {
		args["paused"] = true
	}
}

func (c *Client) addTorrent(args map[string]any) (AddResult, error) {
	raw, err := c.doRequest("torrent-add", args)
	if err != nil {
		return AddResult{}, err
	}
	var resp struct {
		TorrentAdded *struct {
			ID int64 `json:"id"`
		} `json:"torrent-added"`
		TorrentDuplicate *struct {
			ID int64 `json:"id"`
		} `json:"torrent-duplicate"`
	}
	if err := json.Unmarshal(raw, &resp); err != nil {
		return AddResult{}, fmt.Errorf("torrent-add: decode response: %w", err)
	}
	if resp.TorrentAdded != nil {
		return AddResult{ID: resp.TorrentAdded.ID}, nil
	}
	if resp.TorrentDuplicate != nil {
		return AddResult{ID: resp.TorrentDuplicate.ID, Duplicate: true}, nil
	}
	return AddResult{}, errors.New("torrent-add: response has neither torrent-added nor torrent-duplicate")
}

// TorrentTrackers returns the announce URLs of torrent id, in the
// order the daemon reports them.
func (c *Client) TorrentTrackers(id int64) ([]string, error) {
	raw, err := c.torrentGetOne(id, []string{"id", "trackers"})
	if err != nil {
		return nil, err
	}
	var resp struct {
		Trackers []struct {
			Announce string `json:"announce"`
		} `json:"trackers"`
	}
	if err := json.Unmarshal(raw, &resp); err != nil {
		return nil, fmt.Errorf("torrent-get trackers: %w", err)
	}
	out := make([]string, 0, len(resp.Trackers))
	for _, tr := range resp.Trackers {
		if tr.Announce != "" {
			out = append(out, tr.Announce)
		}
	}
	return out, nil
}

// TorrentAddTrackers appends trackers to torrent id via torrent-set
// trackerAdd (duplicates are the daemon's concern; callers usually
// diff against TorrentTrackers first). No-op for an empty list.
func (c *Client) TorrentAddTrackers(id int64, trackers []string) error {
	if id <= 0 {
		return fmt.Errorf("torrent-set trackerAdd: invalid id %d", id)
	}
	if len(trackers) == 0 {
		return nil
	}
	_, err := c.doRequest("torrent-set", map[string]any{
		"ids":        []int64{id},
		"trackerAdd": trackers,
	})
	return err
}

// TorrentStart starts the given torrents.
func (c *Client) TorrentStart(ids []int64) error {
	return c.torrentIDsMethod("torrent-start", ids)
}

// TorrentStop stops the given torrents.
func (c *Client) TorrentStop(ids []int64) error {
	return c.torrentIDsMethod("torrent-stop", ids)
}

// TorrentVerify re-checks the given torrents.
func (c *Client) TorrentVerify(ids []int64) error {
	return c.torrentIDsMethod("torrent-verify", ids)
}

func (c *Client) torrentIDsMethod(method string, ids []int64) error {
	if len(ids) == 0 {
		return errors.New(method + ": no torrent ids")
	}
	_, err := c.doRequest(method, map[string]any{"ids": ids})
	return err
}

// TorrentRemove removes the given torrents. If deleteLocalData is true,
// the local files are deleted as well.
func (c *Client) TorrentRemove(ids []int64, deleteLocalData bool) error {
	if len(ids) == 0 {
		return errors.New("torrent-remove: no torrent ids")
	}
	_, err := c.doRequest("torrent-remove", map[string]any{
		"ids":             ids,
		"deleteLocalData": deleteLocalData,
	})
	return err
}

// TorrentSet sets the bandwidth priority for the given torrents.
// bandwidthPriority is -1 (low), 0 (normal) or 1 (high).
func (c *Client) TorrentSet(ids []int64, bandwidthPriority int) error {
	if len(ids) == 0 {
		return errors.New("torrent-set: no torrent ids")
	}
	if bandwidthPriority < -1 || bandwidthPriority > 1 {
		return fmt.Errorf("torrent-set: bandwidthPriority must be -1, 0 or 1, got %d", bandwidthPriority)
	}
	_, err := c.doRequest("torrent-set", map[string]any{
		"ids":               ids,
		"bandwidthPriority": bandwidthPriority,
	})
	return err
}
