package web

import (
	"fmt"
	"net/http"
	"strconv"

	"opencertacademy.com/oca/internal/content"
)

// Certification paths (goals 10 and 11): a public page with a graph of the
// vendors' certifications by level, shaped by the visitor's choices (role,
// vendor, how far they want to go), the full ladder per vendor, and adjacent
// areas that help the chosen role. Everything is rendered on the server as
// HTML and inline SVG; the form works without JavaScript.

// Graph geometry in SVG user units.
const (
	gLaneLabel = 200 // left column with vendor names
	gColW      = 212 // width of one level column
	gNodeW     = 190 // keep in step with paths.html
	gNodeH     = 30
	gNodeGap   = 8
	gLanePad   = 12
	gHead      = 36 // column titles
)

type pathNode struct {
	C        *content.PathCert
	X, Y     int
	State    string // "on", "adj" or "off"
	Href     string
	External bool
	Course   bool
	Tip      string
}

type pathEdge struct {
	D     string
	State string
}

type pathLane struct {
	Name     string
	Y, H     int
	TextY    int
	Separate bool // draw the separator line above
}

type pathCol struct {
	X, Level int
	Mid      int
}

type pathGraph struct {
	W, H  int
	Cols  []pathCol
	Lanes []pathLane
	Nodes []pathNode
	Edges []pathEdge
}

type pathStep struct {
	C        *content.PathCert
	Href     string
	External bool
	Course   bool
	Beyond   bool // above the chosen goal level
}

type pathLadder struct {
	Vendor string
	Steps  []pathStep
}

type pathAdj struct {
	From  string
	To    string
	Steps []pathStep
}

// step builds the link for one certification: our course when we have one,
// otherwise the vendor's page.
func (s *Server) step(p *Page, c *content.PathCert, goal int) pathStep {
	st := pathStep{C: c, Beyond: c.Level > goal}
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
	goal, _ := strconv.Atoi(q.Get("goal"))
	if goal < 1 || goal > 4 {
		goal = 4
	}
	p.D["roles"] = ps.Roles
	p.D["vendors"] = ps.Vendors()
	p.D["role"] = role
	p.D["vendor"] = vendor
	p.D["goal"] = goal
	p.D["levels"] = []int{1, 2, 3, 4}
	p.D["checked"] = ps.Checked
	p.D["sources"] = ps.Sources

	// Which certifications are shown and how they are marked.
	visible := func(c *content.PathCert) bool {
		if vendor != "" {
			return c.Vendor == vendor
		}
		if role == nil {
			return true
		}
		for _, d := range append(append([]string{}, role.Domains...), role.Adjacent...) {
			if c.InDomain(d) {
				return true
			}
		}
		return false
	}
	state := func(c *content.PathCert) string {
		if c.Level > goal {
			return "off"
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
		return "off"
	}
	p.D["graph"] = s.buildGraph(p, ps, visible, state)

	// The full ladder per vendor for the chosen role (goal 10).
	domains := content.PathDomains
	if role != nil {
		domains = role.Domains
	}
	var ladders []pathLadder
	for _, v := range ps.Vendors() {
		if vendor != "" && v != vendor {
			continue
		}
		var l pathLadder
		l.Vendor = v
		for _, c := range ps.Ladder(v, domains) {
			l.Steps = append(l.Steps, s.step(p, c, goal))
		}
		if len(l.Steps) > 0 {
			ladders = append(ladders, l)
		}
	}
	p.D["ladders"] = ladders

	// Adjacent areas that strengthen the role (goal 11).
	if role != nil {
		var adj []pathAdj
		for _, d := range role.Domains {
			for _, a := range ps.AdjacentFor(d) {
				x := pathAdj{From: a.From, To: a.To}
				for _, id := range a.Certs {
					x.Steps = append(x.Steps, s.step(p, ps.Cert(id), 4))
				}
				adj = append(adj, x)
			}
		}
		p.D["adjacent"] = adj
	}
	s.render(w, http.StatusOK, "paths", p)
}

// buildGraph lays the visible certifications out in vendor lanes (rows) and
// level columns, and draws the suggested-order arrows between them.
func (s *Server) buildGraph(p *Page, ps *content.Paths, visible func(*content.PathCert) bool, state func(*content.PathCert) string) pathGraph {
	g := pathGraph{W: gLaneLabel + 4*gColW}
	for lv := 1; lv <= 4; lv++ {
		x := gLaneLabel + (lv-1)*gColW
		g.Cols = append(g.Cols, pathCol{X: x, Level: lv, Mid: x + gColW/2})
	}
	pos := map[string]*pathNode{}
	y := gHead
	for i, v := range ps.Vendors() {
		stack := [5]int{}
		var lane []*content.PathCert
		for _, c := range ps.Certs {
			if c.Vendor == v && visible(c) {
				lane = append(lane, c)
			}
		}
		if len(lane) == 0 {
			continue
		}
		top := y + gLanePad
		deepest := 0
		for _, c := range lane {
			n := pathNode{C: c, State: state(c)}
			n.X = gLaneLabel + (c.Level-1)*gColW + (gColW-gNodeW)/2
			n.Y = top + stack[c.Level]*(gNodeH+gNodeGap)
			stack[c.Level]++
			if stack[c.Level] > deepest {
				deepest = stack[c.Level]
			}
			st := s.step(p, c, 4)
			n.Href, n.External, n.Course = st.Href, st.External, st.Course
			n.Tip = c.Vendor + ": " + c.Name
			if c.Code != "" {
				n.Tip += " (" + c.Code + ")"
			}
			g.Nodes = append(g.Nodes, n)
		}
		h := deepest*(gNodeH+gNodeGap) - gNodeGap + 2*gLanePad
		g.Lanes = append(g.Lanes, pathLane{Name: v, Y: y, H: h, TextY: y + h/2 + 4, Separate: i > 0})
		y += h
	}
	for i := range g.Nodes {
		pos[g.Nodes[i].C.ID] = &g.Nodes[i]
	}
	rank := map[string]int{"off": 0, "adj": 1, "on": 2}
	for _, a := range g.Nodes {
		for _, id := range a.C.Next {
			b := pos[id]
			if b == nil {
				continue
			}
			st := a.State
			if rank[b.State] < rank[st] {
				st = b.State
			}
			var d string
			if b.X > a.X {
				x1, y1 := a.X+gNodeW, a.Y+gNodeH/2
				x2, y2 := b.X, b.Y+gNodeH/2
				mx := (x1 + x2) / 2
				d = fmt.Sprintf("M%d %dC%d %d %d %d %d %d", x1, y1, mx, y1, mx, y2, x2-4, y2)
			} else { // same column: a short vertical link on the right edge
				x := a.X + gNodeW - 14
				d = fmt.Sprintf("M%d %dL%d %d", x, a.Y+gNodeH, x, b.Y-4)
			}
			g.Edges = append(g.Edges, pathEdge{D: d, State: st})
		}
	}
	g.H = y + 8
	return g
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
		next = append(next, s.step(p, ps.Cert(id), 4))
	}
	p.D["pathCert"] = c
	p.D["pathNext"] = next
}
