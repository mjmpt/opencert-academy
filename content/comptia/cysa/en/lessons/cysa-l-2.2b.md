---
id: cysa-l-2.2b
exam: cysa
exam_version: "V4 (CS0-004), launched 2026-06-23"
objective_ids: [cysa-2.2]
lang: en
title: "Reading nmap, web scanner and cloud posture output"
summary: "How to interpret network mapper results, web application scanner findings and cloud misconfiguration reports."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/115/final
    title: "SP 800-115, Technical Guide to Information Security Testing and Assessment (NIST)"
    checked: 2026-11-23
    expect: ["technical guide to information security testing"]
  - url: https://owasp.org/www-project-top-ten/
    title: "OWASP Top 10 (OWASP)"
    checked: 2026-11-23
    expect: ["web application security risks"]
  - url: https://csrc.nist.gov/glossary/term/false_positive
    title: "False positive (NIST CSRC glossary)"
    checked: 2026-11-23
    expect: ["false positive"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
You are handed three outputs on the same day. A network mapper run against a new subnet, a web scanner report for the customer portal and a cloud posture report for a recently opened subscription. Each speaks its own dialect. Teams that read only the summary page fix what the tool highlights and miss the sentence in the evidence that matters. This lesson trains you to read each output type and pull out the decision.
:::

## What you need to know

### Network mapper output

Nmap is the standard open-source port scanner and service identifier. A typical run identifies open ports, service names and versions, and optionally the operating system and script results.

Port states:

| State | Meaning |
| --- | --- |
| open | A service is accepting connections |
| closed | The host answered, nothing listens |
| filtered | Probes dropped, usually by a firewall |
| open\|filtered | Cannot tell, often for UDP |

Frequently used options: `-sS` (TCP SYN scan), `-sT` (connect scan), `-sU` (UDP), `-sV` (service version), `-O` (OS guess), `-A` (several features together), `-p-` (all 65,535 TCP ports), `-sC` (default scripts), `-oA name` (write all formats), `-Pn` (skip host discovery when ICMP is blocked).

### Web application scanner output

Web scanners (OWASP ZAP, Burp Suite, Nikto, commercial DAST tools) crawl an application, send crafted requests and judge responses. Findings usually carry an alert name, a risk level and a confidence, the URL and parameter, the attack string sent and the evidence in the response. Categories map to OWASP Top 10 risk areas such as injection, broken access control, cryptographic failures, security misconfiguration and vulnerable components.

Details that matter:

- **Confidence** tells you how sure the tool is. A reflected `<script>` echoed back in the response is a strong cross-site scripting hint. A slightly different response time is weak.
- **Authenticated scanning** reaches pages behind login, where most business logic lives. An unauthenticated scan of a portal may only test the login page.
- **Coverage.** What did the crawler reach? A single-page app with API calls may be invisible without an API definition or recorded traffic.
- **Missing security headers** (`Content-Security-Policy`, `Strict-Transport-Security`, `X-Content-Type-Options`) are common low-risk results, but the first two matter on sensitive applications.

### Cloud posture output

Cloud security posture management and open-source tools (Prowler, ScoutSuite and the provider's own services) check configuration against best practices and benchmarks: public storage, unencrypted volumes, overly broad IAM policies, disabled logging, security groups open to the internet. Output is mostly misconfigurations, not CVEs. Read each finding for: resource ID, account or subscription, region, the check, the evidence (the actual setting) and a remediation.

Prioritize by exposure plus data: a public bucket with customer exports beats a missing tag.

### Common elements to extract

Whatever the tool, ask five questions: what asset, what is wrong, what is the evidence, how bad is it in this context, what is the fix.

## How it works in practice

**Nmap.** You scan the new subnet.

```text
$ nmap -sS -sV -p- -T4 --open -oA new-subnet 10.20.30.0/24

Nmap scan report for 10.20.30.15
PORT      STATE SERVICE  VERSION
22/tcp    open  ssh      OpenSSH 8.9p1 Ubuntu 3ubuntu0.6
80/tcp    open  http     nginx 1.18.0
3306/tcp  open  mysql    MySQL 8.0.35
Service Info: OS: Linux

Nmap scan report for 10.20.30.22
PORT      STATE    SERVICE      VERSION
135/tcp   open     msrpc        Microsoft Windows RPC
445/tcp   open     microsoft-ds
3389/tcp  open     ms-wbt-server Microsoft Terminal Services
5985/tcp  filtered wsman
```

Reading it: host .15 exposes MySQL (3306) on a web server. A database listening to the whole subnet is a design problem even if no CVE applies. Restrict it to localhost or the app server. Host .22 is a Windows machine with SMB and RDP reachable. Is that intended on this subnet? Compare against the firewall design. `5985` filtered means something blocks WinRM. Possibly host firewall rules. Document it, do not assume.

**Web scanner.** An excerpt from a ZAP report:

```text
Alert: SQL Injection  Risk: High  Confidence: Medium
URL: https://portal.example.com/orders?customer=1042
Parameter: customer
Attack: 1042' AND '1'='1
Evidence: HTTP/1.1 200 OK (response differs from baseline by 3,812 bytes)
Alert: Content Security Policy Header Not Set  Risk: Medium  Confidence: High
Alert: Cookie without Secure Flag  Risk: Low  Confidence: Medium
```

The SQL injection is rated Medium confidence. Reproduce with a manual request using a true and a false condition (`' AND '1'='1` against `' AND '1'='2`) and compare responses. If they differ in a consistent way, it is likely real. Send the evidence to the developers with the vulnerable parameter and the fix: parameterized queries. The missing CSP header is real and cheap to fix, but lower priority than the injection.

**Cloud posture.** A report row:

```text
Check: s3_bucket_public_access  Severity: critical  Status: FAIL
Resource: arn:aws:s3:::acme-exports-prod   Region: eu-west-1
Detail: Block Public Access disabled; bucket policy grants s3:GetObject to Principal "*"
```

You confirm which objects are inside and who owns the bucket. If it holds customer exports, treat it as a possible data exposure incident: check access logs for reads by unknown addresses before fixing, because closing the bucket without looking destroys the question "was it accessed?". Then fix by enabling Block Public Access and removing the wildcard principal.

**Connecting the three.** A database exposed on the subnet, an injectable parameter in the portal that talks to that database and a public bucket with exports are a chain: an attacker might reach the data by any of three paths. Present them as one risk story.

### Choosing which output answers which question

| Question | Output to read |
| --- | --- |
| What is reachable on the network? | Port scan results |
| Is a service version vulnerable? | Credentialed scan, not the banner alone |
| Can an attacker inject through this form? | DAST finding, manual proof |
| Is this cloud resource exposed? | Posture report, then access logs |
| Did we fix it? | Rescan with the same method |

### Worked example: reconcile three scanner views

A change ticket says a customer portal was moved behind a load balancer last month. A network scan still lists the former application host as reachable on a management port. A web scanner separately reports a missing security header on the public portal, while the cloud posture tool flags an object storage bucket as publicly readable. These are three distinct observations. Combining them into one generic “critical exposure” ticket would obscure both ownership and evidence.

First, check asset identity and timing. Compare the host name, address, scan timestamp, and inventory record. Ask the platform owner whether the old host was decommissioned or retained for administration. Validate reachability from the approved test segment and review the current firewall rule. If the host is intentionally reachable only from the management network, document that scope and verify the source restrictions. Do not infer public exposure from a scan performed inside that network.

Next, reproduce the web finding against the portal's current URL and record the affected response. A missing header can be a valid configuration issue, but its impact depends on the application and the data it handles. Send the observation to the web owner with the exact page and response evidence. For the bucket, inspect the effective access policy and recent access records through authorized administrative tools. Confirm whether public access is enabled, whether objects contain business data, and whether the scanner identified the correct account and region.

Create separate records with the same evidence fields: asset, source tool, timestamp, test vantage, observed condition, owner, and validation status. Ask each owner to confirm business purpose and exposure. Rescan after an approved change using a comparable method. A disappeared result is useful only if the rescan covered the same asset and path. If the scanner cannot reach the resource after the change, check tool access and scope before closing the issue. This preserves a clear chain from observation to decision without treating a scanner label as proof of impact.

:::predict A scanner reports an exposed admin interface, but the service owner says it is reachable only from a management subnet. What should the analyst verify before assigning severity?
The analyst should compare the scanner's target and route with the approved network diagram, check the firewall and cloud security group rules, and confirm the interface from an authorized vantage point. The finding remains unconfirmed until the observed exposure is reproducible and the asset identity is clear. A banner alone does not establish a vulnerable version, and a private address alone does not prove isolation. Record the evidence, the test location, and the remaining uncertainty so the owner can make a measured decision.
:::

:::warning Common pitfalls
- **Reading only the severity column.** The evidence column decides whether the finding is real.
- **Treating filtered as closed.** Filtered means a device blocked the probe. A service may still be there.
- **Scanning with a single timing and port set.** `-T4` is fast but can miss services on a slow network, and default scans skip many ports. Use `-p-` for discovery work.
- **Fixing the cloud misconfiguration before checking access.** Preserve logs, review them, then remediate.
- **Trusting low-confidence findings without validation.** Reproduce, or mark as unconfirmed.
- **Leaving out the unauthenticated limits.** Say what the scanner could not reach.
:::

:::exam-lens Exam focus
- Interpret nmap port states and service output and say what each implies.
- Judge a web scanner finding by confidence, evidence and manual validation.
- Recognize cloud misconfiguration categories and the order of operations for a possible exposure.
- Link separate findings into an attack path.
- Pick the validation step that confirms or refutes a result.
:::

## Summary

- Learn to read port states, version strings and filtered results from a mapper.
- Web scanner findings need confidence checks, authenticated coverage and manual reproduction.
- Cloud posture findings are configuration facts, ranked by exposure and data.
- Always ask what asset, what is wrong, what is the evidence, how bad in context and what fix.
- Chain findings into attack paths to explain risk.
