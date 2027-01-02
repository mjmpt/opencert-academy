package content

import (
	"context"
	"errors"
	"fmt"
	"html"
	"io"
	"net"
	"net/http"
	"net/url"
	"path"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// AllowedSourceDomains are the vendor and standards domains a source URL may use.
// A subdomain of any entry is also accepted.
var AllowedSourceDomains = []string{
	// VMware Cloud Foundation and Nutanix infrastructure documentation.
	"www.broadcom.com", "docs.broadcom.com",
	"blogs.vmware.com", "www.nutanix.com",
	"learn.microsoft.com", "azure.microsoft.com", "microsoft.com",
	"aws.amazon.com", "docs.aws.amazon.com",
	"cloud.google.com", "services.google.com", "support.google.com",
	"safety.google", "ai.google", "gemma.ai",
	"cisco.com", "documentation.meraki.com", "docs.paloaltonetworks.com",
	"juniper.net",
	"hpe.com", "arubanetworks.com",
	"comptia.org",
	// ieee802.org is the IEEE 802 LAN/MAN standards committee site (working group pages).
	"rfc-editor.org", "datatracker.ietf.org", "nist.gov", "ieee.org", "ieee802.org",
	// Public security standards bodies and government guidance used by the Security+ track.
	"owasp.org", "mitre.org", "cisa.gov", "first.org",
	// Tool and industry-alliance documentation used by the CCNA track (cisco.com refuses automated link checks).
	"ansible.com", "wi-fi.org",
	// Security certification bodies and public frameworks used by the ISC2 and CyberOps tracks.
	"isc2.org", "cisecurity.org", "pcisecuritystandards.org", "europa.eu",
	// Vendor docs for Kubernetes and Linux tools cited by cloud administrator tracks.
	"kubernetes.io", "terraform.io", "hashicorp.com",
	// Official documentation of the analysis tools and Linux interfaces taught by the CyberOps track
	// (Linux man-pages project, Wireshark user guide, tcpdump manual).
	"man7.org", "wireshark.org", "tcpdump.org",
	// Operating system, device and standards docs for the CompTIA A+ and Network+ tracks,
	// and cloud security frameworks for ISC2 CCSP.
	"support.apple.com", "ubuntu.com", "kernel.org", "android.com", "usb.org", "bluetooth.com",
	"cloudsecurityalliance.org", "iso.org",
	// Developer track: language references and the certifying bodies (Python
	// Institute / OpenEDG, JS Institute, C++ Institute, Oracle), standards
	// (ECMAScript, ISO C++ working papers) and freeCodeCamp for Foundational C#.
	"python.org", "pythoninstitute.org", "openedg.org", "jsinstitute.org", "cppinstitute.org",
	"developer.mozilla.org", "tc39.es", "ecma-international.org", "nodejs.org",
	"oracle.com", "dev.java", "openjdk.org", "isocpp.org", "open-std.org", "freecodecamp.org",
	// AI providers' own docs (NVIDIA, Databricks, Juniper Mist).
	"nvidia.com", "databricks.com", "mist.com",
	// Linux+ and PenTest+ tool documentation.
	"gnu.org", "freedesktop.org", "systemd.io", "nmap.org", "kali.org", "metasploit.com",
	// Expansion round 2026-12-11: PeopleCert (ITIL), PMI (PMP), SAP (S/4HANA),
	// Red Hat (RHCSA), Linux Foundation and CNCF (CKA), ServiceNow and Salesforce.
	"peoplecert.org", "itil.com", "pmi.org", "sap.com", "redhat.com",
	"linuxfoundation.org", "cncf.io", "servicenow.com", "salesforce.com",
	// CKA lesson sources: Helm docs and the Gateway API reference under sigs.k8s.io.
	"helm.sh", "gateway-api.sigs.k8s.io",
	// RHCSA firewalld upstream man pages (docs.redhat.com answers the link checker with 403).
	"firewalld.org",
	// Network+ upstream manuals from ISC BIND and ESnet.
	"bind9.readthedocs.io", "software.es.net",
	// Certification bodies and official project documentation for new courses.
	"scrum.org", "scrumguides.org", "istqb.org", "sjsi.org", "isaca.org", "docs.github.com", "cli.github.com",
	"prometheus.io", "opentelemetry.io", "sre.google", "kyverno.io", "cilium.io", "opengitops.dev",
	"backstage.io", "istio.io", "redis.io", "kubernetes.github.io", "fluxcd.io", "argo-cd.readthedocs.io",
	"lpi.org", "docker.com", "git-scm.com", "w3.org", "whatwg.org", "jenkins.io", "docs.gitlab.com",
	// LPI DevOps tools, software licenses and the Redis Python client.
	"12factor.net", "agilemanifesto.org", "docs.fluentbit.io", "docs.opensearch.org", "docs.podman.io",
	"grafana.com", "opensource.org", "spdx.org", "redis.readthedocs.io",
	// LPI web development, Python testing and cloud native platform tools.
	"docs.npmjs.com", "expressjs.com", "sqlite.org", "coverage.readthedocs.io",
	"docs.crossplane.io", "argo-rollouts.readthedocs.io", "spiffe.io", "dora.dev", "book.kubebuilder.io",
	// LFCS manuals and CNPE software supply chain references.
	"chrony-project.org", "dnf5.readthedocs.io", "docs.openssl.org", "libvirt.org", "man.openbsd.org",
	"manpages.debian.org", "www.debian.org", "nginx.org", "oss.anchore.com", "sssd.io",
	"haproxy.com", "networkmanager.dev", "openssh.org",
	// Upstream reference documentation for the CKS course.
	"docs.sigstore.dev", "falco.org", "kubernetes-sigs.github.io", "trivy.dev", "netfilter.org", "slsa.dev", "spdx.dev",
	// FinOps Foundation framework, exam and FOCUS specification pages used by the FOCP track.
	"finops.org",
	// IAPP certification, exam store and FAQ pages used by the CIPP/E track.
	"iapp.org",
	// Council of Europe and European Court of Human Rights pages used by the CIPP/E track.
	"coe.int",
	// CompTIA Cloud+ track: the RPM Package Manager project and the GraphQL Foundation
	// reference for package formats and API integration styles named in CV0-004.
	"rpm.org", "graphql.org",
}

// ContentLanguages are the languages a content file may be written in. Course
// content exists only in languages the certifying vendor offers the exam in,
// so this list grows with the vendors' published exam languages, not with the
// site's UI languages (Hindi, Bengali and Urdu are UI only).
var ContentLanguages = map[string]bool{
	"en": true, "pt-br": true, "es": true,
	"ja": true, "zh-hans": true, "zh-hant": true, "ko": true,
	"de": true, "fr": true, "id": true, "ar": true, "it": true, "pl": true, "ru": true,
}

// LangOrder is the display order of languages (same as the site's language
// menu), used when listing which languages a course is available in.
var LangOrder = []string{"en", "es", "pt-br", "fr", "de", "it", "pl", "zh-hans", "hi", "ar", "bn", "ru", "ur", "id", "ja", "ko", "zh-hant"}

var validStatus = map[string]bool{"draft": true, "in-review": true, "published": true, "needs-recheck": true, "retired": true}
var validTypes = map[string]bool{"single": true, "multi": true, "fill": true}

// Problem is one rule broken by one file.
type Problem struct {
	Path string
	Msg  string
	// Warn marks a finding that needs a person to look at it but is not a
	// content error, such as a source behind a bot challenge.
	Warn bool
}

func (p Problem) String() string {
	if p.Warn {
		return p.Path + ": warning: " + p.Msg
	}
	return p.Path + ": " + p.Msg
}

// Check applies the publishing rules from docs/content-accuracy.md.
func (lib *Library) Check() []Problem {
	var out []Problem
	add := func(path, format string, a ...any) {
		out = append(out, Problem{Path: path, Msg: fmt.Sprintf(format, a...)})
	}

	seen := map[string]string{}
	common := func(path, kind, id, exam, version, lang, status, origin string, objs []string, srcs []Source, rv Review) {
		key := kind + "|" + id + "|" + lang
		if prev, ok := seen[key]; ok {
			add(path, "duplicate %s id %q for lang %s (also in %s)", kind, id, lang, prev)
		}
		seen[key] = path
		if id == "" {
			add(path, "missing id")
		}
		e := lib.Exam(exam)
		if e == nil {
			add(path, "exam %q is not in the registry", exam)
		} else if version != e.Version {
			add(path, "exam_version %q does not match the registry (%q)", version, e.Version)
		}
		if !ContentLanguages[lang] {
			add(path, "lang %q is not a content language", lang)
		} else if e != nil && len(e.ExamLanguages) > 0 && !e.OffersLang(lang) {
			add(path, "lang %q is not offered for exam %q in the registry", lang, exam)
		}
		if dirLang := contentPathLang(path); dirLang != "" && dirLang != lang {
			add(path, "content language directory %q does not match lang %q", dirLang, lang)
		}
		if !validStatus[status] {
			add(path, "status %q is not valid", status)
		}
		if origin != "human" && origin != "ai-draft" {
			add(path, "origin must be human or ai-draft, got %q", origin)
		}
		if len(objs) == 0 {
			add(path, "needs at least one objective_id")
		}
		for _, o := range objs {
			ref, ok := lib.objectives[o]
			if !ok {
				add(path, "objective %q is not in the registry", o)
			} else if ref.Exam != exam {
				add(path, "objective %q belongs to exam %s, not %s", o, ref.Exam, exam)
			}
		}
		if len(srcs) == 0 {
			add(path, "needs at least one source")
		}
		sourceURLs := make(map[string]bool, len(srcs))
		for _, s := range srcs {
			if sourceURLs[s.URL] {
				add(path, "duplicate source URL %q, combine its expect phrases", s.URL)
			}
			sourceURLs[s.URL] = true
			if msg := checkSourceURL(s.URL); msg != "" {
				add(path, "source %q: %s", s.URL, msg)
			}
			if strings.TrimSpace(s.Title) == "" {
				add(path, "source %q has no title", s.URL)
			}
			if _, err := time.Parse("2006-01-02", string(s.Checked)); err != nil {
				add(path, "source %q: checked must be a YYYY-MM-DD date", s.URL)
			}
		}
		if status == "published" {
			if rv.Expert.By == "" || rv.Second.By == "" {
				add(path, "published items need an expert and a second reviewer")
			} else if strings.EqualFold(rv.Expert.By, rv.Second.By) {
				add(path, "expert and second reviewer must be different people")
			}
		}
	}

	for _, e := range lib.Registry.Exams {
		if e.Archetype != "" && !ValidArchetypes[e.Archetype] {
			add("data/exams/"+e.ID+".yaml", "exam %q has unknown archetype %q", e.ID, e.Archetype)
		}
	}

	const maxRasterBytes = 85 * 1024 // 85 KB cap per crisp WebP/AVIF UI screenshot for GitHub Pages 1 GB budget
	const maxVectorBytes = 25 * 1024 // 25 KB cap per SVG/JSON asset
	for _, a := range lib.Assets {
		ext := strings.ToLower(path.Ext(a.Name))
		switch ext {
		case ".webp", ".avif":
			if len(a.Data) > maxRasterBytes {
				add(a.Path, "raster asset is %d bytes (max %d bytes for Pages budget)", len(a.Data), maxRasterBytes)
			}
		case ".svg", ".json":
			if len(a.Data) > maxVectorBytes {
				add(a.Path, "vector/data asset is %d bytes (max %d bytes for Pages budget)", len(a.Data), maxVectorBytes)
			}
		default:
			add(a.Path, "unsupported course asset format %q (use .avif, .webp, .svg or .json; raw PNG/JPG/video are blocked)", ext)
		}
	}

	seenWidgets := map[string]string{}
	usedAssets := map[string]bool{}
	for _, l := range lib.Lessons {
		common(l.Path, "lesson", l.ID, l.Exam, l.ExamVersion, l.Lang, l.Status, l.Origin, l.ObjectiveIDs, l.Sources, l.Review)
		if l.Archetype != "" && !ValidArchetypes[l.Archetype] {
			add(l.Path, "unknown lesson archetype %q", l.Archetype)
		}
		for _, wp := range l.WidgetProblems {
			add(l.Path, "%s", wp)
		}
		for _, wid := range l.WidgetIDs {
			wkey := l.Exam + "|" + l.Lang + "|" + wid
			if prev, dup := seenWidgets[wkey]; dup {
				add(l.Path, "duplicate widget id %q for %s/%s (also in %s)", wid, l.Exam, l.Lang, prev)
			}
			seenWidgets[wkey] = l.Path
		}
		for _, ref := range l.FigureRefs {
			usedAssets[ref] = true
			if _, ok := lib.CourseAssetByURL(ref); !ok {
				add(l.Path, "oca-figure references missing course asset %q", ref)
			}
		}
		if strings.TrimSpace(l.Title) == "" {
			add(l.Path, "missing title")
		}
		// A title quoted twice in YAML ("\"...\"") shows its quote marks on the site.
		if strings.HasPrefix(l.Title, `"`) && strings.HasSuffix(l.Title, `"`) {
			add(l.Path, "title is wrapped in literal quote marks")
		}
		// A summary stored as a list literal ("['...', '...']") renders its
		// brackets and quote marks verbatim on the lesson page and course outline.
		if strings.HasPrefix(strings.TrimSpace(l.Summary), "[") {
			add(l.Path, "summary is a list literal, join the sentences into plain text")
		}
	}
	// Catch unreferenced assets so unused screenshots never waste GitHub Pages space.
	for _, a := range lib.Assets {
		urlPath := "/static/course/" + a.Exam + "/" + a.Name
		if !usedAssets[urlPath] {
			add(a.Path, "unreferenced course asset %q (remove unused files to protect the 1 GB Pages budget)", urlPath)
		}
	}

	for _, q := range lib.Questions {
		common(q.Path, "question", q.ID, q.Exam, q.ExamVersion, q.Lang, q.Status, q.Origin, q.ObjectiveIDs, q.Sources, q.Review)
		if !validTypes[q.Type] {
			add(q.Path, "type %q is not supported yet (single, multi, fill)", q.Type)
		}
		if q.Question == "" {
			add(q.Path, "missing question text")
		}
		// Generator stubs that slip past the other rules ship a literal
		// placeholder stem or explanation to learners.
		scenario := strings.TrimRight(strings.TrimSpace(q.Scenario), ".?!。？！")
		if scenario != "" && scenario == strings.TrimRight(strings.TrimSpace(q.Question), ".?!。？！") {
			add(q.Path, "scenario duplicates the entire question")
		}
		if strings.EqualFold(strings.TrimSpace(q.Scenario), "placeholder scenario") {
			add(q.Path, "scenario is a placeholder stub")
		}
		if strings.HasPrefix(strings.ToLower(strings.TrimSpace(q.Question)), "placeholder?") {
			add(q.Path, "question text is a placeholder stub")
		}
		if strings.EqualFold(strings.TrimSpace(q.Explanation.Correct), "placeholder correct") {
			add(q.Path, "correct explanation is a placeholder stub")
		}
		opts := map[string]bool{}
		optionText := map[string]string{}
		for _, o := range q.Options {
			// Preserve case and internal spacing, which can matter in code.
			text := strings.TrimSpace(o.Text)
			if prev, dup := optionText[text]; dup {
				add(q.Path, "duplicate option text for %q and %q", prev, o.ID)
			}
			optionText[text] = o.ID
			if o.ID == "" || text == "" {
				add(q.Path, "option with empty id or text")
			}
			if strings.EqualFold(strings.TrimSpace(q.Question), text) {
				add(q.Path, "question text duplicates option %q", o.ID)
			}
			if opts[o.ID] {
				add(q.Path, "duplicate option id %q", o.ID)
			}
			opts[o.ID] = true
		}
		if len(q.Options) < 3 {
			add(q.Path, "needs at least three options")
		}
		if q.Withdrawn && !q.SavedAttemptsOnly {
			add(q.Path, "withdrawn question must be saved-attempts-only")
		}
		if q.Withdrawn && len(q.Answer) != 0 {
			add(q.Path, "withdrawn question must not have an answer")
		}
		if !q.Withdrawn && len(q.Answer) == 0 {
			add(q.Path, "missing answer")
		}
		if q.Withdrawn && strings.TrimSpace(q.Explanation.Correct) == "" {
			add(q.Path, "withdrawn question needs a correction explanation")
		}
		if !q.Withdrawn && q.Type == "single" && len(q.Answer) != 1 {
			add(q.Path, "single-answer item has %d answers", len(q.Answer))
		}
		if !q.Withdrawn && q.Type == "multi" && len(q.Answer) < 2 {
			add(q.Path, "multi-answer item needs two or more answers")
		}
		if q.Fill() {
			// The typed answer is matched against option texts, so two options
			// must never read the same once normalized, and an accepted
			// spelling must not be the text of a wrong option.
			if len(q.Answer) != 1 {
				add(q.Path, "fill item has %d answers (needs one)", len(q.Answer))
			}
			seen := map[string]string{}
			for _, o := range q.Options {
				n := q.FillNorm(o.Text)
				if prev, dup := seen[n]; dup {
					add(q.Path, "fill options %q and %q read the same", prev, o.ID)
				}
				seen[n] = o.ID
				if len([]rune(n)) > 80 {
					add(q.Path, "fill option %q is longer than 80 characters", o.ID)
				}
			}
			for _, a := range q.Accept {
				if id, ok := seen[q.FillNorm(a)]; ok && len(q.Answer) == 1 && id != q.Answer[0] {
					add(q.Path, "accepted spelling %q is the text of wrong option %q", a, id)
				}
			}
		} else if len(q.Accept) > 0 {
			add(q.Path, "accept is only used by fill items")
		}
		correct := map[string]bool{}
		for _, a := range q.Answer {
			if !opts[a] {
				add(q.Path, "answer %q is not an option", a)
			}
			if correct[a] {
				add(q.Path, "duplicate answer %q", a)
			}
			correct[a] = true
		}
		for id, reason := range q.Explanation.Wrong {
			if opts[strings.TrimSpace(reason)] {
				add(q.Path, "wrong explanation for %q contains only an option ID", id)
			}
			if !opts[id] {
				add(q.Path, "wrong explanation for unknown option %q", id)
			} else if correct[id] {
				add(q.Path, "correct option %q also has a wrong explanation", id)
			}
		}
		if strings.TrimSpace(q.Explanation.Correct) == "" {
			add(q.Path, "missing explanation for the correct answer")
		} else if opts[strings.TrimSpace(q.Explanation.Correct)] {
			add(q.Path, "correct explanation contains only an option ID")
		}
		for id := range opts {
			if !correct[id] && strings.TrimSpace(q.Explanation.Wrong[id]) == "" {
				add(q.Path, "wrong option %q has no explanation", id)
			}
		}
	}
	// A translation must keep the English item's option IDs and answer, because
	// scoring always uses the English answer key.
	for _, q := range lib.Questions {
		if q.Lang == "en" {
			continue
		}
		base := lib.Question(q.ID, "en")
		if base == nil || base.Lang != "en" {
			add(q.Path, "translation has no English item with id %q", q.ID)
			continue
		}
		if !sameIDs(optionIDs(q.Options), optionIDs(base.Options)) || !sameIDs(q.Answer, base.Answer) {
			add(q.Path, "translation options or answer differ from %s", base.Path)
		}
		// Fill answers are code, commands or names: the typed text is scored
		// against the English item, so a translation keeps every option text.
		if base.Fill() {
			bt := map[string]string{}
			for _, o := range base.Options {
				bt[o.ID] = o.Text
			}
			for _, o := range q.Options {
				if t, ok := bt[o.ID]; ok && t != o.Text {
					add(q.Path, "fill option %q must keep the English text %q", o.ID, t)
				}
			}
		}
	}
	for _, l := range lib.Lessons {
		if l.Lang != "en" {
			if base := lib.Lesson(l.Exam, l.ID, "en"); base == nil || base.Lang != "en" {
				add(l.Path, "translation has no English lesson with id %q", l.ID)
			}
		}
	}
	lib.checkIntros(add)
	sort.SliceStable(out, func(i, j int) bool { return out[i].Path < out[j].Path })
	return out
}

func optionIDs(opts []Option) []string {
	var ids []string
	for _, o := range opts {
		ids = append(ids, o.ID)
	}
	return ids
}

func sameIDs(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	m := map[string]int{}
	for _, x := range a {
		m[x]++
	}
	for _, x := range b {
		m[x]--
	}
	for _, v := range m {
		if v != 0 {
			return false
		}
	}
	return true
}

func checkSourceURL(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return "not a valid URL"
	}
	if u.User != nil || (u.Port() != "" && u.Port() != "443") {
		return "source must not include credentials or a nonstandard port"
	}
	if u.Scheme != "https" {
		return "must use https"
	}
	// These pages share a host with user-generated content.
	// Approve only the reviewed project pages and the Nutanix employee guide.
	switch raw {
	case "https://next.nutanix.com/how-it-works-22/running-nutanix-cluster-check-log-collector-using-prism-web-console-37399",
		"https://github.com/cncf/curriculum/blob/main/cks/README.md",
		"https://github.com/actions/runner-images/blob/main/README.md",
		"https://github.com/SELinuxProject/selinux-notebook/blob/main/src/policy_config_files.md",
		"https://postgres-operator.readthedocs.io/en/latest/reference/cluster_manifest/",
		"https://raw.githubusercontent.com/meraki/openapi/fb8015cc0f90d2c687af9ff0a7b2d13a672a4db6/openapi/spec3.json",
		"https://github.com/GoogleContainerTools/distroless":
		return ""
	}
	if !allowedHost(u.Hostname()) {
		return "domain is not on the allowed vendor list"
	}
	return ""
}

func allowedHost(h string) bool {
	h = strings.ToLower(h)
	for _, d := range AllowedSourceDomains {
		if h == d || strings.HasSuffix(h, "."+d) {
			return true
		}
	}
	return false
}

// CheckLinks groups citations by source URL before requesting each page. It reports pages that do
// not answer 200 and pages missing a phrase listed in the source's expect
// field. A few requests run at a time to stay polite to vendor sites.
func (lib *Library) CheckLinks(ctx context.Context, client *http.Client) []Problem {
	type use struct {
		path   string
		expect []string
		body   string
	}
	users := map[string][]use{}
	add := func(path string, srcs []Source, body string) {
		for _, s := range srcs {
			users[s.URL] = append(users[s.URL], use{path, s.Expect, body})
		}
	}
	for _, l := range lib.Lessons {
		add(l.Path, l.Sources, l.reviewText)
	}
	for _, q := range lib.Questions {
		var body string
		if requiresReview(q.Exam, q.Lang) {
			body = questionText(q)
		}
		add(q.Path, q.Sources, body)
	}
	for _, in := range lib.introList {
		var body string
		if requiresReview(in.Exam, in.Lang) {
			body = reTag.ReplaceAllString(string(in.HTML), " ")
		}
		add(in.Path, in.Sources, body)
	}
	var (
		mu        sync.Mutex
		out       []Problem
		wg        sync.WaitGroup
		sem       = make(chan struct{}, 16)
		hosts     = make(map[string]chan struct{})
		completed int
	)
	// Acquire host capacity first so one slow vendor cannot occupy all slots.
	portal := newServiceNowPortal(ctx, client)
	for u, uses := range users {
		parsed, err := url.Parse(u)
		if err != nil {
			mu.Lock()
			completed++
			out = append(out, Problem{Path: uses[0].path, Msg: err.Error()})
			mu.Unlock()
			continue
		}
		host := strings.ToLower(parsed.Hostname())
		if hosts[host] == nil {
			hosts[host] = make(chan struct{}, 3)
		}
		slots := hosts[host]
		wg.Add(1)
		go func(u string, uses []use) {
			defer wg.Done()
			select {
			case slots <- struct{}{}:
			case <-ctx.Done():
				return
			}
			defer func() { <-slots }()
			select {
			case sem <- struct{}{}:
			case <-ctx.Done():
				return
			}
			defer func() { <-sem }()
			if ctx.Err() != nil {
				return
			}
			status, text, challenge, err := fetchPageInfo(ctx, client, u)
			if err == nil && status == http.StatusOK && strings.HasPrefix(u, serviceNowDocs+"/r/") && strings.Contains(text, "loading application") && strings.Contains(text, "javascript") {
				status, text, challenge, err = portal(parsed.Path)
			}
			if ctx.Err() != nil {
				return
			}
			var found []Problem
			// A vendor block affects the whole URL. Keep file-level detail for
			// content errors, but report a shared availability warning once.
			warn := func(msg string) {
				found = append(found, Problem{Path: uses[0].path, Msg: fmt.Sprintf("source %s %s (references: %d)", u, msg, len(uses)), Warn: true})
			}
			switch {
			case errors.Is(err, errDevNetHome):
				warn("returned the Cisco DevNet homepage again, verify the article and expected phrases in a browser")
			case status == http.StatusAccepted:
				detail := "answered 202 after retries"
				if err != nil {
					detail = err.Error()
				}
				found = append(found, Problem{Path: uses[0].path, Msg: fmt.Sprintf("source %s %s (references: %d)", u, detail, len(uses))})
			case challenge && status != http.StatusOK:
				warn(fmt.Sprintf("answered %d with an access challenge, check in a browser", status))
			case err == nil && status == http.StatusOK && host == "help.salesforce.com" &&
				parsed.Path == "/s/articleView" && text == "salesforce help loading × sorry to interrupt css error refresh":
				warn("returned the Salesforce Help JavaScript shell, verify the rendered article and expected phrases in a browser")
			case err != nil && isTimeout(err):
				warn(fmt.Sprintf("timed out after retries, re-check later: %v", err))
			case err != nil:
				for _, x := range uses {
					found = append(found, Problem{Path: x.path, Msg: fmt.Sprintf("source %s: %v", u, err)})
				}
			case status >= 500 || status == http.StatusTooManyRequests:
				warn(fmt.Sprintf("answered %d after retries, re-check later", status))
			case status != http.StatusOK:
				for _, x := range uses {
					found = append(found, Problem{Path: x.path, Msg: fmt.Sprintf("source %s answered %d", u, status)})
				}
			default:
				var passages map[string]bool
				for _, x := range uses {
					if x.body != "" {
						if passages == nil {
							passages = sourcePassages(text)
						}
						if phrase := copiedPassage(passages, x.body); phrase != "" {
							found = append(found, Problem{Path: x.path, Msg: fmt.Sprintf("rewrite %d+ consecutive source words starting %q from %s", overlapWords, phrase, u)})
						}
					}
					for _, e := range x.expect {
						if !strings.Contains(text, normalize(e)) {
							found = append(found, Problem{Path: x.path, Msg: fmt.Sprintf("source %s does not contain %q", u, e)})
						}
					}
				}
			}
			mu.Lock()
			completed++
			out = append(out, found...)
			mu.Unlock()
		}(u, uses)
	}
	wg.Wait()
	if ctx.Err() != nil && completed < len(users) {
		out = append(out, Problem{Path: "links", Msg: fmt.Sprintf("incomplete check: %d of %d source URLs checked (%v)", completed, len(users), ctx.Err())})
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Path < out[j].Path })
	return out
}

var (
	reScript = regexp.MustCompile(`(?is)<(script|style)[^>]*>.*?</(script|style)>`)
	reTag    = regexp.MustCompile(`(?s)<[^>]+>`)
	reSpace  = regexp.MustCompile(`\s+`)
)

// normalize lowercases, unescapes entities and collapses whitespace, so a
// phrase matches whatever line breaks or markup the page uses.
func normalize(s string) string {
	s = html.UnescapeString(s)
	s = strings.NewReplacer(" ", " ", "’", "'", "‘", "'", "“", `"`, "”", `"`).Replace(s)
	return strings.TrimSpace(reSpace.ReplaceAllString(strings.ToLower(s), " "))
}

// isTimeout reports whether err is a network timeout or a deadline hit while
// waiting for the server (not a refused connection or a bad URL).
func isTimeout(err error) bool {
	var ne net.Error
	return errors.As(err, &ne) && ne.Timeout() || errors.Is(err, context.DeadlineExceeded)
}

// retryWait sets the base delay for transient errors when the site sends no
// usable Retry-After header. Tests shorten it.
var retryWait = 20 * time.Second

var errDevNetHome = errors.New("Cisco DevNet returned its homepage instead of the requested article")

// DevNet can serve its landing page with HTTP 200 for unrelated articles.
// Require both homepage markers. An actual article missing an expected
// phrase must still fail, as must an ordinary HTTP error.
func devNetHome(u string, body string) bool {
	const root = "https://developer.cisco.com/"
	return u != root && strings.HasPrefix(u, root) &&
		strings.Contains(body, `<link rel="canonical" href="`+root+`">`) &&
		strings.Contains(body, "<title>Cisco DevNet:")
}

// Exact English editions from the EU Publications Office, resolved by CELEX
// ID. EUR-Lex sometimes returns 202 instead of the document on hosted runners.
// Only use the matching edition after retries. A 404 or a changed passage on
// the cited page must still fail. Never substitute the original 2002 text for
// the amended directive.
var euEditions = map[string]string{
	"https://eur-lex.europa.eu/eli/dir/2016/680/oj":                        "182703d1-11bd-11e6-ba9a-01aa75ed71a1.0006.03/DOC_1", // 32016L0680
	"https://eur-lex.europa.eu/eli/dir/2019/1937/oj/eng":                   "cc54a8ef-1036-11ea-8c1f-01aa75ed71a1.0006.02/DOC_1", // 32019L1937
	"https://eur-lex.europa.eu/eli/dec_impl/2021/914/oj/eng":               "55862dbf-c72b-11eb-a925-01aa75ed71a1.0006.03/DOC_1", // 32021D0914
	"https://eur-lex.europa.eu/eli/treaty/teu_2016/art_15/oj/eng":          "4c0ab559-f921-4101-b6bd-0a11cd3c544e.0005.01/DOC_1", // 12016M015
	"https://eur-lex.europa.eu/eli/treaty/teu_2016/art_48/oj/eng":          "0db82aa0-bca0-4694-bf7a-26e0750cd931.0005.01/DOC_1", // 12016M048
	"https://eur-lex.europa.eu/eli/reg/2016/679/oj":                        "3e485e15-11bd-11e6-ba9a-01aa75ed71a1.0006.03/DOC_1", // 32016R0679
	"https://eur-lex.europa.eu/eli/reg/2018/1725/oj":                       "999029ee-ed62-11e8-b690-01aa75ed71a1.0006.03/DOC_1", // 32018R1725
	"https://eur-lex.europa.eu/eli/dir/2002/58/2009-12-19/eng":             "6def8269-d337-4373-83c1-8c57678fc93f.0006.03/DOC_3", // 02002L0058-20091219
	"https://eur-lex.europa.eu/legal-content/EN/TXT/?uri=CELEX:12012P/TXT": "20e2519e-c2d9-4b23-86ed-7b65a7dd81ec.0020.03/DOC_1",
	"https://eur-lex.europa.eu/legal-content/EN/TXT/?uri=CELEX:12012M/TXT": "2bf140bf-a3f8-4ab2-b506-fd71826e6da6.0023.01/DOC_1",
	"https://eur-lex.europa.eu/legal-content/EN/TXT/?uri=CELEX:12012E/TXT": "ccccda77-8ac2-4a25-8e66-a5827ecd3459.0034.01/DOC_1",
}

// fetchPageInfo fetches u. A 202, 429 or server error is retried up to three times, waiting
// for Retry-After (capped at one minute). challenge is true when the site
// answered with a bot challenge page (Cloudflare marks these with the
// cf-mitigated header), so the link could not be checked automatically.
func fetchPageInfo(ctx context.Context, client *http.Client, u string) (status int, text string, challenge bool, err error) {
	status, body, challenge, err := fetchRaw(ctx, client, u)
	if edition := euEditions[u]; status == http.StatusAccepted && err == nil && edition != "" {
		mirror := "https://publications.europa.eu/resource/cellar/" + edition
		status, body, challenge, err = fetchRaw(ctx, client, mirror)
		if err != nil || status != http.StatusOK || challenge {
			return http.StatusAccepted, "", false, fmt.Errorf("answered 202 after retries, EU Publications Office %s failed (status %d, challenge %t, error %v)", mirror, status, challenge, err)
		}
	}
	if err == nil && status == http.StatusOK && devNetHome(u, body) {
		select {
		case <-ctx.Done():
			return 0, "", false, ctx.Err()
		case <-time.After(min(retryWait, 3*time.Second)):
		}
		status, body, challenge, err = fetchRaw(ctx, client, u)
		if err == nil && status == http.StatusOK && devNetHome(u, body) {
			return status, "", false, errDevNetHome
		}
	}
	if err != nil {
		return status, "", challenge, err
	}
	t := reScript.ReplaceAllString(body, " ")
	t = reTag.ReplaceAllString(t, " ")
	text = normalize(t)
	// CloudFront and Akamai can return an access block without cf-mitigated.
	// Keep ordinary 403 responses as errors.
	if status == http.StatusForbidden && (strings.Contains(text, "the request could not be satisfied. request blocked.") ||
		(strings.Contains(text, "access denied") && strings.Contains(text, "you don't have permission to access") && strings.Contains(text, "errors.edgesuite.net"))) {
		challenge = true
	}
	return status, text, challenge, nil
}

func fetchRaw(ctx context.Context, client *http.Client, u string) (int, string, bool, error) {
	for attempt := 0; ; attempt++ {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
		if err != nil {
			return 0, "", false, err
		}
		req.Header.Set("User-Agent", "OpenCertAcademy-linkcheck/1.0")
		resp, err := client.Do(req)
		if err != nil {
			if isTimeout(err) && attempt < 2 && ctx.Err() == nil {
				select {
				case <-ctx.Done():
					return 0, "", false, ctx.Err()
				case <-time.After(retryWait * time.Duration(attempt+1)):
				}
				continue
			}
			return 0, "", false, err
		}
		if (resp.StatusCode == http.StatusAccepted || resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500) && attempt < 3 {
			wait := retryWait * time.Duration(attempt+1)
			if resp.StatusCode == http.StatusAccepted {
				wait = min(retryWait, 2*time.Second) * time.Duration(attempt+1)
			}
			if s, perr := strconv.Atoi(strings.TrimSpace(resp.Header.Get("Retry-After"))); perr == nil && s >= 0 {
				wait = time.Duration(min(s, 60)) * time.Second
			}
			if wait > time.Minute {
				wait = time.Minute
			}
			resp.Body.Close()
			select {
			case <-ctx.Done():
				return resp.StatusCode, "", false, ctx.Err()
			case <-time.After(wait):
			}
			continue
		}
		challenge := strings.EqualFold(resp.Header.Get("cf-mitigated"), "challenge")
		body, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
		resp.Body.Close()
		if err != nil {
			return resp.StatusCode, "", challenge, err
		}
		return resp.StatusCode, string(body), challenge, nil
	}
}
