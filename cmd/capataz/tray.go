package main

import (
	"context"
	"strings"
	"time"
)

func defaultTrayHostCheck() bool {
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()
	return trayHostAvailable(ctx)
}

func parseDBusBool(out string) bool {
	fields := strings.Fields(strings.Trim(strings.TrimSpace(out), "(),"))
	return len(fields) == 1 && fields[0] == "true"
}

func shouldHideOnClose(quitting, closeToTray, trayReady, hostAvailable bool) bool {
	return !quitting && closeToTray && trayReady && hostAvailable
}
