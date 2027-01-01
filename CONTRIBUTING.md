# Contributing to OpenCert Academy

Thank you for helping. The most useful contributions right now are expert reviews of lessons and questions, native-speaker reviews of translations, and bug reports.

## Content rules

These rules are not negotiable. A pull request that breaks one is closed.

1. **No exam dumps.** Content comes from public vendor documentation only. Never from exam recall, dump sites or forum leaks. Do not describe questions you saw in a real exam.
2. **Every lesson and every question** links to at least one exam objective ID and at least one official documentation URL. Anything without both stays unpublished.
3. **No unconfirmed vendor facts.** Exam codes, question counts, time limits and passing scores go into `data/exam-registry.yaml` (or `data/exams/*.yaml`) only after they have been checked on the vendor's own page. Verify exam languages as described below. Record the URL and the date checked. Unknown values stay empty or say `to confirm`.
4. **Copyright.** Microsoft Learn text (CC BY 4.0) may be quoted briefly, with attribution. Other vendors' documentation is linked and explained in our own words.
5. **Trademarks.** No vendor logos. Vendor names only say what a course covers.
6. **No secrets** in any file.
7. **Translate only into confirmed exam languages.** Candidates must be able to sit the current exam in the language. Verify this with the vendor, certification body, authorized exam provider or regional member board. Record the source URL, date checked and any provider or country limits in the exam registry before starting. A translated syllabus, training course or site interface does not qualify.

## Reviewing content

Start with the [course review checklist](docs/course-review.md) and [release workflow](docs/content-workflow.md). Include workshops and linked questions in every affected language.

Each lesson and question carries its review state in its front matter (`origin`, `status`, `review.expert`, `review.second`). The full flow and the item schema are in `docs/content-accuracy.md`. To review:

1. Open an issue named after the item ID (for example `az900-q-0042`) or a batch (`AZ-900 domain 2`).
2. Check the item against the linked vendor page: is it correct, current, and the only right answer? Are the wrong options wrong for the stated reason?
3. Send a pull request with the fix and your name and review date in the applicable review field, or describe the problem in the issue.

In the running app, every question also has a Report button.

## Writing style

- No em dashes and no spaced hyphens used as dashes. Use periods, commas or colons.
- Short sentences. Concrete examples from real admin work: a ticket, a change window, an outage.
- Technical product terms stay in English inside translated text.
- Stock phrases listed in `tools/style/banned.txt` are not allowed.

Full rules: `docs/style-guide.md`. Lesson depth: `docs/content-depth.md`.

## Checks before a pull request

From `app/` (Linux, macOS or WSL, Go 1.27):

```
go run ./cmd/oca lint            # style rules
go run ./cmd/oca check           # content rules
sh scan.sh                       # everything CI runs
```

## Publishing the site after content changes

Before shipping a new course or translation, follow the [release checklist](docs/content-workflow.md#release-checklist-for-a-new-course-or-language).

The **pages** workflow publishes the site on pushes to `main` that change `content/`, `data/`, `app/` or `.github/workflows/pages.yml`.

1. Run the checks above, plus `go run ./cmd/oca check -links` when the network is available.
2. Push to `main`.
3. Check that CI and **pages** pass for that commit in the Actions tab.
4. Open a changed page on the live site and confirm the update.

Manual runs (Run workflow, branch `main`) are still possible if a run must be repeated.

Record the run number and commit in the commit message or the pull request.

## Licenses

By contributing you agree that code is licensed under the AGPL-3.0 (`LICENSE`) and content under CC BY-SA 4.0 (`content/LICENSE`).
