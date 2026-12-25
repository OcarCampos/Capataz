package main

import (
	"net/url"
	"runtime"
	"strings"

	"github.com/EstebanForge/Capataz/internal/mods"
	"github.com/EstebanForge/Capataz/internal/services"
)

type navigationAction uint8

const (
	navAllow navigationAction = iota
	navLoadInPage
	navOpenPopup
	navOpenExternal
	navIgnore
)

func (a navigationAction) String() string {
	switch a {
	case navAllow:
		return "allow"
	case navLoadInPage:
		return "load_in_page"
	case navOpenPopup:
		return "open_popup"
	case navOpenExternal:
		return "open_external"
	case navIgnore:
		return "ignore"
	}
	return "unknown"
}

type navigationRequest struct {
	URL           string
	UserInitiated bool
	IsWindowOpen  bool
}

func isWebURL(rawURL string) bool {
	u, err := url.Parse(rawURL)
	return err == nil && (u.Scheme == "http" || u.Scheme == "https")
}

func isAuthURL(rawURL string) bool {
	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil || u.Scheme != "https" {
		return false
	}
	return isAuthHost(strings.ToLower(u.Hostname()))
}

func isAuthHost(host string) bool {
	switch host {
	case "accounts.google.com",
		"myaccount.google.com",
		"gds.google.com",
		"ogs.google.com",
		"accounts.youtube.com",
		"id.atlassian.com",
		"auth.atlassian.com",
		"login.microsoftonline.com",
		"login.live.com",
		"account.microsoft.com",
		"appleid.apple.com",
		"id.getharvest.com":
		return true
	}
	for _, suffix := range []string{".auth0.com", ".okta.com", ".oktapreview.com"} {
		if strings.HasSuffix(host, suffix) && len(host) > len(suffix) {
			return true
		}
	}
	return false
}

// decideNavigation resolves one navigation request against the Service's
// in-app hosts, common OAuth/SSO identity hosts, and its Mod's popup hosts.
func decideNavigation(spec services.Spec, mod *mods.Mod, req navigationRequest) navigationAction {
	return decideNavigationForOS(spec, mod, req, runtime.GOOS)
}

// decideNavigationForOS applies platform-aware navigation policy. On Linux,
// WebKitGTK's create-window signal often reports UserInitiated=false for
// target="_blank" and SPA window.open clicks, so external http/https
// window.open requests still open in the default browser.
func decideNavigationForOS(spec services.Spec, mod *mods.Mod, req navigationRequest, goos string) navigationAction {
	if req.IsWindowOpen {
		if mod != nil && mod.PopupAllowed(req.URL) {
			return navOpenPopup
		}
		if spec.InAppAllowed(req.URL) || isAuthURL(req.URL) {
			return navLoadInPage
		}
		if isWebURL(req.URL) && (req.UserInitiated || goos == "linux") {
			return navOpenExternal
		}
		return navIgnore
	}
	if !req.UserInitiated {
		return navAllow
	}
	if !isWebURL(req.URL) {
		return navAllow
	}
	if spec.InAppAllowed(req.URL) || isAuthURL(req.URL) {
		return navAllow
	}
	return navOpenExternal
}
