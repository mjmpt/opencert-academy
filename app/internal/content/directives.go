package content

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html"
	"regexp"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/text"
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

type hotspotSpec struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
	W float64 `json:"w"`
	H float64 `json:"h"`
}

type flowNodeSpec struct {
	ID    string `json:"id"`
	Label string `json:"label"`
}

type walkthroughSpec struct {
	ID        string            `json:"id"`
	Mode      string            `json:"mode"` // "screen", "portal", or "flow"
	Platform  string            `json:"platform,omitempty"`
	Title     string            `json:"title"`
	Caption   string            `json:"caption,omitempty"`
	Trademark string            `json:"trademark,omitempty"`
	Nodes     []flowNodeSpec    `json:"nodes,omitempty"`
	Steps     []walkthroughStep `json:"steps"`
}

type walkthroughStep struct {
	Label       string        `json:"label"`
	Note        string        `json:"note"`
	Img         string        `json:"img,omitempty"`
	Alt         string        `json:"alt,omitempty"`
	Hotspots    []hotspotSpec `json:"hotspots,omitempty"`
	Focus       *hotspotSpec  `json:"focus,omitempty"`
	ActiveNodes []string      `json:"activeNodes,omitempty"`
	Active      []string      `json:"active,omitempty"`
}

type diagRuleSpec struct {
	Match string `json:"match"`
	Why   string `json:"why"`
}

type termTaskSpec struct {
	PromptText    string            `json:"promptText,omitempty"`
	Hint          string            `json:"hint,omitempty"`
	Output        string            `json:"output,omitempty"`
	AfterCommands map[string]string `json:"afterCommands,omitempty"`
	ID            string            `json:"id"`
	Prompt        string            `json:"prompt"`
	Accept        []string          `json:"accept"`
	Diagnostics   []diagRuleSpec    `json:"diagnostics,omitempty"`
}

type codeTestSpec struct {
	Name         string  `json:"name"`
	MustMatch    string  `json:"mustMatch,omitempty"`
	MustNotMatch string  `json:"mustNotMatch,omitempty"`
	ExpectOutput *string `json:"expectOutput,omitempty"`
}

type policyRuleSpec struct {
	ID     string `json:"id"`
	Effect string `json:"effect"`
}

type policyReqSpec struct {
	Label string `json:"label"`
}

type subnetQSpec struct {
	Label  string `json:"label"`
	Answer string `json:"answer"`
}

type branchChoiceSpec struct {
	Verdict string `json:"verdict"`
	Outcome string `json:"outcome"`
	Explain string `json:"explain"`
	Label   string `json:"label"`
	Next    string `json:"next,omitempty"`
}

type branchNodeSpec struct {
	Prompt  string             `json:"prompt"`
	Choices []branchChoiceSpec `json:"choices"`
}

type labSpec struct {
	GuidedCLI   bool                      `json:"guidedCLI,omitempty"`
	Commands    map[string]string         `json:"commands,omitempty"`
	ID          string                    `json:"id"`
	Type        string                    `json:"type"` // "terminal", "code", "policy", "subnet", "branch"
	Title       string                    `json:"title"`
	Prompt      string                    `json:"prompt,omitempty"`
	Trademark   string                    `json:"trademark,omitempty"`
	Tasks       []termTaskSpec            `json:"tasks,omitempty"`
	Lang        string                    `json:"lang,omitempty"`
	Starter     string                    `json:"starter,omitempty"`
	Tests       []codeTestSpec            `json:"tests,omitempty"`
	Diagnostics []diagRuleSpec            `json:"diagnostics,omitempty"`
	Rules       []policyRuleSpec          `json:"rules,omitempty"`
	Requests    []policyReqSpec           `json:"requests,omitempty"`
	Evaluation  string                    `json:"evaluation,omitempty"`
	CIDR        string                    `json:"cidr,omitempty"`
	Questions   []subnetQSpec             `json:"questions,omitempty"`
	Start       string                    `json:"start,omitempty"`
	Nodes       map[string]branchNodeSpec `json:"nodes,omitempty"`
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

var validCodeLangs = map[string]bool{
	"python":     true,
	"javascript": true,
	"cpp":        true,
	"java":       true,
	"sql":        true,
	"yaml":       true,
	"bicep":      true,
	"kql":        true,
	"hcl":        true,
}

type renderedLesson struct {
	HTML           string
	PlainWords     string
	HasInteractive bool
	CustomCallouts bool
	FigureRefs     []string
	WidgetIDs      []string
	Labs           []LabRef
	Problems       []string
}

func lessonCallout(line string) (kind, title string) {
	spec, ok := strings.CutPrefix(line, ":::")
	if !ok {
		return "", ""
	}
	kind, title, _ = strings.Cut(strings.TrimSpace(spec), " ")
	switch kind {
	case "brief", "exam-lens", "warning", "predict":
		return kind, strings.TrimSpace(title)
	default:
		return "", ""
	}
}

// calloutLabel allows inline code and emphasis without embedding links,
// images or block elements in a heading or disclosure control.
func calloutLabel(md goldmark.Markdown, label string) string {
	if !strings.ContainsAny(label, "`*") {
		return html.EscapeString(label)
	}
	source := []byte(label)
	doc := md.Parser().Parse(text.NewReader(source))
	if doc.ChildCount() != 1 || doc.FirstChild().Kind() != ast.KindParagraph {
		return html.EscapeString(label)
	}
	var out bytes.Buffer
	for child := doc.FirstChild().FirstChild(); child != nil; child = child.NextSibling() {
		safe := true
		_ = ast.Walk(child, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
			switch n.Kind() {
			case ast.KindText, ast.KindCodeSpan, ast.KindEmphasis:
				return ast.WalkContinue, nil
			default:
				safe = false
				return ast.WalkStop, nil
			}
		})
		if !safe || md.Renderer().Render(&out, source, child) != nil {
			return html.EscapeString(label)
		}
	}
	return out.String()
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
					markup, wid, refs, text, probs := buildWalkthrough(rawJSON)
					res.Problems = append(res.Problems, probs...)
					res.FigureRefs = append(res.FigureRefs, refs...)
					if wid != "" {
						res.WidgetIDs = append(res.WidgetIDs, wid)
					}
					if markup != "" {
						res.HasInteractive = true
						addBlock(markup)
						wordLines = append(wordLines, text)
					}
				case "oca-lab":
					markup, lab, text, probs := buildLab(rawJSON)
					res.Problems = append(res.Problems, probs...)
					if lab.ID != "" {
						res.WidgetIDs = append(res.WidgetIDs, lab.ID)
					}
					if markup != "" {
						res.Labs = append(res.Labs, lab)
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
			kind, arg := lessonCallout(trimmed)
			if kind != "" {
				var inner []string
				closed := false
				inExample := false
				for i++; i < len(lines); i++ {
					boundary := strings.TrimSpace(lines[i])
					if !inExample {
						if boundary == ":::" {
							closed = true
							break
						}
						nested, _ := lessonCallout(boundary)
						if nested != "" || boundary == "```oca-walkthrough" ||
							boundary == "```oca-lab" || boundary == "```oca-figure" {
							// Process the next directive separately after reporting the missing closer.
							i--
							break
						}
					}
					if strings.HasPrefix(boundary, "```") {
						inExample = !inExample
					}
					inner = append(inner, lines[i])
				}
				if !closed {
					res.Problems = append(res.Problems, fmt.Sprintf("unclosed :::%s callout block", kind))
					continue
				}
				innerBody := strings.Join(inner, "\n")
				wordLines = append(wordLines, arg, innerBody)
				// A one-line brief contains the scenario itself, not a short kicker.
				if kind == "brief" && strings.TrimSpace(innerBody) == "" {
					innerBody, arg = arg, ""
				}
				var ibuf bytes.Buffer
				if err := md.Convert([]byte(innerBody), &ibuf); err != nil {
					return res, err
				}
				switch kind {
				case "brief", "exam-lens", "warning":
					class := "callout-warn"
					if kind != "warning" {
						res.CustomCallouts = true
						class = "callout-scenario"
						if kind == "exam-lens" {
							class = "callout-exam"
						}
					}
					title := ""
					if arg != "" {
						title = `<p class="callout-kicker">` + calloutLabel(md, arg) + `</p>`
					}
					addBlock(`<div class="` + class + `">` + title + ibuf.String() + `</div>`)
				case "predict":
					if strings.TrimSpace(innerBody) == "" {
						res.Problems = append(res.Problems, ":::predict callout needs an answer")
					}
					prompt := arg
					if prompt == "" {
						prompt = "Predict the result before checking"
					}
					addBlock(`<details class="oca-predict"><summary>` + calloutLabel(md, prompt) + `</summary><div class="oca-predict-body">` + ibuf.String() + `</div></details>`)
				}
				continue
			}
		}
		if trimmed == ":::" {
			res.Problems = append(res.Problems, "unexpected ::: callout closing marker")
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

func validateHotspot(wid string, stepIdx int, h hotspotSpec) string {
	if h.X < 0 || h.Y < 0 || h.W <= 0 || h.H <= 0 || h.X+h.W > 100 || h.Y+h.H > 100 {
		return fmt.Sprintf("oca-walkthrough %q step %d hotspot out of 0..100%% bounds (x=%.1f y=%.1f w=%.1f h=%.1f)", wid, stepIdx+1, h.X, h.Y, h.W, h.H)
	}
	return ""
}

func buildWalkthrough(raw string) (string, string, []string, string, []string) {
	var spec walkthroughSpec
	if err := json.Unmarshal([]byte(raw), &spec); err != nil {
		return "", "", nil, "", []string{"oca-walkthrough invalid JSON: " + err.Error()}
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
	if spec.Mode == "screen" || strings.TrimSpace(spec.Platform) != "" {
		if strings.TrimSpace(spec.Trademark) == "" {
			probs = append(probs, fmt.Sprintf("oca-walkthrough %q requires a trademark attribution notice", spec.ID))
		}
	}

	nodeSet := map[string]bool{}
	if spec.Mode == "flow" {
		if len(spec.Nodes) < 2 {
			probs = append(probs, fmt.Sprintf("oca-walkthrough %q flow mode needs at least 2 nodes", spec.ID))
		}
		for _, n := range spec.Nodes {
			if strings.TrimSpace(n.ID) == "" || strings.TrimSpace(n.Label) == "" {
				probs = append(probs, fmt.Sprintf("oca-walkthrough %q flow node needs id and label", spec.ID))
			}
			nodeSet[n.ID] = true
		}
	}

	for idx, st := range spec.Steps {
		if strings.TrimSpace(st.Label) == "" || strings.TrimSpace(st.Note) == "" {
			probs = append(probs, fmt.Sprintf("oca-walkthrough %q step %d needs label and note", spec.ID, idx+1))
		}
		if spec.Mode == "screen" {
			if !strings.HasPrefix(st.Img, "/static/course/") || strings.Contains(st.Img, "..") {
				probs = append(probs, fmt.Sprintf("oca-walkthrough %q step %d img %q must start with /static/course/", spec.ID, idx+1, st.Img))
			} else {
				refs = append(refs, st.Img)
			}
			if strings.TrimSpace(st.Alt) == "" {
				probs = append(probs, fmt.Sprintf("oca-walkthrough %q step %d screen mode requires alt text", spec.ID, idx+1))
			}
			spots := st.Hotspots
			if spots == nil && st.Focus != nil {
				spots = []hotspotSpec{*st.Focus}
			}
			if len(spots) != 1 || (st.Hotspots != nil && st.Focus != nil) {
				probs = append(probs, fmt.Sprintf("oca-walkthrough %q step %d screen mode requires exactly one pixel-measured hotspot", spec.ID, idx+1))
			}
			for _, h := range spots {
				if msg := validateHotspot(spec.ID, idx, h); msg != "" {
					probs = append(probs, msg)
				}
			}
		}
		if spec.Mode == "flow" {
			active := st.ActiveNodes
			if active == nil {
				active = st.Active
			}
			for _, an := range active {
				if !nodeSet[an] {
					probs = append(probs, fmt.Sprintf("oca-walkthrough %q step %d references unknown flow node %q", spec.ID, idx+1, an))
				}
			}
		}
	}

	compact, err := compactJSON(raw)
	if err != nil {
		probs = append(probs, "oca-walkthrough compact JSON: "+err.Error())
		return "", spec.ID, refs, "", probs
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
	return b.String(), spec.ID, refs, words.String(), probs
}

func checkRegex(context, pat string) string {
	if _, err := regexp.Compile(pat); err != nil {
		return fmt.Sprintf("%s: invalid regex %q: %v", context, pat, err)
	}
	return ""
}

func buildLab(raw string) (string, LabRef, string, []string) {
	var spec labSpec
	if err := json.Unmarshal([]byte(raw), &spec); err != nil {
		return "", LabRef{}, "", []string{"oca-lab invalid JSON: " + err.Error()}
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

	switch spec.Type {
	case "terminal":
		if len(spec.Tasks) == 0 {
			probs = append(probs, fmt.Sprintf("oca-lab %q terminal needs at least one task", spec.ID))
		}
		for i, t := range spec.Tasks {
			if spec.GuidedCLI {
				if strings.TrimSpace(t.PromptText) == "" || strings.TrimSpace(t.Output) == "" || strings.TrimSpace(t.Hint) == "" {
					probs = append(probs, fmt.Sprintf("oca-lab %q guided CLI task %d needs promptText, output and hint", spec.ID, i+1))
				}
				matched := false
				for _, pat := range t.Accept {
					if ok, _ := regexp.MatchString(pat, t.Hint); ok {
						matched = true
					}
				}
				if !matched {
					probs = append(probs, fmt.Sprintf("oca-lab %q guided CLI task %d hint must be an accepted command", spec.ID, i+1))
				}
			}
			for command, output := range t.AfterCommands {
				if _, ok := spec.Commands[command]; !ok || strings.TrimSpace(output) == "" {
					probs = append(probs, fmt.Sprintf("oca-lab %q task %d invalid replacement output for %q", spec.ID, i+1, command))
				}
			}
			if strings.TrimSpace(t.Prompt) == "" || len(t.Accept) == 0 {
				probs = append(probs, fmt.Sprintf("oca-lab %q task %d needs prompt and accept patterns", spec.ID, i+1))
			}
			for _, pat := range t.Accept {
				if msg := checkRegex(fmt.Sprintf("oca-lab %q task %d accept", spec.ID, i+1), pat); msg != "" {
					probs = append(probs, msg)
				}
			}
			for _, d := range t.Diagnostics {
				if msg := checkRegex(fmt.Sprintf("oca-lab %q task %d diagnostic", spec.ID, i+1), d.Match); msg != "" {
					probs = append(probs, msg)
				}
			}
		}
	case "code":
		if !validCodeLangs[spec.Lang] {
			probs = append(probs, fmt.Sprintf("oca-lab %q unsupported code lang %q", spec.ID, spec.Lang))
		}
		if strings.TrimSpace(spec.Starter) == "" {
			probs = append(probs, fmt.Sprintf("oca-lab %q code lab needs starter code", spec.ID))
		}
		if len(spec.Tests) == 0 {
			probs = append(probs, fmt.Sprintf("oca-lab %q code lab needs at least one test", spec.ID))
		}
		for i, t := range spec.Tests {
			if t.MustMatch == "" && t.MustNotMatch == "" && t.ExpectOutput == nil {
				probs = append(probs, fmt.Sprintf("oca-lab %q test %d needs an assertion", spec.ID, i+1))
			}
			if t.ExpectOutput != nil && spec.Lang != "python" {
				probs = append(probs, fmt.Sprintf("oca-lab %q test %d expectOutput requires the Python runner", spec.ID, i+1))
			}
			if t.MustMatch != "" {
				if msg := checkRegex(fmt.Sprintf("oca-lab %q test %d mustMatch", spec.ID, i+1), t.MustMatch); msg != "" {
					probs = append(probs, msg)
				}
			}
			if t.MustNotMatch != "" {
				if msg := checkRegex(fmt.Sprintf("oca-lab %q test %d mustNotMatch", spec.ID, i+1), t.MustNotMatch); msg != "" {
					probs = append(probs, msg)
				}
			}
		}
		for i, d := range spec.Diagnostics {
			if msg := checkRegex(fmt.Sprintf("oca-lab %q diagnostic %d", spec.ID, i+1), d.Match); msg != "" {
				probs = append(probs, msg)
			}
		}
	case "policy":
		if spec.Evaluation != "" && spec.Evaluation != "deny-overrides" && spec.Evaluation != "first-match" {
			probs = append(probs, fmt.Sprintf("oca-lab %q unsupported policy evaluation %q", spec.ID, spec.Evaluation))
		}
		if len(spec.Rules) == 0 || len(spec.Requests) == 0 {
			probs = append(probs, fmt.Sprintf("oca-lab %q policy needs rules and requests", spec.ID))
		}
		for _, r := range spec.Rules {
			if r.Effect != "ALLOW" && r.Effect != "DENY" {
				probs = append(probs, fmt.Sprintf("oca-lab %q policy rule %q effect must be ALLOW or DENY", spec.ID, r.ID))
			}
		}
	case "subnet":
		if strings.TrimSpace(spec.CIDR) == "" || len(spec.Questions) == 0 {
			probs = append(probs, fmt.Sprintf("oca-lab %q subnet needs cidr and questions", spec.ID))
		}
		for i, q := range spec.Questions {
			if strings.TrimSpace(q.Label) == "" || strings.TrimSpace(q.Answer) == "" {
				probs = append(probs, fmt.Sprintf("oca-lab %q subnet question %d needs label and answer", spec.ID, i+1))
			}
		}
	case "branch":
		if strings.TrimSpace(spec.Start) == "" || len(spec.Nodes) == 0 {
			probs = append(probs, fmt.Sprintf("oca-lab %q branch needs start and nodes", spec.ID))
		} else if _, ok := spec.Nodes[spec.Start]; !ok {
			probs = append(probs, fmt.Sprintf("oca-lab %q branch start %q not found in nodes", spec.ID, spec.Start))
		}
		for nid, nd := range spec.Nodes {
			if strings.TrimSpace(nd.Prompt) == "" || len(nd.Choices) == 0 {
				probs = append(probs, fmt.Sprintf("oca-lab %q branch node %q needs prompt and choices", spec.ID, nid))
			}
			for _, ch := range nd.Choices {
				if ch.Next != "" {
					if _, ok := spec.Nodes[ch.Next]; !ok {
						probs = append(probs, fmt.Sprintf("oca-lab %q branch node %q links to unknown next node %q", spec.ID, nid, ch.Next))
					}
				}
			}
		}
	}

	compact, err := compactJSON(raw)
	if err != nil {
		probs = append(probs, "oca-lab compact JSON: "+err.Error())
		return "", LabRef{ID: spec.ID, Title: spec.Title}, "", probs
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
	ref := LabRef{ID: spec.ID, Title: spec.Title}
	if spec.Type == "branch" {
		ref.branch = spec.Nodes
	}
	return b.String(), ref, spec.Title + " " + spec.Prompt, probs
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
