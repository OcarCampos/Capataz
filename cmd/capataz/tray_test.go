package main

import (
	"testing"
)

func TestShouldHideOnClose(t *testing.T) {
	cases := []struct {
		name          string
		quitting      bool
		closeToTray   bool
		trayReady     bool
		hostAvailable bool
		wantHide      bool
	}{
		{"user closes with tray and host", false, true, true, true, true},
		{"quitting always lets the window close", true, true, true, true, false},
		{"close to tray disabled", false, false, true, true, false},
		{"no tray icon created", false, true, false, true, false},
		{"no StatusNotifierWatcher", false, true, true, false, false},
		{"nothing set", false, false, false, false, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := shouldHideOnClose(tc.quitting, tc.closeToTray, tc.trayReady, tc.hostAvailable)
			if got != tc.wantHide {
				t.Fatalf("shouldHideOnClose(%v, %v, %v, %v) = %v, want %v",
					tc.quitting, tc.closeToTray, tc.trayReady, tc.hostAvailable, got, tc.wantHide)
			}
		})
	}
}

func TestParseDBusBool(t *testing.T) {
	cases := []struct {
		out  string
		want bool
	}{
		{"(true,)", true},
		{"(true,)  \n", true},
		{"(false,)", false},
		{"()", false},
		{"", false},
		{"(yes,)", false},
		{"garbage", false},
		{"true, false", false},
	}
	for _, tc := range cases {
		if got := parseDBusBool(tc.out); got != tc.want {
			t.Errorf("parseDBusBool(%q) = %v, want %v", tc.out, got, tc.want)
		}
	}
}

func TestTrayHostProbeFollowsInjectableSeam(t *testing.T) {
	app := newTestApp(t, alphaBeta()...)
	if app.trayHost == nil || !app.trayHost.Peek() {
		t.Fatal("trayHost signal should start optimistic (true)")
	}
	app.trayHostCheck = func() bool { return false }
	app.trayHost.Set(app.trayHostCheck())
	if app.trayHostOK() {
		t.Fatal("trayHostOK should follow the probe result")
	}
}
