package content

import "testing"

// The real data/paths.yaml loads, validates and links our courses.
func TestPathsData(t *testing.T) {
	lib, err := Load(projectRoot(t))
	if err != nil {
		t.Fatal(err)
	}
	ps := lib.Paths
	if ps == nil || len(ps.Certs) < 40 || len(ps.Roles) == 0 {
		t.Fatalf("paths not loaded: %+v", ps)
	}
	if ps.Checked == "" {
		t.Error("paths: no checked date (rule 3)")
	}
	// Every course in the catalog that matches a path certification is linked.
	for _, id := range []string{"az-900", "clf-c02", "ccna-v2", "cbrops", "isc2-cissp", "secplus-v8", "hpe6-a85", "jncia-junos"} {
		if ps.ForExam(id) == nil {
			t.Errorf("no path certification links course %s", id)
		}
	}
	// A vendor ladder is sorted from entry to expert.
	l := ps.Ladder("Cisco", []string{"networking"})
	for i := 1; i < len(l); i++ {
		if l[i].Level < l[i-1].Level {
			t.Fatalf("Cisco ladder out of order: %s before %s", l[i-1].ID, l[i].ID)
		}
	}
	if len(l) < 3 || l[0].Level != 1 || l[len(l)-1].Level != 4 {
		t.Errorf("Cisco networking ladder should run from level 1 to 4, got %d steps", len(l))
	}
}

// Validation rejects broken references and bad levels.
func TestPathsValidate(t *testing.T) {
	src := map[string]string{"V": "https://example.com"}
	cases := map[string]*Paths{
		"unknown next": {Sources: src, Certs: []*PathCert{{ID: "a", Vendor: "V", Name: "A", URL: "u", Level: 1, Domains: []string{"cloud"}, Next: []string{"zz"}}}},
		"bad level":    {Sources: src, Certs: []*PathCert{{ID: "a", Vendor: "V", Name: "A", URL: "u", Level: 7, Domains: []string{"cloud"}}}},
		"bad domain":   {Sources: src, Certs: []*PathCert{{ID: "a", Vendor: "V", Name: "A", URL: "u", Level: 1, Domains: []string{"cooking"}}}},
		"no source":    {Certs: []*PathCert{{ID: "a", Vendor: "V", Name: "A", URL: "u", Level: 1, Domains: []string{"cloud"}}}},
		"goes back": {Sources: src, Certs: []*PathCert{
			{ID: "a", Vendor: "V", Name: "A", URL: "u", Level: 3, Domains: []string{"cloud"}, Next: []string{"b"}},
			{ID: "b", Vendor: "V", Name: "B", URL: "u", Level: 1, Domains: []string{"cloud"}}}},
	}
	for name, p := range cases {
		if err := p.validate(nil); err == nil {
			t.Errorf("%s: want an error", name)
		}
	}
}
