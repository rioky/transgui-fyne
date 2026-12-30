// Package rpc is the Transmission JSON-RPC client (net/http +
// encoding/json). See SPEC.md section 3/7. It has no UI imports.
package rpc

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"transgui-fyne/internal/model"
)

// torrentFields is the selective field list for torrent-get. downloadDir
// and trackerStats are only requested on full-info fetches (RequestFullInfo
// analogue from the old code).
var baseTorrentFields = []string{
	"id", "name", "status", "errorString", "announceResponse",
	"recheckProgress", "sizeWhenDone", "leftUntilDone",
	"rateDownload", "rateUpload", "metadataPercentComplete",
	"totalSize", "downloadedEver", "uploadedEver",
	"peersSendingToUs", "peersGettingFromUs",
	"seeders", "leechers", "eta", "eta_idle", "primary_mime_type", "uploadRatio",
	"addedDate", "doneDate", "activityDate",
	"bandwidthPriority", "queuePosition", "isPrivate", "labels", "group",
}

var fullTorrentFields = append(append([]string{}, baseTorrentFields...),
	"downloadDir", "trackerStats")

// Client talks to a Transmission daemon over JSON-RPC.
type Client struct {
	baseURL  string
	username string
	password string
	timeout  time.Duration
	proxyURL string
	http     *http.Client

	mu         sync.Mutex
	sessionID  string
	rpcVersion int
}

// NewClient creates a client with a 30s timeout.
func NewClient(baseURL, username, password string) *Client {
	return NewClientWithTimeout(baseURL, username, password, 30*time.Second)
}

// NewClientWithTimeout creates a client with an explicit timeout.
func NewClientWithTimeout(baseURL, username, password string, timeout time.Duration) *Client {
	return NewClientWithOptions(baseURL, username, password, timeout, "")
}

// NewClientWithOptions creates a client with an explicit timeout and
// an optional proxy URL (empty for a direct connection).
func NewClientWithOptions(baseURL, username, password string, timeout time.Duration, proxyURL string) *Client {
	if timeout <= 0 {
		timeout = 30 * time.Second
	}
	httpClient := &http.Client{Timeout: timeout}
	if proxyURL != "" {
		if parsed, err := url.Parse(proxyURL); err == nil && parsed != nil {
			httpClient = &http.Client{
				Timeout:   timeout,
				Transport: &http.Transport{Proxy: http.ProxyURL(parsed)},
			}
		}
	}
	return &Client{
		baseURL:  strings.TrimRight(baseURL, "/"),
		username: username,
		password: password,
		timeout:  timeout,
		proxyURL: proxyURL,
		http:     httpClient,
	}
}

// Timeout returns the request timeout.
func (c *Client) Timeout() time.Duration { return c.timeout }

// BaseURL returns the configured RPC base URL.
func (c *Client) BaseURL() string { return c.baseURL }

// ProxyURL returns the configured proxy URL, or "" for a direct connection.
func (c *Client) ProxyURL() string { return c.proxyURL }

// RPCVersion returns the detected RPC version, or 0 if not yet known.
func (c *Client) RPCVersion() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.rpcVersion
}

func (c *Client) setRPCVersion(v int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.rpcVersion = v
}

// SessionInfo is the subset of session-get arguments we care about.
// SeedRatioLimit / SeedRatioLimited are reported by Transmission 4.x;
// older daemons may omit them, leaving the zero values.
type SessionInfo struct {
	RPCVersion       int     `json:"rpc-version"`
	Version          string  `json:"version"`
	MinRPCVersion    int     `json:"min-rpc-version"`
	DownloadDir      string  `json:"download-dir"`
	SeedRatioLimit   float64 `json:"seedRatioLimit"`
	SeedRatioLimited bool    `json:"seedRatioLimited"`

	CacheSizeMB             int    `json:"cache-size-mb"`
	IdleSeedingLimit        int    `json:"idle-seeding-limit"`
	IdleSeedingLimitEnabled bool   `json:"idle-seeding-limit-enabled"`
	PeerPort                int    `json:"peer-port"`
	PortForwardingEnabled   bool   `json:"port-forwarding-enabled"`
	Encryption              string `json:"encryption"`
	PeerLimitGlobal         int    `json:"peer-limit-global"`
	PexEnabled              bool   `json:"pex-enabled"`
	DHTEnabled              bool   `json:"dht-enabled"`
	LPDEnabled              bool   `json:"lpd-enabled"`
	UTPEnabled              bool   `json:"utp-enabled"`
	SpeedLimitDown          int    `json:"speed-limit-down"`
	SpeedLimitDownEnabled   bool   `json:"speed-limit-down-enabled"`
	SpeedLimitUp            int    `json:"speed-limit-up"`
	SpeedLimitUpEnabled     bool   `json:"speed-limit-up-enabled"`
	DownloadQueueEnabled    bool   `json:"download-queue-enabled"`
	DownloadQueueSize       int    `json:"download-queue-size"`
	SeedQueueEnabled        bool   `json:"seed-queue-enabled"`
	SeedQueueSize           int    `json:"seed-queue-size"`
	QueueStalledEnabled     bool   `json:"queue-stalled-enabled"`
	QueueStalledMinutes     int    `json:"queue-stalled-minutes"`
}

// SessionSet sends session-set with the given fields (e.g.
// {"download-dir": path}).
func (c *Client) SessionSet(fields map[string]any) error {
	if len(fields) == 0 {
		return errors.New("session-set: no fields")
	}
	_, err := c.doRequest("session-set", fields)
	return err
}

// FreeSpace returns the free space (bytes) on the filesystem containing
// path via the free-space RPC method.
func (c *Client) FreeSpace(path string) (int64, error) {
	if strings.TrimSpace(path) == "" {
		return 0, errors.New("free-space: empty path")
	}
	raw, err := c.doRequest("free-space", map[string]any{"path": path})
	if err != nil {
		return 0, err
	}
	// Transmission 4.1.4 (rpc 19) returns {"path":..., "size-bytes":
	// ..., "total_size": ...} for free-space, not the legacy
	// "free-space" field. Prefer "size-bytes" and fall back to
	// "free-space" for older daemons.
	var resp struct {
		SizeBytes int64 `json:"size-bytes"`
		FreeSpace int64 `json:"free-space"`
	}
	if err := json.Unmarshal(raw, &resp); err != nil {
		return 0, fmt.Errorf("free-space: decode response: %w", err)
	}
	if resp.SizeBytes != 0 {
		return resp.SizeBytes, nil
	}
	return resp.FreeSpace, nil
}

// SessionGet calls session-get and records the RPC version for later
// format:"table" decisions.
func (c *Client) SessionGet() (*SessionInfo, error) {
	raw, err := c.doRequest("session-get", map[string]any{})
	if err != nil {
		return nil, err
	}
	var info SessionInfo
	if err := json.Unmarshal(raw, &info); err != nil {
		return nil, fmt.Errorf("session-get: %w", err)
	}
	c.setRPCVersion(info.RPCVersion)
	return &info, nil
}

// PortTestDetailed calls port-test and returns whether the peer port
// is open plus the IP protocol the server used for the check
// ("ipv4"/"ipv6", or "" when the daemon does not report one).
// Transmission 4.x reports "port_is_open" (plus "ip_protocol") in
// underscore form and "port-is-open"/"ip-protocol" in the legacy
// kebab form; older daemons report "port-test". Accept all spellings.
func (c *Client) PortTestDetailed() (bool, string, error) {
	raw, err := c.doRequest("port-test", map[string]any{})
	if err != nil {
		return false, "", err
	}
	var resp struct {
		PortTest        bool   `json:"port-test"`
		PortTestSnake   bool   `json:"port_test"`
		PortIsOpen      bool   `json:"port-is-open"`
		PortIsOpenSnake bool   `json:"port_is_open"`
		IPProtocol      string `json:"ip-protocol"`
		IPProtocolSnake string `json:"ip_protocol"`
	}
	if err := json.Unmarshal(raw, &resp); err != nil {
		return false, "", fmt.Errorf("port-test: %w", err)
	}
	proto := resp.IPProtocol
	if proto == "" {
		proto = resp.IPProtocolSnake
	}
	return resp.PortIsOpen || resp.PortIsOpenSnake || resp.PortTest || resp.PortTestSnake, proto, nil
}

// PortTest calls port-test and returns whether the peer port is open.
func (c *Client) PortTest() (bool, error) {
	open, _, err := c.PortTestDetailed()
	return open, err
}

func (c *Client) ensureRPCVersion() {
	if c.RPCVersion() != 0 {
		return
	}
	_, _ = c.SessionGet() // best effort; fall back to object format on error
}

// doRequest sends one JSON-RPC method and returns the raw "arguments"
// object. It retries on 409 (session id) and on transient dial/read
// errors (a restarting server resets idle keep-alive connections and
// refuses dials while it loads), and handles gzip.
func (c *Client) doRequest(method string, args map[string]any) (json.RawMessage, error) {
	payload, err := json.Marshal(map[string]any{
		"method":    method,
		"arguments": args,
	})
	if err != nil {
		return nil, err
	}

	var lastErr error
	for attempt := 0; attempt < 4; attempt++ {
		req, err := http.NewRequest(http.MethodPost, c.baseURL, bytes.NewReader(payload))
		if err != nil {
			return nil, err
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept-Encoding", "gzip")
		if c.username != "" {
			req.SetBasicAuth(c.username, c.password)
		}
		c.mu.Lock()
		sid := c.sessionID
		c.mu.Unlock()
		if sid != "" {
			req.Header.Set("X-Transmission-Session-Id", sid)
		}

		resp, err := c.http.Do(req)
		if err != nil {
			lastErr = err
			if attempt < 3 {
				time.Sleep(200 * time.Millisecond)
			}
			continue
		}
		body, readErr := readBody(resp)
		if readErr != nil {
			resp.Body.Close()
			lastErr = readErr
			if attempt < 3 {
				time.Sleep(200 * time.Millisecond)
			}
			continue
		}
		if resp.StatusCode == http.StatusConflict {
			resp.Body.Close()
			newID := resp.Header.Get("X-Transmission-Session-Id")
			if newID == "" {
				return nil, errors.New("409 Conflict without X-Transmission-Session-Id")
			}
			c.mu.Lock()
			c.sessionID = newID
			c.mu.Unlock()
			lastErr = errors.New("session id updated, retrying")
			continue
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
		}
		var env struct {
			Arguments json.RawMessage `json:"arguments"`
			Result    string          `json:"result"`
		}
		if err := json.Unmarshal(body, &env); err != nil {
			return nil, fmt.Errorf("decode response: %w", err)
		}
		if env.Result != "success" {
			return nil, fmt.Errorf("RPC error: %s", env.Result)
		}
		if len(env.Arguments) == 0 {
			return nil, errors.New("empty arguments in response")
		}
		return env.Arguments, nil
	}
	return nil, lastErr
}

func readBody(resp *http.Response) ([]byte, error) {
	defer resp.Body.Close()
	var r io.Reader = resp.Body
	if strings.EqualFold(resp.Header.Get("Content-Encoding"), "gzip") {
		gz, err := gzip.NewReader(resp.Body)
		if err != nil {
			return nil, err
		}
		defer gz.Close()
		r = gz
	}
	return io.ReadAll(r)
}

// rawTorrent mirrors the JSON fields returned by torrent-get.
type rawTorrent struct {
	ID                      int64            `json:"id"`
	Name                    string           `json:"name"`
	Status                  int              `json:"status"`
	ErrorString             string           `json:"errorString"`
	AnnounceResponse        string           `json:"announceResponse"`
	RecheckProgress         float64          `json:"recheckProgress"`
	SizeWhenDone            int64            `json:"sizeWhenDone"`
	LeftUntilDone           int64            `json:"leftUntilDone"`
	RateDownload            int64            `json:"rateDownload"`
	RateUpload              int64            `json:"rateUpload"`
	TrackerStats            []rawTrackerStat `json:"trackerStats"`
	MetadataPercentComplete float64          `json:"metadataPercentComplete"`
	TotalSize               int64            `json:"totalSize"`
	DownloadedEver          int64            `json:"downloadedEver"`
	UploadedEver            int64            `json:"uploadedEver"`
	PeersSendingToUs        int              `json:"peersSendingToUs"`
	PeersGettingFromUs      int              `json:"peersGettingFromUs"`
	Seeders                 int              `json:"seeders"`
	Leechers                int              `json:"leechers"`
	ETA                     int64            `json:"eta"`
	ETAIdle                 int64            `json:"eta_idle"`
	PrimaryMimeType         string           `json:"primary_mime_type"`
	UploadRatio             float64          `json:"uploadRatio"`
	AddedDate               int64            `json:"addedDate"`
	DoneDate                int64            `json:"doneDate"`
	ActivityDate            int64            `json:"activityDate"`
	BandwidthPriority       int              `json:"bandwidthPriority"`
	QueuePosition           int              `json:"queuePosition"`
	IsPrivate               bool             `json:"isPrivate"`
	Labels                  []string         `json:"labels"`
	DownloadDir             string           `json:"downloadDir"`
	Group                   string           `json:"group"`
}

// rawTrackerStat mirrors one trackerStats entry. Transmission 4.x
// reports announce/seederCount/leecherCount/announceState; older
// daemons report announceURL/seeders/leechers/status. Both forms are
// accepted; count/status fields are pointers so a missing field
// (unknown, e.g. -1) is distinguishable from a real 0.
type rawTrackerStat struct {
	Announce      string `json:"announce"`
	AnnounceURL   string `json:"announceURL"`
	Status        *int   `json:"status"`
	AnnounceState *int   `json:"announceState"`
	Seeders       *int   `json:"seeders"`
	Leechers      *int   `json:"leechers"`
	SeederCount   *int   `json:"seederCount"`
	LeecherCount  *int   `json:"leecherCount"`
	IsEnabled     bool   `json:"isEnabled"`
	// Detail fields (4.x trackerStats), used by GetTrackers.
	LastAnnounceSucceeded bool   `json:"lastAnnounceSucceeded"`
	LastAnnounceResult    string `json:"lastAnnounceResult"`
	NextAnnounceTime      int64  `json:"nextAnnounceTime"`
	Tier                  *int   `json:"tier"`
}

func convertTrackerStat(ts rawTrackerStat) model.TrackerStat {
	url := ts.AnnounceURL
	if url == "" {
		url = ts.Announce
	}
	status := 0
	if ts.AnnounceState != nil {
		status = *ts.AnnounceState
	} else if ts.Status != nil {
		status = *ts.Status
	}
	return model.TrackerStat{
		AnnounceURL: url,
		Status:      status,
		Seeders:     firstInt(ts.SeederCount, ts.Seeders),
		Leechers:    firstInt(ts.LeecherCount, ts.Leechers),
		IsEnabled:   ts.IsEnabled,
	}
}

func firstInt(primary, fallback *int) int {
	if primary != nil {
		return *primary
	}
	if fallback != nil {
		return *fallback
	}
	return 0
}

// deriveSeedersLeechers fills Seeders/Leechers from trackerStats
// when the top-level fields are absent/zero. It uses the first
// tracker with a known (>= 0) seeder or leecher count; -1 means
// unknown and is skipped/clamped to 0. No-op if top-level values
// are already non-zero or no tracker has known counts.
func deriveSeedersLeechers(t *model.Torrent) {
	if t.Seeders != 0 || t.Leechers != 0 {
		return
	}
	for _, ts := range t.TrackerStats {
		if ts.Seeders >= 0 || ts.Leechers >= 0 {
			t.Seeders = maxInt(0, ts.Seeders)
			t.Leechers = maxInt(0, ts.Leechers)
			return
		}
	}
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// TorrentGet returns all torrents. With fullInfo, downloadDir and
// trackerStats are also requested.
//
// Seeders/leechers handling (M2): Transmission 4.1.4 drops the
// top-level "seeders"/"leechers" fields entirely, in both table and
// object format, so they cannot be relied on. Polling therefore
// uses format:"table" (RPC >= 16) with baseTorrentFields (no
// trackerStats) for speed, and seeders/leechers stay 0 there.
// A fullInfo fetch uses object format (no format:"table") and
// requests trackerStats; Seeders/Leechers are then derived from
// the first tracker with known counts (see deriveSeedersLeechers),
// falling back to the top-level fields on daemons that still
// report them. This is the documented choice: correct swarm
// counts are only guaranteed on a full-info fetch.
func (c *Client) TorrentGet(fullInfo bool) ([]model.Torrent, error) {
	c.ensureRPCVersion()
	fields := baseTorrentFields
	if fullInfo {
		fields = fullTorrentFields
	}
	args := map[string]any{
		"fields": fields,
	}
	if !fullInfo && c.RPCVersion() >= 16 {
		args["format"] = "table"
	}
	raw, err := c.doRequest("torrent-get", args)
	if err != nil {
		return nil, err
	}
	return parseTorrentGetResponse(raw, fields)
}

func parseTorrentGetResponse(raw json.RawMessage, requestedFields []string) ([]model.Torrent, error) {
	var env struct {
		Torrents json.RawMessage `json:"torrents"`
		Table    *tableResponse  `json:"table"`
	}
	if err := json.Unmarshal(raw, &env); err != nil {
		return nil, fmt.Errorf("decode torrent-get arguments: %w", err)
	}
	if env.Table != nil && len(env.Table.Rows) > 0 {
		out := make([]model.Torrent, 0, len(env.Table.Rows))
		for _, row := range env.Table.Rows {
			if isHeaderRow(row) {
				continue
			}
			t, err := torrentFromTableRow(env.Table.Fields, row)
			if err != nil {
				return nil, err
			}
			out = append(out, t)
		}
		return out, nil
	}
	if len(env.Torrents) == 0 {
		return nil, errors.New("torrent-get response missing torrents")
	}
	// Table format may also arrive as an array of arrays in "torrents".
	if len(env.Torrents) > 0 && env.Torrents[0] == '[' {
		var rows [][]json.RawMessage
		if err := json.Unmarshal(env.Torrents, &rows); err == nil {
			// The first row is a header of field names (the server may
			// drop unsupported fields, so use it, not requestedFields).
			fields := requestedFields
			data := rows
			if len(rows) > 0 && isHeaderRow(rows[0]) {
				fields = make([]string, 0, len(rows[0]))
				for _, v := range rows[0] {
					fields = append(fields, asString(v))
				}
				data = rows[1:]
			}
			out := make([]model.Torrent, 0, len(data))
			for _, row := range data {
				t, err := torrentFromTableRow(fields, row)
				if err != nil {
					return nil, err
				}
				out = append(out, t)
			}
			return out, nil
		}
	}
	var raws []rawTorrent
	if err := json.Unmarshal(env.Torrents, &raws); err != nil {
		return nil, fmt.Errorf("decode torrents: %w", err)
	}
	out := make([]model.Torrent, 0, len(raws))
	for _, r := range raws {
		out = append(out, rawToModel(r))
	}
	return out, nil
}

// isHeaderRow reports whether a table row is the field-name header row
// (first element is the string "id").
func isHeaderRow(row []json.RawMessage) bool {
	return len(row) > 0 && len(row[0]) > 0 && row[0][0] == '"'
}

type tableResponse struct {
	Fields []string            `json:"fields"`
	Rows   [][]json.RawMessage `json:"rows"`
}

func rawToModel(r rawTorrent) model.Torrent {
	t := model.Torrent{
		ID:                      r.ID,
		Name:                    r.Name,
		Status:                  model.Status(r.Status),
		ErrorString:             r.ErrorString,
		AnnounceResponse:        r.AnnounceResponse,
		RecheckProgress:         r.RecheckProgress,
		SizeWhenDone:            r.SizeWhenDone,
		LeftUntilDone:           r.LeftUntilDone,
		DownSpeed:               r.RateDownload,
		UpSpeed:                 r.RateUpload,
		MetadataPercentComplete: r.MetadataPercentComplete,
		TotalSize:               r.TotalSize,
		DownloadedEver:          r.DownloadedEver,
		UploadedEver:            r.UploadedEver,
		PeersSendingToUs:        r.PeersSendingToUs,
		PeersGettingFromUs:      r.PeersGettingFromUs,
		Seeders:                 r.Seeders,
		Leechers:                r.Leechers,
		ETA:                     r.ETA,
		ETAIdle:                 r.ETAIdle,
		PrimaryMimeType:         r.PrimaryMimeType,
		UploadRatio:             r.UploadRatio,
		AddedDate:               r.AddedDate,
		DoneDate:                r.DoneDate,
		ActivityDate:            r.ActivityDate,
		BandwidthPriority:       r.BandwidthPriority,
		QueuePosition:           r.QueuePosition,
		IsPrivate:               r.IsPrivate,
		Labels:                  r.Labels,
		DownloadDir:             r.DownloadDir,
		Group:                   r.Group,
	}
	for _, ts := range r.TrackerStats {
		t.TrackerStats = append(t.TrackerStats, convertTrackerStat(ts))
	}
	deriveSeedersLeechers(&t)
	return t
}

func torrentFromTableRow(fields []string, row []json.RawMessage) (model.Torrent, error) {
	var t model.Torrent
	for i, field := range fields {
		if i >= len(row) {
			break
		}
		v := row[i]
		switch field {
		case "id":
			t.ID = asInt64(v)
		case "name":
			t.Name = asString(v)
		case "status":
			t.Status = model.Status(asInt(v))
		case "errorString":
			t.ErrorString = asString(v)
		case "announceResponse":
			t.AnnounceResponse = asString(v)
		case "recheckProgress":
			t.RecheckProgress = asFloat(v)
		case "sizeWhenDone":
			t.SizeWhenDone = asInt64(v)
		case "leftUntilDone":
			t.LeftUntilDone = asInt64(v)
		case "rateDownload":
			t.DownSpeed = asInt64(v)
		case "rateUpload":
			t.UpSpeed = asInt64(v)
		case "metadataPercentComplete":
			t.MetadataPercentComplete = asFloat(v)
		case "totalSize":
			t.TotalSize = asInt64(v)
		case "downloadedEver":
			t.DownloadedEver = asInt64(v)
		case "uploadedEver":
			t.UploadedEver = asInt64(v)
		case "peersSendingToUs":
			t.PeersSendingToUs = asInt(v)
		case "peersGettingFromUs":
			t.PeersGettingFromUs = asInt(v)
		case "seeders":
			t.Seeders = asInt(v)
		case "leechers":
			t.Leechers = asInt(v)
		case "eta":
			t.ETA = asInt64(v)
		case "eta_idle":
			t.ETAIdle = asInt64(v)
		case "primary_mime_type":
			t.PrimaryMimeType = asString(v)
		case "uploadRatio":
			t.UploadRatio = asFloat(v)
		case "addedDate":
			t.AddedDate = asInt64(v)
		case "doneDate":
			t.DoneDate = asInt64(v)
		case "activityDate":
			t.ActivityDate = asInt64(v)
		case "bandwidthPriority":
			t.BandwidthPriority = asInt(v)
		case "queuePosition":
			t.QueuePosition = asInt(v)
		case "isPrivate":
			t.IsPrivate = asBool(v)
		case "labels":
			t.Labels = asStringSlice(v)
		case "downloadDir":
			t.DownloadDir = asString(v)
		case "group":
			t.Group = asString(v)
		case "trackerStats":
			var stats []rawTrackerStat
			if err := json.Unmarshal(v, &stats); err == nil {
				for _, ts := range stats {
					t.TrackerStats = append(t.TrackerStats, convertTrackerStat(ts))
				}
			}
		}
	}
	deriveSeedersLeechers(&t)
	return t, nil
}

func asInt64(v json.RawMessage) int64 {
	var n int64
	_ = json.Unmarshal(v, &n)
	return n
}

func asInt(v json.RawMessage) int {
	var n int
	_ = json.Unmarshal(v, &n)
	return n
}

func asFloat(v json.RawMessage) float64 {
	var f float64
	_ = json.Unmarshal(v, &f)
	return f
}

func asString(v json.RawMessage) string {
	var s string
	_ = json.Unmarshal(v, &s)
	return s
}

func asBool(v json.RawMessage) bool {
	var b bool
	_ = json.Unmarshal(v, &b)
	return b
}

func asStringSlice(v json.RawMessage) []string {
	var s []string
	_ = json.Unmarshal(v, &s)
	return s
}
