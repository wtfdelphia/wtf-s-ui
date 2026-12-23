package service

import (
	"strings"
	"sync"
	"time"

	"github.com/alireza0/s-ui/config"
	"github.com/alireza0/s-ui/logger"
)

const (
	updateCheckTTL = 6 * time.Hour
	// A failed lookup is retried sooner, but not on every page load of a
	// server that cannot reach GitHub at all.
	updateRetryTTL = 30 * time.Minute
)

// How this installation can be updated, which decides what the panel offers:
// an in-place upgrade, or instructions for the operator.
const (
	UpdateSystemd = "systemd"
	UpdateDocker  = "docker"
	UpdateManual  = "manual"
)

type UpdateInfo struct {
	Current   string `json:"current"`
	Latest    string `json:"latest"`
	URL       string `json:"url"`
	HasUpdate bool   `json:"hasUpdate"`
	Method    string `json:"method"`
	tag       string
}

type UpdateService struct{}

var updateCache struct {
	sync.Mutex
	info      UpdateInfo
	checkedAt time.Time
	ttl       time.Duration
}

// CheckUpdate reports the newest published release against the running
// version. The lookup is cached for every admin, and a failure answers with
// no newer version rather than an error: the panel only shows the result.
func (s *UpdateService) CheckUpdate() UpdateInfo {
	updateCache.Lock()
	defer updateCache.Unlock()
	if !updateCache.checkedAt.IsZero() && time.Since(updateCache.checkedAt) < updateCache.ttl {
		return updateCache.info
	}

	current := config.GetVersion()
	info := UpdateInfo{Current: current, Method: updateMethod()}
	tag, url, err := fetchLatestRelease()
	updateCache.ttl = updateCheckTTL
	if err != nil {
		logger.Warning("unable to check for a new release:", err)
		updateCache.ttl = updateRetryTTL
	} else {
		info.Latest = strings.TrimPrefix(tag, "v")
		info.URL = url
		info.tag = tag
		info.HasUpdate = isNewerVersion(info.Latest, current)
	}
	updateCache.info = info
	updateCache.checkedAt = time.Now()
	return info
}

// fetchLatestRelease resolves the newest fork release tag from the
// releases/latest redirect (no api.github.com: strict unauthenticated rate
// limit, and the fork tag carries the -qsN suffix the official comparison
// rejected). The URL handed to the panel is built here, never taken from a
// response body.
func fetchLatestRelease() (string, string, error) {
	tag, err := fetchLatestPanelVersion()
	if err != nil {
		return "", "", err
	}
	return tag, "https://github.com/wtfdelphia/wtf-s-ui/releases/tag/" + tag, nil
}
