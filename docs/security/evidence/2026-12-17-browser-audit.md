# Browser edition review, 2026-12-17

## Coverage and accuracy

The catalog lists 100 current courses. The retired DVA-C02 course remains accessible for existing bookmarks and progress. Including that course, the export covers 367 course and language combinations, 11,537 lessons and 34,904 questions.

- Compared each course's study languages against the normalized exam registry. Italian SAA-C03 remains the one recorded exception. [AWS](https://aws.amazon.com/certification/certified-solutions-architect-associate/) lists the Italian exam through December 31, 2026. The site distinguishes the exam languages from available study material.
- Checked every exported course index, local introduction summary and goal, 1,224 translated domain labels and lesson routes. Compared question IDs, objective IDs and answer keys with English in every translated practice file. Original English exam wording is available in labeled sections.
- Reviewed selected technical claims against vendor sources. Changes include the [Amazon Bedrock retention setting](https://docs.aws.amazon.com/bedrock/latest/userguide/data-retention.html), [Google Agent Studio](https://docs.cloud.google.com/gemini/platform/studio), Network+ redundancy examples and two Arabic PMP questions.
- The catalog source check flagged changed documentation. After corrections, the remaining phrase mismatches were in ServiceNow Flow Designer. Updated those checks against the article body and reran `oca check -exam snow-csa -links`. All 64 lessons and 170 questions passed. Access challenges on 21 URLs across Cisco, HPE, ISO, PMI and Scrum.org require separate review.
- Coverage and citation checks cannot establish whether every claim is accurate or every translation reads naturally. Expert and native-speaker review remains open.

## Local checks

- Ran `sh app/scan.sh`. Go formatting, vet, tests, lint, content validation, govulncheck and gosec passed. The staged tree passed the CI secret scan. CI now reports only matching filenames and fails on scanner errors.
- Ran `go run ./cmd/oca static -out <temporary-directory> -base ""` from `app/`. The exporter reported 15,668 pages and 16,069 files (872.2 MB) with no missing internal links. Checked all 15,670 HTML files including the language selector and 404 for the content security policy, disclaimer, script origins and template errors.
- The optional `OCA_TEST_EXPORT=1` test also passed with a path prefix.
- Exercised the catalog filter, lesson completion, changing languages during practice, restoring malformed progress data, submitting an expired attempt and offline study in Chromium. Fixed the expired timer submission and offline course index caching.
- Checked the export URL and content source restrictions. The vulnerability reporting file now identifies the disclosure policy using the Policy field and expires after 11 months.

## Deployment

The Pages workflow now requires the build and the reusable CI checks to pass on the same revision before deploying. This applies to site changes pushed to main and manual builds. Only the deploy job receives Pages write and identity token permissions. The hosted VM and desktop releases are outside this browser review.
