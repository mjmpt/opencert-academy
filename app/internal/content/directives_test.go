package content

import (
	"strings"
	"testing"
)

func TestSemanticCalloutsAndPredict(t *testing.T) {
	body := `:::brief Incident Ticket
An alert fired on the edge router.
:::

## How OSPF chooses a path

Short concept text.

:::predict Which router becomes the DR?
The router with the highest priority (then highest Router ID).
:::

:::warning Watch the MTU mismatch
Mismatched MTU values leave neighbors stuck in EXSTART.
:::

:::exam-lens Exam criteria
Distinguish EXSTART from 2WAY.
:::
`
	res, err := renderLessonBody([]byte(body), Markdown())
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Problems) != 0 {
		t.Fatalf("unexpected problems: %v", res.Problems)
	}
	if !res.CustomCallouts {
		t.Error("expected CustomCallouts=true")
	}
	for _, want := range []string{
		`<div class="callout-scenario"><p class="callout-kicker">Incident Ticket</p>`,
		`<details class="oca-predict"><summary>Which router becomes the DR?</summary>`,
		`<div class="callout-warn"><p class="callout-kicker">Watch the MTU mismatch</p>`,
		`<div class="callout-exam"><p class="callout-kicker">Exam criteria</p>`,
	} {
		if !strings.Contains(res.HTML, want) {
			t.Errorf("missing %q in %s", want, res.HTML)
		}
	}
	if strings.Contains(res.HTML, "style=") {
		t.Errorf("unexpected inline style in rendered directives: %s", res.HTML)
	}
}

func TestWalkthroughEnforcesTrademarkAttribution(t *testing.T) {
	missingTM := "```oca-walkthrough\n" + `{
  "id": "w1",
  "mode": "portal",
  "platform": "Microsoft Azure Portal",
  "title": "Create a user",
  "steps": [{"label": "Step 1", "note": "Open Entra ID"}]
}` + "\n```\n"
	res, err := renderLessonBody([]byte(missingTM), Markdown())
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Problems) == 0 || !strings.Contains(res.Problems[0], "trademark") {
		t.Fatalf("expected trademark validation error, got %v", res.Problems)
	}

	valid := "```oca-walkthrough\n" + `{
  "id": "w1",
  "mode": "portal",
  "platform": "Microsoft Azure Portal",
  "title": "Create a user",
  "caption": "Creating a cloud account in Entra ID.",
  "trademark": "Illustrative schematic. Microsoft Azure is a trademark of Microsoft Corporation.",
  "steps": [{"label": "Step 1", "note": "Open Entra ID"}]
}` + "\n```\n"
	res2, err := renderLessonBody([]byte(valid), Markdown())
	if err != nil {
		t.Fatal(err)
	}
	if len(res2.Problems) != 0 {
		t.Fatalf("unexpected problems: %v", res2.Problems)
	}
	if !res2.HasInteractive {
		t.Error("expected HasInteractive=true")
	}
	if strings.Contains(res2.HTML, "<script") {
		t.Error("walkthrough HTML must use inert <template>, never <script>")
	}
	if !strings.Contains(res2.HTML, `class="oca-tm-note">Illustrative schematic. Microsoft Azure is a trademark of Microsoft Corporation.</span>`) {
		t.Errorf("missing trademark attribution footer in %s", res2.HTML)
	}
}

func TestLabAndAssetSizeGuardrails(t *testing.T) {
	goodLesson := `---
id: ex1-l-1
exam: ex-1
exam_version: "v1"
objective_ids: [ex1-1.1]
lang: en
title: "Interactive test"
summary: "Summary."
origin: human
sources:
  - { url: "https://learn.microsoft.com/x", title: "T", checked: 2026-12-23 }
status: draft
---

` + "```oca-lab\n" + `{
  "id": "lab-1",
  "type": "terminal",
  "title": "Filter logs",
  "prompt": "Find errors in nightly.log."
}` + "\n```\n\n```oca-figure\n" + `{
  "src": "/static/course/ex-1/diagram.svg",
  "alt": "Flow diagram",
  "caption": "Service flow.",
  "trademark": "Illustrative diagram. Example is a trademark of Example Corp."
}` + "\n```\n"

	lib := writeLib(t, map[string]string{
		"v/ex-1/en/lessons/l1.md":   goodLesson,
		"v/ex-1/assets/diagram.svg": `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 10 10"></svg>`,
	})
	if probs := lib.Check(); len(probs) != 0 {
		t.Fatalf("expected clean check, got %v", probs)
	}
	if len(lib.Lessons) != 1 || !lib.Lessons[0].HasInteractive {
		t.Fatal("expected lesson with HasInteractive=true")
	}

	// Reject raw PNG assets in content/<vendor>/<exam>/assets/
	badLib := writeLib(t, map[string]string{
		"v/ex-1/assets/huge.png": "fake-png",
	})
	probs := badLib.Check()
	if len(probs) == 0 || !strings.Contains(probs[0].Msg, "unsupported course asset format") {
		t.Fatalf("expected PNG rejection, got %v", probs)
	}
}

func TestScreenWalkthroughTracksAssetRefs(t *testing.T) {
	screen := "```oca-walkthrough\n" + `{
  "id": "sc1",
  "mode": "screen",
  "platform": "Microsoft Entra admin center",
  "title": "Real screen test",
  "trademark": "Microsoft Entra is a trademark of Microsoft Corporation.",
  "steps": [{"label": "Step 1", "note": "Click button", "img": "/static/course/ex-1/s1.webp"}]
}` + "\n```\n"
	res, err := renderLessonBody([]byte(screen), Markdown())
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Problems) != 0 {
		t.Fatalf("unexpected problems: %v", res.Problems)
	}
	if len(res.FigureRefs) != 1 || res.FigureRefs[0] != "/static/course/ex-1/s1.webp" {
		t.Fatalf("expected asset ref tracked, got %v", res.FigureRefs)
	}
}
