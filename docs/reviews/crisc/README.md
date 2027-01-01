# CRISC review, 2027-01-01

See the [corrections and retests](corrections.md) for the revised course and the [follow-up audit](follow-up.md) for reopened findings and the full inventory. The release notes below describe the original review.

The release adds the ISACA CRISC course (Certified in Risk and Information Systems Control) in English, Spanish and Japanese, built from the CRISC exam content outline effective 2025-11-03. The item records identify independent AI review roles. Human sign-off remains separate. The review covers the introduction, 44 lessons, 180 questions with their alternatives and explanations, and six projects in each language.

- [Technical review of the English material](technical.tsv)
- [Editorial review of the English material](editorial.tsv)
- [Spanish review and comparison with English](spanish.tsv)
- [Japanese review and comparison with English](japanese.tsv)

## Exam facts and languages

Facts were read on 2027-01-01 from the ISACA CRISC certification page, the CRISC exam content outline, the 2026 ISACA Certification Exam Candidate Guide, the ISACA support article on exam scoring, and the 2025 ISACA press release on the CRISC job practice update.

- Outline: four domains weighted 26%, 22%, 32% and 20% (Governance; Risk Assessment; Risk Response and Reporting; Technology and Security), with 44 published subtopics used as the objectives.
- Exam: 150 multiple-choice questions in 240 minutes, scaled score 200 to 800 with 450 to pass. Price US$575 for ISACA members and US$760 for nonmembers.
- Languages: the certification page states the exam is offered in English, Spanish or Japanese, and the Exam Languages table on page 6 of the 2026 candidate guide confirms English, Spanish and Japanese. No country limits are listed for these languages.
- The practice simulation uses 150 questions in 240 minutes with a 450 pass mark on the 200 to 800 scale. The scaled score is an Academy estimate; ISACA publishes no raw percentage.

## Review findings

The technical review read every lesson, worked example, question, option and explanation against the cited cached sources and the registry. It produced 56 findings: 0 blockers, 10 major and 46 minor. The editorial review produced 32 findings: 0 blockers, 3 major and 29 minor. The Spanish review produced 8 findings: 2 major and 6 minor. The Japanese review produced 9 findings: 1 major and 8 minor.

All major findings and the named minor findings in the TSVs were corrected in the source before translation:

- Worked examples: recovery target arithmetic (1A5), payroll tolerance inputs (2A4), expected-loss midpoint (2A4), West region direction and normalisation (3C2), SDLC timeline (4A4), retention arithmetic (4A5), proposal scoring table (4A8), household count consistency (3B2), glossary and NIST attribution (1A6, 2B5), metric and field counts (3C3, 2B3), approver alignment (3A4), profile period (1B3).
- Questions: two-gap stem and keyed answer (q-0148), obligation exception (q-0170), option-length cues (q-0053, q-0055, q-0094, q-0097, q-0101), joke distractor (q-0154), scenario mismatches (q-0146, q-0149, q-0167), and the option-structure cue in q-0167.
- Citations: superseded NIST IR 8286, 8286A, 8286C, 8286D and SP 800-128 URLs were moved to the current revisions, with verified expect phrases; ISACA glossary sources were added where glossary definitions are quoted.
- Editorial: the 44 exam-lens blocks were rewritten with objective-specific titles and openings, the shared template phrasing was removed, exam-lens blocks in seven lessons were moved before the closing section, and terminology and spelling were standardised.
- Spanish: vendor terminology corrected from "fabricante" to "proveedor" (including the q-0090 supply chain scenario), "practicante" to "profesional", "casi accidente" to "cuasi incidente", "evento realizado" to "evento materializado", and zero trust used consistently.
- Japanese: core terminology standardised across all 224 files (risk owner, control owner, process owner, residual risk, compensating control, mitigate, risk practitioner), 所有権 changed to オーナーシップ, numbers in q-0058 rendered as 200万, idiomatic fixes in q-0004, q-0162, q-0077 and 1A1, and question punctuation standardised.

Remaining minor items (style preferences such as board terminology in Spanish) are recorded without factual error.

## Local verification

- `oca check -exam crisc -release -links` reported 132 lessons, 540 questions and 0 problems.
- Full `sh app/scan.sh` passed (gofmt, vet, tests, lint, release check, govulncheck, gosec).
- Targeted lint reported 675 files clean.
- Static export: 21,555 pages, 22,862 files, 767.6 MB, 232.4 MB left of the 1 GB Pages estimate.
- Chromium at 390 px and WebKit at 1280 px passed, in all three languages: course facts (150, 240, 450), 44 lesson rows, lesson read and completion, checkpoint question, project 6 with four verified fields, learn practice pager, and a complete 150-question timed attempt with a scored result. Chromium also passed saving the course offline and loading a lesson with the network off.
- JavaScript regression suites (`tools/adaptive.test.cjs`, `tools/dashboard.test.cjs`, `tools/roadmaps.test.cjs`) passed.
