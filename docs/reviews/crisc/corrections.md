# CRISC correction review, 2027-01-01

Baseline `b6d80ed64`. The [original findings](follow-up.md) refer to the first release. This revision covers English, Spanish and Japanese. The catalog and vendor exam settings are unchanged.

## Decisions and retests

| Finding | What changed and how to verify it |
| --- | --- |
| 1. Mixed scales in 3C2 | South is 74 on a 10 to 100 scale. Restate West from $1.86 million and $2.52 million using $0.6 million per point. Compare the unrounded index sums 9.2 and 10.3. The equal-weight mean rises by about 12%. The duplicate affects incident counts. The index is illustrative and cannot establish a monetary change in total exposure. |
| 2. Recovery in 4A7 | Scheduling has a four-hour limit and records has eight hours. Compare restore times of nine and five hours separately from the sign-in outage. Saved question 162 states the actual data age. Active 368 and project 2 compare 12 hours with eight and 26 hours with 20 minutes. Both objectives are missed. |
| 3. Controls and privacy | 4B1 separates detection from repair and retest. 4B3 distinguishes the Core, Organizational Profiles and Tiers from practical review prompts. For 352 and 364 read the [NIST Privacy Framework 1.1](https://nvlpubs.nist.gov/nistpubs/CSWP/NIST.CSWP.40.pdf#page=35), PDF page 35, CT.DM-P and CT.DM-P5. The URL check reads the PDF title. The body was checked separately. |
| 4. Decision authority | 3A4 and the exception questions give local policy conditions. Compare 95 and 96 with 326 and 327. Check missing risk and obligation mappings before removing a control in 170. Distinguish missing evidence from failure in 105 and 367. A 37/40 sample clears the extra sampling threshold but leaves three exceptions to investigate. |
| 5. Projects | All six briefs now support linked decisions. Project 3 records the 60-day acceptance separately from the patch finding. Project 4 asks for component, disclosure and patch evidence and tests a shared failure. Project 5 escalates 12 attempts against a maximum of eight even though the alert at 20 did not fire. Check 3C3 at the exact limit. Project 6 separates access review ownership from payment approval evidence. |
| 6. Answer clues | Compare answer lengths in each locale. Check the repair in slot 3 against the brief and feedback, independently of display order. Check that the other two choices fail. Check the keyed text against the related bank entry. |
| 7. Repeat practice | 112 continuing questions, 120 additions and 68 replacement cases give 300 active questions per language. The 78, 66, 96 and 60 domain counts cover twice the targets of 39, 33, 48 and 30. Two draws can still overlap. Only new IDs were reordered. Each key occurs 75 times. |
| 8. Spanish terminology | Recheck vendor support in 3C1 and the roles in the introduction, policy examples, risk acceptance and projects. Keep the Spanish distinction between support and compatibility. |
| Further examples | 3C1 uses validation on day 59, a day 90 pilot and day 120 review. In 1B4 check outcomes above 180 days and cumulative losses. In 2A4 compare payroll exposure to the number of cycles missed. In 2B3 the 412 original rows less 61 merges leave 290 active and 61 closed. |
| Source wording | Recheck the English overlap queue against the saved source text. Include historical explanations such as 53. Use current NIST guidance for engineering secure systems and media sanitization. |

## Saved attempts

The [ID map](replacements.tsv) records material rewrites. The original items remain published for replay and are absent from new practice and project references. All 180 historical keys and option IDs remain stable. In each language, 80b clarifies the team's flawed reasoning and 123b corrects the direction of a threshold change. Neither correction changes the selected action. Test against the previous browser export, including the locally saved draft answers and original deadline.

## Review evidence

The [revision inventory](revision.tsv) identifies the reviewed files and project rows for this revision. File digests cover exact bytes. Project digests cover the UTF-8 JSON array for each project without extra whitespace. The answer column refers to the source ID before browser shuffling. The two letters identify the technical and second reviewer in order. All new reviews are AI reviews dated 2027-01-01. No human sign-off is claimed.

- L is the GPT-6 Luna cloud reviewer for English and Spanish lessons, workshops and question changes.
- J is the separate GPT-6 Luna cloud reviewer for Japanese lessons, workshops and question changes.
- B is the separate GPT-6 Luna cloud reviewer for the expanded question bank and Japanese replacements.
- C is the coordinating Codex AI, responsible for comparison with published content, editorial checks, calculations, corrections and release tests.
- Baseline means the prior content record is retained. For replay items this includes files whose only change is the replay flag. Earlier review files remain historical evidence. Prepopulated labels in unpublished drafts were excluded as evidence.

The question review includes alternate answers and supporting explanations. The Japanese replacements received a separate language pass across reviewers. Reordering the unpublished items was followed by a comparison of the text, answer and corresponding rationale for every option in all three languages. Mechanical checks measure consistency. They cannot establish native fluency or predict learner performance.

## Local release checks

- The final CRISC release check with links covered 132 lessons and 1,104 question files with zero problems. Targeted lint covered 1,239 files. The full repository scan and the dashboard, adaptive and roadmap JavaScript suites passed.
- The export contains 300 active questions per language, with four to eight per objective. The strictly longest answer is correct on 83 English, 82 Spanish and 97 Japanese questions. For the 14 project decisions the corresponding counts are three, six and seven. No project key repeats the bank key verbatim. These figures are editorial diagnostics.
- Mobile Chromium and desktop WebKit in English, Spanish and Japanese passed lesson completion, checkpoints, all projects including both incorrect choices and retry, study practice, saved attempts and complete timed attempts. Each new exam contained 150 distinct active IDs in the target proportions. Each replay restored 150 selections including all 68 superseded questions and scored 150/150. Chromium saved each course and reopened a lesson and practice offline.
