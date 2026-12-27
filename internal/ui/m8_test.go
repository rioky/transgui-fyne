package ui

import (
	"strings"
	"testing"
)

func TestMapRemoteToLocal(t *testing.T) {
	mappings := []PathMapping{
		{Remote: "/home/user", Local: `D:\Home`},
		{Remote: "/home/user/Downloads", Local: `D:\Downloads`},
		{Remote: "/srv/data", Local: "/mnt/data"},
	}
	// Longest prefix wins.
	if got := MapRemoteToLocal("/home/user/Downloads/file.iso", mappings); got != `D:\Downloads\file.iso` {
		t.Fatalf("longest prefix = %q", got)
	}
	if got := MapRemoteToLocal("/home/user/Other/file.txt", mappings); got != `D:\Home\Other\file.txt` {
		t.Fatalf("shorter prefix = %q", got)
	}
	// Exact match.
	if got := MapRemoteToLocal("/home/user/Downloads", mappings); got != `D:\Downloads` {
		t.Fatalf("exact = %q", got)
	}
	if got := MapRemoteToLocal("/srv/data", mappings); got != "/mnt/data" {
		t.Fatalf("exact unix = %q", got)
	}
	// No match.
	if got := MapRemoteToLocal("/etc/passwd", mappings); got != "" {
		t.Fatalf("no match = %q, want empty", got)
	}
	if got := MapRemoteToLocal("/home/user/Downloads2/x", mappings); got != `D:\Home\Downloads2\x` {
		t.Fatalf("boundary: Downloads2 should use /home/user, got %q", got)
	}
	if got := MapRemoteToLocal("/home/user/Downloads", nil); got != "" {
		t.Fatalf("nil mappings = %q", got)
	}
}

func TestProfileRoundTripAndURL(t *testing.T) {
	clearTransmissionEnv(t)
	profiles := []ServerProfile{
		{Name: "Local", Host: "10.0.0.2", Port: 9091, Scheme: "http"},
		{Name: "Remote", Host: "example.com", Port: 443, Username: "u", Password: "p", Scheme: "https"},
	}
	enc := encodeProfiles(profiles)
	parsed := parseProfiles(enc)
	if len(parsed) != 2 || parsed[1].Scheme != "https" || parsed[1].Username != "u" {
		t.Fatalf("round-trip = %+v", parsed)
	}
	if got := profileURL(profiles[0]); got != "http://10.0.0.2:9091/transmission/rpc" {
		t.Fatalf("url = %q", got)
	}
	if got := profileURL(profiles[1]); got != "https://example.com:443/transmission/rpc" {
		t.Fatalf("https url = %q", got)
	}
	if got := profileURL(ServerProfile{Host: "h", Port: 0, Scheme: "ftp"}); !strings.HasPrefix(got, "http://h:9091/") {
		t.Fatalf("normalized url = %q", got)
	}
	if _, ok := findProfile(profiles, "Remote"); !ok {
		t.Fatal("findProfile Remote")
	}
	if _, ok := findProfile(profiles, "Missing"); ok {
		t.Fatal("findProfile missing should be false")
	}
}

func TestProfileFromLegacyURL(t *testing.T) {
	p := profileFromLegacyURL("http://10.0.0.2:9091/transmission/rpc")
	if p.Host != "10.0.0.2" || p.Port != 9091 || p.Scheme != "http" {
		t.Fatalf("legacy = %+v", p)
	}
	p = profileFromLegacyURL("https://user:pass@host.example:8443/transmission/rpc")
	if p.Scheme != "https" || p.Host != "host.example" || p.Port != 8443 || p.Username != "user" || p.Password != "pass" {
		t.Fatalf("legacy https = %+v", p)
	}
	clearTransmissionEnv(t)
	p = profileFromLegacyURL("garbage")
	if p.Host != fallbackHost || p.Port != fallbackPort {
		t.Fatalf("garbage fallback = %+v", p)
	}
}

func TestPathMappingsRoundTrip(t *testing.T) {
	m := []PathMapping{{Remote: "/home/user/Downloads", Local: `D:\Downloads`}}
	parsed := parsePathMappings(encodePathMappings(m))
	if len(parsed) != 1 || parsed[0].Remote != m[0].Remote {
		t.Fatalf("round-trip = %+v", parsed)
	}
	if len(parsePathMappings("")) != 0 {
		t.Fatal("empty should be nil")
	}
}

func TestSortFieldForColumn(t *testing.T) {
	if f, ok := sortFieldForColumn(colIDName); !ok || f != 0 {
		t.Fatalf("name sort = %v %v", f, ok)
	}
	if _, ok := sortFieldForColumn(colIDPrivate); ok {
		t.Fatal("private should be non-sortable")
	}
	if _, ok := sortFieldForColumn(colIDLabels); ok {
		t.Fatal("labels should be non-sortable")
	}
	if _, ok := sortFieldForColumn(colIDDownloadDir); ok {
		t.Fatal("downloadDir should be non-sortable")
	}
	if _, ok := sortFieldForColumn(colIDPeers); ok {
		t.Fatal("peers should be non-sortable")
	}
	if _, ok := sortFieldForColumn(colIDError); ok {
		t.Fatal("error should be non-sortable")
	}
	if _, ok := sortFieldForColumn(colIDSeedsPeers); ok {
		t.Fatal("seedsPeers should be non-sortable")
	}
	for _, id := range []string{colIDStatus, colIDProgress, colIDDown, colIDUp, colIDETA, colIDSize, colIDAdded, colIDDone, colIDLastActivity, colIDRatio, colIDDownloaded, colIDUploaded, colIDQueue, colIDPriority} {
		if _, ok := sortFieldForColumn(id); !ok {
			t.Fatalf("%s should be sortable", id)
		}
	}
}
