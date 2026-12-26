---
id: cysa-l-2.2
exam: cysa
exam_version: "V4 (CS0-004), launched 2026-06-23"
objective_ids: [cysa-2.2]
lang: en
title: "Analyzing output from vulnerability assessment tools"
summary: "Reading results from network scanners, web application scanners, cloud posture tools and debuggers, and separating true findings from false positives."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/115/final
    title: "SP 800-115, Technical Guide to Information Security Testing and Assessment (NIST)"
    checked: 2026-11-23
    expect: ["technical guide to information security testing"]
  - url: https://csrc.nist.gov/glossary/term/false_positive
    title: "False positive (NIST CSRC glossary)"
    checked: 2026-11-23
    expect: ["false positive"]
  - url: https://owasp.org/www-project-top-ten/
    title: "OWASP Top 10 (OWASP)"
    checked: 2026-11-23
    expect: ["web application security risks"]
  - url: https://www.first.org/cvss/
    title: "Common Vulnerability Scoring System (FIRST)"
    checked: 2026-11-23
    expect: ["common vulnerability scoring system"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A scanner report for your web servers lists a "Critical" finding, an old TLS version enabled, an "Informational" note about a banner and 214 other lines. The system owner replies to the ticket: "Your tool is wrong. We removed that module last month." Part of the job is reading a scanner report critically: which fields matter, how to read a CVSS vector, how to decide whether a finding is real, and how to explain it so the owner can fix it.
:::

## What you need to know

### Anatomy of a finding

Most scanner reports hold the same fields, under different labels:

- **Plugin or check ID** and name.
- **CVE identifier**, if one exists, linking to a public description.
- **Affected asset**, port and protocol.
- **Severity**, usually derived from CVSS.
- **Evidence**: the response, version string or registry value that triggered the check.
- **Solution** and references.
- **First seen, last seen** and status (new, open, fixed).

The evidence field settles most arguments. A banner-based check reading `Server: Apache/2.4.49` proves only that the banner says so. A credentialed check reading the installed package version proves more.

### Reading CVSS

The Common Vulnerability Scoring System, maintained by FIRST, gives a numeric severity from 0.0 to 10.0 based on measurable characteristics. The Base metrics describe the flaw itself. For version 3.1 they are:

| Metric | Values | Meaning |
| --- | --- | --- |
| Attack Vector (AV) | Network, Adjacent, Local, Physical | How the attacker reaches it |
| Attack Complexity (AC) | Low, High | Conditions outside the attacker's control |
| Privileges Required (PR) | None, Low, High | Access needed before attack |
| User Interaction (UI) | None, Required | Whether a victim must act |
| Scope (S) | Unchanged, Changed | Whether impact crosses a security boundary |
| Confidentiality, Integrity, Availability (C, I, A) | None, Low, High | Impact on each |

Severity ratings for v3.x: None 0.0, Low 0.1 to 3.9, Medium 4.0 to 6.9, High 7.0 to 8.9, Critical 9.0 to 10.0.

A vector string packs the values. For example:

```text
CVSS:3.1/AV:N/AC:L/PR:N/UI:N/S:U/C:H/I:H/A:H   base score 9.8 (Critical)
```

Read it aloud: reachable over the network, low complexity, no privileges, no user action, scope unchanged, high confidentiality, integrity and availability impact. That is a remote, unauthenticated, full-compromise flaw. Compare:

```text
CVSS:3.1/AV:L/AC:L/PR:L/UI:N/S:U/C:H/I:H/A:H   base score 7.8 (High)
```

Local access and low privileges are needed first. Same impact, lower urgency on a server where nobody has local access.

FIRST has also published CVSS v4.0, which adds metrics such as Attack Requirements and separates impact on the vulnerable system from impact on subsequent systems, and supports threat and environmental modifiers. Scanners may report v3.1 or v4.0 scores, so check which one you are reading.

CVSS Base describes severity, not risk. Temporal (v3.1) or Threat (v4.0) metrics add exploit maturity. Environmental metrics let you adjust for your own controls and asset value.

### True and false results

| Scanner says | Reality | Name |
| --- | --- | --- |
| Vulnerable | Vulnerable | True positive |
| Vulnerable | Not vulnerable | False positive |
| Not vulnerable | Vulnerable | False negative |
| Not vulnerable | Not vulnerable | True negative |

NIST's glossary defines a false positive as an alert that incorrectly indicates that malicious activity is occurring. For scanning, the meaning is a finding for a problem that does not exist. False negatives are more dangerous because nothing prompts you to look. Typical causes of false positives: backported patches (a vendor fixes a flaw without changing the version number), banner-only checks, shared hosting and a service that was removed but still answers. Causes of false negatives: failed credentials, network filtering, unsupported software and scanner plugins that are out of date.

### Validation

Validate a finding before escalating it:

1. Check the evidence and the check's logic.
2. Reproduce with a second method (a manual command, a different tool).
3. Check the vendor advisory for backports.
4. Test exploitability only within the rules of engagement.
5. Record the conclusion, including "false positive" with proof, so the next scan does not raise it again.

### Correlating findings

Group findings by root cause. Four hundred "missing patch" findings may be three outdated base images. Compare across scans to see trends: a vulnerability that reappears after being fixed points to a build pipeline that redeploys the old image.

## How it works in practice

Take the disputed TLS finding.

**1. Read the evidence.**

```text
Plugin: TLS Version 1.0 Protocol Detection
Host: 10.20.7.31   Port: 443/tcp
Evidence:
  TLSv1 is enabled and the server supports at least one cipher.
Severity: High (CVSS v3.1 base 6.5, vector CVSS:3.1/AV:N/AC:H/PR:N/UI:N/S:U/C:H/I:H/A:N)
```

**2. Reproduce independently.**

```text
$ openssl s_client -connect 10.20.7.31:443 -tls1 </dev/null 2>&1 | grep -E "Protocol|Cipher|alert"
New, TLSv1.0, Cipher is ECDHE-RSA-AES256-SHA
Protocol  : TLSv1
```

The handshake succeeded with TLS 1.0, so the finding is a true positive. The system owner removed an application module, which was unrelated.

**3. Fix and explain.** The remedy is a server setting, such as `ssl_protocols TLSv1.2 TLSv1.3;` in nginx or the equivalent in the load balancer. Rescan afterward to confirm.

**4. A false positive example.**

```text
Plugin: Apache 2.4.49 Path Traversal (CVE-2021-41773)
Evidence: Server banner: Apache/2.4.49 (Ubuntu)
```

The packaged Apache reports a version string but the distribution backported fixes. You check the package changelog:

```text
$ apt changelog apache2 | grep -m1 -i CVE-2021-41773
  * SECURITY UPDATE: path traversal ... CVE-2021-41773
```

The vendor patched this package, and the banner is misleading. You mark the finding as a false positive with the evidence attached and set the plugin to use authenticated package checks instead.

**5. Interpret the score in context.** A 9.8 on an internal test box with no data is less urgent than a 6.5 on the payment gateway. Scores begin the conversation. Prioritization, next lesson, finishes it.

### Reading severity labels across tools

Different products rename CVSS ranges, and some add their own priority score. Do not compare numbers from two tools without checking what each means.

:::predict A scanner labels an old package version vulnerable, but the distribution changelog records a security backport. What evidence should support closing the finding?
The version banner alone is not enough to decide. Confirm the installed package and exact distribution build on the affected host, then match the vendor changelog entry to the relevant vulnerability and fixed package revision. Check the scanner plugin's detection method and whether it relied only on a banner. If safe, use an independent read-only package query or authenticated scanner evidence. Record the host, observed build, vendor reference, check date, and reasoning in the finding. Mark it as a false positive only when the evidence establishes that this installed build contains the fix. If the package cannot be verified or credentials failed, keep the result unresolved and arrange a reliable check. A high score does not replace validation, and a closure should remain reproducible during the next scan.
:::

:::warning Common pitfalls
- **Treating the severity label as risk.** Severity is one input. Asset value, exposure and exploitation matter as much.
- **Accepting banner-based results as proof.** Check the package version or run a safe test.
- **Marking false positives without evidence.** The finding will return and nobody will know why you closed it.
- **Ignoring false negatives.** A clean result with failed authentication is not clean.
- **Mixing CVSS versions.** A v2 score and a v3.1 score for the same CVE differ.
- **Counting findings instead of fixing causes.** One bad template can create hundreds of rows.
:::

:::exam-lens Exam focus
- Interpret a CVSS vector or score and say what it implies for urgency.
- Distinguish true and false positives and negatives and say how to confirm.
- Read a scanner entry and decide whether the evidence is enough.
- Explain why scores differ between tools and versions.
- Identify the root cause behind many similar findings.
:::

## Summary

- Scanner reports are evidence plus claims; read the evidence field first.
- CVSS Base describes technical severity; vector strings tell you how an attack works.
- False positives waste time, false negatives hide risk, so validate in both directions.
- Record validation results so findings do not return as noise.
- Group findings by root cause, then prioritize by context.
