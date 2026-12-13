# Browser and desktop release checks, 2026-12-13

The expansion brings the catalog to 100 courses with 355 course and language combinations. English accounts for 3,276 lessons and 9,592 questions. The totals including translations are 11,188 lessons and 33,725 questions.

## Local checks

- The full `sh app/scan.sh` run passed with Go 1.27.5. A separate `go test -count=1 ./...` run in `app/` passed. The staged tree passed the CI secret patterns and `git diff --cached --check`.
- On the same 63-course baseline at `c1000773`, running the web, content and simulation tests without the result cache took 354.7 seconds before the changes and 27.7 seconds after them. The packages now reuse read-only test data. The full scan with 100 courses took 29 seconds on this machine.
- Course checks covered objectives, citations, option IDs and inherited answers. The answer shuffle for the 37 new courses preserved the correct option text and the mapping of incorrect options to explanations in every language. Expert review remains separate from automated checks.

## Browser edition

The production export and the optional `OCA_TEST_EXPORT=1` test under a path prefix both passed internal link checks. A scan of the production HTML checked the CSP, the trademark disclaimer and external script and media sources. The root language page and the static 404 are included. The 404 now links back to the catalog.

Chromium checks covered catalog search, filters, offline lessons, practice feedback and mobile layouts. Terms and privacy pages were present in all 17 interface languages, including Polish. These are technical checks. The legal review recorded in the original launch checklist predates the Polish translation.

## Desktop edition

The six local portable builds shared the same course archive. All 45,268 files matched the repository byte for byte. The Linux x64 package loaded the catalog and served a GitHub Actions lesson. Checksums passed for the six portable archives, two Windows installers and four Linux packages. The release workflow builds the universal macOS disk image on macOS.
