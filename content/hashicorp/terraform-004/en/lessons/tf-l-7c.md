---
{
  "id": "tf-l-7c",
  "exam": "terraform-004",
  "exam_version": "Terraform 1.12",
  "objective_ids": [
    "tf-7c"
  ],
  "lang": "en",
  "title": "Use Terraform logs to diagnose CLI behavior",
  "summary": "Use Terraform logs for unexpected behavior that normal output does not explain. TF_LOG enables detailed logging; TF_LOG_PATH chooses where output persists. TF_LOG_PATH alone does not enable logging. Scope the capture and clean up the environment afterward. Protect logs as sensitive operational data.",
  "origin": "ai-draft",
  "sources": [
    {
      "url": "https://developer.hashicorp.com/terraform/internals/debugging",
      "title": "Enable logs to debug Terraform",
      "checked": "2026-12-12",
      "expect": [
        "Terraform has detailed logs that you can enable by setting the TF_LOG environment variable to any value."
      ]
    },
    {
      "url": "https://developer.hashicorp.com/terraform/cli/config/environment-variables",
      "title": "Terraform CLI environment variables reference",
      "checked": "2026-12-12",
      "expect": [
        "TF_LOG Enables detailed logs to appear on stderr which is useful for debugging."
      ]
    }
  ],
  "review": {
    "expert": {
      "by": "",
      "date": ""
    },
    "second": {
      "by": "",
      "date": ""
    }
  },
  "status": "draft"
}
---
:::brief Scenario
A CI job reports that a provider operation failed, but the normal error does not explain whether Terraform, the provider plugin, or a request path caused it. The on-call engineer needs a short diagnostic capture, must avoid leaving trace logging enabled, and must keep potentially sensitive details out of the public job log.
:::

## What you need to know


### Choose logging only when normal output is insufficient

Terraform’s normal CLI output is designed to explain routine workflow results. Detailed logs help investigate unexpected behavior inside Terraform and its provider interactions. They are diagnostic evidence, not a substitute for reading the configuration, plan, provider documentation, and ordinary error message. Begin with the narrowest reproduction that still fails. Record the Terraform version, provider versions, command, working directory, and relevant sanitized inputs so the log has context. A log without that context can be large while answering little.

### TF_LOG controls verbosity

Terraform enables detailed logs through the TF_LOG environment variable. Supported log levels include TRACE, DEBUG, INFO, WARN, and ERROR; TRACE is the most verbose. The environment variable applies to the Terraform process and can expose a large amount of implementation detail. Set it for one command or a tightly scoped shell session, then unset it. Do not add a permanent export to a developer profile or shared runner image. More output is not always more useful: start at a level appropriate to the issue and increase only if the first capture does not show the relevant path.

### TF_LOG_PATH controls persistence

TF_LOG_PATH directs log output to a file, and logging still requires TF_LOG to be enabled. The file may contain request details, resource identifiers, values, and provider diagnostics. Choose a protected directory with controlled permissions and a retention plan. Avoid writing logs into the repository or uploading them to a general artifact store by default. If a vendor support case requires a log, review it and remove secrets or unrelated tenant data according to policy. Setting a path alone does not turn logging on.

### Separate Terraform and provider evidence

Terraform core coordinates graph evaluation, planning, and provider calls. Providers implement service-specific operations. A failure can occur in configuration evaluation, provider initialization, authentication, API communication, or remote service behavior. Log output can help locate the failing stage, but the visible message and surrounding context matter. Do not conclude that a provider is defective simply because its name appears near an error. Reproduce with the same provider version and sanitized configuration, then compare a minimal case or consult the provider’s official documentation and issue process.

### Scope the capture and preserve normal behavior

A reliable diagnostic procedure has a start and end. Confirm the command is safe to repeat and will not apply infrastructure changes. Set the logging variables in the command environment, capture the failing operation, note its exit status, then clear the variables and verify they are absent. If the command could mutate infrastructure, prefer a plan or another non-mutating reproduction. Do not run apply or destroy solely to make logs more interesting. A debugging exercise must not become an unapproved production change.

### Treat logs as sensitive artifacts

Verbose logs can expose values that are not obvious in ordinary output. Sensitive marking in configuration does not guarantee every diagnostic path omits the underlying value. Restrict access, use short retention, and avoid collecting from production when a staging reproduction suffices. Do not place credentials directly in shell command arguments, since process listings and shell history can retain them. Use the established credential mechanism and redact log excerpts before sharing. Delete temporary files through the approved retention process rather than leaving them in a workspace indefinitely.

### Interpret evidence with other signals

Pair the log with the exact command, Terraform version, provider lock file, sanitized error, and relevant plan output. The lock file helps establish which provider build was used. A minimal reproduction can show whether the issue depends on one resource or a broader environment. If logs show a transport or authentication failure, check the corresponding network route or credential provider; if the request succeeds but a remote API rejects an argument, inspect provider schema and API errors. Avoid editing state as a debugging shortcut because it changes Terraform’s record without explaining the failure.

### Use a cleanup checklist

At the end of the incident, unset TF_LOG and TF_LOG_PATH, remove or secure the temporary log according to policy, and rerun the ordinary command only if it is safe and needed. Confirm the next run is not producing verbose output. Document the finding and the evidence retained, not an unrestricted raw dump. This operational hygiene matters because environment variables can persist in a long-lived shell or CI environment. On the exam, remember that TF_LOG enables diagnostics, TF_LOG_PATH selects persistence, and the verbosity should be scoped to the investigation.

### Capture a useful baseline

Before enabling extra output, save the ordinary error message and exact command line without credentials. Compare the diagnostic run with that baseline so the additional information can be tied to a specific failure stage. If the behavior disappears when verbosity changes, report that observation without claiming the log setting fixed the underlying fault. A useful support bundle is small, reproducible, and scrubbed. Avoid collecting unrelated module output or other workspace logs merely because the same runner has access to them.

## How it works in practice

A staging plan fails during provider refresh. The engineer captures TRACE output to a permission-restricted temporary file for one plan, records the exit code, and clears both variables.

```bash
umask 077
export TF_LOG=TRACE
export TF_LOG_PATH="${TMPDIR:-/tmp}/tf-provider-debug.log"
terraform plan
status=$?
unset TF_LOG TF_LOG_PATH
printf "terraform plan exit status: %s\n" "$status"
# Review and retain or remove the log under the team policy.
```

Enable detailed logs only for a bounded reproduction. Set `TF_LOG` to the required level and `TF_LOG_PATH` to an access-controlled temporary path, then run the smallest command that reproduces the failure. `TF_LOG_PATH` chooses persistence; it does not enable logging by itself. Unset the variables after capture so later commands do not keep writing diagnostics.

## Comparison

| Variable | Role | Important condition |
|---|---|---|
| TF_LOG | Enables detailed logs and selects verbosity | Unset or set to off to disable |
| TF_LOG_PATH | Selects a persistent log destination | Requires TF_LOG to be enabled |
| Normal CLI output | Reports routine workflow results | Use first for ordinary failures |

### Worked diagnostic: distinguish a log path from enabled logging

A provider failure occurs, but the expected debug file is empty. The CI job set `TF_LOG_PATH` to an access-restricted file and never set `TF_LOG`. The path controls persistence; it does not enable detailed logging by itself. Reproduce the failure with the narrowest non-mutating command, set the required verbosity for that single run, and capture the exit status. Unset both variables afterward so later commands do not continue producing detailed output. Treat the log as potentially sensitive even if Terraform marks a value sensitive in normal output. Review it under the team's access and retention rules, redact only according to policy, and remove temporary copies when no longer needed.

:::predict A CI job sets `TF_LOG_PATH` to a protected file, but the file stays empty during a provider error. What setting is missing, and what cleanup is required after a bounded reproduction?
`TF_LOG` enables detailed logging; `TF_LOG_PATH` only selects the persistent destination. Set the approved verbosity for the smallest non-mutating reproduction, record the result, then unset both variables and handle the log as sensitive data under policy.
:::

:::warning Common pitfalls
- Setting TF_LOG_PATH and expecting logs without TF_LOG. Enable logging separately.
- Leaving TRACE in a developer shell or CI environment. Scope it and unset it.
- Treating logs as safe because a value is marked sensitive. Review and restrict them.
- Running apply in production just to capture a failure. Reproduce with a non-mutating operation.
- Uploading raw logs to unrestricted artifacts. Redact and limit retention.
:::

:::exam-lens Exam focus
- Explain the purpose of TF_LOG and TF_LOG_PATH.
- Choose an appropriate diagnostic scope and verbosity.
- Treat log files as potentially sensitive.
- Distinguish diagnostic evidence from a safe infrastructure change.
:::

## Summary

- TF_LOG enables Terraform diagnostic logging at a selected verbosity.
- TF_LOG_PATH controls where enabled logs are written.
- Provider logs and remote audit records can add service-specific evidence.
- Reproduce with a narrow, non-mutating operation when possible.
- Treat captured logs as sensitive and remove temporary files after review.
