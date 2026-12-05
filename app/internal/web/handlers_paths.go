package web

import (
	"net/http"
	"sort"

	"opencertacademy.com/oca/internal/content"
)

// Certification paths (goals 10 and 11): a public page that shows each
// vendor's certifications as a track from entry to expert, shaped by the
// visitor's choice of role or vendor, with our suggested next steps and the
// adjacent areas that help the chosen role. Everything is plain server-rendered
// HTML: role and vendor choices are links, so the page works without
// JavaScript and as one static page per choice.

// pathStep is one certification with the link we offer for it: our course when
// we have one, otherwise the vendor's page.
type pathStep struct {
	C        *content.PathCert
	Href     string
	External bool
	Course   bool
}

// pathTile is a certification on a vendor track.
type pathTile struct {
	pathStep
	State string // "on" (in the chosen role or no role chosen) or "adj" (adjacent area)
	Start bool   // the suggested first course on this track
	Next  []*content.PathCert
}

type pathLevel struct {
	Level int
	Tiles []pathTile
}

type pathTrack struct {
	Vendor  string
	Slug    string
	Levels  []pathLevel // always four, foundational to expert
	Total   int
	Courses int
	On      int // certifications in the chosen role (not only adjacent)
}

type pathChoice struct {
	ID       string // role id or vendor name; empty for "all"
	Href     string
	Selected bool
	Domains  []string
	Courses  int
}

type pathAdj struct {
	From  string
	To    string
	Steps []pathStep
}

// step builds the link for one certification.
func (s *Server) step(p *Page, c *content.PathCert) pathStep {
	st := pathStep{C: c}
	if c.Exam != "" {
		if e := s.lib.Exam(c.Exam); e != nil && s.hasCourse(e) {
			st.Href, st.Course = p.L("/exams/"+c.Exam+"/"), true
			return st
		}
	}
	st.Href, st.External = c.URL, true
	return st
}

func (s *Server) paths(w http.ResponseWriter, r *http.Request) {
	p := s.page(r, "paths.title")
	ps := s.lib.Paths
	if ps == nil {
		http.NotFound(w, r)
		return
	}
	q := r.URL.Query()
	role := ps.Role(q.Get("role"))
	vendor := ""
	for _, v := range ps.Vendors() {
		if v == q.Get("vendor") {
			vendor = v
		}
	}
	if vendor != "" {
		role = nil // one choice at a time, as on the static site
	}

	// Which certifications are shown and how they are marked.
	state := func(c *content.PathCert) string {
		if vendor != "" {
			if c.Vendor == vendor {
				return "on"
			}
			return ""
		}
		if role == nil {
			return "on"
		}
		for _, d := range role.Domains {
			if c.InDomain(d) {
				return "on"
			}
		}
		for _, d := range role.Adjacent {
			if c.InDomain(d) {
				return "adj"
			}
		}
		return ""
	}

	// Role and vendor choices.
	courseCount := map[string]int{}
	for _, c := range ps.Certs {
		if s.step(p, c).Course {
			courseCount[c.Vendor]++
		}
	}
	roles := []pathChoice{{Href: p.PathsHref("", ""), Selected: role == nil && vendor == ""}}
	for _, r := range ps.Roles {
		roles = append(roles, pathChoice{ID: r.ID, Href: p.PathsHref(r.ID, ""), Selected: role != nil && role.ID == r.ID, Domains: r.Domains})
	}
	var vendors []pathChoice
	for _, v := range ps.Vendors() {
		vendors = append(vendors, pathChoice{ID: v, Href: p.PathsHref("", v), Selected: v == vendor, Courses: courseCount[v]})
	}
	p.D["roles"] = roles
	p.D["vendors"] = vendors
	p.D["role"] = role
	p.D["vendor"] = vendor
	p.D["checked"] = ps.Checked
	p.D["sources"] = ps.Sources

	// One track per vendor.
	var tracks []pathTrack
	total, courses := 0, 0
	for _, v := range ps.Vendors() {
		t := pathTrack{Vendor: v, Slug: "t-" + slugify(v)}
		shown := map[string]bool{}
		for lv := 1; lv <= 4; lv++ {
			t.Levels = append(t.Levels, pathLevel{Level: lv})
		}
		for _, c := range ps.Certs {
			if c.Vendor == v && state(c) != "" {
				shown[c.ID] = true
			}
		}
		for _, c := range ps.Certs {
			if !shown[c.ID] {
				continue
			}
			tile := pathTile{pathStep: s.step(p, c), State: state(c)}
			for _, id := range c.Next {
				if shown[id] {
					tile.Next = append(tile.Next, ps.Cert(id))
				}
			}
			t.Levels[c.Level-1].Tiles = append(t.Levels[c.Level-1].Tiles, tile)
			t.Total++
			if tile.State == "on" {
				t.On++
			}
			if tile.Course {
				t.Courses++
			}
		}
		if t.Total == 0 {
			continue
		}
		// Suggested start: the first course at the lowest level in the role.
	start:
		for i := range t.Levels {
			for j := range t.Levels[i].Tiles {
				if x := &t.Levels[i].Tiles[j]; x.Course && x.State == "on" {
					x.Start = true
					break start
				}
			}
		}
		total += t.Total
		courses += t.Courses
		tracks = append(tracks, t)
	}
	// Vendors with certifications in the role come before those that only
	// have adjacent ones.
	sort.SliceStable(tracks, func(i, j int) bool { return tracks[i].On > 0 && tracks[j].On == 0 })
	p.D["tracks"] = tracks
	p.D["total"] = total
	p.D["courses"] = courses
	p.D["vendorCount"] = len(tracks)

	// Adjacent areas that strengthen the role (goal 11).
	if role != nil {
		var adj []pathAdj
		for _, d := range role.Domains {
			for _, a := range ps.AdjacentFor(d) {
				x := pathAdj{From: a.From, To: a.To}
				for _, id := range a.Certs {
					x.Steps = append(x.Steps, s.step(p, ps.Cert(id)))
				}
				adj = append(adj, x)
			}
		}
		p.D["adjacent"] = adj
	}
	s.render(w, http.StatusOK, "paths", p)
}

// addPathNext puts "where this certification leads" on a course page.
func (s *Server) addPathNext(p *Page, exam string) {
	ps := s.lib.Paths
	if ps == nil {
		return
	}
	c := ps.ForExam(exam)
	if c == nil {
		return
	}
	var next []pathStep
	for _, id := range c.Next {
		next = append(next, s.step(p, ps.Cert(id)))
	}
	p.D["pathCert"] = c
	p.D["pathNext"] = next
}
