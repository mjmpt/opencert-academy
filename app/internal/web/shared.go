package web

import (
	"bytes"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json"

	"opencertacademy.com/oca/internal/i18n"
)

// Every lesson in a translation uses the same navigation. Start a section
// or module only on its first row. Keep lesson prose and quizzes in HTML.
type outlineRow struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Minutes int    `json:"min"`
	Lang    string `json:"lang,omitempty"`
	Section string `json:"section,omitempty"`
	Number  string `json:"number,omitempty"`
	Module  string `json:"module,omitempty"`
	Check   bool   `json:"check,omitempty"`
}

func (s *Server) outline(exam, lang string) []outlineRow {
	c := s.lib.Course(exam, lang)
	rows := make([]outlineRow, 0, len(c.Lessons))
	for _, sec := range c.Sections {
		section := i18n.T(lang, "course.section") + " " + sec.Number + " · " + sec.Domain.Name
		for _, mod := range sec.Modules {
			for i, ls := range mod.Lessons {
				row := outlineRow{ID: ls.ID, Title: ls.Title, Minutes: ls.Minutes, Section: section, Check: c.HasCheckpoint(ls.ID)}
				if i == 0 {
					row.Number, row.Module = mod.Number, mod.Name
					if lang != "en" {
						row.Module = i18n.T(lang, "course.module")
					}
				}
				if ls.Lang != lang {
					row.Lang = ls.Lang
				}
				rows = append(rows, row)
				section = ""
			}
		}
	}
	return rows
}

//go:embed browser-ui.js
var browserUI []byte

func (s *Server) sharedAssets() error {
	s.shared = make(map[string][]byte)
	add := func(name string, b []byte) {
		sum := sha256.Sum256(b)
		s.assets[name] = hex.EncodeToString(sum[:6])
		s.shared[name] = b
	}
	for _, exam := range s.lib.Registry.Exams {
		for _, lang := range s.lib.CourseLangs(exam.ID) {
			b, err := json.Marshal(s.outline(exam.ID, lang))
			if err != nil {
				return err
			}
			add("outline-"+lang+"-"+exam.ID+".js", append(append([]byte("window.ocaOutline="), b...), ';', '\n'))
		}
	}
	// Reuse the hosted templates' original paths for the browser sprite.
	var sprite bytes.Buffer
	sprite.WriteString(`<svg xmlns="http://www.w3.org/2000/svg">`)
	for _, key := range []string{
		"check", "clock", "book", "layers", "target", "shield", "globe", "timer", "chart",
		"users", "lock", "arrow", "back", "spark", "link", "flag", "menu", "user", "play", "feather",
		"bolt", "list", "sun", "moon", "monitor", "search", "github",
		"certificate", "checklist", "dashboard", "open-book", "compass", "route", "terminal", "bookmark", "bars", "trophy", "settings", "help", "info", "mail", "down", "panel", "flame",
		"coffee", "x", "heart", "download", "code", "trash",
	} {
		sprite.WriteString(`<symbol viewBox="0 0 24 24" id="` + key + `">`)
		if err := s.tmpl["home"].ExecuteTemplate(&sprite, "glyph", key); err != nil {
			return err
		}
		sprite.WriteString("</symbol>")
	}
	sprite.WriteString(`<g id="logo">`)
	if err := s.tmpl["home"].ExecuteTemplate(&sprite, "logoPaths", true); err != nil {
		return err
	}
	sprite.WriteString("</g></svg>")
	add("icons.svg", sprite.Bytes())
	// Render controls after hashing the sprite they reference. The dictionary
	// runs before app.js and is already included in offline course downloads.
	for _, lang := range i18n.Supported {
		js, err := s.browserDictionary(lang)
		if err != nil {
			return err
		}
		add("ui-"+lang+".js", js)
	}

	return nil
}

// Only script-driven controls are shared. Navigation, lesson prose,
// questions and answer reveals still work without the dictionary.
func (s *Server) browserDictionary(lang string) ([]byte, error) {
	p := &Page{Lang: lang, Static: true, Theme: "system", D: map[string]any{}}
	for _, mode := range []string{"exam", "learn"} {
		p.D["p"+mode] = &Page{Lang: lang, Static: true, D: map[string]any{"learn": mode == "learn"}}
	}
	controls := map[string]string{}
	for _, part := range []struct{ view, name string }{
		{"home", "level"}, {"home", "appearance"}, {"lesson", "focus"},
		{"lesson", "checkpoint"}, {"practice", "practiceControls"},
	} {
		var buf bytes.Buffer
		if err := s.tmpl[part.view].ExecuteTemplate(&buf, part.name, p); err != nil {
			return nil, err
		}
		controls[part.name] = buf.String()
	}
	b, err := json.Marshal(controls)
	if err != nil {
		return nil, err
	}
	js := []byte("window.ocaText=" + p.JSONT(append(staticKeys, practiceKeys...)...) + ";\n")
	// Pass the compiled constants directly to the function in browser-ui.js.
	js = append(js, browserUI...)
	js = append(js, "(document, window.ocaText, "...)
	js = append(js, b...)
	return append(js, ");\n"...), nil
}
