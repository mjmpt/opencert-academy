# Weekly editorial queue

The Linux weekly service runs the editorial report after vendor monitoring and source checks. The review agent reads `weekly/editorial/queue.json` before the rotating course review. Open `editorial/index.html` in the local run directory for a course-by-course view. The report stays outside the learner website.

To reproduce the queue from the repository root, run the following command. Replace the report date with the run under review. Supply `-links` with the path to the saved output of `oca check -links` when available.

```sh
(cd app && go run ./cmd/editorial -out ../_scratch/editorial -report ../data/freshness/reports/2026-12-21.md)
```

Review high-priority items first. Check vendor changes against the cited source and compare localized answers, objectives and interactive elements against English. A source access warning can be temporary. Similar wording can be intentional. Investigate the evidence before changing material. The queue also identifies gaps in lessons, questions, labs and projects. Record unresolved findings and continue the rotating review. The report grants no approval for publication.

## Code in questions

Scenarios and question stems render as plain text, including in checkpoints and mistake review. Use a YAML literal block (`|-`) for multiline code. Preserve indentation and blank lines. Do not wrap the example in Markdown fences. A `question-format` finding identifies visible fences, including examples that YAML folded onto one line. Compare the rendered code with the intended program before approving the question.

## Adding projects and roadmaps

For each current course, add six projects per native language under `data/workshops/<exam>/<lang>.json`. Keep project order stable across editions and releases. Each project is an array containing a title, a brief and a list of settings. Settings contain seven strings in order.

1. Reference question ID for objective, lesson and documentation links
2. Setting name
3. Initial incorrect value
4. Correct repair
5. Another incorrect choice
6. Hint
7. Explanation

Use one setting for each of the first three projects, two for each advanced project and four for the final project. Use distinct reference questions and cover multiple domains in the final project when available. Specify the constraints in the ticket. Verify each repair without seeing the key and check that all translated options remain in their original positions. The browser shuffles presentation only.

Add each course to a role in `data/roadmaps.json`. Each stage offers alternatives. Record skill IDs and add matching labels in all UI languages for new skills or roles. Prerequisites and vendor URLs come from the certification paths registry. Run `node tools/roadmaps.test.cjs` and `sh app/scan.sh` before release.
