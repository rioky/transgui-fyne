package ui

import (
	"encoding/json"
	"fmt"
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"
)

// ServerProfile is one connection profile: host+port only (no URL).
type ServerProfile struct {
	Name        string `json:"name"`
	Host        string `json:"host"`
	Port        int    `json:"port"`
	Username    string `json:"username,omitempty"`
	Password    string `json:"password,omitempty"`
	Scheme      string `json:"scheme"` // "http" or "https", default "http"
	RPCPath     string `json:"rpcPath,omitempty"`
	UseProxy    bool   `json:"useProxy,omitempty"`
	ProxyHost   string `json:"proxyHost,omitempty"`
	ProxyPort   int    `json:"proxyPort,omitempty"`
	ProxyUser   string `json:"proxyUser,omitempty"`
	ProxyPass   string `json:"proxyPass,omitempty"`
	ProxySocks5 bool   `json:"proxySocks5,omitempty"`
}

const defaultProfileName = "Local"
const fallbackHost = "localhost"
const fallbackPort = 9091
const defaultRPCPath = "/transmission/rpc"

// Environment overrides for the first-run default profile. A saved
// profile in preferences always wins; env only seeds the default
// profile and fills missing fields in normalizeProfile.
//
//	TRANSMISSION_URL        full URL, e.g.
//	                         http://user:pass@host:9091/transmission/rpc
//	                         (overrides the individual vars below)
//	TRANSMISSION_HOST       default host (fallback "localhost")
//	TRANSMISSION_PORT       default port (fallback 9091)
//	TRANSMISSION_SCHEME     "http" or "https" (fallback "http")
//	TRANSMISSION_USER       default username
//	TRANSMISSION_PASSWORD   default password
//	TRANSMISSION_RPC_PATH   default RPC path (fallback "/transmission/rpc")
func envValue(name string) string {
	return strings.TrimSpace(os.Getenv(name))
}

func envPort() int {
	if v := envValue("TRANSMISSION_PORT"); v != "" {
		if port, err := strconv.Atoi(v); err == nil && port > 0 && port <= 65535 {
			return port
		}
	}
	return fallbackPort
}

func envHost() string {
	if v := envValue("TRANSMISSION_HOST"); v != "" {
		return v
	}
	return fallbackHost
}

func envScheme() string {
	if envValue("TRANSMISSION_SCHEME") == "https" {
		return "https"
	}
	return "http"
}

func defaultProfile() ServerProfile {
	rpcPath := envValue("TRANSMISSION_RPC_PATH")
	if rpcPath == "" {
		rpcPath = defaultRPCPath
	}
	p := ServerProfile{
		Name:     defaultProfileName,
		Host:     envHost(),
		Port:     envPort(),
		Scheme:   envScheme(),
		Username: envValue("TRANSMISSION_USER"),
		Password: envValue("TRANSMISSION_PASSWORD"),
		RPCPath:  rpcPath,
	}
	if raw := envValue("TRANSMISSION_URL"); raw != "" {
		p = applyURLToProfile(p, raw)
	}
	return p
}

func normalizeProfile(p ServerProfile) ServerProfile {
	p.Name = strings.TrimSpace(p.Name)
	p.Host = strings.TrimSpace(p.Host)
	p.ProxyHost = strings.TrimSpace(p.ProxyHost)
	p.ProxyUser = strings.TrimSpace(p.ProxyUser)
	if p.Scheme != "https" {
		p.Scheme = "http"
	}
	if p.Port <= 0 || p.Port > 65535 {
		p.Port = envPort()
	}
	p.RPCPath = strings.TrimSpace(p.RPCPath)
	if p.RPCPath == "" {
		p.RPCPath = defaultRPCPath
	} else {
		if !strings.HasPrefix(p.RPCPath, "/") {
			p.RPCPath = "/" + p.RPCPath
		}
		for len(p.RPCPath) > 1 && strings.HasSuffix(p.RPCPath, "/") {
			p.RPCPath = strings.TrimSuffix(p.RPCPath, "/")
		}
	}
	if p.UseProxy && p.ProxyPort <= 0 {
		if p.ProxySocks5 {
			p.ProxyPort = 1080
		} else {
			p.ProxyPort = 8080
		}
	}
	return p
}

// isLocalHost reports whether host names this machine itself:
// "localhost" (any case), a loopback address (127.0.0.0/8, ::1) or
// the unspecified address (0.0.0.0 / ::, i.e. listen-all). For such
// a server the daemon's paths are local paths, so files can be
// opened directly without a path mapping.
func isLocalHost(host string) bool {
	host = strings.TrimSuffix(strings.ToLower(strings.TrimSpace(host)), ".")
	host = strings.Trim(host, "[]")
	if host == "" {
		return false
	}
	if host == "localhost" || host == "0.0.0.0" || host == "::" {
		return true
	}
	if ip := net.ParseIP(host); ip != nil {
		return ip.IsLoopback()
	}
	return false
}

// IsLocal reports whether the profile points at this machine itself.
func (p ServerProfile) IsLocal() bool {
	return isLocalHost(p.Host)
}

func profileURL(p ServerProfile) string {
	p = normalizeProfile(p)
	return fmt.Sprintf("%s://%s:%d%s", p.Scheme, p.Host, p.Port, p.RPCPath)
}

// proxyURLForProfile returns the proxy URL for p, or "" when no proxy
// is configured. SOCKS5 proxies use socks5h so DNS is resolved via
// the proxy; other proxies use http. The port defaults via
// normalizeProfile (1080 for SOCKS5, 8080 otherwise).
func proxyURLForProfile(p ServerProfile) string {
	p = normalizeProfile(p)
	if !p.UseProxy {
		return ""
	}
	host := strings.TrimSpace(p.ProxyHost)
	if host == "" {
		return ""
	}
	if p.ProxyPort <= 0 {
		if p.ProxySocks5 {
			p.ProxyPort = 1080
		} else {
			p.ProxyPort = 8080
		}
	}
	scheme := "http"
	if p.ProxySocks5 {
		scheme = "socks5h"
	}
	u := &url.URL{
		Scheme: scheme,
		Host:   fmt.Sprintf("%s:%d", host, p.ProxyPort),
	}
	if strings.TrimSpace(p.ProxyUser) != "" {
		u.User = url.UserPassword(strings.TrimSpace(p.ProxyUser), p.ProxyPass)
	}
	return u.String()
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
	return applyURLToProfile(defaultProfile(), rawURL)
}

// applyURLToProfile overlays the fields of rawURL onto p (scheme,
// host, port, user/password, path), keeping p's values where the URL
// does not specify them. An unparsable or hostless URL leaves p alone.
func applyURLToProfile(p ServerProfile, rawURL string) ServerProfile {
	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil || u.Host == "" {
		return p
	}
	if u.Scheme == "https" {
		p.Scheme = "https"
	} else if u.Scheme == "http" {
		p.Scheme = "http"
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
	if u.Path != "" {
		p.RPCPath = u.Path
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
