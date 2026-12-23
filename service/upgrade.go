package service

import (
	"bufio"
	"os"
	"os/exec"
	"regexp"
	"runtime"
	"strings"
	"sync/atomic"

	"github.com/alireza0/s-ui/util/common"
)

// The unit install.sh writes. Upgrading in place only makes sense for the
// installation that unit runs; anything else was set up by hand.
const systemdUnit = "s-ui.service"

// Only a fork release tag reaches the installer: v<official>-qs<N> (the
// official pattern rejected -qsN, which silently disabled updates here).
var releaseTagPattern = regexp.MustCompile(`^v[0-9]+\.[0-9]+\.[0-9]+-qs[0-9]+$`)

var upgrading atomic.Bool

// updateMethod tells a container, the systemd service install.sh sets up, and
// everything else apart.
func updateMethod() string {
	if runtime.GOOS != "linux" {
		return UpdateManual
	}
	// Only the image runtimes: an LXC or nspawn guest sets $container too, and
	// install.sh inside one runs under systemd like anywhere else.
	switch os.Getenv("container") {
	case "docker", "podman":
		return UpdateDocker
	}
	for _, marker := range []string{"/.dockerenv", "/run/.containerenv"} {
		if _, err := os.Stat(marker); err == nil {
			return UpdateDocker
		}
	}
	if runsAsSystemdUnit() {
		if _, err := exec.LookPath("systemd-run"); err == nil {
			return UpdateSystemd
		}
	}
	return UpdateManual
}

// runsAsSystemdUnit reports whether this process lives in s-ui.service's
// cgroup, which is the one the restart below acts on.
func runsAsSystemdUnit() bool {
	f, err := os.Open("/proc/self/cgroup")
	if err != nil {
		return false
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		if strings.HasSuffix(scanner.Text(), "/"+systemdUnit) {
			return true
		}
	}
	return false
}

// Upgrade runs the fork's install.sh for the latest release (PanelService
// path: script fetched by tag with mirror fallback, SUI_AUTO=1, detached so
// it outlives the panel restart). The official in-place download/swap path
// is deleted: it pointed at alireza0 releases and would overwrite this fork
// with the stock panel. Containers are refused here (method != systemd) --
// the operator pulls a new image instead.
func (s *UpdateService) Upgrade() error {
	info := s.CheckUpdate()
	if info.Method != UpdateSystemd {
		return common.NewError("this installation cannot be updated from the panel")
	}
	if !info.HasUpdate {
		return common.NewError("already on the latest version")
	}
	if !releaseTagPattern.MatchString(info.tag) {
		return common.NewError("unexpected release tag: ", info.tag)
	}
	if !upgrading.CompareAndSwap(false, true) {
		return common.NewError("an update is already running")
	}
	var panel PanelService
	err := panel.StartUpdate()
	if err != nil {
		upgrading.Store(false)
	}
	return err
}
