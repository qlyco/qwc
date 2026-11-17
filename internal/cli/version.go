package cli

import (
	"runtime/debug"

	"github.com/qlyco/qwc/internal/resources"
)

func versionText(version string) string {
	info, isAvailable := debug.ReadBuildInfo()

	if !isAvailable {
		return version
	}

	return describeVersion(version, info.Main)
}

func describeVersion(version string, main debug.Module) string {
	if (version == "" || version == resources.VersionDefault) && isStamped(main) {
		return main.Version
	}

	return version
}

func isStamped(module debug.Module) bool {
	return module.Version != "" && module.Version != resources.UnstampedVersion
}
