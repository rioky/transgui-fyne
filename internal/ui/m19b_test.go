package ui

import (
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"

	"transgui-fyne/internal/i18n"
	"transgui-fyne/internal/rpc"
)

func TestProfileURLCustomAndDefaultRPCPath(t *testing.T) {
	if got := profileURL(ServerProfile{Name: "Local", Host: "10.0.0.2", Port: 9091, Scheme: "http"}); got != "http://10.0.0.2:9091/transmission/rpc" {
		t.Fatalf("default url = %q", got)
	}
	if got := profileURL(ServerProfile{Name: "Custom", Host: "example.com", Port: 443, Scheme: "https", RPCPath: "/custom/rpc"}); got != "https://example.com:443/custom/rpc" {
		t.Fatalf("custom url = %q", got)
	}
	// Missing leading slash and trailing slash are normalized.
	if got := profileURL(ServerProfile{Host: "h", Port: 9091, Scheme: "http", RPCPath: "custom/rpc/"}); got != "http://h:9091/custom/rpc" {
		t.Fatalf("normalized url = %q", got)
	}
	if got := profileURL(ServerProfile{Host: "h", Port: 9091, Scheme: "http", RPCPath: "/custom/rpc/"}); got != "http://h:9091/custom/rpc" {
		t.Fatalf("trailing-slash url = %q", got)
	}
}

func TestNormalizeProfileRPCPathAndProxyPorts(t *testing.T) {
	p := normalizeProfile(ServerProfile{Host: "h", Port: 9091, Scheme: "http"})
	if p.RPCPath != "/transmission/rpc" {
		t.Fatalf("empty RPCPath = %q, want default", p.RPCPath)
	}
	if p.ProxyPort != 0 {
		t.Fatalf("disabled proxy port = %d, want 0", p.ProxyPort)
	}
	p = normalizeProfile(ServerProfile{Host: "h", Port: 9091, UseProxy: true, ProxySocks5: true})
	if p.ProxyPort != 1080 {
		t.Fatalf("socks5 proxy port = %d, want 1080", p.ProxyPort)
	}
	p = normalizeProfile(ServerProfile{Host: "h", Port: 9091, UseProxy: true})
	if p.ProxyPort != 8080 {
		t.Fatalf("http proxy port = %d, want 8080", p.ProxyPort)
	}
	p = normalizeProfile(ServerProfile{Host: "h", Port: 9091, UseProxy: true, ProxyPort: 3128})
	if p.ProxyPort != 3128 {
		t.Fatalf("explicit proxy port = %d, want 3128", p.ProxyPort)
	}
	if got := normalizeProfile(ServerProfile{RPCPath: "  /custom/  "}).RPCPath; got != "/custom" {
		t.Fatalf("trimmed RPCPath = %q", got)
	}
}

func TestProxyURLForProfile(t *testing.T) {
	if got := proxyURLForProfile(ServerProfile{UseProxy: true, ProxyHost: "proxy.example", ProxySocks5: true, ProxyUser: "user", ProxyPass: "pass"}); got != "socks5h://user:pass@proxy.example:1080" {
		t.Fatalf("socks5h with auth = %q", got)
	}
	if got := proxyURLForProfile(ServerProfile{UseProxy: true, ProxyHost: "proxy.example", ProxyPort: 3128}); got != "http://proxy.example:3128" {
		t.Fatalf("http without auth = %q", got)
	}
	if got := proxyURLForProfile(ServerProfile{UseProxy: true, ProxyHost: "proxy.example"}); got != "http://proxy.example:8080" {
		t.Fatalf("http default port = %q", got)
	}
	if got := proxyURLForProfile(ServerProfile{ProxyHost: "proxy.example", ProxySocks5: true}); got != "" {
		t.Fatalf("disabled = %q, want empty", got)
	}
	if got := proxyURLForProfile(ServerProfile{UseProxy: true, ProxyHost: "  "}); got != "" {
		t.Fatalf("blank host = %q, want empty", got)
	}
}

func TestNewClientWithOptionsProxyURL(t *testing.T) {
	c := rpc.NewClientWithOptions("http://h:9091/transmission/rpc", "u", "p", 5*time.Second, "socks5h://proxy.example:1080")
	if c.ProxyURL() != "socks5h://proxy.example:1080" {
		t.Fatalf("ProxyURL = %q", c.ProxyURL())
	}
	if c.BaseURL() != "http://h:9091/transmission/rpc" {
		t.Fatalf("BaseURL = %q", c.BaseURL())
	}
	if c.Timeout() != 5*time.Second {
		t.Fatalf("Timeout = %v", c.Timeout())
	}
	if got := rpc.NewClientWithTimeout("http://h:9091/transmission/rpc", "", "", 5*time.Second).ProxyURL(); got != "" {
		t.Fatalf("timeout-only ProxyURL = %q, want empty", got)
	}
	if got := rpc.NewClient("http://h:9091/transmission/rpc", "", "").ProxyURL(); got != "" {
		t.Fatalf("default ProxyURL = %q, want empty", got)
	}
}

func TestSettingsDialogSize(t *testing.T) {
	if got := settingsDialogSize(fyne.NewSize(1200, 800)); got != fyne.NewSize(720, 520) {
		t.Fatalf("1200x800 = %v, want 720x520", got)
	}
	got := settingsDialogSize(fyne.NewSize(1920, 1080))
	if got.Width <= 720 || got.Height <= 520 {
		t.Fatalf("1920x1080 = %v, want larger than 720x520", got)
	}
	if got.Width > 1920*0.85 || got.Height > 1080*0.9 {
		t.Fatalf("1920x1080 = %v, want <= 85%% width / 90%% height", got)
	}
	if got := settingsDialogSize(fyne.NewSize(0, 0)); got != fyne.NewSize(720, 520) {
		t.Fatalf("zero window = %v, want 720x520", got)
	}
}

func TestScaledTextTheme(t *testing.T) {
	base := theme.DarkTheme()
	scaled := scaledTextTheme{base: base, textSize: 18}
	if got := scaled.Size(theme.SizeNameText); got != 18 {
		t.Fatalf("SizeNameText = %v, want 18", got)
	}
	if got, want := scaled.Size(theme.SizeNameHeadingText), float32(18)*24/14; got != want {
		t.Fatalf("heading = %v, want %v", got, want)
	}
	if got, want := scaled.Size(theme.SizeNameSubHeadingText), float32(18)*18/14; got != want {
		t.Fatalf("sub-heading = %v, want %v", got, want)
	}
	if got, want := scaled.Size(theme.SizeNameCaptionText), float32(18)*11/14; got != want {
		t.Fatalf("caption = %v, want %v", got, want)
	}
	if got, want := scaled.Size(theme.SizeNamePadding), base.Size(theme.SizeNamePadding); got != want {
		t.Fatalf("other size = %v, want delegated %v", got, want)
	}
	// 14 is the unscaled default: wrapper should still report 14.
	if got := (scaledTextTheme{base: base, textSize: 14}).Size(theme.SizeNameText); got != 14 {
		t.Fatalf("14px SizeNameText = %v", got)
	}
}

func TestFontSizeForLabelRoundTrip(t *testing.T) {
	defer i18n.SetLanguage(i18n.LangEnglish)
	i18n.SetLanguage(i18n.LangEnglish)
	for _, size := range allowedFontSizes {
		label := fontSizeLabel(size)
		if got := fontSizeForLabel(label); got != size {
			t.Fatalf("fontSizeForLabel(%q) = %d, want %d", label, got, size)
		}
	}
	if got := fontSizeForLabel("nonsense"); got != 14 {
		t.Fatalf("unknown label = %d, want 14", got)
	}
	// English labels match the specified wording.
	if got := fontSizeLabel(12); got != "12 px (small)" {
		t.Fatalf("12 label = %q", got)
	}
	if got := fontSizeLabel(14); got != "14 px (normal)" {
		t.Fatalf("14 label = %q", got)
	}
	if got := fontSizeLabel(16); got != "16 px (large)" {
		t.Fatalf("16 label = %q", got)
	}
	if got := fontSizeLabel(18); got != "18 px (extra large)" {
		t.Fatalf("18 label = %q", got)
	}
}
