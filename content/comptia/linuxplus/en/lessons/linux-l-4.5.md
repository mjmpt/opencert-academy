---
id: linux-l-4.5
exam: linuxplus
exam_version: "exam objectives document version 5.0 (an earlier copy on the same file host is version 3.0); exam launched July 15, 2025"
objective_ids: [lx-4.5]
lang: en
title: "Responsible use of AI in administration work"
summary: "Use AI assistants responsibly for Linux tasks by verifying commands, protecting secrets, and keeping accountability for changes."
origin: ai-draft
sources:
  - url: https://man7.org/linux/man-pages/man1/bash.1.html
    title: "bash manual page (man7.org)"
    checked: 2026-12-09
    expect: ["Bash", "shell"]
  - url: https://man7.org/linux/man-pages/man1/find.1.html
    title: "find manual page (man7.org)"
    checked: 2026-12-09
    expect: ["search for files", "expression"]
  - url: https://www.comptia.org/en-us/certifications/linux/
    title: "CompTIA Linux+ Certification (CompTIA)"
    checked: 2026-12-09
    expect: ["Linux+", "XK0-006"]
  - url: https://www.nist.gov/publications/artificial-intelligence-risk-management-framework-generative-artificial-intelligence
    title: "NIST Generative Artificial Intelligence Profile"
    checked: 2026-12-23
    expect:
      - "600-1"
  - url: https://man7.org/linux/man-pages/man1/realpath.1.html
    title: "GNU realpath canonicalization manual"
    checked: 2026-12-23
    expect:
      - "all components of the path must exist"
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Review an AI-generated storage command before testing
Administrators on the team have begun pasting production logs and draft scripts into public AI chat tools to save time. One suggested command would have deleted a backup directory because a path variable was empty, and another exposed a token that appeared in a log snippet. The responsible use ticket establishes now rules: never paste secrets or private host data into external tools, verify every suggested command as if it came from an untrusted colleague, test in a scratch environment first, and keep a human accountable for production changes. The team wants practical guardrails that still allow useful help with documentation explanations and script drafts.
:::

## Data exposure, output validation and accountability

### Suitable AI assistance and data handling

**Verification duty**: AI output is a draft until a human checks commands, paths, and assumptions against the actual host. Variable expansion, empty values, and distribution differences are the most common gaps between a plausible answer and a safe command. Read every suggested command before running it.

**Data protection**: Production logs, configuration files, and command output can contain credentials, tokens, internal addresses, and personal data. External tools may retain or process that data, so secrets and sensitive identifiers must be redacted or excluded before pasting. Never send secrets to external AI tools.

**Scratch testing**: Testing a suggested script on a copy, in a container, or with dry run output reveals assumptions before production. The backup script pitfalls from earlier lessons, such as empty variables expanding to dangerous paths, are caught by echoing resolved values first. Dry run and echo variables first.

| Use | Risk level | Guardrail |
|---|---|---|
| Explain a command option | Low | Still verify on the host |
| Draft a script skeleton | Medium | Test in scratch first |
| Paste production logs | High | Redact secrets or do not paste |
| Run suggested destructive command | Unacceptable | Human review and dry run mandatory |

### Generated commands and documentation

**Accountability**: The administrator who runs a command owns the outcome regardless of where the suggestion came from. Tickets should record the human decision and verification evidence, not merely that a tool suggested the step. Humans remain accountable for changes.

**Useful safe uses**: Explaining man page options, drafting a script skeleton, summarising documentation, and generating test cases are low risk uses with public or synthetic data. Those uses keep the productivity benefit without exposing production evidence. Use AI for explanations and drafts.

**Organisational policy**: Teams should state approved tools, data handling rules, and review expectations before incidents force improvisation. Policy also covers retention and whether internal AI deployments change the data boundary. Publish approved tool and data rules.

## Preview a canonical directory and inspect the resulting scope

Before running any suggested cleanup or backup command, print the resolved values, assert the key variable is nonempty, and preview matching files with a read only find.

```bash
printf 'Preview path: %s\n' "${BACKUP_DIR:-}"
# Use the validated listing below before any further operation.
```

The dry run line exposes exactly what the variable expanded to on this host, which catches the empty variable disaster where a deletion command aimed at a root path. An explicit conditional exits when the value is empty, turning a catastrophic guess into a calm stop. The read-only find query lists candidates for the intended review, so a human can compare the list with intent before any destructive verb is added. That three step pattern, print, assert, preview, applies to firewall changes, account edits, and package operations suggested by any source, human or machine. Approved uses remain valuable: asking for an explanation of an unfamiliar rsync option or a draft loop structure with synthetic filenames carries little risk. The boundary is data and irreversibility. Secrets, tokens, personal data, and unique production evidence stay out of external tools, and destructive commands get a preview plus a rollback thought. The ticket records the verification evidence in the same way as any manual change, because accountability does not transfer to the tool. Exam scenarios test this ordering plainly: redact first, verify on the host, test in scratch, and keep the human decision documented are the correct behaviours, while pasting live credentials or running an unverified suggestion are the marked wrong options.

### Use an approved test input for command review

NIST's Generative AI Profile describes a risk-management process for evaluating AI use in context. For the storage ticket, the relevant risk is that generated text is accepted as operating authority without independent proof. Give any approved tool a fictional directory tree and synthetic log excerpts rather than a live listing. Keep the business intent explicit, such as reporting archive names inside one approved directory. Capture required file attributes and the service account in the test plan. Synthetic testing verifies the proposed control flow without disclosing the real inventory. Review the returned operation against the actual distribution's command documentation.

The real preview below only lists regular files. Use GNU `realpath` to resolve the existing directory and verify that it exactly matches the path approved for this ticket. An apparently safe path with a symlink can resolve to a different directory. Reject the operation if the resolved path does not match the authorized location. Run the preview as the same restricted identity that would run the approved inventory task.

```bash
candidate=${BACKUP_DIR:-}
if [[ -z $candidate ]]; then
    printf '%s
' 'No backup directory was supplied' >&2
    exit 1
fi
if ! resolved=$(realpath -e -- "$candidate") || [[ $resolved != /srv/backups/reports ]]; then
    printf '%s
' 'Backup directory is outside the approved review scope' >&2
    exit 1
fi
find "$resolved" -maxdepth 1 -type f -name '*.tar.gz' -print
```

The example path is a documentation value and is deliberately narrow. Test a permitted scratch fixture, an empty variable and a path that resolves outside the intended tree. On the host, verify the exact expansion and the path-specific precedent from your runbook. Do not turn the preview into a modifying command by swapping the final predicate. A modifying operation needs its own review, access boundary and failure handling.

Preserve the validated outcome in the ticket as the exact reviewed command or script revision, its test results and the approval record. Avoid storing private prompts containing identifiers or copying raw logs into the AI tool. If the preview identifies unexpected files, stop and compare the directory ownership and archive policy with a human maintainer before changing the scope.

## Untrusted suggestions and unsafe path assumptions

- **Pasting secrets and tokens into chat tools.** Treat pasted data as disclosed to that service.
- **Running suggested deletions without preview.** Empty variables turn paths dangerous.
- **Trusting distribution assumptions.** Verify commands against the actual host tools.
- **Removing the human from the ticket.** Record who verified and why the change is safe.
- **Using production data for drafts.** Synthetic examples preserve the learning benefit safely.

:::exam-lens Review generated operations as ordinary changes
Verify any generated command against documentation and representative test data. Review scope and control input data through approved channels before a change.
:::

## Record the validated proposal and approval

- Verification duty: Read every suggested command before running it.
- Data protection: Never send secrets to external AI tools.
- Scratch testing: Dry run and echo variables first.
- Accountability: Humans remain accountable for changes.
- Useful safe uses: Use AI for explanations and drafts.
