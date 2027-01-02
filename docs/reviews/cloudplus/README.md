# Cloud+ review, 2027-01-02

The release adds the CompTIA Cloud+ course (exam CV0-004, V4) in English and Japanese, built
from the official CV0-004 exam objectives and vendor documentation. The item records identify
independent AI review roles. Human sign-off remains separate. The review covers the
introduction, 33 lessons, 108 questions with their options and explanations, and six projects
in each language.

- [Technical review of the English material](technical-1.tsv) to [technical-6.tsv](technical-6.tsv)
- [Editorial review of the English material](editorial-1.tsv) to [editorial-3.tsv](editorial-3.tsv)
- [Japanese review and comparison with English](japanese-1.tsv) to [japanese-3.tsv](japanese-3.tsv)
- [Reopened findings and their corrections](reopened.tsv)

## Exam facts and languages

Facts were read on 2027-01-02 from the CompTIA Cloud+ certification page and the CV0-004 exam
objectives PDF (version 2.0, footer 10753-Sep2023) hosted on CompTIA's own CDN.

- Outline: six domains with weights 23, 19, 17, 19, 10 and 12 percent, 33 objectives.
- Exam: at most 90 questions including performance-based items, 90 minutes, passing score 750
  on a scale of 100 to 900, V4 launched 2024-09-24. CompTIA estimates retirement in 2027,
  three years after launch.
- Languages: the certification page lists English and Japanese only. No other language is
  offered for CV0-004, so the course ships in those two languages.
- The practice simulation uses the published settings: 90 questions, 90 minutes, 750 to pass
  on the 100 to 900 scale.

## Review findings

The technical pass produced 139 findings across the English material and the editorial pass
143, one row per item. The Japanese pass recorded 143 rows. The parent reviewer reopened six
items after the editorial pass and corrected each one; the resolution is in `reopened.tsv`.

Principal corrections:

- Facts: the SaaS responsibility row, the Azure storage redundancy option, the Azure Backup
  replication types, the NIST patch-management steps, the Azure Bastion subnet requirement,
  the NIST SP 800-53 privacy control family name, the docker registry scanning retirement and
  the NIST AI risk management draft comment date.
- Arithmetic: the rolling update waves and bounds, the storage growth rate, the throughput
  calculation in a recovery item, the amortized community cloud cost, and the differential
  backup size comparison.
- Questions: removed a duplicate "the customer" option, moved the staging-area example's two
  changes into separate files, added the throttling target and the reserved addresses a
  scenario needed, rewrote the scenario of the community cloud item, gave the rolling update
  item fresh figures, and removed the evidence of misuse that made a second option defensible.
- Language: US spelling across the English edition, English code fences restored in the
  Japanese edition, Japanese terminology unified (目標復旧時点, デプロイ, Savings Plans,
  Infrastructure as a Service), and calques and translationese corrected.

## Local verification

- `oca check -exam cloudplus -release -links -timeout 15m` reported 66 lessons, 216 questions
  and 0 problems.
- Full `sh app/scan.sh` passed (gofmt, vet, tests, lint, release check, govulncheck, gosec).
- Targeted lint reported 284 files clean.
- Static export: 21,829 pages, 23,148 files, 779.4 MB, 220.6 MB left of the 1 GB Pages
  estimate.
- Chromium at 390 px and WebKit at 1280 px passed in English and Japanese: course facts, 33
  lesson rows, lesson read and completion, checkpoint question, project 6 with four verified
  fields, learn practice pager, and a complete 90-question timed attempt with a scored result.
  Chromium also passed saving the course offline and loading a lesson with the network off.
- Site checks passed: catalog entry and search by alias CV0-004 in English, catalog entry in
  Japanese, Cloud+ listed on the paths page, and no page errors.
- JavaScript regression suites (`tools/adaptive.test.cjs`, `tools/dashboard.test.cjs`,
  `tools/roadmaps.test.cjs`) passed.
