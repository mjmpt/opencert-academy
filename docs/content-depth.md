# Content depth standard (updated 2026-12-23)

Every course must meet this standard before launch. It applies to new courses, successor updates, and upgraded existing courses.

## Lesson length and shape
- Every English lesson has **at least 1,100 words** of body text (front matter not counted). Aim for 1,200 to 1,800. A lesson above 2,200 words should be split.
- A broad objective gets **two or three lessons** (suffix `b`, `c`: `saa-l-1.1`, `saa-l-1.1b`, `saa-l-1.1c`), each on its own sub-topic, each at least 1,100 words. Use the objective's vendor sub-bullets (or the official skills list) to decide the split.
- Course size floor (English): fundamentals or entry exams at least 20 lessons; associate exams at least 28; professional or expert exams at least 40. More if the objectives need it.
- **Course archetypes & natural headings (replaces the legacy fixed 6-heading pattern)**:
  - Set `archetype` on the exam in `data/exams/*.yaml` (or `data/exam-registry.yaml`): `cloud-ops`, `systems-cli`, `net-sec`, `dev-code`, `data-ai`, or `gov-mgmt`.
  - Use **topic-specific H2 headings** that fit the discipline instead of repeating identical boilerplate headings (`What you need to know`, `Common pitfalls`, `Summary`) on every lesson. Never copy-paste identical verification paragraphs or verbatim H3-copy summaries across lessons.
  - Use explicit semantic callouts where helpful: `:::brief <Title>` (real ticket, outage, bug report, or audit case), `:::predict <Prompt>` (active recall before revealing), `:::warning <Title>` (operational gotchas, subtle bugs, misconfigurations), and `:::exam-lens <Title>` (what the objective tests). Legacy 6-H2 lessons keep rendering cleanly during migration.
  - Include worked examples, real commands/configs/code, and at least one **comparison table** where the topic allows.
- At least 2 sources per lesson, each with `expect` phrases verified the same day (`oca check -links`). Prefer the exact doc page for each fact.

## Selective visual walkthroughs & interactive labs
- **Selective placement (do NOT force widgets onto every lesson)**: Add screenshots, animations, or interactive labs only where a real-world platform example or hands-on exercise genuinely improves understanding (typically 30% to 50% of lessons in a course). Purely conceptual, terminology, or policy-comparison lessons stay crisp, varied prose with tables and semantic callouts.
- **Real platform screenshots (`oca-walkthrough`, `mode: "screen"`)**:
  - Use authentic vendor, open-source tool, or developer sandbox captures with an image license or permission that covers use on the site. Include any exact credit required by those terms. Compress captures to `.webp` or `.avif` under `content/<vendor>/<exam>/assets/` (shared once across all course languages, max 85 KB per raster image and 25 KB per `.svg`/`.json`). The content checker rejects raw PNG, JPG, GIF, and video.
  - Highlight ONE clear, exact UI control per step (`hotspots`), measured precisely against the real image dimensions and visually verified in headless Chromium before shipping.
  - Every visual or walkthrough referencing a vendor product MUST include a `trademark` attribution notice crediting the owner (and CC BY 4.0 credit where adapted), with zero vendor logos.
  - Record the exact source of each capture, the license or permission for redistribution, any edits to the image, and the pixel bounds and Chromium evidence for each hotspot.
- **Hands-on interactive labs (`oca-lab`)**:
  - Supported zero-install browser types: `terminal` (inline Bash/Cisco/Cloud/K8s console with virtual filesystem and pipes), `code` (dark line-numbered IDE + validator/Python runner), `policy` (IAM/RBAC/ACL/firewall evaluator), `subnet` (CIDR calculation drill), and `branch` (governance/troubleshooting decision tree).
  - Use `guidedCLI: true` for a scripted device session with mode changes. Give each task its current `promptText`, an exact command in `hint`, anchored `accept` patterns and a nonempty simulated `output`. A device filter such as `show | compare` stays one command. Only the current task is available. Label the simulation and supply the device title, input label, placeholder, welcome message and badge.
  - For a terminal exercise with two captures, put the initial output in `commands`. A task can supply `afterCommands` keyed by those same commands. The current command returns the earlier capture. Later reads use the replacement until the console resets. Update every supported alias and explain which simulated event separates the captures.
  - Link to the exact public vendor example or product reference for each worked command, manifest, or policy. Identify adapted names and values and label simulated output.
  - `oca check` and `app/scan.sh` check widget structure and compile author-supplied patterns. Check behavior against vendor documentation and exercise correct and incorrect inputs in the rendered browser. Record the evidence for each reviewed lesson.

## Accuracy
- Every fact (limits, defaults, names, prices, port numbers, timers, command syntax) must be on the cited page or in a standard (RFC, NIST, IEEE). If a fact cannot be verified on an allowed source, leave it out or write it as general practice.
- Use **current product names** (check the vendor page). Mention a former name once, in parentheses.
- Commands must be syntactically right for the platform (Azure CLI / PowerShell, AWS CLI v2, gcloud, Cisco IOS XE, Junos, AOS-CX, RHEL 10 Bash). For vendors whose docs block the checker (cisco.com, Aruba techdocs), keep commands to well-known, stable syntax.
- Re-check the registry facts of the exam (version string, domains, weights, objectives) against the vendor page before expanding. If the vendor changed the outline, update the registry and the lessons.

## Questions
- At least **3 questions per objective** and at least 2 questions whose `objective_ids` include each lesson's first objective. The pool must hold at least 1.2 times the real exam's question count (use the registry `practice.questions`), rounded up. This floor allows substantial reuse across attempts. Report the [minimum overlap and domain coverage](course-review.md#depth-and-practice).
- Scenario-based, four options (or the vendor's multi-select style), explanation for the right answer and for every wrong one. Mix easy, medium and hard.
- Checkpoint quizzes appear every 3 lessons (inside each section) and draw from the questions of those 3 lessons' objectives.

## Practical projects

Apply the [project and bank review](course-review.md#depth-and-practice) in every language. Check the learner-facing brief, choices, hints and feedback alongside the source question. Use linked decisions with a verifiable outcome.

## Translations
- Content exists only in languages the vendor offers the exam in (see `exam_languages` in the registry). The English source is the single original; every translation follows it.
- Every translation must match the final English: same lessons (including new `b`/`c` lessons), same depth, and shared `/static/course/<exam>/*` assets (localized captions/prompts in the translation; product names and CLI syntax stay in English).
- Rules in `docs/content-workflow.md` (same ids, option ids, product names in English, "fabricante" in pt-br).
- Update the course `intro.md` in every language when lessons are added (topics, and remove any "lessons are in English for now" line once translated).

## Done means
- `oca check -exam <id> -release -links -timeout 15m` shows 0 problems for the course (including all archetypes, widgets, regexes, hotspots, trademarks, and shared assets).
- `oca lint content/<vendor>/<exam>` is clean.
- `app/scan.sh` passes cleanly and `oca static` stays safely within the 1 GB GitHub Pages budget (warn at 800 MB, fail at 900 MB).
- Word counts: no English lesson under 1,100 words; use a 15% difference as a review signal only where word counts are comparable. For languages without space-delimited words, compare sections, decisions, examples, tables and explanations directly.
