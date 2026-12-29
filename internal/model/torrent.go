package model

// Status values match Transmission's torrent status codes.
type Status int

const (
	StatusStopped Status = iota
	StatusCheckWait
	StatusChecking
	StatusDownloadWait
	StatusDownloading
	StatusSeedingWait
	StatusSeeding
)

// String returns a short human-readable name for the status.
func (s Status) String() string {
	switch s {
	case StatusStopped:
		return "stopped"
	case StatusCheckWait:
		return "check_wait"
	case StatusChecking:
		return "checking"
	case StatusDownloadWait:
		return "download_wait"
	case StatusDownloading:
		return "downloading"
	case StatusSeedingWait:
		return "seeding_wait"
	case StatusSeeding:
		return "seeding"
	default:
		return "unknown"
	}
}

// IsActive reports whether the torrent is actively transferring or
// checking its local data. Queued states (CheckWait and the *_Wait
// statuses) are not active: the torrent is waiting for a slot.
func (s Status) IsActive() bool {
	return s == StatusDownloading || s == StatusSeeding || s == StatusChecking
}

// IsChecking reports whether the torrent is checking its local data,
// either queued for a check (CheckWait) or checking now (Checking).
func (s Status) IsChecking() bool {
	return s == StatusCheckWait || s == StatusChecking
}

// IsWaiting reports whether the torrent is queued waiting to start.
func (s Status) IsWaiting() bool {
	return s == StatusCheckWait || s == StatusDownloadWait || s == StatusSeedingWait
}

// TrackerStat is a single tracker entry from trackerStats.
type TrackerStat struct {
	AnnounceURL string
	Status      int
	Seeders      int
	Leechers     int
	IsEnabled    bool
}

// Torrent is the typed representation of a torrent, with no Variant
// (unlike the old TVarList). Progress is computed on demand.
type Torrent struct {
	ID                       int64
	Name                     string
	Status                   Status
	ErrorString              string
	AnnounceResponse         string
	RecheckProgress          float64 // 0..1, only meaningful while checking
	SizeWhenDone            int64
	LeftUntilDone            int64
	DownSpeed                int64 // instant rateDownload, bytes/sec
	UpSpeed                  int64 // instant rateUpload, bytes/sec
	TrackerStats             []TrackerStat
	MetadataPercentComplete  float64
	TotalSize                int64
	DownloadedEver           int64
	UploadedEver             int64
	PeersSendingToUs         int
	PeersGettingFromUs       int
	Seeders                   int
	Leechers                 int
	ETA                      int64 // seconds, -1/-2 = unknown (Transmission convention)
	ETAIdle                  int64 // seconds until idle-seeding limit fires, -1 = not applicable (transmission-lt)
	PrimaryMimeType          string // guessed MIME type of first non-pad file, "" = unknown (transmission-lt)
	UploadRatio              float64
	AddedDate                int64 // unix seconds
	DoneDate                 int64
	ActivityDate             int64
	BandwidthPriority        int
	QueuePosition            int
	IsPrivate                bool
	Labels                   []string
	DownloadDir              string
	Group                    string // bandwidth-group name from torrent-get "group"; "" = none
}

// Progress returns completion as a fraction in [0,1]. While checking it
// reflects recheckProgress; otherwise it is derived from
// leftUntilDone/sizeWhenDone, falling back to metadataPercentComplete
// for magnets whose metadata is still being fetched.
func (t *Torrent) Progress() float64 {
	if t.Status == StatusChecking && t.RecheckProgress > 0 {
		return clamp01(t.RecheckProgress)
	}
	if t.SizeWhenDone > 0 {
		p := 1 - float64(t.LeftUntilDone)/float64(t.SizeWhenDone)
		return clamp01(p)
	}
	if t.MetadataPercentComplete > 0 {
		return clamp01(t.MetadataPercentComplete)
	}
	return 0
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

// IsError reports whether the torrent has a non-empty errorString.
func (t *Torrent) IsError() bool { return t.ErrorString != "" }

// IsCompleted reports whether the torrent has finished downloading
// (seeding or waiting to seed).
func (t *Torrent) IsCompleted() bool {
	return t.Status == StatusSeeding || t.Status == StatusSeedingWait
}
