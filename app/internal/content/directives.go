package content

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html"
	"strings"

	"github.com/yuin/goldmark"
)

// ValidArchetypes lists the supported course pedagogical archetypes.
var ValidArchetypes = map[string]bool{
	"cloud-ops":   true,
	"systems-cli": true,
	"net-sec":     true,
	"dev-code":    true,
	"data-ai":     true,
	"gov-mgmt":    true,
}

type walkthroughSpec struct {
	ID        string            `json:"id"`
	Mode      string            `json:"mode"` // "portal" or "flow"
	Platform  string            `json:"platform,omitempty"`
	Title     string            `json:"title"`
	Caption   string            `json:"caption,omitempty"`
	Trademark string            `json:"trademark,omitempty"`
	Steps     []walkthroughStep `json:"steps"`
}

type walkthroughStep struct {
	Label string `json:"label"`
	Note  string `json:"note"`
	Img   string `json:"img,omitempty"`
}

type labSpec struct {
	ID        string `json:"id"`
	Type      string `json:"type"` // "terminal", "code", "policy", "subnet", "branch"
	Title     string `json:"title"`
	Prompt    string `json:"prompt,omitempty"`
	Trademark string `json:"trademark,omitempty"`
}

type figureSpec struct {
	Src       string `json:"src"`
	Alt       string `json:"alt"`
	Caption   string `json:"caption"`
	Trademark string `json:"trademark"`
}

var validLabTypes = map[string]bool{
	"terminal": true,
	"code":     true,
	"policy":   true,
	"subnet":   true,
	"branch":   true,
}

type renderedLesson struct {
	HTML           string
	PlainWords     string
	HasInteractive bool
	CustomCallouts bool
	FigureRefs     []string
	Problems       []string
}

// renderLessonBody preprocesses semantic callout fences (:::brief, :::exam-lens,
// :::warning, :::predict) and interactive JSON widget fences (oca-walkthrough,
// oca-lab, oca-figure), runs Goldmark in strict safe mode on Markdown prose,
// and substitutes safe, escaped HTML for each directive.
func renderLessonBody(raw []byte, md goldmark.Markdown) (renderedLesson, error) {
	var res renderedLesson
	lines := strings.Split(string(raw), "\n")
	var outLines []string
	var wordLines []string
	var blocks []string

	addBlock := func(markup string) {
		tok := fmt.Sprintf("OCABLOCKPLACEHOLDER%dEND", len(blocks))
		blocks = append(blocks, markup)
		outLines = append(outLines, "", tok, "")
	}

	inCode := false
	for i := 0; i < len(lines); i++ {
		line := lines[i]
		trimmed := strings.TrimSpace(line)

		if !inCode && strings.HasPrefix(trimmed, "```") {
			info := strings.TrimSpace(strings.TrimPrefix(trimmed, "```"))
			if info == "oca-walkthrough" || info == "oca-lab" || info == "oca-figure" {
				var payload []string
				closed := false
				for i++; i < len(lines); i++ {
					if strings.TrimSpace(lines[i]) == "```" {
						closed = true
						break
					}
					payload = append(payload, lines[i])
				}
				if !closed {
					res.Problems = append(res.Problems, fmt.Sprintf("unclosed %s block", info))
					continue
				}
				rawJSON := strings.TrimSpace(strings.Join(payload, "\n"))
				switch info {
				case "oca-walkthrough":
					markup, refs, text, probs := buildWalkthrough(rawJSON)
					res.Problems = append(res.Problems, probs...)
					res.FigureRefs = append(res.FigureRefs, refs...)
					if markup != "" {
						res.HasInteractive = true
						addBlock(markup)
						wordLines = append(wordLines, text)
					}
				case "oca-lab":
					markup, text, probs := buildLab(rawJSON)
					res.Problems = append(res.Problems, probs...)
					if markup != "" {
						res.HasInteractive = true
						addBlock(markup)
						wordLines = append(wordLines, text)
					}
				case "oca-figure":
					markup, ref, text, probs := buildFigure(rawJSON)
					res.Problems = append(res.Problems, probs...)
					if ref != "" {
						res.FigureRefs = append(res.FigureRefs, ref)
					}
					if markup != "" {
						addBlock(markup)
						wordLines = append(wordLines, text)
					}
				}
				continue
			}
			inCode = true
			outLines = append(outLines, line)
			wordLines = append(wordLines, line)
			continue
		}
		if inCode {
			if strings.HasPrefix(trimmed, "```") {
				inCode = false
			}
			outLines = append(outLines, line)
			wordLines = append(wordLines, line)
			continue
		}

		if strings.HasPrefix(trimmed, ":::") && len(trimmed) > 3 {
			spec := strings.TrimSpace(strings.TrimPrefix(trimmed, ":::"))
			kind, arg, _ := strings.Cut(spec, " ")
			arg = strings.TrimSpace(arg)
			if kind == "brief" || kind == "exam-lens" || kind == "warning" || kind == "predict" {
				var inner []string
				closed := false
				for i++; i < len(lines); i++ {
					if strings.TrimSpace(lines[i]) == ":::" {
						closed = true
						break
					}
					inner = append(inner, lines[i])
				}
				if !closed {
					res.Problems = append(res.Problems, fmt.Sprintf("unclosed :::%s callout block", kind))
					continue
				}
				innerBody := strings.Join(inner, "\n")
				wordLines = append(wordLines, arg, innerBody)
				var ibuf bytes.Buffer
				if err := md.Convert([]byte(innerBody), &ibuf); err != nil {
					return res, err
				}
				switch kind {
				case "brief":
					res.CustomCallouts = true
					title := ""
					if arg != "" {
						title = `<p class="callout-kicker">` + html.EscapeString(arg) + `</p>`
					}
					addBlock(`<div class="callout-scenario">` + title + ibuf.String() + `</div>`)
				case "exam-lens":
					res.CustomCallouts = true
					title := ""
					if arg != "" {
						title = `<p class="callout-kicker">` + html.EscapeString(arg) + `</p>`
					}
					addBlock(`<div class="callout-exam">` + title + ibuf.String() + `</div>`)
				case "warning":
					title := ""
					if arg != "" {
						title = `<p class="callout-kicker">` + html.EscapeString(arg) + `</p>`
					}
					addBlock(`<div class="callout-warn">` + title + ibuf.String() + `</div>`)
				case "predict":
					prompt := arg
					if prompt == "" {
						prompt = "Predict the result before checking"
					}
					addBlock(`<details class="oca-predict"><summary>` + html.EscapeString(prompt) + `</summary><div class="oca-predict-body">` + ibuf.String() + `</div></details>`)
				}
				continue
			}
		}

		outLines = append(outLines, line)
		wordLines = append(wordLines, line)
	}

	var buf bytes.Buffer
	if err := md.Convert([]byte(strings.Join(outLines, "\n")), &buf); err != nil {
		return res, err
	}
	rendered := buf.String()
	for idx, markup := range blocks {
		tok := fmt.Sprintf("OCABLOCKPLACEHOLDER%dEND", idx)
		rendered = strings.Replace(rendered, "<p>"+tok+"</p>", markup, 1)
		rendered = strings.Replace(rendered, tok, markup, 1)
	}
	if !res.CustomCallouts {
		rendered = calloutSections(rendered)
	}
	res.HTML = rendered
	res.PlainWords = strings.Join(wordLines, "\n")
	return res, nil
}

func compactJSON(raw string) (string, error) {
	var buf bytes.Buffer
	if err := json.Compact(&buf, []byte(raw)); err != nil {
		return "", err
	}
	return buf.String(), nil
}

func buildWalkthrough(raw string) (string, []string, string, []string) {
	var spec walkthroughSpec
	if err := json.Unmarshal([]byte(raw), &spec); err != nil {
		return "", nil, "", []string{"oca-walkthrough invalid JSON: " + err.Error()}
	}
	var probs []string
	var refs []string
	if strings.TrimSpace(spec.ID) == "" {
		probs = append(probs, "oca-walkthrough missing id")
	}
	if spec.Mode != "portal" && spec.Mode != "flow" && spec.Mode != "screen" {
		probs = append(probs, fmt.Sprintf("oca-walkthrough %q mode must be screen, portal or flow", spec.ID))
	}
	if strings.TrimSpace(spec.Title) == "" {
		probs = append(probs, fmt.Sprintf("oca-walkthrough %q missing title", spec.ID))
	}
	if len(spec.Steps) == 0 {
		probs = append(probs, fmt.Sprintf("oca-walkthrough %q needs at least one step", spec.ID))
	}
	if strings.TrimSpace(spec.Platform) != "" && strings.TrimSpace(spec.Trademark) == "" {
		probs = append(probs, fmt.Sprintf("oca-walkthrough %q references platform %q and must include a trademark attribution notice", spec.ID, spec.Platform))
	}
	if spec.Mode == "screen" {
		for idx, st := range spec.Steps {
			if !strings.HasPrefix(st.Img, "/static/course/") || strings.Contains(st.Img, "..") {
				probs = append(probs, fmt.Sprintf("oca-walkthrough %q step %d img %q must start with /static/course/", spec.ID, idx+1, st.Img))
			} else {
				refs = append(refs, st.Img)
			}
		}
	}
	compact, err := compactJSON(raw)
	if err != nil {
		probs = append(probs, "oca-walkthrough compact JSON: "+err.Error())
		return "", refs, "", probs
	}

	var b strings.Builder
	var words strings.Builder
	words.WriteString(spec.Title + " " + spec.Caption + " ")

	b.WriteString(`<figure class="oca-widget oca-walkthrough" data-oca-widget="walkthrough" data-mode="`)
	b.WriteString(html.EscapeString(spec.Mode))
	b.WriteString(`" data-wid="`)
	b.WriteString(html.EscapeString(spec.ID))
	b.WriteString(`"><div class="oca-whead"><span class="oca-wbadge">`)
	if spec.Platform != "" {
		b.WriteString(html.EscapeString(spec.Platform))
	} else {
		b.WriteString("Interactive walkthrough")
	}
	b.WriteString(`</span><strong class="oca-wtitle">`)
	b.WriteString(html.EscapeString(spec.Title))
	b.WriteString(`</strong></div><div class="oca-stage" data-oca-stage></div>`)
	b.WriteString(`<details class="oca-steps-text"><summary>Walkthrough steps (text view)</summary><ol>`)
	for _, st := range spec.Steps {
		words.WriteString(st.Label + " " + st.Note + " ")
		b.WriteString(`<li><strong>`)
		b.WriteString(html.EscapeString(st.Label))
		b.WriteString(`</strong> `)
		b.WriteString(html.EscapeString(st.Note))
		b.WriteString(`</li>`)
	}
	b.WriteString(`</ol></details><template class="oca-spec">`)
	b.WriteString(html.EscapeString(compact))
	b.WriteString(`</template>`)
	if spec.Caption != "" || spec.Trademark != "" {
		b.WriteString(`<figcaption class="oca-tm">`)
		if spec.Caption != "" {
			b.WriteString(`<span class="oca-cap">`)
			b.WriteString(html.EscapeString(spec.Caption))
			b.WriteString(`</span>`)
		}
		if spec.Trademark != "" {
			b.WriteString(`<span class="oca-tm-note">`)
			b.WriteString(html.EscapeString(spec.Trademark))
			b.WriteString(`</span>`)
		}
		b.WriteString(`</figcaption>`)
	}
	b.WriteString(`</figure>`)
	return b.String(), refs, words.String(), probs
}

func buildLab(raw string) (string, string, []string) {
	var spec labSpec
	if err := json.Unmarshal([]byte(raw), &spec); err != nil {
		return "", "", []string{"oca-lab invalid JSON: " + err.Error()}
	}
	var probs []string
	if strings.TrimSpace(spec.ID) == "" {
		probs = append(probs, "oca-lab missing id")
	}
	if !validLabTypes[spec.Type] {
		probs = append(probs, fmt.Sprintf("oca-lab %q unsupported type %q", spec.ID, spec.Type))
	}
	if strings.TrimSpace(spec.Title) == "" {
		probs = append(probs, fmt.Sprintf("oca-lab %q missing title", spec.ID))
	}
	compact, err := compactJSON(raw)
	if err != nil {
		probs = append(probs, "oca-lab compact JSON: "+err.Error())
		return "", "", probs
	}

	var b strings.Builder
	b.WriteString(`<section class="oca-widget oca-lab" data-oca-widget="lab" data-lab-type="`)
	b.WriteString(html.EscapeString(spec.Type))
	b.WriteString(`" data-wid="`)
	b.WriteString(html.EscapeString(spec.ID))
	b.WriteString(`"><div class="oca-whead"><span class="oca-wbadge">`)
	b.WriteString(html.EscapeString(labBadge(spec.Type)))
	b.WriteString(`</span><strong class="oca-wtitle">`)
	b.WriteString(html.EscapeString(spec.Title))
	b.WriteString(`</strong></div>`)
	if spec.Prompt != "" {
		b.WriteString(`<p class="oca-wprompt">`)
		b.WriteString(html.EscapeString(spec.Prompt))
		b.WriteString(`</p>`)
	}
	b.WriteString(`<div class="oca-lab-stage" data-oca-stage></div>`)
	b.WriteString(`<noscript><p class="muted small">Enable JavaScript in your browser to run this interactive lab locally. Nothing is installed on your device.</p></noscript>`)
	b.WriteString(`<template class="oca-spec">`)
	b.WriteString(html.EscapeString(compact))
	b.WriteString(`</template>`)
	if spec.Trademark != "" {
		b.WriteString(`<p class="oca-tm"><span class="oca-tm-note">`)
		b.WriteString(html.EscapeString(spec.Trademark))
		b.WriteString(`</span></p>`)
	}
	b.WriteString(`</section>`)
	return b.String(), spec.Title + " " + spec.Prompt, probs
}

func labBadge(kind string) string {
	switch kind {
	case "terminal":
		return "Interactive terminal"
	case "code":
		return "Code workbench"
	case "policy":
		return "Policy evaluator"
	case "subnet":
		return "Subnet lab"
	case "branch":
		return "Decision scenario"
	default:
		return "Hands-on lab"
	}
}

func buildFigure(raw string) (string, string, string, []string) {
	var spec figureSpec
	if err := json.Unmarshal([]byte(raw), &spec); err != nil {
		return "", "", "", []string{"oca-figure invalid JSON: " + err.Error()}
	}
	var probs []string
	if !strings.HasPrefix(spec.Src, "/static/course/") || strings.Contains(spec.Src, "..") {
		probs = append(probs, fmt.Sprintf("oca-figure src %q must start with /static/course/", spec.Src))
	}
	if strings.TrimSpace(spec.Alt) == "" {
		probs = append(probs, "oca-figure missing alt text")
	}
	if strings.TrimSpace(spec.Caption) == "" {
		probs = append(probs, "oca-figure missing caption")
	}
	if strings.TrimSpace(spec.Trademark) == "" {
		probs = append(probs, "oca-figure missing trademark attribution notice")
	}
	var b strings.Builder
	b.WriteString(`<figure class="oca-widget oca-figure"><img src="`)
	b.WriteString(html.EscapeString(spec.Src))
	b.WriteString(`" alt="`)
	b.WriteString(html.EscapeString(spec.Alt))
	b.WriteString(`" loading="lazy"><figcaption class="oca-tm"><span class="oca-cap">`)
	b.WriteString(html.EscapeString(spec.Caption))
	b.WriteString(`</span><span class="oca-tm-note">`)
	b.WriteString(html.EscapeString(spec.Trademark))
	b.WriteString(`</span></figcaption></figure>`)
	return b.String(), spec.Src, spec.Caption + " " + spec.Alt, probs
}
