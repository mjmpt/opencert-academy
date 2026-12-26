package web

import (
	"html"
	"strings"
	"testing"

	"opencertacademy.com/oca/internal/i18n"
)

// Account help belongs to the hosted service. The browser site and desktop
// app teach learners how to keep progress in their actual storage location.
func TestHelpMatchesProgressStorage(t *testing.T) {
	browser := staticEnv(t).client()
	desktop := newLocalEnv(t).client()
	for _, lang := range i18n.Supported {
		root := "/" + lang + "/"
		for _, edition := range []struct {
			name     string
			source   *client
			expected []string
		}{
			{"browser", browser, []string{"static.progress_p", "static.progress_hint", "static.backup_p", "dash.start"}},
			{"desktop", desktop, []string{"profiles.l1", "profiles.progress_hint", "profiles.l3"}},
		} {
			resp, raw := edition.source.get(root)
			if resp.StatusCode != 200 {
				t.Errorf("%s %s returned %d", edition.name, lang, resp.StatusCode)
				continue
			}
			body := html.UnescapeString(raw)
			for _, key := range []string{"home.q4", "home.a4", "home.p4", "home.final_p"} {
				if strings.Contains(body, i18n.T(lang, key)) {
					t.Errorf("%s %s shows hosted account copy %s", edition.name, lang, key)
				}
			}
			for _, key := range append(edition.expected, "static.progress_question") {
				if !strings.Contains(body, i18n.T(lang, key)) {
					t.Errorf("%s %s missing %s", edition.name, lang, key)
				}
			}
			if edition.name == "browser" {
				_, tail, _ := strings.Cut(body, "id=\"faq\"")
				faq, _, _ := strings.Cut(tail, "</section>")
				if !strings.Contains(faq, "href=\""+root+"progress/\"") {
					t.Errorf("%s FAQ is missing the link to progress backups", lang)
				}
			}
		}
		_, notice := browser.get(root + "privacy/")
		for _, key := range []string{"oca:progress", "oca:labs", "oca:nickname", "oca:rail"} {
			if !strings.Contains(notice, key) {
				t.Errorf("%s browser privacy notice omits %s", lang, key)
			}
		}
	}
}
