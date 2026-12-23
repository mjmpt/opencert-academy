---
id: sp8-l-2.4
exam: secplus-v8
exam_version: "V8, launched 2026-11-17, retirement estimated 3 years after launch"
objective_ids: [sp8-2.4]
lang: en
title: "Vulnerability types and attack surfaces: from unpatched systems to shadow IT and LLMs"
summary: "The weaknesses attackers look for in systems, code, credentials, devices, cloud storage and new AI services."
origin: ai-draft
sources:
  - url: https://owasp.org/www-project-top-ten/
    title: "OWASP Top Ten"
    checked: 2026-11-24
    expect: ["Top 10"]
  - url: https://csrc.nist.gov/pubs/sp/800/40/r4/final
    title: "SP 800-40 Rev. 4, Guide to Enterprise Patch Management Planning (NIST)"
    checked: 2026-11-24
    expect: ["patch"]
  - url: https://genai.owasp.org/llm-top-10/
    title: "OWASP Top 10 for LLM Applications"
    checked: 2026-11-24
    expect: ["Prompt Injection"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Attack surface audit turns up five distinct weakness classes
Following a campus phishing incident, a university IT department completes its first full attack surface review. Five urgent issues stand out: the student course portal throws database syntax errors when a single quote is typed in the search box; two research lab hypervisors run builds affected by a published VM escape flaw; an object storage bucket holding research datasets allows anonymous public reads; several faculty members paste student advising notes into an unapproved public AI chatbot; and fourteen building HVAC controllers passed end of life two years ago. The IT director wants every finding categorized by vulnerability type so each owning team can remediate quickly.
:::

## Grouping vulnerabilities by owner and root cause

Sorting raw scan findings strictly by severity score mixes code bugs, firewall mistakes, and hardware lifecycle failures into one noisy spreadsheet. Grouping by **vulnerability type** routes work directly to the team equipped to fix it: developers remediate application flaws, systems engineers patch OS and hypervisor layers, cloud teams tighten IAM and storage policies, procurement replaces EOL equipment, and governance teams address shadow IT.

### Application and web-based vulnerabilities

Memory and timing flaws appear inside compiled applications and operating system components:

- **Memory injection**: inserting malicious code or shellcode directly into the address space of a legitimate running process.
- **Buffer overflow**: writing more bytes into a fixed-size memory buffer than it was allocated to hold, corrupting adjacent data or hijacking execution flow.
- **Race condition / TOCTOU**: program behavior depends on the exact timing of competing operations. A **time-of-check to time-of-use (TOCTOU)** bug validates a condition (such as checking file permissions) and then opens or modifies the resource moments later after an attacker swaps it.
- **Malicious update**: compromising a vendor build pipeline or repository so a trusted software update silently ships malware.

Web applications expose two perennial issues highlighted by the **OWASP Top Ten**:

- **SQL injection (SQLi)**: untrusted input gets concatenated directly into a database query string, allowing attackers to manipulate logic or dump tables. Remediate with **parameterized queries (prepared statements)**.
- **Cross-site scripting (XSS)**: untrusted input is reflected or stored and executed as JavaScript inside another user's browser session. Remediate with context-aware **output encoding** and a strict **Content Security Policy (CSP)**.

### Operating system, hardware, virtualization, and cloud

- **OS vulnerabilities and patch gaps**: missing security updates, unnecessary services, and permissive defaults. **NIST SP 800-40 Rev. 4** treats patch management as structured preventive maintenance requiring inventory, prioritization, testing, and verification.
- **Firmware and EOL hardware**: embedded code in BIOS/UEFI, NICs, switches, and building controllers is frequently omitted from OS patch schedules. End-of-life hardware receives zero vendor fixes, requiring replacement or strict network isolation.
- **Virtualization risks**: **VM escape** lets malicious code inside a guest VM break out to the underlying hypervisor and reach neighboring tenants. **Resource reuse** exposes residual data in memory or storage blocks reassigned from one tenant to another without sanitization.
- **Cloud-specific misconfigurations**: public storage buckets, overly permissive IAM roles, leaked access keys, and unencrypted public snapshots cause far more cloud incidents than flaws inside the cloud provider's platform itself.

:::predict A developer fixes SQL injection by stripping single quotes with a regex rather than using parameterized queries. Why does security reject that fix?
Block-list character filtering is brittle and routinely bypassed through alternate encodings, SQL comments, or numeric contexts that need no quotes. **Parameterized queries** separate query structure from user data at the database driver level so input can never be parsed as executable SQL commands.
:::

### Supply chain, cryptographic, mobile, shadow IT, and AI

| Vulnerability category | Concrete example | Primary owner | Durable remediation |
|---|---|---|---|
| Web application | SQLi in course search box | Developers | Parameterized queries (WAF rule as interim layer) |
| Virtualization | Hypervisor VM escape flaw | Server/infra team | Patch host hypervisor; restrict VM admin access |
| Cloud storage | Publicly readable research bucket | Cloud engineering | Block public access; enforce IAM least privilege |
| Hardware / EOL | Unsupported HVAC controllers | Facilities & IT | Segment on isolated OT VLAN; budget replacement |
| Mobile devices | Side loading, jailbreaking, rooting | Endpoint team | MDM compliance rules; block non-compliant access |
| Supply chain / crypto | Vulnerable library, expired cert, weak hash | AppSec & SecOps | SBOM tracking, dependency patching, automated TLS |
| Shadow IT / LLM | Unapproved chatbot receiving student PII | Governance & IT | Approved enterprise AI tool, DLP policy, training |

**Side loading** installs mobile apps outside vetted official app stores, while **jailbreaking** (iOS) or **rooting** (Android) strips OS sandbox protections and often breaks automatic updates. **Zero-day** flaws remain unpatched at discovery, making containment and monitoring mandatory until vendor fixes arrive. Finally, unapproved **large language model (LLM)** tools create new risks cataloged in the **OWASP Top 10 for LLM Applications**, including prompt injection, sensitive information disclosure, and excessive agency.

## Cryptographic, dependency, and misconfiguration blind spots

Three quieter vulnerability categories repeatedly top root-cause reports across enterprise breaches:

- **Cryptographic weaknesses**: deployments still accepting SSLv3, TLS 1.0/1.1, RC4, MD5, or SHA-1 signatures expose traffic to downgrade and collision attacks. Equally risky are expired certificates causing unplanned outages and hardcoded encryption keys checked into public source repositories.
- **Open-source and supply chain dependencies**: modern web applications bundle dozens or hundreds of transitive third-party packages. When a widely used logging or serialization library discloses a critical flaw, teams lacking a **Software Bill of Materials (SBOM)** or automated dependency scanning struggle even to determine which internal services are affected.
- **Misconfigurations**: default admin passwords left active on appliances, permissive CORS headers, unauthenticated Redis or Elasticsearch instances exposed publicly, and over-broad cloud IAM policies (`*` wildcard permissions) remain the single easiest entry path because attackers locate them in minutes with automated scanners.

Organizing vulnerability tickets by **root-cause category** also speeds up systemic fixes. Instead of patching ten separate SQL injection bugs one by one, the application security team can introduce a shared parameterized ORM helper and enable a CI/CD static analysis rule preventing string-concatenated queries from merging again.

## Turning the university's audit into owned tickets

The security team converts raw observations into five clear work items:

```text
Ticket   Category        Finding                           Action                        Target
-------  --------------  --------------------------------  ----------------------------  -------
SEC-301  Web (SQLi)      Quote in search triggers DB err   Parameterized query + WAF     7 days
SEC-302  Virtualization  Lab hypervisors miss escape fix   Patch in Thursday window      3 days
SEC-303  Cloud           research-data bucket is public    Disable public read today     Today
SEC-304  Hardware (EOL)  14 building controllers EOL       Isolate VLAN; replacement     90 days
SEC-305  Shadow IT / AI  Student records pasted in LLM     DLP rule + approved AI tool   30 days
```

The cloud bucket (`SEC-303`) jumps to the front of the queue even though it carries no CVE identifier: it is a live data exposure requiring minutes to close. In parallel, developers replace unsafe string concatenation in a test environment:

```text
Vulnerable:  query = "SELECT * FROM courses WHERE name LIKE '%" + term + "%'"
Safe:        query = "SELECT * FROM courses WHERE name LIKE ?"
             params = ["%" + term + "%"]
```

:::warning Do not measure risk by CVEs alone
Some of the fastest breaches involve **zero CVEs**: an open cloud storage bucket, a forgotten test portal with default credentials, or employees pasting regulated data into a consumer AI chatbot. Include misconfigurations, EOL assets, and shadow IT in every attack surface review.
:::

:::exam-lens What SY0-801 tests on sp8-2.4
Recognize symptoms of **buffer overflow**, **race condition / TOCTOU**, **SQLi**, **XSS**, **VM escape**, **resource reuse**, **side loading**, **jailbreaking/rooting**, **firmware/EOL gaps**, and **cloud misconfiguration**. Remember that **parameterized queries** fix SQLi, **output encoding** mitigates XSS, and banning AI tools without providing an approved alternative pushes usage deeper underground.
:::
