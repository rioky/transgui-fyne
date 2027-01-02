package model

import (
	"sort"
	"strings"
	"sync"
)

// Filter selects which torrents are shown.
type Filter int

const (
	FilterAll Filter = iota
	FilterActive
	FilterDownloading
	FilterCompleted
	FilterStopped
	FilterError
	FilterChecking
	// The three *_Wait statuses are kept separate (status codes
	// 1/3/5), not glued into one "waiting" bucket.
	FilterCheckWait
	FilterDownloadWait
	FilterSeedingWait
)

// String returns a human-readable name for the filter.
func (f Filter) String() string {
	switch f {
	case FilterAll:
		return "All"
	case FilterActive:
		return "Active"
	case FilterDownloading:
		return "Downloading"
	case FilterCompleted:
		return "Completed"
	case FilterStopped:
		return "Stopped"
	case FilterError:
		return "Error"
	case FilterChecking:
		return "Checking"
	case FilterCheckWait:
		return "CheckWait"
	case FilterDownloadWait:
		return "DownloadWait"
	case FilterSeedingWait:
		return "SeedingWait"
	default:
		return "All"
	}
}

// SortField is a field by which the view can be sorted.
type SortField int

const (
	SortByName SortField = iota
	SortByID
	SortByStatus
	SortByProgress
	SortByDownSpeed
	SortByUpSpeed
	SortBySize
	SortByETA
	SortByAddedDate
	SortByDoneDate
	SortByActivityDate
	SortByRatio
	SortByDownloaded
	SortByUploaded
	SortByQueue
	SortByPriority
	// SortByDownloadDir is appended last so persisted sortField
	// values for the earlier fields keep their numbering.
	SortByDownloadDir
)

// Diff describes what changed in one ApplySnapshot call.
type Diff struct {
	Added      int
	Updated    int
	Removed    int
	AddedIDs   []int64
	RemovedIDs []int64
}

// LocationUnknown is the special location filter value matching torrents
// whose downloadDir is not known (empty). It is distinct from "" which
// means "all locations".
const LocationUnknown = "\x00unknown"

// GroupNone is the special group filter value matching torrents with
// no group (empty group name). It is distinct from "" which means
// "all groups".
const GroupNone = "\x00none"

// LocationCount is one distinct downloadDir and how many torrents use it.
// Dir may be empty for torrents whose downloadDir is not yet known.
type LocationCount struct {
	Dir   string
	Count int
}

// GroupCount is one distinct bandwidth-group name and how many torrents
// use it. Name may be empty for torrents with no group.
type GroupCount struct {
	Name  string
	Count int
}

// Store holds the current torrent set, indexed by id, and maintains a
// filtered+sorted view for the UI. It is safe for concurrent use.
type Store struct {
	mu                sync.RWMutex
	byID              map[int64]*Torrent
	order             []int64 // ids in last snapshot order
	filter            Filter
	location          string // "" = all locations, LocationUnknown, or a downloadDir
	locationPrefix    bool   // location matches downloadDir prefixes (tree view), not exact equality
	group             string // "" = all groups, GroupNone, or a group name
	downloadDirsKnown bool
	query             string
	sortField         SortField
	sortDesc          bool
	view              []Torrent // filtered + sorted copy, for UI reads
}

// NewStore returns an empty store.
func NewStore() *Store {
	return &Store{
		byID: make(map[int64]*Torrent),
	}
}

// Reset drops every torrent and all server-derived view state:
// filter, location and search query back to "all", downloadDirs
// unknown again. Sort field/direction is a user preference, not
// server data, so it is kept. Used when switching to another
// server, so the previous server's torrents do not linger until
// the first poll of the new one returns.
func (s *Store) Reset() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.byID = make(map[int64]*Torrent)
	s.order = nil
	s.filter = FilterAll
	s.location = ""
	s.locationPrefix = false
	s.group = ""
	s.downloadDirsKnown = false
	s.query = ""
	s.refreshViewLocked()
}

// Len returns the number of torrents in the store (unfiltered).
func (s *Store) Len() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.byID)
}

// SetFilter sets the filter and recomputes the view.
func (s *Store) SetFilter(f Filter) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.filter == f {
		return
	}
	s.filter = f
	s.refreshViewLocked()
}

// Filter returns the current filter.
func (s *Store) Filter() Filter {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.filter
}

// SetLocation sets the downloadDir filter ("" = all, LocationUnknown, or a
// specific directory) and recomputes the view. It combines with the status
// filter and query.
func (s *Store) SetLocation(loc string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.location == loc && !s.locationPrefix {
		return
	}
	s.location = loc
	s.locationPrefix = false
	s.refreshViewLocked()
}

// SetLocationPrefix sets the downloadDir filter to a directory prefix:
// torrents in that directory or any subdirectory match. Used by the
// sidebar locations tree, where a parent node covers its whole subtree.
func (s *Store) SetLocationPrefix(loc string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.location == loc && s.locationPrefix {
		return
	}
	s.location = loc
	s.locationPrefix = true
	s.refreshViewLocked()
}

// LocationPrefix reports whether the location filter matches directory
// prefixes (SetLocationPrefix) rather than exact directories.
func (s *Store) LocationPrefix() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.locationPrefix
}

// NormalizeDirPath canonicalizes a daemon downloadDir for comparison:
// backslashes become slashes and trailing slashes are dropped, so
// "C:\dl\" and "/dl/" compare equal to "C:/dl" and "/dl". Case is
// preserved (the daemon reports the real case).
func NormalizeDirPath(dir string) string {
	dir = strings.ReplaceAll(dir, "\\", "/")
	for len(dir) > 1 && strings.HasSuffix(dir, "/") {
		dir = dir[:len(dir)-1]
	}
	return dir
}

// PathWithinDir reports whether dir is prefix itself or lies inside
// prefix (a subdirectory), compared on normalized paths. A prefix of
// "" matches everything; a prefix of "/" matches every absolute path.
func PathWithinDir(dir, prefix string) bool {
	dir = NormalizeDirPath(dir)
	prefix = NormalizeDirPath(prefix)
	if prefix == "" || prefix == "/" {
		return true
	}
	return dir == prefix || strings.HasPrefix(dir, prefix+"/")
}

// Location returns the current location filter ("" = all).
func (s *Store) Location() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.location
}

// SetGroup sets the bandwidth-group filter ("" = all, GroupNone, or a
// group name) and recomputes the view. It combines with the status
// filter, location filter and query.
func (s *Store) SetGroup(g string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.group == g {
		return
	}
	s.group = g
	s.refreshViewLocked()
}

// Group returns the current group filter ("" = all).
func (s *Store) Group() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.group
}

// GroupCounts returns distinct group names with counts, sorted with
// the empty (no group) name first, then alphabetically.
func (s *Store) GroupCounts() []GroupCount {
	s.mu.RLock()
	defer s.mu.RUnlock()
	byGroup := make(map[string]int)
	for _, id := range s.order {
		if t, ok := s.byID[id]; ok {
			byGroup[t.Group]++
		}
	}
	out := make([]GroupCount, 0, len(byGroup))
	for name, n := range byGroup {
		out = append(out, GroupCount{Name: name, Count: n})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Name == "" {
			return true
		}
		if out[j].Name == "" {
			return false
		}
		return out[i].Name < out[j].Name
	})
	return out
}

// DownloadDirsKnown reports whether a full-info fetch has populated
// downloadDir values. Before that, location filtering is not meaningful.
func (s *Store) DownloadDirsKnown() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.downloadDirsKnown
}

// UpdateDownloadDirs merges only the downloadDir values from a full-info
// fetch into the store, preserving all other fields (including speed
// history). It marks downloadDirsKnown and recomputes the view if any
// directory changed.
func (s *Store) UpdateDownloadDirs(torrents []Torrent) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.downloadDirsKnown = true
	changed := false
	for i := range torrents {
		if torrents[i].DownloadDir == "" {
			continue
		}
		if old, ok := s.byID[torrents[i].ID]; ok && old.DownloadDir != torrents[i].DownloadDir {
			old.DownloadDir = torrents[i].DownloadDir
			changed = true
		}
	}
	if changed {
		s.refreshViewLocked()
	}
}

// FilterCounts returns the number of torrents (unfiltered) matching each
// status filter. FilterAll counts every torrent; the other filters are
// overlapping categories (e.g. Active includes Downloading).
func (s *Store) FilterCounts() map[Filter]int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	counts := map[Filter]int{
		FilterAll: 0, FilterActive: 0, FilterDownloading: 0,
		FilterCompleted: 0, FilterStopped: 0, FilterError: 0,
		FilterChecking: 0, FilterCheckWait: 0,
		FilterDownloadWait: 0, FilterSeedingWait: 0,
	}
	for _, id := range s.order {
		t, ok := s.byID[id]
		if !ok {
			continue
		}
		for f := range counts {
			if matchesFilter(t, f) {
				counts[f]++
			}
		}
	}
	return counts
}

// LocationCounts returns distinct downloadDir values with counts, sorted
// with the empty (unknown) directory first, then alphabetically.
func (s *Store) LocationCounts() []LocationCount {
	s.mu.RLock()
	defer s.mu.RUnlock()
	byDir := make(map[string]int)
	for _, id := range s.order {
		if t, ok := s.byID[id]; ok {
			byDir[t.DownloadDir]++
		}
	}
	out := make([]LocationCount, 0, len(byDir))
	for dir, n := range byDir {
		out = append(out, LocationCount{Dir: dir, Count: n})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Dir == "" {
			return true
		}
		if out[j].Dir == "" {
			return false
		}
		return out[i].Dir < out[j].Dir
	})
	return out
}

// SetQuery sets the name search substring (case-insensitive) and
// recomputes the view. An empty query matches everything.
func (s *Store) SetQuery(q string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.query == q {
		return
	}
	s.query = q
	s.refreshViewLocked()
}

// Query returns the current search substring.
func (s *Store) Query() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.query
}

// SetSort sets the sort field and direction, recomputing the view.
func (s *Store) SetSort(field SortField, desc bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.sortField == field && s.sortDesc == desc {
		return
	}
	s.sortField, s.sortDesc = field, desc
	s.refreshViewLocked()
}

// SortField returns the current sort field.
func (s *Store) SortField() SortField {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.sortField
}

// SortDesc reports whether the view is sorted descending.
func (s *Store) SortDesc() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.sortDesc
}

// ApplySnapshot reconciles the store with a fresh torrent list: new
// ids are inserted, missing ids are deleted, and existing torrents are
// updated in place. It returns a Diff.
func (s *Store) ApplySnapshot(torrents []Torrent) Diff {
	s.mu.Lock()
	defer s.mu.Unlock()

	var d Diff
	seen := make(map[int64]struct{}, len(torrents))
	newOrder := make([]int64, 0, len(torrents))

	for i := range torrents {
		t := torrents[i]
		seen[t.ID] = struct{}{}
		newOrder = append(newOrder, t.ID)
		if old, ok := s.byID[t.ID]; ok {
			// Update in place, preserving a cached downloadDir
			// (polling uses format:"table", which does not include
			// downloadDir, so an empty incoming value must not
			// erase a value learned from a full-info fetch).
			preservedDir := old.DownloadDir
			*old = t
			if old.DownloadDir == "" && preservedDir != "" {
				old.DownloadDir = preservedDir
			}
			d.Updated++
		} else {
			cp := t
			s.byID[t.ID] = &cp
			d.Added++
			d.AddedIDs = append(d.AddedIDs, t.ID)
		}
	}

	for id := range s.byID {
		if _, ok := seen[id]; !ok {
			delete(s.byID, id)
			d.Removed++
			d.RemovedIDs = append(d.RemovedIDs, id)
		}
	}
	s.order = newOrder
	s.refreshViewLocked()
	return d
}

// ViewLen returns the number of torrents in the current filtered view.
func (s *Store) ViewLen() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.view)
}

// View returns a copy of the filtered, sorted torrents for UI display.
func (s *Store) View() []Torrent {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]Torrent, len(s.view))
	copy(out, s.view)
	return out
}

// GetByID returns the stored torrent with the given id, or false if
// absent. Used to compare a fresh poll against the previous snapshot
// (e.g. completion detection) before ApplySnapshot overwrites it.
func (s *Store) GetByID(id int64) (Torrent, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if t, ok := s.byID[id]; ok {
		return *t, true
	}
	return Torrent{}, false
}

// TorrentAt returns the torrent at position i in the current view, or
// false if out of range.
func (s *Store) TorrentAt(i int) (Torrent, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if i < 0 || i >= len(s.view) {
		return Torrent{}, false
	}
	return s.view[i], true
}

func (s *Store) refreshViewLocked() {
	view := make([]Torrent, 0, len(s.byID))
	for _, id := range s.order {
		t, ok := s.byID[id]
		if !ok {
			continue
		}
		if !matchesFilter(t, s.filter) {
			continue
		}
		if s.location == LocationUnknown {
			if t.DownloadDir != "" {
				continue
			}
		} else if s.location != "" && s.locationPrefix {
			if !PathWithinDir(t.DownloadDir, s.location) {
				continue
			}
		} else if s.location != "" && t.DownloadDir != s.location {
			continue
		}
		if s.group == GroupNone {
			if t.Group != "" {
				continue
			}
		} else if s.group != "" && t.Group != s.group {
			continue
		}
		if s.query != "" && !strings.Contains(strings.ToLower(t.Name), strings.ToLower(s.query)) {
			continue
		}
		view = append(view, *t)
	}
	sortView(view, s.sortField, s.sortDesc)
	s.view = view
}

func matchesFilter(t *Torrent, f Filter) bool {
	switch f {
	case FilterAll:
		return true
	case FilterActive:
		return t.Status.IsActive()
	case FilterDownloading:
		return t.Status == StatusDownloading
	case FilterCompleted:
		return t.IsCompleted()
	case FilterStopped:
		return t.Status == StatusStopped
	case FilterError:
		return t.IsError()
	case FilterChecking:
		// Only actively checking (status 2): check_wait (status 1)
		// has its own filter, so the two lists differ.
		return t.Status == StatusChecking
	case FilterCheckWait:
		return t.Status == StatusCheckWait
	case FilterDownloadWait:
		return t.Status == StatusDownloadWait
	case FilterSeedingWait:
		return t.Status == StatusSeedingWait
	default:
		return true
	}
}

func sortView(view []Torrent, field SortField, desc bool) {
	if field == SortByDownloadDir {
		// Unknown (empty) dirs stay last in both directions, so
		// they cannot ride the generic desc reversal below.
		sort.SliceStable(view, func(i, j int) bool {
			a, b := view[i], view[j]
			if a.DownloadDir == "" || b.DownloadDir == "" {
				return a.DownloadDir != "" && b.DownloadDir == ""
			}
			if desc {
				return strings.ToLower(a.DownloadDir) > strings.ToLower(b.DownloadDir)
			}
			return strings.ToLower(a.DownloadDir) < strings.ToLower(b.DownloadDir)
		})
		return
	}
	less := func(a, b Torrent) bool {
		switch field {
		case SortByName:
			return strings.ToLower(a.Name) < strings.ToLower(b.Name)
		case SortByID:
			return a.ID < b.ID
		case SortByStatus:
			if a.Status != b.Status {
				return a.Status < b.Status
			}
			return strings.ToLower(a.Name) < strings.ToLower(b.Name)
		case SortByProgress:
			return a.Progress() < b.Progress()
		case SortByDownSpeed:
			return a.DownSpeed < b.DownSpeed
		case SortByUpSpeed:
			return a.UpSpeed < b.UpSpeed
		case SortBySize:
			return a.TotalSize < b.TotalSize
		case SortByETA:
			return etaLess(a.ETA, b.ETA)
		case SortByAddedDate:
			return a.AddedDate < b.AddedDate
		case SortByDoneDate:
			return a.DoneDate < b.DoneDate
		case SortByActivityDate:
			return a.ActivityDate < b.ActivityDate
		case SortByRatio:
			return a.UploadRatio < b.UploadRatio
		case SortByDownloaded:
			return a.DownloadedEver < b.DownloadedEver
		case SortByUploaded:
			return a.UploadedEver < b.UploadedEver
		case SortByQueue:
			return a.QueuePosition < b.QueuePosition
		case SortByPriority:
			return a.BandwidthPriority < b.BandwidthPriority
		default:
			return strings.ToLower(a.Name) < strings.ToLower(b.Name)
		}
	}
	if desc {
		sort.SliceStable(view, func(i, j int) bool { return less(view[j], view[i]) })
	} else {
		sort.SliceStable(view, func(i, j int) bool { return less(view[i], view[j]) })
	}
}

// etaLess orders unknown ETAs (-1, -2) after known ones.
func etaLess(a, b int64) bool {
	aKnown, bKnown := a >= 0, b >= 0
	if aKnown != bKnown {
		return aKnown
	}
	return a < b
}
