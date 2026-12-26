---
id: ghactions-l-035
exam: github-actions
exam_version: Current GitHub Learn exam outline, checked 2026-12-12
objective_ids:
- gha-secure-3
lang: en
title: Keep pull request text out of generated shell code
summary: Handle attacker-controlled event fields as data, validate them for the intended operation, and restrict
  what the workflow can change.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/reference/security/secure-use
  title: Secure use reference (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - Use an intermediate environment variable
  - doesn't interact with the script generation process
- url: https://docs.github.com/en/actions/writing-workflows/workflow-syntax-for-github-actions
  title: Workflow syntax for GitHub Actions (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - "You can specify permissions at the top level of a workflow"
  - permissions key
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
A software company runs a pull request title check whenever a contributor opens or edits a pull request. A security review finds that the title is inserted directly into a Bash command, so crafted punctuation could alter the command the runner executes. The team needs the check to inspect the title while keeping it data, and the workflow should have no unrelated write access.
:::

## What you need to know

### Where injection enters

A workflow expression such as `${{ github.event.pull_request.title }}` is evaluated before the runner starts the shell. If its result is inserted into the text of a `run` script, the shell parses the resulting text as program syntax. A title containing quotes, command separators, substitutions, or newlines can therefore change the script structure. The problem is not that pull request titles are inherently executable. The danger is placing untrusted text into a position where a parser treats it as source code.

The same concern applies to branch names, issue titles, commit messages, labels, and other event fields that a contributor can influence. A value that looks harmless in ordinary runs can be crafted deliberately. Log redaction does not prevent command injection, and quoting an expression inside a shell command is a fragile defense because expression expansion happens before shell parsing. Avoid constructing a command from untrusted event text.

### Pass data separately

GitHub's recommended inline-script pattern is to place the expression in an environment variable and refer to that variable from the script. The shell program is then fixed in the workflow file. The event value is supplied through the process environment rather than used to generate shell source. Quote the variable when using it in Bash, so whitespace and wildcard characters remain within one argument where a command expects one.

Environment variables prevent this specific source-generation path; they do not make every use safe. A called tool may interpret its arguments as a regular expression, a query, a file path, or another language. Validate the value for the exact operation. For example, if the policy accepts titles up to 100 characters and requires a ticket prefix, enforce those rules before using the title. Do not remove punctuation indiscriminately if punctuation is valid content. Validation should encode the accepted format, not a vague idea of sanitizing input.

An action that receives the value as an input can also keep it separate from shell generation. GitHub documents an action-based pattern for processing a context value as an argument. Whether using an action or an inline script, review how the receiving program handles the argument and whether it writes the value to logs.

### Keep authority narrow

Injection risk and token authority interact. If a check only reads source files, it should not receive permission to write repository contents, publish packages, or administer issues. Set a restrictive workflow or job `permissions` map. When any permissions are specified, permissions omitted from the map are set to `none`; list the specific access the job needs. A read-only title check can use `contents: read` or a narrower combination appropriate to its work. A separate job that posts a status or comment can receive only the corresponding write permission.

Also consider what code the event runs. Pull requests from forks and workflows with privileged triggers require careful separation because event payloads and checked-out code may be untrusted. A safer script pattern does not, by itself, make a privileged workflow safe to run on attacker-controlled code. Do not expose deployment secrets to a title linter.

## How it works in practice

A reviewer finds direct expression expansion in a title validator. The revised step supplies the title through the environment and limits the workflow token to content reads. The script checks the required prefix using a quoted variable. A real team might use a dedicated validator program for more detailed length and character rules.

```yaml
name: Validate pull request title
on:
  pull_request:
    types: [opened, edited, synchronize]
permissions:
  contents: read
jobs:
  title:
    runs-on: ubuntu-latest
    steps:
      - name: Check title prefix
        env:
          PR_TITLE: ${{ github.event.pull_request.title }}
        run: |
          if [[ "$PR_TITLE" =~ ^OPS-[0-9]+: ]]; then
            printf '%s\n' 'Title prefix accepted'
          else
            printf '%s\n' 'Title must start with an OPS ticket'
            exit 1
          fi
```

The workflow expression is in an `env` mapping, not inside the generated Bash program. The script text remains the same regardless of title content. Bash reads the environment value when evaluating `"$PR_TITLE"`; the title is not re-parsed as shell syntax. The regular expression is fixed by the repository, and the validation checks the policy the team actually requires. If the check later passes the title to another command, the author must still use that tool's safe argument interface and not concatenate the value into another script or query.

For a title with a quote and semicolon, the check compares the entire value against the fixed expression. It does not execute text after the semicolon. For a title that fails the prefix rule, the process exits nonzero and the job reports a validation failure. The message deliberately omits the full title, avoiding needless display of hostile markup or sensitive text in logs.

The team then checks the event and job context. `pull_request` workflows should be treated as processing contributor-controlled content. The title check does not need a repository secret. If another job needs to publish a release, keep it behind a trusted event and an explicit permission boundary rather than adding release credentials to this check. Review the action code and logs after a test run with both valid and invalid values, because downstream tools can print arguments or interpret them in unexpected ways.

### Choosing a handling pattern

| Pattern | Appropriate use | Main review question |
|---|---|---|
| Pass through `env`, then quote variable | A short fixed inline script needs an event value | Does every use treat it as data and validate the expected format? |
| Pass as an action input | A maintained action is designed to process the value | Does the action handle the input safely and avoid unnecessary permissions? |
| Direct expression in `run` source | Almost never appropriate for untrusted event data | Can a crafted value change shell syntax before execution? |

### Review the complete data path

The environment boundary protects the shell source from direct expression substitution, but the value still travels through a workflow, a process environment, and possibly a downstream program. Review that path end to end. Identify where the event value first enters the job, which step receives it, whether it becomes an argument or file content, and whether the receiving tool has its own parser. A safe handoff at one boundary does not guarantee safe handling at every later boundary.

A title validator should state its accepted format and return a clear status. Keep the regular expression or validation logic fixed in repository-controlled code, and make the failure message useful without echoing the raw title. Test a valid ticket prefix, a missing prefix, a quote, a semicolon, whitespace, and a newline in synthetic inputs. The expected result is a pass only for values that meet the documented rule, while punctuation remains inert data. Include these cases in a small automated test so a future refactor does not reintroduce direct source interpolation.

Review permissions alongside input handling. The workflow in this example reads repository content, so broad write scopes are unnecessary. If the job later posts a status, split that capability into the smallest job that needs it and grant only the status permission. Avoid passing secrets to the title check. A validation workflow triggered by contributor-controlled content should not check out and execute untrusted code under privileged credentials.

Logs are part of the data path. Even when a value cannot alter shell syntax, it may contain markup, personal information, or text that causes confusing output. Prefer concise status messages and avoid dumping event payloads for convenience. When debugging, use synthetic values and targeted diagnostics rather than printing the full environment. Preserve the workflow revision and the tested input class in the ticket so the fix can be reviewed without storing hostile or sensitive text.

:::predict Evidence: a title check passes `PR_TITLE` through `env` and quotes it, but a later step concatenates that value into a generated shell script and the job has `contents: write`. What two changes address the observed risks?
Answer: keep the title as data through the later operation by using a safe argument or input interface and validating its format, and reduce the job token to the minimum required read permission. The initial environment handoff does not make later source generation safe.
:::

:::warning Common pitfalls
- **Quoting the expression in the `run` block.** Expression interpolation occurs before shell parsing. Move the value into `env` and quote the variable reference.
- **Assuming the environment makes all uses harmless.** A downstream utility can interpret a value as a pattern or query. Validate according to that utility's interface.
- **Using a broad cleanup rule as validation.** Deleting punctuation can change meaning and still leave unsafe forms. Define the accepted format and reject values outside it.
- **Giving a linter write access because another job needs it.** Split jobs and assign each only the permissions it needs.
- **Printing the entire untrusted value on failure.** Prefer a short policy message. Inspect logs for unexpected disclosure from tools.
- **Treating a safe title check as proof that a privileged trigger is safe.** Review checkout behavior, trigger context, secrets, and token scope separately.
:::

:::exam-lens Exam focus
- Recognize event context values as untrusted when contributors can control them.
- Explain why interpolating such a value into `run` can change the shell program before execution.
- Choose an environment variable or an action input to pass data separately from script source.
- Apply validation to the intended input format and quote shell variable expansions.
- Limit token permissions and avoid exposing secrets to jobs that process untrusted contributions.
:::

## Summary

- Expression substitution into shell source happens before the shell parses the script.
- Pass event text through an environment variable or action input so the program stays fixed.
- Quote shell variables and validate values against the operation's real requirements.
- Narrow token permissions and keep privileged work separate from untrusted pull request processing.
- Check the receiving tool and resulting logs as well as the workflow YAML.
