# Content depth standard (2026-11-23)

Early modules were too short to learn from. Every course must meet this standard before launch. It applies to new courses and to every existing course.

## Lesson length and shape
- Every English lesson has **at least 1,100 words** of body text (front matter not counted). Aim for 1,200 to 1,800. A lesson above 2,200 words should be split.
- A broad objective gets **two or three lessons** (suffix `b`, `c`: `saa-l-1.1`, `saa-l-1.1b`, `saa-l-1.1c`), each on its own sub-topic, each at least 1,100 words. Use the objective's vendor sub-bullets (or the official skills list) to decide the split.
- Course size floor (English): fundamentals or entry exams at least 20 lessons; associate exams at least 28; professional or expert exams at least 40. More if the objectives need it.
- Body sections, in this order (headings in the lesson language):
  1. `## Scenario`: a real admin or analyst situation (ticket, change window, outage, audit finding) that the lesson resolves.
  2. `## What you need to know`: the concepts with `###` sub-headings. Explain *why* as well as *what*. Include definitions, limits and defaults that the vendor documents, and how related services or features compare.
  3. `## How it works in practice`: a worked example, step by step. Use real commands, CLI, console paths, configuration snippets, policy JSON, packet or log samples, or calculations (subnetting, risk, cost) in fenced code blocks where the topic has them.
  4. At least one **comparison table** (feature A vs B, option vs when to use it) where the topic allows.
  5. `## Common pitfalls`: 4 to 6 mistakes people make in real work and on the exam, and what to do instead.
  6. `## Exam focus`: 3 to 6 bullets on what the objective expects you to be able to decide or do (from the vendor objective wording, in our own words). No recalled exam questions.
  7. `## Summary`: 4 to 7 bullets.
- At least 2 sources per lesson, each with `expect` phrases verified the same day (`srccheck`). Prefer the exact doc page for each fact.

## Accuracy
- Every fact (limits, defaults, names, prices, port numbers, timers, command syntax) must be on the cited page or in a standard (RFC, NIST, IEEE). If a fact cannot be verified on an allowed source, leave it out or write it as general practice.
- Use **current product names** (check the vendor page). Mention a former name once, in parentheses.
- Commands must be syntactically right for the platform (Azure CLI / PowerShell, AWS CLI v2, gcloud, Cisco IOS XE, Junos, AOS-CX). For vendors whose docs block the checker (cisco.com, Aruba techdocs), keep commands to well-known, stable syntax.
- Re-check the registry facts of the exam (version string, domains, weights, objectives) against the vendor page before expanding. If the vendor changed the outline, update the registry and the lessons.

## Questions
- At least **3 questions per objective** and at least 2 questions whose `objective_ids` include each lesson's first objective. The pool must hold at least 1.2 times the real exam's question count (use the registry `practice.questions`), so a full-length simulation never repeats.
- Scenario-based, four options (or the vendor's multi-select style), explanation for the right answer and for every wrong one. Mix easy, medium and hard.
- Checkpoint quizzes now appear every 3 lessons (inside each section) and draw from the questions of those 3 lessons' objectives.

## Translations
- Content exists only in languages the vendor offers the exam in (see `exam_languages` in the registry). The English source is the single original; every translation follows it.
- Every translation must match the final English: same lessons (including new `b`/`c` lessons), same sections, same depth. Rewrite an older translation when the English lesson grew; do not keep a shorter version.
- Rules in `docs/content-workflow.md` (same ids, option ids, product names in English, "fabricante" in pt-br).
- Update the course `intro.md` in every language when lessons are added (topics, and remove any "lessons are in English for now" line once translated).

## Done means
- `oca check -exam <id> -links -timeout 15m` shows 0 problems for the course.
- `oca lint content/<vendor>/<exam>` is clean.
- Word counts: no English lesson under 1,100 words; translations within about 15% of the English length.
