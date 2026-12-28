package rpc

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"

	"transgui-fyne/internal/model"
)

// torrentGetOne fetches a single torrent by id in object format (never
// format:"table", which drops fields needed for details) and returns the
// raw JSON object of torrents[0].
func (c *Client) torrentGetOne(id int64, fields []string) (json.RawMessage, error) {
	if id <= 0 {
		return nil, fmt.Errorf("torrent-get: invalid id %d", id)
	}
	raw, err := c.doRequest("torrent-get", map[string]any{
		"ids":    []int64{id},
		"fields": fields,
	})
	if err != nil {
		return nil, err
	}
	var env struct {
		Torrents []json.RawMessage `json:"torrents"`
	}
	if err := json.Unmarshal(raw, &env); err != nil {
		return nil, fmt.Errorf("torrent-get: decode torrents: %w", err)
	}
	if len(env.Torrents) == 0 {
		return nil, fmt.Errorf("torrent %d not found", id)
	}
	return env.Torrents[0], nil
}

// rawPeer mirrors a "peers" entry. Transmission 4.x uses clientName,
// flagStr, isDownloadingFrom and isUploadingTo; older daemons use
// client, flags, isDownloading and isUploading. Both forms are accepted.
type rawPeer struct {
	Address           string  `json:"address"`
	Port              int     `json:"port"`
	Client            string  `json:"client"`
	ClientName        string  `json:"clientName"`
	Country           string  `json:"country"`
	Flags             string  `json:"flags"`
	FlagStr           string  `json:"flagStr"`
	PeerClientVersion string  `json:"peerClientVersion"`
	Progress          float64 `json:"progress"`
	RateToPeer        int64   `json:"rateToPeer"`
	RateToClient      int64   `json:"rateToClient"`
	IsDownloading     bool    `json:"isDownloading"`
	IsDownloadingFrom bool    `json:"isDownloadingFrom"`
	IsUploading       bool    `json:"isUploading"`
	IsUploadingTo     bool    `json:"isUploadingTo"`
	IsUTP             bool    `json:"isUTP"`
}

// GetPeers returns the connected peers of torrent id.
func (c *Client) GetPeers(id int64) ([]model.Peer, error) {
	raw, err := c.torrentGetOne(id, []string{"id", "peers"})
	if err != nil {
		return nil, err
	}
	var resp struct {
		Peers []rawPeer `json:"peers"`
	}
	if err := json.Unmarshal(raw, &resp); err != nil {
		return nil, fmt.Errorf("torrent-get peers: %w", err)
	}
	out := make([]model.Peer, 0, len(resp.Peers))
	for _, p := range resp.Peers {
		client := p.ClientName
		if client == "" {
			client = p.Client
		}
		flags := p.FlagStr
		if flags == "" {
			flags = p.Flags
		}
		out = append(out, model.Peer{
			Address:           p.Address,
			Port:              p.Port,
			Client:            client,
			Country:           p.Country,
			Flags:             flags,
			PeerClientVersion: p.PeerClientVersion,
			Progress:          p.Progress,
			RateToPeer:        p.RateToPeer,
			RateToClient:      p.RateToClient,
			IsDownloading:     p.IsDownloading || p.IsDownloadingFrom,
			IsUploading:       p.IsUploading || p.IsUploadingTo,
			IsUTP:             p.IsUTP,
		})
	}
	return out, nil
}

type rawFile struct {
	Name           string `json:"name"`
	Length         int64  `json:"length"`
	BytesCompleted int64  `json:"bytesCompleted"`
}

// GetFiles returns the file list of torrent id, with per-file priority
// and wanted flags. The flat list is kept as-is; the UI indents by
// path depth. Wanted may be reported as bool or as 1/0 by the daemon;
// a missing entry defaults to wanted.
func (c *Client) GetFiles(id int64) (*model.TorrentFiles, error) {
	raw, err := c.torrentGetOne(id, []string{"id", "files", "priorities", "wanted", "downloadDir"})
	if err != nil {
		return nil, err
	}
	var resp struct {
		ID          int64             `json:"id"`
		DownloadDir string            `json:"downloadDir"`
		Files       []rawFile         `json:"files"`
		Priorities  []int             `json:"priorities"`
		Wanted      []json.RawMessage `json:"wanted"`
	}
	if err := json.Unmarshal(raw, &resp); err != nil {
		return nil, fmt.Errorf("torrent-get files: %w", err)
	}
	tf := &model.TorrentFiles{
		ID:          resp.ID,
		DownloadDir: resp.DownloadDir,
		Files:       make([]model.FileInfo, 0, len(resp.Files)),
	}
	for i, f := range resp.Files {
		fi := model.FileInfo{
			Name:           f.Name,
			Length:         f.Length,
			BytesCompleted: f.BytesCompleted,
			Priority:       0,
			Wanted:         true,
		}
		if i < len(resp.Priorities) {
			fi.Priority = resp.Priorities[i]
		}
		if i < len(resp.Wanted) {
			fi.Wanted = parseWanted(resp.Wanted[i])
		}
		tf.Files = append(tf.Files, fi)
	}
	return tf, nil
}

// parseWanted interprets a wanted entry, which is a bool on some
// daemons and 1/0 on others. Unparseable values default to true.
func parseWanted(v json.RawMessage) bool {
	var b bool
	if err := json.Unmarshal(v, &b); err == nil {
		return b
	}
	var n int64
	if err := json.Unmarshal(v, &n); err == nil {
		return n != 0
	}
	return true
}

type rawTracker struct {
	Announce string `json:"announce"`
	Tier     int    `json:"tier"`
}

// GetTrackers returns the trackers of torrent id, joining the
// "trackers" list with the matching "trackerStats" entries by announce
// URL. Object format is used (no format:"table").
func (c *Client) GetTrackers(id int64) ([]model.Tracker, error) {
	raw, err := c.torrentGetOne(id, []string{"id", "trackers", "trackerStats", "nextAnnounceTime"})
	if err != nil {
		return nil, err
	}
	var resp struct {
		Trackers         []rawTracker     `json:"trackers"`
		TrackerStats     []rawTrackerStat `json:"trackerStats"`
		NextAnnounceTime int64            `json:"nextAnnounceTime"`
	}
	if err := json.Unmarshal(raw, &resp); err != nil {
		return nil, fmt.Errorf("torrent-get trackers: %w", err)
	}
	byAnnounce := make(map[string]rawTrackerStat, len(resp.TrackerStats))
	for _, ts := range resp.TrackerStats {
		url := ts.AnnounceURL
		if url == "" {
			url = ts.Announce
		}
		if url != "" {
			byAnnounce[url] = ts
		}
	}
	out := make([]model.Tracker, 0, len(resp.Trackers))
	for _, tr := range resp.Trackers {
		t := model.Tracker{AnnounceURL: tr.Announce, Tier: tr.Tier}
		if ts, ok := byAnnounce[tr.Announce]; ok {
			applyTrackerStat(&t, ts)
		}
		if t.NextAnnounceTime == 0 {
			t.NextAnnounceTime = resp.NextAnnounceTime
		}
		out = append(out, t)
	}
	if len(out) == 0 && len(resp.TrackerStats) > 0 {
		// No "trackers" list (older daemon): fall back to trackerStats.
		for _, ts := range resp.TrackerStats {
			url := ts.AnnounceURL
			if url == "" {
				url = ts.Announce
			}
			if url == "" {
				continue
			}
			t := model.Tracker{AnnounceURL: url}
			applyTrackerStat(&t, ts)
			if t.NextAnnounceTime == 0 {
				t.NextAnnounceTime = resp.NextAnnounceTime
			}
			out = append(out, t)
		}
	}
	return out, nil
}

func applyTrackerStat(t *model.Tracker, ts rawTrackerStat) {
	if ts.AnnounceState != nil {
		t.AnnounceState = *ts.AnnounceState
	} else if ts.Status != nil {
		t.AnnounceState = *ts.Status
	}
	t.LastAnnounceSucceeded = ts.LastAnnounceSucceeded
	t.LastAnnounceResult = ts.LastAnnounceResult
	t.SeederCount = firstInt(ts.SeederCount, ts.Seeders)
	t.LeecherCount = firstInt(ts.LeecherCount, ts.Leechers)
	t.NextAnnounceTime = ts.NextAnnounceTime
	t.IsEnabled = ts.IsEnabled
	if ts.Tier != nil {
		t.Tier = *ts.Tier
	}
}

// generalInfoFields is the field list for GetGeneralInfo.
var generalInfoFields = []string{
	"id", "name", "status", "rateDownload", "rateUpload",
	"totalSize", "sizeWhenDone", "leftUntilDone",
	"pieceCount", "pieceSize", "haveValid", "comment",
	"downloadedEver", "uploadedEver", "corruptEver",
	"errorString", "announceResponse", "downloadLimit", "downloadLimited",
	"uploadLimit", "uploadLimited", "seedRatioLimit", "seedRatioMode",
	"seedIdleLimit", "seedIdleMode", "honorsSessionLimits",
	"sequentialDownload", "peerLimit", "peer-limit", "group",
	"maxConnectedPeers", "nextAnnounceTime", "eta", "eta_idle", "primary_mime_type",
	"peersSendingToUs", "peersGettingFromUs", "seeders", "leechers",
	"uploadRatio", "addedDate", "doneDate", "activityDate",
	"downloadDir", "bandwidthPriority", "isPrivate", "labels",
	"secondsDownloading", "secondsSeeding",
}

// GetGeneralInfo returns the General-tab information for torrent id.
func (c *Client) GetGeneralInfo(id int64) (*model.GeneralInfo, error) {
	raw, err := c.torrentGetOne(id, generalInfoFields)
	if err != nil {
		return nil, err
	}
	var r struct {
		ID                  int64    `json:"id"`
		Name                string   `json:"name"`
		Status              int      `json:"status"`
		RateDownload        int64    `json:"rateDownload"`
		RateUpload          int64    `json:"rateUpload"`
		TotalSize           int64    `json:"totalSize"`
		SizeWhenDone        int64    `json:"sizeWhenDone"`
		LeftUntilDone       int64    `json:"leftUntilDone"`
		PieceCount          int      `json:"pieceCount"`
		PieceSize           int64    `json:"pieceSize"`
		HaveValid           int64    `json:"haveValid"`
		Comment             string   `json:"comment"`
		DownloadedEver      int64    `json:"downloadedEver"`
		UploadedEver        int64    `json:"uploadedEver"`
		CorruptEver         int64    `json:"corruptEver"`
		ErrorString         string   `json:"errorString"`
		AnnounceResponse    string   `json:"announceResponse"`
		DownloadLimit       int64    `json:"downloadLimit"`
		DownloadLimited     bool     `json:"downloadLimited"`
		UploadLimit         int64    `json:"uploadLimit"`
		UploadLimited       bool     `json:"uploadLimited"`
		SeedRatioLimit      float64  `json:"seedRatioLimit"`
		SeedRatioMode       int      `json:"seedRatioMode"`
		SeedIdleLimit       int64    `json:"seedIdleLimit"`
		SeedIdleMode        int      `json:"seedIdleMode"`
		HonorsSessionLimits bool     `json:"honorsSessionLimits"`
		SequentialDownload  bool     `json:"sequentialDownload"`
		PeerLimit           int      `json:"peerLimit"`
		PeerLimitHyphen     int      `json:"peer-limit"`
		Group               string   `json:"group"`
		MaxConnectedPeers   int      `json:"maxConnectedPeers"`
		NextAnnounceTime    int64    `json:"nextAnnounceTime"`
		ETA                 int64    `json:"eta"`
		ETAIdle             *int64   `json:"eta_idle"`
		PrimaryMimeType     string   `json:"primary_mime_type"`
		PeersSendingToUs    int      `json:"peersSendingToUs"`
		PeersGettingFromUs  int      `json:"peersGettingFromUs"`
		Seeders             int      `json:"seeders"`
		Leechers            int      `json:"leechers"`
		UploadRatio         float64  `json:"uploadRatio"`
		AddedDate           int64    `json:"addedDate"`
		DoneDate            int64    `json:"doneDate"`
		ActivityDate        int64    `json:"activityDate"`
		DownloadDir         string   `json:"downloadDir"`
		BandwidthPriority   int      `json:"bandwidthPriority"`
		IsPrivate           bool     `json:"isPrivate"`
		Labels              []string `json:"labels"`
		SecondsDownloading  int64    `json:"secondsDownloading"`
		SecondsSeeding      int64    `json:"secondsSeeding"`
	}
	if err := json.Unmarshal(raw, &r); err != nil {
		return nil, fmt.Errorf("torrent-get general: %w", err)
	}
	// Upstream spells the field "peer-limit" only; lt emits both.
	// -1 (session default) comes back as 65535 from upstream, so
	// normalise it to the -1 sentinel the editor uses.
	if r.PeerLimit == 0 {
		r.PeerLimit = r.PeerLimitHyphen
	}
	if r.PeerLimit == 65535 {
		r.PeerLimit = -1
	}
	// eta_idle is -1 unless an idle-seeding limit applies; a daemon
	// that omits the field should read as -1 (unknown), not 0.
	if r.ETAIdle == nil {
		v := int64(-1)
		r.ETAIdle = &v
	}
	return &model.GeneralInfo{
		ID:                  r.ID,
		Name:                r.Name,
		Status:              model.Status(r.Status),
		RateDownload:        r.RateDownload,
		RateUpload:          r.RateUpload,
		TotalSize:           r.TotalSize,
		SizeWhenDone:        r.SizeWhenDone,
		LeftUntilDone:       r.LeftUntilDone,
		PieceCount:          r.PieceCount,
		PieceSize:           r.PieceSize,
		HaveValid:           r.HaveValid,
		Comment:             r.Comment,
		DownloadedEver:      r.DownloadedEver,
		UploadedEver:        r.UploadedEver,
		CorruptEver:         r.CorruptEver,
		ErrorString:         r.ErrorString,
		AnnounceResponse:    r.AnnounceResponse,
		DownloadLimit:       r.DownloadLimit,
		DownloadLimited:     r.DownloadLimited,
		UploadLimit:         r.UploadLimit,
		UploadLimited:       r.UploadLimited,
		SeedRatioLimit:      r.SeedRatioLimit,
		SeedRatioMode:       r.SeedRatioMode,
		SeedIdleLimit:       r.SeedIdleLimit,
		SeedIdleMode:        r.SeedIdleMode,
		HonorsSessionLimits: r.HonorsSessionLimits,
		SequentialDownload:  r.SequentialDownload,
		PeerLimit:           r.PeerLimit,
		Group:               r.Group,
		MaxConnectedPeers:   r.MaxConnectedPeers,
		NextAnnounceTime:    r.NextAnnounceTime,
		ETA:                 r.ETA,
		ETAIdle:             r.ETAIdle,
		PrimaryMimeType:     r.PrimaryMimeType,
		PeersSendingToUs:    r.PeersSendingToUs,
		PeersGettingFromUs:  r.PeersGettingFromUs,
		Seeders:             r.Seeders,
		Leechers:            r.Leechers,
		UploadRatio:         r.UploadRatio,
		AddedDate:           r.AddedDate,
		DoneDate:            r.DoneDate,
		ActivityDate:        r.ActivityDate,
		DownloadDir:         r.DownloadDir,
		BandwidthPriority:   r.BandwidthPriority,
		IsPrivate:           r.IsPrivate,
		Labels:              r.Labels,
		SecondsDownloading:  r.SecondsDownloading,
		SecondsSeeding:      r.SecondsSeeding,
	}, nil
}

// TorrentSetPriority sets the download priority for one file of a
// torrent via torrent-set "priority": {"<fileIndex>": -1|0|1}.
func (c *Client) TorrentSetPriority(id int64, fileIndex, priority int) error {
	if id <= 0 {
		return errors.New("torrent-set priority: invalid id")
	}
	if fileIndex < 0 {
		return errors.New("torrent-set priority: invalid file index")
	}
	if priority < -1 || priority > 1 {
		return fmt.Errorf("torrent-set priority: must be -1, 0 or 1, got %d", priority)
	}
	_, err := c.doRequest("torrent-set", map[string]any{
		"ids":      []int64{id},
		"priority": map[string]int{strconv.Itoa(fileIndex): priority},
	})
	return err
}

// TorrentSetWanted sets the wanted flag for one file of a torrent via
// torrent-set "wanted": {"<fileIndex>": wanted}.
func (c *Client) TorrentSetWanted(id int64, fileIndex int, wanted bool) error {
	if id <= 0 {
		return errors.New("torrent-set wanted: invalid id")
	}
	if fileIndex < 0 {
		return errors.New("torrent-set wanted: invalid file index")
	}
	_, err := c.doRequest("torrent-set", map[string]any{
		"ids":    []int64{id},
		"wanted": map[string]bool{strconv.Itoa(fileIndex): wanted},
	})
	return err
}
