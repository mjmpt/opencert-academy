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

func TestPredictRequiresAnswer(t *testing.T) {
	res, err := renderLessonBody([]byte(":::predict Which port accepts the request?\n \n:::"), Markdown())
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Problems) != 1 || res.Problems[0] != ":::predict callout needs an answer" {
		t.Fatalf("expected a missing prediction answer problem, got %v", res.Problems)
	}
}

func TestMissingCalloutClosersDoNotHideLaterExercises(t *testing.T) {
	body := ":::brief Ticket\n" +
		"```oca-walkthrough\n" +
		`{"id":"w1","mode":"portal","title":"Review","steps":[{"label":"Inspect the queue","note":"Read the item status"}]}` +
		"\n```\n\n" +
		":::predict What changes?\nThe other items stay pending.\n" +
		":::warning Inspect only the active item\nCheck its state first.\n:::\n"
	res, err := renderLessonBody([]byte(body), Markdown())
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Problems) != 2 || res.Problems[0] != "unclosed :::brief callout block" ||
		res.Problems[1] != "unclosed :::predict callout block" {
		t.Fatalf("expected both missing callout closers, got %v", res.Problems)
	}
	if !strings.Contains(res.HTML, `data-wid="w1"`) || !strings.Contains(res.HTML, `class="callout-warn"`) {
		t.Fatal("a missing callout closer hid a later exercise or warning")
	}
}

func TestCalloutMarkerInsideFencedExample(t *testing.T) {
	body := ":::brief Ticket\n```text\n:::\n:::warning example\n```\n:::\n:::"
	res, err := renderLessonBody([]byte(body), Markdown())
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Problems) != 1 || res.Problems[0] != "unexpected ::: callout closing marker" {
		t.Fatalf("expected only the stray closer outside the example, got %v", res.Problems)
	}
	if !strings.Contains(res.HTML, `class="callout-scenario"`) {
		t.Fatal("the enclosing callout did not render")
	}
}

func TestWalkthroughEnforcesTrademarkAndBounds(t *testing.T) {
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

	outOfBounds := "```oca-walkthrough\n" + `{
  "id": "w2",
  "mode": "screen",
  "platform": "Microsoft Entra",
  "title": "Bad hotspot",
  "trademark": "Microsoft Entra is a trademark of Microsoft Corporation.",
  "steps": [{"label": "Step 1", "note": "Click button", "img": "/static/course/ex-1/s.webp", "alt": "Alt", "hotspots": [{"x": 95, "y": 10, "w": 20, "h": 10}]}]
}` + "\n```\n"
	resOOB, err := renderLessonBody([]byte(outOfBounds), Markdown())
	if err != nil {
		t.Fatal(err)
	}
	if len(resOOB.Problems) == 0 || !strings.Contains(resOOB.Problems[0], "out of 0..100% bounds") {
		t.Fatalf("expected hotspot bounds error, got %v", resOOB.Problems)
	}

	valid := "```oca-walkthrough\n" + `{
  "id": "w1",
  "mode": "screen",
  "platform": "Microsoft Entra admin center",
  "title": "Create a user",
  "caption": "Creating a cloud account in Entra ID.",
  "trademark": "Microsoft Entra is a trademark of Microsoft Corporation.",
  "steps": [{"label": "Step 1", "note": "Open Entra ID", "img": "/static/course/ex-1/s1.webp", "alt": "Entra blade", "hotspots": [{"x": 10, "y": 20, "w": 15, "h": 8}]}]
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
	if len(res2.FigureRefs) != 1 || res2.FigureRefs[0] != "/static/course/ex-1/s1.webp" {
		t.Fatalf("expected tracked screen img ref, got %v", res2.FigureRefs)
	}
	if strings.Contains(res2.HTML, "<script") {
		t.Error("walkthrough HTML must use inert <template>, never <script>")
	}
	if !strings.Contains(res2.HTML, `class="oca-tm-note">Microsoft Entra is a trademark of Microsoft Corporation.</span>`) {
		t.Errorf("missing trademark attribution footer in %s", res2.HTML)
	}

	twoTargets := strings.Replace(valid, `"h": 8}]`, `"h": 8}, {"x": 40, "y": 50, "w": 5, "h": 5}]`, 1)
	res3, err := renderLessonBody([]byte(twoTargets), Markdown())
	if err != nil {
		t.Fatal(err)
	}
	if len(res3.Problems) != 1 || !strings.Contains(res3.Problems[0], "exactly one pixel-measured hotspot") {
		t.Fatalf("expected single-target validation, got %v", res3.Problems)
	}
}

func TestWidgetValidationChecksBrowserBehavior(t *testing.T) {
	flow := `{"id":"flow","mode":"flow","title":"Flow","nodes":[{"id":"a","label":"A"},{"id":"b","label":"B"}],"steps":[{"label":"Start","note":"Start at a","active":["missing"]}]}`
	_, _, _, _, flowProblems := buildWalkthrough(flow)
	if len(flowProblems) != 1 || !strings.Contains(flowProblems[0], "unknown flow node") {
		t.Fatalf("expected invalid active node, got %v", flowProblems)
	}

	lab := `{"id":"lab","type":"code","lang":"yaml","title":"Edit","starter":"a: 1","tests":[{"name":"unimplemented"},{"name":"output","expectOutput":"1"}]}`
	_, _, _, labProblems := buildLab(lab)
	if len(labProblems) != 2 || !strings.Contains(labProblems[0], "needs an assertion") || !strings.Contains(labProblems[1], "requires the Python runner") {
		t.Fatalf("expected unusable test assertions to fail, got %v", labProblems)
	}
}

func TestLabDeepValidationAndAssetGuardrails(t *testing.T) {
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
  "prompt": "Find errors in nightly.log.",
  "tasks": [{"id": "t1", "prompt": "Find errors", "accept": ["^grep\\s+-i\\s+error"]}]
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

	// Reject raw PNG and unreferenced orphan assets
	badLib := writeLib(t, map[string]string{
		"v/ex-1/assets/huge.png":   "fake-png",
		"v/ex-1/assets/orphan.svg": `<svg/>`,
	})
	probs := badLib.Check()
	joined := ""
	for _, p := range probs {
		joined += p.Msg + "\n"
	}
	if !strings.Contains(joined, "unsupported course asset format") || !strings.Contains(joined, "unreferenced course asset") {
		t.Fatalf("expected PNG and orphan asset checks to trigger, got:\n%s", joined)
	}

	// Reject invalid regex in terminal task and broken branch next node
	badRegex := "```oca-lab\n" + `{"id":"bad-r","type":"terminal","title":"T","tasks":[{"id":"t1","prompt":"P","accept":["[unclosed"]}]}` + "\n```\n"
	rBad, err := renderLessonBody([]byte(badRegex), Markdown())
	if err != nil {
		t.Fatal(err)
	}
	if len(rBad.Problems) == 0 || !strings.Contains(rBad.Problems[0], "invalid regex") {
		t.Fatalf("expected invalid regex problem, got %v", rBad.Problems)
	}

	badBranch := "```oca-lab\n" + `{"id":"bad-b","type":"branch","title":"B","start":"n1","nodes":{"n1":{"prompt":"P","choices":[{"label":"C","next":"missing"}]}}}` + "\n```\n"
	bBad, err := renderLessonBody([]byte(badBranch), Markdown())
	if err != nil {
		t.Fatal(err)
	}
	if len(bBad.Problems) == 0 || !strings.Contains(bBad.Problems[0], "unknown next node") {
		t.Fatalf("expected unknown branch next node problem, got %v", bBad.Problems)
	}
}

func TestOneLineBriefAndInlinePrompt(t *testing.T) {
	body := ":::brief Investigate **P1** on `Gi1/0/14`.\n:::\n\n:::predict What does `show logging` report?\nA BPDU.\n:::\n"
	res, err := renderLessonBody([]byte(body), Markdown())
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`<div class="callout-scenario"><p>Investigate <strong>P1</strong> on <code>Gi1/0/14</code>.</p>`, `<summary>What does <code>show logging</code> report?</summary>`} {
		if !strings.Contains(res.HTML, want) {
			t.Errorf("missing %q in %s", want, res.HTML)
		}
	}
}

func TestCalloutLabelEscapesUnsafeMarkup(t *testing.T) {
	for _, label := range []string{"`cmd` <script>alert(1)</script>", "**go** [link](https://example.com)", "**go** ![image](https://example.com)", "# `heading`"} {
		if got := calloutLabel(Markdown(), label); strings.Contains(got, "<") {
			t.Errorf("unexpected markup in %q", got)
		}
	}
}

func TestTerminalCaptureUpdates(t *testing.T) {
	const lab = `{"id":"counters","type":"terminal","title":"Read counters","commands":{"show port":"before"},"tasks":[{"prompt":"Read","accept":["^show port$"],"afterCommands":{"show port":"after"}}]}`
	for _, tc := range []struct {
		raw   string
		valid bool
	}{
		{lab, true},
		{strings.Replace(lab, `"show port":"after"`, `"unknown":"after"`, 1), false},
		{strings.Replace(lab, `"after"`, `""`, 1), false},
	} {
		_, _, _, problems := buildLab(tc.raw)
		if (len(problems) == 0) != tc.valid {
			t.Errorf("valid=%v, problems=%v", tc.valid, problems)
		}
	}
}

func TestGuidedCLI(t *testing.T) {
	const lab = `{"id":"compare","type":"terminal","guidedCLI":true,"title":"Review","tasks":[{"prompt":"Compare","promptText":"lab#","hint":"show | compare","output":"[edit]","accept":["^show [|] compare$"]}]}`
	for _, tc := range []struct {
		raw   string
		valid bool
	}{
		{lab, true},
		{strings.Replace(lab, "lab#", "", 1), false},
		{strings.Replace(lab, "[edit]", "", 1), false},
		{strings.Replace(lab, "show | compare", "commit", 1), false},
	} {
		_, _, _, problems := buildLab(tc.raw)
		if (len(problems) == 0) != tc.valid {
			t.Errorf("valid=%v, problems=%v", tc.valid, problems)
		}
	}
}
