// Package version holds grove's build identity. A release build stamps it with
// -ldflags "-X github.com/akira-toriyama/grove/internal/version.Version=vX.Y.Z"
// (Commit and Date likewise); source never carries a release value.
package version

import "runtime/debug"

// Set only by the linker. "dev" is what an unstamped build reports.
var (
	Version = "dev"
	Commit  = ""
	Date    = ""
)

// Info is the resolved build identity.
type Info struct {
	Version string
	Commit  string
	Date    string
}

// Resolve returns the build identity, taking Commit and Date from the VCS
// stamps the Go toolchain embeds when the linker left them unset.
func Resolve() Info {
	info := Info{Version: Version, Commit: Commit, Date: Date}
	if info.Commit != "" && info.Date != "" {
		return info
	}
	bi, ok := debug.ReadBuildInfo()
	if !ok {
		return info
	}
	for _, s := range bi.Settings {
		switch s.Key {
		case "vcs.revision":
			if info.Commit == "" {
				info.Commit = s.Value
			}
		case "vcs.time":
			if info.Date == "" {
				info.Date = s.Value
			}
		}
	}
	return info
}

// String renders the identity as one line, e.g. "v0.1.0 (abc1234,
// 2026-07-03T00:00:00Z)", leaving out the parts that are unknown.
func (i Info) String() string {
	s := i.Version
	switch {
	case i.Commit != "" && i.Date != "":
		s += " (" + short(i.Commit) + ", " + i.Date + ")"
	case i.Commit != "":
		s += " (" + short(i.Commit) + ")"
	}
	return s
}

func short(sha string) string {
	if len(sha) > 7 {
		return sha[:7]
	}
	return sha
}
