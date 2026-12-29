package rpc

import (
	"encoding/json"
	"fmt"
	"strings"

	"transgui-fyne/internal/model"
)

// GroupGet returns all bandwidth groups (group-get with no name
// filter). Both spellings of each field are accepted: upstream
// emits the api_compat form (hyphenated or underscored depending on
// the daemon build) and transmission-lt emits both. An empty
// "group" array (or a missing key) means no groups exist yet.
func (c *Client) GroupGet() ([]model.BandwidthGroup, error) {
	raw, err := c.doRequest("group-get", map[string]any{})
	if err != nil {
		return nil, err
	}
	var env struct {
		Groups []struct {
			Name                 string `json:"name"`
			SpeedLimitDown       *int64 `json:"speed-limit-down"`
			SpeedLimitDownAlt   *int64 `json:"speed_limit_down"`
			SpeedLimitDownEn    *bool  `json:"speed-limit-down-enabled"`
			SpeedLimitDownEnAlt *bool  `json:"speed_limit_down_enabled"`
			SpeedLimitUp        *int64 `json:"speed-limit-up"`
			SpeedLimitUpAlt     *int64 `json:"speed_limit_up"`
			SpeedLimitUpEn      *bool  `json:"speed-limit-up-enabled"`
			SpeedLimitUpEnAlt   *bool  `json:"speed_limit_up_enabled"`
			Honors              *bool  `json:"honors-session-limits"`
			HonorsAlt           *bool  `json:"honors_session_limits"`
		} `json:"group"`
	}
	if err := json.Unmarshal(raw, &env); err != nil {
		return nil, fmt.Errorf("group-get: decode response: %w", err)
	}
	out := make([]model.BandwidthGroup, 0, len(env.Groups))
	for _, g := range env.Groups {
		if strings.TrimSpace(g.Name) == "" {
			continue
		}
		out = append(out, model.BandwidthGroup{
			Name:                  g.Name,
			SpeedLimitDown:        firstInt64(g.SpeedLimitDown, g.SpeedLimitDownAlt),
			SpeedLimitDownEnabled: firstBool(g.SpeedLimitDownEn, g.SpeedLimitDownEnAlt),
			SpeedLimitUp:          firstInt64(g.SpeedLimitUp, g.SpeedLimitUpAlt),
			SpeedLimitUpEnabled:   firstBool(g.SpeedLimitUpEn, g.SpeedLimitUpEnAlt),
			HonorsSessionLimits:   firstBool(g.Honors, g.HonorsAlt),
		})
	}
	return out, nil
}

// GroupSet upserts one bandwidth group (group-set): a new name
// creates the group, an existing name keeps the values absent from
// fields. fields uses hyphenated daemon keys ("speed-limit-down",
// "speed-limit-down-enabled", "speed-limit-up",
// "speed-limit-up-enabled", "honors-session-limits").
func (c *Client) GroupSet(name string, fields map[string]any) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return fmt.Errorf("group-set: empty name")
	}
	args := make(map[string]any, len(fields)+1)
	for k, v := range fields {
		args[k] = v
	}
	args["name"] = name
	_, err := c.doRequest("group-set", args)
	return err
}

func firstInt64(primary, fallback *int64) int64 {
	if primary != nil {
		return *primary
	}
	if fallback != nil {
		return *fallback
	}
	return -1
}

func firstBool(primary, fallback *bool) bool {
	if primary != nil {
		return *primary
	}
	if fallback != nil {
		return *fallback
	}
	return false
}
