package content

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"gopkg.in/yaml.v3"
)

// Certification paths (goals 10 and 11). data/paths.yaml lists the vendors'
// certifications in four levels, our suggested order of study between them,
// career roles and the adjacent areas that help each role. The file is
// optional: a library without it simply has no paths.

// PathDomains are the skill areas a certification or role can belong to.
var PathDomains = []string{"cloud", "networking", "security", "ai", "development", "business"}

// PathCert is one vendor certification on the path graph.
type PathCert struct {
	ID      string   `yaml:"id"`
	Vendor  string   `yaml:"vendor"`
	Code    string   `yaml:"code"`
	Name    string   `yaml:"name"`
	Short   string   `yaml:"short"` // label for the map when the name is long
	Level   int      `yaml:"level"` // 1 foundational, 2 associate, 3 professional or specialty, 4 expert
	Domains []string `yaml:"domains"`
	Exam    string   `yaml:"exam"`   // registry id of our course, if any
	Next    []string `yaml:"next"`   // suggested next steps (editorial, not vendor prerequisites)
	Prereq  string   `yaml:"prereq"` // a prerequisite stated on the vendor page
	URL     string   `yaml:"url"`
}

// Label is the short text shown in a graph node: the exam code if there is a
// distinctive one, else the short label, else the name.
func (c *PathCert) Label() string {
	if c.Code != "" && c.Code != "CCST" {
		return c.Code
	}
	if c.Short != "" {
		return c.Short
	}
	return c.Name
}

// InDomain reports whether the certification belongs to domain d.
func (c *PathCert) InDomain(d string) bool {
	for _, x := range c.Domains {
		if x == d {
			return true
		}
	}
	return false
}

// PathRole is a career plan: its main domains and the adjacent ones that help.
type PathRole struct {
	ID       string   `yaml:"id"`
	Domains  []string `yaml:"domains"`
	Adjacent []string `yaml:"adjacent"`
}

// PathAdjacent suggests first certifications in a neighbouring domain.
type PathAdjacent struct {
	From  string   `yaml:"from"`
	To    string   `yaml:"to"`
	Certs []string `yaml:"certs"`
}

// Paths is the parsed data/paths.yaml.
type Paths struct {
	Checked  string            `yaml:"checked"`
	Sources  map[string]string `yaml:"sources"` // vendor -> certification catalog page
	Roles    []PathRole        `yaml:"roles"`
	Adjacent []PathAdjacent    `yaml:"adjacent"`
	Certs    []*PathCert       `yaml:"certs"`

	byID map[string]*PathCert
}

// Cert returns the certification with this id, or nil.
func (p *Paths) Cert(id string) *PathCert { return p.byID[id] }

// Role returns the role with this id, or nil.
func (p *Paths) Role(id string) *PathRole {
	for i := range p.Roles {
		if p.Roles[i].ID == id {
			return &p.Roles[i]
		}
	}
	return nil
}

// Vendors lists the vendors in the order they first appear.
func (p *Paths) Vendors() []string {
	var out []string
	seen := map[string]bool{}
	for _, c := range p.Certs {
		if !seen[c.Vendor] {
			seen[c.Vendor] = true
			out = append(out, c.Vendor)
		}
	}
	return out
}

// ForExam returns the certification that our course for exam id prepares for.
func (p *Paths) ForExam(exam string) *PathCert {
	for _, c := range p.Certs {
		if c.Exam == exam {
			return c
		}
	}
	return nil
}

// Ladder returns a vendor's certifications in the given domains, sorted by
// level, then by the order in the file: the vendor's path from entry to expert.
func (p *Paths) Ladder(vendor string, domains []string) []*PathCert {
	var out []*PathCert
	for _, c := range p.Certs {
		if c.Vendor != vendor {
			continue
		}
		for _, d := range domains {
			if c.InDomain(d) {
				out = append(out, c)
				break
			}
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Level < out[j].Level })
	return out
}

// AdjacentFor returns the adjacent-skill suggestions for a domain.
func (p *Paths) AdjacentFor(domain string) []PathAdjacent {
	var out []PathAdjacent
	for _, a := range p.Adjacent {
		if a.From == domain {
			out = append(out, a)
		}
	}
	return out
}

func loadPaths(root string, exams map[string]*Exam) (*Paths, error) {
	raw, err := os.ReadFile(filepath.Join(root, "data", "paths.yaml"))
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var p Paths
	if err := yaml.Unmarshal(raw, &p); err != nil {
		return nil, fmt.Errorf("paths: %w", err)
	}
	return &p, p.validate(exams)
}

func validDomain(d string) bool {
	for _, x := range PathDomains {
		if x == d {
			return true
		}
	}
	return false
}

// validate checks ids, levels, domains and every reference between entries.
func (p *Paths) validate(exams map[string]*Exam) error {
	p.byID = map[string]*PathCert{}
	for _, c := range p.Certs {
		if c.ID == "" || c.Vendor == "" || c.Name == "" || c.URL == "" {
			return fmt.Errorf("paths: cert %q needs id, vendor, name and url", c.ID)
		}
		if p.byID[c.ID] != nil {
			return fmt.Errorf("paths: cert %q is defined twice", c.ID)
		}
		if c.Level < 1 || c.Level > 4 {
			return fmt.Errorf("paths: cert %q has level %d (want 1 to 4)", c.ID, c.Level)
		}
		if len(c.Domains) == 0 {
			return fmt.Errorf("paths: cert %q has no domain", c.ID)
		}
		for _, d := range c.Domains {
			if !validDomain(d) {
				return fmt.Errorf("paths: cert %q has unknown domain %q", c.ID, d)
			}
		}
		if c.Exam != "" && exams != nil && exams[c.Exam] == nil {
			return fmt.Errorf("paths: cert %q links unknown exam %q", c.ID, c.Exam)
		}
		if p.Sources[c.Vendor] == "" {
			return fmt.Errorf("paths: vendor %q of cert %q has no catalog source", c.Vendor, c.ID)
		}
		p.byID[c.ID] = c
	}
	for _, c := range p.Certs {
		for _, n := range c.Next {
			t := p.byID[n]
			if t == nil {
				return fmt.Errorf("paths: cert %q points to unknown next %q", c.ID, n)
			}
			if t.Level < c.Level {
				return fmt.Errorf("paths: cert %q points back to a lower level (%q)", c.ID, n)
			}
		}
	}
	for _, r := range p.Roles {
		for _, d := range append(append([]string{}, r.Domains...), r.Adjacent...) {
			if !validDomain(d) {
				return fmt.Errorf("paths: role %q has unknown domain %q", r.ID, d)
			}
		}
	}
	for _, a := range p.Adjacent {
		if !validDomain(a.From) || !validDomain(a.To) {
			return fmt.Errorf("paths: adjacent %s to %s uses an unknown domain", a.From, a.To)
		}
		for _, id := range a.Certs {
			if p.byID[id] == nil {
				return fmt.Errorf("paths: adjacent %s to %s lists unknown cert %q", a.From, a.To, id)
			}
		}
	}
	return nil
}
