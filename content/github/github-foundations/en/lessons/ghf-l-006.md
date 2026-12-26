---
id: ghf-l-006
exam: github-foundations
exam_version: Skills measured as of January 2026
objective_ids:
- ghf-1.6
lang: en
title: Write issues and pull requests with useful Markdown
summary: Use headings, lists, links, tables, and code formatting to make issue and pull request evidence easy to scan.
origin: ai-draft
sources:
- url: https://docs.github.com/en/get-started/writing-on-github/getting-started-with-writing-and-formatting-on-github
  title: Getting started with writing and formatting on GitHub
  checked: '2026-12-13'
  expect:
  - GitHub Flavored Markdown
  - issues, pull requests, and wikis
- url: https://docs.github.com/en/get-started/writing-on-github/working-with-advanced-formatting
  title: Working with advanced formatting
  checked: '2026-12-13'
  expect:
  - You can build tables to organize information in comments, issues, pull requests, and wikis
  - Share samples of code with fenced code blocks and enabling syntax highlighting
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
A municipal IT team maintains a repository for its public status site. Support tickets arrive as GitHub issues, and changes are reviewed through pull requests. The team’s reports are hard to scan because logs, expected results, and action items run together. A maintainer standardizes concise Markdown so readers can find evidence and decisions quickly.
:::

## What you need to know


### Markdown adds structure with plain text

GitHub supports GitHub Flavored Markdown, a text syntax used in issues, pull requests, and wikis. Headings create a clear outline, lists separate actions, and emphasis highlights a key term. Because the source remains text, it is easy to edit in the web interface or a local editor. Preview the rendered result before submitting if the structure is complex.

### Code formatting protects technical detail

Use inline code for short identifiers such as `HTTP 503`, a command, or a filename. Use fenced code blocks for multi-line commands, logs, or configuration. This visually separates literal evidence from prose and preserves line breaks. Never put credentials or sensitive production data in an issue merely because a code block looks tidy.

### Links and references provide navigation

Markdown links can point to documentation or a related issue. GitHub also recognizes many issue and pull request references and can connect them across repository work. Use descriptive link text so the reader knows the destination. A link should support the report, not replace the necessary explanation of what happened.

### Tables and task lists suit compact tracking

A table can compare expected and observed behavior when each row has a small amount of information. Task lists record actionable steps and completion. Long narrative or large logs are usually easier to read as headings and fenced blocks than as a crowded table. Choose the simplest structure that makes the question and evidence obvious.

### Rendering needs a final review

Markdown is interpreted into a rendered page. A missing blank line, mismatched fence, or poorly formed table can change the result. Check that heading levels are nested consistently, code fences are closed, and links resolve. GitHub-specific extensions may render differently from a generic Markdown viewer, so review in the GitHub context when the final destination is an issue or pull request.

## How it works in practice

A concise issue can separate narrative from evidence like this:

```markdown
## Summary
The public status page returned an error after the latest deployment.

## Steps to reproduce
1. Open the status page.
2. Select the regional availability panel.

## Expected and observed
| Expected | Observed |
| --- | --- |
| `HTTP 200` | `HTTP 503` |

## Evidence
~~~text
GET /api/region/status
HTTP/1.1 503 Service Unavailable
~~~
```

In the actual issue, ensure the inner code fence is represented correctly by using a longer outer fence or by placing the sample separately. Sanitize hostnames, tokens, customer identifiers, and any data that should not be public. The issue should explain what the reader should infer from the excerpt; the excerpt alone does not establish cause. In the pull request, link the issue and say what code or configuration changes address the behavior. Use a task list for remaining actions such as adding a regression test. Before submitting, inspect the rendered preview: malformed table separators, an unclosed fence, or headings at inconsistent levels can make useful information difficult to scan. Avoid using a table for paragraphs or large logs because narrow screens make dense cells hard to read.

Formatting is part of the handoff because many readers arrive later, under time pressure, and without the author present. Put the key symptom near the top, then provide reproduction steps and evidence in a predictable order. Use headings that tell the reader what information follows. Keep each list item focused on one action. If a table compares values, label both columns clearly and include units where relevant. A fenced block should contain a small, sanitized excerpt rather than a complete dump. Explain the time, environment, and request context outside the block when those facts are needed to interpret it. Links should point to stable documentation or related repository records, and the text around a link should explain why it matters. These choices make the report useful to maintainers, support staff, and reviewers with different levels of familiarity. They also reduce the chance that an important warning or next step gets lost inside a large wall of unstructured text.

Before posting, consider the audience and repository visibility. An issue in a public repository may be visible to anyone, while private repository access is limited according to its permissions. Do not include secrets, personal data, or sensitive customer details in either case. If exact evidence cannot be shared, provide a sanitized excerpt and describe the omitted context. A well-structured report remains useful without exposing information that should not be part of the repository record.



## Comparison

The municipal status-site team has a recurring issue template with a short summary, reproduction steps, expected result, observed result, and impact. The maintainer adds headings for each section, a numbered list for repeatable steps, and a fenced block for a sanitized response excerpt. A small table compares expected and observed status codes. The pull request that fixes the behavior links the issue and summarizes the change. Reviewers can now locate the failure evidence without confusing log text with the author’s explanation. The structure also helps future responders distinguish a reproducible defect from a general service report.

| Markdown element | Useful for | Example content |
|---|---|---|
| Heading | Separating report sections | Summary, Steps, Expected result |
| Numbered list | Ordered reproduction steps | Sign in, open page, submit request |
| Inline code | Short literal value | `HTTP 503` or `status.json` |
| Fenced block | Multi-line code or log evidence | Sanitized response body |
| Table | Compact side-by-side comparison | Expected versus observed result |
| Task list | Tracking follow-up work | Confirm fix, add regression test |

:::predict An issue contains a three-line error message and a comparison of expected and observed values for two operating systems. Which Markdown elements would make the evidence easy to inspect?
Use a fenced code block to preserve the error message and a table with one row per operating system. Give each column a clear heading so the reader can compare expected and observed values.
:::

```oca-lab
{
  "id": "ghf-006-review",
  "type": "branch",
  "title": "Improve a reproducibility report",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "A pasted log has lost indentation, and its leading characters appear as list markers. What should the reporter change?",
      "choices": [
        {
          "label": "Turn every log line into a heading.",
          "verdict": "avoid",
          "outcome": "The issue outline now contains log fragments.",
          "explain": "Headings organize sections but do not preserve the original text layout."
        },
        {
          "label": "Put the original lines in a fenced code block.",
          "verdict": "best",
          "outcome": "Readers can inspect the literal log layout.",
          "explain": "A fenced block preserves line breaks and keeps the log separate from surrounding Markdown.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "A maintainer asks which of three reproduction steps have been verified. What should the reporter add?",
      "choices": [
        {
          "label": "Use a task list and mark only the steps actually verified.",
          "verdict": "best",
          "outcome": "Readers can see the remaining checks.",
          "explain": "Each step has an explicit completion state."
        },
        {
          "label": "Put one check mark next to the issue title.",
          "verdict": "avoid",
          "outcome": "The individual verification states remain ambiguous.",
          "explain": "A single mark cannot distinguish three separate checks."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Using headings without a meaningful hierarchy. Keep related details under the section that explains them.
- Putting multi-line logs in inline code. Use a fenced block and remove secrets first.
- Pasting raw output without interpretation. State what the evidence demonstrates and what remains unknown.
- Using a table for long prose. Reserve tables for short, comparable values.
- Assuming Markdown renders identically everywhere. Check the final GitHub-rendered result.
- Linking with vague text such as “here.” Describe the destination so readers can understand the link out of context.
:::

:::exam-lens Exam focus
- Identify GitHub Flavored Markdown as the formatting syntax available in GitHub collaboration areas.
- Choose headings, lists, and task lists to organize issue and pull request communication.
- Use inline code and fenced blocks to distinguish literal technical values from prose.
- Use links and references to connect issues, pull requests, and supporting documentation.
- Review rendered Markdown and protect sensitive evidence before posting.
:::

## Summary

- GitHub Flavored Markdown supports formatted collaboration text in issues, pull requests, and wikis.
- Headings and lists make reports easier to scan and act on.
- Code formatting distinguishes literal commands and output from explanation.
- Tables work for compact comparisons, while long evidence is clearer in prose or fenced blocks.
- Preview and sanitize content before it becomes part of a shared record.
