package main

import (
	"net/url"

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

// decideNavigation resolves one navigation request against the Service's
// in-app hosts and its Mod's popup hosts. window.open() requests and
// Page.OnWillNavigate events follow different policies: window.open() has
// no automatic path (popups spawned by scripts stay inert), while
// OnWillNavigate must never break OAuth/SSO redirects that the page starts
// on its own.
func decideNavigation(spec services.Spec, mod *mods.Mod, req navigationRequest) navigationAction {
	if req.IsWindowOpen {
		if mod != nil && mod.PopupAllowed(req.URL) {
			return navOpenPopup
		}
		if spec.InAppAllowed(req.URL) {
			return navLoadInPage
		}
		if req.UserInitiated && isWebURL(req.URL) {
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
	if spec.InAppAllowed(req.URL) {
		return navAllow
	}
	return navOpenExternal
}
