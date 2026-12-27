package ui

import (
	"testing"
)

// clearTransmissionEnv empties every TRANSMISSION_* var for the test so
// the ambient environment of the developer machine cannot leak in.
func clearTransmissionEnv(t *testing.T) {
	t.Helper()
	for _, name := range []string{
		"TRANSMISSION_URL", "TRANSMISSION_HOST", "TRANSMISSION_PORT",
		"TRANSMISSION_SCHEME", "TRANSMISSION_USER", "TRANSMISSION_PASSWORD",
		"TRANSMISSION_RPC_PATH",
	} {
		t.Setenv(name, "")
	}
}

func TestM23DefaultProfileNoEnv(t *testing.T) {
	clearTransmissionEnv(t)
	p := normalizeProfile(defaultProfile())
	if p.Host != fallbackHost || p.Port != fallbackPort || p.Scheme != "http" || p.RPCPath != "/transmission/rpc" {
		t.Fatalf("no-env default = %+v, want localhost:9091 http /transmission/rpc", p)
	}
	if p.Username != "" || p.Password != "" {
		t.Fatalf("no-env default should have no credentials: %+v", p)
	}
}

func TestM23DefaultProfileFromEnv(t *testing.T) {
	clearTransmissionEnv(t)
	t.Setenv("TRANSMISSION_HOST", "nas.example.lan")
	t.Setenv("TRANSMISSION_PORT", "8443")
	t.Setenv("TRANSMISSION_SCHEME", "https")
	t.Setenv("TRANSMISSION_USER", "user")
	t.Setenv("TRANSMISSION_PASSWORD", "secret")
	t.Setenv("TRANSMISSION_RPC_PATH", "custom/rpc/")
	p := normalizeProfile(defaultProfile())
	if p.Host != "nas.example.lan" || p.Port != 8443 || p.Scheme != "https" ||
		p.Username != "user" || p.Password != "secret" || p.RPCPath != "/custom/rpc" {
		t.Fatalf("env default = %+v", p)
	}
	if got := profileURL(p); got != "https://nas.example.lan:8443/custom/rpc" {
		t.Fatalf("env default url = %q", got)
	}
}

func TestM23DefaultProfileBadEnvValues(t *testing.T) {
	clearTransmissionEnv(t)
	t.Setenv("TRANSMISSION_HOST", "  ")
	t.Setenv("TRANSMISSION_PORT", "not-a-port")
	t.Setenv("TRANSMISSION_SCHEME", "ftp")
	p := defaultProfile()
	if p.Host != fallbackHost || p.Port != fallbackPort || p.Scheme != "http" {
		t.Fatalf("bad env default = %+v, want fallbacks", p)
	}
	t.Setenv("TRANSMISSION_PORT", "99999")
	if got := envPort(); got != fallbackPort {
		t.Fatalf("envPort(99999) = %d, want fallback %d", got, fallbackPort)
	}
}

func TestM23DefaultProfileFromURL(t *testing.T) {
	clearTransmissionEnv(t)
	t.Setenv("TRANSMISSION_HOST", "ignored.example")
	t.Setenv("TRANSMISSION_URL", "https://user:pass@daemon.example:8443/transmission/rpc")
	p := normalizeProfile(defaultProfile())
	if p.Host != "daemon.example" || p.Port != 8443 || p.Scheme != "https" ||
		p.Username != "user" || p.Password != "pass" || p.RPCPath != "/transmission/rpc" {
		t.Fatalf("URL default = %+v", p)
	}
	// A hostless TRANSMISSION_URL is ignored, individual vars apply.
	t.Setenv("TRANSMISSION_URL", "garbage")
	p = normalizeProfile(defaultProfile())
	if p.Host != "ignored.example" {
		t.Fatalf("garbage URL default = %+v, want ignored.example", p)
	}
}

func TestM23NormalizeProfileUsesEnvPort(t *testing.T) {
	clearTransmissionEnv(t)
	t.Setenv("TRANSMISSION_PORT", "12345")
	if p := normalizeProfile(ServerProfile{Host: "h", Port: 0}); p.Port != 12345 {
		t.Fatalf("normalize Port 0 = %d, want env 12345", p.Port)
	}
	if p := normalizeProfile(ServerProfile{Host: "h", Port: 9091}); p.Port != 9091 {
		t.Fatalf("normalize explicit Port = %d, want 9091 (env must not override)", p.Port)
	}
	if got := parsePort("bogus"); got != 12345 {
		t.Fatalf("parsePort(bogus) = %d, want env 12345", got)
	}
}
