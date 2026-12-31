package content

import (
	"bytes"
	"fmt"
	"html/template"
	"strings"

	"github.com/yuin/goldmark"
	"gopkg.in/yaml.v3"
)

// Intro is a course introduction in one language: what the training is for,
// what to expect and the main topics, in our own words with the vendor's
// training page linked. It lives in content/<vendor>/<exam>/<lang>/intro.md.
// Summary is the short version shown on catalog tiles.
type Intro struct {
	DomainNames map[string]string `yaml:"domain_names"`
	Exam        string            `yaml:"exam"`
	Lang        string            `yaml:"lang"`
	Level       string            `yaml:"level"`
	Summary     string            `yaml:"summary"`
	Audience    string            `yaml:"audience"`
	Goal        string            `yaml:"goal"`
	Topics      []string          `yaml:"topics"`
	Origin      string            `yaml:"origin"`
	Sources     []Source          `yaml:"sources"`
	Review      Review            `yaml:"review"`
	Status      string            `yaml:"status"`

	Path string        `yaml:"-"`
	HTML template.HTML `yaml:"-"` // "what to expect" body
}

func loadIntro(raw []byte, md goldmark.Markdown) (*Intro, error) {
	raw = bytes.ReplaceAll(raw, []byte("\r\n"), []byte("\n"))
	if !bytes.HasPrefix(raw, []byte("---\n")) {
		return nil, fmt.Errorf("missing front matter")
	}
	end := bytes.Index(raw[4:], []byte("\n---\n"))
	if end < 0 {
		return nil, fmt.Errorf("front matter not closed")
	}
	front, body := raw[4:4+end], raw[4+end+5:]
	in := &Intro{}
	dec := yaml.NewDecoder(bytes.NewReader(front))
	dec.KnownFields(true)
	if err := dec.Decode(in); err != nil {
		return nil, fmt.Errorf("front matter: %w", err)
	}
	var buf bytes.Buffer
	if err := md.Convert(bytes.TrimSpace(body), &buf); err != nil {
		return nil, err
	}
	in.HTML = template.HTML(buf.String()) // #nosec G203 -- goldmark output in safe mode
	return in, nil
}

// Intro returns the course introduction in lang, falling back to English, or
// nil when the course has none.
func (lib *Library) Intro(exam, lang string) *Intro {
	if in := lib.intros[exam+"/"+lang]; in != nil {
		return in
	}
	return lib.intros[exam+"/en"]
}

// DomainName uses the stable registry ID, independent of domain order.
func (lib *Library) DomainName(exam, lang, id, fallback string) string {
	if in := lib.intros[exam+"/"+lang]; in != nil && in.DomainNames[id] != "" {
		return in.DomainNames[id]
	}
	return fallback
}

// checkIntros applies the rules for introductions: a known exam and language,
// a level and summary, and for English files at least one source.
func (lib *Library) checkIntros(add func(path, format string, a ...any)) {
	for _, in := range lib.introList {
		e := lib.Exam(in.Exam)
		if e == nil {
			add(in.Path, "exam %q is not in the registry", in.Exam)
		}
		if !ContentLanguages[in.Lang] {
			add(in.Path, "lang %q is not a content language", in.Lang)
		} else if e != nil && len(e.ExamLanguages) > 0 && !e.OffersLang(in.Lang) {
			add(in.Path, "lang %q is not offered for exam %q in the registry", in.Lang, in.Exam)
		}
		if dirLang := contentPathLang(in.Path); dirLang != "" && dirLang != in.Lang {
			add(in.Path, "content language directory %q does not match lang %q", dirLang, in.Lang)
		}
		if strings.TrimSpace(in.Summary) == "" || strings.TrimSpace(in.Level) == "" {
			add(in.Path, "intro needs a level and a summary")
		}
		if in.Lang == "en" {
			if len(in.Sources) == 0 {
				add(in.Path, "needs at least one source")
			}
			if in.Origin != "human" && in.Origin != "ai-draft" {
				add(in.Path, "origin must be human or ai-draft, got %q", in.Origin)
			}
			if !validStatus[in.Status] {
				add(in.Path, "status %q is not valid", in.Status)
			}
		}
		for _, s := range in.Sources {
			if msg := checkSourceURL(s.URL); msg != "" {
				add(in.Path, "source %q: %s", s.URL, msg)
			}
		}
	}
}
