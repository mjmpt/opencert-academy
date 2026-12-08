# Contributing to OpenCert Academy

Thank you for helping. The most useful contributions right now are expert reviews of lessons and questions, native-speaker reviews of translations, and bug reports.

## Content rules

These rules are not negotiable. A pull request that breaks one is closed.

1. **No exam dumps.** Content comes from public vendor documentation only. Never from exam recall, dump sites or forum leaks. Do not describe questions you saw in a real exam.
2. **Every lesson and every question** links to at least one exam objective ID and at least one official documentation URL. Anything without both stays unpublished.
3. **No unconfirmed vendor facts.** Exam codes, languages, question counts, time limits and passing scores go into `data/exam-registry.yaml` (or `data/exams/*.yaml`) only after they have been checked on the vendor's own page. Record the URL and the date checked. Unknown values stay empty or say `to confirm`.
4. **Copyright.** Microsoft Learn text (CC BY 4.0) may be quoted briefly, with attribution. Other vendors' documentation is linked and explained in our own words.
5. **Trademarks.** No vendor logos. Vendor names only say what a course covers.
6. **No secrets** in any file.

## Reviewing content

Each lesson and question carries its review state in its front matter (`origin`, `status`, `reviewers`). The full flow and the item schema are in `docs/content-accuracy.md`. To review:

1. Open an issue named after the item ID (for example `az900-q-0042`) or a batch (`AZ-900 domain 2`).
2. Check the item against the linked vendor page: is it correct, current, and the only right answer? Are the wrong options wrong for the stated reason?
3. Send a pull request with the fix and your name in `reviewers`, or describe the problem in the issue.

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

Both the browser edition on GitHub Pages and the desktop app packages on GitHub Releases are built from `main`. They run automatically on every push to `main` that changes `content/`, `data/`, `app/` or the workflow files, covering the static site (`pages` workflow) and all supported desktop OS and CPU targets (`windows/amd64`, `windows/arm64`, `darwin/arm64`, `darwin/amd64`, `linux/amd64`, `linux/arm64` via `app/deploy/desktop.sh`). No token is needed. For every commit that adds or changes lessons, questions, intros or templates:

1. Run the checks above, plus `go run ./cmd/oca check -links` when the network is available.
2. Push to `main`.
3. Wait for the **pages** run and the desktop release run for that commit to finish with a green check (Actions tab, or `https://api.github.com/repos/mjmpt/opencert-academy/actions/runs/<id>`, which needs no token).
4. Open one new lesson page on the live site (`/<lang>/exams/<exam>/lessons/<id>/`) and confirm the text changed, and confirm the updated desktop archives and `SHA256SUMS` are on the [releases page](https://github.com/mjmpt/opencert-academy/releases).

Manual runs (Run workflow, branch `main`) are still possible if a run must be repeated.

Record the run number and commit in the commit message or the pull request.

## Licenses

By contributing you agree that code is licensed under the AGPL-3.0 (`LICENSE`) and content under CC BY-SA 4.0 (`content/LICENSE`).
