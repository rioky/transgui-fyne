package rpc

import "testing"

func TestGroupGetBothSpellings(t *testing.T) {
	srv, _ := newCaptureServer(t, func(req capturedRequest) string {
		return `{"arguments":{"group":[
			{"name":"movies","speed-limit-down":100,"speed-limit-down-enabled":true,"speed-limit-up":50,"speed-limit-up-enabled":false,"honors-session-limits":true},
			{"name":"seedbox","speed_limit_down":-1,"speed_limit_down_enabled":false,"speed_limit_up":200,"speed_limit_up_enabled":true,"honors_session_limits":false}
		]},"result":"success"}`
	})
	defer srv.Close()
	groups, err := NewClient(srv.URL, "", "").GroupGet()
	if err != nil {
		t.Fatalf("GroupGet: %v", err)
	}
	if len(groups) != 2 {
		t.Fatalf("got %d groups, want 2: %+v", len(groups), groups)
	}
	if g := groups[0]; g.Name != "movies" || g.SpeedLimitDown != 100 || !g.SpeedLimitDownEnabled || g.SpeedLimitUp != 50 || g.SpeedLimitUpEnabled || !g.HonorsSessionLimits {
		t.Fatalf("movies group wrong: %+v", g)
	}
	if g := groups[1]; g.Name != "seedbox" || g.SpeedLimitDown != -1 || g.SpeedLimitDownEnabled || g.SpeedLimitUp != 200 || !g.SpeedLimitUpEnabled || g.HonorsSessionLimits {
		t.Fatalf("seedbox group wrong: %+v", g)
	}
}

func TestGroupGetEmpty(t *testing.T) {
	srv, _ := newCaptureServer(t, func(req capturedRequest) string {
		return `{"arguments":{"group":[]},"result":"success"}`
	})
	defer srv.Close()
	groups, err := NewClient(srv.URL, "", "").GroupGet()
	if err != nil || len(groups) != 0 {
		t.Fatalf("GroupGet empty = %+v, %v; want no groups", groups, err)
	}
}

func TestGroupSetSendsNameAndFields(t *testing.T) {
	srv, last := newCaptureServer(t, func(req capturedRequest) string {
		return `{"arguments":{},"result":"success"}`
	})
	defer srv.Close()
	err := NewClient(srv.URL, "", "").GroupSet("movies", map[string]any{
		"speed-limit-down":         int64(100),
		"speed-limit-down-enabled": true,
		"honors-session-limits":    false,
	})
	if err != nil {
		t.Fatalf("GroupSet: %v", err)
	}
	if last.Method != "group-set" || last.Arguments["name"] != "movies" || last.Arguments["speed-limit-down"].(float64) != 100 || last.Arguments["speed-limit-down-enabled"] != true || last.Arguments["honors-session-limits"] != false {
		t.Fatalf("group-set args = %s %v", last.Method, last.Arguments)
	}
	if err := NewClient(srv.URL, "", "").GroupSet("  ", nil); err == nil {
		t.Fatal("GroupSet empty name should error")
	}
}
