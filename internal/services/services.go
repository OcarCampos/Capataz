package services

import (
	"fmt"
	"net/url"
	"regexp"
	"runtime"
	"strconv"
	"strings"
)

// Spec describes one service container instance.
type Spec struct {
	ID          string
	Name        string
	URL         string
	UserAgent   string
	Options     map[string]string
	InAppHosts  []string
	Disabled    bool
	ModDisabled bool
	// AdBlock overrides the app ad blocking setting when non-nil.
	AdBlock *bool
}

// EffectiveAdBlock reports whether ad blocking applies to this service.
func (s Spec) EffectiveAdBlock(global bool) bool {
	if s.AdBlock != nil {
		return *s.AdBlock
	}
	return global
}

// InAppAllowed reports whether rawURL should navigate inside this service's
// webview instead of opening in the default OS browser.
func (s Spec) InAppAllowed(rawURL string) bool {
	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil || u.Scheme != "https" {
		return false
	}
	host := strings.ToLower(u.Hostname())
	if host == "" {
		return false
	}
	if svcURL, err := url.Parse(s.ResolvedURL()); err == nil && strings.ToLower(svcURL.Hostname()) == host {
		return true
	}
	for _, h := range s.InAppHosts {
		h = strings.ToLower(strings.TrimSpace(h))
		if h == host {
			return true
		}
		if strings.HasPrefix(h, "*.") && strings.HasSuffix(host, h[1:]) {
			return true
		}
	}
	return false
}

// SessionName returns the persistent MyGo session identifier for this service.
func (s Spec) SessionName() string {
	return "svc-" + s.ID
}

// ResolvedURL substitutes service options into the URL template.
// It returns an empty string while a placeholder is unresolved.
func (s Spec) ResolvedURL() string {
	u := s.URL
	for k, v := range s.Options {
		u = strings.ReplaceAll(u, "{{"+k+"}}", v)
	}
	if strings.Contains(u, "{{") {
		return ""
	}
	return u
}

// ValidateOptions checks that option values used in the URL host template are
// valid hostname labels, so an option cannot move the resolved origin.
func (s Spec) ValidateOptions() error {
	hostPart := s.URL
	if i := strings.Index(hostPart, "://"); i >= 0 {
		hostPart = hostPart[i+3:]
	}
	if i := strings.IndexAny(hostPart, "/?#"); i >= 0 {
		hostPart = hostPart[:i]
	}
	for _, name := range Placeholders(hostPart) {
		v := strings.TrimSpace(s.Options[name])
		if v == "" {
			continue
		}
		if !hostnameLabelRe.MatchString(v) {
			return fmt.Errorf("option %q value %q is not a valid hostname label", name, v)
		}
	}
	return nil
}

// EffectiveUserAgent returns the spec's user agent, then the app default,
// then the platform default.
func (s Spec) EffectiveUserAgent(appDefault string) string {
	if s.UserAgent != "" {
		return s.UserAgent
	}
	if appDefault != "" {
		return appDefault
	}
	return DefaultUserAgent()
}

// SafariMacUserAgent is the Safari 27.3 user agent reported on macOS.
const SafariMacUserAgent = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.3 Safari/605.1.15"

// MaxIdleSuspendMinutes caps auto-hibernate to 7 days to avoid duration overflow.
const MaxIdleSuspendMinutes = 10080

// LinuxWebKitUserAgent is the WebKitGTK-compatible user agent reported on Linux.
const LinuxWebKitUserAgent = "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.3 Safari/605.1.15"

// DefaultUserAgent returns the platform-appropriate default user agent.
func DefaultUserAgent() string {
	return DefaultUserAgentForOS(runtime.GOOS)
}

// DefaultUserAgentForOS returns the default user agent for the given GOOS.
// WebKitGTK on Linux uses AppleWebKit; reporting an X11+Safari hybrid causes
// strict web apps such as Discord to stall, so SafariMacUserAgent is kept as
// the default across platforms unless overridden in config.
func DefaultUserAgentForOS(goos string) string {
	return SafariMacUserAgent
}

// Default returns the starter Services used when services.json is absent.
// It keeps the original built-ins so upgrades do not lose rail entries.
func Default() []Spec {
	return []Spec{
		catalogSpec("gmail"),
		catalogSpec("whatsapp"),
		legacySpec("gmail-2"),
		catalogSpec("slack"),
		catalogSpec("asana-harvest"),
		catalogSpec("harvest"),
	}
}

var (
	hostnameLabelRe = regexp.MustCompile(`^[A-Za-z0-9]([A-Za-z0-9-]{0,61}[A-Za-z0-9])?$`)
	prefixBadgeRe   = regexp.MustCompile(`^[\s•●·*!-]*[\(\[](\d{1,3})\+?[\)\]]`)
	inboxBadgeRe    = regexp.MustCompile(`(?i)\b(?:inbox|my tasks)\s*\((\d{1,3})\+?\)`)
)

// ParseUnreadCount extracts an unread badge count from common web service titles.
func ParseUnreadCount(title string) int {
	t := strings.TrimSpace(title)
	if t == "" {
		return 0
	}
	if m := prefixBadgeRe.FindStringSubmatch(t); len(m) == 2 {
		n, err := strconv.Atoi(m[1])
		if err == nil && n > 0 {
			return n
		}
		return 0
	}
	if m := inboxBadgeRe.FindStringSubmatch(t); len(m) == 2 {
		n, err := strconv.Atoi(m[1])
		if err == nil && n > 0 {
			return n
		}
	}
	return 0
}

func parseVmRSSKB(status string) (int64, bool) {
	st, ok := parseProcStatus(status)
	return st.rssKB, ok && st.hasRSS
}

type procStatus struct {
	ppid   int
	rssKB  int64
	hasRSS bool
}

func parseProcStatus(status string) (procStatus, bool) {
	var st procStatus
	found := false
	for _, line := range strings.Split(status, "\n") {
		switch {
		case strings.HasPrefix(line, "PPid:"):
			fields := strings.Fields(line)
			if len(fields) >= 2 {
				if p, err := strconv.Atoi(fields[1]); err == nil && p >= 0 {
					st.ppid = p
					found = true
				}
			}
		case strings.HasPrefix(line, "VmRSS:"):
			fields := strings.Fields(line)
			if len(fields) >= 2 {
				if kb, err := strconv.ParseInt(fields[1], 10, 64); err == nil && kb >= 0 {
					st.rssKB = kb
					st.hasRSS = true
					found = true
				}
			}
		}
	}
	return st, found
}

func sumProcessTreeRSSKB(rootPID int, procs map[int]procStatus) (int64, bool) {
	if rootPID <= 0 {
		return 0, false
	}
	if _, ok := procs[rootPID]; !ok {
		return 0, false
	}
	children := make(map[int][]int, len(procs))
	for pid, st := range procs {
		if st.ppid > 0 && st.ppid != pid {
			children[st.ppid] = append(children[st.ppid], pid)
		}
	}
	seen := map[int]struct{}{rootPID: {}}
	queue := []int{rootPID}
	var total int64
	hasAny := false
	for len(queue) > 0 {
		pid := queue[0]
		queue = queue[1:]
		if st, ok := procs[pid]; ok && st.hasRSS {
			total += st.rssKB
			hasAny = true
		}
		for _, child := range children[pid] {
			if _, dup := seen[child]; dup {
				continue
			}
			seen[child] = struct{}{}
			queue = append(queue, child)
		}
	}
	return total, hasAny && total > 0
}

// SumUniqueRSSKB totals resident memory in KiB across distinct positive PIDs.
func SumUniqueRSSKB(pids []int) int64 {
	return sumUniqueRSSKB(pids, ProcessRSSKB)
}

func sumUniqueRSSKB(pids []int, read func(int) (int64, bool)) int64 {
	seen := make(map[int]struct{}, len(pids))
	var total int64
	for _, pid := range pids {
		if pid <= 0 {
			continue
		}
		if _, ok := seen[pid]; ok {
			continue
		}
		seen[pid] = struct{}{}
		if kb, ok := read(pid); ok {
			total += kb
		}
	}
	return total
}

// FormatMB rounds KiB to the nearest mebibyte for display.
func FormatMB(kb int64) string {
	if kb <= 0 {
		return "0 MB"
	}
	mb := (kb + 512) / 1024
	return fmt.Sprintf("%d MB", mb)
}

// ShortURL formats a URL for single-line status display by stripping queries when long.
func ShortURL(raw string, maxLen int) string {
	if raw == "" || maxLen <= 0 || len(raw) <= maxLen {
		return raw
	}
	s := raw
	if u, err := url.Parse(raw); err == nil && u.Host != "" {
		s = u.Host + u.Path
	}
	if len(s) <= maxLen {
		return s
	}
	if maxLen <= 3 {
		return s[:maxLen]
	}
	return s[:maxLen-3] + "..."
}
