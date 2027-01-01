# CIPP/E review, 2027-01-01

See the [correction review](corrections.md) for the current release. The original release evidence follows.

The release adds the IAPP CIPP/E course (Certified Information Privacy Professional/Europe) in English, French and German, built from the CIPP/E Body of Knowledge version 1.3.3 effective 2025-09-01. The item records identify independent AI review roles. Human sign-off remains separate. The review covers the introduction, 41 lessons, 126 questions with their alternatives and explanations, and six projects in each language.

- [Technical review of the English material](technical.tsv)
- [Editorial review of the English material](editorial.tsv)
- [French review and comparison with English](french.tsv)
- [German review and comparison with English](german.tsv)

## Exam facts and languages

Facts were read on 2027-01-01 from the IAPP CIPP/E certification page, the CIPP/E exam store page, the IAPP certification FAQs and the CIPP/E Body of Knowledge 1.3.3.

- Outline: five domains with blueprint question ranges out of 90 questions (I 7-13, II 18-28, III 13-21, IV 8-18, V 8-16) and 18 competencies. Domain weights in the registry are the midpoint percentages of those ranges.
- Exam: 90 multiple-choice questions in 2.5 hours with a 15-minute break, scaled score 100 to 500 with 300 to pass, US$550, Pearson VUE test centers or OnVUE remote proctoring.
- Languages: the store page lists English, German and French. The certification FAQs state that the CIPP/E and CIPM exams have been translated into French and German, and the certification page states the translations were made without machine translation. No country limits are listed for these languages.
- The practice simulation uses 90 questions in 150 minutes with 300 to pass on the 100 to 500 scale. The scaled score is an Academy estimate; IAPP publishes no raw percentage that passes.

## Review findings

The technical review produced 50 findings: 2 blockers, 15 major and 33 minor. The editorial review produced 51 findings: 9 major and 42 minor. The French review produced 89 findings: 1 major and 88 minor. The German review produced 98 findings: 1 blocker, 11 major and 86 minor. All findings were corrected in the source and retested; the resolution column records each fix.

Principal corrections:

- Worked examples and rules: the Article 83 fines table for a small vendor (10 million and 20 million EUR maxima), the Article 11(2) range (Articles 15 to 20, not 21 and 22), Article 36(2) (the authority informs the controller of an extension), Article 66(4) (the Board adopts the urgent opinion or binding decision within two weeks), Article 28(3) versus 28(9) written-form rule, the Article 13(4) existing-information exception, Article 35(3)(c) large-scale wording, Article 5(3) ePrivacy scope, the Article 9 religious-belief classification in the canteen example, and the ePrivacy alternative for a doorbell camera.
- Coverage and originality: added a search engine marketing section to the AI and marketing lesson, removed duplicated Article 13/14 checklists from the layered-notice lesson, separated the cookies and dark-patterns lesson from the behavioural-targeting lesson, rewrote exam-lens prediction sentences, and paraphrased every 10+ word source overlap (screen now reports zero).
- Questions: fixed the duplicate 24 million EUR options in the fines item, replaced implausible and joke distractors, trimmed or lengthened options to remove length cues, varied scenarios that mirrored lesson briefs, and corrected explanation wording.
- French: replaced EDPB with CEPD throughout, harmonised apostrophes, switched thousands separators to French spacing, restored the Article 4(23) definition wording, and corrected calques and grammar.
- German: fixed the inverted Article 33 threshold in the exam-lens, switched thousands and decimal separators to German conventions, aligned the official GDPR terms (Treu und Glauben; freiwillig, bestimmt, informiert und unmissverständlich), distinguished Zuständige from Verantwortlicher, and corrected grammar and calques.

## Local verification

- `oca check -exam cippe -release -links` reported 123 lessons, 378 questions and 0 problems.
- Full `sh app/scan.sh` passed (gofmt, vet, tests, lint, release check, govulncheck, gosec).
- Targeted lint reported 504 files clean.
- Static export: 21,729 pages, 23,043 files, 775.4 MB, 224.6 MB left of the 1 GB Pages estimate.
- Chromium at 390 px and WebKit at 1280 px passed in all three languages: course facts (90, 150, 300), 41 lesson rows, lesson read and completion, checkpoint question, project 6 with four verified fields, learn practice pager, and a complete 90-question timed attempt with a scored result. Chromium also passed saving the course offline and loading a lesson with the network off.
- JavaScript regression suites (`tools/adaptive.test.cjs`, `tools/dashboard.test.cjs`, `tools/roadmaps.test.cjs`) passed.
