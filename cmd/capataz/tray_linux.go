//go:build linux

package main

import (
	"context"
	"os/exec"
	"time"
)

const statusNotifierWatcher = "org.kde.StatusNotifierWatcher"

// trayHostAvailable reports whether the session bus owns a
// StatusNotifierWatcher. mygo.NewTray succeeds even without one, so this
// probe is what keeps close-to-tray from swallowing the window invisibly
// on GNOME sessions without AppIndicator support.
func trayHostAvailable(ctx context.Context) bool {
	ctx, cancel := context.WithTimeout(ctx, 500*time.Millisecond)
	defer cancel()
	out, err := exec.CommandContext(ctx, "gdbus",
		"call",
		"--session",
		"--dest", "org.freedesktop.DBus",
		"--object-path", "/org/freedesktop/DBus",
		"--method", "org.freedesktop.DBus.NameHasOwner",
		statusNotifierWatcher,
	).Output()
	if err != nil {
		return false
	}
	return parseDBusBool(string(out))
}
