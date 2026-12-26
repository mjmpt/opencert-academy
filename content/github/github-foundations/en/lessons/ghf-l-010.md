---
id: ghf-l-010
exam: github-foundations
exam_version: Skills measured as of January 2026
objective_ids:
- ghf-2.3
lang: en
title: Manage repository files through a reviewed change
summary: Creating and reviewing file changes.
origin: ai-draft
sources:
- url: https://docs.github.com/en/repositories/working-with-files/managing-files/creating-new-files
  title: Creating new files (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - You can create new files directly on GitHub in any repository you have write access to
- url: https://docs.github.com/en/repositories/working-with-files/managing-files/adding-a-file-to-a-repository
  title: Adding a file to a repository (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - You can upload and commit an existing file to a repository
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Scenario
A regional operations team maintains a repository for site configuration. A service owner asks for a new runbook and a small correction to an existing contact file before a scheduled maintenance window. Several operators can write to the repository, but the default branch is protected and reviewers need a clear record of what changed.
:::

## What you need to know

### Create a file in the right place

GitHub’s web editor can create a file when you have write access. Navigate to the repository and intended folder, use **Add file**, then **Create new file**. Enter a filename, including its extension. A slash in the filename creates a nested directory path. Preview the rendered content before proposing the change. The file is not useful merely because it exists; its name, location, and relationship to nearby documentation should make it discoverable.

If you do not have write access, GitHub can fork the project into your personal account and help you submit a pull request. That behavior supports contribution without granting direct access to the upstream repository. Repository rulesets may also block a proposed change, so a failed creation can reflect policy rather than a broken editor. Do not work around the restriction by publishing a copy elsewhere. Ask a repository administrator which contribution path is approved.

### Upload an existing file

Use the upload flow when the source already exists on your workstation. GitHub’s browser interface accepts up to 100 files at a time and limits each browser-uploaded file to 25 MiB. Git command line upload supports files up to 100 MiB each; larger files require Git Large File Storage. These are service limits, not recommended file sizes. A 20 MiB generated archive may technically fit the browser limit but still be a poor repository change if it belongs in artifact storage.

Browser upload does not apply `.gitattributes` behavior such as automatic line-ending conversion. If the repository depends on those rules, use Git so the attributes are applied in the normal checkout and commit workflow. Also consider whether the file is source, generated output, an artifact, or a secret. Never put credentials or personal tokens in a repository. Push protection may block supported secrets in the browser, but that is a safety control, not a reason to upload sensitive material and see whether it passes.

### Make a change reviewable

A commit records a change in repository history. For a protected default branch, propose changes on a new branch and open a pull request. Include a short commit message that describes the work, and use the pull request to explain the operational reason, affected files, and validation performed. A reviewer should be able to connect the request to the ticket and decide whether the change is safe.

Preview matters for Markdown, images, and structured documents. A file can be syntactically valid but misleading when rendered. Check headings, links, tables, code blocks, and relative paths. For configuration, review the actual diff and validate it with the relevant parser or tool before requesting approval. Do not describe a file as tested when only its rendered preview was inspected.

### Choose a method that preserves repository behavior

| Method | Best fit | Control to remember |
|---|---|---|
| GitHub web editor | A small text change or new Markdown file | Preview, branch choice, and review policy |
| Browser upload | A few existing files that do not depend on Git attributes | 25 MiB per file and line-ending behavior |
| Git command line | Repeatable changes, attribute rules, larger files | Inspect the diff and stage only intended paths |
| Git LFS | Large tracked assets over normal file limits | Confirm the repository’s LFS policy and access |

A repository may use templates and automation to make expected files easier to add. Follow those conventions rather than inventing a new directory layout for one request. The file owner or contributing guide may specify naming, metadata, or validation requirements.

## How it works in practice

The operations ticket requests `runbooks/edge-cache-restart.md` and a correction to `contacts/region-west.yaml`. First, the operator confirms the destination repository and checks its contribution instructions. The default branch is protected, so the operator creates a topic branch rather than committing directly to it.

For the runbook, the operator selects **Add file**, then **Create new file**, enters `runbooks/edge-cache-restart.md`, and writes the procedure with prerequisites, impact, rollback, and verification. The slash creates the nested path when needed. The operator previews the Markdown and checks that every command is clearly marked and safe for the intended host. For the YAML correction, the operator uses the local checkout because the repository’s `.gitattributes` normalizes line endings and a YAML validator is available.

The local review checks only the requested files:

```text
git status --short
git diff --check
git diff -- runbooks/edge-cache-restart.md contacts/region-west.yaml
```

The operator validates the YAML with the project’s documented command, then commits the two files with a message such as `Document edge cache restart`. In the pull request, the description links the ticket, states the expected maintenance window, and records the validation result. A reviewer confirms the target branch, file paths, content, and policy checks before approval. After merge, the requester verifies that the runbook appears in the repository and that the contact value matches the approved record.

This sequence prevents a common mistake: treating a successful file upload as completion. The change is complete when the intended content is in the reviewed branch, repository controls pass, and the operational owner confirms the result. If the UI refuses a write, determine whether access, branch protection, or a ruleset caused the refusal. Do not copy the file to an untracked personal repository as a substitute.

### Applying the same reasoning to other changes

For a one-line README correction, the browser editor may be sufficient. For a batch of generated files, a local branch gives better control over the diff and repeatable validation. For a binary release artifact, use the project’s artifact or LFS policy instead of treating the source repository as general-purpose storage. Select the workflow based on what repository behavior must be preserved, not just which button is quickest.

:::predict A pull request intended to correct a setup command also replaces six screenshots from an unrelated redesign. How should the author make the correction easier to review?
Separate the screenshot work from the command correction. Check the resulting file list and diff, then ask a reviewer to verify the command in the documented directory.
:::

```oca-lab
{
  "id": "ghf-010-review",
  "type": "branch",
  "title": "Review a setup correction",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "A support engineer has an updated guide ready on a laptop. The repository requires review. How should the engineer propose the change?",
      "choices": [
        {
          "label": "Put the guide at the intended path on a branch and open a pull request.",
          "verdict": "best",
          "outcome": "Reviewers can inspect the proposed revision.",
          "explain": "The branch keeps the change separate until the review process finishes.",
          "next": "second"
        },
        {
          "label": "Upload a second copy beside the existing guide and leave both linked.",
          "verdict": "avoid",
          "outcome": "Readers have two competing setup procedures.",
          "explain": "A second file does not establish which version should replace the old instructions."
        }
      ]
    },
    "second": {
      "prompt": "The proposed change shows a deleted guide and a new file under a different directory. The support team expects the original link to work. What should the reviewer request?",
      "choices": [
        {
          "label": "Approve based on the new filename alone.",
          "verdict": "avoid",
          "outcome": "The old entry point remains untested.",
          "explain": "A filename cannot confirm that existing references resolve."
        },
        {
          "label": "Check the intended path and test existing links before merging.",
          "verdict": "best",
          "outcome": "The review covers how readers reach the guide.",
          "explain": "Moving the file may break inbound references even if the command is correct."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Editing the default branch directly.** Use the approved branch and pull request path when protection requires review.
- **Assuming browser upload applies Git attributes.** Use a local Git workflow when line endings or filters matter.
- **Treating a size limit as a design recommendation.** Store large build products in the approved artifact system.
- **Uploading a secret because push protection exists.** Keep secrets out of source control and use the approved secret store.
- **Ignoring repository conventions.** Check contribution guidance, naming, and validation before adding a new path.
:::

:::exam-lens Exam focus
- Choose between creating a file in the web interface, uploading an existing file, and using Git.
- Recognize how access, branch protection, and rulesets affect file changes.
- Identify the browser and command line upload size boundaries.
- Explain why repository history and pull request review support controlled collaboration.
:::

## Summary

- GitHub supports creating files in the browser and uploading existing files.
- A slash in a new filename creates a nested path.
- Browser uploads have different size and `.gitattributes` behavior from Git.
- Protected branch changes should follow the repository’s review process.
- Validate the content and inspect the diff before requesting approval.
