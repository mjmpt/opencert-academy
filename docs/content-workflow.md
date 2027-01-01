# Content workflow (for any writer, human or AI)

Read `AGENTS.md` (hard rules), `docs/style-guide.md` and `docs/content-accuracy.md` first.

Follow the [course review checklist](course-review.md) for each affected language, including projects outside the content tree. Keep an item inventory separate from reviewer sign-off.

## Release checklist for a new course or language

1. Keep drafts local. Run `oca check -exam <id> -links` during authoring. Read the actual sources, including the registry pages. Record the date, exam language evidence and any limits. If sources disagree or cannot be verified, keep the vendor value at `to confirm` and mark the corresponding practice field in `practice.estimated`. Explain local choices in every introduction. Separate study groups from official domains. Never predict the wording, emphasis or frequency of exam questions.
2. Review every lesson, lab path, question, option, rationale and project in each language. Recalculate each example from the visible inputs. Check units, periods, rounding and what the denominator measures. Try every distractor against the scenario. Check translated answer meanings against the original and preserve existing option IDs. Complete the projects without opening the solution.
3. Record the technical and separate editorial reviews using the review block in `docs/content-accuracy.md`. Include the intro. Record real reviewer identities, roles and dates and keep item-level evidence. Explicitly label AI reviews. Never invent sign-off or copy the English approval to a translation. Resolve findings and recheck changed text before marking items published.
4. From `app/`, run `go run ./cmd/oca check -exam <id> -release -links -timeout 15m`. Resolve failures and inspect any access warnings manually. From the repository root run targeted lint and `sh app/scan.sh`. The latter runs release checks in CI. The static export also verifies local review and lab rules before writing.
5. Check the export and live site in Chromium and WebKit. Include mobile layouts, a saved offline lesson, project outcomes and a complete timed attempt. Compare the published question banks, coverage and lesson text with the approved export. Record the revision, checks and remaining gaps.

The release gate applies to FOCP and new editions. The frozen list in `app/internal/content/legacy_editions.txt` isolates the pre-existing review backlog at `fa92bf94e`. Remove entries as their reviews finish. Never add a new edition to bypass a failure.

## Before starting a translation
- Confirm that candidates can sit the current exam code or version in the proposed language. Use the vendor's or certification body's exam page, or an official listing from an authorized exam provider or regional member board. The listing must identify the exam language, not just the language of the booking page.
- Record the source URL, date checked and any provider or country limits in the exam registry before starting. A translated syllabus, training course or site interface is not evidence that the exam is offered in that language. If availability is unconfirmed, do not translate.
- If a language is withdrawn, do not create or expand an active edition for it. For published material, follow the archive policy described in `README.md`.

## Where things go
- Exam facts: `data/exam-registry.yaml` (original 7 exams) or **one file per exam in `data/exams/<exam-id>.yaml`** with the same shape:
  ```yaml
  exams:
    - id: az-104
      vendor: Microsoft
      name: "..."
      code: AZ-104
      version: "skills measured as of YYYY-MM-DD"   # lessons/questions must copy this string exactly into exam_version
      target_for_content: true
      exam_languages: [en, ...]
      question_count: not stated
      duration_minutes: 100
      passing_score: "700 (scaled)"
      price_usd: "..."
      retirement: not stated
      sources: [https://vendor-page-you-read]
      domains:
        - id: az104-1
          name: "<vendor wording>"
          weight: "20-25%"
          objectives:
            - id: az104-1.1
              name: "<vendor wording>"
  ```
  Verify values on the vendor's own page (fetch it). For `exam_languages`, use the sources listed under Before starting a translation. Unknown stays `not stated` or `to confirm`. Look at the existing entries in `data/exam-registry.yaml` for real examples. CompTIA and ISC2 forbid reproducing their objective bullets: use domain and objective titles only.
- Lessons: `content/<vendor>/<exam>/<lang>/lessons/<prefix>-l-<d>.<o>.md`. Questions: `content/<vendor>/<exam>/<lang>/questions/<prefix>-q-0001.yaml`.
  Examples to copy the shape from: `content/comptia/secplus-v8/en/` (English), `content/aws/clf-c02/pt-br/` (translation files).
- Course introduction: `content/<vendor>/<exam>/<lang>/intro.md`, front matter `exam`, `lang`, `level`, `summary` (one or two sentences, shown on catalog tiles and search), `audience`, `goal`, `topics` (list of 4 to 6), `origin`, `status`, `sources` (the vendor's exam or training page), then a short "what to expect" body. Our own words; the English file needs at least one source. Translated intros include a `domain_names` map keyed by registry domain ID. These headings appear in course outlines, lessons and practice results. Keep the summary, audience, goal, topics and body in the study language.
- For a translated course, check the rendered exam facts. Short translations in `app/internal/i18n/exam_facts.json` use the exact registry value as the key. Use `*` only for language-neutral dates, codes and numbers. Update the translation when the registry wording changes.
- Registry `aliases:` (other names people search for) and `practice:` (questions, minutes, scale_min/scale_max or percent, pass, `estimated:` list for values the vendor does not publish, note) are set per exam; see the existing entries.
- At least one lesson per registry objective (lessons attach to the objective of their first `objective_ids` entry). At least 3 questions per objective, scenario-based, four options, explanation for the right answer and for each wrong one.
- Every lesson and question: `origin: ai-draft`, `status: draft`, `review:` block with empty names, at least two sources per lesson and one per question on allowed domains (`app/internal/content/check.go` `AllowedSourceDomains`) with `checked: <today>` and one or more `expect` phrases that really occur on the page (lower-case match on the page text).
- Translation drafts may start with `id`, `exam`, `lang`, and the translated text (title, summary, body; or scenario, question, options with the **same option ids**, explanation). Technical facts and keys can be inherited from English. New editions require their own status and review records before release. Product names and CLI stay in English; give a localized concept name with the English term in parentheses on first use. pt-br uses "fabricante" for vendor.

## Helpers
- `tools/content/qgen.ps1`: question YAML from a compact spec (see the header of the script). `-Lang pt-br` writes translation files.
- `tools/content/split.ps1`: split a bundle file (lines `@@@ relative/path`) into many files. Write the bundle in the scratchpad.
- `tools/content/srccheck.go`: fetch URLs and test expect phrases before writing (build/run it in WSL from its own folder).

## Authoring checks
```
mkdir -p _scratch
bin=$(mktemp "$PWD/_scratch/oca.XXXXXX")
(cd app && go build -o "$bin" ./cmd/oca)
"$bin" check -exam <exam-id> -links
"$bin" lint content/<vendor>/<exam>
```
Lint paths are relative to the project root. A missing explicit path fails the command. Confirm the file count. During authoring, use `go run ./cmd/oca check -exam <exam-id> -links` from `app/` to load only the selected courses. Run `sh app/scan.sh` from the root before shipping.
NIST CSRC glossary pages (`csrc.nist.gov/glossary/term/<term_with_underscores>`) and NIST SP landing pages are reliable, fetchable sources for security topics; some glossary slugs 404 (governance, compliance, redundancy, network_segmentation, data_classification, security_awareness).
Other writers may be working at the same time: problems in folders that are not yours are not yours to fix.

## Writing rules that the lint enforces
No em dashes, no spaced hyphens as dashes, nothing from `tools/style/banned.txt`. Short sentences, real admin scenarios (a ticket, a change window, an outage). Never copy vendor text beyond a short quote (Microsoft Learn is CC BY 4.0; others: explain in your own words). No exam dumps or recalled questions.

## Do not write
No notes in lesson or question text saying the content awaits expert or human review or validation. The review state lives only in the `review:` and `status:` metadata.
