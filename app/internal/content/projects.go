package content

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Workshop data stays separate from simulation attempts. A row is an
// evidence question ID, field, initial value, repair, distractor, hint and rationale.
type Project struct {
	Title string     `json:"title"`
	Brief string     `json:"brief"`
	Rows  [][]string `json:"rows"`
}

func (p *Project) UnmarshalJSON(raw []byte) error {
	var parts []json.RawMessage
	if err := json.Unmarshal(raw, &parts); err != nil || len(parts) != 3 {
		return fmt.Errorf("expected [title, brief, settings]")
	}
	for i, v := range []any{&p.Title, &p.Brief, &p.Rows} {
		if err := json.Unmarshal(parts[i], v); err != nil {
			return err
		}
	}
	return nil
}

// ProjectSet validates each localized project against the English evidence
// order so recorded completions refer to the same activity in every language.
func (lib *Library) ProjectSet(exam, lang string, english []Project) ([]Project, error) {
	path := filepath.Join(lib.Root, "data", "workshops", exam, lang+".json")
	data, err := os.ReadFile(path) // #nosec G304 -- registry course and catalog language
	if err != nil {
		return nil, err
	}
	var projects []Project
	if err = json.Unmarshal(data, &projects); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if err = lib.validateProjects(exam, lang, projects, english); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return projects, nil
}

func (lib *Library) validateProjects(exam, lang string, projects, english []Project) error {
	// Keep the original depth of each activity. Earlier tickets can now
	// include follow-up decisions, up to the size of the capstone.
	minRows := [...]int{1, 1, 1, 2, 2, 4}
	const maxProjectRows = 4
	if len(projects) != len(minRows) || (lang != "en" && len(english) != len(minRows)) {
		return fmt.Errorf("expected six projects")
	}
	used, titles := map[string]bool{}, map[string]bool{}
	for i, p := range projects {
		if len(p.Rows) < minRows[i] || len(p.Rows) > maxProjectRows || titles[p.Title] || !validProjectText(p.Title) || !validProjectText(p.Brief) {
			return fmt.Errorf("invalid project %d", i+1)
		}
		titles[p.Title] = true
		if lang != "en" && (len(english[i].Rows) != len(p.Rows) || p.Brief == english[i].Brief) {
			return fmt.Errorf("untranslated brief %d", i+1)
		}
		domains := map[string]bool{}
		for j, row := range p.Rows {
			if len(row) != 7 {
				return fmt.Errorf("project %d setting %d needs seven fields", i+1, j+1)
			}
			for _, field := range row {
				if !validProjectText(field) {
					return fmt.Errorf("invalid field in %s", row[0])
				}
			}
			options := map[string]bool{}
			for _, choice := range row[2:5] {
				options[strings.ToLower(strings.TrimSpace(choice))] = true
			}
			if len(options) != 3 {
				return fmt.Errorf("duplicate choices in %s", row[0])
			}
			q := lib.Question(row[0], lang)
			if used[row[0]] || q == nil || q.SavedAttemptsOnly || q.Lang != lang || q.Exam != exam || q.Status == "retired" || q.Status == "needs-recheck" || len(q.ObjectiveIDs) == 0 || len(q.Sources) == 0 {
				return fmt.Errorf("invalid or reused project evidence %s", row[0])
			}
			linked := false
			for _, source := range q.Sources {
				if strings.HasPrefix(source.URL, "https://") {
					linked = true
					break
				}
			}
			if !linked || lib.DomainOf(q.ObjectiveIDs[0]) == "" {
				return fmt.Errorf("missing project objective or HTTPS citation for %s", row[0])
			}
			used[row[0]] = true
			domains[lib.DomainOf(q.ObjectiveIDs[0])] = true
			if lang != "en" {
				original := english[i].Rows[j]
				if len(original) != 7 || row[0] != original[0] || row[5] == original[5] || row[6] == original[6] {
					return fmt.Errorf("changed evidence or untranslated feedback in %s", row[0])
				}
			}
		}
		if i == 5 && len(lib.Exam(exam).Domains) > 1 && len(domains) < 2 {
			return fmt.Errorf("capstone must span domains")
		}
	}
	return nil
}

func validProjectText(s string) bool {
	return strings.TrimSpace(s) != "" && !strings.Contains(s, "—") && !strings.Contains(s, " - ")
}

type Roadmaps struct {
	Routes  map[string][][]string `json:"routes"`
	Skills  map[string][]string   `json:"skills"`
	Catalog map[string]RoadCourse `json:"catalog"`
}
type RoadCourse struct {
	Level   int    `json:"level"`
	Prereq  string `json:"prereq,omitempty"`
	URL     string `json:"url"`
	Minutes int    `json:"minutes"`
}

func (lib *Library) Roadmaps() (Roadmaps, error) {
	var r Roadmaps
	data, err := os.ReadFile(filepath.Join(lib.Root, "data", "roadmaps.json"))
	if err != nil {
		return r, err
	}
	if err = json.Unmarshal(data, &r); err != nil {
		return r, err
	}
	if len(r.Routes) < 15 || len(r.Routes) > 20 {
		return r, fmt.Errorf("expected 15 to 20 career paths")
	}
	r.Catalog = map[string]RoadCourse{}
	for role, stages := range r.Routes {
		if len(stages) < 3 {
			return r, fmt.Errorf("short roadmap %s", role)
		}
		seen := map[string]bool{}
		for _, stage := range stages {
			if len(stage) == 0 {
				return r, fmt.Errorf("empty stage %s", role)
			}
			for _, exam := range stage {
				c := lib.Paths.ForExam(exam)
				if c == nil || lib.Exam(exam) == nil || seen[exam] || len(r.Skills[exam]) < 2 || !strings.HasPrefix(c.URL, "https://") {
					return r, fmt.Errorf("invalid or duplicate course %s on %s", exam, role)
				}
				seen[exam] = true
				r.Catalog[exam] = RoadCourse{c.Level, c.Prereq, c.URL, lib.Course(exam, "en").Minutes}
			}
		}
	}
	for _, c := range lib.Paths.Certs {
		if c.Exam != "" && r.Catalog[c.Exam].URL == "" {
			return r, fmt.Errorf("course %s lacks a roadmap", c.Exam)
		}
	}
	return r, nil
}
