# Content accuracy

How a lesson or question gets from draft to published, and what each item has to contain.

## Sources we accept
- Official exam objectives (Microsoft study guide, AWS exam guide, Google exam guide, Cisco exam topics, Juniper and HPE Aruba exam objectives, CompTIA exam objectives PDF).
- Official product documentation from the vendor.
- Free vendor training (Microsoft Learn, AWS Skill Builder, Google Cloud Skills Boost, Cisco NetAcad).
- RFCs and standards bodies (IETF, NIST, IEEE) for vendor-neutral topics.

## Sources we never use
- Anything recalled from a live exam, by anyone.
- Dump sites, "real exam questions" sellers, forum posts that describe exam items.
- Other training companies' questions.

Every contributor accepts this statement before their first merge:
> I wrote this from public documentation. I have not used exam recall, dumps or other providers' questions.

## Review flow
1. **Draft.** A person writes the item, or an AI drafts it. AI drafts are tagged `origin: ai-draft` and get the same checks.
2. **Automatic checks** (CI, on every pull request):
   - The YAML matches the schema.
   - Every `objective_id` exists in `data/exam-registry.yaml` for the current exam version.
   - Every source URL returns 200 and is on an allowed vendor domain.
   - Every phrase in a source's `expect` list appears on the cited page. This catches pages that moved or were rewritten, and pages that never said what the item claims. It does not replace the expert reading the page.
   - A translated item keeps the English item's option IDs and answer key.
   - The style lint passes (no em dashes, no banned phrases).
   - The correct answer and the explanation both cite at least one source.
3. **Expert review.** Someone who knows the product checks the item against the cited page. They record the doc revision or the date read.
4. **Second review.** A different reviewer checks wording, distractors and translation notes.
5. **Published.** The item goes live in the languages that have passed review.
6. **After publishing.** Learner reports, item statistics and the freshness job can send the item back to step 3.

These checks run with `go run ./cmd/oca check` (add `-links` to fetch sources) from `app/`.

## Automated release checks

The [release checklist](content-workflow.md#release-checklist-for-a-new-course-or-language) covers new courses and translations. Draft validation is separate. The release gate rejects missing or duplicate reviewer names, invalid or reversed dates, unpublished active material, undisclosed estimates, and several forms of unsupported exam prediction. Automated checks cannot authenticate reviewers, verify an answer by meaning or establish that a vendor offers an exam language.

For new editions, link checks compare cited page text with the introduction, lesson prose, branch choices, question and explanations. A match of 26 consecutive words after normalization requires rewriting. Shorter matches still need editorial review. The detector depends on readable source text and cannot identify translation of copied prose. Attribute permitted adaptations. Write the rest in your own words.

Each branch decision needs one best option and at least one alternative. Keep the same choice order, verdicts and transitions in translations. For a group of at least three decisions per possible answer position, each position must occur and none can hold over two thirds of the best answers. Check whether each transition makes sense after the learner's actual decision.

## Freshness job
Runs nightly. For each exam objectives page and each cited doc URL it stores a hash of the main text. When a hash changes, every item citing that page is flagged `needs-recheck` and drops out of simulations until someone reviews it. It also watches vendor retirement notices and new exam versions.

## Item statistics
Collected from simulation attempts (anonymous, aggregated):
- **p-value:** share of people who answered correctly. Items above 0.95 or below 0.20 go to review.
- **discrimination:** how well the item separates strong from weak candidates (point-biserial). Below 0.10 goes to review.
- **distractor picks:** a wrong option nobody picks gets rewritten.

## Question item schema (draft)
```yaml
id: az900-q-0001
exam: az-900
exam_version: "to confirm"        # matches data/exam-registry.yaml
objective_ids: [az900-2.1.3]
type: single                       # single | multi | order | match | case-study
difficulty_target: medium
origin: human                      # human | ai-draft
scenario: >
  Short real-world situation, written in plain words.
question: >
  What should the admin do?
options:
  - id: a
    text: ...
  - id: b
    text: ...
answer: [b]
explanation: >
  Why b is right and why each other option is wrong.
sources:
  - url: https://learn.microsoft.com/...
    title: Page title
    checked: 2026-11-21
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft                      # draft | in-review | published | needs-recheck | retired
translations:
  pt-br: { status: machine, reviewed_by: "" }
```

## Lesson schema (front matter, draft)
```yaml
id: az900-l-2.1
exam: az-900
objective_ids: [az900-2.1.1, az900-2.1.2]
title: ...
scenario: one paragraph describing a real situation the lesson solves
sources: [ ... ]
review: { ... }
status: draft
```
