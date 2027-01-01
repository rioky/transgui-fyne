// Package i18n provides a small English/Russian translation table for
// user-visible strings. It is deliberately simple: a map[lang]map[key]string
// with a T(key) helper that falls back to English, then to the key itself.
// Only the strings listed in the key constants are translated; the rest
// of the UI keeps hardcoded English (see README, M6 notes).
package i18n

import (
	"strings"
	"sync"
)

// Language codes.
const (
	LangEnglish = "en"
	LangRussian = "ru"
)

// Translation keys. Use these constants instead of raw strings so a typo
// is a compile error rather than a missing translation.
const (
	KeyStart              = "start"
	KeyStop               = "stop"
	KeyVerify             = "verify"
	KeyRemove             = "remove"
	KeyAddTorrent         = "add_torrent"
	KeyRefreshNow         = "refresh_now"
	KeyConnectionSettings = "connection_settings"
	KeyColumns            = "columns"
	KeyAppearance         = "appearance"
	KeySettings           = "settings"
	KeyAbout              = "about"
	KeyShowWindow         = "show_window"
	KeyQuit               = "quit"

	KeyFilterAll         = "filter.all"
	KeyFilterActive      = "filter.active"
	KeyFilterDownloading = "filter.downloading"
	KeyFilterCompleted   = "filter.completed"
	KeyFilterStopped     = "filter.stopped"
	KeyFilterError       = "filter.error"
	KeyFilterChecking    = "filter.checking"

	KeyStatusStopped      = "status.stopped"
	KeyStatusCheckWait    = "status.check_wait"
	KeyStatusChecking     = "status.checking"
	KeyStatusDownloadWait = "status.download_wait"
	KeyStatusDownloading  = "status.downloading"
	KeyStatusSeedingWait  = "status.seeding_wait"
	KeyStatusSeeding      = "status.seeding"
	KeyStatusError        = "status.error"
	KeyStatusUnknown      = "status.unknown"

	KeyDialogConnectionSettings = "dialog.connection_settings"
	KeyDialogAddTorrent         = "dialog.add_torrent"
	KeyDialogRemoveConfirm      = "dialog.remove_confirm"
	KeyDialogVerifyConfirm      = "dialog.verify_confirm"
	KeyDialogColumns            = "dialog.columns"
	KeyDialogAppearance         = "dialog.appearance"
	KeyDialogHotkeys            = "dialog.hotkeys"
	KeyDialogAbout              = "dialog.about"

	KeyStatusConnected       = "status.connected"
	KeyStatusConnectedServer = "status.connected_server"
	KeyStatusDisconnected    = "status.disconnected"

	KeyTabGeneral  = "tab.general"
	KeyTabSettings = "tab.settings"
	KeyTabPeers    = "tab.peers"
	KeyTabFiles    = "tab.files"
	KeyTabTrackers = "tab.trackers"

	KeyLabelSort                   = "label.sort"
	KeyLabelFilter                 = "label.filter"
	KeyLabelStatus                 = "label.status"
	KeyLabelLocation               = "label.location"
	KeyLabelSearchPlaceholder      = "label.search_placeholder"
	KeyLabelRefreshDetails         = "label.refresh_details"
	KeyLabelDescending             = "label.descending"
	KeyLabelLanguage               = "label.language"
	KeyLabelLanguageRestartNote    = "label.language_restart_note"
	KeyLabelDownloadComplete       = "label.download_complete"
	KeyLabelNoTorrentSelected      = "label.no_torrent_selected"
	KeyLabelNoTorrentSelectedError = "label.no_torrent_selected_error"
	KeyLabelDeleteLocalData        = "label.delete_local_data"
	KeyLabelCancel                 = "label.cancel"
	KeyLabelSave                   = "label.save"
	KeyLabelOK                     = "label.ok"
	KeyLabelBack                   = "label.back"
	KeyLabelPriority               = "label.priority"
	KeyLabelTheme                  = "label.theme"
	KeyLabelDark                   = "label.dark"
	KeyLabelLight                  = "label.light"
	KeyLabelRPCURL                 = "label.rpc_url"
	KeyLabelUsername               = "label.username"
	KeyLabelPassword               = "label.password"
	KeyLabelRefreshInterval        = "label.refresh_interval"
	KeyLabelAllLocations           = "label.all_locations"
	KeyLabelLocationsTree          = "label.locations_tree"
	KeyLabelUnknownLocation        = "label.unknown_location"
	KeyLabelAllGroups              = "label.all_groups"
	KeyLabelNoGroup                = "label.no_group"
	KeyLabelGroups                 = "label.groups"
	KeyLabelGroupName              = "label.group_name"
	KeyLabelCreate                 = "label.create"
	KeyLabelGroupDownLimit          = "label.group_down_limit"
	KeyLabelGroupUpLimit            = "label.group_up_limit"
	KeyLabelAddByMagnet            = "label.add_by_magnet"
	KeyLabelChooseTorrentFile      = "label.choose_torrent_file"
	KeyLabelNoFileSelected         = "label.no_file_selected"
	KeyLabelAddMagnetPlaceholder   = "label.add_magnet_placeholder"
	KeyLabelEnterMagnetOrFile      = "label.enter_magnet_or_file"
	KeyLabelRemoveConfirmText      = "label.remove_confirm_text"
	KeyLabelVerifyConfirmText      = "label.verify_confirm_text"
	KeyLabelStarting               = "label.starting"
	KeyLabelFilesToggleHint        = "label.files_toggle_hint"
	KeyLabelFilesToggleButton      = "label.files_toggle_button"
	KeyLabelAboutText              = "label.about_text"
	KeyLabelAboutOriginal          = "label.about_original"
	KeyLabelAboutThisProject       = "label.about_this_project"

	KeyColName                      = "col.name"
	KeyColStatus                    = "col.status"
	KeyColProgress                  = "col.progress"
	KeyColDown                      = "col.down"
	KeyColUp                        = "col.up"
	KeyColETA                       = "col.eta"
	KeyColSize                      = "col.size"
	KeyColSeedsPeers                = "col.seeds_peers"
	KeyColAdded                     = "col.added"
	KeyColDone                      = "col.done"
	KeyColLastActivity              = "col.last_activity"
	KeyColRatio                     = "col.ratio"
	KeyColDownloaded                = "col.downloaded"
	KeyColUploaded                  = "col.uploaded"
	KeyColQueue                     = "col.queue"
	KeyColPriority                  = "col.priority"
	KeyColPrivate                   = "col.private"
	KeyColLabels                    = "col.labels"
	KeyColDownloadDir               = "col.download_dir"
	KeyColPeers                     = "col.peers"
	KeyColError                     = "col.error"
	KeyLabelColumnWidthsHint        = "label.column_widths_hint"
	KeyLabelColumnVisibilityHint    = "label.column_visibility_hint"
	KeyServerSettings               = "server_settings"
	KeyPathMappings                 = "path_mappings"
	KeyDialogServerSettings         = "dialog.server_settings"
	KeyDialogPathMappings           = "dialog.path_mappings"
	KeyLabelProfile                 = "label.profile"
	KeyLabelProfileName             = "label.profile_name"
	KeyLabelHost                    = "label.host"
	KeyLabelPort                    = "label.port"
	KeyLabelScheme                  = "label.scheme"
	KeyLabelConnectionTimeout       = "label.connection_timeout"
	KeyLabelAddProfile              = "label.add_profile"
	KeyLabelEditProfile             = "label.edit_profile"
	KeyLabelDeleteProfile           = "label.delete_profile"
	KeyLabelDownloadDir             = "label.download_dir"
	KeyLabelFreeSpace               = "label.free_space"
	KeyLabelServerVersion           = "label.server_version"
	KeyLabelRPCVersion              = "label.rpc_version"
	KeyLabelSetDownloadDir          = "label.set_download_dir"
	KeyLabelOpenFolder              = "label.open_folder"
	KeyLabelOpenFile                = "label.open_file"
	KeyLabelNoPathMapping           = "label.no_path_mapping"
	KeyLabelPathNotFound            = "label.path_not_found"
	KeyLabelPathMappingRemote       = "label.path_mapping_remote"
	KeyLabelPathMappingLocal        = "label.path_mapping_local"
	KeyLabelAddMapping              = "label.add_mapping"
	KeyLabelRemoveMapping           = "label.remove_mapping"
	KeyLabelClose                   = "label.close"
	KeyLabelOpen                    = "label.open"
	KeyLabelCopy                    = "label.copy"
	KeyLabelRowHeight               = "label.row_height"
	KeyRowHeightVeryCompact         = "row_height.very_compact"
	KeyRowHeightCompact             = "row_height.compact"
	KeyRowHeightNormal              = "row_height.normal"
	KeyRowHeightLarge               = "row_height.large"
	KeyRowHeightExtraLarge          = "row_height.extra_large"
	KeyLabelFilters                 = "label.filters"
	KeyColIcon                      = "col.icon"
	KeyFileName                     = "file.name"
	KeyLabelFreeSpaceUnavailable    = "label.free_space_unavailable"
	KeyLabelSeedRatioLimit          = "label.seed_ratio_limit"
	KeyLabelSeedRatioLimited        = "label.seed_ratio_limited"
	KeyLabelSetSeedRatio            = "label.set_seed_ratio"
	KeyLabelCacheSizeMB             = "label.cache_size_mb"
	KeyLabelIdleSeedingLimit        = "label.idle_seeding_limit"
	KeyLabelIdleSeedingLimitEnabled = "label.idle_seeding_limit_enabled"
	KeyLabelPeerPort                = "label.peer_port"
	KeyLabelPortForwardingEnabled   = "label.port_forwarding_enabled"
	KeyLabelEncryption              = "label.encryption"
	KeyLabelPeerLimitGlobal         = "label.peer_limit_global"
	KeyLabelPexEnabled              = "label.pex_enabled"
	KeyLabelDHTEnabled              = "label.dht_enabled"
	KeyLabelLPDEnabled              = "label.lpd_enabled"
	KeyLabelUTPEnabled              = "label.utp_enabled"
	KeyLabelSpeedLimitDown          = "label.speed_limit_down"
	KeyLabelSpeedLimitDownEnabled   = "label.speed_limit_down_enabled"
	KeyLabelSpeedLimitUp            = "label.speed_limit_up"
	KeyLabelSpeedLimitUpEnabled     = "label.speed_limit_up_enabled"
	KeyLabelDownloadQueueEnabled    = "label.download_queue_enabled"
	KeyLabelDownloadQueueSize       = "label.download_queue_size"
	KeyLabelSeedQueueEnabled        = "label.seed_queue_enabled"
	KeyLabelSeedQueueSize           = "label.seed_queue_size"
	KeyLabelQueueStalledEnabled     = "label.queue_stalled_enabled"
	KeyLabelQueueStalledMinutes     = "label.queue_stalled_minutes"
	KeyLabelTestPort                = "label.test_port"
	KeyLabelPortTestOpen            = "label.port_test_open"
	KeyLabelPortTestClosed          = "label.port_test_closed"
	KeyLabelPortTestTesting         = "label.port_test_testing"
	KeyLabelSaveServerSettings      = "label.save_server_settings"
	KeyLabelCacheIdleSection        = "label.cache_idle_section"
	KeyLabelPeerSection             = "label.peer_section"
	KeyLabelDiscoverySection        = "label.discovery_section"
	KeyLabelSpeedLimitsSection      = "label.speed_limits_section"
	KeyLabelQueuesSection           = "label.queues_section"
	KeyLabelRPCPath                 = "label.rpc_path"
	KeyLabelUseProxy                = "label.use_proxy"
	KeyLabelProxyHost               = "label.proxy_host"
	KeyLabelProxyPort               = "label.proxy_port"
	KeyLabelProxySocks5             = "label.proxy_socks5"
	KeyLabelProxyUser               = "label.proxy_user"
	KeyLabelProxyPassword           = "label.proxy_password"
	KeyLabelFontSize                = "label.font_size"
	KeyFontSizeSmall                = "font_size.small"
	KeyFontSizeNormal               = "font_size.normal"
	KeyFontSizeLarge                = "font_size.large"
	KeyFontSizeExtraLarge           = "font_size.extra_large"

	KeySortName      = "sort.name"
	KeySortID        = "sort.id"
	KeySortStatus    = "sort.status"
	KeySortProgress  = "sort.progress"
	KeySortDownSpeed = "sort.down_speed"
	KeySortUpSpeed   = "sort.up_speed"
	KeySortSize      = "sort.size"
	KeySortETA       = "sort.eta"

	KeyPriorityNormal = "priority.normal"
	KeyPriorityHigh   = "priority.high"
	KeyPriorityLow    = "priority.low"

	KeyPeerAddress  = "peer.address"
	KeyPeerPort     = "peer.port"
	KeyPeerClient   = "peer.client"
	KeyPeerProgress = "peer.progress"
	KeyPeerDown     = "peer.down"
	KeyPeerUp       = "peer.up"
	KeyPeerFlags    = "peer.flags"
	KeyPeerDU       = "peer.du"

	KeyFilePath       = "file.path"
	KeyFileSize       = "file.size"
	KeyFileDownloaded = "file.downloaded"
	KeyFileProgress   = "file.progress"
	KeyFilePriority   = "file.priority"
	KeyFileWanted     = "file.wanted"

	KeyTrackerAnnounce     = "tracker.announce"
	KeyTrackerTier         = "tracker.tier"
	KeyTrackerStatus       = "tracker.status"
	KeyTrackerSeeders      = "tracker.seeders"
	KeyTrackerLeechers     = "tracker.leechers"
	KeyTrackerLastResult   = "tracker.last_result"
	KeyTrackerNextAnnounce = "tracker.next_announce"

	KeyLabelGeneralTransfer = "label.general_transfer"
	KeyLabelGeneralTorrent  = "label.general_torrent"

	KeyLabelAddMagnetButton      = "label.add_magnet_button"
	KeyLabelAddPaused            = "label.add_paused"
	KeyLabelDownloadLocation     = "label.download_location"
	KeyLabelBrowseFolder         = "label.browse_folder"
	KeyLabelAddHistory           = "label.add_history"
	KeyLabelDeleteHistory        = "label.delete_history"
	KeyLabelAddServerDefault     = "label.add_server_default"
	KeyLabelAddPending           = "label.add_pending"
	KeyLabelAddDragDropHint      = "label.add_dragdrop_hint"
	KeyLabelAddEmpty             = "label.add_empty"
	KeyLabelAddSummary           = "label.add_summary"
	KeyLabelAddDeleteTorrentFile = "label.add_delete_torrent_file"
	KeyLabelNotifications        = "label.notifications"
	KeyLabelAutostart            = "label.autostart"
	KeyLabelHotkeyStartAll       = "label.hotkey_start_all"
	KeyLabelHotkeyStopAll        = "label.hotkey_stop_all"
	KeyLabelHotkeyRemoveAndData  = "label.hotkey_remove_and_data"
	KeyLabelHotkeySelectAll      = "label.hotkey_select_all"
	KeyLabelHotkeySettings       = "label.hotkey_settings"
	KeyLabelHotkeyResetDefaults  = "label.hotkey_reset_defaults"
	KeyLabelHotkeyPressKey       = "label.hotkey_press_key"
	KeyLabelHotkeyUnbound        = "label.hotkey_unbound"
	KeyLabelYes                  = "label.yes"
	KeyLabelNo                   = "label.no"
	KeyDialogAddDuplicate        = "dialog.add_duplicate"
	KeyLabelAddUpdateTrackers    = "label.add_update_trackers"

	KeyGenStatus             = "gen.status"
	KeyGenProgress           = "gen.progress"
	KeyGenDownSpeed          = "gen.down_speed"
	KeyGenUpSpeed            = "gen.up_speed"
	KeyGenETA                = "gen.eta"
	KeyGenETAIdle            = "gen.eta_idle"
	KeyGenPrimaryMimeType    = "gen.primary_mime_type"
	KeyGenRatio              = "gen.ratio"
	KeyGenDownloadLimit      = "gen.download_limit"
	KeyGenUploadLimit        = "gen.upload_limit"
	KeyGenPeersSending       = "gen.peers_sending"
	KeyGenPeersGetting       = "gen.peers_getting"
	KeyGenSeeders            = "gen.seeders"
	KeyGenLeechers           = "gen.leechers"
	KeyNA                   = "gen.na" // not applicable / unknown (e.g. no scrape)
	KeyGenNextAnnounce       = "gen.next_announce"
	KeyGenSecondsDownloading = "gen.seconds_downloading"
	KeyGenSecondsSeeding     = "gen.seconds_seeding"
	KeyGenName               = "gen.name"
	KeyGenID                 = "gen.id"
	KeyGenSize               = "gen.size"
	KeyGenSizeWhenDone       = "gen.size_when_done"
	KeyGenLeftUntilDone      = "gen.left_until_done"
	KeyGenDownloadDir        = "gen.download_dir"
	KeyGenAdded              = "gen.added"
	KeyGenDone               = "gen.done"
	KeyGenLastActivity       = "gen.last_activity"
	KeyGenPieces             = "gen.pieces"
	KeyGenHaveValid          = "gen.have_valid"
	KeyGenMaxConnectedPeers  = "gen.max_connected_peers"
	KeyGenDownloadedEver     = "gen.downloaded_ever"
	KeyGenUploadedEver       = "gen.uploaded_ever"
	KeyGenCorruptEver        = "gen.corrupt_ever"
	KeyGenError              = "gen.error"
	KeyGenAnnounceResponse   = "gen.announce_response"
	KeyGenLabels             = "gen.labels"
	KeyGenPrivate            = "gen.private"
	KeyGenPriority           = "gen.priority"
	KeyGenComment            = "gen.comment"
	KeyGenUnlimited          = "gen.unlimited"
	KeyYes                   = "yes"
	KeyNo                    = "no"

	KeyStartNow                  = "start_now"
	KeyReannounce                = "reannounce"
	KeyMoveToTop                 = "move_to_top"
	KeyMoveUp                    = "move_up"
	KeyMoveDown                  = "move_down"
	KeyMoveToBottom              = "move_to_bottom"
	KeyMoveTo                    = "move_to"
	KeyDialogMoveTo              = "dialog.move_to"
	KeyLabelMove                 = "label.move"
	KeyLabelMoveToLocation       = "label.move_to_location"
	KeyLabelMoveToHint           = "label.move_to_hint"
	KeyLabelGeneralSettings      = "label.general_settings"
	KeyLabelDownloadLimitKiB     = "label.download_limit_kib"
	KeyLabelDownloadLimitEnabled = "label.download_limit_enabled"
	KeyLabelUploadLimitKiB       = "label.upload_limit_kib"
	KeyLabelUploadLimitEnabled   = "label.upload_limit_enabled"
	KeyLabelSeedRatioLimitEdit   = "label.seed_ratio_limit_edit"
	KeyLabelSeedRatioMode        = "label.seed_ratio_mode"
	KeyLabelSeedIdleMode         = "label.seed_idle_mode"
	KeyLabelLimitModeSession     = "limit_mode.session"
	KeyLabelLimitModeGlobal      = "limit_mode.global"
	KeyLabelLimitModePerTorrent  = "limit_mode.per_torrent"
	KeyLabelPeerLimitEdit        = "label.peer_limit_edit"
	KeyLabelHonorsSessionLimits  = "label.honors_session_limits"
	KeyLabelSequentialDownload   = "label.sequential_download"
	KeyLabelGroup                = "label.group"
	KeyLabelLabelsEdit           = "label.labels_edit"
	// Short headings for the inline (label-left, field-right)
	// desktop layout: the long forms above keep their units and
	// sentinel notes for the stacked mobile layout, where the
	// entry placeholder carries the same hint on desktop.
	KeyLabelDownloadLimitShort   = "label.download_limit_short"
	KeyLabelUploadLimitShort     = "label.upload_limit_short"
	KeyLabelIdleSeedingShort     = "label.idle_seeding_short"
	KeyLabelPeerLimitShort       = "label.peer_limit_short"
	KeyLabelLabelsShort          = "label.labels_short"
	KeyLabelGroupDownLimitShort  = "label.group_down_limit_short"
	KeyLabelGroupUpLimitShort    = "label.group_up_limit_short"
)

var translations = map[string]map[string]string{
	LangEnglish: {
		KeyStart:                        "Start",
		KeyStop:                         "Stop",
		KeyVerify:                       "Verify",
		KeyRemove:                       "Remove",
		KeyAddTorrent:                   "Add Torrent…",
		KeyRefreshNow:                   "Refresh now",
		KeyConnectionSettings:           "Connection settings…",
		KeyColumns:                      "Columns…",
		KeyAppearance:                   "Appearance…",
		KeySettings:                     "Settings…",
		KeyAbout:                        "About",
		KeyShowWindow:                   "Show window",
		KeyQuit:                         "Quit",
		KeyFilterAll:                    "All",
		KeyFilterActive:                 "Active",
		KeyFilterDownloading:            "Downloading",
		KeyFilterCompleted:              "Completed",
		KeyFilterStopped:                "Stopped",
		KeyFilterError:                  "Error",
		KeyFilterChecking:               "Checking",
		KeyStatusStopped:                "stopped",
		KeyStatusCheckWait:              "check_wait",
		KeyStatusChecking:               "checking",
		KeyStatusDownloadWait:           "download_wait",
		KeyStatusDownloading:            "downloading",
		KeyStatusSeedingWait:            "seeding_wait",
		KeyStatusSeeding:                "seeding",
		KeyStatusError:                  "error",
		KeyStatusUnknown:                "unknown",
		KeyDialogConnectionSettings:     "Connection settings",
		KeyDialogAddTorrent:             "Add Torrent",
		KeyDialogRemoveConfirm:          "Remove torrent",
		KeyDialogVerifyConfirm:          "Verify torrent",
		KeyDialogColumns:                "Columns",
		KeyDialogAppearance:             "Application settings",
		KeyDialogHotkeys:                "Hotkeys",
		KeyDialogAbout:                  "About",
		KeyStatusConnected:              "Connected — %d torrents (%d new, %d updated, %d removed)",
		KeyStatusConnectedServer:        "Connected — %s (rpc %d) — Down %s Up %s",
		KeyStatusDisconnected:           "Disconnected: %v",
		KeyTabGeneral:                   "General",
		KeyTabSettings:                  "Torrent settings",
		KeyTabPeers:                     "Peers",
		KeyTabFiles:                     "Files",
		KeyTabTrackers:                  "Trackers",
		KeyLabelSort:                    "Sort",
		KeyLabelFilter:                  "Filter",
		KeyLabelStatus:                  "Status",
		KeyLabelLocation:                "Location",
		KeyLabelSearchPlaceholder:       "Search by name…",
		KeyLabelRefreshDetails:          "Refresh details",
		KeyLabelDescending:              "Descending",
		KeyLabelLanguage:                "Language",
		KeyLabelLanguageRestartNote:     "Language change takes effect on next start.",
		KeyLabelDownloadComplete:        "Download complete",
		KeyLabelNoTorrentSelected:       "No torrent selected.",
		KeyLabelNoTorrentSelectedError:  "no torrent selected",
		KeyLabelDeleteLocalData:         "Delete local data",
		KeyLabelCancel:                  "Cancel",
		KeyLabelSave:                    "Save",
		KeyLabelOK:                      "OK",
		KeyLabelBack:                    "Back",
		KeyLabelPriority:                "Priority",
		KeyLabelTheme:                   "Theme",
		KeyLabelDark:                    "Dark",
		KeyLabelLight:                   "Light",
		KeyLabelRPCURL:                  "RPC URL",
		KeyLabelUsername:                "Username",
		KeyLabelPassword:                "Password",
		KeyLabelRefreshInterval:         "Refresh interval (seconds)",
		KeyLabelAllLocations:            "All locations",
		KeyLabelLocationsTree:           "Locations as a tree",
		KeyLabelUnknownLocation:         "Unknown",
		KeyLabelAllGroups:                "All groups",
		KeyLabelNoGroup:                  "No group",
		KeyLabelGroups:                   "Groups",
		KeyLabelGroupName:                "New group name",
		KeyLabelCreate:                   "Create",
		KeyLabelGroupDownLimit:           "Group download limit (KiB/s, -1 = unset)",
		KeyLabelGroupUpLimit:             "Group upload limit (KiB/s, -1 = unset)",
		KeyLabelAddByMagnet:             "Add by magnet URL or by .torrent file (magnet takes precedence if both are set).",
		KeyLabelChooseTorrentFile:       "Choose .torrent file…",
		KeyLabelNoFileSelected:          "No .torrent file selected.",
		KeyLabelAddMagnetPlaceholder:    "magnet:?xt=urn:btih:…",
		KeyLabelEnterMagnetOrFile:       "enter a magnet URL or choose a .torrent file",
		KeyLabelRemoveConfirmText:       "This removes the torrent from the daemon. Uncheck to keep the local files.",
		KeyLabelVerifyConfirmText:       "This re-checks the torrent's data on the daemon.",
		KeyLabelStarting:                "Starting…",
		KeyLabelFilesToggleHint:         "Select a file, then toggle its wanted flag:",
		KeyLabelFilesToggleButton:       "Toggle wanted (selected file)",
		KeyLabelAboutText:               "Transmission Remote GUI (Fyne) %s — Go + Fyne rewrite of Transmission Remote GUI 5.18.0.",
		KeyLabelAboutOriginal:          "Original Transmission Remote GUI:",
		KeyLabelAboutThisProject:       "This (Fyne) version:",
		KeyColName:                      "Name",
		KeyColStatus:                    "Status",
		KeyColProgress:                  "Progress",
		KeyColDown:                      "Down",
		KeyColUp:                        "Up",
		KeyColETA:                       "ETA",
		KeyColSize:                      "Size",
		KeyColSeedsPeers:                "Seeds/Peers",
		KeyColAdded:                     "Added",
		KeyColDone:                      "Done",
		KeyColLastActivity:              "Last activity",
		KeyColRatio:                     "Ratio",
		KeyColDownloaded:                "Downloaded",
		KeyColUploaded:                  "Uploaded",
		KeyColQueue:                     "Queue",
		KeyColPriority:                  "Priority",
		KeyColPrivate:                   "Private",
		KeyColLabels:                    "Labels",
		KeyColDownloadDir:               "Download dir",
		KeyColPeers:                     "Peers",
		KeyColError:                     "Error",
		KeyLabelColumnWidthsHint:        "Column widths are in pixels (60–600).",
		KeyLabelColumnVisibilityHint:    "Toggle visible columns. Resize columns by dragging the header grip; click a header to sort.",
		KeyServerSettings:               "Server settings…",
		KeyPathMappings:                 "Path mappings…",
		KeyDialogServerSettings:         "Server settings",
		KeyDialogPathMappings:           "Path mappings",
		KeyLabelProfile:                 "Profile",
		KeyLabelProfileName:             "Profile name",
		KeyLabelHost:                    "Host",
		KeyLabelPort:                    "Port",
		KeyLabelScheme:                  "Scheme",
		KeyLabelConnectionTimeout:       "Connection timeout (seconds)",
		KeyLabelAddProfile:              "Add",
		KeyLabelEditProfile:             "Edit",
		KeyLabelDeleteProfile:           "Delete",
		KeyLabelDownloadDir:             "Download dir",
		KeyLabelFreeSpace:               "Free space",
		KeyLabelServerVersion:           "Server version",
		KeyLabelRPCVersion:              "RPC version",
		KeyLabelSetDownloadDir:          "Set download-dir",
		KeyLabelOpenFolder:              "Open folder",
		KeyLabelOpenFile:                "Open file",
		KeyLabelNoPathMapping:           "No path mapping for %s",
		KeyLabelPathNotFound:            "Path does not exist: %s",
		KeyLabelPathMappingRemote:       "Remote",
		KeyLabelPathMappingLocal:        "Local",
		KeyLabelAddMapping:              "Add mapping",
		KeyLabelRemoveMapping:           "Remove",
		KeyLabelClose:                   "Close",
		KeyLabelOpen:                    "Open",
		KeyLabelCopy:                    "Copy",
		KeyLabelRowHeight:               "Row height",
		KeyRowHeightVeryCompact:         "very compact",
		KeyRowHeightCompact:             "compact",
		KeyRowHeightNormal:              "normal",
		KeyRowHeightLarge:               "large",
		KeyRowHeightExtraLarge:          "extra large",
		KeyLabelFilters:                 "Filters",
		KeyColIcon:                      "Status",
		KeyFileName:                     "Name",
		KeyLabelFreeSpaceUnavailable:    "Free space: unavailable",
		KeyLabelSeedRatioLimit:          "Seed ratio limit",
		KeyLabelSeedRatioLimited:        "Seed ratio limited",
		KeyLabelSetSeedRatio:            "Set seed ratio",
		KeyLabelCacheSizeMB:             "Cache size (MB)",
		KeyLabelIdleSeedingLimit:        "Idle seeding limit (minutes)",
		KeyLabelIdleSeedingLimitEnabled: "Idle seeding limit enabled",
		KeyLabelPeerPort:                "Peer port",
		KeyLabelPortForwardingEnabled:   "Port forwarding enabled",
		KeyLabelEncryption:              "Encryption",
		KeyLabelPeerLimitGlobal:         "Peer limit (global)",
		KeyLabelPexEnabled:              "PEX enabled",
		KeyLabelDHTEnabled:              "DHT enabled",
		KeyLabelLPDEnabled:              "LPD enabled",
		KeyLabelUTPEnabled:              "uTP enabled",
		KeyLabelSpeedLimitDown:          "Speed limit down (KiB/s)",
		KeyLabelSpeedLimitDownEnabled:   "Speed limit down enabled",
		KeyLabelSpeedLimitUp:            "Speed limit up (KiB/s)",
		KeyLabelSpeedLimitUpEnabled:     "Speed limit up enabled",
		KeyLabelDownloadQueueEnabled:    "Download queue enabled",
		KeyLabelDownloadQueueSize:       "Download queue size",
		KeyLabelSeedQueueEnabled:        "Seed queue enabled",
		KeyLabelSeedQueueSize:           "Seed queue size",
		KeyLabelQueueStalledEnabled:     "Stalled queue enabled",
		KeyLabelQueueStalledMinutes:     "Stalled queue minutes",
		KeyLabelTestPort:                "Test port",
		KeyLabelPortTestOpen:            "Port is open",
		KeyLabelPortTestClosed:          "Port is closed",
		KeyLabelPortTestTesting:         "Testing port… — request sent",
		KeyLabelSaveServerSettings:      "Save server settings",
		KeyLabelCacheIdleSection:        "Cache and idle seeding",
		KeyLabelPeerSection:             "Peer port and forwarding",
		KeyLabelDiscoverySection:        "Peer limits and discovery",
		KeyLabelSpeedLimitsSection:      "Speed limits",
		KeyLabelQueuesSection:           "Queues",
		KeyLabelRPCPath:                 "RPC path",
		KeyLabelUseProxy:                "Use proxy",
		KeyLabelProxyHost:               "Proxy host",
		KeyLabelProxyPort:               "Proxy port",
		KeyLabelProxySocks5:             "SOCKS5 proxy",
		KeyLabelProxyUser:               "Proxy username",
		KeyLabelProxyPassword:           "Proxy password",
		KeyLabelFontSize:                "Font size",
		KeyFontSizeSmall:                "small",
		KeyFontSizeNormal:               "normal",
		KeyFontSizeLarge:                "large",
		KeyFontSizeExtraLarge:           "extra large",
		KeySortName:                     "Name",
		KeySortID:                       "ID",
		KeySortStatus:                   "Status",
		KeySortProgress:                 "Progress",
		KeySortDownSpeed:                "Down speed",
		KeySortUpSpeed:                  "Up speed",
		KeySortSize:                     "Size",
		KeySortETA:                      "ETA",
		KeyPriorityNormal:               "Normal",
		KeyPriorityHigh:                 "High",
		KeyPriorityLow:                  "Low",
		KeyPeerAddress:                  "Address",
		KeyPeerPort:                     "Port",
		KeyPeerClient:                   "Client",
		KeyPeerProgress:                 "Progress",
		KeyPeerDown:                     "Down",
		KeyPeerUp:                       "Up",
		KeyPeerFlags:                    "Flags",
		KeyPeerDU:                       "D/U",
		KeyFilePath:                     "Path",
		KeyFileSize:                     "Size",
		KeyFileDownloaded:               "Downloaded",
		KeyFileProgress:                 "Progress",
		KeyFilePriority:                 "Priority",
		KeyFileWanted:                   "Wanted",
		KeyTrackerAnnounce:              "Announce URL",
		KeyTrackerTier:                  "Tier",
		KeyTrackerStatus:                "Status",
		KeyTrackerSeeders:               "Seeders",
		KeyTrackerLeechers:              "Leechers",
		KeyTrackerLastResult:            "Last result",
		KeyTrackerNextAnnounce:          "Next announce",
		KeyLabelAddMagnetButton:         "Add magnet",
		KeyLabelAddPaused:               "Add paused",
		KeyLabelDownloadLocation:        "Download location",
		KeyLabelBrowseFolder:            "Browse folder…",
		KeyLabelAddHistory:              "Recent locations",
		KeyLabelDeleteHistory:           "Delete",
		KeyLabelAddServerDefault:        "Leave empty to use the server's default download folder.",
		KeyLabelAddPending:              "Pending torrents",
		KeyLabelAddDragDropHint:         "Drag & drop .torrent files into the window, or add them below. All choices apply to every torrent in the list.",
		KeyLabelAddEmpty:                "No torrents yet — add a .torrent file or a magnet link.",
		KeyLabelAddSummary:              "Added %d of %d torrents",
		KeyLabelAddDeleteTorrentFile:    "Delete .torrent file after successful addition",
		KeyLabelNotifications:           "Show download completion notifications",
		KeyLabelAutostart:               "Start with system (hidden, in tray)",
		KeyLabelHotkeyStartAll:          "Start all torrents",
		KeyLabelHotkeyStopAll:           "Stop all torrents",
		KeyLabelHotkeyRemoveAndData:     "Remove torrent and data",
		KeyLabelHotkeySelectAll:         "Select all",
		KeyLabelHotkeySettings:          "Settings",
		KeyLabelHotkeyResetDefaults:     "Reset to defaults",
		KeyLabelHotkeyPressKey:          "Press a key… (Esc = cancel)",
		KeyLabelHotkeyUnbound:           "Not set",
		KeyLabelYes:                     "Yes",
		KeyLabelNo:                      "No",
		KeyDialogAddDuplicate:           "Already existing torrents",
		KeyLabelAddUpdateTrackers:       "Update trackers for these torrents?",
		KeyLabelGeneralTransfer:         "Transfer",
		KeyLabelGeneralTorrent:          "Torrent",
		KeyGenStatus:                    "Status",
		KeyGenProgress:                  "Progress",
		KeyGenDownSpeed:                 "Down speed",
		KeyGenUpSpeed:                   "Up speed",
		KeyGenETA:                       "ETA",
		KeyGenETAIdle:                   "Idle ETA",
		KeyGenPrimaryMimeType:           "Primary MIME type",
		KeyGenRatio:                     "Ratio",
		KeyGenDownloadLimit:             "Download limit",
		KeyGenUploadLimit:               "Upload limit",
		KeyGenPeersSending:              "Peers sending to us",
		KeyGenPeersGetting:              "Peers getting from us",
		KeyGenSeeders:                   "Seeders",
		KeyGenLeechers:                  "Leechers",
		KeyNA:                           "N/A",
		KeyGenNextAnnounce:              "Next announce",
		KeyGenSecondsDownloading:        "Seconds downloading",
		KeyGenSecondsSeeding:            "Seconds seeding",
		KeyGenName:                      "Name",
		KeyGenID:                        "ID",
		KeyGenSize:                      "Size",
		KeyGenSizeWhenDone:              "Size when done",
		KeyGenLeftUntilDone:             "Left until done",
		KeyGenDownloadDir:               "Download dir",
		KeyGenAdded:                     "Added",
		KeyGenDone:                      "Done",
		KeyGenLastActivity:              "Last activity",
		KeyGenPieces:                    "Pieces",
		KeyGenHaveValid:                 "Have valid",
		KeyGenMaxConnectedPeers:         "Max connected peers",
		KeyGenDownloadedEver:            "Downloaded ever",
		KeyGenUploadedEver:              "Uploaded ever",
		KeyGenCorruptEver:               "Corrupt ever",
		KeyGenError:                     "Error",
		KeyGenAnnounceResponse:          "Announce response",
		KeyGenLabels:                    "Labels",
		KeyGenPrivate:                   "Private",
		KeyGenPriority:                  "Bandwidth priority",
		KeyGenComment:                   "Comment",
		KeyGenUnlimited:                 "Unlimited",
		KeyYes:                          "yes",
		KeyNo:                           "no",
		KeyStartNow:                     "Start now",
		KeyReannounce:                   "Reannounce",
		KeyMoveToTop:                    "Move to top",
		KeyMoveUp:                       "Move up",
		KeyMoveDown:                     "Move down",
		KeyMoveToBottom:                 "Move to bottom",
		KeyMoveTo:                       "Move to…",
		KeyDialogMoveTo:                 "Move to",
		KeyLabelMove:                    "Move",
		KeyLabelMoveToLocation:          "Location (server path)",
		KeyLabelMoveToHint:              "The daemon usually runs on another PC, so enter the full server-side path.",
		KeyLabelGeneralSettings:         "Per-torrent settings",
		KeyLabelDownloadLimitKiB:        "Download limit (KiB/s, 0 = unlimited)",
		KeyLabelDownloadLimitEnabled:    "Download limit enabled",
		KeyLabelUploadLimitKiB:          "Upload limit (KiB/s, 0 = unlimited)",
		KeyLabelUploadLimitEnabled:      "Upload limit enabled",
		KeyLabelSeedRatioLimitEdit:      "Seed ratio limit (-1 = unlimited)",
		KeyLabelSeedRatioMode:           "Seed ratio mode",
		KeyLabelSeedIdleMode:            "Idle seeding mode",
		KeyLabelLimitModeSession:        "Session",
		KeyLabelLimitModeGlobal:         "Global",
		KeyLabelLimitModePerTorrent:     "Per-torrent",
		KeyLabelPeerLimitEdit:           "Peer limit (-1 = session default)",
		KeyLabelHonorsSessionLimits:     "Honors session limits",
		KeyLabelSequentialDownload:      "Sequential download",
		KeyLabelGroup:                   "Group",
		KeyLabelLabelsEdit:              "Labels (comma-separated)",
		KeyLabelDownloadLimitShort:      "Download limit",
		KeyLabelUploadLimitShort:        "Upload limit",
		KeyLabelIdleSeedingShort:        "Idle seeding limit",
		KeyLabelPeerLimitShort:          "Peer limit",
		KeyLabelLabelsShort:             "Labels",
		KeyLabelGroupDownLimitShort:     "Group download limit",
		KeyLabelGroupUpLimitShort:       "Group upload limit",
	},
	LangRussian: {
		KeyStart:                        "Старт",
		KeyStop:                         "Останов",
		KeyVerify:                       "Проверка",
		KeyRemove:                       "Удалить",
		KeyAddTorrent:                   "Добавить торрент…",
		KeyRefreshNow:                   "Обновить сейчас",
		KeyConnectionSettings:           "Настройки соединения…",
		KeyColumns:                      "Колонки…",
		KeyAppearance:                   "Внешний вид…",
		KeySettings:                     "Настройки…",
		KeyAbout:                        "О программе",
		KeyShowWindow:                   "Показать окно",
		KeyQuit:                         "Выход",
		KeyFilterAll:                    "Все",
		KeyFilterActive:                 "Активные",
		KeyFilterDownloading:            "Загружаются",
		KeyFilterCompleted:              "Завершённые",
		KeyFilterStopped:                "Остановленные",
		KeyFilterError:                  "Ошибки",
		KeyFilterChecking:               "Проверка",
		KeyStatusStopped:                "остановлен",
		KeyStatusCheckWait:              "ожидание проверки",
		KeyStatusChecking:               "проверка",
		KeyStatusDownloadWait:           "ожидание загрузки",
		KeyStatusDownloading:            "загрузка",
		KeyStatusSeedingWait:            "ожидание раздачи",
		KeyStatusSeeding:                "раздача",
		KeyStatusError:                  "ошибка",
		KeyStatusUnknown:                "неизвестно",
		KeyDialogConnectionSettings:     "Настройки соединения",
		KeyDialogAddTorrent:             "Добавить торрент",
		KeyDialogRemoveConfirm:          "Удалить торрент",
		KeyDialogVerifyConfirm:          "Проверить торрент",
		KeyDialogColumns:                "Колонки",
		KeyDialogAppearance:             "Настройки приложения",
		KeyDialogHotkeys:                "Горячие клавиши",
		KeyDialogAbout:                  "О программе",
		KeyStatusConnected:              "Подключено — %d торрентов (%d новых, %d обновлённых, %d удалённых)",
		KeyStatusConnectedServer:        "Подключено — %s (rpc %d) — Загрузка %s Раздача %s",
		KeyStatusDisconnected:           "Отключено: %v",
		KeyTabGeneral:                   "Общее",
		KeyTabSettings:                  "Настройки торрента",
		KeyTabPeers:                     "Пиры",
		KeyTabFiles:                     "Файлы",
		KeyTabTrackers:                  "Трекеры",
		KeyLabelSort:                    "Сортировка",
		KeyLabelFilter:                  "Фильтр",
		KeyLabelStatus:                  "Статус",
		KeyLabelLocation:                "Расположение",
		KeyLabelSearchPlaceholder:       "Поиск по имени…",
		KeyLabelRefreshDetails:          "Обновить детали",
		KeyLabelDescending:              "По убыванию",
		KeyLabelLanguage:                "Язык",
		KeyLabelLanguageRestartNote:     "Изменение языка вступит в силу после перезапуска.",
		KeyLabelDownloadComplete:        "Загрузка завершена",
		KeyLabelNoTorrentSelected:       "Торрент не выбран.",
		KeyLabelNoTorrentSelectedError:  "торрент не выбран",
		KeyLabelDeleteLocalData:         "Удалить локальные данные",
		KeyLabelCancel:                  "Отмена",
		KeyLabelSave:                    "Сохранить",
		KeyLabelOK:                      "OK",
		KeyLabelBack:                    "Назад",
		KeyLabelPriority:                "Приоритет",
		KeyLabelTheme:                   "Тема",
		KeyLabelDark:                    "Тёмная",
		KeyLabelLight:                   "Светлая",
		KeyLabelRPCURL:                  "URL RPC",
		KeyLabelUsername:                "Имя пользователя",
		KeyLabelPassword:                "Пароль",
		KeyLabelRefreshInterval:         "Интервал обновления (секунды)",
		KeyLabelAllLocations:            "Все расположения",
		KeyLabelLocationsTree:           "Расположения в виде дерева",
		KeyLabelUnknownLocation:         "Неизвестно",
		KeyLabelAllGroups:                "Все группы",
		KeyLabelNoGroup:                  "Без группы",
		KeyLabelGroups:                   "Группы",
		KeyLabelGroupName:                "Имя новой группы",
		KeyLabelCreate:                   "Создать",
		KeyLabelGroupDownLimit:           "Лимит загрузки группы (КиБ/с, -1 = без лимита)",
		KeyLabelGroupUpLimit:             "Лимит отдачи группы (КиБ/с, -1 = без лимита)",
		KeyLabelAddByMagnet:             "Добавление по magnet-URL или по файлу .torrent (magnet имеет приоритет, если заданы оба).",
		KeyLabelChooseTorrentFile:       "Выбрать файл .torrent…",
		KeyLabelNoFileSelected:          "Файл .torrent не выбран.",
		KeyLabelAddMagnetPlaceholder:    "magnet:?xt=urn:btih:…",
		KeyLabelEnterMagnetOrFile:       "укажите magnet URL или выберите файл .torrent",
		KeyLabelRemoveConfirmText:       "Торрент будет удалён из демона. Снимите отметку, чтобы сохранить локальные файлы.",
		KeyLabelVerifyConfirmText:       "Данные торрента будут перепроверены на демоне.",
		KeyLabelStarting:                "Запуск…",
		KeyLabelFilesToggleHint:         "Выберите файл, затем переключите флаг желаемого:",
		KeyLabelFilesToggleButton:       "Переключить желаемый (выбранный файл)",
		KeyLabelAboutText:               "Transmission Remote GUI (Fyne) %s — переписанная на Go + Fyne версия Transmission Remote GUI 5.18.0.",
		KeyLabelAboutOriginal:          "Оригинальный Transmission Remote GUI:",
		KeyLabelAboutThisProject:       "Эта (Fyne) версия:",
		KeyColName:                      "Имя",
		KeyColStatus:                    "Статус",
		KeyColProgress:                  "Прогресс",
		KeyColDown:                      "Загрузка",
		KeyColUp:                        "Раздача",
		KeyColETA:                       "ETA",
		KeyColSize:                      "Размер",
		KeyColSeedsPeers:                "Сиды/Пиры",
		KeyColAdded:                     "Добавлено",
		KeyColDone:                      "Завершено",
		KeyColLastActivity:              "Последняя активность",
		KeyColRatio:                     "Коэффициент",
		KeyColDownloaded:                "Скачано",
		KeyColUploaded:                  "Отдано",
		KeyColQueue:                     "Очередь",
		KeyColPriority:                  "Приоритет",
		KeyColPrivate:                   "Приватный",
		KeyColLabels:                    "Метки",
		KeyColDownloadDir:               "Директория загрузки",
		KeyColPeers:                     "Пиры",
		KeyColError:                     "Ошибка",
		KeyLabelColumnWidthsHint:        "Ширина колонок в пикселях (60–600).",
		KeyLabelColumnVisibilityHint:    "Отметьте видимые колонки. Изменяйте ширину перетаскиванием заголовка; клик по заголовку сортирует.",
		KeyServerSettings:               "Настройки сервера…",
		KeyPathMappings:                 "Маппинг путей…",
		KeyDialogServerSettings:         "Настройки сервера",
		KeyDialogPathMappings:           "Маппинг путей",
		KeyLabelProfile:                 "Профиль",
		KeyLabelProfileName:             "Имя профиля",
		KeyLabelHost:                    "Хост",
		KeyLabelPort:                    "Порт",
		KeyLabelScheme:                  "Схема",
		KeyLabelConnectionTimeout:       "Таймаут соединения (секунды)",
		KeyLabelAddProfile:              "Добавить",
		KeyLabelEditProfile:             "Изменить",
		KeyLabelDeleteProfile:           "Удалить",
		KeyLabelDownloadDir:             "Директория загрузки",
		KeyLabelFreeSpace:               "Свободное место",
		KeyLabelServerVersion:           "Версия сервера",
		KeyLabelRPCVersion:              "Версия RPC",
		KeyLabelSetDownloadDir:          "Установить download-dir",
		KeyLabelOpenFolder:              "Открыть папку",
		KeyLabelOpenFile:                "Открыть файл",
		KeyLabelNoPathMapping:           "Нет маппинга пути для %s",
		KeyLabelPathNotFound:            "Путь не существует: %s",
		KeyLabelPathMappingRemote:       "Удалённый",
		KeyLabelPathMappingLocal:        "Локальный",
		KeyLabelAddMapping:              "Добавить маппинг",
		KeyLabelRemoveMapping:           "Удалить",
		KeyLabelClose:                   "Закрыть",
		KeyLabelOpen:                    "Открыть",
		KeyLabelCopy:                    "Копировать",
		KeyLabelRowHeight:               "Высота строки",
		KeyRowHeightVeryCompact:         "очень компактная",
		KeyRowHeightCompact:             "компактная",
		KeyRowHeightNormal:              "обычная",
		KeyRowHeightLarge:               "большая",
		KeyRowHeightExtraLarge:          "очень большая",
		KeyLabelFilters:                 "Фильтры",
		KeyColIcon:                      "Статус",
		KeyFileName:                     "Имя",
		KeyLabelFreeSpaceUnavailable:    "Свободное место: недоступно",
		KeyLabelSeedRatioLimit:          "Лимит коэффициента раздачи",
		KeyLabelSeedRatioLimited:        "Ограничивать коэффициент раздачи",
		KeyLabelSetSeedRatio:            "Установить коэффициент",
		KeyLabelCacheSizeMB:             "Размер кэша (МБ)",
		KeyLabelIdleSeedingLimit:        "Лимит бездействия при раздаче (минуты)",
		KeyLabelIdleSeedingLimitEnabled: "Лимит бездействия при раздаче включён",
		KeyLabelPeerPort:                "Порт пира",
		KeyLabelPortForwardingEnabled:   "Проброс порта включён",
		KeyLabelEncryption:              "Шифрование",
		KeyLabelPeerLimitGlobal:         "Глобальный лимит пиров",
		KeyLabelPexEnabled:              "PEX включён",
		KeyLabelDHTEnabled:              "DHT включён",
		KeyLabelLPDEnabled:              "LPD включён",
		KeyLabelUTPEnabled:              "uTP включён",
		KeyLabelSpeedLimitDown:          "Лимит скорости загрузки (КиБ/с)",
		KeyLabelSpeedLimitDownEnabled:   "Лимит скорости загрузки включён",
		KeyLabelSpeedLimitUp:            "Лимит скорости отдачи (КиБ/с)",
		KeyLabelSpeedLimitUpEnabled:     "Лимит скорости отдачи включён",
		KeyLabelDownloadQueueEnabled:    "Очередь загрузки включена",
		KeyLabelDownloadQueueSize:       "Размер очереди загрузки",
		KeyLabelSeedQueueEnabled:        "Очередь раздачи включена",
		KeyLabelSeedQueueSize:           "Размер очереди раздачи",
		KeyLabelQueueStalledEnabled:     "Очередь зависших включена",
		KeyLabelQueueStalledMinutes:     "Минуты для зависшей очереди",
		KeyLabelTestPort:                "Тест порта",
		KeyLabelPortTestOpen:            "Порт открыт",
		KeyLabelPortTestClosed:          "Порт закрыт",
		KeyLabelPortTestTesting:         "Тестирование порта… — запрос отправлен",
		KeyLabelSaveServerSettings:      "Сохранить настройки сервера",
		KeyLabelCacheIdleSection:        "Кэш и бездействие при раздаче",
		KeyLabelPeerSection:             "Порт пира и проброс",
		KeyLabelDiscoverySection:        "Лимиты пиров и обнаружение",
		KeyLabelSpeedLimitsSection:      "Лимиты скорости",
		KeyLabelQueuesSection:           "Очереди",
		KeyLabelRPCPath:                 "Путь RPC",
		KeyLabelUseProxy:                "Использовать прокси",
		KeyLabelProxyHost:               "Хост прокси",
		KeyLabelProxyPort:               "Порт прокси",
		KeyLabelProxySocks5:             "Прокси SOCKS5",
		KeyLabelProxyUser:               "Имя пользователя прокси",
		KeyLabelProxyPassword:           "Пароль прокси",
		KeyLabelFontSize:                "Размер шрифта",
		KeyFontSizeSmall:                "маленький",
		KeyFontSizeNormal:               "обычный",
		KeyFontSizeLarge:                "большой",
		KeyFontSizeExtraLarge:           "очень большой",
		KeySortName:                     "Имя",
		KeySortID:                       "ID",
		KeySortStatus:                   "Статус",
		KeySortProgress:                 "Прогресс",
		KeySortDownSpeed:                "Скорость загрузки",
		KeySortUpSpeed:                  "Скорость отдачи",
		KeySortSize:                     "Размер",
		KeySortETA:                      "ETA",
		KeyPriorityNormal:               "Обычный",
		KeyPriorityHigh:                 "Высокий",
		KeyPriorityLow:                  "Низкий",
		KeyPeerAddress:                  "Адрес",
		KeyPeerPort:                     "Порт",
		KeyPeerClient:                   "Клиент",
		KeyPeerProgress:                 "Прогресс",
		KeyPeerDown:                     "Загрузка",
		KeyPeerUp:                       "Отдача",
		KeyPeerFlags:                    "Флаги",
		KeyPeerDU:                       "D/U",
		KeyFilePath:                     "Путь",
		KeyFileSize:                     "Размер",
		KeyFileDownloaded:               "Скачано",
		KeyFileProgress:                 "Прогресс",
		KeyFilePriority:                 "Приоритет",
		KeyFileWanted:                   "Желаемый",
		KeyTrackerAnnounce:              "URL трекера",
		KeyTrackerTier:                  "Уровень",
		KeyTrackerStatus:                "Статус",
		KeyTrackerSeeders:               "Сиды",
		KeyTrackerLeechers:              "Личеры",
		KeyTrackerLastResult:            "Последний результат",
		KeyTrackerNextAnnounce:          "Следующее объявление",
		KeyLabelAddMagnetButton:         "Добавить magnet",
		KeyLabelAddPaused:               "Добавить на паузе",
		KeyLabelDownloadLocation:        "Место скачивания",
		KeyLabelBrowseFolder:            "Выбрать папку…",
		KeyLabelAddHistory:              "Недавние места",
		KeyLabelDeleteHistory:           "Удалить",
		KeyLabelAddServerDefault:        "Оставьте пустым, чтобы использовать стандартную папку скачивания сервера.",
		KeyLabelAddPending:              "Ожидающие торренты",
		KeyLabelAddDragDropHint:         "Перетащите файлы .torrent в окно или добавьте их ниже. Все выборы применяются к каждому торренту в списке.",
		KeyLabelAddEmpty:                "Пока нет торрентов — добавьте файл .torrent или magnet-ссылку.",
		KeyLabelAddSummary:              "Добавлено %d из %d торрентов",
		KeyLabelAddDeleteTorrentFile:    "Удалять .torrent файл после успешного добавления",
		KeyLabelNotifications:           "Показывать уведомления о завершении загрузки",
		KeyLabelAutostart:               "Запускаться при старте системы (свёрнуто, в трее)",
		KeyLabelHotkeyStartAll:          "Запустить все торренты",
		KeyLabelHotkeyStopAll:           "Остановить все торренты",
		KeyLabelHotkeyRemoveAndData:     "Удалить торрент и данные",
		KeyLabelHotkeySelectAll:         "Выбрать все",
		KeyLabelHotkeySettings:          "Настройки",
		KeyLabelHotkeyResetDefaults:     "Сбросить к значениям по умолчанию",
		KeyLabelHotkeyPressKey:          "Нажмите клавишу… (Esc = отмена)",
		KeyLabelHotkeyUnbound:           "Не задана",
		KeyLabelYes:                     "Да",
		KeyLabelNo:                      "Нет",
		KeyDialogAddDuplicate:           "Торренты уже существуют",
		KeyLabelAddUpdateTrackers:       "Обновить трекеры для этих торрентов?",
		KeyLabelGeneralTransfer:         "Передача",
		KeyLabelGeneralTorrent:          "Торрент",
		KeyGenStatus:                    "Статус",
		KeyGenProgress:                  "Прогресс",
		KeyGenDownSpeed:                 "Скорость загрузки",
		KeyGenUpSpeed:                   "Скорость отдачи",
		KeyGenETA:                       "ETA",
		KeyGenETAIdle:                   "ETA бездействия",
		KeyGenPrimaryMimeType:           "Основной MIME-тип",
		KeyGenRatio:                     "Коэффициент",
		KeyGenDownloadLimit:             "Лимит загрузки",
		KeyGenUploadLimit:               "Лимит отдачи",
		KeyGenPeersSending:              "Пиры, отправляющие нам",
		KeyGenPeersGetting:              "Пиры, получающие от нас",
		KeyGenSeeders:                   "Сиды",
		KeyGenLeechers:                  "Личеры",
		KeyNA:                           "Н/д",
		KeyGenNextAnnounce:              "Следующее объявление",
		KeyGenSecondsDownloading:        "Секунд загрузки",
		KeyGenSecondsSeeding:            "Секунд раздачи",
		KeyGenName:                      "Имя",
		KeyGenID:                        "ID",
		KeyGenSize:                      "Размер",
		KeyGenSizeWhenDone:              "Размер при завершении",
		KeyGenLeftUntilDone:             "Осталось до завершения",
		KeyGenDownloadDir:               "Директория загрузки",
		KeyGenAdded:                     "Добавлено",
		KeyGenDone:                      "Завершено",
		KeyGenLastActivity:              "Последняя активность",
		KeyGenPieces:                    "Кусочки",
		KeyGenHaveValid:                 "Имеется валидных",
		KeyGenMaxConnectedPeers:         "Макс. подключённых пиров",
		KeyGenDownloadedEver:            "Скачано всего",
		KeyGenUploadedEver:              "Отдано всего",
		KeyGenCorruptEver:               "Повреждено всего",
		KeyGenError:                     "Ошибка",
		KeyGenAnnounceResponse:          "Ответ объявления",
		KeyGenLabels:                    "Метки",
		KeyGenPrivate:                   "Приватный",
		KeyGenPriority:                  "Приоритет пропускной способности",
		KeyGenComment:                   "Комментарий",
		KeyGenUnlimited:                 "Без лимита",
		KeyYes:                          "да",
		KeyNo:                           "нет",
		KeyStartNow:                     "Старт сейчас",
		KeyReannounce:                   "Объявить заново",
		KeyMoveToTop:                    "В начало очереди",
		KeyMoveUp:                       "Выше в очереди",
		KeyMoveDown:                     "Ниже в очереди",
		KeyMoveToBottom:                 "В конец очереди",
		KeyMoveTo:                       "Переместить в…",
		KeyDialogMoveTo:                 "Переместить в",
		KeyLabelMove:                    "Переместить",
		KeyLabelMoveToLocation:          "Расположение (путь на сервере)",
		KeyLabelMoveToHint:              "Демон обычно работает на другом ПК — укажите полный путь на сервере.",
		KeyLabelGeneralSettings:         "Настройки торрента",
		KeyLabelDownloadLimitKiB:        "Лимит загрузки (КиБ/с, 0 = без лимита)",
		KeyLabelDownloadLimitEnabled:    "Лимит загрузки включён",
		KeyLabelUploadLimitKiB:          "Лимит отдачи (КиБ/с, 0 = без лимита)",
		KeyLabelUploadLimitEnabled:      "Лимит отдачи включён",
		KeyLabelSeedRatioLimitEdit:      "Лимит коэффициента раздачи (-1 = без лимита)",
		KeyLabelSeedRatioMode:           "Режим лимита раздачи",
		KeyLabelSeedIdleMode:            "Режим бездействия при раздаче",
		KeyLabelLimitModeSession:        "Сеанс",
		KeyLabelLimitModeGlobal:         "Глобальный",
		KeyLabelLimitModePerTorrent:     "Для торрента",
		KeyLabelPeerLimitEdit:           "Лимит пиров (-1 = по умолчанию сеанса)",
		KeyLabelHonorsSessionLimits:     "Соблюдать лимиты сеанса",
		KeyLabelSequentialDownload:      "Последовательная загрузка",
		KeyLabelGroup:                   "Группа",
		KeyLabelLabelsEdit:              "Метки (через запятую)",
		KeyLabelDownloadLimitShort:      "Лимит загрузки",
		KeyLabelUploadLimitShort:        "Лимит отдачи",
		KeyLabelIdleSeedingShort:        "Лимит бездействия",
		KeyLabelPeerLimitShort:          "Лимит пиров",
		KeyLabelLabelsShort:             "Метки",
		KeyLabelGroupDownLimitShort:     "Лимит загрузки группы",
		KeyLabelGroupUpLimitShort:       "Лимит отдачи группы",
	},
}

var (
	currentMu sync.RWMutex
	current   = LangEnglish
)

// Normalize returns a supported language code for lang: "ru" for any
// Russian variant (ru, ru-RU, …), LangEnglish for everything else
// (including empty / unknown).
func Normalize(lang string) string {
	lang = strings.ToLower(strings.TrimSpace(lang))
	if strings.HasPrefix(lang, "ru") {
		return LangRussian
	}
	return LangEnglish
}

// IsSupported reports whether lang normalizes to a supported language.
func IsSupported(lang string) bool {
	switch Normalize(lang) {
	case LangEnglish, LangRussian:
		return true
	default:
		return false
	}
}

// Supported returns the supported language codes in preference order.
func Supported() []string {
	return []string{LangEnglish, LangRussian}
}

// DisplayName returns a human-readable name for a language code, in its
// own language ("English", "Русский").
func DisplayName(lang string) string {
	if Normalize(lang) == LangRussian {
		return "Русский"
	}
	return "English"
}

// SetLanguage sets the current language used by T. It normalizes the
// value, so unknown values become English.
func SetLanguage(lang string) {
	currentMu.Lock()
	defer currentMu.Unlock()
	current = Normalize(lang)
}

// Language returns the current language code.
func Language() string {
	currentMu.RLock()
	defer currentMu.RUnlock()
	return current
}

// Lookup returns the translation of key for lang, falling back to
// English, then to the key itself.
func Lookup(lang, key string) string {
	if v, ok := translations[Normalize(lang)][key]; ok && v != "" {
		return v
	}
	if v, ok := translations[LangEnglish][key]; ok && v != "" {
		return v
	}
	return key
}

// T returns the translation of key in the current language.
func T(key string) string {
	return Lookup(Language(), key)
}

// FilterName returns the localized name for a model.Filter value.
// The numeric mapping matches model.FilterAll=0, FilterActive=1,
// FilterDownloading=2, FilterCompleted=3, FilterStopped=4,
// FilterError=5, FilterChecking=6, FilterCheckWait=7,
// FilterDownloadWait=8, FilterSeedingWait=9. The three wait filters
// reuse the status names (ожидание проверки/загрузки/раздачи).
func FilterName(filter int) string {
	switch filter {
	case 1:
		return T(KeyFilterActive)
	case 2:
		return T(KeyFilterDownloading)
	case 3:
		return T(KeyFilterCompleted)
	case 4:
		return T(KeyFilterStopped)
	case 5:
		return T(KeyFilterError)
	case 6:
		return T(KeyFilterChecking)
	case 7:
		return T(KeyStatusCheckWait)
	case 8:
		return T(KeyStatusDownloadWait)
	case 9:
		return T(KeyStatusSeedingWait)
	default:
		return T(KeyFilterAll)
	}
}

// StatusName returns the localized name for a Transmission status code
// (model.StatusStopped=0 … StatusSeeding=6).
func StatusName(code int) string {
	switch code {
	case 0:
		return T(KeyStatusStopped)
	case 1:
		return T(KeyStatusCheckWait)
	case 2:
		return T(KeyStatusChecking)
	case 3:
		return T(KeyStatusDownloadWait)
	case 4:
		return T(KeyStatusDownloading)
	case 5:
		return T(KeyStatusSeedingWait)
	case 6:
		return T(KeyStatusSeeding)
	default:
		return T(KeyStatusUnknown)
	}
}
