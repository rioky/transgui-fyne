package ui

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

// ServerProfile is one connection profile: host+port only (no URL).
type ServerProfile struct {
	Name     string `json:"name"`
	Host     string `json:"host"`
	Port     int    `json:"port"`
	Username string `json:"username,omitempty"`
	Password string `json:"password,omitempty"`
	Scheme   string `json:"scheme"` // "http" or "https", default "http"
}

const defaultProfileName = "Local"
const defaultHost = "10.0.0.2"
const defaultPort = 9091

func defaultProfile() ServerProfile {
	return ServerProfile{Name: defaultProfileName, Host: defaultHost, Port: defaultPort, Scheme: "http"}
}

func normalizeProfile(p ServerProfile) ServerProfile {
	p.Name = strings.TrimSpace(p.Name)
	p.Host = strings.TrimSpace(p.Host)
	if p.Scheme != "https" {
		p.Scheme = "http"
	}
	if p.Port <= 0 || p.Port > 65535 {
		p.Port = defaultPort
	}
	return p
}

func profileURL(p ServerProfile) string {
	p = normalizeProfile(p)
	return fmt.Sprintf("%s://%s:%d/transmission/rpc", p.Scheme, p.Host, p.Port)
}

func encodeProfiles(profiles []ServerProfile) string {
	if len(profiles) == 0 {
		return ""
	}
	b, err := json.Marshal(profiles)
	if err != nil {
		return ""
	}
	return string(b)
}

func parseProfiles(s string) []ServerProfile {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	var profiles []ServerProfile
	if err := json.Unmarshal([]byte(s), &profiles); err != nil {
		return nil
	}
	out := profiles[:0]
	for _, p := range profiles {
		if strings.TrimSpace(p.Host) == "" {
			continue
		}
		out = append(out, normalizeProfile(p))
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func findProfile(profiles []ServerProfile, name string) (ServerProfile, bool) {
	for _, p := range profiles {
		if p.Name == name {
			return p, true
		}
	}
	return ServerProfile{}, false
}

// profileFromLegacyURL migrates a legacy rpc.url preference into a profile.
func profileFromLegacyURL(rawURL string) ServerProfile {
	p := defaultProfile()
	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil || u.Host == "" {
		return p
	}
	if u.Scheme == "https" {
		p.Scheme = "https"
	}
	host, portStr, err := netSplitHostPort(u.Host)
	if err == nil {
		if host != "" {
			p.Host = host
		}
		if port, err := strconv.Atoi(portStr); err == nil && port > 0 {
			p.Port = port
		}
	} else if u.Host != "" {
		p.Host = u.Host
	}
	if u.User != nil {
		p.Username = u.User.Username()
		p.Password, _ = u.User.Password()
	}
	return p
}

// netSplitHostPort splits host:port, tolerating a bare host.
func netSplitHostPort(hostport string) (host, port string, err error) {
	if i := strings.LastIndex(hostport, ":"); i >= 0 {
		return hostport[:i], hostport[i+1:], nil
	}
	return hostport, "", fmt.Errorf("no port")
}
