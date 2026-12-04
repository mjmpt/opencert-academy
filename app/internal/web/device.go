package web

import "strings"

// Device turns a User-Agent header into a short "Browser on OS" label for the
// session list. Product names are not translated. Unknown parts fall back to
// the first 40 characters of the header, so nothing is hidden from the user.
func Device(ua string) string {
	browser := ""
	for _, b := range []struct{ token, name string }{
		{"Edg/", "Edge"}, {"OPR/", "Opera"}, {"Firefox/", "Firefox"}, {"FxiOS/", "Firefox"},
		{"CriOS/", "Chrome"}, {"Chrome/", "Chrome"}, {"Safari/", "Safari"},
	} {
		if strings.Contains(ua, b.token) {
			browser = b.name
			break
		}
	}
	os := ""
	for _, o := range []struct{ token, name string }{
		{"Windows", "Windows"}, {"Android", "Android"}, {"iPhone", "iOS"}, {"iPad", "iPadOS"},
		{"Mac OS X", "macOS"}, {"CrOS", "ChromeOS"}, {"Linux", "Linux"},
	} {
		if strings.Contains(ua, o.token) {
			os = o.name
			break
		}
	}
	switch {
	case browser != "" && os != "":
		return browser + " · " + os
	case browser != "" || os != "":
		return browser + os
	}
	ua = strings.TrimSpace(ua)
	if len([]rune(ua)) > 40 {
		return string([]rune(ua)[:40]) + "…"
	}
	return ua
}
