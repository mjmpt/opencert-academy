package web

import (
	"bytes"
	"fmt"
	"html/template"
	"io/fs"
	"net/http"
	"net/url"
	"strings"
	"time"

	"opencertacademy.com/oca/internal/auth"
	"opencertacademy.com/oca/internal/content"
	"opencertacademy.com/oca/internal/i18n"
	"opencertacademy.com/oca/internal/store"
)

// Page is what every template receives.
type Page struct {
	View    string // template name, independent of localized URLs and page titles
	Lang    string
	Title   string
	User    *store.User
	CSRF    string
	Path    string // current path without the language prefix
	Private bool
	Theme   string // "system", "light" or "dark"
	Admin   bool   // signed-in user may open /admin/
	Flash   string // translated notice shown above the content
	Error   string // translated error shown above the content
	// Support is the donation page (Config.SupportURL); empty hides every
	// support link. SupportPop lets app.js show the support reminder on this
	// page (set in render for reading pages only, never during a simulation).
	Support    string
	SupportPop bool
	Local      bool // offline desktop app: profiles instead of accounts (Config.Local)
	Static     bool // browser edition: progress kept by static.js (Config.Static)
	Base       string
	Repo       string
	D          map[string]any
	// Static pages share the palette through the versioned app.js asset.
	Palette []paletteItem
}

// paletteItem is one row of the search palette: a course a learner can open.
type paletteItem struct {
	ID      string
	Code    string // exam code where known, otherwise the uppercased exam ID
	Name    string
	Vendor  string
	Aliases string `json:",omitempty"`
}

// supportPages are the templates on which the support reminder may appear:
// pages where someone is browsing or reading, not filling in a form or
// sitting a simulation.
var supportPages = map[string]bool{"home": true, "exam": true, "lesson": true, "result": true, "paths": true, "search": true, "my": true}

// SupportURL returns the donation page address when it is a plain https URL
// with a host, and "" otherwise.
func SupportURL(raw string) string {
	raw = strings.TrimSpace(raw)
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil {
		return ""
	}
	return u.String()
}

func (p *Page) T(key string, args ...any) string { return i18n.T(p.Lang, key, args...) }

// TN formats a count, using the key's "_one" variant for exactly one when the
// catalog has it ("1 lesson" rather than "1 lessons").
func (p *Page) TN(key string, n int) string {
	if n == 1 {
		if s := i18n.T(p.Lang, key+"_one", n); s != key+"_one" {
			return s
		}
	}
	return i18n.T(p.Lang, key, n)
}
func (p *Page) Dir() string      { return i18n.Dir(p.Lang) }
func (p *Page) HTMLLang() string { return i18n.HTMLLang(p.Lang) }
func (p *Page) Langs() []string  { return i18n.Supported }

// Only advertise existing translations to search engines. The language
// menu still offers every interface language, including English fallback.
func (p *Page) Alternates() []string {
	if langs, ok := p.D["lessonLangs"].([]string); ok {
		return langs
	}
	return p.Langs()
}

func (p *Page) L(path string) string { return "/" + p.Lang + path }

// Fact shows a registry value. The registry marks unknown values with English
// placeholders ("not stated ...", "to confirm"); those are shown translated.
func (p *Page) Fact(v fmt.Stringer) string {
	s := strings.TrimSpace(v.String())
	switch {
	case s == "", strings.HasPrefix(s, "not stated"), strings.HasPrefix(s, "not published"):
		return p.T("exam.not_stated")
	case strings.HasPrefix(s, "to confirm"):
		return p.T("exam.to_confirm")
	}
	return i18n.ExamFact(p.Lang, s)
}

// Known reports whether a registry value is a real value, not a placeholder.
func Known(v fmt.Stringer) bool {
	s := strings.TrimSpace(v.String())
	return s != "" && !strings.HasPrefix(s, "not stated") && !strings.HasPrefix(s, "to confirm") && !strings.HasPrefix(s, "not published")
}

func (s *Server) buildPalette() []paletteItem {
	items := []paletteItem{}
	for i := range s.lib.Registry.Exams {
		e := &s.lib.Registry.Exams[i]
		if !s.hasCourse(e) {
			continue
		}
		code := strings.ToUpper(e.ID)
		if Known(e.Code) {
			code = e.Code.String()
		}
		items = append(items, paletteItem{ID: e.ID, Code: code, Name: e.Name, Vendor: e.Vendor, Aliases: strings.Join(e.Aliases, " ")})
	}
	return items
}

func (s *Server) page(r *http.Request, titleKey string) *Page {
	l := langFrom(r)
	csrf, _ := r.Context().Value(keyCSRF).(string)
	p := &Page{
		Lang: l, User: userFrom(r), CSRF: csrf, Path: stripLang(r.URL.Path),
		Private: s.cfg.Private, Support: s.cfg.SupportURL, Local: s.cfg.Local,
		Static: s.cfg.Static, Base: s.cfg.Base, Repo: s.cfg.Repo, D: map[string]any{},
	}
	p.Admin = s.isAdmin(p.User)
	p.Theme = s.themeFor(r)
	p.Palette = s.palette
	if titleKey != "" {
		p.Title = i18n.T(l, titleKey)
	}
	return p
}

// Match the illustrations to the skills taught, using the same subject as
// the catalog filters unless the course has a more specific focus.
func (s *Server) scene(id string) string {
	switch id {
	case "ab-900", "sc-300", "github-admin", "sf-admin":
		return "identity"
	case "ai-103", "aip-c01", "ai-200", "dbx-genai", "dva-c03", "dva-c02", "gcp-pcd", "ckad", "lpi-web", "pl-900":
		return "applications"
	case "ai-300", "gcp-pmle", "databricks-machine-learning-professional":
		return "models"
	case "ccna-auto", "jncia-devops", "github-actions", "gitops-cgoa", "aws-devops-pro", "google-cloud-devops-pro", "lpi-devops-200", "cba":
		return "automation"
	case "juniper-jncis-sec", "sc-500", "aws-security-specialty", "gcp-pcse", "isc2-ccsp", "securityx", "sc-100", "cilium-cca":
		return "firewall"
	case "pcep", "pcap", "python-pcet", "python-pcpp1":
		return "python"
	case "linuxplus", "rhcsa", "lfcs", "az-802":
		return "systems"
	case "dp-900", "dp-700", "redis-associate", "gcp-pcdb", "gcp-pde", "aws-data-engineer", "google-data-practitioner", "databricks-data-engineer-associate", "nutanix-ncp-us":
		return "data"
	case "az-104", "soa-c03", "gcp-ace", "nutanix-nca", "nutanix-ncp-mci", "vmware-vvf-admin", "vmware-vcf-admin", "aplus":
		return "servers"
	case "kubernetes-kcsa":
		return "security"
	case "clf-c02", "gcp-cdl", "saa-c03", "az-305", "sap-c03", "gcp-pca", "vmware-vcf-architect":
		return "architecture"
	case "cka", "kcna", "cnpa", "cnpe", "terraform-004", "terraform-advanced":
		return "cluster"
	case "sc-200", "cbrops", "cysa", "pca-prom", "cncf-otca", "pl-300":
		return "monitor"
	}
	if s.lib.Paths != nil {
		if cert := s.lib.Paths.ForExam(id); cert != nil && len(cert.Domains) > 0 {
			return cert.Domains[0]
		}
	}
	return "workbench"
}

func (s *Server) parseTemplates() error {
	funcs := template.FuncMap{
		"asset":    s.asset,
		"scene":    s.scene,
		"browser":  func() bool { return s.cfg.Static },
		"objName":  s.lib.ObjectiveName,
		"examFact": i18n.ExamFact,
		"add":      func(a, b int) int { return a + b },
		"addf":     func(a, b float64) float64 { return a + b },
		"sub":      func(a, b int) int { return a - b },
		"mod":      func(a, b int) int { return a % b },
		"join":     strings.Join,
		"pct": func(a, b int) int {
			if b == 0 {
				return 0
			}
			return (200*a + b) / (2 * b)
		},
		"has": func(list []string, v string) bool {
			for _, x := range list {
				if x == v {
					return true
				}
			}
			return false
		},
		"paras":   func(s string) []string { return strings.Split(s, "\n\n") },
		"date":    func(t time.Time) string { return t.UTC().Format("2006-01-02 15:04 UTC") },
		"day":     func(t time.Time) string { return t.UTC().Format("2006-01-02") },
		"unixms":  func(t time.Time) int64 { return t.UnixMilli() },
		"upper":   strings.ToUpper,
		"known":   Known,
		"device":  Device,
		"themes":  func() []string { return store.Themes },
		"pwrules": func() []string { return auth.PasswordRules },
		// dict2 passes the page and one item to a sub-template.
		"dict2": func(p *Page, x any) map[string]any { return map[string]any{"P": p, "X": x} },
		// Language helpers: BCP 47 tag, native name and header label.
		"htmllang":      i18n.HTMLLang,
		"normalizeLang": content.NormalizeLang,
		"langname":      i18n.Name,
		"langshort":     i18n.Short,
		"langdir":       i18n.Dir,
	}
	pages, err := fs.Glob(templateFS, "templates/*.html")
	if err != nil {
		return err
	}
	s.tmpl = map[string]*template.Template{}
	for _, p := range pages {
		name := strings.TrimSuffix(strings.TrimPrefix(p, "templates/"), ".html")
		if name == "layout" {
			continue
		}
		t := template.New("").Funcs(funcs)
		for _, file := range []string{"templates/layout.html", p} {
			b, err := templateFS.ReadFile(file)
			if err != nil {
				return err
			}
			// Remove only the template's indentation before parsing. Never
			// minify the rendered HTML: lesson code and tables need whitespace.
			src := string(b)
			if s.cfg.Static {
				lines := strings.Split(src, "\n")
				for i, line := range lines {
					lines[i] = strings.TrimLeft(line, " \t")
				}
				src = strings.Join(lines, "\n")
			}
			if _, err := t.New(file).Parse(src); err != nil {
				return err
			}
		}
		s.tmpl[name] = t
	}
	return nil
}

func (s *Server) render(w http.ResponseWriter, status int, name string, p *Page) {
	t, ok := s.tmpl[name]
	if !ok {
		s.log.Error("missing template", "name", name)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	p.View = name
	p.SupportPop = p.Support != "" && status == http.StatusOK && supportPages[name]
	var buf bytes.Buffer
	if err := t.ExecuteTemplate(&buf, "layout", p); err != nil {
		s.log.Error("template", "name", name, "err", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	h := w.Header()
	h.Set("Content-Type", "text/html; charset=utf-8")
	h.Set("Cache-Control", "no-store")
	h.Set("Content-Language", i18n.HTMLLang(p.Lang))
	w.WriteHeader(status)
	w.Write(buf.Bytes())
}

// message renders a short page with a title and one paragraph.
func (s *Server) message(w http.ResponseWriter, r *http.Request, status int, titleKey, msgKey string, args ...any) {
	p := s.page(r, titleKey)
	p.D["msg"] = i18n.T(p.Lang, msgKey, args...)
	s.render(w, status, "message", p)
}

func (s *Server) notFound(w http.ResponseWriter, r *http.Request) {
	s.message(w, r, http.StatusNotFound, "error.title", "error.not_found")
}

func (s *Server) serverError(w http.ResponseWriter, r *http.Request, err error) {
	s.log.Error("server error", "path", r.URL.Path, "err", err)
	s.message(w, r, http.StatusInternalServerError, "error.title", "error.server")
}
