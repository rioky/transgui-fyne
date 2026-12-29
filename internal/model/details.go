package model

// Peer is one connected peer of a torrent (from torrent-get "peers").
type Peer struct {
	Address           string
	Port              int
	Client            string // clientName (4.x) or client (older daemons)
	Country           string // empty; 4.1.4 does not report a country
	Flags             string
	PeerClientVersion string
	Progress          float64 // 0..1
	RateToPeer        int64   // bytes/sec we send to the peer
	RateToClient      int64   // bytes/sec we receive from the peer
	IsDownloading     bool
	IsUploading       bool
	IsUTP             bool
}

// FileInfo is one file of a torrent. Name is the daemon-relative path
// (including the torrent's top-level directory); Priority is -1 (low),
// 0 (normal) or 1 (high); Wanted reports whether the file should be
// downloaded.
type FileInfo struct {
	Name           string
	Length         int64
	BytesCompleted int64
	Priority       int
	Wanted         bool
}

// TorrentFiles is the file list of one torrent.
type TorrentFiles struct {
	ID          int64
	DownloadDir string
	Files       []FileInfo
}

// Tracker is one tracker of a torrent, combining the "trackers" list
// (announce URL + tier) with the matching "trackerStats" entry.
// NextAnnounceTime is the per-tracker value from trackerStats when
// available, otherwise the torrent-level nextAnnounceTime.
type Tracker struct {
	AnnounceURL           string
	Tier                  int
	AnnounceState         int // 0 stopped, 1 communicating, 2 waiting
	LastAnnounceSucceeded bool
	LastAnnounceResult    string
	SeederCount           int
	LeecherCount          int
	NextAnnounceTime      int64 // unix seconds, 0 = unknown
	IsEnabled             bool
}

// BandwidthGroup is one entry from the group-get RPC method: a
// named set of download/upload limits shared by member torrents.
// Limits are KiB/s; -1 (or 0 from upstream) means unset.
type BandwidthGroup struct {
	Name                   string
	SpeedLimitDown         int64
	SpeedLimitDownEnabled  bool
	SpeedLimitUp           int64
	SpeedLimitUpEnabled    bool
	HonorsSessionLimits    bool
}

// GeneralInfo is the detail information for one torrent (subset of
// torrent-get fields useful for the General tab).
type GeneralInfo struct {
	ID                int64
	Name              string
	Status            Status
	RateDownload      int64
	RateUpload        int64
	TotalSize         int64
	SizeWhenDone      int64
	LeftUntilDone     int64
	PieceCount        int
	PieceSize         int64
	HaveValid         int64
	Comment           string
	DownloadedEver    int64
	UploadedEver      int64
	CorruptEver       int64
	ErrorString       string
	AnnounceResponse  string
	DownloadLimit     int64
	DownloadLimited   bool
	UploadLimit       int64
	UploadLimited     bool
	MaxConnectedPeers int
	// Per-torrent limits/modes editable from the General tab. Missing
	// daemon fields leave the zero values (mode 0 = session).
	SeedRatioLimit      float64
	SeedRatioMode       int
	SeedIdleLimit       int64 // minutes
	SeedIdleMode        int
	HonorsSessionLimits bool
	SequentialDownload  bool
	PeerLimit           int // -1 = session default
	Group               string
	NextAnnounceTime    int64
	ETA                 int64
	ETAIdle             *int64 // seconds until idle-seeding limit fires, -1 = not applicable; nil = field absent (transmission-lt)
	PrimaryMimeType     string // guessed MIME type of first non-pad file, "" = unknown (transmission-lt)
	PeersSendingToUs    int
	PeersGettingFromUs  int
	Seeders             int
	Leechers            int
	UploadRatio         float64
	AddedDate           int64
	DoneDate            int64
	ActivityDate        int64
	DownloadDir         string
	BandwidthPriority   int
	IsPrivate           bool
	Labels              []string
	SecondsDownloading  int64
	SecondsSeeding      int64
}

// Progress returns completion as a fraction in [0,1] derived from
// SizeWhenDone/LeftUntilDone.
func (g *GeneralInfo) Progress() float64 {
	if g.SizeWhenDone > 0 {
		return clamp01(1 - float64(g.LeftUntilDone)/float64(g.SizeWhenDone))
	}
	return 0
}
